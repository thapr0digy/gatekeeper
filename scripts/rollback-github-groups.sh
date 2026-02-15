#!/bin/bash
# Emergency rollback: remove all members from GitHub access groups
# WARNING: This revokes GitHub access for all users in these groups
# Run with: ./scripts/rollback-github-groups.sh

set -e

DOMAIN="lindosecurity.com"
GROUPS=(
    "github-dev-team@${DOMAIN}"
    "github-infra-team@${DOMAIN}"
    "github-security-team@${DOMAIN}"
    "github-qa-team@${DOMAIN}"
    "github-data-team@${DOMAIN}"
    "github-product-team@${DOMAIN}"
    "github-support-team@${DOMAIN}"
)

echo "GitHub Group Access Rollback"
echo "============================"
echo "WARNING: This will remove ALL members from GitHub access groups!"
echo ""
read -p "Type 'yes' to continue: " confirm

if [ "$confirm" != "yes" ]; then
    echo "Cancelled."
    exit 0
fi

for group in "${GROUPS[@]}"; do
    echo ""
    echo "Processing: ${group}"
    members=$(gcloud identity groups memberships list \
        --group-email="${group}" \
        --format="value(preferredMemberKey.id)" 2>/dev/null || echo "")

    if [ -z "$members" ]; then
        echo "  No members or group not found"
        continue
    fi

    echo "$members" | while read -r member; do
        if [ -n "$member" ]; then
            echo "  Removing: ${member}"
            gcloud identity groups memberships delete \
                --group-email="${group}" \
                --member-email="${member}" \
                --quiet 2>/dev/null \
                || echo "    Failed to remove ${member}"
        fi
    done
done

echo ""
echo "Rollback complete."
echo "Verify in Google Admin Console that groups are empty."
