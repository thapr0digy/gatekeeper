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
# Each key maps to an existing Google Workspace group that IT manages.
variable "teams" {
  description = "Map of team definitions. Each team looks up an existing Cloud Identity group by email."
  type = map(object({
    description  = string
    display_name = optional(string, null)
  }))
  default = {}
}
