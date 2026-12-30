#!/usr/bin/env sh
set -eu

out="${1:-dist}"
mkdir -p "$out"
for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
  os=${target%/*}
  arch=${target#*/}
  name="agentkit-${os}-${arch}"
  [ "$os" = windows ] && name="${name}.exe"
  echo "Building $name"
  GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$out/$name" .
done
