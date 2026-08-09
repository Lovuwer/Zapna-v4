# Integration Contract Template

Use the smallest artifact that makes the current journey executable. Link
existing specifications and plans instead of copying their product rules.

## Journey identity

```text
milestone:
current_specs:
base_sha:
head_sha:
artifact_or_source_sha:
fixture:
entry_condition:
terminal_condition:
```

## Boundary matrix

| Stage | Producer / owner | Consumer | Transport / operation | Identifier and state | Auth, target, version, retry | Success / stable failure | Fixture | Probe |
|---|---|---|---|---|---|---|---|---|
| Example | module and public entry point | module and public entry point | route, event, call, or transaction | exact ID and required state | capability, proof, target, expected version, idempotency scope | observable result and problem code | deterministic fixture | command, assertion, trace, or UI checkpoint |

For the operator-import journey, cover upload, scan, parse/stage, mapping run,
mapping profile, decisions, validation/preview, protected approval, atomic
apply, and published confirmation. Do not collapse distinct server-issued IDs
or intermediate states.

## Candidate preflight

| Binding | Expected | Observed | Evidence | Status |
|---|---|---|---|---|
| Repository/source SHA | | | | |
| Built artifact SHA | | | | |
| Generated-client digest | | | | |
| Migration head | | | | |
| Configuration/flags digest | | | | |
| TLS endpoint and validity | | | | |
| Fixture version/reset | | | | |
| Supervisor and child health | | | | |

## First broken edge

```text
producer output:
transport/transformation/guard:
consumer precondition:
expected:
observed:
failure class: infrastructure | fixture | contract | product | evidence | external
owner:
narrow repair:
regression:
failure fingerprint:
edge started at:
last new evidence at:
repair attempts:
resets by attempt:
stop reason:
```

## Completion evidence

Record the exact candidate, command or browser run, exit/result, stage
correlation, terminal assertion, and focused regression checks. Sanitize
secrets, credentials, PII, payment data, raw uploads, and provider payloads.
