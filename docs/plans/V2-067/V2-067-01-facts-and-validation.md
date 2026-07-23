# V2-067 Facts And Validation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: use `executing-plans` or
> `subagent-driven-development`, Ponytail full, `codebase-design`,
> `domain-modeling`, `golang-security`, `golang-testing`,
> `zapna-india-otp-dlt`, `zapna-pii-scrubber-india`, and
> `verification-before-completion`.

**Goal:** Publish deterministic, persistence-free customer/profile/address/
selection/receiver facts and validation that later V2-067 stores and V2-068
adapters can consume without learning table layouts.

**Architecture:** One `facts.go` file holds the small public interface and
validation. It consumes V2-026 `authstepup.AuthContext` and
`authstepup.NormalizedPhone`; it does not parse a session, send OTP, call a
provider, open a transaction, or make a serviceability decision.

**Tech Stack:** Go 1.26.4, standard `strings`, `unicode`, `time`,
`encoding/json`, existing `authstepup` types, table-driven tests.

---

## Exact Files

- Create: `services/core/internal/customercontext/facts.go`
- Create: `services/core/internal/customercontext/facts_test.go`
- Create:
  `services/core/internal/customercontext/testdata/v2_067_consumer_contract.json`

No migration, route, generated file, SQLC output, runtime registration, or
central fixture changes.

## Published Contract

Implement these exact concepts; identifiers are canonical UUID strings and
versions are positive:

```go
package customercontext

type CustomerRef struct {
    TenantID       string
    CustomerActorID string
}

type ProfileFacts struct {
    CustomerRef
    DisplayName  string
    PhoneE164    string
    LanguageCode string
    Version      int64
    UpdatedAt    time.Time
}

type AddressText struct {
    Line1      string
    Line2      string
    Locality   string
    City       string
    State      string
    PostalCode string
    CountryCode string
}

type ConfirmedAddressVersion struct {
    CustomerRef
    AddressID          string
    AddressVersionID   string
    AddressVersion     int64
    Text               AddressText
    LatitudeE6         int32
    LongitudeE6        int32
    ConfirmationRef    string
    ConfirmedAt        time.Time
}

type SelectedAddressFacts struct {
    Address          ConfirmedAddressVersion
    SelectionVersion int64
    SelectedAt       time.Time
}

type ReceiverSnapshotFacts struct {
    CustomerRef
    SnapshotID        string
    AddressID         string
    AddressVersionID  string
    AddressVersion    int64
    SelectionVersion  int64
    AlternateReceiver bool
    CreatedAt         time.Time
}

type CustomerFacts struct {
    Profile  ProfileFacts
    Selected *SelectedAddressFacts
}

type Error struct {
    Code       string
    SafeReason string
    Retryable  bool
}
```

`ReceiverSnapshotFacts` is the only published receiver fact and is safe by
construction: opaque IDs, versions, timestamp, and presence boolean only. Raw
receiver mutation input and private persistence belong to Plan 05 and never
enter this type, JSON fixtures, events, errors, logs, or audit fields.

## Validation Contract

- `CustomerRefFromAuth(authstepup.AuthContext)` accepts only non-empty tenant,
  actor, request/session context and exact `ActorTypeCustomer`. It copies IDs;
  it never creates an identity or trusts a request body/header identity.
- Profile creation accepts V2-026 `NormalizedPhone` only when
  `Region == "IN"` and E.164 matches `^\+91[6-9][0-9]{9}$`. Reuse
  `authstepup.NewIndiaPhoneNormalizer()` at the outer V2-026 adapter; do not
  copy libphonenumber logic into this package.
- `LanguageCode` is exactly `en`. No locale/preferences subsystem is added.
- Trim display/address text; reject empty required values, controls, invalid
  UTF-8, and lengths over: name 120 runes; line 1 200; line 2 200; locality 120;
  city 120; state 120. Postal code is exactly six ASCII digits; country is
  `IN`.
- Coordinates are signed E6 integers with latitude in
  `[-90000000,90000000]` and longitude in `[-180000000,180000000]`. They are
  location facts, never serviceability decisions.
- Confirmation reference is an opaque UUID and `ConfirmedAt` is non-zero and
  not after the trusted `now`.
- A published receiver fact requires `AlternateReceiver = true`, and its
  address/selection versions must match the selected facts exactly. Plan 05
  separately validates the private receiver name and V2-026-normalized phone
  before persistence without returning either value.
- Errors expose only the Plan 00 problem code and safe reason. No error embeds
  submitted name, phone, address, pincode, coordinate, session, or provider
  value.

## Ordered RED/GREEN Tasks

### Task 1: Bind to V2-026 customer identity

Required skills: Ponytail full, `domain-modeling`, `golang-security`,
`golang-testing`, `zapna-india-otp-dlt`, and
`zapna-pii-scrubber-india`.

- [ ] Add table-driven RED cases for empty actor, empty tenant, tenant member,
  platform member, service actor, missing session/request context, and a valid
  customer.
- [ ] Run on the worker:

```powershell
scripts/worker.ps1 run -RemoteCommand 'cd services/core && go test ./internal/customercontext -run "^TestCustomerRefFromAuth$" -count=1'
```

Expected RED: package or symbol is missing.

- [ ] Implement:

```go
func CustomerRefFromAuth(auth authstepup.AuthContext) (CustomerRef, error)
```

Return `customer_context.identity_required`,
`customer_context.identity_not_customer`, or
`customer_context.tenant_mismatch`; never inspect Kratos raw IDs or sessions.
- [ ] Re-run the exact command; expected PASS.

### Task 2: Validate profile and structured address facts

Required skills: Ponytail full, `domain-modeling`, `golang-security`,
`golang-testing`, `zapna-india-otp-dlt`, and
`zapna-pii-scrubber-india`.

- [ ] Add named RED cases for every length/control/UTF-8 rule, non-English
  language, malformed/non-India phone, non-IN country, pincode shape,
  coordinate bounds, missing confirmation, future confirmation, and positive
  version requirements.
- [ ] Implement:

```go
func ValidateProfile(facts ProfileFacts) error
func ValidateConfirmedAddress(facts ConfirmedAddressVersion, now time.Time) error
```

Use standard-library rune counting and exact allowlists. Return only
`customer_context.profile_invalid` or `customer_context.address_invalid`.
- [ ] Run:

```powershell
scripts/worker.ps1 run -RemoteCommand 'cd services/core && go test ./internal/customercontext -run "^TestValidate(Profile|ConfirmedAddress)$" -count=1'
```

Expected: PASS.

### Task 3: Validate selection and the opaque receiver fact

Required skills: Ponytail full, `domain-modeling`, `golang-security`,
`golang-testing`, and `zapna-pii-scrubber-india`.

- [ ] RED: prove selection requires the same customer/address/version facts,
  positive selection version, and non-zero time. Prove the opaque receiver
  fact rejects mismatched customer, address, address version, selection
  version, false alternate-receiver marker, or zero creation time.
- [ ] Implement:

```go
func ValidateSelection(facts SelectedAddressFacts, now time.Time) error
func ValidateReceiverSnapshotFact(
    snapshot ReceiverSnapshotFacts,
    selected SelectedAddressFacts,
    now time.Time,
) error
```

Return `customer_context.address_not_confirmed`,
`customer_context.selection_not_found`, or
`customer_context.receiver_invalid` as applicable.
- [ ] Re-run the focused tests; expected PASS.

### Task 4: Lock the PII-free consumer fixture

Required skills: Ponytail full, `golang-security`, `golang-testing`, and
`zapna-pii-scrubber-india`.

- [ ] Create exact fixture schema `v2-067.consumer-contract.v1` with one
  customer actor UUID, profile version/language, confirmed address
  ID/version/coordinate scale, selection version, receiver snapshot ID/address
  version/selection version, alternate-receiver boolean, and timestamps. Store
  no name, phone, address
  text, pincode, coordinates, provider value, idempotency key, tenant secret,
  or session value.
- [ ] Use this exact JSON document:

```json
{
  "schema": "v2-067.consumer-contract.v1",
  "customer_actor_id": "06700000-0000-4000-8000-000000000001",
  "profile": {
    "version": 1,
    "language_code": "en",
    "updated_at": "2026-07-23T00:00:00Z"
  },
  "confirmed_address": {
    "address_id": "06700000-0000-4000-8000-000000000002",
    "address_version_id": "06700000-0000-4000-8000-000000000003",
    "address_version": 2,
    "coordinate_scale": "E6",
    "confirmed_at": "2026-07-23T00:01:00Z"
  },
  "selected": {
    "selection_version": 3,
    "selected_at": "2026-07-23T00:02:00Z"
  },
  "receiver": {
    "snapshot_id": "06700000-0000-4000-8000-000000000004",
    "address_id": "06700000-0000-4000-8000-000000000002",
    "address_version_id": "06700000-0000-4000-8000-000000000003",
    "address_version": 2,
    "selection_version": 3,
    "alternate_receiver": true,
    "created_at": "2026-07-23T00:03:00Z"
  }
}
```

- [ ] Add a strict decoder that rejects unknown keys and confirms the fixture
  can populate the safe V2-068-facing ID/version projection.
- [ ] In privacy tests, construct unmistakably synthetic sensitive values in
  memory, marshal only the safe projection, and assert with non-echoing failure
  messages that none of the sensitive byte sequences occur.
- [ ] Run:

```powershell
scripts/worker.ps1 run -RemoteCommand 'cd services/core && go test ./internal/customercontext -run "^(TestConsumerContractFixture|TestRestrictedFactsNeverEnterSafeProjection|TestErrorsNeverEchoPII)$" -count=1'
```

Expected: PASS with no sensitive value in stdout/stderr.

### Task 5: Focused slice gate and commit

Required skills: `using-git-worktrees`, `zapna-cloud-worker`, and
`verification-before-completion`.

- [ ] Run remotely:

```powershell
scripts/worker.ps1 run -RemoteCommand 'cd services/core && test -z "$(gofmt -l internal/customercontext/facts.go internal/customercontext/facts_test.go)" && go test ./internal/customercontext -count=1 && go test -race ./internal/customercontext -count=1'
```

Expected: exit `0`; no network, database, sleep, provider, or wall-clock
dependency.
- [ ] Run local `git diff --check`.
- [ ] Stage only the three exact files and commit:

```powershell
git add services/core/internal/customercontext/facts.go `
  services/core/internal/customercontext/facts_test.go `
  services/core/internal/customercontext/testdata/v2_067_consumer_contract.json
git commit -m "feat(v2-067): define customer context facts"
```

- [ ] Request Plan 02 review before persistence work.

## Acceptance Criteria

- [ ] V2-026 is the only identity/session/OTP and phone-normalization source;
  V2-067 owns only its derived contact/profile fact.
- [ ] The interface is persistence-, transport-, provider-, and
  serviceability-free.
- [ ] Selection and snapshot versions are explicit immutable facts.
- [ ] Static fixture/evidence surfaces contain no restricted receiver/address
  payload.
- [ ] No new dependency, auth authority, OTP path, route, or abstraction exists.
