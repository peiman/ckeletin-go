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
bash "$steps" build "$preview"
echo "Candidate passed go build ./..."
bash "$steps" test
echo "Candidate passed framework tests"
if [[ -n $gate ]]; then
	echo "Checking consumer task: $gate"
	task --silent "$gate" || exit 42
	echo "Candidate passed consumer task: $gate"
fi
