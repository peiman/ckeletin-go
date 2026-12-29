#!/usr/bin/env bash
# Run inside the installed framework, before replacing anything. Keep the
# candidate and the consumer's working files together in a disposable copy.
set -euo pipefail

# shellcheck source=lib/extract-archive.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib/extract-archive.sh"

steps=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/prepare-update.sh
candidate=$1
upstream_module=$2
current_module=$3
gate=$4
report=${5:-}
project=$PWD
if [[ -n $gate && ! $gate =~ ^[a-zA-Z0-9_][a-zA-Z0-9_:-]*$ ]]; then
	echo "PREVIEW_TASK must name one project task" >&2
	exit 1
fi

# Use system tools throughout. Task's built-in tar and mktemp disagree with
# the Windows shell about paths. The temporary path never leaves bash.
preview=$(mktemp -d)
trap 'rm -rf "$preview"' EXIT
mkdir "$preview/project"
extract_archive "$preview/project" "working project" tar --exclude="./.git" --exclude="./.ckeletin" -cf - .
extract_archive "$preview/project" "candidate .ckeletin at $candidate" git archive "$candidate" .ckeletin
cd "$preview/project"

bash "$steps" prepare "$upstream_module" "$current_module"
# Only report what installation stages. Snapshot before tests or the
# consumer task can create files, and show it only after both pass.
if [[ $report == --report ]]; then
	changes=$(
		export GIT_INDEX_FILE="$preview/index"
		preview_git() { git -C "$project" --work-tree="$preview/project" "$@"; }
		preview_git read-tree HEAD || exit 1
		set -- .ckeletin go.mod
		for file in go.sum .go-arch-lint.yml; do
			if [[ -f $file ]] || preview_git ls-files --error-unmatch "$file" >/dev/null 2>&1; then
				set -- "$@" "$file"
			fi
		done
		preview_git add --intent-to-add -- "$@" || exit 1
		preview_git diff --stat HEAD -- "$@"
	)
fi
bash "$steps" build "$preview"
echo "Candidate passed go build ./..."
bash "$steps" test
echo "Candidate passed framework tests"
if [[ -n $gate ]]; then
	echo "Checking consumer task: $gate"
	task --silent "$gate" || exit 42
	echo "Candidate passed consumer task: $gate"
fi

if [[ $report == --report ]]; then
	if [[ -z $changes ]]; then
		echo "No changes after preparing the update."
	else
		echo "Prepared changes:"
		printf '%s\n' "$changes"
		echo "Run 'task ckeletin:update' to apply"
	fi
fi
