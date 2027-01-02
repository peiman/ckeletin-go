#!/bin/bash
# Check if patch/diff coverage meets minimum threshold.
# For each changed line, checks whether any coverage block containing
# that line was exercised by tests.

set -eo pipefail

COVERAGE_FILE="${COVERAGE_FILE:-coverage.txt}"
MIN_PATCH_COVERAGE="${MIN_PATCH_COVERAGE:-80.0}"
export LC_ALL=C

if [ ! -f "$COVERAGE_FILE" ]; then
    echo "❌ Coverage file not found: $COVERAGE_FILE"
    echo "Run 'task test' first to generate coverage data"
    exit 1
fi

# Compare committed work even when the index is empty. Resolve both ends
# once so a concurrent fetch cannot change the comparison between files.
base=$BASE_BRANCH
if [ -z "$base" ]; then
    if git show-ref --verify --quiet refs/remotes/origin/main; then
        base=refs/remotes/origin/main
    else
        base=refs/heads/main
    fi
fi
if ! target=$(git rev-parse --verify --end-of-options "$base^{commit}"); then
    echo "Cannot resolve patch base $base. Set BASE_BRANCH to an available commit." >&2
    exit 1
fi
head=$(git rev-parse --verify HEAD)
if ! start=$(git merge-base "$target" "$head"); then
    echo "Cannot find a merge base between $base and HEAD. Check the available history." >&2
    exit 1
fi
echo "Comparing HEAD with $base at merge base $start"

cov_tmpdir=$(mktemp -d)
trap 'rm -rf "$cov_tmpdir"' EXIT
# Check the diff exit status before filtering. A failed diff is not an empty patch.
git diff --name-only -z --diff-filter=AM "$start" "$head" -- > "$cov_tmpdir/files"

get_changed_lines() {
    git --literal-pathspecs diff --no-ext-diff --no-color --unified=0 "$start" "$head" -- "$1" |
        awk '/^@@ / {
            split(substr($3, 2), rangeParts, ",")
            count = (index($3, ",") ? rangeParts[2] : 1)
            for (i=0; i<count; i++) print rangeParts[1]+i
        }'
}

# is_line_covered checks if a line number falls within ANY coverage block that has hits > 0.
# Reads coverage entries from the file at cov_file.
is_line_covered() {
    local line_num="$1"
    local cov_file="$2"

    while IFS= read -r entry; do
        # Parse: file.go:startLine.startCol,endLine.endCol numStmts numHits
        if [[ $entry =~ :([0-9]+)\.[0-9]+,([0-9]+)\.[0-9]+[[:space:]]+[0-9]+[[:space:]]+([0-9]+)$ ]]; then
            local block_start="${BASH_REMATCH[1]}"
            local block_end="${BASH_REMATCH[2]}"
            local hits="${BASH_REMATCH[3]}"

            if [ "$line_num" -ge "$block_start" ] && [ "$line_num" -le "$block_end" ] && [ "$hits" -gt 0 ]; then
                return 0  # covered
            fi
        fi
    done < "$cov_file"
    return 1  # not covered
}

# Main loop: for each changed file, check coverage of each changed line
total_lines=0
covered_lines=0
file_idx=0

while IFS= read -r -d '' file; do
    case "$file" in
        *_test.go|scripts/*|.ckeletin/scripts/*|internal/testutil/*|*/demo/*|*_tui.go) continue ;;
        *.go) ;;
        *) continue ;;
    esac

    # Get all coverage entries for this file (may contain overlapping blocks — that's fine,
    # we only need ANY block with hits > 0 to mark a line as covered)
    file_idx=$((file_idx + 1))
    cov_tmp="$cov_tmpdir/cov_$file_idx"
    awk -v suffix="/$file:" 'index($0, suffix)' "$COVERAGE_FILE" > "$cov_tmp"

    if [ ! -s "$cov_tmp" ]; then
        echo "⚠️  No coverage data for $file"
        continue
    fi

    # Get changed lines
    changed_lines=$(get_changed_lines "$file")
    if [ -z "$changed_lines" ]; then
        continue
    fi

    file_total=0
    file_covered=0

    while read -r line_num; do
        # Check if this line falls within ANY coverage block (even uncovered ones)
        # If it doesn't fall in any block, it's a non-statement line (comment, blank, etc.)
        in_any_block=false
        while IFS= read -r entry; do
            if [[ $entry =~ :([0-9]+)\.[0-9]+,([0-9]+)\.[0-9]+[[:space:]] ]]; then
                local_start="${BASH_REMATCH[1]}"
                local_end="${BASH_REMATCH[2]}"
                if [ "$line_num" -ge "$local_start" ] && [ "$line_num" -le "$local_end" ]; then
                    in_any_block=true
                    break
                fi
            fi
        done < "$cov_tmp"

        if ! $in_any_block; then
            continue  # skip non-statement lines
        fi

        file_total=$((file_total + 1))
        if is_line_covered "$line_num" "$cov_tmp"; then
            file_covered=$((file_covered + 1))
        fi
    done <<< "$changed_lines"

    if [ "$file_total" -gt 0 ]; then
        file_pct=$(awk -v hits="$file_covered" -v total="$file_total" 'BEGIN {printf "%.1f", 100*hits/total}')
        echo "  $file: ${file_pct}% (${file_covered}/${file_total} changed lines)"
        total_lines=$((total_lines + file_total))
        covered_lines=$((covered_lines + file_covered))
    fi
done < "$cov_tmpdir/files"

if [ "$file_idx" -eq 0 ]; then
    echo "ℹ️  No Go files changed - patch coverage check skipped"
    exit 0
fi

echo ""

if [ "$total_lines" -eq 0 ]; then
    echo "ℹ️  No measurable statements in changed files"
    exit 0
fi

# Calculate patch coverage percentage
awk -v hits="$covered_lines" -v total="$total_lines" -v minimum="$MIN_PATCH_COVERAGE" '
    BEGIN {
        if (minimum !~ /^[0-9]+([.][0-9]+)?$/ || minimum+0 > 100) {
            print "MIN_PATCH_COVERAGE must be a percentage from 0 to 100"
            exit 1
        }
        printf "📊 Patch Coverage: %.2f%% (%d/%d changed lines)\n", 100*hits/total, hits, total
        printf "🎯 Minimum Required: %s%%\n", minimum
        if (100*hits < minimum*total) {
            print "❌ Patch coverage check failed! Add tests for uncovered lines."
            exit 1
        }
        print "✅ Patch coverage check passed!"
    }'
