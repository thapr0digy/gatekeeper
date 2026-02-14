# GitHub Module Outputs

output "repositories" {
  description = "Map of created repositories with their details"
  value = {
    for name, repo in github_repository.repos : name => {
      id         = repo.repo_id
      name       = repo.name
      full_name  = repo.full_name
      html_url   = repo.html_url
      ssh_url    = repo.ssh_clone_url
      clone_url  = repo.http_clone_url
      visibility = repo.visibility
    }
  }
}

output "repository_names" {
  description = "List of created repository names"
  value       = [for name, repo in github_repository.repos : repo.name]
}

output "teams" {
  description = "Map of created GitHub teams with their IDs and slugs"
  value = {
    for name, team in local.all_teams : name => {
      id          = team.id
      node_id     = team.node_id
      slug        = team.slug
      name        = team.name
      description = team.description
      privacy     = team.privacy
    }
  }
}

output "team_ids" {
  description = "Map of role names to GitHub team IDs"
  value = {
    for name, team in local.all_teams : name => team.id
  }
}

output "team_slugs" {
  description = "Map of role names to GitHub team slugs"
  value = {
    for name, team in local.all_teams : name => team.slug
  }
}

output "organization_id" {
  description = "The GitHub organization ID"
  value       = data.github_organization.org.id
}

output "membership_count" {
  description = "Number of team memberships managed"
  value       = length(github_team_membership.members) + length(github_team_membership.maintainers)
}

output "repository_access_count" {
  description = "Number of repository access rules managed"
  value       = length(github_team_repository.access)
}

# GitHub teams formatted for Gatekeeper terraform sync service
output "github_teams" {
  description = "GitHub teams formatted for Gatekeeper sync"
  value = {
    for name, team in local.all_teams : name => {
      id               = tostring(team.id)
      name             = team.name
      description      = team.description
      external_id      = tostring(team.id)
      terraform_key    = name
      parent_team_id   = try(github_team.parent_roles[var.roles[name].parent_team].id, null)
    }
  }
}
