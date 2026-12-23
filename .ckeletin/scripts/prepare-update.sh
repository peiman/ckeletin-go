#!/usr/bin/env bash
# Run the installed updater's recipe against the candidate, first in the
# preview and then in the checkout. The candidate supplies the Go tools.
set -euo pipefail

case $1 in
prepare)
	upstream_module=$2
	current_module=$3
	echo "Rewriting framework imports and names..."
	go run ./.ckeletin/scripts/rewrite-imports/ -old "$upstream_module" -new "$current_module" -dir .ckeletin
	upstream_name="ckeletin""-go"
	current_name=$(awk '/BINARY_NAME:/ {print $2; exit}' Taskfile.yml)
	if [[ -n $current_name && $current_name != "$upstream_name" ]]; then
		bash .ckeletin/scripts/rewrite-derived-names.sh \
			"$upstream_module" "$current_module" "$upstream_name" "$current_name" .ckeletin
	fi
	echo "Updating module dependencies..."
	go mod tidy
	if [[ -f .ckeletin/scripts/generate-config-constants.go && -d .ckeletin/pkg/config ]]; then
		echo "Generating framework configuration constants..."
		keys=.ckeletin/pkg/config/keys_generated.go
		CKELETIN_CONSTANTS_OUT="$keys" go run .ckeletin/scripts/generate-config-constants.go
		gofmt -w "$keys"
	fi
	if [[ -f .ckeletin/scripts/migrate-post-update.sh ]]; then
		bash .ckeletin/scripts/migrate-post-update.sh
	fi
	;;
build)
	echo "Building the application..."
	go build -o "$2/" ./...
	;;
test)
	# ./... skips hidden directories. The application might import none of these packages.
	echo "Testing the framework packages and scripts..."
	go test ./.ckeletin/pkg/... ./.ckeletin/scripts/...
	;;
*)
	echo "Unknown update step: $1" >&2
	exit 1
	;;
esac
