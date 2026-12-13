#!/usr/bin/env bash
# Reproducibly build PSFileIcons.dll from tools/psfileicons/ and verify that two
# independent clean builds from distinct filesystem paths emit identical bytes.
#
# Usage: scripts/build-psfileicons.sh [--output <path>]
#
# By default this does NOT modify internal/shell/resources/psfileicons/PSFileIcons.dll;
# pass --output tmp/psfileicons/PSFileIcons.dll to keep the built artifact.
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
src_dir="$repo_root/tools/psfileicons"
committed_dll="$repo_root/internal/shell/resources/psfileicons/PSFileIcons.dll"

out_path=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --output|-o)
      if [[ $# -lt 2 ]]; then
        echo "error: $1 requires a path argument" >&2
        exit 2
      fi
      out_path="$2"
      shift 2
      ;;
    -h|--help)
      sed -n '2,8p' "$0" | sed 's/^# \?//'
      exit 0
      ;;
    *)
      echo "error: unknown argument: $1" >&2
      exit 2
      ;;
  esac
done

if ! command -v dotnet >/dev/null 2>&1; then
  echo "error: dotnet SDK is required to build PSFileIcons.dll" >&2
  exit 1
fi

sha256_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  else
    shasum -a 256 "$1" | awk '{print $1}'
  fi
}

work_root="$(mktemp -d)"
cleanup() {
  rm -rf "$work_root"
}
trap cleanup EXIT

build_once() {
  local slot="$1"
  local slot_dir="$work_root/$slot"
  mkdir -p "$slot_dir"
  cp "$src_dir/PSFileIcons.csproj" "$src_dir/IconMap.cs" "$slot_dir/"
  dotnet build "$slot_dir/PSFileIcons.csproj" -c Release --nologo -v q >/dev/null
  printf '%s/bin/Release/netstandard2.0/PSFileIcons.dll\n' "$slot_dir"
}

dll_a="$(build_once alpha)"
dll_b="$(build_once beta)"

hash_a="$(sha256_file "$dll_a")"
hash_b="$(sha256_file "$dll_b")"

if [[ "$hash_a" != "$hash_b" ]]; then
  echo "error: non-reproducible build detected:" >&2
  echo "  build alpha: sha256:$hash_a" >&2
  echo "  build beta:  sha256:$hash_b" >&2
  exit 1
fi

echo "Reproducible build verified: sha256:$hash_a"

if [[ -f "$committed_dll" ]]; then
  committed_hash="$(sha256_file "$committed_dll")"
  if [[ "$hash_a" == "$committed_hash" ]]; then
    echo "Matches committed internal/shell/resources/psfileicons/PSFileIcons.dll"
  else
    echo "Note: committed PSFileIcons.dll is sha256:$committed_hash (kept byte-identical until updated)"
  fi
fi

if [[ -n "$out_path" ]]; then
  mkdir -p "$(dirname "$out_path")"
  cp "$dll_a" "$out_path"
  echo "Wrote $out_path"
fi
