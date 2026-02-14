# Digital Ocean Module Variables

variable "do_token" {
  description = "Digital Ocean API token"
  type        = string
  sensitive   = true
}

# Team Definitions
variable "teams" {
  description = "Map of team definitions. Each team creates a DO team."
  type = map(object({
    description = string
  }))
  default = {}
}

# Project Definitions
variable "projects" {
  description = "Map of project definitions"
  type = map(object({
    description = string
    purpose     = optional(string, "Service or API")
    environment = optional(string, "Development")
  }))
  default = {}
}

# Team Project Access
# Maps teams to projects with specific permissions
variable "team_project_access" {
  description = "Map of team names to list of projects they can access"
  type        = map(list(string))
  default     = {}
}

# User Team Assignments
# Maps user emails to their team assignments
variable "user_team_assignments" {
  description = "Map of user emails to list of team names they should belong to"
  type        = map(list(string))
  default     = {}
}

# Team Member Roles
# Default role for team members (member or admin)
variable "team_member_default_role" {
  description = "Default role for team members"
  type        = string
  default     = "member"
}

# Team Admins
variable "team_admins" {
  description = "Map of team names to list of user emails who are admins"
  type        = map(list(string))
  default     = {}
}
