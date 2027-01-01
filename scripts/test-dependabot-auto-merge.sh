#!/usr/bin/env bash
# GitHub starts no workflow for a push made with GITHUB_TOKEN, so a Dependabot
# merge armed with it leaves main untested and its fix unreleased (#126).
# RELEASE_TOKEN is only readable here under pull_request_target, which makes
# the author gate and the lack of a checkout load-bearing.
set -euo pipefail

cd "$(dirname "$0")/.."
workflow=.github/workflows/dependabot-auto-merge.yml
failed=0

want() {
  if ! grep -qF -- "$1" "$workflow"; then
    echo "FAIL: $workflow: want '$1'"
    failed=1
  fi
}
refuse() {
  if grep -qF -- "$1" < <(grep -vE '^[[:space:]]*#' "$workflow"); then
    echo "FAIL: $workflow: want no '$1'"
    failed=1
  fi
}

want 'on: pull_request_target'
want 'permissions: {}'
want "github.event.pull_request.user.login == 'dependabot[bot]'"
want 'github.event.pull_request.head.repo.full_name == github.repository'
# shellcheck disable=SC2016 # the literal text of the workflow, not an expansion
want 'GH_TOKEN: ${{ secrets.RELEASE_TOKEN }}'
refuse 'GITHUB_TOKEN'
refuse 'github.actor'
refuse 'actions/checkout'

exit "$failed"
