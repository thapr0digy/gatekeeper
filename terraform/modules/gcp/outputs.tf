# GCP Module Outputs

output "groups" {
  description = "Map of created Cloud Identity groups with their details"
  value = {
    for name, group in googleworkspace_group.teams : name => {
      id    = group.id
      email = group.email
      name  = group.name
    }
  }
}

output "group_emails" {
  description = "Map of team names to group email addresses"
  value = {
    for name, group in googleworkspace_group.teams : name => group.email
  }
}

output "group_ids" {
  description = "Map of team names to group IDs"
  value = {
    for name, group in googleworkspace_group.teams : name => group.id
  }
}

output "membership_count" {
  description = "Number of group memberships managed"
  value       = length(googleworkspace_group_member.members) + length(googleworkspace_group_member.managers)
}
