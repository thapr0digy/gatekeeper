# GCP Cloud Identity Groups Module
# This module reads existing Google Workspace groups managed by IT.
# Groups and membership are NOT managed by Terraform — IT handles that directly.

terraform {
  required_providers {
    googleworkspace = {
      source  = "hashicorp/googleworkspace"
      version = "~> 0.7"
    }
  }
}

provider "googleworkspace" {
  customer_id = var.customer_id
}

# Read existing Cloud Identity groups by email
data "googleworkspace_group" "teams" {
  for_each = var.teams

  email = "${each.key}@${var.domain}"
}
