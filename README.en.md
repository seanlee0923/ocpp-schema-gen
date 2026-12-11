# ocpp-schema-gen

An independent generator that lets anyone verify, from scratch, that the 387 generated Go files
in the [ocpp](https://github.com/seanlee0923/ocpp) repository's `v16`/`v201`/
`v21` packages faithfully reflect the official Open Charge Alliance (OCA) JSON Schema.

## Why this exists

`ocpp`'s generated types were originally produced by a one-off JavaScript tool that was
deliberately deleted after use — it never survived into git history. All that remains is the
SHA-256 checksum of the original OCA schema ZIP (see `ocpp/README.md`'s "OCA Schema 출처"
section).

A checksum only proves the *downloaded source schema* wasn't tampered with; it proves nothing
about whether the Go code actually generated from that schema faithfully reflects its
constraints. This repository closes that gap: starting from the same checksum-verified source
schema, it reimplements the generator from scratch and produces output that is **byte-identical**
to what's actually committed in `ocpp`. Instead of trusting a checksum, anyone can run this
repository themselves and verify `ocpp` faithfully transcribes the schema.

## Verified scope

| OCPP version | Files | Byte-identical to `ocpp` |
| --- | --- | --- |
| 1.6 | 56 | ✅ |
| 1.6 Security Whitepaper (Edition 4) | 22 | ✅ |
| 2.0.1 (Edition 4) | 128 | ✅ |
| 2.1 (Edition 2) | 181 | ✅ |

All of them are independently reproducible via the steps below; all 387 generated files
diff cleanly against `ocpp`'s actual committed files. As a further check, the generated files
were substituted into `ocpp`'s own `v16`/`v201`/`v21` packages in place and `ocpp`'s real
test suite (including `internal/validation`'s behavioral validation tests) was run unmodified
against them, confirming behavioral equivalence too.

## Reproducing it yourself

```sh
# 1. Download the official ZIPs, verify their SHA-256, and extract them.
./scripts/fetch.sh 1.6
./scripts/fetch.sh 2.0.1
./scripts/fetch.sh 2.1

# 2. Download the Security Whitepaper schemas by hand from
#    https://openchargealliance.org/my-oca/ocpp/ and pass the file.
./scripts/fetch.sh 1.6-security ~/Downloads/JSON_schemas.zip

# 3. Generate the Go files. -out-dir must be empty or not exist.
go run ./cmd/gen -version 1.6 -package v16 -out-dir .scratch/v16 \
  -schema-dir .scratch/ocpp1.6-raw/OCPP_1.6_documentation/schemas/json \
  -schema-dir .scratch/ocpp1.6-security-raw/schema
go run ./cmd/gen -version 2.0.1 -package v201 -out-dir .scratch/v201 \
  -schema-dir .scratch/ocpp2.0.1-raw/json/OCPP-2.0.1_part3_JSON_schemas
go run ./cmd/gen -version 2.1 -package v21 -out-dir .scratch/v21 \
  -schema-dir .scratch/ocpp2.1-raw/json/OCPP-2.1_part3_JSON_schemas

# 4. Compare with the files committed in ocpp. No output means they match.
for v in v16 v201 v21; do
  diff -rq .scratch/$v /path/to/ocpp/$v --exclude='*_test.go' --exclude=doc.go
done
```

`*_test.go` and `doc.go` are out of scope for this generator — they're hand-written (tests and
package documentation) and aren't derived from the schema.

The generator fails, rather than writing code, if it meets a JSON Schema keyword it does not
understand or if two different schemas would get the same Go type name, so that no constraint
goes missing silently.

## Source schema SHA-256

- OCPP 1.6 all files and errata ZIP:
  `2a1d80284ca60449e85951fc55bc0538b5d45bd6f97c6d9228745acacb52c11b`
- OCPP 1.6 Security Whitepaper edition 4, `JSON_schemas.zip`:
  `5c69b84a5b4efe99d90a6c432034f726894c51a02203c274c00c361caf15a889`
- OCPP 2.0.1 `OCPP-2.0.1_part3_JSON_schemas.zip`:
  `6279c40b74929cce7fca439622194a8890a0d250de5665f3e4d80ef8529c51ce`
- OCPP 2.1 `OCPP-2.1_part3_JSON_schemas.zip`:
  `af012407f31f6e24600068c0f96759115a40eadcacb48e0a10eae8ccaf1cc499`

`scripts/fetch.sh` checks these values automatically and fails immediately on a mismatch.

For 2.0.1 and 2.1 it checks the JSON Schema ZIP rather than the whole download: OCA replaces
the whole ZIP with every errata release while the schema ZIP stays the same. So these differ from
the whole-ZIP checksums in `ocpp/README.md`, which record the downloads of 2026-07-16.

## Layout

```
cmd/gen/               CLI entrypoint (-version, -schema-dir, -out-dir, -package)
internal/jsonschema/    JSON Schema parser (preserves property declaration order, resolves $ref/definitions)
internal/codegen/       parsed schema -> Go source (structs, enums, validation literals, customData)
scripts/fetch.sh        downloads the official ZIP, verifies its checksum, extracts it
```

`.scratch/` is gitignored — this repo never commits OCA's copyrighted schema source or generated
intermediate output (`ocpp` itself follows the same policy).

## Out of scope

- This repository is not wired into `ocpp`'s actual build/regeneration pipeline. It doesn't
  replace `ocpp`'s `v16`/`v201`/`v21` files directly — its purpose is independently proving
  reproducibility.
- No OCPP versions other than 1.6, 2.0.1, and 2.1 are covered.

## License

MIT License — this repository contains only generator code, no OCA-copyrighted schema content.
Copyright and licensing for the OCPP specification and its original JSON Schema belong to the
Open Charge Alliance.
