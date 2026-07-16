# V2-033 Plan 15 TDD Evidence

## RED

- `go test ./internal/importparser -run "Test.*ParseRun.*(Sample|Handoff|Scrub)" -count=1` exited `1`: the sample/handoff DTOs, shared service methods, scrubber, and HTTP handlers did not exist.
- `go test ./internal/api ./internal/httpserver -run "Test.*ParseRun.*(Sample|Handoff|Scrub)" -count=1` exited `1`: both internal route records and their distinct security-resolver options were absent.
- `go test ./cmd/core -run "Test.*ImportParseRun.*(Sample|Handoff)" -count=1` exited `1`: production token configuration and route-security wiring were absent.
- `go test ./internal/importparser -run "TestParseRunScrubIsDeterministic" -count=1` exited `1`: a non-canonical `stock_quantity` value reached the safe sample.

## GREEN

- One parser-owned scrubber now constructs every sample and handoff candidate list.
- Mapping sample and publish handoff use the existing parse-run service/store, distinct exact-scoped service identities, and one tenant transaction containing both the staged read and required purpose audit.
- The strict DTO allowlist excludes raw values, object/storage authority, filenames, formulas, image references, unknown fields, approval/apply instructions, and callable tool authority.
- Removed-value hashes use only row hash, source coordinate, and stable removal code; removed bytes never enter the hash.
- Handoff fetch is bounded at parser maximum plus one, filters to staged rows, and fails closed unless returned staged references exactly match the frozen staged count.

OpenAPI and generated TypeScript client work remains owned by Plan 17.
