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
scan outgoing </dev/null || fail "outgoing: nothing to push is refused"

# Made up on the spot, so this file holds nothing the scan would stop.
printf 'token = "ghp_%s"\n' "$(LC_ALL=C tr -dc 'A-Za-z0-9' </dev/urandom | head -c 36)" >"$repo/leak"
git -C "$repo" add leak
if scan staged; then fail "staged: a staged secret passes"; fi
echo "ok: a staged secret fails"

git -C "$repo" commit -q -m leak
git -C "$repo" rm -q leak
git -C "$repo" commit -q -m 'delete it again'
if scan outgoing </dev/null; then fail "outgoing: a secret in a commit about to leave passes"; fi
echo "ok: a secret in an outgoing commit fails"

# A push needn't be of what's checked out. git tells pre-push what leaves, one
# "<local ref> <local sha> <remote ref> <remote sha>" line each.
zero=0000000000000000000000000000000000000000
leaky=$(git -C "$repo" rev-parse HEAD)
git -C "$repo" tag -a -m t leaky-tag "$leaky"
git -C "$repo" checkout -q --detach refs/remotes/origin/main
for ref in "$leaky" "$(git -C "$repo" rev-parse leaky-tag)"; do
	if echo "refs/x $ref refs/x $zero" | "$repo/scripts/gitleaks.sh" outgoing >/dev/null 2>&1; then
		fail "outgoing: a secret outside HEAD passes"
	fi
done
# The same line for a clean commit has to pass, or a refusal proves nothing.
git -C "$repo" commit -q --allow-empty -m clean
echo "refs/x $(git -C "$repo" rev-parse HEAD) refs/x $zero" | "$repo/scripts/gitleaks.sh" outgoing >/dev/null 2>&1 ||
	fail "outgoing: a clean pushed commit is refused"
echo "(delete) $zero refs/x $leaky" | "$repo/scripts/gitleaks.sh" outgoing >/dev/null 2>&1 ||
	fail "outgoing: deleting a branch is refused"
echo "ok: a secret in a pushed branch or tag that isn't checked out fails"

# Through lefthook, which skips a pre-push job when no file that still exists is
# being pushed (#175).
lefthook="$root/node_modules/.bin/lefthook"
[ -x "$lefthook" ] || lefthook=$(command -v lefthook) || fail "no lefthook: run bun install"
cp "$root/lefthook.yml" "$repo/"
sed -i 's/^output: .*/output: [execution, failure]/' "$repo/lefthook.yml"
git -C "$repo" checkout -q main
git -C "$repo" reset -q --hard refs/remotes/origin/main
git -C "$repo" remote add origin "$repo"
git -C "$repo" config branch.main.remote origin
git -C "$repo" config branch.main.merge refs/heads/main
push() {
	line="refs/heads/main $(git -C "$repo" rev-parse HEAD) refs/heads/main $(git -C "$repo" rev-parse origin/main)"
	(cd "$repo" && echo "$line" | LEFTHOOK=1 "$lefthook" run pre-push --job gitleaks --no-auto-install 2>&1)
}
printf 'token = "ghp_%s"\n' "$(LC_ALL=C tr -dc 'A-Za-z0-9' </dev/urandom | head -c 36)" >"$repo/leak"
git -C "$repo" add leak
git -C "$repo" commit -q -m leak
git -C "$repo" rm -q leak
git -C "$repo" commit -q -m 'delete it again'
if out=$(push); then fail "lefthook: a secret deleted by a later commit passes: $out"; fi
case $out in *'leaks found: '*) ;; *) fail "lefthook: refused, but not by the scan: $out" ;; esac
git -C "$repo" reset -q --hard refs/remotes/origin/main
git -C "$repo" rm -q .gitleaks.toml
git -C "$repo" commit -q -m 'only a deletion'
out=$(push) || fail "lefthook: a clean deletion is refused: $out"
case $out in *'no leaks found'*) ;; *) fail "lefthook: a push that only deletes skips the scan: $out" ;; esac
echo "ok: lefthook runs the scan on a push that only deletes"

for hook in 'pre-commit:staged' 'pre-push:outgoing {files}'; do
	sed -n "/^${hook%:*}:/,/^[a-z]/p" "$root/lefthook.yml" |
		grep -q "run: ./scripts/gitleaks.sh ${hook#*:}\$" ||
		fail "lefthook.yml: ${hook%:*} doesn't run the scan"
done
grep -q './scripts/fail-on-git-error.sh ./scripts/gitleaks.sh git ' "$root/.github/workflows/gitleaks.yml" ||
	fail "gitleaks.yml: CI doesn't run the scan from the same image"
sed -n '/^pre-push:/,$p' "$root/lefthook.yml" | grep -A1 'gitleaks.sh outgoing {files}$' | grep -q 'use_stdin: true' ||
	fail "lefthook.yml: pre-push doesn't hand the scan what's being pushed"
echo "ok: both hooks and CI run scripts/gitleaks.sh"
