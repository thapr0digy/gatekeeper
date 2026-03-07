# Design: `lindosecurity/terraform` Repository — COMPLETED

> **Status:** Implemented. GCS backend used instead of Terraform Cloud.

## Overview

Separate repository for managing infrastructure resources across GitHub, GCP, and DigitalOcean via Terraform. GitHub Actions runs plan on PRs and auto-applies on merge to main. After apply, notifies Gatekeeper via webhook so it can sync the provisioned resources.

## Repository Structure

```
lindosecurity/terraform/
├── .github/
│   └── workflows/
│       └── terraform.yml          # Single workflow, path-based detection
├── modules/                       # Shared reusable modules
│   ├── github/                    # Teams, repos, memberships
│   ├── gcp/                       # Cloud Identity groups (data sources)
│   └── digitalocean/              # Projects, tags, access
├── github/
│   └── prod/                      # Only environment
│       ├── main.tf                # cloud block → workspace "github-prod"
│       ├── variables.tf
│       ├── outputs.tf
│       └── terraform.tfvars
├── gcp/
│   ├── dev/
│   ├── staging/
│   └── prod/
├── digitalocean/
│   ├── dev/
│   ├── staging/
│   └── prod/
└── README.md
```

### Key Decisions

- **Per-provider directories** with per-environment subdirectories. Not all providers have all environments (GitHub is prod-only; GCP and DO have dev/staging/prod).
- **Each environment directory** is a self-contained terraform root with a `cloud` block pointing to its Terraform Cloud workspace.
- **Modules** are shared at the top level and referenced via relative paths (`../../modules/github`).

## State Management

- **Terraform Cloud** (CLI-driven workflow) stores state and handles locking.
- **`cloud` block** (not `remote` backend) in each environment's `main.tf`.
- **One TFC workspace per provider/environment**: `github-prod`, `gcp-dev`, `gcp-staging`, `gcp-prod`, `digitalocean-dev`, `digitalocean-staging`, `digitalocean-prod`.
- **Organization**: `lindosecurity`

## GitHub Actions Workflow

### Triggers

- **Pull Request** → `terraform plan` for changed directories (review before merge)
- **Push to main** → `terraform apply -auto-approve` for changed directories

### Change Detection

Uses `github-script` to detect which provider/environment directories changed:

- **On PR**: Calls `GET /repos/{owner}/{repo}/pulls/{pull_number}/files` to get changed file paths
- **On merge**: Uses `compareCommitsWithBasehead` with `before...after` SHAs

Extracts unique `provider/environment` directories from changed paths and feeds into a dynamic job matrix.

### Apply Flow

For each changed provider/environment directory:

1. Checkout code
2. Setup Terraform CLI with TFC credentials (`TF_API_TOKEN`)
3. `terraform init`
4. `terraform apply -auto-approve`
5. If `NOTIFY_GATEKEEPER=true` for that directory: capture `terraform output -json` and POST to Gatekeeper webhook

### Gatekeeper Webhook Notification

- **Endpoint**: `${GATEKEEPER_URL}/api/v1/admin/integrations/sync/webhook`
- **Auth**: `X-Webhook-Secret` header with shared secret
- **Body**: `terraform output -json` (full outputs object)
- **Config**: Per-directory flag in workflow, currently only `github/prod` is enabled
- **Failure handling**: Logged as warning, does not fail the workflow

### Secrets

**Repo-level** (shared):
- `TF_API_TOKEN` — Terraform Cloud API token
- `GATEKEEPER_URL` — Base domain (e.g. `https://gatekeeper.lindosecurity.com`)
- `TERRAFORM_WEBHOOK_SECRET` — Shared secret for Gatekeeper webhook

**GitHub Environments** (per provider/env):
- `github-prod` → `TF_VAR_github_token`
- `gcp-dev`, `gcp-staging`, `gcp-prod` → `GOOGLE_CREDENTIALS`
- `digitalocean-dev`, `digitalocean-staging`, `digitalocean-prod` → `TF_VAR_do_token`

## Error Handling

- **Apply failure**: Workflow fails, GitHub sends normal failure notification. No webhook call.
- **Webhook failure**: Logged as warning, does not fail the workflow (Gatekeeper downtime shouldn't block infra deploys).
- **No changes detected**: Workflow exits early with skip message.

## Modules

Migrated from `gatekeeper/terraform/modules/` with no functional changes:

- **github**: Creates teams, repositories, team memberships, repo access. Outputs `github_teams` for Gatekeeper sync.
- **gcp**: Read-only data sources for existing Google Workspace groups. IT manages groups directly.
- **digitalocean**: Creates projects, tags. Team membership tracking for external invitation system.

## Future Action Items

1. **Terraform the GitHub Environments** — IaC for the repo's environment secrets and protection rules
2. **Atlantis integration** — Replace GitHub Actions apply with Atlantis (`atlantis apply` as PR comment after approval)
3. **GCP/DO Gatekeeper sync** — Add sync handlers to Gatekeeper's webhook for GCP and DO outputs
4. **PR plan comments** — Post `terraform plan` output as PR comment (pre-Atlantis)
