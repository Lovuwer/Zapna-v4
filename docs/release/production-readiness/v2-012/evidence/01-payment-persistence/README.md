# V2-012 Plan 01 Payment Persistence Evidence

Date: 2026-07-20

Scope: `V2-012-01-payment-persistence-and-guards`

Owning foundations: V2-004 tenant context, forced RLS, and idempotency;
V2-024 store identity. V2-068 retains refund-obligation and refundable-balance
authority. V2-048 is not a dependency.

## Result

- Independent review: `REVIEW_CLEAN`
- Production-readiness verdict for the declared Plan 01 scope:
  `APPROVE_PRODUCTION_READY`
- Reviewer: independent `gpt-5.6-luna`, reasoning effort `xhigh`
- Review thread: `019f7eee-7094-74d0-8e47-bee539090f19`

The first review found tenant/store lease-fence repetition, safe metadata,
integration-tag, and bounded-retry defects. All were corrected before the
reviewer issued the clean verdict. The reviewer accepted forced RLS plus
`REVOKE ALL ... FROM PUBLIC` as the current least-privilege boundary because
the accepted repository foundation publishes no application or worker
database-role names. This slice does not invent deployment roles.

## Fresh verification

All build and test commands ran on the fixed low-end Zapna cloud worker. The
real-Postgres command used a temporary PostgreSQL 16 container owned by this
slice only. It created a `NOSUPERUSER NOBYPASSRLS` test role, used an isolated
schema through `integrationdb.OpenMigrated`, and removed only its own named
container after the run. The ephemeral password is intentionally not retained
in this evidence.

| Command | Exit | Summary |
| --- | ---: | --- |
| `go test ./internal/storepayments -run "Test(Payment\|Guard\|Problem)" -count=1` | 0 | Focused state, validation, problem, and guard tests passed. |
| `go test ./internal/storepayments -count=1` | 0 | Package unit tests passed in 0.012s. |
| `ZAPNA_TEST_DATABASE_URL=<restricted-ephemeral-dsn> ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -tags=integration ./internal/storepayments -count=1` | 0 | Restricted-role PostgreSQL tests passed in 12.384s. |
| `corepack pnpm db:migration:check --report json` | 0 | `71` passed, `0` failed, `0` warnings. |
| `corepack pnpm repo:spec --report json` | 0 | `1` passed, `0` failed, `0` warnings. |
| `corepack pnpm repo:docs --report json` | 0 | `1` passed, `0` failed, `0` warnings. |
| `git diff --check` | 0 | No whitespace errors. |

The PostgreSQL suite proves:

- the migration owner is neither superuser nor `BYPASSRLS`;
- all three Plan 01 tables have enabled and forced RLS;
- missing tenant context exposes no payment-attempt rows;
- cross-tenant reads fail closed;
- concurrent creation yields exactly one logical attempt;
- config rotation cannot create a second provider order;
- wrong-store configuration lookup fails;
- stale attempt versions fail;
- expired reconciliation leases are recoverable and stale workers are fenced;
- fact outcome identities are unique and fact leases are fenced;
- Goose `Down` refuses while durable payment evidence exists and rolls forced
  RLS back into place.

## Artifacts

- Migration report:
  `/tmp/v2-012-plan01-db-gate-final.json`
- Spec report:
  `/tmp/v2-012-plan01-spec-final.json`
- Documentation report:
  `/tmp/v2-012-plan01-docs-final.json`

These paths are on the fixed V2-012 worker and contain no credentials or raw
provider payloads.

## Non-evidence runs

- The initial TDD focused test exited `1` with undefined Plan 01 symbols, as
  expected before implementation.
- One combined migration/package command exceeded the local SSH timeout and
  was treated as inconclusive.
- The first temporary PostgreSQL container lost its socket before tests began;
  its slice-owned cleanup trap removed only that container.
- One `gcloud` client process crashed while streaming a completed migration
  report. A later fresh migration run exited `0` and is the evidence recorded
  above.
