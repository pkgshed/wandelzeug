#!/usr/bin/env bash
# Records the clips and renders the demo video in a podman container, whose
# image pins the toolchain, into demo/out/wandelzeug-demo.mp4. Arguments
# replace the default steps, as in "demo/render.sh bun run still".
set -euo pipefail

demo="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repository="$(dirname "${demo}")"
image=localhost/wandelzeug-demo:latest

podman build --quiet --tag "${image}" --file "${demo}/Containerfile" "${demo}" >/dev/null

steps=(sh -c "bun install --frozen-lockfile && bun run record && bun run render")
if [ "$#" -gt 0 ]; then
  steps=("$@")
fi

# The volumes keep the caches of Go and Bun between runs.
podman run --rm \
  --security-opt label=disable \
  --volume "${repository}:/work" \
  --volume wandelzeug-demo-go:/root/go \
  --volume wandelzeug-demo-cache:/root/.cache \
  --volume wandelzeug-demo-bun:/root/.bun/install/cache \
  --workdir /work/demo \
  "${image}" "${steps[@]}"
