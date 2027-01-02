#!/bin/bash
# TEST-002. Count every statement reported by the per-package test run.
set -euo pipefail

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

PERPKG_COV=$(mktemp)
trap 'rm -f "$PERPKG_COV"' EXIT

if [[ $# == 0 ]]; then
    # Standalone callers have no package provenance. Preserve their fresh
    # measurement and never treat the cross-package upload as project data.
    if ! go test -tags dev -coverprofile="$PERPKG_COV" -covermode=atomic ./... ./.ckeletin/pkg/...; then
        echo "❌ Failed to generate per-package coverage profile" >&2
        exit 1
    fi
else
    # Use the same package set as the standalone gate. A package without
    # tests has no binary. Its statements count as uncovered, even if a
    # different package exercised them. A missing test binary is an error.
    scratch=$1
    module=$2
    go list -tags dev -f '{{.ImportPath}} {{if or .TestGoFiles .XTestGoFiles}}tested{{else}}untested{{end}}' \
        ./... ./.ckeletin/pkg/... > "$scratch/manifest"
    awk -v root="$scratch/packages" -v module="$module" '
    function fail(msg) { failed=1; print msg > "/dev/stderr"; exit 1 }
    # Keep the entire filename, source range and statement count in the key.
    function region(line) { sub(/ [0-9]+$/, "", line); return line }
    function owner(key) { sub(/\/[^\/]+$/, "", key); return key }
    NR==FNR {
        pkg=$1
        packages[pkg]=$2
        if ($2 == "untested") next
        if (pkg != module && index(pkg, module "/") != 1) fail("Unexpected package: " pkg)
        file=root substr(pkg,length(module)+1) "/.profile"
        if ((getline line <file) != 1 || line != "mode: atomic")
            fail("Missing package profile: " pkg)
        while ((getline line <file) > 0) {
            if (owner(line) == pkg) owned[region(line)]=line
        }
        close(file)
        next
    }
    # The upload must contain each atomic block once with the sum of hits.
    FILENAME == ARGV[2] {
        if (FNR > 1) raw[region($0)]+=$NF
        next
    }
    FNR==1 { print; next }
    {
        key=region($0)
        if (!(key in raw) || raw[key] != $NF) fail("Unexpected merged block: " key)
        delete raw[key]
        pkg=owner($0)
        if (!(pkg in packages)) next
        if (packages[pkg] == "untested") { $NF=0; print; next }
        if (!(key in owned)) fail("Missing coverage block: " key)
        print owned[key]
    }
    END { if (!failed) for (key in raw) fail("Missing merged block: " key) }
    ' "$scratch/manifest" "$scratch/raw" "$COVERAGE_FILE" > "$PERPKG_COV"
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
