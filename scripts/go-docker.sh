#!/usr/bin/env bash
# Runs a Go toolchain command inside the pinned golang image rather than
# the host binary, so the version doing the work is what go.mod's own `go`
# directive says, not whatever the host package manager currently has —
# those two can drift independently and did, once, on this account.
# rules/go-mod.md has the full reasoning and the exact invocation this
# mirrors.
set -euo pipefail

cd "$(dirname "$0")/.."

image=$(sed -n 's/^FROM //p' .github/golang/Dockerfile)

mkdir -p "$HOME/.cache/go-build-docker" "$HOME/.cache/go-mod-docker"

# A linked worktree's .git points into the main one, which git needs to see.
common=$(git rev-parse --path-format=absolute --git-common-dir)

docker run --rm --user "$(id -u):$(id -g)" \
  -v "$(pwd):/src" -w /src \
  -v "$common:$common:ro" \
  -e GOCACHE=/gocache -v "$HOME/.cache/go-build-docker:/gocache" \
  -e GOMODCACHE=/gomod -v "$HOME/.cache/go-mod-docker:/gomod" \
  "$image" \
  "$@"
