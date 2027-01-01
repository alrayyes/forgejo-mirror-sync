#!/usr/bin/env bash
# The hooks need docker, not a host toolchain, and each tool's pin is written
# once, in a Dockerfile Dependabot reads.
set -euo pipefail

cd "$(dirname "$0")/.."
failed=0

fail() {
	echo "FAIL: $*"
	failed=1
}

# Everything but prose, the pins themselves and this test.
files=(. ':!*.md' ':!openspec' ':!*/Dockerfile' ':!scripts/test-hook-images.sh')

for image in koalaman/shellcheck goreleaser/goreleaser golangci/golangci-lint hadolint/hadolint golang; do
	if git grep -nE "(^|[[:space:]])$image(:[^[:space:]@]+)?@sha256:" -- "${files[@]}"; then
		fail "$image is pinned outside its Dockerfile"
	fi
done

# A version nobody can bump: written again beside the image that has it.
for name in goreleaser golangci-lint; do
	version=$(sed -n 's/^FROM [^:]*:\(v[^@-]*\).*/\1/p' ".github/$name/Dockerfile" 2>/dev/null || true)
	if [ -z "$version" ]; then
		fail ".github/$name/Dockerfile names no version"
	elif git grep -nF "$version" -- "${files[@]}"; then
		fail "$name $version is written a second time"
	fi
done

# Called bare, these are the host's.
if grep -nE '^[[:space:]]*(run:[[:space:]]*)?([^#]*&&[[:space:]]*)?(go|shellcheck|goreleaser|hadolint|golangci-lint)[[:space:]]' lefthook.yml; then
	fail "lefthook.yml runs a host tool"
fi
if grep -nE '^[[:space:]]*(-[[:space:]]+)?(run:[[:space:]]*)?([^#]*&&[[:space:]]*)?(shellcheck|goreleaser|hadolint|golangci-lint)[[:space:]]' .github/workflows/ci.yml; then
	fail "ci.yml runs a host tool"
fi
if grep -nE '^[^#]*(^|[[:space:]])go build ' scripts/docker-build-check.sh | grep -v go-docker; then
	fail "docker-build-check.sh builds with the host's go"
fi

# A linked worktree's .git is a file pointing into the main checkout, which each
# container has to see too (#173). Hooks export GIT_DIR, which would hide that.
unset "${!GIT_@}"
tmp=$(mktemp -d)
trap 'git worktree remove --force "$tmp/wt" >/dev/null 2>&1 || true; rm -rf "$tmp"' EXIT
git worktree add --quiet --detach "$tmp/wt" HEAD
cp scripts/*.sh "$tmp/wt/scripts/"
"$tmp/wt/scripts/go-docker.sh" git ls-files --error-unmatch go.mod >/dev/null ||
	fail "go-docker.sh can't read a linked worktree"
out=$("$tmp/wt/scripts/tool.sh" goreleaser check 2>&1) ||
	fail "goreleaser check fails in a linked worktree: $out"

[ "$failed" = 0 ] || exit 1
echo "hook images: ok"
