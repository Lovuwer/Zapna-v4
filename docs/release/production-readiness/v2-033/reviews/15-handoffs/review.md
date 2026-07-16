# V2-033 Plan 16 Review Evidence

## Initial Material Findings

- Terra confirmed P1 credential aliasing: the new mapping-sample and publish-handoff token hashes and actor IDs were distinct only from each other, not from established privileged runtime identities.
- Terra confirmed P1 privacy failure: the regex fall-through scrubber exposed classes of sensitive or active content and misclassified a legitimate EAN instead of enforcing one field-aware fail-closed output boundary.

## Owner Repair

- Reused `nonEmptyValuesAreDistinct` and extracted its existing established-privilege inventory once; no second credential validator or route-local checks were added.
- Replaced pass-by-default output with one ordered parser-owned boundary shared by sample headers, sample candidates, and handoff candidates. Candidate fields have explicit validation, and valid EAN/GTIN identifiers use their standard check digit.
- Focused RED/GREEN and affected-package evidence is recorded in `red-green.md` and `verification-commands.json`.

## R2 Review And Repair

- Independent rereview approved the credential-aliasing repair.
- The privacy rereview kept one P1 open for structural hostname/IP references, abbreviated Indian address/PIN data, ambiguous opaque tokens, and valid UPC-A/PLU handling.
- R2 repaired only the central classifier. It uses standard URL/IP parsing and DNS-label structure instead of a TLD list, keeps one abbreviated-address/PIN rule and one opaque-token shape, and extends the existing barcode check to PLU and UPC-A.

## R3 Review And Repair

- R3 confirmed the original privacy gaps fixed and retained one P1 for URL authority parsing order, bare/single-label authority forms, colon/dot provider-token separators, and barcode-versus-Aadhaar ordering.
- R3 again changed only the central classifier. Existing schemes and scheme-relative authorities use standard parsing directly; bare DNS/IP forms use the same host validator; opaque-token separators are normalized; and only field-valid barcodes bypass numeric PII removal.

Independent Terra/Luna rereview is still required. Until it completes, the slice remains `BLOCK_SLICE_SCOPE_PENDING_INDEPENDENT_REREVIEW` and production remains `BLOCK_NOT_PRODUCTION_READY`.
