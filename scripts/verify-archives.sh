#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../dist"
version="v$(jq -er '.version' metadata.json)"
if [[ -n ${1:-} && $version != "$1" ]]; then
  echo "Built $version instead of $1" >&2
  exit 1
fi

shasum -a 256 -c checksums.txt
test "$(wc -l < checksums.txt)" -eq 4
for os in darwin linux; do
  for arch in amd64 arm64; do
    file="ghatop_${version}_${os}_${arch}.tar.gz"
    grep -Fq "  $file" checksums.txt
    test "$(tar -tzf "$file" | LC_ALL=C sort)" = "$(printf '%s\n' LICENSE README.ja.md README.md ghatop)"
  done
done

case "$(uname -s)-$(uname -m)" in
  Darwin-arm64) host=darwin_arm64 ;;
  Darwin-x86_64) host=darwin_amd64 ;;
  Linux-aarch64) host=linux_arm64 ;;
  Linux-x86_64) host=linux_amd64 ;;
  *) echo "Unsupported host" >&2; exit 1 ;;
esac
tmp=$(mktemp -d)
trap 'rm -f "$tmp/ghatop"; rmdir "$tmp"' EXIT
tar -xzf "ghatop_${version}_${host}.tar.gz" -C "$tmp" ghatop
test "$("$tmp/ghatop" --version)" = "ghatop $version"
