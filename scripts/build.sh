#!/usr/bin/env bash
# Builds wlz into the given path. A version, such as 1.4.0, becomes the
# output of "wlz --version". Without one, wlz reports the version that the
# build information of Go records. GOOS and GOARCH choose the platform.
set -euo pipefail

output="${1:?usage: build.sh OUTPUT [VERSION]}"
version="${2:-}"

ldflags="-s -w"
if [ -n "${version}" ]; then
  ldflags="${ldflags} -X main.version=${version}"
fi
CGO_ENABLED=0 go build -trimpath -ldflags "${ldflags}" -o "${output}" ./cmd/wlz
