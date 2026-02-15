#!/bin/bash
# Create Google Workspace groups for GitHub team access
# Domain: lindosecurity.com
# Run with: gcloud auth login first, then ./scripts/create-google-groups.sh

set -e

DOMAIN="lindosecurity.com"

GROUPS=(
    "github-dev-team:GitHub Dev Team:Development team GitHub access"
    "github-infra-team:GitHub Infra Team:Infrastructure team GitHub access"
    "github-security-team:GitHub Security Team:Security team GitHub access"
    "github-qa-team:GitHub QA Team:QA team GitHub access"
    "github-data-team:GitHub Data Team:Data and automation team GitHub access"
    "github-product-team:GitHub Product Team:Product team GitHub access"
    "github-support-team:GitHub Support Team:Support team GitHub access"
)

echo "Creating Google Workspace groups for GitHub access"
echo "Domain: ${DOMAIN}"
echo "=================================================="

for group_def in "${GROUPS[@]}"; do
    IFS=':' read -r name display_name description <<< "$group_def"
    email="${name}@${DOMAIN}"

    echo ""
    echo "Creating group: ${email}"
    gcloud identity groups create "${email}" \
        --display-name="${display_name}" \
        --description="${description}" \
        --labels="cloudidentity.googleapis.com/groups.discussion_forum" \
        2>/dev/null \
        && echo "  Created: ${email}" \
        || echo "  Skipped (may already exist): ${email}"
done

echo ""
echo "=================================================="
echo "Group creation complete!"
echo ""
echo "Next steps:"
echo "1. Verify groups in Google Admin Console"
echo "2. Run ./scripts/verify-google-groups.sh to check"
echo "3. Seed database mappings by starting the backend server"
