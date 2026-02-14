package github

import (
	"context"
	"fmt"
	"net/http"

	"github.com/google/go-github/v57/github"
	"golang.org/x/oauth2"
)

// Client wraps the GitHub API client with Gatekeeper-specific operations.
type Client struct {
	client *github.Client
	org    string
}

// Config holds GitHub client configuration.
type Config struct {
	Token string
	Org   string
}

// NewClient creates a new GitHub client.
func NewClient(cfg *Config) *Client {
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: cfg.Token},
	)
	tc := oauth2.NewClient(context.Background(), ts)

	return &Client{
		client: github.NewClient(tc),
		org:    cfg.Org,
	}
}

// RemoveOrgMember removes a user from the organization.
func (c *Client) RemoveOrgMember(ctx context.Context, org, username string) error {
	if org == "" {
		org = c.org
	}

	resp, err := c.client.Organizations.RemoveMember(ctx, org, username)
	if err != nil {
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			// User is not a member, which is fine
			return nil
		}
		return fmt.Errorf("failed to remove org member %s: %w", username, err)
	}

	return nil
}

// RemoveTeamMember removes a user from a specific team.
func (c *Client) RemoveTeamMember(ctx context.Context, org, teamSlug, username string) error {
	if org == "" {
		org = c.org
	}

	resp, err := c.client.Teams.RemoveTeamMembershipBySlug(ctx, org, teamSlug, username)
	if err != nil {
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			// User is not a team member, which is fine
			return nil
		}
		return fmt.Errorf("failed to remove team member %s from %s: %w", username, teamSlug, err)
	}

	return nil
}

// AddTeamMember adds a user to a team.
func (c *Client) AddTeamMember(ctx context.Context, org, teamSlug, username string, role string) error {
	if org == "" {
		org = c.org
	}

	opts := &github.TeamAddTeamMembershipOptions{
		Role: role, // "member" or "maintainer"
	}

	_, _, err := c.client.Teams.AddTeamMembershipBySlug(ctx, org, teamSlug, username, opts)
	if err != nil {
		return fmt.Errorf("failed to add team member %s to %s: %w", username, teamSlug, err)
	}

	return nil
}

// GetTeamMembership checks if a user is a member of a team.
func (c *Client) GetTeamMembership(ctx context.Context, org, teamSlug, username string) (*github.Membership, error) {
	if org == "" {
		org = c.org
	}

	membership, resp, err := c.client.Teams.GetTeamMembershipBySlug(ctx, org, teamSlug, username)
	if err != nil {
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			return nil, nil // Not a member
		}
		return nil, fmt.Errorf("failed to get team membership: %w", err)
	}

	return membership, nil
}

// ListTeams lists all teams in the organization.
func (c *Client) ListTeams(ctx context.Context, org string) ([]*github.Team, error) {
	if org == "" {
		org = c.org
	}

	var allTeams []*github.Team
	opts := &github.ListOptions{PerPage: 100}

	for {
		teams, resp, err := c.client.Teams.ListTeams(ctx, org, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to list teams: %w", err)
		}

		allTeams = append(allTeams, teams...)

		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allTeams, nil
}

// ListTeamMembers lists all members of a team.
func (c *Client) ListTeamMembers(ctx context.Context, org, teamSlug string) ([]*github.User, error) {
	if org == "" {
		org = c.org
	}

	var allMembers []*github.User
	opts := &github.TeamListTeamMembersOptions{
		ListOptions: github.ListOptions{PerPage: 100},
	}

	for {
		members, resp, err := c.client.Teams.ListTeamMembersBySlug(ctx, org, teamSlug, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to list team members: %w", err)
		}

		allMembers = append(allMembers, members...)

		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allMembers, nil
}

// GetUser gets information about a GitHub user.
func (c *Client) GetUser(ctx context.Context, username string) (*github.User, error) {
	user, _, err := c.client.Users.Get(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("failed to get user %s: %w", username, err)
	}
	return user, nil
}

// IsOrgMember checks if a user is a member of the organization.
func (c *Client) IsOrgMember(ctx context.Context, org, username string) (bool, error) {
	if org == "" {
		org = c.org
	}

	isMember, _, err := c.client.Organizations.IsMember(ctx, org, username)
	if err != nil {
		return false, fmt.Errorf("failed to check org membership: %w", err)
	}

	return isMember, nil
}

// SyncTeamMembership ensures the user has exactly the specified team memberships.
// Adds missing memberships and removes extra ones.
func (c *Client) SyncTeamMembership(ctx context.Context, org, username string, desiredTeams []string) error {
	if org == "" {
		org = c.org
	}

	// Get all teams
	allTeams, err := c.ListTeams(ctx, org)
	if err != nil {
		return err
	}

	// Build map of desired teams
	desiredMap := make(map[string]bool)
	for _, t := range desiredTeams {
		desiredMap[t] = true
	}

	// Check each team
	for _, team := range allTeams {
		teamSlug := team.GetSlug()
		membership, err := c.GetTeamMembership(ctx, org, teamSlug, username)
		if err != nil {
			continue
		}

		isMember := membership != nil
		shouldBeMember := desiredMap[teamSlug]

		if shouldBeMember && !isMember {
			// Add to team
			if err := c.AddTeamMember(ctx, org, teamSlug, username, "member"); err != nil {
				return err
			}
		} else if !shouldBeMember && isMember {
			// Remove from team
			if err := c.RemoveTeamMember(ctx, org, teamSlug, username); err != nil {
				return err
			}
		}
	}

	return nil
}
