# Digital Ocean - Development Environment

module "digitalocean" {
  source = "../../modules/digitalocean"

  do_token = var.do_token

  # Team Definitions - Excluding product and support teams
  teams = {
    "data-and-automation-team" = {
      description = "Data and Automation Team"
    }
    "dev-interns-team" = {
      description = "Dev Interns Team"
    }
    "dev-team" = {
      description = "Dev Team"
    }
    "infra-team" = {
      description = "Infra Team"
    }
    "qa-team" = {
      description = "QA Team"
    }
    "security-team" = {
      description = "Security Team"
    }
  }

  # Project Definitions
  projects = {
    "gatekeeper" = {
      description = "Gatekeeper Access Control Platform"
      purpose     = "Service or API"
      environment = "Development"
    }
    "gatekeeper-staging" = {
      description = "Gatekeeper Staging Environment"
      purpose     = "Service or API"
      environment = "Staging"
    }
    "gatekeeper-production" = {
      description = "Gatekeeper Production Environment"
      purpose     = "Service or API"
      environment = "Production"
    }
    "shared-infrastructure" = {
      description = "Shared Infrastructure Resources"
      purpose     = "Operational / Developer tooling"
      environment = "Production"
    }
    "data-pipelines" = {
      description = "Data Pipeline Resources"
      purpose     = "Service or API"
      environment = "Production"
    }
  }

  # Team Project Access
  # Maps which teams can access which projects
  team_project_access = {
    "data-and-automation-team" = [
      "data-pipelines",
      "gatekeeper",
      "gatekeeper-staging"
    ]
    "dev-interns-team" = [
      "gatekeeper"
    ]
    "dev-team" = [
      "gatekeeper",
      "gatekeeper-staging",
      "gatekeeper-production"
    ]
    "infra-team" = [
      "gatekeeper",
      "gatekeeper-staging",
      "gatekeeper-production",
      "shared-infrastructure",
      "data-pipelines"
    ]
    "qa-team" = [
      "gatekeeper",
      "gatekeeper-staging"
    ]
    "security-team" = [
      "gatekeeper",
      "gatekeeper-staging",
      "gatekeeper-production",
      "shared-infrastructure",
      "data-pipelines"
    ]
  }

  # User Team Assignments - Managed by Gatekeeper application
  user_team_assignments = var.do_user_team_assignments

  # Team Admins
  team_admins = var.do_team_admins
}

# Outputs
output "do_projects" {
  description = "Created Digital Ocean projects"
  value       = module.digitalocean.projects
}

output "do_team_tags" {
  description = "Team tags for resource organization"
  value       = module.digitalocean.team_tags
}

output "do_team_project_access" {
  description = "Team project access mapping"
  value       = module.digitalocean.team_project_access
}

output "do_membership_summary" {
  description = "Summary of DO team memberships"
  value       = module.digitalocean.membership_summary
}
