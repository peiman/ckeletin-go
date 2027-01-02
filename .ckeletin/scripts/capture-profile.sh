#!/usr/bin/env bash
# go test -exec runs here in the tested package directory. Preserve that
# binary's profile before Go merges it with all other packages' test hits.
set -eu
scratch=$1
shift
"$@"

for arg; do
    case "$arg" in -test.coverprofile=*) profile=${arg#*=} ;; esac
done
if [[ ! -s "${profile:-}" ]]; then
    echo "Missing test coverage profile in $PWD" >&2
    exit 1
fi

root=$(cd "$(dirname "$0")/../.." && pwd -P)
dir=$(pwd -P)
case "$dir" in
    "$root") relative=. ;;
    "$root"/*) relative=${dir#"$root"/} ;;
    *) echo "Unexpected package outside project: $dir" >&2; exit 1 ;;
esac
mkdir -p "$scratch/packages/$relative"
cp "$profile" "$scratch/packages/$relative/.profile"
