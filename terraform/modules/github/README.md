# GitHub Role Management Module

This Terraform module manages GitHub organization teams and user memberships for role-based access control.

## Overview

The module creates a role-based access control system where:
- **Roles** are implemented as GitHub Teams
- **Role assignments** are implemented as Team Memberships
- **Repository access** is managed through Team Repository permissions

## Usage

```hcl
module "github_roles" {
  source = "../../modules/github"

  github_owner = "your-org"
  github_token = var.github_token

  # Define roles (teams)
  roles = {
    "engineering" = {
      description = "Engineering team"
      privacy     = "closed"
    }
    "engineering-backend" = {
      description = "Backend team"
      privacy     = "closed"
      parent_team = "engineering"  # Nested under engineering
    }
  }

  # Define repository access per role
  repository_access = {
    "engineering-backend" = [
      { repository = "api-service", permission = "push" }
    ]
  }

  # Assign users to roles
  user_role_assignments = {
    "johndoe" = ["engineering", "engineering-backend"]
  }
}
```

## Role Hierarchy

Roles can be nested using the `parent_team` attribute, creating a hierarchy:

```
engineering (parent)
├── engineering-backend
├── engineering-frontend
├── engineering-platform
└── engineering-security
```

Users in child teams automatically inherit access from parent teams.

## Permission Levels

GitHub repository permissions:
- `pull` - Read-only access
- `triage` - Read + manage issues/PRs
- `push` - Read + write access
- `maintain` - Push + manage repo settings
- `admin` - Full administrative access

## Integration with Gatekeeper

This module is designed to be driven by the Gatekeeper application:

1. **Access Request Approved** → Gatekeeper updates `user_role_assignments`
2. **Employee Terminated** → Gatekeeper removes user from all roles
3. **Terraform Apply** → Changes are applied to GitHub

### Generating tfvars from Gatekeeper

The Gatekeeper backend generates a `terraform.tfvars` file with current assignments:

```bash
# Triggered by Gatekeeper on access changes
cd terraform/environments/prod
terraform apply -auto-approve
```

## Variables

| Name | Description | Type | Required |
|------|-------------|------|----------|
| `github_owner` | GitHub organization name | string | yes |
| `github_token` | GitHub PAT with `admin:org` scope | string | yes |
| `roles` | Map of role definitions | map(object) | no |
| `repository_access` | Map of role → repository permissions | map(list) | no |
| `user_role_assignments` | Map of username → roles | map(list(string)) | no |
| `team_maintainers` | Map of role → maintainer usernames | map(list(string)) | no |

## Outputs

| Name | Description |
|------|-------------|
| `teams` | Map of created teams with metadata |
| `team_ids` | Map of role names to team IDs |
| `team_slugs` | Map of role names to team slugs |
| `membership_count` | Total memberships managed |

## State Management

Use remote state for production:

```hcl
terraform {
  backend "s3" {
    bucket = "gatekeeper-terraform-state"
    key    = "prod/github/terraform.tfstate"
    region = "us-east-1"
  }
}
```

## Security Considerations

1. **Token Security**: Never commit `github_token`. Use environment variables:
   ```bash
   export TF_VAR_github_token="ghp_xxxx"
   ```

2. **State Security**: Terraform state contains sensitive data. Use encrypted remote state.

3. **Access Auditing**: All changes are tracked in Terraform state and GitHub audit logs.
