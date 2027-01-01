#!/usr/bin/env sh
# Runs the workflow's own `release type` step against a throwaway repo, so a
# broken git call can't pass every commit again.
set -eu
# Hooks in a linked worktree export GIT_DIR, which would aim git at the real repo.
# shellcheck disable=SC2046
unset $(git rev-parse --local-env-vars)

root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# The ${{ }} in the sed patterns is the workflow's text, not ours to expand.
# shellcheck disable=SC2016
awk '
/^ *- name: release type$/ { found = 1; next }
found && !body && /^ *run: \|$/ { match($0, /^ */); depth = RLENGTH; body = 1; next }
body { match($0, /^ */); if (length($0) && RLENGTH <= depth) exit; print }
' "$root/.github/workflows/ci.yml" |
	sed -e 's/\${{ github\.event\.pull_request\.base\.sha }}/${BASE}/g' \
		-e 's/\${{ github\.event\.pull_request\.head\.sha }}/${HEAD}/g' >"$tmp/step"
grep -q check-release-type "$tmp/step" || { echo "FAIL: no release type step found"; exit 1; }

git init -q "$tmp/repo"
cd "$tmp/repo"
git config user.name test
git config user.email test@example.invalid
git config commit.gpgsign false
git config core.hooksPath /dev/null
mkdir scripts
cp "$root/scripts/check-release-type.sh" scripts/
git add scripts
git commit -qm 'chore: base'
base=$(git rev-parse HEAD)
failed=0

# commit <path>: a feat: commit on top of the base that touches only that path.
commit() {
	git checkout -q "$base"
	mkdir -p "$(dirname "$1")"
	echo x >"$1"
	git add "$1"
	git commit -qm 'feat: x'
}

# expect <pass|fail> <case>
expect() {
	if BASE=$base HEAD=$(git rev-parse HEAD) sh -e "$tmp/step" >"$tmp/out" 2>&1; then got=pass; else got=fail; fi
	[ "$got" = "$1" ] && return
	echo "FAIL: $2: expected $1, got $got"
	cat "$tmp/out"
	failed=1
}

commit README.md
expect fail 'feat: touching only docs'
grep -q "commit $(git rev-parse HEAD)" "$tmp/out" || { echo 'FAIL: the commit is not named'; failed=1; }

commit cmd/main.go
expect pass 'feat: touching logic code'

mkdir "$tmp/bin"
cat >"$tmp/bin/git" <<STUB
#!/usr/bin/env sh
[ "\$1" = diff-tree ] && exit 129
exec $(command -v git) "\$@"
STUB
chmod +x "$tmp/bin/git"
PATH=$tmp/bin:$PATH
expect fail 'git diff-tree failing'

grep -q 'scripts/check-release-type.sh' "$root/lefthook.yml" ||
	{ echo 'FAIL: the commit-msg hook does not check the release type'; failed=1; }
grep -q 'scripts/check-release-type.sh' "$root/.github/workflows/pr-title.yml" ||
	{ echo 'FAIL: pr-title does not check the release type'; failed=1; }

exit "$failed"
