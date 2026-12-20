#!/usr/bin/env bash
# The caller supplies the archive command after the destination and label.
extract_archive() {
	local destination=$1 label=$2
	local -a codes
	shift 2
	# tar may stop at the end marker before the producer finishes writing
	# zero padding. Keep the pipe open and drain it after a successful read.
	# Check both exits, including a real writer failure after a valid archive.
	if ! "$@" | (cd "$destination" && tar -xf - && cat >/dev/null); then
		codes=("${PIPESTATUS[@]}")
		printf 'Archive failed (%s): producer=%s reader=%s\n' "$label" "${codes[0]}" "${codes[1]}" >&2
		return 1
	fi
}
