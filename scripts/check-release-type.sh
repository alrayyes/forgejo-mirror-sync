#!/usr/bin/env sh
set -eu

# Reads a commit message on stdin (only its first line matters) and takes the
# commit's changed paths as arguments. Fails a feat:, fix: or perf: commit that
# touches no logic path, because release-please has no path filter here: the
# commit type alone decides whether a release is cut.
#
# Logic is whatever ships to a user: the code, its dependency manifests and the
# packaging that decides what is in the artifact. Tests are not, so *_test.go and
# testdata stay out even under internal/.

IFS= read -r subject || true

case $subject in
feat | feat[!a-z]* | fix | fix[!a-z]* | perf | perf[!a-z]*) ;;
*) exit 0 ;;
esac

[ "$#" -gt 0 ] || exit 0

for path in "$@"; do
	case $path in
	*_test.go | */testdata/*) continue ;;
	cmd/* | internal/* | go.mod | go.sum | Dockerfile | .goreleaser.yml) exit 0 ;;
	esac
done

type=${subject%%[!a-z]*}
echo "error: '$type:' commits must touch logic code (cmd/, internal/, go.mod, go.sum, Dockerfile, .goreleaser.yml)." >&2
echo "       This one touches none. Use docs:, test:, ci:, build: or chore: instead." >&2
exit 1
