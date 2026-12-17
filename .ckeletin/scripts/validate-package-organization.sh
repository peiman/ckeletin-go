#!/bin/bash
set -eo pipefail

# Source standard output functions
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=lib/check-output.sh
source "${SCRIPT_DIR}/lib/check-output.sh"

check_header "Validating package organization (ADR-010)"

ERRORS=0
ERROR_DETAILS=""

# Check exact directory components and parse public imports in every build variant.
if ! details=$(go run "${SCRIPT_DIR}/package-location.go" 2>&1); then
    ERROR_DETAILS+="$details"$'\n'
    ERRORS=$((ERRORS + 1))
fi

# main.go exists (sanity check)
if [ ! -f "main.go" ]; then
    ERROR_DETAILS+="main.go not found at project root"$'\n\n'
    ERROR_DETAILS+="CLI applications must have an entry point at main.go"$'\n'
    ERRORS=$((ERRORS + 1))
fi

# Summary
if [ $ERRORS -eq 0 ]; then
    check_success "Package organization validation passed"
    echo "  • pkg/ packages are standalone (no internal/ imports)"
    echo "  • Private implementation in internal/"
    echo "  • CLI interface via cmd/"
    echo "  • Clean project root"
    exit 0
else
    REMEDIATION="Fix issues to maintain proper package organization"$'\n'
    REMEDIATION+="Private implementation goes in internal/"$'\n'
    REMEDIATION+="Reusable packages go in pkg/ (must NOT import internal/)"$'\n'
    REMEDIATION+="Commands go in cmd/ (CLI interface)"$'\n'
    REMEDIATION+="Keep project root clean (only main.go and main_test.go allowed)"$'\n'
    REMEDIATION+="See ADR-010: .ckeletin/docs/adr/010-package-organization-strategy.md"

    check_failure \
        "Package organization validation failed" \
        "$ERROR_DETAILS" \
        "$REMEDIATION"
    exit 1
fi
