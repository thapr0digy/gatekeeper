package handlers

import (
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/yourorg/gatekeeper/internal/repositories"
	"github.com/yourorg/gatekeeper/pkg/response"
)

// GroupScriptsHandler generates gcloud commands for managing Google Workspace groups.
type GroupScriptsHandler struct {
	mappingRepo repositories.ApplicationGroupMappingRepository
	domain      string
}

// NewGroupScriptsHandler creates a new GroupScriptsHandler.
func NewGroupScriptsHandler(
	mappingRepo repositories.ApplicationGroupMappingRepository,
	domain string,
) *GroupScriptsHandler {
	return &GroupScriptsHandler{
		mappingRepo: mappingRepo,
		domain:      domain,
	}
}

// GroupInfo represents a Google Workspace group for script generation.
type GroupInfo struct {
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
	AppName     string `json:"app_name"`
	RoleName    string `json:"role_name"`
}

// GroupScriptsResponse contains all generated gcloud commands.
type GroupScriptsResponse struct {
	Domain  string      `json:"domain"`
	Groups  []GroupInfo `json:"groups"`
	Scripts struct {
		Create   string `json:"create"`
		Verify   string `json:"verify"`
		Rollback string `json:"rollback"`
	} `json:"scripts"`
}

// GetScripts handles GET /api/v1/admin/group-scripts.
func (h *GroupScriptsHandler) GetScripts(w http.ResponseWriter, r *http.Request) {
	mappings, err := h.mappingRepo.ListAll(r.Context())
	if err != nil {
		response.InternalServerError(w, "failed to list group mappings")
		return
	}

	// Deduplicate groups by email
	seen := make(map[string]bool)
	var groups []GroupInfo
	for _, m := range mappings {
		if seen[m.GoogleGroupEmail] {
			continue
		}
		seen[m.GoogleGroupEmail] = true

		appName := m.GoogleGroupEmail
		roleName := ""
		if m.Application != nil {
			appName = m.Application.Name
		}
		if m.Role != nil {
			roleName = m.Role.Name
		}

		displayName := formatDisplayName(m.GoogleGroupEmail)
		description := fmt.Sprintf("%s - %s access", appName, roleName)

		groups = append(groups, GroupInfo{
			Email:       m.GoogleGroupEmail,
			DisplayName: displayName,
			Description: description,
			AppName:     appName,
			RoleName:    roleName,
		})
	}

	sort.Slice(groups, func(i, j int) bool {
		return groups[i].Email < groups[j].Email
	})

	resp := GroupScriptsResponse{
		Domain: h.domain,
		Groups: groups,
	}

	resp.Scripts.Create = h.generateCreateScript(groups)
	resp.Scripts.Verify = h.generateVerifyScript(groups)
	resp.Scripts.Rollback = h.generateRollbackScript(groups)

	response.Success(w, resp)
}

func (h *GroupScriptsHandler) generateCreateScript(groups []GroupInfo) string {
	if len(groups) == 0 {
		return "# No groups configured yet.\n# Add application group mappings first."
	}

	var b strings.Builder
	b.WriteString("#!/bin/bash\n")
	b.WriteString("# Create Google Workspace groups for application access\n")
	fmt.Fprintf(&b, "# Domain: %s\n", h.domain)
	b.WriteString("# Prerequisites: gcloud auth login\n\n")
	b.WriteString("set -e\n\n")

	for _, g := range groups {
		fmt.Fprintf(&b, "# %s\n", g.Description)
		fmt.Fprintf(&b, "gcloud identity groups create \"%s\" \\\n", g.Email)
		fmt.Fprintf(&b, "    --display-name=\"%s\" \\\n", g.DisplayName)
		fmt.Fprintf(&b, "    --description=\"%s\" \\\n", g.Description)
		b.WriteString("    --labels=\"cloudidentity.googleapis.com/groups.discussion_forum\" \\\n")
		fmt.Fprintf(&b, "    && echo \"  Created: %s\" \\\n", g.Email)
		fmt.Fprintf(&b, "    || echo \"  Skipped (may already exist): %s\"\n\n", g.Email)
	}

	b.WriteString("echo \"Group creation complete.\"\n")
	return b.String()
}

func (h *GroupScriptsHandler) generateVerifyScript(groups []GroupInfo) string {
	if len(groups) == 0 {
		return "# No groups configured yet."
	}

	var b strings.Builder
	b.WriteString("#!/bin/bash\n")
	b.WriteString("# Verify Google Workspace groups exist\n")
	fmt.Fprintf(&b, "# Domain: %s\n\n", h.domain)
	b.WriteString("set -e\n\n")
	b.WriteString("found=0\nmissing=0\n\n")

	for _, g := range groups {
		fmt.Fprintf(&b, "echo -n \"  %s ... \"\n", g.Email)
		fmt.Fprintf(&b, "if gcloud identity groups describe \"%s\" --quiet >/dev/null 2>&1; then\n", g.Email)
		b.WriteString("    echo \"EXISTS\"\n")
		b.WriteString("    ((found++))\n")
		b.WriteString("else\n")
		b.WriteString("    echo \"NOT FOUND\"\n")
		b.WriteString("    ((missing++))\n")
		b.WriteString("fi\n\n")
	}

	b.WriteString("echo \"==================================================\"\n")
	b.WriteString("echo \"Found: ${found}  Missing: ${missing}\"\n")
	return b.String()
}

func (h *GroupScriptsHandler) generateRollbackScript(groups []GroupInfo) string {
	if len(groups) == 0 {
		return "# No groups configured yet."
	}

	var b strings.Builder
	b.WriteString("#!/bin/bash\n")
	b.WriteString("# Emergency rollback: remove all members from access groups\n")
	b.WriteString("# WARNING: This revokes access for all users in these groups!\n\n")
	b.WriteString("set -e\n\n")
	b.WriteString("echo \"WARNING: This will remove ALL members from the following groups!\"\n")

	for _, g := range groups {
		fmt.Fprintf(&b, "echo \"  - %s\"\n", g.Email)
	}

	b.WriteString("\nread -p \"Type 'yes' to continue: \" confirm\n")
	b.WriteString("if [ \"$confirm\" != \"yes\" ]; then\n")
	b.WriteString("    echo \"Cancelled.\"\n")
	b.WriteString("    exit 0\n")
	b.WriteString("fi\n\n")

	for _, g := range groups {
		fmt.Fprintf(&b, "echo \"Processing: %s\"\n", g.Email)
		b.WriteString("members=$(gcloud identity groups memberships list \\\n")
		fmt.Fprintf(&b, "    --group-email=\"%s\" \\\n", g.Email)
		b.WriteString("    --format=\"value(preferredMemberKey.id)\" 2>/dev/null || echo \"\")\n\n")
		b.WriteString("if [ -z \"$members\" ]; then\n")
		b.WriteString("    echo \"  No members or group not found\"\n")
		b.WriteString("else\n")
		b.WriteString("    echo \"$members\" | while read -r member; do\n")
		b.WriteString("        if [ -n \"$member\" ]; then\n")
		b.WriteString("            echo \"  Removing: ${member}\"\n")
		b.WriteString("            gcloud identity groups memberships delete \\\n")
		fmt.Fprintf(&b, "                --group-email=\"%s\" \\\n", g.Email)
		b.WriteString("                --member-email=\"${member}\" \\\n")
		b.WriteString("                --quiet 2>/dev/null \\\n")
		b.WriteString("                || echo \"    Failed to remove ${member}\"\n")
		b.WriteString("        fi\n")
		b.WriteString("    done\n")
		b.WriteString("fi\n\n")
	}

	b.WriteString("echo \"Rollback complete.\"\n")
	return b.String()
}

// formatDisplayName converts "github-dev-team@domain.com" to "GitHub Dev Team".
func formatDisplayName(email string) string {
	local := strings.Split(email, "@")[0]
	parts := strings.Split(local, "-")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}
