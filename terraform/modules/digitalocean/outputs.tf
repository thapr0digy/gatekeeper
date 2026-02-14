# Digital Ocean Module Outputs

output "projects" {
  description = "Map of created Digital Ocean projects"
  value = {
    for name, project in digitalocean_project.projects : name => {
      id          = project.id
      name        = project.name
      description = project.description
      environment = project.environment
      created_at  = project.created_at
    }
  }
}

output "project_ids" {
  description = "Map of project names to IDs"
  value = {
    for name, project in digitalocean_project.projects : name => project.id
  }
}

output "team_tags" {
  description = "Map of team names to their DO tags"
  value = {
    for name, tag in digitalocean_tag.teams : name => {
      id   = tag.id
      name = tag.name
    }
  }
}

output "team_tag_names" {
  description = "List of team tag names for use in resource tagging"
  value = [for name, tag in digitalocean_tag.teams : tag.name]
}

output "team_project_access" {
  description = "Map of which teams have access to which projects"
  value       = var.team_project_access
}

output "membership_summary" {
  description = "Summary of team memberships to be managed"
  value = {
    total_members = length(local.user_team_pairs)
    total_admins  = length(local.admin_team_pairs)
    teams         = keys(var.teams)
  }
}
