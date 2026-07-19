# ocpp-schema-gen

An independent generator that lets anyone verify, from scratch, that the 365 generated Go files
in [github.com/seanlee0923/ocpp](https://github.com/seanlee0923/ocpp) (`ocpp-go`)'s `v16`/`v201`/
`v21` packages faithfully reflect the official Open Charge Alliance (OCA) JSON Schema.

## Why this exists

`ocpp-go`'s generated types were originally produced by a one-off JavaScript tool that was
deliberately deleted after use — it never survived into git history. All that remains is the
SHA-256 checksum of the original OCA schema ZIP (see `ocpp-go/README.md`'s "OCA Schema 출처"
section).

A checksum only proves the *downloaded source schema* wasn't tampered with; it proves nothing
about whether the Go code actually generated from that schema faithfully reflects its
constraints. This repository closes that gap: starting from the same checksum-verified source
schema, it reimplements the generator from scratch and produces output that is **byte-identical**
to what's actually committed in `ocpp-go`. Instead of trusting a checksum, anyone can run this
repository themselves and verify `ocpp-go` faithfully transcribes the schema.

## Verified scope

| OCPP version | Files | Byte-identical to `ocpp-go` |
| --- | --- | --- |
| 1.6 | 56 | ✅ |
| 2.0.1 (Edition 4) | 128 | ✅ |
| 2.1 (Edition 2) | 181 | ✅ |

All three versions are independently reproducible via the steps below; all 365 generated files
diff cleanly against `ocpp-go`'s actual committed files. As a further check, the generated files
were substituted into `ocpp-go`'s own `v16`/`v201`/`v21` packages in place and `ocpp-go`'s real
test suite (including `internal/validation`'s behavioral validation tests) was run unmodified
against them, confirming behavioral equivalence too.

## Reproducing it yourself

```sh
# 1. Download the official schema ZIP, verify its SHA-256, and extract it.
./scripts/fetch.sh 1.6      # or 2.0.1 / 2.1

# 2. Generate Go files from that version's schema.
go run ./cmd/gen \
  -version 1.6 \
  -schema-dir .scratch/ocpp1.6-raw/OCPP_1.6_documentation/schemas/json \
  -out-dir   .scratch/out16 \
  -package   v16

# For 2.0.1 / 2.1, use the "Schema files:" path fetch.sh prints — their ZIPs nest
# the JSON Schema files one level deeper inside their own inner ZIP.

# 3. With ocpp-go checked out locally, diff the output against its real committed files.
diff -rq .scratch/out16 /path/to/ocpp-go/v16 --exclude='*_test.go' --exclude=doc.go
```

`*_test.go` and `doc.go` are out of scope for this generator — they're hand-written (tests and
package documentation) and aren't derived from the schema.

## Source schema SHA-256 (matches `ocpp-go/README.md`)

- OCPP 1.6 all files and errata ZIP:
  `2a1d80284ca60449e85951fc55bc0538b5d45bd6f97c6d9228745acacb52c11b`
- OCPP 2.0.1 Edition 4 all files ZIP:
  `192482c82a5e27a2319d2142be2d8c074b68a22851ff5a12d0541efc1eda775a`
- OCPP 2.1 Edition 2 all files ZIP:
  `a306ddcca06936ba9de3c1c436d728fc74289367aa1c393f73b0deb2180c217e`

`scripts/fetch.sh` checks the download against these values automatically and fails immediately
on a mismatch.

## Layout

```
cmd/gen/               CLI entrypoint (-version, -schema-dir, -out-dir, -package)
internal/jsonschema/    JSON Schema parser (preserves property declaration order, resolves $ref/definitions)
internal/codegen/       parsed schema -> Go source (structs, enums, validation literals, customData)
scripts/fetch.sh        downloads the official ZIP, verifies its checksum, extracts it
```

`.scratch/` is gitignored — this repo never commits OCA's copyrighted schema source or generated
intermediate output (`ocpp-go` itself follows the same policy).

## Out of scope

- This repository is not wired into `ocpp-go`'s actual build/regeneration pipeline. It doesn't
  replace `ocpp-go`'s `v16`/`v201`/`v21` files directly — its purpose is independently proving
  reproducibility.
- No OCPP versions other than 1.6, 2.0.1, and 2.1 are covered.

## License

MIT License — this repository contains only generator code, no OCA-copyrighted schema content.
Copyright and licensing for the OCPP specification and its original JSON Schema belong to the
Open Charge Alliance.
