# v4 -> v5 salvage manifest

Decisions use four labels: **CLONE**, **PORT**, **REFERENCE**, and **DEFER**.

**CLONE means source snapshot, not architectural adoption.** Copied trees may contain legacy dependencies or dormant production paths. Each path must still be deliberately retained, rewritten, or removed when its vertical slice moves to v5.

| v4 area | Decision | v5 treatment |
| --- | --- | --- |
| Customer Expo app | CLONE | Copied into `v5/apps/customer-app` as the starting customer source snapshot. |
| Operator dashboard | CLONE | Copied into `v5/apps/operator-dashboard` as the starting store source snapshot. |
| TypeScript API client | CLONE | Copied into `v5/packages/api-client-ts`; regenerate/simplify contracts as slices move. |
| Shared TS config | CLONE | Copied because cloned packages depend on it, with v4-only repo-tool scripts removed. |
| Go Core handlers | PORT | Extract observable behavior only; rewrite behind v5 HTTP seam. |
| Go pure rules/normalizers | PORT | Translate selectively when tests/examples prove the rule is still needed. |
| SQL migrations/schema | REFERENCE | Use domain/schema knowledge; start v5 with a fresh minimal schema rather than migration history. |
| Legacy Phase 1 runner | REFERENCE | Supporting source for historical end-to-end behavior and diagnostics only. It is not the v5 Phase 1 acceptance authority; the real Owner Run is. |
| Catalog import mapping workflow | PORT | Keep upload -> parse -> map -> review -> publish behavior, collapse distributed machinery initially. |
| Picker app | DEFER | Keep in v4 until pilot operations prove a dedicated picker surface is necessary. |
| Rider app | DEFER | Keep in v4 until pilot operations prove a dedicated rider surface is necessary. |
| Owner/admin/onboarding surfaces | DEFER | Bring over only when a concrete pilot flow needs them. |
| River jobs / worker topology | DEFER | Inline work until latency/reliability requires jobs. |
| Kratos / TOTP step-up | DEFER | Legacy references inside cloned source snapshots are not v5 commitments; add minimum pilot auth only when required. |
| OpenBao / service identities | DEFER | No speculative secrets platform or internal machine identities. |
| Route registry / lifecycle attestation | DEFER | Keep HTTP routes as code; add governance only when there is a demonstrated need. |
| SeaweedFS / storage ingress | DEFER | Use simple object storage if/when uploads require persistence. |
| Variant cache / public edge | DEFER | Direct backend first. |
| Production deploy, TLS rotation, registry auth | REFERENCE | Preserve lessons in v4; choose managed deployment for prototype. |
| Backup/restore certification | REFERENCE | Reintroduce only for production pilot data requirements. |

## Converter policy

Automatic Go -> TypeScript conversion is permitted only for pure, dependency-light rules where behavior is already independently specified. It must not be used to carry Go framework types, `pgx` repositories, context plumbing, goroutine/concurrency structure, River jobs, service boundaries, or production topology into v5.
