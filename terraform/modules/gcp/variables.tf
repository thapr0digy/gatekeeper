# GCP Module Variables

variable "customer_id" {
  description = "The Google Workspace customer ID (for Cloud Identity groups)"
  type        = string
}

variable "domain" {
  description = "The organization's domain (e.g., lindosecurity.com)"
  type        = string
}

# Team/Group Definitions
# Each team maps to a Google Cloud Identity group
variable "teams" {
  description = "Map of team definitions. Each team creates a Cloud Identity group."
  type = map(object({
    description  = string
    display_name = optional(string, null)
  }))
  default = {}
}

# User Group Memberships
# Maps user emails to their team assignments
variable "user_team_assignments" {
  description = "Map of user emails to list of team names they should belong to"
  type        = map(list(string))
  default     = {}
}

# Group Managers
variable "team_managers" {
  description = "Map of team names to list of user emails who are managers"
  type        = map(list(string))
  default     = {}
}
