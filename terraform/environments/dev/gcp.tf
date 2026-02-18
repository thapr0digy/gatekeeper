# GCP Cloud Identity Groups - Development Environment
# Groups are read-only data sources — IT manages groups directly in Google Workspace.

module "gcp_groups" {
  source = "../../modules/gcp"

  customer_id = var.gcp_customer_id
  domain      = var.gcp_domain

  # Team Definitions - Same teams as GitHub for consistency
  # These look up existing groups; IT must create them in Google Workspace first.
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
}

# Outputs
output "google_workspace_groups" {
  description = "Google Workspace groups (read-only data sources)"
  value       = module.gcp_groups.google_workspace_groups
}

output "gcp_group_emails" {
  description = "Group email addresses"
  value       = module.gcp_groups.group_emails
}
