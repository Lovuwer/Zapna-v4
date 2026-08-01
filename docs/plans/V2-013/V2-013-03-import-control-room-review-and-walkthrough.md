# V2-013 Plan 03: Import Control Room Review and Walkthrough

> **Required skills, in order:** `using-git-worktrees`;
> `ponytail:ponytail` at `full`; `verification-before-completion`;
> `design-review`; `computer-use:computer-use`; `zapna-cloud-worker`;
> `zapna-slice-review-verdict`.

## Goal and bounded verdicts

Review the rendered `/operator/imports` control room, repair material defects,
and operate the real bounded flow against isolated non-production data. This
plan reviews the V2-013 import slice only. It requires separate independent
slice-scope and production-readiness verdicts for that bounded surface; neither
approves the full V2-013 dashboard or unrelated platform readiness.

Prerequisites are a verified Plan 02 implementation, the serialized V2-050
route/OpenAPI/generated-client/runtime integration, the current reviewed
V2-029/V2-033/V2-035/V2-025/V2-024 Plans 16-19, V2-026 Plans 12, 14, 15,
and 24-28, V2-039 Plans 09-11 contracts, and the preapproved artifact at
`~/.gstack/projects/Lovuwer-Zapna-v4/designs/operator-imports-20260730/approved-direction.md`.
Missing evidence is a blocker; do not create a mock backend or parallel client
to make the walkthrough appear complete.

## Design and responsive review

Use `design-review` on the running route and every material backend state. The
review must use real rendered screenshots/artifacts and audit exactly 375px,
390px, 768px, 1024px, and 1440px:

- At 1440px, verify the persistent operator rail, queue/state rail, primary
  mapping/decision workspace, and provenance/audit detail coexist without
  crowding.
- At 1024px, verify audit detail toggles without hiding state or actions.
- At 768px, verify queue-to-stage-selector transition and usable tables.
- At 375px and 390px, verify a linear one-pane task flow, sticky full-width
  actions, and horizontal scroll only inside genuinely wide tables.
- At every material state, verify 200% browser zoom and 200% text size with no
  clipped/overlapping text or control, unreachable action, or page-level
  two-dimensional overflow.

Also audit the approved industrial table-first direction: warm neutral canvas,
strong typography, compact rhythm, restrained green action accent, calm
hierarchy, no gradients/card mosaic/fake progress/placeholder metrics, and no
hover-only controls. Check semantic headings/tables, labels and error
associations, keyboard/focus behavior, live announcements, reduced motion,
contrast, 44px targets, and safe redaction in DOM, console, network, and
screenshots. Capture the review to the skill-prescribed external artifact
directory, not to production source.

Repair every reproduced material visual, responsive, accessibility, interaction,
security, or state-boundary defect. Rerun the affected focused worker gate and
the affected review after each repair. Record lower-priority P3 observations
without widening this slice.

## Independent review policy

Use two independent read-only reviewers, both `gpt-5.6-luna` with reasoning
effort `max`. Neither reviewer may be the implementation author or approve its
own repair:

1. The slice reviewer inspects the Next/React shell boundary, generated-client
   operation/schema use, generated session bootstrap/credential mode,
   deployment-owned storage-origin configuration, presigned-POST exception,
   per-operation controls, V2-025/V2-024 confirmation authority, V2-026
   challenge/verify/proof session/device/case binding,
   V2-039 commercial activation, stale-response handling, accessibility,
   secret/PII/credential redaction, error paths, tests, and responsive evidence.
2. The production-readiness reviewer independently evaluates safe merge and
   bounded operation: security/privacy, tenant isolation, rollback/recovery,
   observability, support ownership, release evidence, worker/browser cleanup,
   external Gemini evidence, inherited environment dependencies, and failure
   behavior. Conditional approval is a block.

Reproduce every proposed P0-P2 finding. Repair confirmed material findings,
rerun the affected worker gates, and obtain fresh independent Luna-max reviews
of every affected surface until no valid blocking finding remains. Do not
substitute another model or reasoning effort.

The final review packet must contain both required keys:

- `slice_scope_verdict: APPROVE_SLICE_SCOPE|BLOCK_SLICE_SCOPE`
- `production_readiness_verdict: APPROVE_PRODUCTION_READY|BLOCK_NOT_PRODUCTION_READY`

Use `zapna-slice-review-verdict` for the slice result. Every blocker must be
classified exactly as `slice_owned`, `inherited_global`, `external_evidence`,
or `future_full_spec_gate`, with owner, evidence, and whether it blocks the
slice verdict, production-readiness verdict, or both. A review-clean default-off
slice may have `APPROVE_SLICE_SCOPE` while unavailable Gemini credentials or an
inherited deployment dependency produces `BLOCK_NOT_PRODUCTION_READY`.

## Computer Use walkthrough

Read the complete `computer-use:computer-use` skill and its confirmation rules
before operating the application. The coordinator owns worker lifecycle;
Plan 03 does not independently start, stop, or mutate the worker. Run the
walkthrough only through the coordinator's `zapna-cloud-worker` job and record
the job ID, environment, tenant/outlet scope, and safe artifact paths.

Use a test operator and isolated non-production tenant/outlet with a safe,
synthetic fixture. Establish only approved local tunnels. Walk the real flow:

1. Bootstrap through generated `getAuthSessionContext` with a fresh idempotency
   key, exact `client_surface=operator_web`, and current opaque
   `device_binding_proof`. Exercise approved same-origin cookie, approved
   credentialed cross-origin cookie, and transient `authToken` fixtures; prove
   ambiguous/unapproved origin, missing/rotated proof, unsafe response, and
   stable denials fail closed and remain redacted.
2. Upload a stock or fresh-produce sheet through the generated create-upload
   operation and real presigned-POST helper. Verify the browser sends the Blob
   plus exactly the returned signed fields only to the validated storage target,
   then finalizes through the generated client and observes backend-owned scan,
   parse, and staging states. Exercise expired target, checksum mismatch, and
   abort without leaking the target or signed fields. Prove exact
   deployment-owned `URL.origin` allowlisting, production HTTPS, explicit
   dev/test HTTP, userinfo/fragment/redirect rejection, V2-029-owned `file`
   form part, and 200-299 success versus non-2xx failure.
3. Inspect deterministic mapping suggestions, opaque cursor pagination, and
   provider-safe metadata. Exercise the explicit provider-unavailable state;
   when authorized Gemini evidence exists, also exercise reviewed synthetic
   real-Gemini suggestions before enablement.
4. Edit mapping decisions and exercise accept/reject/profile activation as the
   accepted contract permits. Confirm each operation uses its exact tabled
   idempotency/expected-version/step-up controls and capability denial is
   bounded and non-leaky.
5. Trigger a validation failure, correct the affected rows, and verify preview,
   blocked/partial states, and row-level error summaries.
6. For approve, apply, repair, mapping-profile activation/revoke, and commercial
   activation, visibly exercise the generated V2-026 challenge -> fresh proof
   verify -> one-use action flow. Challenge create must carry a fresh
   idempotency key, exact action/target, current opaque device proof, and
   `case_id=null` for normal import; reject untrusted non-null cases. Prove same
   bootstrap session/device, action/capability, tenant/store/outlet,
   target/hash/version binding, expiry, consumed-token replay denial, fresh
   proof on retry, and cache/storage/DOM/log redaction.
7. Read `CatalogPublishedImportConfirmationEnvelope` and exercise the complete
   Plan 18 fixture matrix: every import-run state including
   `approval_revoked`; apply `pending|approval_revoked|applied|failed|
   repair_required|rolled_forward|null`; confirmation
   `not_applied|pending|confirmed|failed|repair_required`; projection
   `not_observed|current|partially_superseded|superseded`; exact ledger-ID and
   count presence; known zero versus unknown absence; mismatch/unknown-enum /
   negative-count fail-closed behavior. Do not fake transitions in the browser.
8. Refresh and restart the client to prove state persists in the backend. Check
   keyboard-only operation, all five responsive sizes plus 200% zoom/text,
   bounded errors, browser console/network failures, no secret/PII/raw-provider
   leakage, and absence of manual order acceptance, picker/rider assignment,
   dispatch, or payment controls.

Capture screenshots and safe evidence at stage boundaries. Do not place raw
uploads, prompts, provider responses, signed URLs/form fields, challenge nonces,
proof references/tokens, credentials, or sensitive rows in artifacts. Those
sentinels may appear only transiently in the intended storage network request
and the owning generated create-upload/auth response/request closures; they
must be absent everywhere else. At completion the coordinator must prove
tunnels/services are shut down and the worker is `TERMINATED`.

## External Gemini credential semantics

Credential/project access is `external_evidence`, never a UI prerequisite or a
reason to request a user secret. Deterministic mapping, fake-provider coverage,
provider-unavailable behavior, redaction, and recovery are mandatory in the
repository slice. If the restricted credential is available, the walkthrough
must run one synthetic real-Gemini smoke through the authorized secret store /
Zapna project before provider enablement; never print, persist, commit, or send
the key to the browser. Record only safe provider/model/status/hash/latency
metadata. If it is unavailable, record the exact external blocker and retain
`BLOCK_NOT_PRODUCTION_READY` for Gemini-enabled operation while allowing the
default-off dashboard slice to receive a review-clean slice verdict.

## Focused evidence and final handoff

Run the real focused dashboard gates through the worker (never a historical
report-only or deferred gate), with zero selected-test skips:

```powershell
corepack pnpm --filter @zapna/operator-dashboard test:imports
corepack pnpm --filter @zapna/operator-dashboard test:imports:browser
corepack pnpm --filter @zapna/operator-dashboard test:imports:accessibility
corepack pnpm --filter @zapna/operator-dashboard typecheck
corepack pnpm --filter @zapna/operator-dashboard build
```

Record each command's worker job ID, exit code, selected/passed/failed/skipped
counts, duration, and report/artifact path, plus the design-review and
Computer Use evidence. Run `git diff --check` locally. The root coordinator,
after this plan's evidence is complete, runs the repository's one combined
services/API/client/dashboard/spec/docs gate exactly once; Plan 03 does not
duplicate that command.

The final handoff must include the reviewed commit/files, exact upstream
contract evidence, session-bootstrap/credential-mode and storage-origin
configuration evidence, 375/390/768/1024/1440 plus 200%-zoom/text screenshots,
accessibility/overflow/console/network checks, Computer Use transcript,
external Gemini status, both Luna-max reviewer identities/efforts/findings,
blocker classifications, all repaired findings, remaining P3 notes, and both
required verdict keys. A missing required command, unproven termination,
credential leak, generated-client drift, invalid scope, or unresolved material
finding is `BLOCK_SLICE_SCOPE` and `BLOCK_NOT_PRODUCTION_READY`.
