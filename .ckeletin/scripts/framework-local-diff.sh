#!/usr/bin/env bash
# Stop a framework update when .ckeletin/ is not the upstream tree at the
# version the project records, after the rewrites the update itself applies.
#
# Usage:
#   framework-local-diff.sh --mode update|dry-run|compatibility \
#     [--discard 0|1] [--result FILE]
#
# update and compatibility exit 1 on a stop and print one
# CKELETIN_UPDATE_RESULT line. dry-run prints the difference, says the update
# would stop, and exits 0. --discard 1 may continue only for a committed
# difference, and only in update mode. Uncommitted changes always stop.
#
# For a dry run, --result carries the matching upstream commit if known.
# For an update, --result receives discarded=true when a committed difference is discarded,
# otherwise discarded=false when the command may continue.
#
# Bash 3.2. No namerefs. No sort -V.

set -euo pipefail

# shellcheck source=lib/extract-archive.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib/extract-archive.sh"

mode=
discard=0
result=
match=
snap=

# shellcheck disable=SC2329 # invoked from the EXIT trap
cleanup() {
	if [ -n "$snap" ] && [ -d "$snap" ]; then
		rm -rf "$snap"
	fi
}
trap cleanup EXIT

usage() {
	echo "framework-local-diff: --mode update|dry-run|compatibility [--discard 0|1] [--result FILE]" >&2
	exit 2
}

while [ $# -gt 0 ]; do
	case "$1" in
	--mode | --discard | --result)
		if [ $# -lt 2 ]; then
			echo "framework-local-diff: missing value for $1" >&2
			exit 2
		fi
		case "$1" in
		--mode) mode=$2 ;;
		--discard) discard=$2 ;;
		--result) result=$2 ;;
		esac
		shift 2
		;;
	*)
		echo "framework-local-diff: unknown argument: $1" >&2
		usage
		;;
	esac
done

case "$mode" in
update | dry-run | compatibility) ;;
*) usage ;;
esac

write_result() {
	if [ "$mode" = "dry-run" ] && [ -n "$result" ]; then
		printf '%s\n' "$match" >"$result"
	elif [ -n "$result" ]; then
		printf 'discarded=%s\n' "$1" >"$result"
	fi
}

read_version() {
	if [ ! -f .ckeletin/VERSION ]; then
		printf 'unknown'
		return
	fi
	tr -d '[:space:]' < .ckeletin/VERSION
}

# The caller has already printed the diagnostic.
stop_for() {
	reason=$1
	if [ "$mode" = "dry-run" ]; then
		echo "The update would stop (${reason}). Nothing was changed."
		write_result false
		exit 0
	fi
	printf 'CKELETIN_UPDATE_RESULT={"status":"stopped","reason":"%s","from":"%s","to":null,"kept":false,"committed":false,"discarded":false}\n' \
		"$reason" "$from_version"
	exit 1
}

print_uncommitted() {
	echo "Uncommitted changes in .ckeletin/:"
	git --no-pager status --porcelain -- .ckeletin/
	echo "Diff:"
	git --no-pager -c diff.autoRefreshIndex=false diff HEAD -- .ckeletin/ || true
	while IFS= read -r path; do
		[ -z "$path" ] && continue
		if [ -f "$path" ]; then
			diff -u /dev/null "$path" || true
		else
			echo "Untracked: $path"
		fi
	done <<EOF
$(git ls-files --others --exclude-standard -- .ckeletin/)
EOF
}

# show_tree_diff prints a content diff with stable labels.
show_tree_diff() {
	left=$1
	right=$2
	set +e
	diff -ru "$left" "$right"
	set -e
	return 0
}

# strip_cr rewrites text files so a CRLF checkout compares equal to LF.
# Git for Windows stores or extracts those bytes without the user editing
# the file. A file that contains a NUL byte is left alone.
strip_cr() {
	root=$1
	find "$root" -type f | while IFS= read -r file; do
		[ -n "$file" ] || continue
		if ! cmp -s "$file" <(tr -d '\000' < "$file"); then
			continue
		fi
		if cmp -s "$file" <(tr -d '\r' < "$file"); then
			continue
		fi
		tmp=$(mktemp)
		tr -d '\r' < "$file" > "$tmp"
		mv "$tmp" "$file"
	done
}

if ! git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
	echo "framework-local-diff: not a git repository" >&2
	exit 1
fi

export GIT_TERMINAL_PROMPT=0
export COPYFILE_DISABLE=1

from_version=$(read_version)

porcelain=$(git --no-pager status --porcelain -- .ckeletin/ || true)
if [ -n "$porcelain" ]; then
	print_uncommitted
	# A dry run may still compare the two upstream revisions. Never run
	# the locally edited rewriters or use an uncommitted VERSION for it.
	if [ "$mode" != "dry-run" ] || [ -z "$result" ]; then
		stop_for uncommitted
	fi
	from_version=$(git show HEAD:.ckeletin/VERSION | tr -d '[:space:]') || stop_for uncommitted
fi

remote=ckeletin-upstream
if ! git remote get-url "$remote" >/dev/null 2>&1; then
	if [ "$mode" = "update" ]; then
		echo "framework-local-diff: remote ckeletin-upstream is not configured" >&2
		exit 1
	fi
	remote="https://github.com/peiman/ckeleti""n-go.git"
fi

if ! git fetch "$remote" HEAD; then
	echo "framework-local-diff: failed to fetch the upstream default branch" >&2
	stop_for upstream_unavailable
fi

# The current version must still match the tip. Once a newer version
# lands, use the mainline commit that introduced the installed version.
# Later development commits can carry that same VERSION until release.
# Git Bash can convert remote/branch:path to a Windows path list.
# Resolve the ref first so every git show uses a commit ID.
upstream=$(git rev-parse --verify FETCH_HEAD) || stop_for unknown_version
tip_version=$(git show "$upstream:.ckeletin/VERSION" 2>/dev/null | tr -d '[:space:]') || stop_for unknown_version
if [ -z "$tip_version" ]; then
	echo "Upstream .ckeletin/VERSION is empty."
	stop_for unknown_version
fi
if [ "$tip_version" = "$from_version" ]; then
	match=$upstream
else
	while IFS= read -r rev; do
		[ -z "$rev" ] && continue
		ver=$(git show "$rev:.ckeletin/VERSION" 2>/dev/null | tr -d '[:space:]' || true)
		if [ "$ver" = "$from_version" ]; then
			match=$rev
			break
		fi
	done <<EOF
$(git rev-list --first-parent "$upstream" -- .ckeletin/VERSION)
EOF
fi

if [ -z "$match" ]; then
	echo "No commit on the upstream default branch has .ckeletin/VERSION ${from_version}."
	stop_for unknown_version
fi

if [ -n "$porcelain" ]; then
	stop_for uncommitted
fi

snap=$(mktemp -d)
upstream_tree="$snap/upstream"
local_tree="$snap/local"
mkdir -p "$upstream_tree" "$local_tree"

if ! extract_archive "$upstream_tree" "upstream .ckeletin at $match" git archive "$match" .ckeletin ||
	! extract_archive "$local_tree" "committed .ckeletin" git archive HEAD .ckeletin; then
	# A dry run cannot report a comparison it could not complete.
	if [ "$mode" = "dry-run" ]; then
		exit 1
	fi
	stop_for archive_failed
fi

# Same rewrites task ckeletin:update applies after checkout. Shell scripts are
# left alone. The string split keeps scaffold-init from replacing the upstream
# identity when this file is copied into a derived project.
upstream_module="github.com/peiman/ckeleti""n-go"
current_module=$(awk 'NR==1 { print $2; exit }' go.mod)
if ! env -u GOWORK go run ./.ckeletin/scripts/rewrite-imports/ \
	-old "$upstream_module" -new "$current_module" -dir "$upstream_tree/.ckeletin" >/dev/null; then
	echo "framework-local-diff: failed to rewrite imports in the upstream snapshot" >&2
	exit 1
fi

upstream_name="ckeletin""-go"
# awk exits after the first match. grep | head under pipefail can lose the name.
current_name=$(awk '/BINARY_NAME:/ { print $2; exit }' Taskfile.yml || true)
if [ -n "$current_name" ] && [ "$current_name" != "$upstream_name" ]; then
	bash .ckeletin/scripts/rewrite-derived-names.sh \
		"$upstream_module" "$current_module" "$upstream_name" "$current_name" \
		"$upstream_tree/.ckeletin"
fi

strip_cr "$upstream_tree/.ckeletin"
strip_cr "$local_tree/.ckeletin"

# Constants are the one framework file generated from application options.
# Only substitute a byte-for-byte reproduction from the installed commit.
# Never use the incoming generator or a provider from the dirty working tree.
keys=.ckeletin/pkg/config/keys_generated.go
generator=.ckeletin/scripts/generate-config-constants.go
if [ -f "$local_tree/$keys" ] && [ -f "$upstream_tree/$keys" ] &&
	[ -f "$local_tree/$generator" ] && ! cmp -s "$local_tree/$keys" "$upstream_tree/$keys"; then
	mkdir "$snap/project"
	if extract_archive "$snap/project" "committed project" git archive HEAD &&
		(cd "$snap/project" && GOWORK=off CKELETIN_CONSTANTS_OUT=../generated.go go run "$generator" >/dev/null &&
			gofmt ../generated.go >../formatted.go) &&
		cmp -s "$local_tree/$keys" "$snap/formatted.go"; then
		cp "$snap/formatted.go" "$upstream_tree/$keys"
	fi
fi

set +e
diff -rq "$upstream_tree/.ckeletin" "$local_tree/.ckeletin" >/dev/null
diff_status=$?
set -e
if [ "$diff_status" -eq 0 ]; then
	write_result false
	exit 0
fi
if [ "$diff_status" -ne 1 ]; then
	echo "framework-local-diff: diff failed" >&2
	exit 1
fi

echo "Local framework difference:"
show_tree_diff "$upstream_tree/.ckeletin" "$local_tree/.ckeletin" \
	| while IFS= read -r line; do
		line=${line//"$upstream_tree/.ckeletin"/upstream}
		line=${line//"$local_tree/.ckeletin"/local}
		printf '%s\n' "$line"
	done

if [ "$mode" = "update" ] && [ "$discard" = "1" ]; then
	echo "Discarding local framework changes in .ckeletin/."
	write_result true
	exit 0
fi

stop_for local_difference
