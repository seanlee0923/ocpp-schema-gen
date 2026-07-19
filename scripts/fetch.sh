#!/usr/bin/env bash
# Downloads the official OCA OCPP schema ZIP for a given version, verifies
# its SHA-256 against the checksum recorded in this repo's README.md (the
# same checksum recorded in github.com/seanlee0923/ocpp's own README), and
# extracts the JSON Schema files into .scratch/ocpp<version>-raw/ (gitignored
# — never commit OCA's copyrighted schema content).
set -euo pipefail

version="${1:-}"
if [ -z "$version" ]; then
  echo "usage: $0 <1.6|2.0.1|2.1>" >&2
  exit 1
fi

case "$version" in
  1.6)
    url="https://openchargealliance.org/download/7b06ab293c68fb6b4f4ae0960e502579c1c5516aa2b7acf0fdcedba585b9ea7f"
    expected_sha256="2a1d80284ca60449e85951fc55bc0538b5d45bd6f97c6d9228745acacb52c11b"
    ;;
  2.0.1)
    url="https://openchargealliance.org/download/caaab79c63336ff203104d9940c8eba29adb7d324c384e0578f7f3b7265e03ac"
    expected_sha256="192482c82a5e27a2319d2142be2d8c074b68a22851ff5a12d0541efc1eda775a"
    ;;
  2.1)
    url="https://openchargealliance.org/download/f6531d9fc45e3603186edb68e78b11c281b260f71af967330aaa611bda4888da"
    expected_sha256="a306ddcca06936ba9de3c1c436d728fc74289367aa1c393f73b0deb2180c217e"
    ;;
  *)
    echo "unsupported version: $version" >&2
    exit 1
    ;;
esac

out_dir=".scratch/ocpp${version}-raw"
zip_path=".scratch/ocpp${version}.zip"
mkdir -p .scratch

echo "Downloading OCPP $version official ZIP..."
curl -sL -o "$zip_path" "$url"

actual_sha256="$(shasum -a 256 "$zip_path" | awk '{print $1}')"
if [ "$actual_sha256" != "$expected_sha256" ]; then
  echo "CHECKSUM MISMATCH for OCPP $version ZIP:" >&2
  echo "  expected: $expected_sha256" >&2
  echo "  actual:   $actual_sha256" >&2
  rm -f "$zip_path"
  exit 1
fi
echo "Checksum verified: $actual_sha256"

# The official ZIPs store some directories without the owner write bit, so
# a re-run over a previous extraction can fail to remove them — widen
# permissions first (ignore failure: out_dir may not exist yet).
chmod -R u+w "$out_dir" 2>/dev/null || true
rm -rf "$out_dir"
mkdir -p "$out_dir"
unzip -q "$zip_path" -d "$out_dir"
rm -f "$zip_path"

# OCPP 1.6's ZIP has the Part 3 JSON Schema files directly inside it
# (OCPP_1.6_documentation/schemas/json/). OCPP 2.0.1/2.1's ZIP instead
# nests them one level deeper, inside their own "part3 JSON schemas" ZIP
# (e.g. OCPP-2.0.1_all_files/OCPP-2.0.1_part3_JSON_schemas.zip) — extract
# that inner ZIP too, into <out_dir>/json/, so -schema-dir below always
# resolves to a real directory of *.json files without a manual step.
schema_dir="$out_dir"
case "$version" in
  2.0.1|2.1)
    inner_zip="$(find "$out_dir" -iname '*part3_JSON_schemas.zip' | head -1)"
    if [ -z "$inner_zip" ]; then
      echo "could not find the nested Part 3 JSON Schemas ZIP inside $out_dir" >&2
      exit 1
    fi
    unzip -q "$inner_zip" -d "$out_dir/json"
    schema_dir="$out_dir/json/$(basename "$inner_zip" .zip)"
    ;;
  1.6)
    schema_dir="$out_dir/OCPP_1.6_documentation/schemas/json"
    ;;
esac

echo "Extracted to $out_dir"
echo "Schema files: $schema_dir"
