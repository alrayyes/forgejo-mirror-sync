#!/bin/sh
# Runs gitleaks from the image .github/gitleaks/Dockerfile pins, so the hooks
# and CI can't disagree. gitleaks exits 0 when
# git fails under it, so the hook modes run through fail-on-git-error.sh (CI
# wraps the whole script in it).
# Usage: gitleaks.sh staged|outgoing|<gitleaks args…>
set -eu
cd "$(dirname "$0")/.."

guard=
case "${1:-}" in
staged)
	guard=scripts/fail-on-git-error.sh
	set -- git --pre-commit --staged --redact --no-banner .
	;;
# Every commit being pushed that no remote has yet. git lists what's pushed on
# pre-push's stdin; run by hand, with none, it reads HEAD.
outgoing)
	guard=scripts/fail-on-git-error.sh
	refs='' listed=''
	if [ ! -t 0 ]; then
		while read -r _ sha _; do
			listed=yes
			# All zeros is a deleted branch, which sends nothing.
			case $sha in *[!0]*) refs="${refs:+$refs }$sha" ;; esac
		done
	fi
	[ -n "$listed" ] || refs=HEAD
	[ -n "$refs" ] || exit 0
	set -- git --redact --no-banner --log-opts="$refs --not --remotes --diff-merges=remerge" .
	;;
esac

image=$(sed -n 's/^FROM //p' .github/gitleaks/Dockerfile)
# A worktree keeps its objects outside itself.
common=$(cd "$(git rev-parse --git-common-dir)" && pwd)

# Writable: remerge-diff writes temporary objects. Mounted at the same path, so
# GIT_INDEX_FILE and a worktree's .git file still point somewhere.
exec ${guard:+"$guard"} docker run --rm --network=none --cap-drop=ALL \
	--security-opt=no-new-privileges --user "$(id -u):$(id -g)" \
	--env HOME=/tmp ${GIT_INDEX_FILE:+--env "GIT_INDEX_FILE=$GIT_INDEX_FILE"} \
	--volume "$PWD:$PWD" --volume "$common:$common" --workdir "$PWD" \
	"$image" "$@"
