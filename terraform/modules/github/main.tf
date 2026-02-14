# GitHub Role Management Module
# This module manages GitHub teams (roles) and user memberships

terraform {
  required_providers {
    github = {
      source  = "integrations/github"
      version = "~> 6.0"
    }
  }
}

provider "github" {
  owner = var.github_owner
  token = var.github_token
}

# Data source to get organization info
data "github_organization" "org" {
  name = var.github_owner
}

# Create repositories
resource "github_repository" "repos" {
  for_each = var.repositories

  name                   = each.key
  description            = each.value.description
  visibility             = each.value.visibility
  has_issues             = each.value.has_issues
  has_projects           = each.value.has_projects
  has_wiki               = each.value.has_wiki
  allow_merge_commit     = each.value.allow_merge_commit
  allow_squash_merge     = each.value.allow_squash_merge
  allow_rebase_merge     = each.value.allow_rebase_merge
  delete_branch_on_merge = each.value.delete_branch_on_merge
  auto_init              = each.value.auto_init
  gitignore_template     = each.value.gitignore_template
  license_template       = each.value.license_template
  archived               = each.value.archived
  topics                 = each.value.topics
}

# Separate parent teams (no parent_team) from child teams (has parent_team)
locals {
  parent_teams = {
    for name, config in var.roles : name => config
    if config.parent_team == null
  }

  child_teams = {
    for name, config in var.roles : name => config
    if config.parent_team != null
  }
}

# Create parent teams first (teams without a parent)
resource "github_team" "parent_roles" {
  for_each = local.parent_teams

  name        = each.key
  description = each.value.description
  privacy     = each.value.privacy
}

# Create child teams (teams with a parent) - depends on parent teams
resource "github_team" "child_roles" {
  for_each = local.child_teams

  name           = each.key
  description    = each.value.description
  privacy        = each.value.privacy
  parent_team_id = github_team.parent_roles[each.value.parent_team].id
}

# Combined map of all teams for easy lookup
locals {
  all_teams = merge(github_team.parent_roles, github_team.child_roles)
}

# Assign repository access to teams
resource "github_team_repository" "access" {
  for_each = {
    for item in flatten([
      for role_name, repos in var.repository_access : [
        for repo in repos : {
          key        = "${role_name}-${repo.repository}"
          team_id    = local.all_teams[role_name].id
          repository = repo.repository
          permission = repo.permission
        }
      ]
    ]) : item.key => item
  }

  team_id    = each.value.team_id
  repository = each.value.repository
  permission = each.value.permission

  depends_on = [github_repository.repos]
}

# Flatten user role assignments into individual membership resources
locals {
  # Create a flat list of user-role pairs
  user_role_pairs = flatten([
    for username, roles in var.user_role_assignments : [
      for role in roles : {
        key      = "${username}-${role}"
        username = username
        role     = role
      }
    ]
  ])

  # Create a flat list of maintainer-role pairs
  maintainer_role_pairs = flatten([
    for role, maintainers in var.team_maintainers : [
      for username in maintainers : {
        key      = "${username}-${role}-maintainer"
        username = username
        role     = role
      }
    ]
  ])
}

# Add users as team members
resource "github_team_membership" "members" {
  for_each = {
    for pair in local.user_role_pairs : pair.key => pair
  }

  team_id  = local.all_teams[each.value.role].id
  username = each.value.username
  role     = "member"
}

# Add maintainers to teams
resource "github_team_membership" "maintainers" {
  for_each = {
    for pair in local.maintainer_role_pairs : pair.key => pair
  }

  team_id  = local.all_teams[each.value.role].id
  username = each.value.username
  role     = "maintainer"
}
