# GitHub Module Variables

variable "github_owner" {
  description = "The GitHub organization name"
  type        = string
}

variable "github_token" {
  description = "GitHub personal access token with admin:org scope"
  type        = string
  sensitive   = true
}

# Repository Definitions
variable "repositories" {
  description = "Map of repository definitions to create"
  type = map(object({
    description            = optional(string, "")
    visibility             = optional(string, "private") # "public", "private", "internal"
    has_issues             = optional(bool, true)
    has_projects           = optional(bool, false)
    has_wiki               = optional(bool, false)
    allow_merge_commit     = optional(bool, true)
    allow_squash_merge     = optional(bool, true)
    allow_rebase_merge     = optional(bool, true)
    delete_branch_on_merge = optional(bool, true)
    auto_init              = optional(bool, true)
    gitignore_template     = optional(string, null)
    license_template       = optional(string, null)
    archived               = optional(bool, false)
    topics                 = optional(list(string), [])
  }))
  default = {}
}

# Role Definitions
# Each role maps to a GitHub team with specific repository permissions
variable "roles" {
  description = "Map of role definitions. Each role creates a GitHub team."
  type = map(object({
    description = string
    privacy     = optional(string, "closed") # "closed" or "secret"
    parent_team = optional(string, null)     # Parent team slug for nested teams
  }))
  default = {}
}

# Repository Access Definitions
# Maps roles (teams) to repositories with specific permissions
variable "repository_access" {
  description = "Map of repository access rules per role"
  type = map(list(object({
    repository = string
    permission = string # "pull", "triage", "push", "maintain", "admin"
  })))
  default = {}
}

# User Role Assignments
# Maps GitHub usernames to their assigned roles
variable "user_role_assignments" {
  description = "Map of GitHub usernames to list of role names they should have"
  type        = map(list(string))
  default     = {}
}

# Team Maintainers
# Users who can manage team membership (separate from regular members)
variable "team_maintainers" {
  description = "Map of role names to list of GitHub usernames who are maintainers"
  type        = map(list(string))
  default     = {}
}
