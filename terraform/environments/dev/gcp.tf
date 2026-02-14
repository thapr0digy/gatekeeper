# GCP Cloud Identity Groups - Development Environment

module "gcp_groups" {
  source = "../../modules/gcp"

  customer_id = var.gcp_customer_id
  domain      = var.gcp_domain

  # Team Definitions - Same teams as GitHub for consistency
  teams = {
    "data-and-automation-team" = {
      description  = "Data and Automation Team"
      display_name = "Data and Automation Team"
    }
    "dev-interns-team" = {
      description  = "Dev Interns Team"
      display_name = "Dev Interns Team"
    }
    "dev-team" = {
      description  = "Dev Team"
      display_name = "Dev Team"
    }
    "infra-team" = {
      description  = "Infra Team"
      display_name = "Infra Team"
    }
    "product-team" = {
      description  = "Product Team"
      display_name = "Product Team"
    }
    "qa-team" = {
      description  = "QA Team"
      display_name = "QA Team"
    }
    "security-team" = {
      description  = "Security Team"
      display_name = "Security Team"
    }
    "support-team" = {
      description  = "Support Team"
      display_name = "Support Team"
    }
  }

  # User Team Assignments - Managed by Gatekeeper application
  user_team_assignments = var.gcp_user_team_assignments

  # Team Managers
  team_managers = var.gcp_team_managers
}

# Outputs
output "gcp_groups" {
  description = "Created GCP Cloud Identity groups"
  value       = module.gcp_groups.groups
}

output "gcp_group_emails" {
  description = "Group email addresses"
  value       = module.gcp_groups.group_emails
}

output "gcp_membership_count" {
  description = "Number of group memberships managed"
  value       = module.gcp_groups.membership_count
}
