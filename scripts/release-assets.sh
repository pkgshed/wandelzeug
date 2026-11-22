#!/usr/bin/env bash
# Prepares the assets of the GitHub release of a tag in dist/release: an
# archive of wlz for each platform, their checksums, and the release notes
# from the changelog. It stops when the version of a build differs from
# the tag.
set -euo pipefail

tag="${1:?usage: release-assets.sh TAG}"
version="${tag#v}"
platforms=(linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64)

out=dist/release
rm -rf "${out}"
mkdir -p "${out}"

scripts/build.sh dist/wlz "${version}"
reported="$(dist/wlz --version)"
if [ "${reported}" != "${version}" ]; then
  echo "release-assets: the build reports version ${reported}, but the tag is ${tag}" >&2
  exit 1
fi
dist/wlz show "${tag}" >"${out}/notes.md"

for platform in "${platforms[@]}"; do
  os="${platform%/*}"
  arch="${platform#*/}"
  name="wlz-${version}-${os}-${arch}"
  binary="wlz"
  if [ "${os}" = "windows" ]; then
    binary="wlz.exe"
  fi
  staging="$(mktemp -d)"
  GOOS="${os}" GOARCH="${arch}" scripts/build.sh "${staging}/${binary}" "${version}"
  cp LICENSE README.md "${staging}/"
  tar --create --gzip --file "${out}/${name}.tar.gz" --directory "${staging}" "${binary}" LICENSE README.md
  rm -rf "${staging}"
done

(cd "${out}" && sha256sum ./*.tar.gz | sed 's| \./| |' >SHA256SUMS)
echo "prepared the assets of ${tag} in ${out}"
