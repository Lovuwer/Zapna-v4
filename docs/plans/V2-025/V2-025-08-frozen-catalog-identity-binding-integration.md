# V2-025 Frozen Catalog Identity Binding Integration Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans`,
> `test-driven-development`, `verification-before-completion`, and
> `zapna-cloud-worker`. Use Ponytail at `full`.

**Goal:** Persist one explicit, immutable catalog identity binding for every
accepted import row and make approval, apply, recovery, API contracts, and
evidence consume those frozen bindings.

**Architecture:** Before approval, an authorized tenant workflow mutation calls
the reviewed V2-024 Plan 16 capability inside the caller's single V2-004
transaction. V2-024 validates/allocates identities; V2-025 persists the exact
result, hashes the complete binding set, and completes the idempotent response
atomically. Approval freezes that set, and Plan 04 apply consumes it without
matching, deriving, or regenerating identities.

**Tech Stack:** Go 1.26.4, pgx v5, sqlc v1.29.0, PostgreSQL 16.8, V2-004
idempotency/RLS, V2-024 Plan 16, V2-026 authorization, V2-050 OpenAPI and
generated TypeScript clients.

---

## Planning baseline

- Docs-only planning base:
  `322f30acfcaf2b2a248edda8cfe21adb2cc8a062`.
- Before implementation, prove this commit, reviewed V2-024 Plans 16-17, and
  the latest review-clean V2-025 Plans 01-03 checkpoint are ancestors.
- Plan 04 implementation may be rebased onto that reviewed prerequisite only
  after Plan 09 approval; do not transplant production edits from the blocked
  pre-authority worktree.

## Authority correction and supersession

This append-only plan does not rewrite accepted Plans 01-07. It augments and
supersedes only these incomplete tasks:

- Plan 03 approval must require and freeze complete identity bindings.
- Plan 04 apply must consume frozen bindings and may not invent V2-024 IDs.
- Plan 05 must expose the binding mutation/read contract and include binding
  hashes in approval/apply requests and generated clients.
- Plan 06 evidence must include identity allocation, concurrency, RLS, replay,
  rollback, and no-auto-match proof.
- Plan 07 run detail must expose `identity_binding_set_hash` using the state
  presence rules below.

Plan 08 begins only after V2-024 Plans 16-17 have merged with dual
`APPROVE_SLICE_SCOPE`. Plan 04 remains blocked until Plans 08-09 are
review-clean and merged.

## Frozen domain contract

Add the exact public product vocabulary:

```go
type CatalogIdentityBinding struct {
	BindingID       string
	ImportRunID     string
	DecisionID      string
	StagedRowID     string
	DecisionVersion uint64
	ApprovedRowHash string
	Category        CatalogEntityBinding
	Product         CatalogEntityBinding
	Listing         CatalogEntityBinding
	Stock           CatalogEntityBinding
	ResolverVersion string
	BindingHash     string
	BindingVersion  uint64
}

type CatalogEntityBinding struct {
	Disposition       catalog.CatalogIdentityDisposition
	EntityID           string
	ExpectedStateHash  string
	ExpectedVersion    uint64
	RenameIntent       catalog.CatalogRenameIntent
	ApprovedName       string
	ProductID          string
	CategoryID         string
	ListingID          string
}

type BindCatalogIdentityCommand struct {
	ImportRunID          string
	DecisionID           string
	ExpectedRunVersion   uint64
	ExpectedRowVersion   uint64
	IdempotencyKey       string
	CanonicalRequestHash string
	Selections           catalog.CatalogRowIdentityRequest
}

type ApplyLedgerIdentityAgreement struct {
	ApplyLedgerID            string
	IdentityBindingSetHash   string
	CatalogPublishInputHash  string
	CatalogPublishLedgerID   string
	StoredResponseHash       string
}
```

The implementation may avoid importing catalog types in JSON-facing structs,
but it must use one closed semantic vocabulary, not parallel string rules.

`BindingHash` is lowercase prefixed SHA-256 over
`zapna.catalog-import.identity-binding.v1` and length-prefixed canonical:

- tenant/store/outlet, import run, decision, staged row, and exact decision
  version;
- the exact canonical approved-row hash, which already binds the normalized
  approved candidate and source-observation evidence;
- all four dispositions and resolved IDs;
- category/product/listing/stock relationships;
- expected state hashes and expected listing/stock versions;
- category/product rename intent and exact approved display name;
- resolver version.

`IdentityBindingSetHash` is SHA-256 over
`zapna.catalog-import.identity-binding-set.v1`, scope/import-run/version, and
all accepted bindings sorted by `(staged_row_id, decision_id, binding_id)`.
It includes each binding hash and binding version. Rejected/held rows cannot
have a live binding.

The persisted apply/recovery agreement uses exact columns and typed fields:

- `catalog_apply_ledger.approved_identity_binding_set_hash`;
- `catalog_publish_approval_evidence.v2_025_identity_binding_set_hash`;
- `catalog_publish_ledger.identity_binding_set_hash`;
- `ApplyLedger.IdentityBindingSetHash`,
  `ApplyLedger.ApplyLedgerID`,
  `ApplyLedger.CatalogPublishInputHash`, and
  `ApplyLedger.CatalogPublishLedgerID`;
- `ApplyImportResponse.IdentityBindingSetHash`;
- `CatalogApplyRecoveryFact.IdentityBindingSetHash` and its canonical digest.

`apply.go`, `apply_postgres.go`, and `recovery.go` compare these values rather
than accepting counts or presence as agreement. `ApplyLedgerID` is included in
the apply canonical request hash, stored-response hash, and recovery-fact
digest, not merely used as a lookup key. Stored response decoding compares its
exact ID and hash to the locked ledger before returning replay. A recovery
receipt must match `ApplyLedgerID`, identity binding set hash, V2-024 input
hash, and catalog publish ledger ID; any one-field mismatch is durable
repair-required evidence.

The following invariants are non-negotiable:

- every `accept`/`edit_accept` row has exactly one current binding before
  approval; no rejected/held binding enters the set;
- every binding carries the exact current canonical approved-row hash; a
  candidate edit, rename target change, or observation change makes the
  binding stale even if a corrupted adapter failed to advance a version;
- the binding contains explicit `existing` or `create_new` for category,
  product, listing, and stock, exact IDs/relationships, expected hashes/
  versions, explicit category/product rename intent, resolver version, and
  binding hash;
- barcode, local SKU, category hint, staged row, and Gemini output are never
  auto-match inputs;
- V2-024 allocates UUIDv4 values once inside the same binding transaction;
  V2-025 never generates catalog IDs;
- once allocated for a decision/entity, a create-new UUID is immutable.
  Pre-approval edits, disposition changes, deactivation/reactivation, replay,
  and recovery retain it as allocation evidence and reuse it if `create_new`
  becomes current again; no binding-row `DELETE` or replacement allocation is
  allowed;
- committed replay returns the stored binding bytes and never calls V2-024;
  ambiguous commit enters durable replay/recovery and never regenerates IDs;
  only durable proof of full rollback permits a fresh allocation attempt;
- binding mutation is allowed only before approval, increments binding and
  run versions, recomputes the set hash, and invalidates any stale approval
  input;
- approval evidence hash, approval stored response, apply-ledger frozen
  hashes, apply canonical request hash, V2-024 command hash, recovery fact
  digest, and final evidence all bind `IdentityBindingSetHash`;
- apply re-locks exact IDs in V2-024 order and rejects stale expected
  hashes/versions/relationships. It never falls back to matching.
- JSON/service commands never carry tenant/store/outlet, prior allocation IDs,
  binding hashes/versions, or proof bytes. The Postgres adapter derives the
  catalog scope from the V2-004 transaction and authorized run, binds it once
  into V2-024's immutable `catalog.TrustedCatalogScope`, locks current binding
  plus allocation-registry rows, and constructs the sealed
  `catalog.LockedAllocationProof`. A proof mismatch is corruption, not a
  request conflict.
- `IdentityBindingSetHash` is stored unchanged in approval evidence, pending
  and terminal apply ledger, Plan 04 canonical input hash, V2-024
  `CatalogPublishCommand`, prepared publish, catalog receipt, exact stored
  response, recovery fact digest, and run detail. Any unequal or missing
  required value becomes `repair_required`; recovery never republishes.

## State and API presence rules

`identity_binding_set_hash` is:

- absent for `created`, `validating`, `validation_failed`, `cancelled`, and
  `superseded`;
- optional for `preview_ready`, `review_in_progress`, and
  `approval_revoked`, because bindings may be incomplete;
- required canonical SHA-256 for `approved`, `applying`, `applied`,
  `apply_failed`, and `repair_required`.

Plan 08 explicitly augments Plan 07's owned read contract; it does not leave
that augmentation to Plan 07 prose. Modify:

- `services/core/internal/catalogimport/read.go` and `read_test.go`;
- `services/core/internal/catalogimport/service.go` and `service_test.go`;
- `services/core/internal/catalogimport/postgres.go` and
  `postgres_integration_test.go`;
- the Plan 07 handler/contract tests in serialized Stage D.

Add `IdentityBindingSetHash string` to both `ImportRunDetail` and
`CatalogImportRunResponse` (JSON
`identity_binding_set_hash,omitempty`). The adapter distinguishes SQL `NULL`
from text: forbidden states require `NULL`; optional states accept `NULL` or
one canonical prefixed lowercase SHA-256; required states require a canonical
value. Empty text, whitespace, uppercase, unprefixed/wrong-length hash,
forbidden present, and required absent are persisted-state corruption and map
to the existing safe dependency/repair response, never an empty successful
field.

The focused matrix covers every run state:

| State | SQL value | Read/API result |
|---|---|---|
| `created`, `validating`, `validation_failed`, `cancelled`, `superseded` | `NULL` only | omitted |
| `preview_ready`, `review_in_progress`, `approval_revoked` | `NULL` or canonical hash | omitted or exact hash |
| `approved`, `applying`, `applied`, `apply_failed`, `repair_required` | canonical hash only | exact hash |

Unit and live adapter tests exercise all 13 state/value combinations plus
every corruption shape above and assert JSON omission versus exact presence.

The binding mutation uses:

| Field | Exact contract |
|---|---|
| Method/path | `POST /v1/catalog-import/rows/{decision_id}/identity-binding` |
| Operation ID | `bindCatalogImportRowIdentity` |
| Capability | existing `catalog.import.decision.write` |
| Object predicate | exact tenant/store/outlet/import-run/decision membership |
| Guard | existing decision-write/validate guard; emergency pause denies mutation |
| Idempotency | required V2-004 stored-response strategy |
| Expected versions | run, decision row, and existing entity versions |
| Step-up | none; protected approval/apply remain the publication gates |

The body contains dispositions, selected existing IDs, expected listing/stock
versions, and rename intents. V2-024 computes the expected state hashes under
its transaction locks and V2-025 returns/persists them. The body contains no tenant/store/outlet scope,
allocated create-new ID, barcode/SKU/category hint, counts, or before/after
hash. The response returns the frozen safe binding plus run/binding versions
and `identity_binding_set_hash`.

Preview/decision and run-detail responses expose safe binding IDs,
dispositions, relationships, expected versions, resolver version, binding
hash, and set hash. They do not expose raw source rows, provenance values,
actors, idempotency material, or internal state payloads.

## Migration reservation and applied-state audit

Candidate only:

`services/core/migrations/202608010025_v2_025_catalog_identity_binding.sql`

Before creating that file and again before merge, the migration owner must:

1. fetch/prune refs and scan every local and remote ref for `202608010025`;
2. scan `git worktree list --porcelain`, tracked and untracked files in every
   worktree, and the coordinator migration registry;
3. query every declared development/test/staging migration ledger and record
   version, filename, applied time, and checksum without secrets;
4. verify the candidate is unused, unapplied, and not independently reserved.

If any ref/worktree owns the identifier but it is unapplied, reserve the next
coordinator-approved forward-only V2-025 identifier and update Plans 08-09
together before SQL exists. If any environment has applied the identifier
with any bytes, stop. Never edit, replace, renumber, or reuse an applied
migration.

## Exact persistence model

The forward migration creates
`public.catalog_import_identity_binding` with:

- tenant/store/outlet/import-run/decision/staged-row/binding UUIDs;
- decision and binding versions plus the canonical approved-row hash;
- four closed disposition columns;
- current category/product/listing/stock UUIDs, immutable per-entity allocated
  create-new UUIDs, explicit relationship UUIDs, and active/inactive/frozen
  binding state;
- four expected state hashes and listing/stock expected versions;
- category/product rename intents;
- resolver version, binding hash, created/updated/frozen timestamps.

It also creates one durable cross-kind allocation authority,
`public.catalog_identity_allocation_registry`, with scope, allocation UUID,
closed entity kind (`category|product|listing|stock`), import run, decision,
binding ID/hash/version, and closed lifecycle
(`reserved|frozen|consumed|retired`). Its primary key is
`(tenant_id, store_id, outlet_id, allocation_id)`, so the same UUID cannot be
used by two kinds. A secondary unique coordinate including `entity_kind`
supports exact joins. A deferred scoped FK connects registry and binding
records; allocation ID and kind are immutable, while the binding hash/version
may advance only with the same locked pre-approval binding update.

The binding service locks run, decision, binding, then registry rows ordered
by allocation UUID before calling V2-024. A first `create_new` receives one
random UUIDv4 from V2-024 and reserves it once in the registry in the same
transaction. Edit, replay, reactivation, ambiguous-commit recovery, approval,
and apply reuse that registry fact and never invoke the allocator. An injected
cross-kind collision loses on the single primary key; it is not silently
regenerated within the attempt. After a proven rollback, a new command attempt
may request one fresh random UUIDv4. Barrier tests prove both arrival orders,
one winner/one stable loser, no duplicate binding, and no kind-specific-index
escape.

It adds:

- one scoped primary key and one scoped unique decision binding;
- an exact FK to the row decision and import run;
- the single scoped allocation-registry primary key and supporting exact-join
  index above; no four independent kind-specific uniqueness indexes;
- closed enum/hash/version/relationship checks;
- forced RLS and the existing V2-025 tenant policy/grant pattern;
- triggers that make rejected/held bindings inactive without deleting
  allocation evidence, forbid allocation-ID replacement or mutation after
  approval, and reject scope/relationship drift and unfreezing;
- `identity_binding_set_hash` on `catalog_import_run`;
- V2-025-namespaced identity-contract/version and frozen-set-hash columns on
  `catalog_publish_approval_evidence`;
- identity-contract/version and approved-set-hash columns on
  `catalog_apply_ledger`;
- all-or-none/state checks requiring those hashes from approval onward.

The migration does not add IDs to V2-033, create V2-068 objects, or rewrite
any applied migration. It does not add, alter, check, or trigger
`catalog_publish_ledger.identity_binding_set_hash`: the reviewed V2-024 Plan
16 migration owns that receipt column before Plan 08 begins. Plan 08 only
reads and compares the V2-024 receipt through the reviewed generated query.

### Executable per-table SQL contract

The V2-025 migration adds named constraints and triggers; generic adapter
validation does not substitute for them.

`catalog_import_run.identity_binding_set_hash` uses
`catalog_import_run_identity_binding_set_hash_state_check`:

```sql
CONSTRAINT catalog_import_run_identity_binding_set_hash_state_check CHECK (
  (state IN ('created','validating','validation_failed','cancelled','superseded')
   AND identity_binding_set_hash IS NULL)
  OR
  (state IN ('preview_ready','review_in_progress','approval_revoked')
   AND (identity_binding_set_hash IS NULL
        OR (
          identity_binding_set_hash IS NOT NULL
          AND identity_binding_set_hash ~ '^sha256:[0-9a-f]{64}$'
        )))
  OR
  (state IN ('approved','applying','applied','apply_failed','repair_required')
   AND identity_binding_set_hash IS NOT NULL
   AND identity_binding_set_hash ~ '^sha256:[0-9a-f]{64}$')
);
```

`catalog_publish_approval_evidence` adds
`v2_025_identity_contract_version smallint` and
`v2_025_identity_binding_set_hash text`, plus:

```sql
CONSTRAINT catalog_publish_approval_v2_025_identity_tuple_check CHECK (
  (v2_025_identity_contract_version IS NULL
   AND v2_025_identity_binding_set_hash IS NULL)
  OR
  (v2_025_identity_contract_version = 1
   AND v2_025_identity_binding_set_hash IS NOT NULL
   AND v2_025_identity_binding_set_hash
       ~ '^sha256:[0-9a-f]{64}$')
)
```

The named `catalog_publish_approval_identity_binding_guard()` trigger requires
the version-1/canonical tuple on every new V2-025 approval row whose
`v2_025_apply_ledger_id` is non-null. Once present, neither value may change or
clear when evidence moves `approved -> revoked|superseded`. A legacy all-null
row remains revocable/supersedable, but cannot be reused for a new approval or
apply. The only allowed legacy null-to-version-1 transition is the existing
`Approve` generated query under run/decision/binding locks; it must match the
recomputed run hash and the pending apply-ledger tuple in the same transaction.

```sql
CREATE TRIGGER catalog_publish_approval_identity_binding_guard_trigger
BEFORE INSERT OR UPDATE OF
  state,
  v2_025_apply_ledger_id,
  v2_025_identity_contract_version,
  v2_025_identity_binding_set_hash
ON public.catalog_publish_approval_evidence
FOR EACH ROW
EXECUTE FUNCTION public.catalog_publish_approval_identity_binding_guard();
```

`catalog_apply_ledger` adds `identity_contract_version smallint` and
`approved_identity_binding_set_hash text`, plus:

```sql
CONSTRAINT catalog_apply_ledger_identity_tuple_check CHECK (
  (identity_contract_version IS NULL
   AND approved_identity_binding_set_hash IS NULL)
  OR
  (identity_contract_version = 1
   AND approved_identity_binding_set_hash IS NOT NULL
   AND approved_identity_binding_set_hash
       ~ '^sha256:[0-9a-f]{64}$')
)
```

The migration replaces the one-ledger-per-run unique constraint with a unique
partial index on `(tenant_id, store_id, outlet_id, import_run_id)` where
`apply_state = 'pending'`, and expands the closed apply state with
`approval_revoked`. The existing `Revoke` generated query transitions the
locked, never-started ledger `pending -> approval_revoked` in the same
transaction that revokes evidence. This preserves every approval generation
and permits a later approval to insert a new pending ledger rather than mutate
the revoked generation.

```sql
ALTER TABLE public.catalog_apply_ledger
  DROP CONSTRAINT
    catalog_apply_ledger_tenant_id_store_id_outlet_id_import_ru_key;
ALTER TABLE public.catalog_apply_ledger
  DROP CONSTRAINT catalog_apply_ledger_apply_state_check;
ALTER TABLE public.catalog_apply_ledger
  ADD CONSTRAINT catalog_apply_ledger_apply_state_check
  CHECK (apply_state IN (
    'pending','approval_revoked','applied','failed',
    'repair_required','rolled_forward'
  ));
CREATE UNIQUE INDEX catalog_apply_ledger_one_pending_run_uidx
  ON public.catalog_apply_ledger
    (tenant_id, store_id, outlet_id, import_run_id)
  WHERE apply_state = 'pending';
```

The named `catalog_apply_ledger_identity_binding_guard()` trigger requires the
version-1/canonical tuple on every new ledger insert, forbids clear/change once
present, and rejects any transition from `pending` to
`approval_revoked|applied|failed|repair_required|rolled_forward` while the
tuple is absent. A legacy all-null pending ledger may receive the tuple exactly
once only through the existing `Approve` generated query when the locked run
and approval evidence carry the same canonical hash; any other backfill is
rejected.

```sql
CREATE TRIGGER catalog_apply_ledger_identity_binding_guard_trigger
BEFORE INSERT OR UPDATE OF
  apply_state,
  identity_contract_version,
  approved_identity_binding_set_hash
ON public.catalog_apply_ledger
FOR EACH ROW
EXECUTE FUNCTION public.catalog_apply_ledger_identity_binding_guard();
```

The V2-024 Plan 16 prerequisite owns
`catalog_publish_ledger.identity_binding_set_hash`, its shape check,
insert-time required trigger for apply-linked receipts, and immutability
trigger. Plan 08 adds no receipt DDL. Its generated receipt read compares the
locked receipt hash with the apply ledger and treats a legacy null or any
mismatch as repair-required.

The run trigger behavior is exact:

- entering `created`, `validating`, `validation_failed`, `cancelled`, or
  `superseded` clears the run hash and deactivates, but never deletes,
  non-frozen bindings;
- `preview_ready` and `review_in_progress` permit `NULL` until the accepted set
  is complete, then recompute atomically after every binding change;
- entering `approval_revoked` from an approved state preserves the last
  canonical frozen hash; `NULL` remains allowed only for legacy rows that
  never had a V2-025 frozen approval;
- entering `approved` freezes bindings/registry and requires exact equality
  among recomputed run hash, approval evidence, and pending apply ledger;
- `applying`, `applied`, `apply_failed`, and `repair_required` may not change
  or clear the hash; attempts fail before row mutation;
- `approval_revoked -> review_in_progress` is accepted only through the sole
  operation defined below; every other unfreeze or binding-version advance is
  rejected;
- legacy all-null approval/apply/receipt rows remain readable but cannot enter
  a new apply transition until explicit reapproval creates complete matching
  tuples. Partial tuples are rejected.

The migration installs the exact run-guard event surface below; its function
enforces the state disjunction and sole-operation predicate above:

```sql
CREATE TRIGGER catalog_import_run_identity_binding_state_guard_trigger
BEFORE UPDATE OF state, identity_binding_set_hash
ON public.catalog_import_run
FOR EACH ROW
EXECUTE FUNCTION public.catalog_import_run_identity_binding_state_guard();
```

Schema and live tests exercise each table independently: null/partial/version
0/version 2/empty/uppercase/unprefixed/wrong-length/non-hex/canonical values;
insert, clear, change, revoke, supersede, pending-to-each-terminal transition,
old-ledger preservation/new-ledger creation on reapproval, active-ledger
partial uniqueness, legacy one-time approval backfill, receipt insert/update/
recovery, RLS, and rollback. Cross-table corruption tests mutate run,
evidence, apply ledger, and receipt one at a time and prove no apply, stored
response, replay, or recovery success is returned.

The NULL matrix is explicit: each of `approved`, `applying`, `applied`,
`apply_failed`, and `repair_required` rejects a null run hash; approval
evidence rejects version `1` with a null hash; apply ledger rejects version
`1` with a null hash and every pending-to-terminal transition with a null
tuple; the reviewed V2-024 receipt trigger rejects a non-null apply-ledger ID
with a null receipt hash. Tests prove PostgreSQL returns an error rather than
letting a regex evaluate to SQL `NULL`.

### Sole revoked-approval rebinding operation

The only authorized unfreeze is an existing `RecordDecision` request with
`ReopenRevokedApproval=true`. Before store access, that flagged branch requires
both existing
`catalog.import.decision.write` and `catalog.import.approve` capabilities plus
the existing decision and approve guards. It introduces no new route,
capability, protected action, step-up action, or free-standing store method;
the unflagged decision path retains its current authorization. The store then
begins the existing idempotency transaction, locks run/evidence/apply ledger,
and calls only the generated SQLC wrapper:

```sql
-- name: ReopenRevokedCatalogIdentityBindingsForReview :one
SELECT *
FROM public.reopen_revoked_catalog_identity_bindings_for_review_v1(
  @tenant_id::uuid,
  @store_id::uuid,
  @outlet_id::uuid,
  @import_run_id::uuid,
  @expected_run_version::bigint,
  @decision_id::uuid,
  @expected_decision_version::bigint,
  @expected_binding_set_hash::text,
  @request_id::uuid
);
```

The V2-025 migration owns exactly one narrow database authority:

```sql
CREATE FUNCTION public.catalog_identity_rebind_marker_v1(
  p_tenant_id uuid,
  p_store_id uuid,
  p_outlet_id uuid,
  p_import_run_id uuid,
  p_old_run_version bigint,
  p_request_id uuid
) RETURNS text
LANGUAGE sql
IMMUTABLE
STRICT
SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $function$
  SELECT concat(
    length(p_tenant_id::text), ':', p_tenant_id::text,
    length(p_store_id::text), ':', p_store_id::text,
    length(p_outlet_id::text), ':', p_outlet_id::text,
    length(p_import_run_id::text), ':', p_import_run_id::text,
    length(p_old_run_version::text), ':', p_old_run_version::text,
    length(p_request_id::text), ':', p_request_id::text
  )
$function$;
ALTER FUNCTION public.catalog_identity_rebind_marker_v1(
  uuid, uuid, uuid, uuid, bigint, uuid
) OWNER TO zapna_core_owner;
REVOKE ALL ON FUNCTION public.catalog_identity_rebind_marker_v1(
  uuid, uuid, uuid, uuid, bigint, uuid
) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;

CREATE FUNCTION
  public.reopen_revoked_catalog_identity_bindings_for_review_v1(
    p_tenant_id uuid,
    p_store_id uuid,
    p_outlet_id uuid,
    p_import_run_id uuid,
    p_expected_run_version bigint,
    p_decision_id uuid,
    p_expected_decision_version bigint,
    p_expected_binding_set_hash text,
    p_request_id uuid
  )
RETURNS TABLE (
  run_version bigint,
  reopened_binding_count integer,
  reopened_allocation_count integer
)
LANGUAGE plpgsql
VOLATILE
SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
SET row_security = on
AS $function$
DECLARE
  configured_tenant_id uuid;
  configured_request_id uuid;
  locked_run record;
  locked_evidence record;
  locked_ledger record;
  locked_decision_version bigint;
  marker text;
  accepted_decision_count integer;
  accepted_binding_count integer;
  expected_binding_count integer;
  referenced_allocation_count integer;
  matched_allocation_count integer;
  expected_allocation_count integer;
  updated_binding_count integer;
  updated_allocation_count integer;
  updated_run_version bigint;
BEGIN
  BEGIN
    configured_tenant_id :=
      NULLIF(current_setting('app.tenant_id', true), '')::uuid;
    configured_request_id :=
      NULLIF(current_setting('app.request_id', true), '')::uuid;
  EXCEPTION WHEN invalid_text_representation THEN
    RAISE EXCEPTION 'invalid catalog identity reopen context'
      USING ERRCODE = '42501';
  END;

  IF NOT pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER')
     OR current_user IS DISTINCT FROM 'zapna_core_owner'
     OR configured_tenant_id IS DISTINCT FROM p_tenant_id
     OR configured_request_id IS DISTINCT FROM p_request_id
     OR p_expected_binding_set_hash IS NULL
     OR p_expected_binding_set_hash
        !~ '^sha256:[0-9a-f]{64}$'
  THEN
    RAISE EXCEPTION 'catalog identity reopen authority required'
      USING ERRCODE = '42501';
  END IF;

  SELECT run.state, run.version, run.identity_binding_set_hash
  INTO STRICT locked_run
  FROM public.catalog_import_run AS run
  WHERE run.tenant_id = p_tenant_id
    AND run.store_id = p_store_id
    AND run.outlet_id = p_outlet_id
    AND run.import_run_id = p_import_run_id
  FOR UPDATE;

  SELECT evidence.state, evidence.v2_025_apply_ledger_id,
    evidence.v2_025_identity_binding_set_hash
  INTO STRICT locked_evidence
  FROM public.catalog_publish_approval_evidence AS evidence
  WHERE evidence.tenant_id = p_tenant_id
    AND evidence.store_id = p_store_id
    AND evidence.outlet_id = p_outlet_id
    AND evidence.source_import_run_id = p_import_run_id
    AND evidence.state = 'revoked'
  ORDER BY evidence.created_at DESC
  LIMIT 1
  FOR UPDATE;

  SELECT ledger.apply_state, ledger.approved_identity_binding_set_hash
  INTO STRICT locked_ledger
  FROM public.catalog_apply_ledger AS ledger
  WHERE ledger.tenant_id = p_tenant_id
    AND ledger.store_id = p_store_id
    AND ledger.outlet_id = p_outlet_id
    AND ledger.import_run_id = p_import_run_id
    AND ledger.apply_ledger_id = locked_evidence.v2_025_apply_ledger_id
  FOR UPDATE;

  SELECT decision.row_version
  INTO STRICT locked_decision_version
  FROM public.catalog_import_row_decision AS decision
  WHERE decision.tenant_id = p_tenant_id
    AND decision.store_id = p_store_id
    AND decision.outlet_id = p_outlet_id
    AND decision.import_run_id = p_import_run_id
    AND decision.decision_id = p_decision_id
  FOR UPDATE;

  IF locked_run.state IS DISTINCT FROM 'approval_revoked'
     OR locked_run.version IS DISTINCT FROM p_expected_run_version
     OR locked_decision_version IS DISTINCT FROM p_expected_decision_version
     OR locked_run.identity_binding_set_hash
        IS DISTINCT FROM p_expected_binding_set_hash
     OR locked_evidence.v2_025_identity_binding_set_hash
        IS DISTINCT FROM p_expected_binding_set_hash
     OR locked_ledger.apply_state IS DISTINCT FROM 'approval_revoked'
     OR locked_ledger.approved_identity_binding_set_hash
        IS DISTINCT FROM p_expected_binding_set_hash
     OR EXISTS (
       SELECT 1
       FROM public.catalog_publish_ledger AS receipt
       WHERE receipt.tenant_id = p_tenant_id
         AND receipt.store_id = p_store_id
         AND receipt.outlet_id = p_outlet_id
         AND receipt.apply_ledger_id =
           locked_evidence.v2_025_apply_ledger_id
     )
  THEN
    RAISE EXCEPTION 'stale catalog identity reopen'
      USING ERRCODE = '40001';
  END IF;

  PERFORM 1
  FROM public.catalog_import_row_decision AS decision
  WHERE decision.tenant_id = p_tenant_id
    AND decision.store_id = p_store_id
    AND decision.outlet_id = p_outlet_id
    AND decision.import_run_id = p_import_run_id
    AND decision.decision IN ('accept', 'edit_accept')
  ORDER BY decision.decision_id
  FOR UPDATE;

  PERFORM 1
  FROM public.catalog_import_identity_binding AS binding
  JOIN public.catalog_import_row_decision AS decision
    ON decision.tenant_id = binding.tenant_id
   AND decision.store_id = binding.store_id
   AND decision.outlet_id = binding.outlet_id
   AND decision.import_run_id = binding.import_run_id
   AND decision.decision_id = binding.decision_id
  WHERE binding.tenant_id = p_tenant_id
    AND binding.store_id = p_store_id
    AND binding.outlet_id = p_outlet_id
    AND binding.import_run_id = p_import_run_id
    AND decision.decision IN ('accept', 'edit_accept')
  ORDER BY binding.binding_id
  FOR UPDATE OF binding;

  SELECT count(DISTINCT decision.decision_id),
         count(binding.binding_id),
         count(binding.binding_id) FILTER (
           WHERE binding.binding_state = 'frozen'
             AND binding.frozen_at IS NOT NULL
         ),
         COALESCE(sum(
           (binding.category_disposition = 'create_new')::integer
           + (binding.product_disposition = 'create_new')::integer
           + (binding.listing_disposition = 'create_new')::integer
           + (binding.stock_disposition = 'create_new')::integer
         ) FILTER (
           WHERE binding.binding_state = 'frozen'
             AND binding.frozen_at IS NOT NULL
         ), 0)
    INTO accepted_decision_count, accepted_binding_count,
      expected_binding_count, referenced_allocation_count
  FROM public.catalog_import_row_decision AS decision
  LEFT JOIN public.catalog_import_identity_binding AS binding
    ON binding.tenant_id = decision.tenant_id
   AND binding.store_id = decision.store_id
   AND binding.outlet_id = decision.outlet_id
   AND binding.import_run_id = decision.import_run_id
   AND binding.decision_id = decision.decision_id
  WHERE decision.tenant_id = p_tenant_id
    AND decision.store_id = p_store_id
    AND decision.outlet_id = p_outlet_id
    AND decision.import_run_id = p_import_run_id
    AND decision.decision IN ('accept', 'edit_accept');

  PERFORM 1
  FROM public.catalog_identity_allocation_registry AS allocation
  JOIN public.catalog_import_identity_binding AS binding
    ON binding.tenant_id = allocation.tenant_id
   AND binding.store_id = allocation.store_id
   AND binding.outlet_id = allocation.outlet_id
   AND binding.import_run_id = allocation.import_run_id
  JOIN public.catalog_import_row_decision AS decision
    ON decision.tenant_id = binding.tenant_id
   AND decision.store_id = binding.store_id
   AND decision.outlet_id = binding.outlet_id
   AND decision.import_run_id = binding.import_run_id
   AND decision.decision_id = binding.decision_id
  WHERE allocation.tenant_id = p_tenant_id
    AND allocation.store_id = p_store_id
    AND allocation.outlet_id = p_outlet_id
    AND allocation.import_run_id = p_import_run_id
    AND decision.decision IN ('accept', 'edit_accept')
    AND binding.binding_state = 'frozen'
    AND binding.frozen_at IS NOT NULL
    AND (
      (allocation.entity_kind = 'category'
       AND binding.category_disposition = 'create_new'
       AND allocation.allocation_id = binding.category_id)
      OR
      (allocation.entity_kind = 'product'
       AND binding.product_disposition = 'create_new'
       AND allocation.allocation_id = binding.product_id)
      OR
      (allocation.entity_kind = 'listing'
       AND binding.listing_disposition = 'create_new'
       AND allocation.allocation_id = binding.listing_id)
      OR
      (allocation.entity_kind = 'stock'
       AND binding.stock_disposition = 'create_new'
       AND allocation.allocation_id = binding.stock_id)
    )
  ORDER BY allocation.allocation_id
  FOR UPDATE OF allocation;

  SELECT count(*),
         count(*) FILTER (WHERE allocation.lifecycle = 'frozen')
    INTO matched_allocation_count, expected_allocation_count
  FROM public.catalog_identity_allocation_registry AS allocation
  JOIN public.catalog_import_identity_binding AS binding
    ON binding.tenant_id = allocation.tenant_id
   AND binding.store_id = allocation.store_id
   AND binding.outlet_id = allocation.outlet_id
   AND binding.import_run_id = allocation.import_run_id
  JOIN public.catalog_import_row_decision AS decision
    ON decision.tenant_id = binding.tenant_id
   AND decision.store_id = binding.store_id
   AND decision.outlet_id = binding.outlet_id
   AND decision.import_run_id = binding.import_run_id
   AND decision.decision_id = binding.decision_id
  WHERE allocation.tenant_id = p_tenant_id
    AND allocation.store_id = p_store_id
    AND allocation.outlet_id = p_outlet_id
    AND allocation.import_run_id = p_import_run_id
    AND decision.decision IN ('accept', 'edit_accept')
    AND binding.binding_state = 'frozen'
    AND binding.frozen_at IS NOT NULL
    AND (
      (allocation.entity_kind = 'category'
       AND binding.category_disposition = 'create_new'
       AND allocation.allocation_id = binding.category_id)
      OR
      (allocation.entity_kind = 'product'
       AND binding.product_disposition = 'create_new'
       AND allocation.allocation_id = binding.product_id)
      OR
      (allocation.entity_kind = 'listing'
       AND binding.listing_disposition = 'create_new'
       AND allocation.allocation_id = binding.listing_id)
      OR
      (allocation.entity_kind = 'stock'
       AND binding.stock_disposition = 'create_new'
       AND allocation.allocation_id = binding.stock_id)
    );

  IF accepted_decision_count = 0
     OR accepted_binding_count <> accepted_decision_count
     OR expected_binding_count <> accepted_decision_count
     OR matched_allocation_count <> referenced_allocation_count
     OR expected_allocation_count <> referenced_allocation_count
  THEN
    RAISE EXCEPTION
      'catalog identity reopen requires complete frozen accepted set'
      USING ERRCODE = '23514';
  END IF;

  marker := public.catalog_identity_rebind_marker_v1(
    p_tenant_id, p_store_id, p_outlet_id, p_import_run_id,
    p_expected_run_version, p_request_id
  );
  PERFORM set_config('app.v2_025_rebind_context', marker, true);

  UPDATE public.catalog_import_run
  SET state = 'review_in_progress',
      identity_binding_set_hash = NULL,
      version = version + 1
  WHERE tenant_id = p_tenant_id
    AND store_id = p_store_id
    AND outlet_id = p_outlet_id
    AND import_run_id = p_import_run_id
    AND version = p_expected_run_version
  RETURNING version INTO STRICT updated_run_version;

  UPDATE public.catalog_import_identity_binding AS binding
  SET binding_state = 'inactive',
      frozen_at = NULL,
      binding_version = binding_version + 1
  FROM public.catalog_import_row_decision AS decision
  WHERE binding.tenant_id = p_tenant_id
    AND binding.store_id = p_store_id
    AND binding.outlet_id = p_outlet_id
    AND binding.import_run_id = p_import_run_id
    AND decision.tenant_id = binding.tenant_id
    AND decision.store_id = binding.store_id
    AND decision.outlet_id = binding.outlet_id
    AND decision.import_run_id = binding.import_run_id
    AND decision.decision_id = binding.decision_id
    AND decision.decision IN ('accept', 'edit_accept')
    AND binding.binding_state = 'frozen'
    AND binding.frozen_at IS NOT NULL;
  GET DIAGNOSTICS updated_binding_count = ROW_COUNT;

  UPDATE public.catalog_identity_allocation_registry AS allocation
  SET lifecycle = 'reserved',
      binding_version = allocation.binding_version + 1
  FROM public.catalog_import_identity_binding AS binding,
       public.catalog_import_row_decision AS decision
  WHERE allocation.tenant_id = p_tenant_id
    AND allocation.store_id = p_store_id
    AND allocation.outlet_id = p_outlet_id
    AND allocation.import_run_id = p_import_run_id
    AND binding.tenant_id = allocation.tenant_id
    AND binding.store_id = allocation.store_id
    AND binding.outlet_id = allocation.outlet_id
    AND binding.import_run_id = allocation.import_run_id
    AND decision.tenant_id = binding.tenant_id
    AND decision.store_id = binding.store_id
    AND decision.outlet_id = binding.outlet_id
    AND decision.import_run_id = binding.import_run_id
    AND decision.decision_id = binding.decision_id
    AND decision.decision IN ('accept', 'edit_accept')
    AND allocation.lifecycle = 'frozen'
    AND (
      (allocation.entity_kind = 'category'
       AND binding.category_disposition = 'create_new'
       AND allocation.allocation_id = binding.category_id)
      OR
      (allocation.entity_kind = 'product'
       AND binding.product_disposition = 'create_new'
       AND allocation.allocation_id = binding.product_id)
      OR
      (allocation.entity_kind = 'listing'
       AND binding.listing_disposition = 'create_new'
       AND allocation.allocation_id = binding.listing_id)
      OR
      (allocation.entity_kind = 'stock'
       AND binding.stock_disposition = 'create_new'
       AND allocation.allocation_id = binding.stock_id)
    );
  GET DIAGNOSTICS updated_allocation_count = ROW_COUNT;

  IF updated_binding_count IS DISTINCT FROM expected_binding_count
     OR updated_allocation_count IS DISTINCT FROM expected_allocation_count
  THEN
    RAISE EXCEPTION 'partial catalog identity reopen'
      USING ERRCODE = '40001';
  END IF;

  PERFORM set_config('app.v2_025_rebind_context', '', true);
  RETURN QUERY
  SELECT updated_run_version, updated_binding_count,
    updated_allocation_count;
END
$function$;

ALTER FUNCTION
  public.reopen_revoked_catalog_identity_bindings_for_review_v1(
    uuid, uuid, uuid, uuid, bigint, uuid, bigint, text, uuid
  ) OWNER TO zapna_core_owner;
REVOKE ALL ON FUNCTION
  public.reopen_revoked_catalog_identity_bindings_for_review_v1(
    uuid, uuid, uuid, uuid, bigint, uuid, bigint, text, uuid
  ) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
GRANT EXECUTE ON FUNCTION
  public.reopen_revoked_catalog_identity_bindings_for_review_v1(
    uuid, uuid, uuid, uuid, bigint, uuid, bigint, text, uuid
  ) TO zapna_core_runtime;
```

`zapna_core_owner` is the existing `NOLOGIN NOBYPASSRLS` V2-004 object owner;
no role is created. The function rejects unless `session_user` is a member of
`zapna_core_runtime`, `current_user = 'zapna_core_owner'`, `app.tenant_id` and
`app.request_id` exactly match the typed arguments, every UUID/version/hash is
canonical, and the exact scoped rows below lock and agree. The fixed
`pg_catalog, pg_temp` search path requires every application relation to be
qualified `public.`. Runtime receives only `EXECUTE` on this function; PUBLIC,
the migrator, parser/maintenance groups, and support roles receive none.

Before its updates, the function sets one transaction-local marker,
`app.v2_025_rebind_context`, to the exact length-prefixed
tenant/store/outlet/run/old-run-version/request tuple. The run, binding, and
allocation-registry guard trigger functions remain `SECURITY INVOKER` and
permit their otherwise-forbidden transitions only when both:

- `current_user = 'zapna_core_owner'`; and
- the marker exactly equals the trigger row's scope/run/old version plus the
  current `app.request_id`.

The run guard's exceptional branch is exact:

```sql
IF OLD.state = 'approval_revoked'
   AND NEW.state = 'review_in_progress'
THEN
  expected_marker :=
    public.catalog_identity_rebind_marker_v1(
      OLD.tenant_id,
      OLD.store_id,
      OLD.outlet_id,
      OLD.import_run_id,
      OLD.version,
      NULLIF(current_setting('app.request_id', true), '')::uuid
    );
  IF current_user IS DISTINCT FROM 'zapna_core_owner'
     OR current_setting('app.v2_025_rebind_context', true)
        IS DISTINCT FROM expected_marker
  THEN
    RAISE EXCEPTION 'catalog identity reopen authority required'
      USING ERRCODE = '42501';
  END IF;
END IF;
```

`catalog_identity_rebind_marker_v1` is an immutable, V2-025-owned
length-prefixed formatter, not an authorizer; EXECUTE is revoked from PUBLIC,
runtime, and migrator. Binding and allocation guards call the same formatter
with the locked parent run's old version and apply the identical
`current_user`/`IS DISTINCT FROM` test before allowing their exceptional
transitions.

The function clears the marker before returning. A runtime caller can set the
same custom setting but remains the runtime login/current user, so direct
equivalent DML still fails. A schema/source test proves this function is the
only `SECURITY DEFINER` routine containing
`app.v2_025_rebind_context`; no generic privileged executor or authorization
framework is introduced. Trigger functions have `EXECUTE` revoked from PUBLIC,
runtime, and migrator because PostgreSQL invokes them only as triggers.

It is legal only when the locked run is `approval_revoked`, the request's run
and decision versions match, approval evidence is `revoked`, its apply ledger
is `approval_revoked`, no catalog receipt exists, and the old run/evidence/
ledger/binding-set hashes agree. In one CTE and transaction it:

1. transitions the run to `review_in_progress` and sets the optional run
   identity-set hash to `NULL`;
2. changes every frozen binding for the run to `inactive`, clears only
   `frozen_at`, and increments each binding version exactly once;
3. changes matching allocation-registry lifecycle `frozen -> reserved`,
   advances its binding version/hash coordinate, and preserves allocation UUID
   and entity kind;
4. preserves revoked approval evidence and the `approval_revoked` apply ledger
   as immutable historical facts; the next `Approve` must insert a new pending
   ledger and new approval evidence with a complete matching version-1
   agreement before apply;
5. records the decision mutation and exact stored response atomically.

The security-definer function locks and validates the complete frozen accepted
binding set before setting the marker or updating. Completeness is exactly one
frozen binding for each current `accept`/`edit_accept` decision, plus one
frozen registry row for each category/product/listing/stock entity whose
accepted binding disposition is `create_new`. A run whose accepted frozen set
uses only `existing` dispositions therefore requires and updates zero
allocation rows. Inactive bindings retained for rejected/held decisions and
registry rows retained from an earlier `create_new` disposition but no longer
referenced by the accepted binding set neither block nor participate in the
reopen.

The binding guard permits frozen-to-inactive/unfrozen and registry
`frozen -> reserved` only for those accepted/referenced rows under the owner/
marker conditions above with expected old/new binding versions. Direct
runtime-role run/binding/registry DML—even with the same values and a forged
marker—a second reopen, another source state, missing/mismatched historical
facts, application started, receipt present, a missing/non-frozen binding in
the accepted set, a missing/non-frozen referenced allocation, or clearing/
replacing allocated IDs fails and rolls back.

Unit, ACL/catalog, generated-query-shape, and barrier-controlled live tests
prove the exact owner/flags/search-path/row-security/proacl inventory, PUBLIC
revoke/runtime-only execute, no runtime owner membership or `SET ROLE`,
function happy path, direct equivalent runtime DML denial, forged/missing
marker denial, exact replay, key reuse, concurrent reopen, cancellation,
every rejected predicate, version increments, UUID preservation, and rollback
after each lock/update boundary. Both concurrent calls serialize; one commits
and the other returns stale with no partial state.

The live matrix includes: an all-existing accepted set with zero allocation
rows; mixed accepted and rejected/held decisions with retained inactive
bindings; an accepted binding changed from `create_new` to `existing` with its
prior allocation retained and unreferenced; and corruption where one accepted
binding or one allocation referenced by an accepted `create_new` disposition
is missing or not frozen. The first three reopen successfully without
mutating retained rows; each corruption case fails before the marker and
leaves the run, bindings, registry, evidence, and ledger unchanged.

## Owned files by serialized stage

### Stage A: domain and transaction-bound product mutation

- Create `services/core/internal/catalogimport/identity_binding.go`.
- Create `services/core/internal/catalogimport/identity_binding_test.go`.
- Modify `services/core/internal/catalogimport/types.go`.
- Modify `services/core/internal/catalogimport/types_test.go`.
- Modify `services/core/internal/catalogimport/service.go`.
- Modify `services/core/internal/catalogimport/service_test.go`.
- Modify `services/core/internal/catalogimport/decisions.go` and focused tests.

### Stage B: forward persistence and generated queries

- Create the allocator-approved migration candidate named above.
- Modify `services/core/internal/db/queries/v2_025_catalog_import.sql`.
- Regenerate `services/core/internal/db/queries_v2_025.go`.
- Modify `services/core/internal/db/v2_025_catalog_import_schema_test.go`.
- Modify `services/core/internal/db/v2_025_catalog_import_integration_test.go`.
- Create
  `services/core/internal/db/v2_025_catalog_identity_binding_integration_test.go`.
- Modify `services/core/internal/catalogimport/postgres.go`.
- Modify `services/core/internal/catalogimport/postgres_integration_test.go`.
- Modify `services/core/internal/catalogimport/read.go`.
- Modify `services/core/internal/catalogimport/read_test.go`.

### Stage C: approval and atomic apply integration

- Modify `services/core/internal/catalogimport/approval.go` and approval tests.
- Modify `services/core/internal/catalogimport/preview.go` and preview tests
  only for binding-set canonical hashing; normalized candidates remain
  unchanged.
- Create/modify Plan 04 owned `services/core/internal/catalogimport/apply.go`,
  `apply_postgres.go`, `apply_test.go`, and
  `apply_postgres_integration_test.go`.
- Modify Plan 04
  `services/core/internal/catalogimport/recovery.go`,
  `recovery_test.go`, and `recovery_postgres_integration_test.go` only to bind
  and verify the identity-set agreement.
- Consume V2-024 Plan 16 through its transaction binder; do not add V2-024 SQL
  or IDs in `catalogimport`.

### Stage D: serialized V2-050 integration

Only the sole V2-050 integration owner may modify:

- `services/core/internal/catalogimport/handlers.go` and `handlers_test.go`;
- `services/core/internal/api/route_record.go`, `openapi.go`, and focused tests;
- `services/core/internal/httpserver/server.go` and focused route tests;
- `services/core/cmd/core/main.go` and composition tests;
- `packages/api-contracts/openapi/core.v1.json`;
- `packages/api-contracts/openapi/core-service.v1.openapi.json`;
- the matching compatibility baselines;
- `packages/api-client-ts/src/generated/core.ts`;
- `packages/api-client-ts/openapi-client-manifest.json`;
- generated-client fixtures/tests.

No other agent may edit these shared files concurrently.

## Task 1: RED/GREEN frozen binding values

- [ ] Add failing fixture tests for canonical binding/set hashes, map/input
  order stability, hash drift for every field, defensive copies, malformed
  dispositions/relationships, and no matching fields.
- [ ] Run RED through the cloud worker:

```powershell
Push-Location services/core
go test ./internal/catalogimport -run '^TestCatalogIdentityBinding' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -eq 0) { throw 'binding tests must fail before implementation' }
```

- [ ] Implement the minimal immutable types and canonical hash functions.
- [ ] Run GREEN and `go vet ./internal/catalogimport`.
- [ ] Commit Stage A domain files as
  `feat(v2-025): define frozen catalog identity bindings`.

## Task 2: RED/GREEN the binding service command

- [ ] Write service/store tests proving capability and guard checks occur
  before persistence, full trusted scope, exact versions, canonical request
  hash, one V2-024 delegation, replay-before-domain-work, and safe problems.
- [ ] Implement `BindCatalogIdentity` on `Service`/`WorkflowStore`. It must use
  `CapabilityDecisionWrite`; do not invent a capability or protected action.
- [ ] Add tests for key reuse, concurrent same key, concurrent different keys,
  stale run/decision, revoked/approved state, cancellation, and dependency
  failure.
- [ ] Run focused unit/race gates:

```powershell
Push-Location services/core
go test ./internal/catalogimport -run '^Test(BindCatalogIdentity|CatalogIdentityBindingService|CatalogIdentityBindingReplay)$' -count=1
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
go test -race ./internal/catalogimport -run '^TestBindCatalogIdentityConcurrent' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

- [ ] Commit as `feat(v2-025): add catalog identity binding command`.

## Task 3: Reserve and implement forward persistence

- [ ] Obtain the exclusive database lease and complete the all-ref/worktree/
  untracked/applied migration audit before creating SQL.
- [ ] Add RED schema tests for table/columns/checks/FKs, the single cross-kind
  registry primary key, trigger immutability, the complete run-state
  disjunction, approval-evidence and apply-ledger all-or-none/version checks,
  apply-ledger `approval_revoked` state/active partial uniqueness, receipt
  prerequisite ownership, forced RLS, grants, and forbidden upstream objects.
- [ ] Create the approved forward migration and generated queries:
  lock run then decision, insert/update pre-approval binding, list complete
  accepted binding set in stable order, freeze set, and read frozen set for
  apply. No handwritten adapter SQL.
- [ ] Add
  `ReopenRevokedCatalogIdentityBindingsForReview` only to
  `queries/v2_025_catalog_import.sql` and call it only from `RecordDecision`.
  Implement only the named V2-025 `SECURITY DEFINER` function/ACL/owner/marker
  contract above. Add flagged/unflagged capability/guard-order tests,
  SQLC-query/static-call-site tests, exact `pg_proc`/`proacl`/owner/role/search-
  path/row-security inventory tests, and trigger-bypass live tests for every
  predicate and atomic effect in the sole-operation section.
- [ ] As the runtime login, attempt direct equivalent run, binding, and
  registry DML with no marker and a forged exact marker; require SQLSTATE
  `42501`/stable transition rejection and unchanged rows. Then call the
  granted function and prove atomic success, RLS scope, cancellation rollback,
  barrier serialization, and no second authorized definer/marker writer.
- [ ] Add live reopen cases for: all accepted bindings using `existing` with
  zero referenced allocations; accepted plus rejected/held decisions whose
  inactive bindings are retained; a retained prior allocation after its
  accepted binding changes from `create_new` to `existing`; and a partial
  frozen accepted set caused separately by a missing/non-frozen accepted
  binding and a missing/non-frozen allocation referenced by accepted
  `create_new`. Require success and no retained-row mutation for the first
  three, pre-marker rollback for each corruption case, and exact updated-row
  counts over accepted bindings/referenced allocations only.
- [ ] Add per-table live corruption matrices for run, approval evidence, apply
  ledger, and the read-only V2-024 receipt prerequisite. Cover null/partial/
  malformed/version drift, insert and transition guards, immutable updates,
  legacy behavior, reapproval generations, cross-table mismatches, and
  rollback.
- [ ] Generate sqlc twice and require the second run clean.
- [ ] Implement the Postgres command in one `coredb.WithTenant`: `BeginTx`,
  replay/key-reuse handling, run/decision locks, V2-024 Plan 16 call, binding
  persistence, set-hash recomputation, safe audit, exact response completion,
  commit, and prepared-completion publish.
- [ ] Lock binding and registry rows, construct only the sealed V2-024
  `LockedAllocationProof`, and never copy a raw prior allocation into a
  service/request command. Tests prove edit, deactivate/reactivate, replay,
  recovery, malicious/cross-scope input, and wrong binding hash/version do not
  call the UUID factory again.
- [ ] Add barrier-controlled cross-kind UUID collision tests against the
  single registry key. Assert one random UUIDv4 allocation per new entity per
  attempt, one winner/one stable loser in both arrival orders, no in-attempt
  regeneration, and a fresh UUID only after proven rollback and a fresh
  command attempt.
- [ ] Add rollback injection after every boundary. A committed replay cannot
  call the UUID factory; an ambiguous result cannot retry allocation.
- [ ] Run clean-head and pre-migration-head application plus two-tenant RLS,
  same-ID stale serialization, distinct create-new IDs, exact replay, key
  reuse, concurrency, cancellation, and rollback live tests.
- [ ] Run the persistence gates serially:

```powershell
corepack pnpm db:migration:check --report json --spec V2-025
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Push-Location services/core
sqlc generate -f sqlc.yaml
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
$firstGeneratedHash=(Get-FileHash internal/db/queries_v2_025.go -Algorithm SHA256).Hash
sqlc generate -f sqlc.yaml
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
$secondGeneratedHash=(Get-FileHash internal/db/queries_v2_025.go -Algorithm SHA256).Hash
if ($firstGeneratedHash -ne $secondGeneratedHash) {
  Pop-Location
  throw 'second sqlc generation changed queries_v2_025.go'
}
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
go test -tags=integration -p=1 -count=1 -v ./internal/db ./internal/catalogimport -run '^Test.*CatalogIdentityBinding.*(Migration|RLS|Concurrent|Replay|Rollback|Integration)$'
$code=$LASTEXITCODE
Remove-Item Env:ZAPNA_REQUIRE_INTEGRATION_DB
Pop-Location
if ($code -ne 0) { exit $code }
```

- [ ] Record and release the DB lease. Commit as
  `feat(v2-025): persist catalog identity bindings`.

## Task 4: Freeze bindings in approval

- [ ] Add failing tests requiring exactly one current binding per accepted row,
  none for rejected/held rows, matching decision versions and approved-row
  hashes, and a canonical set hash.
- [ ] Extend approval target/request/evidence hashing and pending apply-ledger
  creation with `IdentityBindingSetHash`.
- [ ] Freeze binding rows in the same approval transaction. Any missing,
  extra, stale, mutated, wrong-scope, or resolver-version binding rolls back
  approval and ledger creation.
- [ ] Prove decision/binding mutation after approval is denied, while revoke
  transitions the never-started pending ledger to `approval_revoked` and
  preserves its immutable binding agreement. Prove the sole `RecordDecision`
  reopen advances binding versions/preserves allocation IDs and that
  reapproval inserts a new evidence generation and pending ledger.
- [ ] Run approval unit/integration/RLS/replay/rollback gates:

```powershell
Push-Location services/core
go test ./internal/catalogimport -run '^Test.*(Approve.*IdentityBinding|IdentityBinding.*Approval|Approval.*Replay|Approval.*Rollback)$' -count=1
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
go test -tags=integration -p=1 -count=1 -v ./internal/catalogimport ./internal/db -run '^Test.*(Approve.*IdentityBinding|IdentityBinding.*Approval).*(Integration|RLS|Replay|Rollback)$'
$code=$LASTEXITCODE
Remove-Item Env:ZAPNA_REQUIRE_INTEGRATION_DB
Pop-Location
if ($code -ne 0) { exit $code }
```

- [ ] Commit as `feat(v2-025): freeze catalog identities at approval`.

## Task 5: Consume bindings in Plan 04 apply and recovery

- [ ] Add RED apply tests proving an approved row without a frozen binding
  cannot form a V2-024 command.
- [ ] Join frozen bindings in stable approved-row order and populate exact
  category/product/listing/stock IDs, relationships, binding IDs/hashes/
  versions, approved-row hashes, expected state hashes/versions, and rename
  intent in `catalog.FrozenCatalogIdentitySet`.
- [ ] Bind the trusted scope once with `BindCatalogPublish`; construct the
  scope-free `catalog.CatalogPublishCommand` with `ApplyLedgerID`,
  `IdentityBindingSetHash`, and frozen set; call `Prepare`, then
  `RecheckFrozenIdentities`, then the verification-token requiring
  `ApplyCatalog`. No Plan 04 path may call an upsert without that token.
- [ ] Recheck `IdentityBindingSetHash` under locks and carry the exact value
  through apply canonical request hash, V2-024 input hash/prepared command,
  pending and terminal apply ledger, catalog publish ledger/final receipt,
  stored response, run detail, and recovery evidence digest. Recovery compares
  the typed `ApplyLedgerIdentityAgreement` field-by-field and classifies any
  absence or mismatch as repair-required without republish.
- [ ] Include the exact `ApplyLedgerID` in the apply request hash, stored
  response hash, recovery-fact digest, and every
  `ApplyLedgerIdentityAgreement` comparison. It is never inferred from the
  receipt or accepted only because a query used it as a key.
- [ ] Preserve the Plan 04 order: V2-004 begin/replay, V2-025 locks, V2-024
  identity/catalog locks, catalog apply, ascending V2-068 stock rebase,
  V2-024 finalize, ledger/run/audit/response completion, commit/publish.
- [ ] Add hostile tests for missing/extra/reordered frozen rows, binding
  ID/hash/version drift, approved-row drift, same-ID stale state, relationship
  drift, rename drift, create-new coordinate unexpectedly occupied,
  command/prepared/ledger/receipt/stored-response/recovery set-hash mismatch,
  missing/malformed/wrong-run/wrong-scope/wrong-receipt `ApplyLedgerID`,
  single-field agreement drift, concurrent apply, rollback, ambiguous commit,
  foreign verification token, and recovery without republish/regeneration.
- [ ] Use barriers to prove two approvals frozen against the same existing
  identity serialize at apply: the first valid apply commits and the second
  rejects its stale hash/version without catalog, stock, ledger, or response
  effects.
- [ ] Run Plan 04 focused unit/race/live gates:

```powershell
Push-Location services/core
go test -count=1 -v ./internal/catalogimport ./internal/catalog ./internal/orderroot -run '^Test.*(ApprovedImport|RepairApply|CatalogIdentity|CatalogPublish|StockRebase|Concurrent|Rollback|Ambiguous)$'
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
go test -race -count=1 -v ./internal/catalogimport ./internal/orderroot -run '^Test.*(ApprovedImport|RepairApply|CatalogIdentity|Concurrent|Rollback|Ambiguous)$'
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
go test -tags=integration -p=1 -count=1 -v ./internal/catalogimport ./internal/catalog ./internal/orderroot -run '^Test.*(ApprovedImport|RepairApply|CatalogIdentity|Concurrent|Rollback|Ambiguous).*Integration$'
$code=$LASTEXITCODE
Remove-Item Env:ZAPNA_REQUIRE_INTEGRATION_DB
Pop-Location
if ($code -ne 0) { exit $code }
```

- [ ] Commit as `feat(v2-025): apply frozen catalog identities`.

## Task 6: Add the serialized API/generated contract

- [ ] Add handler tests for the exact binding route, capability/guard/
  idempotency order, trusted scope, body bounds, expected versions, replay,
  concealment, and PII-safe problems/audit.
- [ ] Register `bindCatalogImportRowIdentity`; extend preview/decision, approve,
  apply, repair, and run-detail schemas with the binding facts/hashes and
  presence rules above.
- [ ] Add optional default-false
  `reopen_revoked_approval` only to the existing record-decision request and
  generated client. Handler tests prove `true` requires both existing
  capabilities/guards before store access and cannot be used from another run
  state; `false` preserves the accepted decision-write contract.
- [ ] Extend Plan 07 `ImportRunDetail`, Postgres adapter, service mapping, and
  `CatalogImportRunResponse` in the exact owned paths above. Run table-driven
  tests for all 13 states, SQL `NULL` versus canonical presence, forbidden
  present, required absent, and every malformed/corrupt hash form.
- [ ] Compose the existing `catalogimport.Service` and V2-024 binder once.
  Add no internal HTTP client, second service/store, or provider call.
- [ ] Generate OpenAPI/client twice; require the second generation clean.
- [ ] Run route inventory, API lint/compat/drift, client typecheck/tests, and
  a compiled binding/approve/apply usage fixture.
- [ ] Run the serialized contract gates:

```powershell
Push-Location services/core
go test ./internal/catalogimport ./internal/httpserver ./internal/api ./cmd/core -run '^Test.*(CatalogIdentityBinding|CatalogImport|Route|Runtime|Composition)$' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
corepack pnpm api:generate --report json --spec V2-025
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:lint --report json --spec V2-025
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:check-drift --report json --spec V2-025
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:compat --report json --spec V2-025
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm --filter @zapna/api-client-ts test
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm --filter @zapna/api-client-ts typecheck
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

- [ ] Commit the sole serialized contract checkpoint as
  `feat(v2-025): expose catalog identity bindings`.

## Task 7: Immutable evidence checkpoint

- [ ] At the exact candidate head, run focused format/vet/unit/race, migration,
  SQLC, RLS, replay, concurrency, rollback, Plan 04 integration, API,
  generated-client, security/privacy, and forbidden-dependency gates through
  the cloud worker.
- [ ] Run `git diff --check` locally and verify every changed path belongs to
  one declared serialized stage.
- [ ] Record nonzero selected test counts, zero skips, exits, durations,
  artifact paths, source SHA, migration audit, DB lease/cleanup, worker state,
  and generation-twice diff.
- [ ] Run the final bounded candidate gates once:

```powershell
Push-Location services/core
go test -count=1 ./internal/catalogimport ./internal/catalog ./internal/orderroot ./internal/db ./internal/httpserver ./internal/api ./cmd/core
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
go vet ./internal/catalogimport ./internal/catalog ./internal/orderroot ./internal/db ./internal/httpserver ./internal/api ./cmd/core
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
corepack pnpm db:migration:check --report json --spec V2-025
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:security -- --spec V2-025 --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:spec
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:docs
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

- [ ] Stop for Plan 09. No implementation owner self-reviews or declares
  production readiness.

## Foundation Usage Evidence

- Owning slice: V2-025 import workflow identity binding.
- Catalog identity/publication owner: V2-024 Plans 16 and 14.
- Transaction/RLS/idempotency owner: V2-004.
- Capability/protected approval/apply/audit owner: V2-026.
- Route/OpenAPI/generated-client owner: V2-050.
- Source lineage only: V2-033.
- Stock locks/rebase only: V2-068 after identities are fixed.
- Release evidence owner: V2-001.
- Forbidden/deferred: V2-048, live POS/ERP, global dedup, auto matching,
  Gemini publication, internal HTTP, nested tenant transactions.
- Existing foundations extended: catalogimport Service/Postgres workflow,
  V2-004 stored responses, V2-024 transaction binder, V2-050 generators.
- New foundation introduced: No.

## Stop boundary

Stop after Plan 09 approves the complete bounded prerequisite. Do not enable
routes, deploy, migrate a shared environment without rollout authority, or
claim production readiness.
