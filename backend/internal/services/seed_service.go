package services

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/yourorg/gatekeeper/internal/integrations/google"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
	admin "google.golang.org/api/admin/directory/v1"
)

// SeedService handles seeding default data into the database.
type SeedService struct {
	appRepo         repositories.ApplicationRepository
	roleRepo        repositories.RoleRepository
	userRepo        repositories.UserRepository
	mappingRepo     repositories.ApplicationGroupMappingRepository
	workspaceClient *google.WorkspaceClient
	domain          string
	githubOrg       string
}

// defaultSeedGitHubOrg names the seeded GitHub application when GITHUB_ORG is unset.
const defaultSeedGitHubOrg = "example-org"

// NewSeedService creates a new SeedService. githubOrg is the GitHub organization
// the seeded GitHub application represents; empty falls back to defaultSeedGitHubOrg.
func NewSeedService(
	appRepo repositories.ApplicationRepository,
	roleRepo repositories.RoleRepository,
	userRepo repositories.UserRepository,
	workspaceClient *google.WorkspaceClient,
	mappingRepo repositories.ApplicationGroupMappingRepository,
	domain string,
	githubOrg string,
) *SeedService {
	if githubOrg == "" {
		githubOrg = defaultSeedGitHubOrg
	}
	return &SeedService{
		appRepo:         appRepo,
		roleRepo:        roleRepo,
		userRepo:        userRepo,
		mappingRepo:     mappingRepo,
		workspaceClient: workspaceClient,
		domain:          domain,
		githubOrg:       githubOrg,
	}
}

type seedRole struct {
	Name              string
	Description       string
	TerraformResource string
	Permission        string
	GroupPrefix       string // e.g. "github-dev-team" → "github-dev-team@domain"
}

// SeedDefaults seeds the database with known applications and roles.
// It is idempotent — safe to call on every startup.
func (s *SeedService) SeedDefaults(ctx context.Context) error {
	if err := s.seedGoogleWorkspace(ctx); err != nil {
		return err
	}
	if err := s.seedGatekeeperApplication(ctx); err != nil {
		return err
	}
	if err := s.seedGitHubApplication(ctx); err != nil {
		return err
	}
	return nil
}

func (s *SeedService) seedGoogleWorkspace(ctx context.Context) error {
	if s.workspaceClient == nil {
		log.Println("Seed: Google Workspace client not configured, skipping")
		return nil
	}

	// --- Sync users ---
	users, err := s.workspaceClient.ListUsers(ctx)
	if err != nil {
		return err
	}

	emailToDBID := make(map[string]string, len(users))
	type managerLink struct {
		userID       string
		managerEmail string
	}
	var managerLinks []managerLink

	for _, gu := range users {
		department := ""
		jobTitle := ""
		if orgs, ok := gu.Organizations.([]interface{}); ok && len(orgs) > 0 {
			if m, ok := orgs[0].(map[string]interface{}); ok {
				if d, ok := m["department"].(string); ok {
					department = d
				}
				if t, ok := m["title"].(string); ok {
					jobTitle = t
				}
			}
		}

		empStatus := "active"
		if gu.Suspended {
			empStatus = "suspended"
		}

		existing, getErr := s.userRepo.GetByEmail(ctx, gu.PrimaryEmail)
		if getErr != nil {
			// Create new user
			u := &models.User{
				Email:            gu.PrimaryEmail,
				GoogleID:         gu.Id,
				FirstName:        gu.Name.GivenName,
				LastName:         gu.Name.FamilyName,
				Department:       department,
				JobTitle:         jobTitle,
				IsActive:         !gu.Suspended,
				EmploymentStatus: empStatus,
			}
			if err := s.userRepo.Create(ctx, u); err != nil {
				return err
			}
			emailToDBID[gu.PrimaryEmail] = u.ID
			log.Printf("Seed: created user %s (%s)", gu.PrimaryEmail, u.ID)
		} else {
			existing.GoogleID = gu.Id
			existing.FirstName = gu.Name.GivenName
			existing.LastName = gu.Name.FamilyName
			existing.Department = department
			existing.JobTitle = jobTitle
			existing.IsActive = !gu.Suspended
			existing.EmploymentStatus = empStatus
			if err := s.userRepo.Update(ctx, existing); err != nil {
				return err
			}
			emailToDBID[gu.PrimaryEmail] = existing.ID
			log.Printf("Seed: updated user %s (%s)", gu.PrimaryEmail, existing.ID)
		}

		// Collect manager relations for second pass
		managerEmail := extractManagerEmail(gu)
		if managerEmail != "" {
			managerLinks = append(managerLinks, managerLink{
				userID:       emailToDBID[gu.PrimaryEmail],
				managerEmail: managerEmail,
			})
		}
	}

	// --- Sync manager hierarchy ---
	for _, link := range managerLinks {
		managerDBID, ok := emailToDBID[link.managerEmail]
		if !ok {
			continue
		}
		u, err := s.userRepo.GetByID(ctx, link.userID)
		if err != nil {
			continue
		}
		if u.ManagerID == nil || *u.ManagerID != managerDBID {
			u.ManagerID = &managerDBID
			if err := s.userRepo.Update(ctx, u); err != nil {
				log.Printf("Seed: failed to set manager for %s: %v", u.Email, err)
			} else {
				log.Printf("Seed: set manager for %s -> %s", u.Email, link.managerEmail)
			}
		}
	}

	// --- Sync groups as application + roles ---
	app, err := s.appRepo.GetByExternalID(ctx, "google_workspace")
	if err != nil {
		app = &models.Application{
			Name:             "Google Workspace",
			Description:      "Google Workspace groups and access",
			AppType:          models.AppTypeGoogleWorkspace,
			ExternalID:       "google_workspace",
			RequiresApproval: true,
			IsActive:         true,
		}
		if err := s.appRepo.Create(ctx, app); err != nil {
			return err
		}
		log.Printf("Seed: created application %q (%s)", app.Name, app.ID)
	}

	groups, err := s.workspaceClient.ListGroups(ctx)
	if err != nil {
		return err
	}

	for _, g := range groups {
		role, getErr := s.roleRepo.GetByName(ctx, g.Name)
		if getErr != nil {
			role = &models.Role{
				ApplicationID: app.ID,
				Name:          g.Name,
				Description:   g.Description,
				IsActive:      true,
			}
			if err := s.roleRepo.Create(ctx, role); err != nil {
				return err
			}
			log.Printf("Seed: created role %q for group %s", role.Name, g.Email)
		} else {
			updated := false
			if role.Description != g.Description {
				role.Description = g.Description
				updated = true
			}
			if role.ApplicationID != app.ID {
				role.ApplicationID = app.ID
				updated = true
			}
			if updated {
				if err := s.roleRepo.Update(ctx, role); err != nil {
					return err
				}
			}
		}

		// Sync group members
		members, err := s.workspaceClient.ListGroupMembers(ctx, g.Email)
		if err != nil {
			log.Printf("Seed: failed to list members of group %s: %v", g.Email, err)
			continue
		}
		for _, m := range members {
			if !strings.EqualFold(m.Type, "USER") {
				continue
			}
			dbID, ok := emailToDBID[m.Email]
			if !ok {
				continue
			}
			u, err := s.userRepo.GetByID(ctx, dbID)
			if err != nil {
				continue
			}
			// Check if user already has the role
			hasRole := false
			for _, r := range u.Roles {
				if r.ID == role.ID {
					hasRole = true
					break
				}
			}
			if !hasRole {
				u.Roles = append(u.Roles, *role)
				if err := s.userRepo.Update(ctx, u); err != nil {
					log.Printf("Seed: failed to assign role %s to user %s: %v", role.Name, m.Email, err)
				}
			}
		}
	}

	log.Printf("Seed: Google Workspace sync complete (%d users, %d groups)", len(users), len(groups))
	return nil
}

// extractManagerEmail finds the manager email from a Google user's Relations field.
func extractManagerEmail(u *admin.User) string {
	rels, ok := u.Relations.([]interface{})
	if !ok {
		return ""
	}
	for _, rel := range rels {
		if m, ok := rel.(map[string]interface{}); ok {
			if t, _ := m["type"].(string); strings.EqualFold(t, "manager") {
				if v, _ := m["value"].(string); v != "" {
					return v
				}
			}
		}
	}
	return ""
}

func (s *SeedService) seedGatekeeperApplication(ctx context.Context) error {
	app, err := s.appRepo.GetByExternalID(ctx, "gatekeeper")
	if err != nil {
		app = &models.Application{
			Name:             "Gatekeeper",
			Description:      "Gatekeeper access control platform",
			AppType:          models.AppTypeCustom,
			ExternalID:       "gatekeeper",
			RequiresApproval: false,
			IsActive:         true,
		}
		if err := s.appRepo.Create(ctx, app); err != nil {
			return err
		}
		log.Printf("Seed: created application %q (id=%s)", app.Name, app.ID)
	} else {
		log.Printf("Seed: application %q already exists (id=%s)", app.Name, app.ID)
	}

	roles := []seedRole{
		{"Gatekeeper User", "Standard user access to Gatekeeper", "", "user", ""},
		{"Gatekeeper Admin", "Administrator access to Gatekeeper", "", "admin", ""},
	}

	var gatekeeperUserRole *models.Role
	for _, sr := range roles {
		existing, err := s.roleRepo.GetByName(ctx, sr.Name)
		if err != nil {
			role := &models.Role{
				ApplicationID: app.ID,
				Name:          sr.Name,
				Description:   sr.Description,
				Permission:    sr.Permission,
				IsActive:      true,
			}
			if err := s.roleRepo.Create(ctx, role); err != nil {
				return err
			}
			log.Printf("Seed: created role %q (id=%s)", role.Name, role.ID)
			if sr.Name == "Gatekeeper User" {
				gatekeeperUserRole = role
			}
		} else {
			updated := false
			if existing.Description != sr.Description {
				existing.Description = sr.Description
				updated = true
			}
			if existing.ApplicationID != app.ID {
				existing.ApplicationID = app.ID
				updated = true
			}
			if existing.Permission != sr.Permission {
				existing.Permission = sr.Permission
				updated = true
			}
			if updated {
				if err := s.roleRepo.Update(ctx, existing); err != nil {
					return err
				}
				log.Printf("Seed: updated role %q (id=%s)", existing.Name, existing.ID)
			} else {
				log.Printf("Seed: role %q already up to date (id=%s)", existing.Name, existing.ID)
			}
			if sr.Name == "Gatekeeper User" {
				gatekeeperUserRole = existing
			}
		}
	}

	// Auto-assign "Gatekeeper User" role to all existing users who don't have it
	if gatekeeperUserRole != nil {
		if err := s.assignGatekeeperUserToAll(ctx, gatekeeperUserRole.ID); err != nil {
			log.Printf("Seed: warning - failed to auto-assign Gatekeeper User role: %v", err)
		}
	}

	return nil
}

// assignGatekeeperUserToAll assigns the Gatekeeper User role to all users who don't have it
func (s *SeedService) assignGatekeeperUserToAll(ctx context.Context, roleID string) error {
	users, _, err := s.userRepo.List(ctx, nil, 1, 10000) // Get all users
	if err != nil {
		return err
	}

	assigned := 0
	for _, user := range users {
		// Check if user already has this role
		hasRole := false
		userRoles, _ := s.roleRepo.GetUserRoles(ctx, user.ID)
		for _, r := range userRoles {
			if r.ID == roleID {
				hasRole = true
				break
			}
		}

		if !hasRole {
			if err := s.roleRepo.AssignToUserBySystem(ctx, user.ID, roleID); err != nil {
				log.Printf("Seed: failed to assign Gatekeeper User to %s: %v", user.Email, err)
				continue
			}
			assigned++
		}
	}

	if assigned > 0 {
		log.Printf("Seed: assigned Gatekeeper User role to %d existing users", assigned)
	}
	return nil
}

func (s *SeedService) seedGitHubApplication(ctx context.Context) error {
	// Check if the GitHub application already exists
	app, err := s.appRepo.GetByExternalID(ctx, s.githubOrg)
	if err != nil {
		// Application doesn't exist, create it
		app = &models.Application{
			Name:             "GitHub",
			Description:      "GitHub organization access for " + s.githubOrg,
			AppType:          models.AppTypeGitHub,
			ExternalID:       s.githubOrg,
			RequiresApproval: true,
			IsActive:         true,
		}
		if err := s.appRepo.Create(ctx, app); err != nil {
			return err
		}
		log.Printf("Seed: created application %q (id=%s)", app.Name, app.ID)
	} else {
		log.Printf("Seed: application %q already exists (id=%s)", app.Name, app.ID)
	}

	// Define the known GitHub team roles
	roles := []seedRole{
		{"data-and-automation-team", "Data and Automation Team", "github_team.data-and-automation-team", "push", "github-data-team"},
		{"dev-interns-team", "Dev Interns Team", "github_team.dev-interns-team", "pull", ""},
		{"dev-team", "Dev Team", "github_team.dev-team", "push", "github-dev-team"},
		{"infra-team", "Infra Team", "github_team.infra-team", "maintain", "github-infra-team"},
		{"product-team", "Product Team", "github_team.product-team", "pull", "github-product-team"},
		{"qa-team", "QA Team", "github_team.qa-team", "push", "github-qa-team"},
		{"security-team", "Security Team", "github_team.security-team", "admin", "github-security-team"},
		{"support-team", "Support Team", "github_team.support-team", "pull", "github-support-team"},
	}

	for _, sr := range roles {
		existing, err := s.roleRepo.GetByName(ctx, sr.Name)
		if err != nil {
			// Role doesn't exist, create it
			role := &models.Role{
				ApplicationID:     app.ID,
				Name:              sr.Name,
				Description:       sr.Description,
				TerraformResource: sr.TerraformResource,
				Permission:        sr.Permission,
				IsActive:          true,
			}
			if err := s.roleRepo.Create(ctx, role); err != nil {
				return err
			}
			log.Printf("Seed: created role %q (id=%s)", role.Name, role.ID)

			// Seed group mapping for this role
			if sr.GroupPrefix != "" && s.domain != "" {
				s.seedGroupMapping(ctx, app.ID, role.ID, sr.GroupPrefix)
			}
		} else {
			// Update description and terraform resource if changed
			updated := false
			if existing.Description != sr.Description {
				existing.Description = sr.Description
				updated = true
			}
			if existing.TerraformResource != sr.TerraformResource {
				existing.TerraformResource = sr.TerraformResource
				updated = true
			}
			if existing.ApplicationID != app.ID {
				existing.ApplicationID = app.ID
				updated = true
			}
			if existing.Permission != sr.Permission {
				existing.Permission = sr.Permission
				updated = true
			}
			if updated {
				if err := s.roleRepo.Update(ctx, existing); err != nil {
					return err
				}
				log.Printf("Seed: updated role %q (id=%s)", existing.Name, existing.ID)
			} else {
				log.Printf("Seed: role %q already up to date (id=%s)", existing.Name, existing.ID)
			}

			// Ensure group mapping exists for existing roles
			if sr.GroupPrefix != "" && s.domain != "" {
				s.seedGroupMapping(ctx, app.ID, existing.ID, sr.GroupPrefix)
			}
		}
	}

	return nil
}

// seedGroupMapping creates a group mapping if one doesn't already exist.
func (s *SeedService) seedGroupMapping(ctx context.Context, appID, roleID, groupPrefix string) {
	if s.mappingRepo == nil {
		return
	}

	groupEmail := fmt.Sprintf("%s@%s", groupPrefix, s.domain)

	// Check if mapping already exists
	existing, err := s.mappingRepo.GetByApplicationRole(ctx, appID, roleID)
	if err == nil && existing != nil {
		if existing.GoogleGroupEmail != groupEmail {
			existing.GoogleGroupEmail = groupEmail
			if err := s.mappingRepo.Update(ctx, existing); err != nil {
				log.Printf("Seed: failed to update group mapping for role %s: %v", roleID, err)
			} else {
				log.Printf("Seed: updated group mapping -> %s", groupEmail)
			}
		}
		return
	}

	mapping := &models.ApplicationGroupMapping{
		ApplicationID:    appID,
		RoleID:           roleID,
		GoogleGroupEmail: groupEmail,
	}
	if err := s.mappingRepo.Create(ctx, mapping); err != nil {
		log.Printf("Seed: failed to create group mapping %s: %v", groupEmail, err)
	} else {
		log.Printf("Seed: created group mapping %s (id=%s)", groupEmail, mapping.ID)
	}
}
