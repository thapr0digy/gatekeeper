# Digital Ocean Team and Project Management Module
# This module manages DO teams, projects, and access

terraform {
  required_providers {
    digitalocean = {
      source  = "digitalocean/digitalocean"
      version = "~> 2.0"
    }
  }
}

provider "digitalocean" {
  token = var.do_token
}

# Create projects
resource "digitalocean_project" "projects" {
  for_each = var.projects

  name        = each.key
  description = each.value.description
  purpose     = each.value.purpose
  environment = each.value.environment
}

# Note: Digital Ocean's team management through Terraform is limited.
# Teams are managed at the account level through the DO control panel.
# This module focuses on project-based access control.

# For team-based access, we use project membership and tagging strategies.
# Resources can be tagged with team names for organization.

# Create tags for each team (used to organize resources by team)
resource "digitalocean_tag" "teams" {
  for_each = var.teams

  name = "team:${each.key}"
}

# Locals for flattening assignments
locals {
  # Flatten user-team pairs for tracking
  user_team_pairs = flatten([
    for email, teams in var.user_team_assignments : [
      for team in teams : {
        key   = "${email}-${team}"
        email = email
        team  = team
      }
    ]
  ])

  # Flatten admin-team pairs
  admin_team_pairs = flatten([
    for team, admins in var.team_admins : [
      for email in admins : {
        key   = "${email}-${team}-admin"
        email = email
        team  = team
      }
    ]
  ])

  # Create a map of team -> project access for reference
  team_project_map = var.team_project_access
}

# Output team membership data for use by invitation system
# Note: DO doesn't support programmatic team member management via Terraform
# This data can be used by an external system to send invitations
output "pending_invitations" {
  description = "Users to invite to teams (managed externally)"
  value = {
    members = {
      for pair in local.user_team_pairs : pair.key => {
        email = pair.email
        team  = pair.team
        role  = "member"
      }
    }
    admins = {
      for pair in local.admin_team_pairs : pair.key => {
        email = pair.email
        team  = pair.team
        role  = "admin"
      }
    }
  }
}
