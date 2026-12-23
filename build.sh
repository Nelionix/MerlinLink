#!/bin/sh
set -eu
cd "$(dirname "$0")"
dist=${1:-dist}
pkg=$dist/merlin-link
mkdir -p "$pkg/bin" "$pkg/scripts"
export CGO_ENABLED=0 GOOS=linux
build() {
 go build -buildvcs=false -trimpath -ldflags="-s -w -buildid=" -o "$pkg/bin/merlin-link-$1" .
}
GOARCH=arm GOARM=7 build armv7
GOARCH=arm64 build arm64
cp scripts/merlin-link scripts/skin.css "$pkg/scripts/"
cp install.sh LICENSE GO-LICENSE README.ru.md README.md "$pkg/"
mkdir -p "$pkg/docs" "$pkg/ui"
cp ui/logo.svg "$pkg/ui/"
cp docs/en-*.png docs/overview.png docs/clients.png docs/networks.png docs/guide.ru.md "$pkg/docs/"
(
 cd "$pkg"
 sha256sum bin/* scripts/* docs/* ui/logo.svg install.sh LICENSE GO-LICENSE README.ru.md README.md >SHA256SUMS
)
tar -C "$dist" -czf "$dist/merlin-link-router.tar.gz" merlin-link
