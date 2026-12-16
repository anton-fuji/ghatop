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
tmp=$(mktemp -d)
trap 'rm -f "$tmp/ghatop"; rmdir "$tmp"' EXIT
for os in darwin linux; do
  for arch in amd64 arm64; do
    file="ghatop_${version}_${os}_${arch}.tar.gz"
    grep -Fq "  $file" checksums.txt
    test "$(tar -tzf "$file" | LC_ALL=C sort)" = "$(printf '%s\n' LICENSE README.ja.md README.md ghatop)"
    tar -xOf "$file" ghatop > "$tmp/ghatop"
    if LC_ALL=C grep -aFq -e 'feat/order-filters' -e 'got 3 results, want 2' -e 'ghatop demo' "$tmp/ghatop"; then
      echo "Demo content found in $file" >&2
      exit 1
    fi
  done
done

case "$(uname -s)-$(uname -m)" in
  Darwin-arm64) host=darwin_arm64 ;;
  Darwin-x86_64) host=darwin_amd64 ;;
  Linux-aarch64) host=linux_arm64 ;;
  Linux-x86_64) host=linux_amd64 ;;
  *) echo "Unsupported host" >&2; exit 1 ;;
esac
tar -xzf "ghatop_${version}_${host}.tar.gz" -C "$tmp" ghatop
test "$("$tmp/ghatop" --version)" = "ghatop $version"
if output=$("$tmp/ghatop" demo </dev/null 2>&1) || [[ $output != *'unknown command "demo"'* ]]; then
  echo "Release binary did not reject demo as an unknown command" >&2
  exit 1
fi
