# GCP Cloud Identity Groups Module
# This module manages Cloud Identity groups and memberships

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

# Create Cloud Identity groups for each team
resource "googleworkspace_group" "teams" {
  for_each = var.teams

  email       = "${each.key}@${var.domain}"
  name        = each.value.display_name != null ? each.value.display_name : each.key
  description = each.value.description
}

# Flatten user team assignments into individual membership resources
locals {
  user_team_pairs = flatten([
    for email, teams in var.user_team_assignments : [
      for team in teams : {
        key   = "${email}-${team}"
        email = email
        team  = team
      }
    ]
  ])

  manager_team_pairs = flatten([
    for team, managers in var.team_managers : [
      for email in managers : {
        key   = "${email}-${team}-manager"
        email = email
        team  = team
      }
    ]
  ])
}

# Add users as group members
resource "googleworkspace_group_member" "members" {
  for_each = {
    for pair in local.user_team_pairs : pair.key => pair
  }

  group_id = googleworkspace_group.teams[each.value.team].id
  email    = each.value.email
  role     = "MEMBER"
}

# Add managers to groups
resource "googleworkspace_group_member" "managers" {
  for_each = {
    for pair in local.manager_team_pairs : pair.key => pair
  }

  group_id = googleworkspace_group.teams[each.value.team].id
  email    = each.value.email
  role     = "MANAGER"
}
