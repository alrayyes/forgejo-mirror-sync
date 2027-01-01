#!/usr/bin/env sh
# commit-msg: runs check-release-type.sh on the message in $1 against what the
# commit will hold.
set -eu

subject=$(head -n1 "$1")
# The hook isn't told about --amend. An unchanged subject is taken as one, so
# HEAD's own files count too. CI checks every commit, so a wrong guess is caught.
base=HEAD
if [ "$subject" = "$(git log -1 --format=%s 2>/dev/null)" ] && git rev-parse -q --verify HEAD^ >/dev/null; then
	base=HEAD^
fi
# Its own line, so -e sees git fail instead of checking no paths.
paths=$(git diff --cached --name-only "$base" 2>/dev/null || git diff --cached --name-only)

# One path per line, spaces and all, and no globbing.
IFS='
'
set -f
# shellcheck disable=SC2086
printf '%s\n' "$subject" | "$(dirname "$0")/check-release-type.sh" $paths
