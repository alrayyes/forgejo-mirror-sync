#!/usr/bin/env bash
# Runs golangci-lint inside its own pinned image rather than the host
# binary — same reasoning as go-docker.sh. CI runs this script too, so the
# version is written once, in .github/golangci-lint/Dockerfile.
# rules/go-lint.md has the full invocation this mirrors.
set -euo pipefail

cd "$(dirname "$0")/.."

image=$(sed -n 's/^FROM //p' .github/golangci-lint/Dockerfile)

mkdir -p "$HOME/.cache/go-build-docker" "$HOME/.cache/golangci-lint-docker"

docker run --rm --user "$(id -u):$(id -g)" \
  -v "$(pwd):/src" -w /src \
  -e GOCACHE=/gocache -v "$HOME/.cache/go-build-docker:/gocache" \
  -e GOLANGCI_LINT_CACHE=/cache -v "$HOME/.cache/golangci-lint-docker:/cache" \
  "$image" \
  "$@"
