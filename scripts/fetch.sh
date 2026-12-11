#!/usr/bin/env bash
# Obtains the official OCA schema files for one OCPP version, verifies their
# SHA-256 against the checksum recorded in this repo's README.md, and extracts
# them into .scratch/ocpp<version>-raw/ (gitignored — never commit OCA's
# copyrighted schema content).
#
#   ./scripts/fetch.sh 1.6 | 2.0.1 | 2.1
#   ./scripts/fetch.sh 1.6-security /path/to/JSON_schemas.zip
#
# The Security Whitepaper's schemas have to be downloaded by hand from
# https://openchargealliance.org/my-oca/ocpp/ and passed as a file.
set -euo pipefail

usage() {
  echo "usage: $0 <1.6|2.0.1|2.1>" >&2
  echo "       $0 1.6-security <JSON_schemas.zip>" >&2
  exit 1
}

verify() { # file expected_sha256 description
  local actual
  actual="$(shasum -a 256 "$1" | awk '{print $1}')"
  if [ "$actual" != "$2" ]; then
    echo "CHECKSUM MISMATCH for $3:" >&2
    echo "  expected: $2" >&2
    echo "  actual:   $actual" >&2
    exit 1
  fi
  echo "Checksum verified ($3): $actual"
}

version="${1:-}"
url=""
case "$version" in
  1.6)
    url="https://openchargealliance.org/download/7b06ab293c68fb6b4f4ae0960e502579c1c5516aa2b7acf0fdcedba585b9ea7f"
    expected_sha256="2a1d80284ca60449e85951fc55bc0538b5d45bd6f97c6d9228745acacb52c11b"
    ;;
  # OCA replaces the 2.0.1 and 2.1 "all files" ZIPs whenever it publishes
  # errata, while the schema ZIP inside stays the same. So the checksum is of
  # that inner ZIP, which is what the code is generated from.
  2.0.1)
    url="https://openchargealliance.org/download/caaab79c63336ff203104d9940c8eba29adb7d324c384e0578f7f3b7265e03ac"
    expected_sha256="6279c40b74929cce7fca439622194a8890a0d250de5665f3e4d80ef8529c51ce"
    ;;
  2.1)
    url="https://openchargealliance.org/download/f6531d9fc45e3603186edb68e78b11c281b260f71af967330aaa611bda4888da"
    expected_sha256="af012407f31f6e24600068c0f96759115a40eadcacb48e0a10eae8ccaf1cc499"
    ;;
  1.6-security)
    [ -n "${2:-}" ] || usage
    expected_sha256="5c69b84a5b4efe99d90a6c432034f726894c51a02203c274c00c361caf15a889"
    ;;
  *)
    usage
    ;;
esac

out_dir=".scratch/ocpp${version}-raw"
mkdir -p .scratch

# The official ZIPs store some directories without the owner write bit, so
# a re-run over a previous extraction can fail to remove them — widen
# permissions first (ignore failure: out_dir may not exist yet).
chmod -R u+w "$out_dir" 2>/dev/null || true
rm -rf "$out_dir"

if [ -z "$url" ]; then
  zip_path="$2"
  verify "$zip_path" "$expected_sha256" "Security Whitepaper edition 4 JSON_schemas.zip"
  mkdir -p "$out_dir"
  unzip -q "$zip_path" -d "$out_dir"
else
  zip_path=".scratch/ocpp${version}.zip"
  echo "Downloading OCPP $version official ZIP..."
  curl -fsSL -o "$zip_path" "$url"
  if [ "$version" = 1.6 ]; then
    verify "$zip_path" "$expected_sha256" "OCPP 1.6 ZIP"
  fi
  mkdir -p "$out_dir"
  unzip -q "$zip_path" -d "$out_dir"
  rm -f "$zip_path"
fi

case "$version" in
  1.6)
    schema_dir="$out_dir/OCPP_1.6_documentation/schemas/json"
    ;;
  1.6-security)
    schema_dir="$out_dir/schema"
    ;;
  2.0.1|2.1)
    inner_zip="$(find "$out_dir" -iname '*part3_JSON_schemas.zip' | head -1)"
    if [ -z "$inner_zip" ]; then
      echo "could not find the nested Part 3 JSON Schemas ZIP inside $out_dir" >&2
      exit 1
    fi
    verify "$inner_zip" "$expected_sha256" "OCPP $version Part 3 JSON Schemas ZIP"
    unzip -q "$inner_zip" -d "$out_dir/json"
    schema_dir="$out_dir/json/$(basename "$inner_zip" .zip)"
    ;;
esac

echo "Extracted to $out_dir"
echo "Schema files: $schema_dir"
