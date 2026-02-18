# GCP Module Outputs

output "groups" {
  description = "Map of Cloud Identity groups with their details"
  value = {
    for name, group in data.googleworkspace_group.teams : name => {
      id    = group.id
      email = group.email
      name  = group.name
    }
  }
}

output "group_emails" {
  description = "Map of team names to group email addresses"
  value = {
    for name, group in data.googleworkspace_group.teams : name => group.email
  }
}

output "group_ids" {
  description = "Map of team names to group IDs"
  value = {
    for name, group in data.googleworkspace_group.teams : name => group.id
  }
}

output "google_workspace_groups" {
  description = "Google Workspace groups formatted for Gatekeeper sync service"
  value = {
    for name, group in data.googleworkspace_group.teams : name => {
      id            = group.id
      email         = group.email
      name          = group.name
      description   = group.description
      terraform_key = name
    }
  }
}
