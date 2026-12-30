#!/usr/bin/env sh
set -eu

out="${1:-dist}"
version="${2:-0.0.1}"
mkdir -p "$out"
checksums="$out/checksums.txt"
: > "$checksums"

hash_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{print $1}'
  else
    echo ""
  fi
}

for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
  os=${target%/*}
  arch=${target#*/}
  name="agentkit-${os}-${arch}"
  [ "$os" = windows ] && name="${name}.exe"
  echo "Building $name (version $version)"
  GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${version}" -o "$out/$name" .
  h=$(hash_file "$out/$name")
  if [ -n "$h" ]; then
    printf '%s  %s\n' "$h" "$name" >> "$checksums"
  fi
done
echo "Wrote $checksums"
