#!/bin/sh
# Runs a tool from the image .github/<tool>/Dockerfile pins, with the
# repository mounted read-only.
# Usage: tool.sh shellcheck|goreleaser|hadolint <args…>
set -eu
cd "$(dirname "$0")/.."
tool=$1
shift
image=$(sed -n 's/^FROM //p' ".github/$tool/Dockerfile")
exec docker run --rm --network=none --cap-drop=ALL \
	--security-opt=no-new-privileges --user "$(id -u):$(id -g)" \
	--env HOME=/tmp --volume "$PWD:/work:ro" --workdir /work \
	--entrypoint "$tool" "$image" "$@"
