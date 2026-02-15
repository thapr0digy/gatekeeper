#!/bin/bash
# Verify Google Workspace groups exist for GitHub access
# Run with: ./scripts/verify-google-groups.sh

set -e

DOMAIN="lindosecurity.com"
GROUPS=(
    "github-dev-team"
    "github-infra-team"
    "github-security-team"
    "github-qa-team"
    "github-data-team"
    "github-product-team"
    "github-support-team"
)

echo "Verifying Google Workspace groups for domain: ${DOMAIN}"
echo "=================================================="

found=0
missing=0

for name in "${GROUPS[@]}"; do
    email="${name}@${DOMAIN}"
    echo -n "  ${email} ... "
    if gcloud identity groups describe "${email}" --quiet >/dev/null 2>&1; then
        echo "EXISTS"
        ((found++))
    else
        echo "NOT FOUND"
        ((missing++))
    fi
done

echo "=================================================="
echo "Found: ${found}  Missing: ${missing}"

if [ "$missing" -gt 0 ]; then
    echo ""
    echo "Run ./scripts/create-google-groups.sh to create missing groups"
    exit 1
fi
