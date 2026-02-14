# Development Environment Variables

variable "github_owner" {
  description = "The GitHub organization name"
  type        = string
}

variable "github_token" {
  description = "GitHub personal access token with admin:org scope"
  type        = string
  sensitive   = true
}

variable "user_role_assignments" {
  description = "Map of GitHub usernames to list of role names they should have"
  type        = map(list(string))
  default     = {}
}

variable "team_maintainers" {
  description = "Map of role names to list of GitHub usernames who are maintainers"
  type        = map(list(string))
  default     = {}
}

# GCP Variables
variable "gcp_customer_id" {
  description = "The Google Workspace customer ID"
  type        = string
  default     = ""
}

variable "gcp_domain" {
  description = "The organization's domain (e.g., lindosecurity.com)"
  type        = string
  default     = ""
}

variable "gcp_user_team_assignments" {
  description = "Map of user emails to list of team names for GCP"
  type        = map(list(string))
  default     = {}
}

variable "gcp_team_managers" {
  description = "Map of team names to list of user emails who are managers"
  type        = map(list(string))
  default     = {}
}

# Digital Ocean Variables
variable "do_token" {
  description = "Digital Ocean API token"
  type        = string
  sensitive   = true
  default     = ""
}

variable "do_user_team_assignments" {
  description = "Map of user emails to list of team names for Digital Ocean"
  type        = map(list(string))
  default     = {}
}

variable "do_team_admins" {
  description = "Map of team names to list of user emails who are admins"
  type        = map(list(string))
  default     = {}
}
