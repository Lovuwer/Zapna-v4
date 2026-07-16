# V2-033 Plan 15 TDD Evidence

## RED

- `go test ./internal/importparser -run "Test.*ParseRun.*(Sample|Handoff|Scrub)" -count=1` exited `1`: the sample/handoff DTOs, shared service methods, scrubber, and HTTP handlers did not exist.
- `go test ./internal/api ./internal/httpserver -run "Test.*ParseRun.*(Sample|Handoff|Scrub)" -count=1` exited `1`: both internal route records and their distinct security-resolver options were absent.
- `go test ./cmd/core -run "Test.*ImportParseRun.*(Sample|Handoff)" -count=1` exited `1`: production token configuration and route-security wiring were absent.
- `go test ./internal/importparser -run "TestParseRunScrubIsDeterministic" -count=1` exited `1`: a non-canonical `stock_quantity` value reached the safe sample.
- Repair RED: `go test ./internal/importparser -run "TestParseRunScrubFailClosedBoundaryProtectsSampleAndHandoff" -count=1` exited `1`. Payment IDs, cloud keys, JWTs, schemeless object references, and apostrophe/DDE formulas reached downstream responses, while a valid EAN was misclassified as PII.
- Repair RED: `go test ./cmd/core -run "TestImportParseRunSampleHandoffProductionCredentialsRejectPrivilegedIdentityCollisions" -count=1` exited `1`. Mapping and handoff token hashes and actor IDs could alias every established privileged runtime identity in the table.
- R2 scrub RED: `go test ./internal/importparser -run "TestParseRunScrub(RejectsStructuralReferencesAddressesAndOpaqueTokens|BarcodeAllowlistPreservesRetailIdentifiers)" -count=1` exited `1`. Abbreviated Indian address/PIN content, arbitrary-TLD hostname paths, a scheme-relative IP path, and an unrecognized mixed-class opaque token leaked through both sample and handoff; valid UPC-A and PLU identifiers were removed.
- R3 scrub RED: the same focused command exited `1`. An FTP authority, bare DNS/IP authorities, a single-label scheme-relative share, a colon/dot provider token, and a checksum-valid prefix-2 UPC-A exposed classifier ordering and separator gaps. The identical 12-digit value already remained removed outside the barcode field.

## GREEN

- One parser-owned scrubber now constructs every sample and handoff candidate list.
- Mapping sample and publish handoff use the existing parse-run service/store, distinct exact-scoped service identities, and one tenant transaction containing both the staged read and required purpose audit.
- The strict DTO allowlist excludes raw values, object/storage authority, filenames, formulas, image references, unknown fields, approval/apply instructions, and callable tool authority.
- Removed-value hashes use only row hash, source coordinate, and stable removal code; removed bytes never enter the hash.
- Handoff fetch is bounded at parser maximum plus one, filters to staged rows, and fails closed unless returned staged references exactly match the frozen staged count.
- Repair GREEN: one field-aware fail-closed boundary now classifies headers and every sample/handoff candidate. It rejects formatted Indian PII, payment/card IDs, bare credentials, JWT/cloud keys, schemeless object references, formula/DDE variants, oversized values, and image references while preserving checksum-valid EAN/GTIN values.
- Repair GREEN: the existing `nonEmptyValuesAreDistinct` validator now consumes one shared established-privilege inventory, and both downstream identities are checked against that inventory without adding a parallel validator.
- Repair GREEN: public removal hashes remain derived only from row hash, coordinate, and stable removal code; hostile-value substitution leaves the removal hash unchanged.
- R2 scrub GREEN: the same central classifier now recognizes hostname/IP references structurally through standard URL/IP parsing, common abbreviated-address/PIN shapes, and ambiguous high-entropy token shape. The barcode allowlist preserves PLU 4/5 and checksum-valid UPC-A/GTIN 8/13/14 while invalid-checksum and PII-shaped numeric values remain removed.
- R3 scrub GREEN: existing schemes are parsed directly, scheme-relative values require only a nonempty authority, and bare DNS/IP values are classified structurally. Opaque token classification measures mixed alphanumeric material while allowing provider separators, and only a field-valid barcode/PLU bypasses numeric PII classification.

OpenAPI and generated TypeScript client work remains owned by Plan 17.
