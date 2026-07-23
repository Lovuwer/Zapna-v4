# V2-014 Phase 1 Serviceability Core Plan Index

> **For agentic workers:** REQUIRED SUB-SKILL: use `executing-plans` or `subagent-driven-development` task by task. Use Ponytail at `full` intensity before each design or coding decision. Track every step with the checkboxes in the owning plan.

**Goal:** Publish the smallest stable V2-014 serviceability module that V2-068 can consume later: deterministic one-outlet radius decisions, audited exact-address overrides, immutable decision facts, and an untrusted Google location-provider adapter.

**Architecture:** One deep `services/core/internal/serviceability` package owns the delivery-decision vocabulary, pure rules, V2-014 persistence, and location-provider boundary. Its small `DeliveryDecider` interface contains no HTTP, provider, database, or order-root type. The provider returns validated normalized candidates and never decides serviceability. Shared HTTP, OpenAPI, generated-client, route, and runtime files remain in a later serialized integration plan.

**Tech Stack:** Go 1.26.4 standard library (`context`, `crypto/sha256`, `encoding/json`, `math`, `net/http`, `time`), pgx v5, goose v3, PostgreSQL 16.8 forced RLS, and the merged V2-004/V2-026/V2-050 foundations after their stated gates pass.

---

## Planning Status And Source Authority

- Planning baseline: `56768a6d9f083856ebf7c8268f8af26c46a4cd1b`.
- Planning branch/worktree: `codex/v2-014-serviceability-plans` at `C:\Users\Joel\.config\superpowers\worktrees\Zapna-v3-master\V2-014-serviceability-plans`.
- Canonical product source: `docs/specs/V2-014-mapmyindia-geocoding-osrm-routing-and-polygon-editor.md`. The legacy filename is not authority for MapmyIndia, Mappls, OSRM, polygons, routing, or ETA.
- Phase 1 routing evidence: `docs/plans/phase1-dependency-wave-router.md` was untracked in the main worktree at planning time. It is informative evidence only and cannot be imported as a dependency until merged.
- Foundation interpretation: `docs/agent-guides/v2-foundation-spec-usage.md`, `docs/specs/00-phase1-workflow-map.md`, and `docs/plans/single-supermarket-v3-reset/01-spec-rewrite-map.md`.
- Foundation owners: V2-001 owns repository/release gates; V2-004 owns API runtime, tenant transaction, idempotency, audit, and problem infrastructure; V2-026 owns auth/capabilities; V2-050 owns `/v1`, route/OpenAPI/generated-client authority.
- V2-048 is forbidden for this Phase 1 tranche.
- Existing V2-068 work is unmerged evidence only and is forbidden as an implementation dependency. V2-014 publishes its own facts and never edits `orderroot`.

## Blocking Gate

`BLOCK_SLICE_SCOPE`: V2-004 migration-authority forward remediation is unmerged and unverified. Plan 01 may execute because it is pure Go. Plan 05 may execute because it is a provider boundary with no migration or runtime wiring. Plan 03, every dependent persistence task, and the bounded-core combined review must remain blocked until all of these are true:

1. the V2-004 forward-remediation implementation and owner-acceptance evidence are merged to the implementation base;
2. its required cloud-worker gates and independent review are recorded as passing;
3. the migration namespace scan is rerun from the rebased V2-014 worktree; and
4. the V2-014 implementation plan is rebased without copying files from an unmerged worktree.

Passing V2-014 documentation gates does not clear this blocker.

## Existing Foundations And Forbidden Duplication

| Concern | Existing authority to extend | V2-014 rule |
| --- | --- | --- |
| Tenant transaction and forced RLS settings | `services/core/internal/db/tenant_context.go` (`WithTenant`, `WithTenantScopeTx`) | use it; no second tenant/session-setting helper |
| Tenant vocabulary | `services/core/internal/tenantscope/**` | use `tenantscope.Scope`; never trust body scope |
| Idempotency and audit | `services/core/internal/idempotency/**`, `services/core/internal/audit/**` | configuration/override writes compose these in one transaction |
| Problem envelope/registry | `services/core/internal/problem/**`, shared runtime registry | define product codes locally; register them only in Plan 09 |
| Capabilities | V2-026 authorization authority | product capability names are published here; central registration is Plan 09 |
| Provider HTTP hardening pattern | `services/core/internal/storepayments/razorpay_http.go` | reuse TLS/redirect/body/deadline discipline, not its payment types |
| Observability | `services/core/internal/observability/**` | publish a narrow observer contract; central descriptors/wiring are Plan 09 |
| Outlet identity | existing outlet table and forced-RLS pattern | V2-014 policy owns its delivery center; do not alter outlet schema |
| API/OpenAPI/generated clients | V2-050 shared integration surfaces | Plan 09 only |
| SQLC output | shared generated surface | never edit in product slices |

## Reserved Ownership And Collision Rules

| Surface | Owner |
| --- | --- |
| Product package and fixtures | `services/core/internal/serviceability/**` |
| Core migration | `services/core/migrations/202607230014_v2_014_serviceability_core.sql` |
| Later V2-050 route-registry seed | `services/core/migrations/202607240014_v2_014_serviceability_route_registry.sql` in Plan 09 only |
| Slice evidence | `docs/release/production-readiness/v2-014/reviews/{01-core,03-persistence,05-google-provider,07-bounded-core}/**` |
| Shared integration | exact files in Plan 09, in the designated integration worktree only |

Both reserved identifiers were collision-free across all local/remote refs and registered worktrees during planning. Re-run the scans for the owning identifier before its implementation and again before merge; any output blocks that slice:

```powershell
git for-each-ref --format='%(refname)' |
  ForEach-Object { git ls-tree -r --name-only $_ -- services/core/migrations } |
  Select-String '(^|/)202607230014(_|$)|202607230014_v2_014_serviceability_core\.sql'
git worktree list --porcelain |
  Select-String '^worktree ' |
  ForEach-Object { $_.Line.Substring(9) } |
  ForEach-Object { rg -n '202607230014|202607230014_v2_014_serviceability_core' "$_\services\core\migrations" }
```

Plan 09 runs the same commands with `202607240014|202607240014_v2_014_serviceability_route_registry`.

No product plan edits `services/core/internal/api/**`, `services/core/internal/apiversioning/**`, `services/core/internal/httpserver/**`, `services/core/cmd/core/**`, `services/core/internal/observability/**`, `services/core/internal/db/queries/**`, generated `*sql.go`, `services/core/sqlc.yaml`, `packages/api-contracts/**`, or generated clients.

## Published Core Contract

```go
type DeliveryDecider interface {
	DecideDelivery(context.Context, DeliveryCommand) (Decision, error)
}

type DeliveryCommand struct {
	Scope   tenantscope.Scope
	Address ConfirmedAddressPin
}

type ConfirmedAddressPin struct {
	AddressID      uuid.UUID
	AddressVersion int64
	ConfirmedAt    time.Time
	LatitudeE7     int32
	LongitudeE7    int32
}
```

- The interface is intentionally small. Request IDs, actors, repositories, pgx transactions, providers, quote IDs, and order IDs do not enter it.
- `ConfirmedAddressPin` is accepted only when the address ID is non-zero, version is positive, confirmation time is non-zero and not in the future beyond the shared clock skew allowance, and coordinates are valid E7 values.
- A PostgreSQL-only bridge in `postgres_bridge.go` accepts an existing `db.Tx` plus trusted domain-only operation facts containing scope, request ID, actor ID, and actor type. It narrows the transaction with `db.WithTenantScopeTx` and returns a `DeliveryDecider`; no exported serviceability interface accepts or returns `db.Tx`, pgx, rows, queries, or lock tokens. The bridge never begins, commits, rolls back, or retries the caller-owned transaction.
- There is no self-transactional persistent decider. Future V2-068 composition owns its atomic outer transaction. Plan 09's deferred customer-check operation owns `WithTenant`, V2-004 idempotency acquire/replay/complete, and the bridge call in one transaction.
- The future V2-068 consumer imports only this merged interface and immutable result vocabulary. No V2-014 file imports `orderroot`.

### Deterministic distance and precedence

- Coordinates cross the boundary as signed degrees times `10^7`.
- Distance uses the haversine formula with earth radius `6_371_008.8` metres, `float64` standard-library math, clamps the intermediate haversine value to `[0,1]`, and rounds once with `math.Round(metres*1000)` to integer millimetres.
- Valid latitude is `[-900000000,900000000]`; longitude is `[-1800000000,1800000000]`. The two poles are valid. Non-finite intermediate values are an internal failure.
- The comparison is inclusive: `distance_mm <= radius_meters*1000`.
- Decision precedence is exactly: active exact-address deny override, active exact-address allow override, inside-or-on radius, deny.
- Stable reasons are exactly `override_deny`, `override_allow`, `within_radius`, and `outside_radius`.

### Immutable facts

Every successful decision records and returns:

```text
decision_id
serviceability_version
reason
allowed
outlet_id
address_id
address_version
address_ref_hash
policy_revision_id
distance_algorithm
distance_mm
radius_meters
matched_override_id (nullable)
matched_override_version (nullable)
matched_override_effect (nullable)
decided_at
```

`serviceability_version` is the immutable outlet policy revision version used for the complete decision; there is no redundant `policy_revision_version` column. A decision never mixes policy and override versions. The persisted fact also carries opaque `address_id`, `address_version`, `policy_revision_id`, and `distance_algorithm` (`haversine_e7_v1`) so a later consumer can prove exactly what was evaluated. `address_ref_hash` is SHA-256 over a domain-separated binary encoding of tenant, store, outlet, address ID, and address version and is used only for exact override matching. Raw address text, raw provider JSON, query text, and customer-pin coordinates are not persisted in the decision table.

### Policy and override model

- One immutable policy revision per `(tenant, store, outlet, serviceability_version)` owns center latitude/longitude E7 and radius metres.
- Each revision owns a complete immutable snapshot of exact confirmed-address overrides. A mutation creates a new policy revision and copies every unexpired row, including scheduled rows whose `active_from` is in the future, before applying the change.
- Each override has immutable `override_id`, positive `override_version`, effect `allow|deny`, domain-separated `address_ref_hash`, safe `reason_code`, `active_from`, and `expires_at`.
- Exactly one override row may exist for `(tenant_id,store_id,outlet_id,serviceability_version,address_ref_hash)`; `effect` is not part of that uniqueness key. Each override has a composite foreign key to its exact policy revision.
- Deny wins if corrupt historical data ever contains both effects for the same address/version; database uniqueness and mutation validation normally prevent that state.
- Limits: radius `1..100000` metres, at most 500 unexpired active-or-scheduled overrides per outlet policy, reason code `1..64` ASCII lower-snake characters, activation no more than 24 hours in the past, and expiry later than activation but no more than 90 days ahead. Exceeding a limit fails closed.
- Ponytail note: copying a maximum of 500 compact rows makes each decision reproducible from one policy version. Replace snapshots with deltas only after measured production volume proves this bounded copy materially harmful.

## Persistence And Transaction Contract

The migration owns:

```text
serviceability_policy_revision
serviceability_override_revision
serviceability_decision
```

- All three tables carry `tenant_id`, `store_id`, and `outlet_id`, reference the trusted outlet tuple, enable and force tenant RLS using the existing `app.tenant_id` setting, and receive exact runtime grants through the accepted V2-004 migration authority. Store/outlet isolation is enforced by mandatory query predicates, composite foreign keys, and scoped uniqueness; V2-014 does not invent store/outlet session settings.
- A decision composite-references its exact policy key `(tenant_id,store_id,outlet_id,policy_revision_id,serviceability_version)`. A matched override composite-references a unique key `(tenant_id,store_id,outlet_id,serviceability_version,matched_override_id,matched_override_version,matched_override_effect)`; match ID/version/effect are either all null or all non-null. This referenced-key uniqueness is additional to, and does not weaken, the one-row-per-address key that excludes effect.
- Decision checks make facts self-consistent: `override_deny` is denied with a matched `deny` effect; `override_allow` is allowed with a matched `allow` effect; `within_radius` is allowed without a match and has `distance_mm <= radius_meters*1000`; `outside_radius` is denied without a match and has `distance_mm > radius_meters*1000`.
- Policy and override rows are append-only. Decisions are insert-only. Unconditional `BEFORE UPDATE OR DELETE` triggers reject mutation for every role; runtime ACLs independently omit update/delete grants.
- Configuration and override mutation lock the trusted outlet row `FOR UPDATE`, validate `expected_serviceability_version`, create the next complete snapshot, write the existing V2-004 idempotency result, and write the existing audit entry in one transaction. Any audit/idempotency failure rolls back everything.
- A decision locks the trusted outlet policy scope, reads one complete current policy/override snapshot inside the caller-owned tenant transaction, calculates once, and inserts the immutable decision before returning. A missing or structurally invalid policy fails closed with `serviceability.configuration_unavailable`; no synthetic versionless decision is emitted.
- The package performs no hidden database retry. SQLSTATE `40001` and `40P01` are classified retryable; timeout/cancellation and ambiguous commit are returned. The caller retries only under its own idempotent operation boundary.
- The transaction-bound service is the later atomic composition seam. It inserts the decision in the caller transaction; rollback removes it with the caller's work.
- Address IDs/hashes are pseudonymous linkable references, not anonymization. There is no direct foreign key or cascade to a customer-address table. Until an accepted V2-052/V2-027 policy authorizes minimization or erasure, policy/override/decision rows remain append-only under a conservative unapproved retention state; V2-014 performs no physical delete or in-place redaction. This does not make V2-052 an implementation dependency, but it remains a production-readiness blocker for a future release review.

## Product Capabilities, Audit Events, And Problem Codes

Capabilities published for later central registration:

```text
serviceability.owner.configure
serviceability.operator.override
serviceability.operator.read
location.customer.search
```

Audit events:

```text
serviceability.policy_version_created
serviceability.override_version_created
```

Stable problems:

| Code | Status | Retryable | Condition |
| --- | ---: | --- | --- |
| `serviceability.input_invalid` | 422 | no | malformed scope/pin/config/override |
| `serviceability.address_unconfirmed` | 409 | no | missing or invalid confirmation facts |
| `serviceability.configuration_unavailable` | 503 | yes | no active outlet policy |
| `serviceability.version_conflict` | 409 | yes | stale expected policy version |
| `serviceability.capability_denied` | 403 | no | later adapter authorization failure |
| `serviceability.audit_unavailable` | 503 | yes | required audit cannot commit |
| `serviceability.store_unavailable` | 503 | yes | persistence failure |
| `location.provider_input_invalid` | 422 | no | unsafe/invalid provider input |
| `location.provider_timeout` | 504 | yes | bounded provider deadline |
| `location.provider_quota_exhausted` | 429 | yes | Google quota/rate response |
| `location.provider_unavailable` | 503 | yes | transport or upstream 5xx |
| `location.provider_response_invalid` | 502 | no | untrusted response violates contract |

Adapters must preserve the central V2-004 problem envelope. Product plans define typed errors/codes only; Plan 09 registers public mappings.

## Google Provider Contract

- The approved products are Google Places API (New) and Google Geocoding API v4. The only hosts are `places.googleapis.com` and `geocode.googleapis.com`; production code has no configurable base URL.
- Fixed operations are `POST https://places.googleapis.com/v1/places:autocomplete` with JSON `input`, `sessionToken`, `regionCode:"IN"`, and `languageCode:"en"`; `GET https://places.googleapis.com/v1/places/{escaped_place_id}` with bounded `sessionToken`, `regionCode=IN`, and `languageCode=en`; and `GET https://geocode.googleapis.com/v4/geocode/location` with structured latitude/longitude, `regionCode=IN`, and `languageCode=en` query parameters.
- Every operation sends a fixed minimal `X-Goog-FieldMask`. The server-only secret is sent only as `X-Goog-Api-Key`; URL-carried `key` is forbidden. Redirects are disabled and host/path construction cannot be overridden by input.
- The provider interface publishes search suggestions, place details, and reverse-geocode candidates with validated E7 coordinates, normalized structured address fields, provider reference, operation, product name, and observation time.
- Every call requires a caller deadline and applies the shorter of it and a 2-second child timeout. Response bodies are capped at 256 KiB.
- Input limits: trimmed search text 2–200 Unicode code points, country fixed to `IN`, language fixed to `en`, session token 1–36 URL-/filename-safe base64 ASCII characters, maximum 10 suggestions and 5 reverse candidates. Tests accept 36 characters and reject 37 before transport.
- The adapter validates HTTP status, JSON type/size, provider status, candidate count, provider ID length, coordinate range, address component length/count, and ambiguity. Unknown JSON fields are ignored deliberately; malformed required fields fail closed.
- There is no automatic retry. `429` parses a bounded `Retry-After` as metadata, `5xx` maps unavailable, deadline maps timeout, and malformed success maps invalid response.
- Raw provider payload is discarded after normalization. Candidates are untrusted presentation/confirmation inputs and never invoke or influence `DeliveryDecider` until a separate owner confirms an address pin.

## Privacy And Observability

Product-local observer methods emit:

```text
zapna.serviceability.decision (outcome, reason)
zapna.serviceability.policy_mutation (kind, outcome)
zapna.location_provider.request (operation, outcome)
```

Plan 09 maps those events onto the existing central observability authority. Allowed log/span fields are request ID, trace ID, tenant ID, outlet ID, operation, outcome, safe reason, serviceability version, duration, and provider product. Metrics have only bounded `operation`, `outcome`, `reason`, and `kind` labels. Address text/ID/hash, coordinates, query, session token, Google place/reference ID, API key, raw body, customer identity, and idempotency key are forbidden in telemetry and audit metadata. Provider errors expose safe classifications only.

## Ordered Plan Pairs And Parallelism

| Order | Implementation plan | Paired independent review | Execution rule |
| --- | --- | --- | --- |
| 01–02 | Pure contract, distance, precedence, fixtures | architecture/determinism review | may start immediately |
| 03–04 | Migration, RLS, store, mutations, immutable decisions | PostgreSQL/RLS/privacy/concurrency review | blocked on V2-004 forward remediation; depends on 02 |
| 05–06 | Google provider boundary | provider input/security/privacy/failure review | may run parallel with 01 because files are disjoint |
| 07–08 | Product-local service composition and observer contract | bounded-core executability/failure review | depends on approvals 02, 04, and 06 |
| 09–10 | Later shared HTTP/runtime/OpenAPI/generated-client integration | shared-authority integration review | explicitly deferred; separate worktree after product contracts merge |

Plans 01 and 05 are the only independent parallel implementation slices. Plan 03 starts after Plan 02 and the V2-004 blocker clears. Plan 07 serializes the product-owned files that join core, store, and provider contracts. Plan 09 serializes all shared files and may not overlap any other shared integration lane.

## Explicit Deferrals

Quote/orderroot integration, global HTTP/OpenAPI/generated clients/runtime wiring, operator UI, customer app location flow, live Google credentials or staging evidence, rider navigation, V2-070 composition, MapmyIndia, Mappls, OSRM, polygons, route optimization, ETA promises, multi-outlet routing, and live tracking are not implemented by Plans 01–08. Plan 09 describes the later shared integration work but remains gated and unexecuted in this bounded tranche.

## Mandatory Execution Protocol

- [ ] Read every applicable `AGENTS.md`, this index, the owning plan/review pair, canonical V2-014 spec, model-orchestration guide, and foundation-usage guide.
- [ ] Use codebase-memory graph discovery before text search.
- [ ] Use Ponytail full plus the skills named by each task.
- [ ] Work from the accepted planning commit in a clean dedicated worktree; never copy unmerged worktree files.
- [ ] Run the RED command and record the expected failure before GREEN.
- [ ] Record every command, exit code, result, and artifact path. Required provider calls are mocked; live Google calls are forbidden.
- [ ] Resolve the worker wrapper from `C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1`; the repository has no `scripts/worker.ps1`. Provision a new immutable `/home/jtkongogle25_gmail_com/zapna-snapshots/v2-014-<commit>` from a Git bundle, verify its `HEAD`, and define the `Invoke-V2014Worker` helper below before any executable command. `/opt/zapna` is not writable by the fixed worker account. Local Git inspection including `git diff --check` is allowed.
- [ ] Follow every implementation plan immediately with its read-only independent review. Valid P0–P2 findings require reproduction, repair, fresh verification, and fresh review.
- [ ] A reviewer may return `APPROVE_SLICE_SCOPE` only for its declared slice. No plan in this set may claim production readiness.

## Plan-Set Documentation Verification

Create one immutable worker snapshot and helper after the planning documents are committed:

```powershell
$Worker = 'C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1'
if (-not (Test-Path -LiteralPath $Worker)) { throw "zapna-cloud-worker wrapper not found: $Worker" }
$Commit = (git rev-parse HEAD).Trim()
if ($LASTEXITCODE -ne 0 -or $Commit -notmatch '^[0-9a-f]{40}$') { throw 'valid source commit required' }
$RemoteSnapshot = "/home/jtkongogle25_gmail_com/zapna-snapshots/v2-014-$Commit"
$BundleRoot = Join-Path ([IO.Path]::GetTempPath()) "zapna-v2-014-$Commit"
New-Item -ItemType Directory -Path $BundleRoot -Force | Out-Null
$Bundle = Join-Path $BundleRoot 'source.bundle'
git bundle create $Bundle HEAD
if ($LASTEXITCODE -ne 0) { throw 'git bundle failed' }
& $Worker status
& $Worker start
$ScpArgs = @(
  'compute', 'scp', $Bundle,
  "zapna-v2-029-test:/tmp/v2-014-$Commit.bundle",
  '--project=project-af259118-12be-4c1f-ad9',
  '--zone=asia-south1-a',
  '--tunnel-through-iap',
  '--quiet'
)
& gcloud.cmd @ScpArgs
if ($LASTEXITCODE -ne 0) { throw 'worker source copy failed' }
& $Worker run -RemoteCommand "set -eu; mkdir -p /home/jtkongogle25_gmail_com/zapna-snapshots; if [ -e '$RemoteSnapshot' ]; then git -C '$RemoteSnapshot' rev-parse HEAD | grep -Fx '$Commit'; else git clone '/tmp/v2-014-$Commit.bundle' '$RemoteSnapshot'; fi; git -C '$RemoteSnapshot' rev-parse HEAD | grep -Fx '$Commit'; rm -f '/tmp/v2-014-$Commit.bundle'"
if ($LASTEXITCODE -ne 0) { throw 'worker snapshot verification failed' }
Remove-Item -LiteralPath $Bundle -Force
function Invoke-V2014Worker([string]$Command) {
  & $Worker run -RemoteCommand "git -C '$RemoteSnapshot' rev-parse HEAD | grep -Fx '$Commit' && cd '$RemoteSnapshot' && $Command"
  if ($LASTEXITCODE -ne 0) { throw "worker command failed: $Command" }
}
```

Run the documentation gates from that exact snapshot, then stop once:

```powershell
git diff --check
Invoke-V2014Worker 'corepack pnpm repo:spec --report json'
Invoke-V2014Worker 'corepack pnpm repo:docs --report json'
& $Worker stop
& $Worker status
```

Record the commit/hash manifest. Expected: local `git diff --check` exits 0; each remote gate exits 0 with zero failed checks; the final status contains `TERMINATED`. These are documentation-plan gates only.
