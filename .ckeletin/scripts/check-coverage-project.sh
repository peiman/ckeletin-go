#!/bin/bash
# TEST-002. Count every statement reported by the per-package test run.
set -eo pipefail

COVERAGE_FILE="${COVERAGE_FILE:-coverage.txt}"
MIN_COVERAGE="${MIN_COVERAGE:-85.0}"

if [ ! -f "$COVERAGE_FILE" ]; then
    echo "❌ Coverage file not found: $COVERAGE_FILE"
    echo "Run 'task test' first to generate coverage data"
    exit 1
fi

# Projects may require a higher floor. A lower value would disable TEST-002.
if ! [[ "$MIN_COVERAGE" =~ ^[0-9]+([.][0-9]+)?$ ]] ||
    ! awk -v min="$MIN_COVERAGE" 'BEGIN { exit !(min >= 85 && min <= 100) }'; then
    echo "MIN_COVERAGE must be a percentage from 85 to 100" >&2
    exit 1
fi

# Calculate per-package coverage from go test output.
#
# The primary coverage file (coverage.txt) uses -coverpkg=./... which instruments
# each source file once per test binary. This creates overlapping coverage blocks
# with different boundaries that inflate the total statement count and undercount
# actual coverage. For accurate threshold enforcement, we generate a separate
# per-package coverage profile where each package is only instrumented once.
PERPKG_COV=$(mktemp)
GO_TEST_ERR=$(mktemp)
trap 'rm -f "$PERPKG_COV" "$GO_TEST_ERR"' EXIT

# Run inside the if-condition so set -e doesn't abort before we can surface
# the go test stderr. A failing `go test -tags dev` means the tree is broken;
# falling back to the primary profile would let a broken tree pass (fail-open)
if ! go test -tags dev -coverprofile="$PERPKG_COV" -covermode=atomic ./... ./.ckeletin/pkg/... 2> "$GO_TEST_ERR" \
    || [ ! -s "$PERPKG_COV" ]; then
    echo "❌ Failed to generate per-package coverage profile"
    cat "$GO_TEST_ERR" >&2
    exit 1
fi

# Compare the raw counts before formatting. A displayed percentage can round
# across the threshold. Go's profile ends each block with NumStmt and Count.
check_profile() {
    awk -v min="$MIN_COVERAGE" -v label="$1" '
    NR == 1 { if ($0 != "mode: atomic") { invalid = 1; exit }; next }
    NF < 3 || $(NF-1) !~ /^[0-9]+$/ || $NF !~ /^[0-9]+$/ { invalid = 1; exit }
    { total += $(NF-1); if ($NF > 0) covered += $(NF-1) }
    END {
        if (invalid || total == 0) {
            print "❌ Failed to parse coverage data"
            exit 1
        }
        printf "📊 %s: %.1f%% (%d/%d statements)\n", label, int(1000 * covered / total) / 10, covered, total
        printf "🎯 Minimum Required: %s%%\n", min
        if (100 * covered < min * total) {
            print "❌ Coverage check failed!"
            exit 1
        }
    }
    ' "$2"
}

check_profile "Project Coverage" "$PERPKG_COV"

# Reference-only early warning for the wider profile uploaded by CI. The
# scaffold removes the mapping. Never substitute this cross-package count
# for TEST-002 or assume it equals Codecov's independently computed lines.
if [[ -f conformance-mapping.yaml && -f codecov.yml ]]; then
    echo "Checking the upload profile including scripts. Verify Codecov line coverage on the commit separately."
    check_profile "Upload profile" "$COVERAGE_FILE"
fi
echo "✅ Coverage check passed!"
