# V2-033 Plan 08 XLSX Review

## Result

Plan 07 is review-clean at `12771f6a43b19e5f024459ba571d6f1f10807188`.
Final independent Terra, Luna OOXML-security, and Luna resource reviewers found
no remaining P0-P2 issues:

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

## Finding And Repair Chain

R1 confirmed relationship-path formula bypasses, omitted active-content
families, missing per-entry XML/depth bounds, unchecked relationship targets,
and XLSX row-alignment failures. `ed901f3` replaced path-prefix checks with a
relationship-resolved package model, bounded XML scanner, exact active-content
policy, safe target resolver, and centralized XLSX row alignment.

R2 confirmed two narrow gaps: conditional/data-validation formula elements and
standard OPC table/shared-string targets. `12771f6` added the exact formula
element set and safely supports both owner-relative `../tables/...` and
package-absolute `/xl/...` internal targets. An unmodified Excelize v2.11 table
workbook now passes while hostile targets remain denied. R3 approved the slice.

## Confirmed Contract

- ZIP paths, case collisions, entry counts, aggregate compressed/uncompressed
  size, per-XML 16 MiB size, token count, and depth are bounded.
- Workbook relationships resolve exact-case existing internal parts; external,
  URL/file/UNC/drive, escape, ambiguous, wrong-kind, and wrong-content targets
  fail closed.
- Relocated formulas, formula-bearing worksheet/table elements, hidden sheets,
  XLM/macro/dialog/chart sheets, ActiveX/controls, DDE/OLE/embedded objects,
  external links, connections, and query tables fail before Excelize opens.
- Excelize v2.11.0 is isolated inside `internal/importparser`, uses raw-cell
  streaming, bounded unzip/XML limits, and controlled temporary storage.
- The shared transactional consumer, context timeout, file/sheet/row/cell
  limits, row alignment, deterministic evidence, and cleanup remain intact.
- OSV, audit, license, SBOM, Grype, gosec, actionlint, and zizmor pass.

## Residual Gates

- `external_evidence`: the representative scrubbed pilot XLSX is unavailable.
- `inherited_global`: Gitleaks reports two historical findings in
  `tools/github-rulesets-verify/src/cli.test.mjs` at commit `775d83d9`; the
  V2-033 diff does not touch that surface.
- `dependency_blocker`: V2-029 Plan 06 has not published the verified readiness
  DTO and opaque byte-handle contract required by V2-033 Plan 09.
- `future_full_spec_gate`: Plans 09-21 remain blocked behind that dependency.

The independent Plan 01-08 delivery boundary is complete. Do not start Plan 09
or integrate V2-029 until its Plan 06 gate is review-clean and pushed.
