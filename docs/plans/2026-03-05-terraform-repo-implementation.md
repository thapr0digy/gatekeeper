# Terraform Repository Implementation Plan — COMPLETED

> **Status:** Implemented. Repository live at `lindosecurity/terraform` with apps/, modules/, and GitHub Actions CI/CD.

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Create the `lindosecurity/terraform` repository with per-provider directory structure, Terraform Cloud state management, and GitHub Actions CI/CD.

**Architecture:** Per-provider directories (github/, gcp/, digitalocean/) each with per-environment subdirectories. Shared modules at top level. Single GitHub Actions workflow with path-based change detection using github-script. Terraform Cloud CLI-driven workspaces for state/locking.

**Tech Stack:** Terraform, Terraform Cloud, GitHub Actions, github-script

**Design Doc:** `docs/plans/2026-03-05-terraform-repo-design.md`

**Source Material:** Existing modules and configs at `gatekeeper/terraform/` — migrate with adjustments for new structure.

---

### Task 1: Create Repository and Base Structure

**Files:**
- Create: `README.md`
- Create: `.gitignore`

**Step 1: Create the repository on GitHub**

```bash
gh repo create lindosecurity/terraform --private --description "Infrastructure as Code for Lindo Security" --clone
cd terraform
```

**Step 2: Create .gitignore**

```gitignore
# Terraform
*.tfstate
*.tfstate.*
.terraform/
.terraform.lock.hcl
crash.log
crash.*.log
*.tfvars
!*.tfvars.example
override.tf
override.tf.json
*_override.tf
*_override.tf.json
.terraformrc
terraform.rc

# OS
.DS_Store

# IDE
.idea/
.vscode/
*.swp
```

**Step 3: Create README.md**

```markdown
# Lindo Security — Infrastructure

Terraform-managed infrastructure across GitHub, GCP, and DigitalOcean.

## Structure

```
├── modules/              # Shared reusable modules
│   ├── github/           # Teams, repos, memberships
│   ├── gcp/              # Cloud Identity groups (read-only)
│   └── digitalocean/     # Projects, tags, access
├── github/
│   └── prod/             # GitHub org resources
├── gcp/
│   ├── dev/
│   ├── staging/
│   └── prod/
├── digitalocean/
│   ├── dev/
│   ├── staging/
│   └── prod/
└── .github/workflows/    # CI/CD
```

## How It Works

1. Make changes in a PR
2. GitHub Actions runs `terraform plan` for changed directories
3. Merge to main triggers `terraform apply`
4. After apply, Gatekeeper is notified via webhook (if configured for that provider/env)

## State Management

State is stored in [Terraform Cloud](https://app.terraform.io/app/lindosecurity/) using CLI-driven workspaces. Each `provider/environment` maps to one workspace.

## Secrets

Provider credentials are stored in GitHub Environment secrets. See `.github/workflows/terraform.yml` for the mapping.

## Adding a New Provider/Environment

1. Create `<provider>/<environment>/` directory with `main.tf`, `variables.tf`, `outputs.tf`
2. Add `cloud` block pointing to a new TFC workspace
3. Create the TFC workspace (CLI-driven, no auto-apply)
4. Create a GitHub Environment with the required secrets
5. The workflow auto-detects new directories on PR
```

**Step 4: Create directory structure**

```bash
mkdir -p modules/github modules/gcp modules/digitalocean
mkdir -p github/prod
mkdir -p gcp/{dev,staging,prod}
mkdir -p digitalocean/{dev,staging,prod}
mkdir -p .github/workflows
```

**Step 5: Commit**

```bash
git add -A
git commit -m "chore: initial repository structure"
```

---

### Task 2: Migrate Shared Modules

Copy modules from `gatekeeper/terraform/modules/` with no functional changes.

**Files:**
- Create: `modules/github/main.tf`
- Create: `modules/github/variables.tf`
- Create: `modules/github/outputs.tf`
- Create: `modules/gcp/main.tf`
- Create: `modules/gcp/variables.tf`
- Create: `modules/gcp/outputs.tf`
- Create: `modules/digitalocean/main.tf`
- Create: `modules/digitalocean/variables.tf`
- Create: `modules/digitalocean/outputs.tf`

**Step 1: Copy modules from gatekeeper repo**

Source: `/Users/pr0digy/projects/gatekeeper/terraform/modules/`

Copy each module's `.tf` files directly. The only change needed is removing provider blocks from modules (providers should be configured in the root module, not the child module). Check each module — if the provider block is inside the module, move it to a comment or remove it and note that the root must configure it.

Review the existing module files:
- `modules/github/main.tf` — Has `provider "github"` block. Remove it; root module will configure.
- `modules/gcp/main.tf` — Has `provider "googleworkspace"` block. Remove it; root module will configure.
- `modules/digitalocean/main.tf` — Has `provider "digitalocean"` block. Remove it; root module will configure.

Keep the `required_providers` blocks in each module's `terraform {}` block — those are fine in child modules.

**Step 2: Verify files copied**

```bash
find modules/ -name "*.tf" | sort
```

Expected: 9 files (3 per module)

**Step 3: Commit**

```bash
git add modules/
git commit -m "feat: add shared terraform modules from gatekeeper"
```

---

### Task 3: GitHub Provider — prod Environment

**Files:**
- Create: `github/prod/main.tf`
- Create: `github/prod/variables.tf`
- Create: `github/prod/outputs.tf`
- Create: `github/prod/terraform.tfvars.example`

**Step 1: Create github/prod/main.tf**

```hcl
terraform {
  required_version = ">= 1.0"

  cloud {
    organization = "lindosecurity"
    workspaces {
      name = "github-prod"
    }
  }
}

provider "github" {
  owner = var.github_owner
  token = var.github_token
}

module "github_roles" {
  source = "../../modules/github"

  github_owner = var.github_owner
  github_token = var.github_token

  repositories = {
    "gatekeeper" = {
      description            = "Access Control Management Platform"
      visibility             = "private"
      has_issues             = true
      has_projects           = true
      has_wiki               = true
      allow_squash_merge     = true
      allow_merge_commit     = false
      allow_rebase_merge     = true
      delete_branch_on_merge = true
      auto_init              = false
      topics                 = ["access-control", "security", "terraform", "go"]
    }
  }

  roles = {
    "data-and-automation-team" = { description = "Data and Automation Team", privacy = "closed" }
    "dev-interns-team"         = { description = "Dev Interns Team", privacy = "closed" }
    "dev-team"                 = { description = "Dev Team", privacy = "closed" }
    "infra-team"               = { description = "Infra Team", privacy = "closed" }
    "product-team"             = { description = "Product Team", privacy = "closed" }
    "qa-team"                  = { description = "QA Team", privacy = "closed" }
    "security-team"            = { description = "Security Team", privacy = "secret" }
    "support-team"             = { description = "Support Team", privacy = "closed" }
  }

  repository_access = {
    "data-and-automation-team" = [{ repository = "gatekeeper", permission = "push" }]
    "dev-interns-team"         = [{ repository = "gatekeeper", permission = "pull" }]
    "dev-team"                 = [{ repository = "gatekeeper", permission = "push" }]
    "infra-team"               = [{ repository = "gatekeeper", permission = "maintain" }]
    "product-team"             = [{ repository = "gatekeeper", permission = "pull" }]
    "qa-team"                  = [{ repository = "gatekeeper", permission = "push" }]
    "security-team"            = [{ repository = "gatekeeper", permission = "admin" }]
    "support-team"             = [{ repository = "gatekeeper", permission = "pull" }]
  }

  user_role_assignments = var.user_role_assignments
  team_maintainers      = var.team_maintainers
}
```

**Step 2: Create github/prod/variables.tf**

```hcl
variable "github_owner" {
  description = "GitHub organization name"
  type        = string
}

variable "github_token" {
  description = "GitHub personal access token with admin:org scope"
  type        = string
  sensitive   = true
}

variable "user_role_assignments" {
  description = "Map of GitHub usernames to list of role/team names"
  type        = map(list(string))
  default     = {}
}

variable "team_maintainers" {
  description = "Map of role names to list of GitHub usernames who are maintainers"
  type        = map(list(string))
  default     = {}
}
```

**Step 3: Create github/prod/outputs.tf**

```hcl
output "github_teams" {
  description = "GitHub teams formatted for Gatekeeper sync"
  value       = module.github_roles.github_teams
}

output "github_repositories" {
  description = "Created GitHub repositories"
  value       = module.github_roles.repositories
}

output "membership_summary" {
  description = "Summary of memberships managed"
  value = {
    total_memberships   = module.github_roles.membership_count
    repository_accesses = module.github_roles.repository_access_count
  }
}
```

**Step 4: Create github/prod/terraform.tfvars.example**

```hcl
github_owner = "lindosecurity"
# github_token is set via TF_VAR_github_token in GitHub Environment secrets

user_role_assignments = {
  # "github-username" = ["team-name", "another-team"]
}

team_maintainers = {
  # "dev-team" = ["tech-lead-username"]
}
```

**Step 5: Commit**

```bash
git add github/
git commit -m "feat: add github/prod environment"
```

---

### Task 4: GCP Provider — All Environments

**Files:**
- Create: `gcp/dev/main.tf`, `gcp/dev/variables.tf`, `gcp/dev/outputs.tf`, `gcp/dev/terraform.tfvars.example`
- Create: `gcp/staging/main.tf`, `gcp/staging/variables.tf`, `gcp/staging/outputs.tf`, `gcp/staging/terraform.tfvars.example`
- Create: `gcp/prod/main.tf`, `gcp/prod/variables.tf`, `gcp/prod/outputs.tf`, `gcp/prod/terraform.tfvars.example`

**Step 1: Create the template**

Each GCP environment has the same structure. The only differences are:
- `cloud.workspaces.name` (`gcp-dev`, `gcp-staging`, `gcp-prod`)
- Team definitions may differ per environment

Use the same teams as the existing `gatekeeper/terraform/environments/dev/gcp.tf`.

**gcp/{env}/main.tf** (template — replace `{env}` and workspace name):

```hcl
terraform {
  required_version = ">= 1.0"

  cloud {
    organization = "lindosecurity"
    workspaces {
      name = "gcp-{env}"
    }
  }
}

provider "googleworkspace" {
  customer_id = var.gcp_customer_id
}

module "gcp_groups" {
  source = "../../modules/gcp"

  customer_id = var.gcp_customer_id
  domain      = var.gcp_domain

  teams = {
    "data-and-automation-team" = { description = "Data and Automation Team", display_name = "Data and Automation Team" }
    "dev-interns-team"         = { description = "Dev Interns Team", display_name = "Dev Interns Team" }
    "dev-team"                 = { description = "Dev Team", display_name = "Dev Team" }
    "infra-team"               = { description = "Infra Team", display_name = "Infra Team" }
    "product-team"             = { description = "Product Team", display_name = "Product Team" }
    "qa-team"                  = { description = "QA Team", display_name = "QA Team" }
    "security-team"            = { description = "Security Team", display_name = "Security Team" }
    "support-team"             = { description = "Support Team", display_name = "Support Team" }
  }
}
```

**gcp/{env}/variables.tf**:

```hcl
variable "gcp_customer_id" {
  description = "Google Workspace customer ID"
  type        = string
}

variable "gcp_domain" {
  description = "Organization domain (e.g. lindosecurity.com)"
  type        = string
}
```

**gcp/{env}/outputs.tf**:

```hcl
output "google_workspace_groups" {
  description = "Google Workspace groups (read-only data sources)"
  value       = module.gcp_groups.google_workspace_groups
}

output "gcp_group_emails" {
  description = "Group email addresses"
  value       = module.gcp_groups.group_emails
}
```

**gcp/{env}/terraform.tfvars.example**:

```hcl
gcp_customer_id = "C01234567"
gcp_domain      = "lindosecurity.com"
```

**Step 2: Create all 3 environments** using the template above, replacing workspace names.

**Step 3: Commit**

```bash
git add gcp/
git commit -m "feat: add gcp environments (dev, staging, prod)"
```

---

### Task 5: DigitalOcean Provider — All Environments

**Files:**
- Create: `digitalocean/dev/main.tf`, `digitalocean/dev/variables.tf`, `digitalocean/dev/outputs.tf`, `digitalocean/dev/terraform.tfvars.example`
- Create: `digitalocean/staging/main.tf`, `digitalocean/staging/variables.tf`, `digitalocean/staging/outputs.tf`, `digitalocean/staging/terraform.tfvars.example`
- Create: `digitalocean/prod/main.tf`, `digitalocean/prod/variables.tf`, `digitalocean/prod/outputs.tf`, `digitalocean/prod/terraform.tfvars.example`

**Step 1: Create the template**

Use the existing `gatekeeper/terraform/environments/dev/digitalocean.tf` as source. The projects and team definitions may vary per environment.

**digitalocean/{env}/main.tf** (template — replace `{env}` and workspace name):

```hcl
terraform {
  required_version = ">= 1.0"

  cloud {
    organization = "lindosecurity"
    workspaces {
      name = "digitalocean-{env}"
    }
  }
}

provider "digitalocean" {
  token = var.do_token
}

module "digitalocean" {
  source = "../../modules/digitalocean"

  do_token = var.do_token

  teams = {
    "data-and-automation-team" = { description = "Data and Automation Team" }
    "dev-interns-team"         = { description = "Dev Interns Team" }
    "dev-team"                 = { description = "Dev Team" }
    "infra-team"               = { description = "Infra Team" }
    "qa-team"                  = { description = "QA Team" }
    "security-team"            = { description = "Security Team" }
  }

  projects = {
    "gatekeeper" = {
      description = "Gatekeeper Access Control Platform"
      purpose     = "Service or API"
      environment = "{Env}"  # Development / Staging / Production
    }
  }

  team_project_access = {
    "data-and-automation-team" = ["gatekeeper"]
    "dev-interns-team"         = ["gatekeeper"]
    "dev-team"                 = ["gatekeeper"]
    "infra-team"               = ["gatekeeper"]
    "qa-team"                  = ["gatekeeper"]
    "security-team"            = ["gatekeeper"]
  }

  user_team_assignments = var.do_user_team_assignments
  team_admins           = var.do_team_admins
}
```

Adjust projects per environment:
- **dev**: `gatekeeper` project with `environment = "Development"`
- **staging**: `gatekeeper-staging` with `environment = "Staging"`
- **prod**: `gatekeeper-production`, `shared-infrastructure`, `data-pipelines` with `environment = "Production"` (matches existing config)

**digitalocean/{env}/variables.tf**:

```hcl
variable "do_token" {
  description = "DigitalOcean API token"
  type        = string
  sensitive   = true
}

variable "do_user_team_assignments" {
  description = "Map of user emails to list of team names"
  type        = map(list(string))
  default     = {}
}

variable "do_team_admins" {
  description = "Map of team names to list of admin emails"
  type        = map(list(string))
  default     = {}
}
```

**digitalocean/{env}/outputs.tf**:

```hcl
output "do_projects" {
  description = "Created DigitalOcean projects"
  value       = module.digitalocean.projects
}

output "do_team_tags" {
  description = "Team tags for resource organization"
  value       = module.digitalocean.team_tags
}

output "do_membership_summary" {
  description = "Summary of DO team memberships"
  value       = module.digitalocean.membership_summary
}
```

**digitalocean/{env}/terraform.tfvars.example**:

```hcl
# do_token is set via TF_VAR_do_token in GitHub Environment secrets

do_user_team_assignments = {
  # "user@lindosecurity.com" = ["dev-team", "security-team"]
}

do_team_admins = {
  # "dev-team" = ["lead@lindosecurity.com"]
}
```

**Step 2: Create all 3 environments** with per-env project differences.

**Step 3: Commit**

```bash
git add digitalocean/
git commit -m "feat: add digitalocean environments (dev, staging, prod)"
```

---

### Task 6: GitHub Actions Workflow

**Files:**
- Create: `.github/workflows/terraform.yml`

**Step 1: Create the workflow**

```yaml
name: Terraform

on:
  pull_request:
    branches: [main]
  push:
    branches: [main]

permissions:
  contents: read
  pull-requests: write

env:
  TF_VERSION: "1.7.0"
  # Per-directory Gatekeeper notification config
  NOTIFY_GATEKEEPER: '{"github/prod": true}'

jobs:
  detect-changes:
    runs-on: ubuntu-latest
    outputs:
      directories: ${{ steps.changes.outputs.directories }}
      has_changes: ${{ steps.changes.outputs.has_changes }}
    steps:
      - uses: actions/checkout@v4

      - name: Detect changed terraform directories
        id: changes
        uses: actions/github-script@v7
        with:
          script: |
            let files = [];

            if (context.eventName === 'pull_request') {
              const { data } = await github.rest.pulls.listFiles({
                owner: context.repo.owner,
                repo: context.repo.repo,
                pull_number: context.payload.pull_request.number,
                per_page: 300,
              });
              files = data.map(f => f.filename);
            } else {
              const { data } = await github.rest.repos.compareCommitsWithBasehead({
                owner: context.repo.owner,
                repo: context.repo.repo,
                basehead: `${context.payload.before}...${context.payload.after}`,
              });
              files = data.files.map(f => f.filename);
            }

            // Extract unique provider/environment directories
            // Match patterns like "github/prod/", "gcp/dev/", "digitalocean/staging/"
            // Also trigger if shared modules changed
            const providers = ['github', 'gcp', 'digitalocean'];
            const dirs = new Set();

            const moduleChanges = files.filter(f => f.startsWith('modules/'));
            const directChanges = files.filter(f => !f.startsWith('modules/') && !f.startsWith('.github/'));

            // Direct changes to provider/env directories
            for (const file of directChanges) {
              const parts = file.split('/');
              if (parts.length >= 2 && providers.includes(parts[0])) {
                dirs.add(`${parts[0]}/${parts[1]}`);
              }
            }

            // If a module changed, find all environments that use it
            for (const file of moduleChanges) {
              const parts = file.split('/');
              if (parts.length >= 2) {
                const moduleName = parts[1]; // e.g. "github", "gcp", "digitalocean"
                const provider = providers.find(p => p === moduleName);
                if (provider) {
                  // Find all environments for this provider
                  const fs = require('fs');
                  const envDir = `./${provider}`;
                  if (fs.existsSync(envDir)) {
                    for (const env of fs.readdirSync(envDir)) {
                      if (fs.statSync(`${envDir}/${env}`).isDirectory()) {
                        dirs.add(`${provider}/${env}`);
                      }
                    }
                  }
                }
              }
            }

            const directories = Array.from(dirs);
            core.setOutput('directories', JSON.stringify(directories));
            core.setOutput('has_changes', directories.length > 0 ? 'true' : 'false');
            console.log(`Detected changes in: ${directories.join(', ') || 'none'}`);

  plan:
    needs: detect-changes
    if: needs.detect-changes.outputs.has_changes == 'true' && github.event_name == 'pull_request'
    runs-on: ubuntu-latest
    strategy:
      matrix:
        directory: ${{ fromJson(needs.detect-changes.outputs.directories) }}
      fail-fast: false
    environment: ${{ matrix.directory }}
    steps:
      - uses: actions/checkout@v4

      - uses: hashicorp/setup-terraform@v3
        with:
          terraform_version: ${{ env.TF_VERSION }}
          cli_config_credentials_token: ${{ secrets.TF_API_TOKEN }}

      - name: Terraform Init
        working-directory: ${{ matrix.directory }}
        run: terraform init

      - name: Terraform Plan
        id: plan
        working-directory: ${{ matrix.directory }}
        run: terraform plan -no-color
        continue-on-error: true

      - name: Comment plan on PR
        uses: actions/github-script@v7
        with:
          script: |
            const output = `### Terraform Plan: \`${{ matrix.directory }}\`

            \`\`\`
            ${{ steps.plan.outputs.stdout || steps.plan.outputs.stderr }}
            \`\`\`

            *Status: ${{ steps.plan.outcome }}*`;

            await github.rest.issues.createComment({
              owner: context.repo.owner,
              repo: context.repo.repo,
              issue_number: context.payload.pull_request.number,
              body: output.substring(0, 65536),
            });

      - name: Fail if plan failed
        if: steps.plan.outcome == 'failure'
        run: exit 1

  apply:
    needs: detect-changes
    if: needs.detect-changes.outputs.has_changes == 'true' && github.event_name == 'push'
    runs-on: ubuntu-latest
    strategy:
      matrix:
        directory: ${{ fromJson(needs.detect-changes.outputs.directories) }}
      fail-fast: false
    environment: ${{ matrix.directory }}
    steps:
      - uses: actions/checkout@v4

      - uses: hashicorp/setup-terraform@v3
        with:
          terraform_version: ${{ env.TF_VERSION }}
          cli_config_credentials_token: ${{ secrets.TF_API_TOKEN }}

      - name: Terraform Init
        working-directory: ${{ matrix.directory }}
        run: terraform init

      - name: Terraform Apply
        working-directory: ${{ matrix.directory }}
        run: terraform apply -auto-approve

      - name: Notify Gatekeeper
        if: always() && success()
        working-directory: ${{ matrix.directory }}
        env:
          GATEKEEPER_URL: ${{ secrets.GATEKEEPER_URL }}
          WEBHOOK_SECRET: ${{ secrets.TERRAFORM_WEBHOOK_SECRET }}
        run: |
          NOTIFY_MAP='${{ env.NOTIFY_GATEKEEPER }}'
          SHOULD_NOTIFY=$(echo "$NOTIFY_MAP" | jq -r --arg dir "${{ matrix.directory }}" '.[$dir] // false')

          if [ "$SHOULD_NOTIFY" != "true" ]; then
            echo "Gatekeeper notification not configured for ${{ matrix.directory }}, skipping"
            exit 0
          fi

          if [ -z "$GATEKEEPER_URL" ] || [ -z "$WEBHOOK_SECRET" ]; then
            echo "::warning::GATEKEEPER_URL or TERRAFORM_WEBHOOK_SECRET not set, skipping notification"
            exit 0
          fi

          OUTPUTS=$(terraform output -json)

          HTTP_CODE=$(curl -s -o /tmp/response.json -w "%{http_code}" \
            -X POST "${GATEKEEPER_URL}/api/v1/admin/integrations/sync/webhook" \
            -H "Content-Type: application/json" \
            -H "X-Webhook-Secret: ${WEBHOOK_SECRET}" \
            -d "$OUTPUTS")

          if [ "$HTTP_CODE" -ge 200 ] && [ "$HTTP_CODE" -lt 300 ]; then
            echo "Gatekeeper notified successfully (HTTP $HTTP_CODE)"
            cat /tmp/response.json
          else
            echo "::warning::Gatekeeper notification failed (HTTP $HTTP_CODE)"
            cat /tmp/response.json
          fi
```

**Step 2: Verify workflow syntax**

```bash
# Quick YAML syntax check
python3 -c "import yaml; yaml.safe_load(open('.github/workflows/terraform.yml'))" && echo "YAML valid"
```

**Step 3: Commit**

```bash
git add .github/
git commit -m "feat: add GitHub Actions workflow for terraform plan/apply"
```

---

### Task 7: Push and Verify

**Step 1: Push to main**

```bash
git push -u origin main
```

**Step 2: Verify on GitHub**

- Check repo at `github.com/lindosecurity/terraform`
- Verify directory structure looks correct
- Check Actions tab — initial push should trigger the workflow

**Step 3: Create GitHub Environments**

In repo Settings > Environments, create:
- `github/prod`
- `gcp/dev`
- `gcp/staging`
- `gcp/prod`
- `digitalocean/dev`
- `digitalocean/staging`
- `digitalocean/prod`

Add secrets to each environment as documented in the design doc.

**Step 4: Add repo-level secrets**

In repo Settings > Secrets and variables > Actions:
- `TF_API_TOKEN` — Terraform Cloud API token
- `GATEKEEPER_URL` — Base domain (e.g. `https://gatekeeper.lindosecurity.com`)
- `TERRAFORM_WEBHOOK_SECRET` — Shared secret matching Gatekeeper's config

---

### Task 8: Verify End-to-End with GitHub Provider

**Step 1: Create a test branch and PR**

```bash
git checkout -b test/verify-github-plan
```

Make a trivial change to `github/prod/main.tf` (e.g. add a comment).

```bash
git add github/prod/main.tf
git commit -m "test: verify github plan workflow"
git push -u origin test/verify-github-plan
gh pr create --title "test: verify terraform plan" --body "Verifying the plan workflow runs correctly for github/prod"
```

**Step 2: Verify plan runs**

- Check the PR — Actions should run `terraform plan` for `github/prod`
- Plan output should appear as a PR comment
- Verify it shows the expected teams/repos to be created

**Step 3: Merge and verify apply**

```bash
gh pr merge --squash
```

- Check Actions tab — apply should run for `github/prod`
- Verify teams are created in the GitHub org
- If Gatekeeper is reachable, verify webhook notification succeeded

**Step 4: Clean up test branch**

```bash
git checkout main && git pull
git branch -d test/verify-github-plan
```
