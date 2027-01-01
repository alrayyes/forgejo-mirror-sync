#!/bin/sh
# The secret scan has to stop a commit and a push, from the same pinned image
# CI runs. Needs docker.
set -eu

# A hook exports GIT_DIR, which would point every git call below at this repo.
# shellcheck disable=SC2046 # one variable name per word
unset $(git rev-parse --local-env-vars)
export GIT_CONFIG_GLOBAL=/dev/null GIT_AUTHOR_NAME=test GIT_COMMITTER_NAME=test
export GIT_AUTHOR_EMAIL=test@example.invalid GIT_COMMITTER_EMAIL=test@example.invalid

root=$(cd "$(dirname "$0")/.." && pwd)
repo=$(mktemp -d)
trap 'rm -rf "$repo"' EXIT
git -C "$repo" init -q -b main
mkdir -p "$repo/scripts" "$repo/.github/gitleaks"
cp "$root/scripts/gitleaks.sh" "$root/scripts/fail-on-git-error.sh" "$repo/scripts/"
cp "$root/.github/gitleaks/Dockerfile" "$repo/.github/gitleaks/"
cp "$root/.gitleaks.toml" "$repo/"
git -C "$repo" add .
git -C "$repo" commit -q -m base
# What the remote already has.
git -C "$repo" update-ref refs/remotes/origin/main HEAD

fail() {
	echo "FAIL: $1" >&2
	exit 1
}
scan() { "$repo/scripts/gitleaks.sh" "$@" >/dev/null 2>&1; }

scan staged || fail "staged: a clean tree is refused"
scan outgoing || fail "outgoing: nothing to push is refused"

# Made up on the spot, so this file holds nothing the scan would stop.
printf 'token = "ghp_%s"\n' "$(LC_ALL=C tr -dc 'A-Za-z0-9' </dev/urandom | head -c 36)" >"$repo/leak"
git -C "$repo" add leak
if scan staged; then fail "staged: a staged secret passes"; fi
echo "ok: a staged secret fails"

git -C "$repo" commit -q -m leak
git -C "$repo" rm -q leak
git -C "$repo" commit -q -m 'delete it again'
if scan outgoing; then fail "outgoing: a secret in a commit about to leave passes"; fi
echo "ok: a secret in an outgoing commit fails"

for hook in 'pre-commit:staged' 'pre-push:outgoing'; do
	sed -n "/^${hook%:*}:/,/^[a-z]/p" "$root/lefthook.yml" |
		grep -q "run: ./scripts/gitleaks.sh ${hook#*:}\$" ||
		fail "lefthook.yml: ${hook%:*} doesn't run the scan"
done
grep -q './scripts/fail-on-git-error.sh ./scripts/gitleaks.sh git ' "$root/.github/workflows/gitleaks.yml" ||
	fail "gitleaks.yml: CI doesn't run the scan from the same image"
echo "ok: both hooks and CI run scripts/gitleaks.sh"
