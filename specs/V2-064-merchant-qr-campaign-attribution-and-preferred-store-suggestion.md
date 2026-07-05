spec_id: V2-064
title: V2-064: Merchant QR Campaign Attribution And Preferred Store Suggestion
contract_status: Candidate
production_enablement_status: Disabled by Default
source_context: Recommend Prompt.txt, third-pass UX/Tally enrichment plan
generated_at: 2026-06-14

# V2-064: Merchant QR Campaign Attribution And Preferred Store Suggestion

## Status

| Field | Value |
|---|---|
| spec_id | V2-064 |
| contract_status | Candidate |
| implementation_status | Candidate for disabled-by-default implementation |
| production_enablement_status | Disabled by Default |
| owner | Growth/product owner with customer app, operator dashboard, security, privacy, and platform admin reviewers |
| primary_personas | Buyer, supermarket owner/operator, founder/admin |
| first_release_classification | Included in first stable release as default-off build-start scope; not enabled for production traffic until gates close |
| phase1_boundary | Optional growth loop; does not replace Phase 1 BYO-ERP or commerce gates |

This spec introduces a candidate growth loop for supermarket-owned Zapna QR campaigns. Supermarkets may self-advertise Zapna through their own QR campaigns when the operator capability and campaign flags allow it. QR is included in the first stable release only as default-off build-start scope. It is not enabled for production traffic, production campaign creation, merchant-visible analytics, app-link rollout, or customer preference mutation until platform deep-link, attribution, privacy, abuse, UX, and canonical store-selection gates pass.

Production readiness is blocked while any `BLOCKED DECISION` in this spec remains unresolved. Engineering may implement disabled-by-default candidate paths and tests for campaign creation, signed URLs, public landing, app context handoff, suggestion creation, confirm/skip/choose-another/undo, aggregate analytics, admin suspend/revoke, and abuse tests. It must not enable production campaign creation, customer preference mutation from QR, merchant analytics, app-link rollout, protected QR admin actions, or abuse automation until the relevant gates are closed, including the V2-026 protected-action registry and route-drift gates for any protected QR route.

## Release-Cut Build-Start Patch - 2026-06-16

V2-064 is first stable release scope for build-start only, with every operator/customer/admin path default-off and backed by non-production fixtures unless the production enablement gates below are explicitly closed. Build-start implementation may include the signed URL service, public landing route, installed-app deep-link resolver contract, `candidateStoreId` suggestion payload, confirm/skip/choose another/undo UX contract, aggregate metric rollup scaffolding, admin suspend/revoke/debug scaffolding, and campaign abuse tests. These paths must use disabled production flags and test/staging fixture data by default.

Production enablement remains blocked on domain and app-link evidence, canonical store-selection owner ratification, V2-026 protected-action registry readiness, merchant analytics privacy thresholds and retention mapping, campaign abuse owner/SLA approval, platform verification, and production campaign creation approval. This patch does not mark V2-064 production-ready and does not weaken consent, privacy, fraud, abuse, attribution, platform, protected-action, or merchant analytics gates.

Hard invariants for the release cut:

- QR must never silently mutate selected-store or preferred-store state.
- User explicit choice wins over any campaign suggestion, QR touch, pending suggestion, or inferred attribution.
- QR cannot override serviceability, inventory, pricing, tax, cart, checkout, fulfillment, store status, or suspended merchant/store/tenant restrictions.
- Merchant analytics remain aggregate-only, thresholded, and privacy-gated; no merchant-visible customer identity, customer list, raw device identifier, or per-customer attribution trail is allowed.
- Signed QR links must be revocable, finite, unguessable, and rejected when forged, expired, suspended, revoked, malformed, or tied to an ineligible merchant/store/tenant.

## Summary

A supermarket owner or operator can create a signed Zapna QR campaign to self-advertise Zapna. A customer who scans the QR is routed through a public signed URL. If the Zapna customer app is installed, verified Android App Links or iOS Universal Links open the app. If the app is not installed, the public landing page routes the customer to the appropriate app store, and Android may later bind attribution through Google Play Install Referrer where available. iOS not-installed attribution defaults to session-only behavior: the buyer must re-open the Universal Link or scan again after install unless a future approved provider/path explicitly changes the policy.

The campaign can create a pending store preference suggestion and may preselect the suggested supermarket in the customer-facing flow. It must never silently change a buyer's selected or preferred store. The customer must confirm, skip, choose another store, or undo a QR-confirmed preference. Explicit buyer choice always wins. If a buyer scans another supermarket QR while a preferred store already exists or another QR suggestion is pending, the new scan creates a replacement suggestion only; skipped scans do not change preference. Serviceability, inventory, store status, pricing, tax, cart, checkout, and fulfillment rules still override any suggestion.

Merchants see aggregate funnel analytics only. They do not see raw customer identity, raw phone numbers, raw device identifiers, or per-customer attribution trails.

## External Source Notes

Accessed 2026-06-14; rechecked for decision batch 06 on 2026-06-15:

- Android App Links: `https://developer.android.com/training/app-links`
  - Use verified links for owned domains so installed apps can open corresponding content without an app chooser where verification passes.
- Android App Links verification: `https://developer.android.com/training/app-links/verify-applinks`
  - Production/staging evidence must show the campaign domain reaches `verified` state for the actual Android package on test devices or release builds; user-selected association is not enough for production rollout evidence.
- Google Digital Asset Links: `https://developers.google.com/digital-asset-links/v1/getting-started`
  - Android association requires a public statement list at `https://<domain>/.well-known/assetlinks.json` containing the Android package name and SHA-256 signing certificate fingerprint for the app allowed to handle the domain.
- Google Play Install Referrer: `https://developer.android.com/google/play/installreferrer`
  - Android can retrieve referral content from Google Play, including referrer URL and click/install timestamps, subject to Play Store availability and version requirements.
- Firebase Dynamic Links FAQ: `https://firebase.google.com/support/dynamic-links-faq`
  - Firebase Dynamic Links shut down on August 25, 2025. Do not use Firebase Dynamic Links for this spec.
- Apple Universal Links archive: `https://developer.apple.com/library/archive/documentation/General/Conceptual/AppSearch/UniversalLinks.html`
  - iOS Universal Links require an HTTPS-hosted `apple-app-site-association` file and app associated-domain entitlement; the AASA app identifier is the Apple team/app ID prefix plus the bundle ID.
- Expo iOS Universal Links: `https://docs.expo.dev/linking/ios-universal-links/`
  - iOS Universal Links require an HTTPS-hosted `apple-app-site-association` file and native associated-domain configuration.

## OSS/vendor research and build-vs-fork decision

| Field | Decision |
|---|---|
| Problem area | QR campaign creation, signed public landing, app-link/install-referrer handoff, explicit customer store suggestion, aggregate operator analytics, admin moderation, and QR asset generation. |
| Searched repositories/packages/vendors | 2026-06-27 OSS reports and addendum: node-qrcode, qr-code-styling, Play Install Referrer RN, Dub, Expo/App Links/Universal Links docs, Android App Links, Google Digital Asset Links, Google Play Install Referrer, Apple Universal Links. |
| Candidates | Use node-qrcode for plain QR assets. Defer or cautiously gate qr-code-styling until scan reliability evidence exists. Adapt/build in-house preferred for Play Install Referrer bridge after Expo/New Architecture proof. Treat Dub as reference-only due license/product mismatch. |
| Fork/adapt/build decision | Build QR campaign, attribution, suggestion, analytics, and moderation backend internally. Use node-qrcode behind an asset-generation wrapper. Keep styled QR, Android deferred attribution, and production app-link claims gated until evidence exists. |
| Reason for rejecting candidates | Link attribution products and styled QR libraries cannot own Zapna consent, store preference, serviceability, privacy thresholds, abuse controls, or tenant/RLS authority. Firebase Dynamic Links is forbidden/deprecated for this spec. |
| License/legal/security approval | Growth/product, mobile/platform, security, privacy, legal, and support approval required before styled QR, install-referrer native bridge, production domains, or merchant-visible analytics. |
| Provenance/dependency/SBOM scan requirements | Lockfile, SBOM, vulnerability/license scan, QR decode/print-size tests, app-link association artifact hashes, native build identifiers, and privacy threshold evidence. |
| Abstraction boundary/wrapper requirement | `/s/{signedCampaignCode}` is V2-064 public web. `/store-suggestion/:suggestionId` is the V2-064/V2-010 app-first explicit-choice screen. `/store/select` remains the canonical store-selection UI. Operator/admin web panels consume generated backend contracts only; they must not invent campaign APIs or create live campaign side effects outside V2-064. |
| Rollback/replace plan | Disable QR flags, revoke or pause campaigns, preserve audit and explicit customer preferences, disable install-referrer/app-link claims, and replace QR renderer behind the asset wrapper. |
| Test fixture/adaptation plan | QR decode/print matrix, signed URL canonicalization, forged/expired/suspended/revoked tests, explicit confirm/skip/choose-another/undo tests, generated-client contract tests, app-link verification fixtures, Play Install Referrer duplicate/mismatch tests, and merchant analytics threshold tests. |
| Owner approval evidence | V2-064 owner, V2-010 mobile owner, canonical store-selection owner, V2-013 operator owner, V2-026 security/auth owner, V2-052 privacy owner, mobile/platform owner, support/SRE/legal. |

## Problem

Supermarkets can advertise Zapna to their own walk-in customers, but an unsafe QR design could damage trust by changing customer preference without consent, leaking customer acquisition details to merchants, or relying on deprecated/deceptive attribution mechanisms.

Zapna needs a campaign contract that supports merchant growth while preserving buyer control, privacy, serviceability, inventory, checkout authority, and platform abuse controls.

## Goals

- Let an eligible supermarket create revocable signed QR campaigns.
- Route scans through a public signed URL that exposes only safe public campaign state.
- Support installed-app open with Android App Links and iOS Universal Links.
- Support Android deferred install attribution through Play Install Referrer where available.
- Treat iOS not-installed attribution as session-only by default; support binding only through installed-app open, re-opened Universal Link, or re-scan unless a future approved provider/path changes the policy.
- Create a pending `store_preference_suggestion` after a valid QR touch.
- Require explicit buyer confirmation before updating store selection or preferred-store state.
- Provide buyer skip, choose-another, undo, and support-assisted recovery paths after a QR suggestion or QR-confirmed preference.
- Preserve existing customer store-selection semantics and server authority.
- Show merchants aggregate funnel analytics from scan to first/repeat order.
- Provide platform admin controls for abuse, suspension, privacy review, and funnel health.
- Fail closed for forged, expired, suspended, replayed, or unsafe campaigns.

## Non-Goals

- No silent customer preference mutation.
- No customer-selected fulfillment outlet override for V2-062 multi-outlet routing.
- No checkout bypass, inventory bypass, pricing bypass, tax bypass, payment bypass, or fulfillment bypass.
- No raw customer identity or customer list exposed to merchants.
- No Firebase Dynamic Links.
- No deterministic iOS deferred attribution claim in the default build; any future provider/path is a separately approved production enhancement and not required for disabled-by-default buildability.
- No paid ads platform integration.
- No coupon, wallet, loyalty, referral reward, cashback, subscription, or promotion funding logic.
- No public campaign analytics endpoint that reveals tenant-private data.
- No QR campaign write access for customers, riders, pickers, or support without a scoped case.

## Dependencies

| Spec | Relationship |
|---|---|
| V2-004 | API envelope, auth, tenancy, RLS, idempotency, problem details, worker context, OpenAPI route metadata, generated-client baseline, and route inventory. |
| V2-010 | Customer Expo app, deep-link resolver, store selection route, local storage constraints, generated clients. |
| V2-013 | Operator dashboard route shell and tenant/operator UX conventions. |
| V2-014 | Serviceability and location checks that may make a suggested store unusable. |
| V2-024 | Canonical store/listing/inventory facts consumed by checkout and availability checks. |
| V2-026 | Auth, step-up where needed, session binding, deep-link protected action guards, `auth_step_up_action` registry rows/action keys, generated Go or language-neutral handler artifacts plus generated TypeScript client constants for UI/web/Expo, shared guard consumption, denial/audit coverage, and oasdiff/Spectral route-diff gates for protected QR routes. |
| V2-030 | Platform admin shell; V2-064 admin controls mount under existing admin surfaces. |
| V2-043 | Fraud/risk signals and abuse review hooks. |
| V2-048 | Feature flags, kill switches, experiment logging primitives. |
| V2-050 | Versioned APIs, generated clients, route namespace policy. |
| V2-051 | Event schema registration and outbox compatibility. |
| V2-052 | Audit retention and privacy-safe payload rules. |
| V2-062 | Multi-outlet routing constraints; customer suggestion cannot override fulfillment routing. |

## Source Of Truth And Ownership

| State | Source of truth | Owner | V2-064 behavior |
|---|---|---|---|
| QR campaign and signed URL lifecycle | `merchant_qr_campaign` plus signed-code deny list | Growth/platform API | Owns create, pause, resume, suspend, revoke, expiry, audit, and public verification. |
| Public scan/touch attribution | `qr_attribution_touch` | Growth/platform API | Owns privacy-safe scan, rejection, binding, attribution expiry, dedupe, and fraud-filtered touch records. |
| Pending QR store suggestion | `store_preference_suggestion` | Customer app/API with growth attribution | Owns pending/viewed/skipped/expired/superseded suggestion state only. |
| Customer selected/preferred store | Canonical customer store-selection mutation and `customer.preferred_store_changed.v1` | Customer app/platform API owner | V2-064 never writes preference directly; confirm/undo/support correction must call the canonical mutation. |
| Serviceability | Canonical serviceability/location contracts | Serviceability owner | V2-064 consumes current result and cannot override it. |
| Inventory/listing | Canonical catalog/listing/inventory contracts | Catalog/inventory owner | V2-064 consumes availability summaries and cannot expose or mutate stock. |
| Pricing/tax/checkout | Canonical cart, pricing, tax, payment, checkout, fulfillment contracts | Commerce owners | V2-064 only requests cart/checkout revalidation after preference changes. |
| Merchant dashboard analytics | `campaign_metric` rollups | Growth analytics/privacy | Owns aggregate-only formulas, suppression, freshness, and dashboard rows. |
| Audit/support/debug | `campaign_audit_log` plus scoped support cases | Admin/support/privacy | Owns safe lookup, redaction, reason capture, and audit trails. |
| Abuse moderation | `campaign_abuse_case` | Security/SRE/growth after blocked decision | Owns queue state, SLA, enforcement action, and escalation. |
| Protected QR action gating | V2-026 `auth_step_up_action` registry plus V2-004 route metadata | Security/auth owner with QR route owner | Owns protected-action keys, target binding, tenant binding, generated Go/language-neutral handler artifacts, generated TypeScript client constants for UI/web/Expo, shared guard use, denial/audit semantics, and route-diff coverage for protected QR admin, campaign, preference, abuse, and override actions. |

## Domain Invariants

- A QR campaign can suggest a supermarket/store; it cannot set it silently.
- A customer confirmation is required before server store selection or preferred-store state changes.
- Skip, choose-another, dismiss, expiry, invalidation, or support investigation cannot set preference.
- Scanning a different supermarket QR while a preferred store or pending QR suggestion exists creates a replacement suggestion only; the previous preference remains unchanged until explicit confirmation succeeds.
- Skipping or dismissing a replacement suggestion leaves the existing preference and any explicit buyer choice unchanged.
- Scanning the same supermarket QR again dedupes or refreshes the pending suggestion within the attribution window; it does not create a new preference mutation.
- Undo of a QR-confirmed preference must call the same canonical store-selection mutation contract and must not delete QR audit evidence.
- Explicit buyer selection always wins over campaign suggestion.
- Serviceability, inventory, checkout, store status, and tenant suspension always override a suggestion.
- Deep links are navigation hints. The app must authenticate, authorize, check version policy, and refetch server state before showing protected suggestion state.
- Protected QR route/action classes must consume V2-026 through registry-backed generated Go/language-neutral artifacts in backend handlers, generated TypeScript client constants in UI/web/Expo surfaces, and the shared guard; ad hoc `action_key` strings, local step-up checks, route-only role checks, or production mutations from shadow/disabled registry rows are forbidden.
- The public signed route reveals only public campaign landing data and safe redirect targets.
- A forged, expired, suspended, revoked, replayed, or malformed campaign code records a safe rejected touch and cannot create a suggestion.
- Merchant analytics are aggregate-only and thresholded before display.
- QR attribution cannot be used as proof of user consent.
- QR attribution expires and must be visible to the buyer where it affects suggestion UX.
- QR attribution is session/time-window based. It may support aggregate campaign analytics and suggestion context, but it must not create merchant-visible customer identity, customer lists, raw device identifiers, or per-customer attribution trails.

## Contract Entities

### `merchant_qr_campaign`

| Field | Requirement |
|---|---|
| `campaign_id` | UUID primary key. |
| `tenant_id` | Required tenant/RLS key. |
| `store_id` | Store/supermarket being suggested. Must belong to tenant and be eligible. |
| `campaign_code_hash` | Hash of signed public code. Raw code is not stored after creation except printable artifact generation policy. |
| `campaign_name` | Operator-visible label, length-bounded. |
| `placement_label` | Optional safe placement hint, such as `front_counter` or `receipt_poster`; no raw address or customer data. |
| `status` | `draft`, `active`, `paused`, `suspended`, `expired`, `revoked`, `archived`. |
| `starts_at`, `expires_at` | Required. Default expiry must be finite. |
| `signed_url_version` | Signing key/version reference. |
| `qr_asset_upload_id` | Optional generated QR artifact reference through V2-029 if persisted. |
| `analytics_visibility` | `aggregate_only`. No other value in this spec. |
| `created_by_actor_id`, `created_at`, `updated_at` | Required audit fields. |
| `version` | Optimistic concurrency. |

### `qr_attribution_touch`

| Field | Requirement |
|---|---|
| `touch_id` | UUID primary key. |
| `campaign_id` | Nullable when code is invalid; store safe rejection reason. |
| `tenant_id`, `store_id` | Nullable until campaign verified. |
| `anonymous_scan_id` | Random server-generated id. Not a device id. |
| `customer_id` | Nullable; set only after authenticated app/customer association and never exposed to merchant analytics rows. |
| `touch_type` | `scan`, `landing_page_view`, `app_link_open`, `store_redirect`, `install_referrer`, `first_open`, `suggestion_view`, `confirmation`, `skip`, `expiry`. |
| `platform` | `android`, `ios`, `web`, `unknown`. |
| `attribution_confidence` | `direct_link`, `play_install_referrer`, `session_only`, `unsupported`, `rejected`. |
| `source` | `signed_route`, `app_link`, `universal_link`, `play_install_referrer`, `manual_app_open`, `unknown`. |
| `ip_prefix_hash`, `user_agent_family` | Optional privacy-safe abuse fields. |
| `dedupe_key_hash` | Required for duplicate filtering. |
| `rejection_code` | Nullable stable reason code. |
| `expires_at` | Required. |
| `created_at` | Required. |

### `store_preference_suggestion`

| Field | Requirement |
|---|---|
| `suggestion_id` | UUID primary key. |
| `customer_id` | Required after authenticated creation. |
| `tenant_id`, `store_id`, `campaign_id` | Required. |
| `status` | `pending`, `viewed`, `confirmed`, `skipped`, `choose_another`, `undo_available`, `undone`, `expired`, `invalidated`, `superseded`. |
| `reason` | `merchant_qr_campaign`. |
| `expires_at` | Required and visible in UI. |
| `serviceability_snapshot_id` | Nullable; latest server checks still required before confirmation and checkout. |
| `current_selection_version` | Optional version observed at prompt render. Confirmation must handle stale version. |
| `created_from_touch_id` | Required. |
| `created_at`, `updated_at` | Required. |

### `preferred_store_confirmation`

| Field | Requirement |
|---|---|
| `confirmation_id` | UUID primary key. |
| `suggestion_id` | Required. |
| `customer_id` | Required and object-scoped. |
| `tenant_id`, `store_id`, `campaign_id` | Required. |
| `decision` | `confirmed`, `skipped`, `choose_another`, or `undo`. |
| `confirmation_copy_version` | Required. |
| `store_selection_mutation_id` | Required for `confirmed` and `undo` after the canonical store-selection mutation commits; null for `skipped` and `choose_another`. |
| `store_selection_result` | `changed`, `unchanged`, `blocked`, or `pending_store_selection`. |
| `selection_before_store_id`, `selection_before_version` | Required for `confirmed` and `undo`; captures the canonical store-selection state observed inside the transaction. |
| `selection_after_store_id`, `selection_after_version` | Required when the canonical store-selection mutation succeeds. |
| `undo_of_confirmation_id` | Required for `undo`; references the QR confirmation being reversed. |
| `cart_revalidation_required` | Boolean returned by the canonical store-selection mutation. |
| `idempotency_key_hash` | Required. |
| `created_at` | Required. |

### `CampaignMetric` / `campaign_metric`

| Field | Requirement |
|---|---|
| `metric_id` | UUID primary key. |
| `campaign_id`, `tenant_id`, `store_id` | Required rollup scope. |
| `metric_name` | One registered metric name from the Merchant Dashboard Metrics section. |
| `grain` | `hour`, `day`, or `campaign_lifetime`. |
| `window_start`, `window_end` | Required UTC window bounds. |
| `source_event_names` | Required list of event names used to build the metric. |
| `value` | Non-negative integer count, decimal rate, or confidence percentage according to metric definition. |
| `unit` | `count`, `ratio`, or `percentage`. |
| `privacy_status` | `displayable`, `threshold_suppressed`, or `admin_only`. |
| `aggregation_threshold_version` | Required privacy threshold/version reference. Production analytics are blocked until this points to an approved privacy artifact. |
| `freshness_calculated_at` | Required rollup timestamp. |
| `retention_class` | Required V2-052 retention/export mapping reference. Production analytics are blocked until this is approved. |

### `CampaignAuditLog` / `campaign_audit_log`

| Field | Requirement |
|---|---|
| `audit_id` | UUID primary key. |
| `campaign_id` | Nullable for invalid-signature or not-found attempts. |
| `tenant_id`, `store_id` | Nullable until a campaign is verified. |
| `actor_type` | `operator`, `customer`, `admin`, `system`, or `anonymous_public`. |
| `actor_id_hash` | Nullable privacy-safe actor hash; raw customer identity is prohibited. |
| `action` | `create`, `pause`, `resume`, `scan_accept`, `scan_reject`, `suggestion_create`, `confirm`, `skip`, `choose_another`, `undo`, `suspend`, `revoke`, `analytics_read`, `support_lookup`, `abuse_score`, `abuse_transition`, `admin_override`, `expiry`. |
| `reason_code` | Stable error, moderation, or user-decision reason code. |
| `case_id` | Nullable support/admin case id for scoped investigations. |
| `request_id`, `idempotency_key_hash` | Required when available. |
| `safe_payload` | JSON containing ids, hashes, status, versions, counts, and reason codes only. |
| `created_at` | Required. |

### `campaign_abuse_case`

| Field | Requirement |
|---|---|
| `case_id` | UUID primary key. |
| `campaign_id`, `tenant_id`, `store_id` | Required. |
| `state` | `queued`, `triaged`, `watching`, `merchant_action_required`, `suspended`, `revoked`, `closed_false_positive`, `closed_remediated`, `escalated_security`. |
| `risk_reason` | `scan_spike`, `invalid_signature_spike`, `bot_pattern`, `self_scan_pattern`, `out_of_area_advertising`, `fake_qr_report`, `privacy_complaint`, `suspended_merchant_attempt`, `manual_admin_review`. |
| `risk_score` | Integer 0-100 from the abuse policy. |
| `owner_team` | Required configured team. Production creation is blocked until the owner is approved. |
| `sla_due_at` | Required. Production creation is blocked until the SLA is approved. |
| `admin_action` | Nullable latest action: `none`, `warn_operator`, `pause_campaign`, `suspend_campaign`, `revoke_campaign`, `suspend_tenant`, `escalate_security`. |
| `audit_id` | Required latest audit log reference. |
| `created_at`, `updated_at` | Required. |

## User Journeys

### Operator Creates A QR Campaign

1. Operator opens `/operator/growth/qr-campaigns`.
2. Operator creates a campaign with name, store, placement label, start time, and expiry.
3. Server checks operator capability, tenant/store ownership, store eligibility, and feature flags.
4. Server creates campaign in `draft` or `active` state and returns a signed URL `/s/{signedCampaignCode}`.
5. Operator downloads or prints the QR asset.
6. Analytics remain empty until scans are recorded.

### Installed App Customer Scan

1. Customer scans QR.
2. Public route `/s/{signedCampaignCode}` verifies signature, campaign status, expiry, and abuse/rate limits.
3. Route records a safe scan/landing touch and opens verified App Link or Universal Link if supported.
4. App receives campaign context as a navigation hint only.
5. App checks version policy, auth/session, route allowlist, and refetches server suggestion state.
6. Server creates or returns a pending `store_preference_suggestion`.
7. Customer sees "Make this supermarket your preferred store?" with confirm and skip actions.
8. Confirm calls the customer confirmation API, which records consent and invokes or aligns with the owning store-selection contract.
9. Skip records a skip decision and does not change preference.

### Not Installed Android Scan

1. Customer scans QR and lands on `/s/{signedCampaignCode}`.
2. Public landing records scan and shows safe store/app install messaging.
3. Customer taps install/open and is routed to Google Play with a referrer payload where supported.
4. On first app open, app reads Play Install Referrer through an approved native integration.
5. App sends the referrer to `POST /v1/customer/attribution/qr-touch` after auth or after anonymous-to-auth binding rules.
6. Server creates a pending suggestion only if campaign and attribution are still valid.

### Not Installed iOS Scan

1. Customer scans QR and lands on `/s/{signedCampaignCode}`.
2. Public landing can route to App Store and record a session-only touch.
3. iOS Universal Links handle installed-app open.
4. This spec does not claim deterministic iOS deferred install attribution.
5. First app open after App Store install cannot automatically bind the campaign by default. The user must re-open the Universal Link or scan again to create a bindable QR suggestion.

### Buyer Confirmation UX

1. Customer opens `/store-suggestion/:suggestionId`.
2. App refetches suggestion, current store selection, serviceability, and store status.
3. If suggestion is valid, show:
   - suggested supermarket name
   - confirmation copy
   - expiry
   - confirm action
   - skip action
   - choose-another action
4. If serviceability/store status blocks usage, show clear unavailable state and allow skip/dismiss.
5. Confirm changes store selection only after server-side authorization, idempotency, and latest state checks.
6. Existing cart/checkout must revalidate against server state.

### Buyer Recovery, Choose Another, And Undo

1. `Not now`, back, dismiss, expiry, or invalidation records no preference mutation.
2. `Choose another` records a QR decision of `choose_another`, suppresses the QR prompt for the same suggestion, and routes the buyer to the canonical store-selection UI. The eventual store change, if any, is owned by the canonical store-selection mutation.
3. After a QR confirmation succeeds, the confirmation result must expose an `Undo` action until the earlier of suggestion expiry, 24 hours after confirmation, or the next completed checkout that used the new store selection.
4. Undo calls the canonical store-selection mutation with `mutation_reason=merchant_qr_undo`, `source_confirmation_id`, and the captured `selection_before_*` version. If the previous store is no longer serviceable, active, or version-compatible, undo fails closed and returns `choose_another_required`.
5. A support-assisted correction can only be performed under a scoped support case. Support may view redacted campaign/suggestion/confirmation state and can trigger the same canonical store-selection mutation on behalf of the customer only when the case policy permits it and the customer request is recorded.
6. Any confirm, choose-another, undo, or support correction must force cart and checkout revalidation. Existing cart lines, pricing, tax, payment, fulfillment, and multi-outlet routing are not preserved by QR preference unless the canonical checkout flows revalidate them.
7. QR rollback or campaign revocation never deletes a customer preference that was explicitly confirmed. Reversal requires buyer undo, buyer choose-another, or scoped support correction through the canonical store-selection contract.

### Replacement Suggestion Flow

1. If the buyer scans a QR for the same supermarket as the current preferred store, the server may record a fresh aggregate touch and show a no-op or already-preferred state. It must not call the canonical store-selection mutation.
2. If the buyer scans a QR for a different supermarket while an explicit preferred store exists, the server creates or returns a pending replacement suggestion with `replacement_copy_required=true`. The current preference remains authoritative until the buyer confirms.
3. If a different-store QR is scanned while another pending QR suggestion exists, the newest valid direct scan supersedes the earlier suggestion for display. Superseded suggestions remain audit/aggregate-only and cannot mutate preference.
4. `Not now`, back, dismiss, expiry, or `skip` on a replacement suggestion records the decision and leaves the current preference unchanged.
5. Confirming a replacement suggestion must capture `selection_before_*`, call the canonical store-selection mutation, emit confirmation and preferred-store-changed correlation events, and return undo availability when the mutation succeeds.
6. Undo after a confirmed replacement attempts to restore `selection_before_store_id` through the canonical mutation. If the prior store is now unavailable or version-incompatible, the server returns `choose_another_required` and does not silently select any fallback store.

### Founder/Admin Control

1. Platform member opens `/admin/qr-campaigns`.
2. Admin sees campaign health, abuse review queue, suspended campaigns, aggregate funnel health, and launch blockers.
3. Admin can suspend or revoke a campaign with reason and audit.
4. Admin cannot view raw customer identity from campaign analytics.

## Route Inventory

| Route | Surface | Purpose | Required states |
|---|---|---|---|
| `/s/{signedCampaignCode}` | Public web | Signed campaign landing and app/store routing. | valid, expired, suspended, forged, rate-limited, app-link unavailable, store redirect. |
| `/store-suggestion/:suggestionId` | Customer app | Buyer confirmation screen. | loading, auth required, pending, confirmed, skipped, expired, invalidated, store unavailable, permission denied, offline retry. |
| `/operator/growth/qr-campaigns` | Operator dashboard | Campaign list, create, print/download, pause, analytics. | loading, empty, active, paused, expired, suspended, analytics thresholded, permission denied, create validation error. |
| `/admin/qr-campaigns` | Platform admin dashboard | Governance, abuse review, suspension, funnel health. | loading, campaign health, abuse queue, suspended, no data, permission denied, action audit pending. |

## API Contract

All APIs use V2-050 problem envelopes, generated clients, auth where required, idempotency for mutations, RLS/object predicates, and audit.

| Method | Path | Caller | Purpose | Idempotency |
|---|---|---|---|---|
| GET | `/s/{signedCampaignCode}` | Anonymous public web | Verify signed campaign, record safe public touch, render landing/app-store routing state. | None |
| POST | `/v1/operator/qr-campaigns` | Tenant owner/operator | Create campaign and signed QR URL. | Required |
| GET | `/v1/operator/qr-campaigns` | Tenant owner/operator | List tenant campaigns. | None |
| GET | `/v1/operator/qr-campaigns/{id}` | Tenant owner/operator | Campaign detail and printable QR metadata. | None |
| POST | `/v1/operator/qr-campaigns/{id}/pause` | Tenant owner/operator | Pause campaign. | Required |
| POST | `/v1/operator/qr-campaigns/{id}/resume` | Tenant owner/operator | Resume eligible campaign. | Required |
| GET | `/v1/operator/qr-campaigns/{id}/analytics` | Tenant owner/operator | Aggregate funnel analytics only. | None |
| POST | `/v1/customer/attribution/qr-touch` | Customer app | Bind safe QR touch/app-link/install-referrer context. | Required |
| GET | `/v1/customer/store-preference-suggestions/{id}` | Customer app | Read own suggestion and current safe state. | None |
| POST | `/v1/customer/store-preference-suggestions/{id}/confirm` | Customer app | Record explicit confirmation and request store-selection mutation. | Required |
| POST | `/v1/customer/store-preference-suggestions/{id}/skip` | Customer app | Record skip. Does not set preference. | Required |
| POST | `/v1/customer/store-preference-suggestions/{id}/choose-another` | Customer app | Record choose-another decision and return canonical store-selection handoff. | Required |
| POST | `/v1/customer/store-preference-suggestions/{id}/undo` | Customer app | Undo a QR-confirmed preference through the canonical store-selection mutation. | Required |
| POST | `/v1/admin/qr-campaigns/{id}/suspend` | Platform admin | Suspend for abuse/privacy/compliance. | Required |
| POST | `/v1/admin/qr-campaigns/{id}/revoke` | Platform admin | Revoke signed route and future attribution. | Required |
| GET | `/v1/admin/qr-campaigns` | Platform admin | Governance list and funnel health. | None |
| GET | `/v1/admin/qr-campaigns/{id}/debug` | Platform admin/support with case | Support-safe campaign debug view with redacted touch/suggestion/audit state. | None |
| POST | `/v1/admin/qr-campaigns/{id}/abuse-cases/{caseId}/transition` | Platform admin | Move abuse/moderation queue state and optionally enforce campaign action. | Required |

### V2-026 Protected-Action Registry Readiness

V2-064 may be implemented behind disabled production flags before protected-action enforcement is enabled, but any protected QR route/action class cannot merge or execute as a protected mutation until V2-026 and V2-004 readiness evidence exists. Readiness means all of the following are present for the route/action class: a seeded V2-026 `auth_step_up_action` registry row with stable `action_key`; target binding; tenant binding; generated Go or language-neutral protected-action artifacts consumed by backend handlers; generated TypeScript client constants consumed by UI/web/Expo clients; V2-004 route metadata (`auth_required`, `capability`, `tenant_source`, `target_loader`, `protected_action_key`, `idempotency_required`, `audit_event`, and stable problem codes); shared guard consumption before downstream business logic; denial/audit coverage through V2-026 `auth_security_event` plus QR `campaign_audit_log` where safe; and route-diff tests proving protected route inventory and registry rows match.

The V2-026 oasdiff plus Spectral route-drift gates are mandatory for QR routes. Any OpenAPI or route inventory change that adds a protected QR route, changes a protected QR method/path, changes `protected_action_key`, weakens route metadata, or introduces an ad hoc action string must fail CI until the matching registry fixture, generated Go/language-neutral handler artifact, required TypeScript client constant, target/tenant binding, denial/audit tests, and V2-004 route metadata are updated in the same change.

| Protected QR route/action class | Routes/actions | V2-026 registry/action-key requirement | Target and tenant binding | Shared guard, denial/audit, and route metadata |
|---|---|---|---|---|
| QR campaign admin and support debug | `/v1/admin/qr-campaigns`, `/v1/admin/qr-campaigns/{id}/debug`, and admin dashboard actions that expose cross-tenant, customer-linked, or support-case detail | Registry row required when route metadata marks the admin read/debug action protected. Suggested action keys: `merchant_qr_admin_read`, `merchant_qr_admin_debug_read`. Generated Go/language-neutral handler artifacts and required TypeScript client constants are mandatory; runtime strings are forbidden. | Target is campaign id plus `case_id` when detail/debug is requested. Tenant binds from the campaign row or explicit tenant filter validated through platform case context. | Guard runs before debug data or customer-linked timeline loading. Denials use V2-026 non-disclosing auth errors and must audit `analytics_read` or `support_lookup` only with hashes/statuses. V2-004 metadata must mark platform capability, case requirement, target loader, and redaction policy. |
| Campaign create/pause/resume where protected | `POST /v1/operator/qr-campaigns`, `/v1/operator/qr-campaigns/{id}/pause`, `/v1/operator/qr-campaigns/{id}/resume` whenever production policy, route metadata, or V2-026 marks public campaign operations protected | Registry rows/action keys required before protected execution: `merchant_qr_campaign_create`, `merchant_qr_campaign_pause`, `merchant_qr_campaign_resume`. Rows may be shadow/disabled for build-start, but production mutation requires enforce mode. | Create binds target to `(tenant_id, store_id)` loaded server-side. Pause/resume bind to `campaign_id` and its owning `(tenant_id, store_id)`. Tenant must come from session membership and target lookup, never from client body alone. | Shared guard consumes the step-up token before insert/status transition. Missing row, disabled row, wrong tenant, target mismatch, stale session, or missing capability denies before mutation and emits V2-026 denial audit; QR audit records only safe `create`, `pause`, or `resume` reason/status after authorization. |
| QR destination/preference mutation | `POST /v1/customer/store-preference-suggestions/{id}/confirm` and `/undo` when they request a store-selection destination/preference mutation; `/choose-another` remains a handoff and must not mutate preference | Registry row/action key required for the protected mutation path. Suggested QR keys: `merchant_qr_preference_confirm`, `merchant_qr_preference_undo`. If the canonical store-selection owner supplies a V2-026 action key, V2-064 route metadata must reference that generated constant rather than a QR-local string. | Target binds to suggestion/confirmation id plus authenticated customer id, campaign id, store id, and current store-selection version loaded server-side. Tenant binds through the suggestion/campaign/store-selection target, not client input. | Guard runs before the canonical store-selection mutation is called. Denials leave suggestion/preference unchanged and audit a safe QR confirmation/undo denial without raw customer identity. Explicit buyer confirmation remains mandatory; step-up proof or QR attribution alone never proves consent. |
| Admin suspend/revoke | `POST /v1/admin/qr-campaigns/{id}/suspend`, `/v1/admin/qr-campaigns/{id}/revoke` | Registry rows/action keys required: `merchant_qr_campaign_suspend`, `merchant_qr_campaign_revoke`; generated Go/language-neutral artifacts required in handlers and generated TypeScript constants required in admin UI/web/Expo clients. Bulk or key-compromise revoke must use the row policy for two-person approval where configured. | Target binds to campaign id, case id, and campaign tenant/store loaded server-side. Tenant binding comes from target campaign plus platform case context; cross-tenant access without case denies. | Shared guard runs before status change or deny-list write. Denials audit through V2-026; successful actions write QR `suspend`/`revoke` audit, preserve explicit customer preferences, and never expose raw customer identity. |
| Abuse-case transition with campaign-changing action | `POST /v1/admin/qr-campaigns/{id}/abuse-cases/{caseId}/transition` when `admin_action` is `pause_campaign`, `suspend_campaign`, `revoke_campaign`, `suspend_tenant`, or `escalate_security` with campaign impact | Registry row/action key required: `merchant_qr_abuse_case_campaign_change`; generated Go/language-neutral handler artifacts and required TypeScript client constants are required. Non-changing queue transitions still require exact capability, case, owner/SLA config, reason, and immutable audit. | Target binds to `(case_id, campaign_id)` and verifies the abuse case, campaign, tenant, store, owner/SLA config, and expected case state in one transaction. Tenant binds from the campaign/case rows. | Shared guard consumes before the campaign-changing transition. If V2-026 two-person runtime is deferred for a row that requires it, the route must fail closed or remain disabled. Audit writes `abuse_transition` plus any campaign event; denial cannot change campaign status. |
| Administrative override actions | Any current or future QR override of launch blockers, production campaign creation gate, privacy/analytics gate, abuse enforcement, printable-template approval, route metadata, debug redaction, or attribution suppression | Registry row/action key required before route merge or manual admin surface exposure: `merchant_qr_admin_override`, narrowed by target/gate in registry metadata. No override may bypass consent, preference mutation boundaries, raw-identity redaction, disabled production gates, or V2-026 guard enforcement. | Target binds to the specific campaign, tenant, gate id, case id, and owner approval artifact. Tenant binding comes from target rows and case context. | Guard and, where policy requires, two-person approval run before any override is recorded. Missing registry coverage, missing case, missing artifact, or disabled row denies and audits. V2-004 route metadata and oasdiff/Spectral route-diff coverage are required in the same change that introduces the override route/action. |

BLOCKED DECISION: V2-026 Protected-Action Registry And Route-Diff Readiness

- Owner: Security/auth owner with V2-004 API owner and QR route owner.
- Required decision: approved protected QR action registry rows/action keys, target binding, tenant binding, generated Go/language-neutral handler artifacts, generated TypeScript client constants for UI/web/Expo, shared guard integration, denial/audit expectations, V2-004 route metadata, and oasdiff/Spectral route-diff gate evidence for QR campaign admin, protected campaign create/pause/resume, destination/preference mutation, admin suspend/revoke, abuse-case campaign-changing transitions, and administrative override actions.
- Engineering gate: protected QR admin, protected campaign create/pause/resume, QR destination/preference mutation, admin suspend/revoke, abuse-case campaign-changing transitions, and administrative override actions remain disabled or fail closed until registry rows, generated Go/language-neutral handler artifacts, required TypeScript client constants, route metadata, shared guard tests, denial/audit tests, and route-diff gates are linked.
- Interim implementation rule: build-start may seed disabled/shadow registry fixtures and route metadata for tests, but production protected mutations cannot execute from shadow or disabled rows. A protected route with missing registry coverage returns a V2-026 denial such as `auth.step_up_required`, `auth.step_up_action_disabled`, or `auth.step_up_unavailable`; it must not fall through to QR business logic.
- Non-closing repo-default: new protected QR routes cannot merge when oasdiff or Spectral detects route drift without matching `auth_step_up_action` coverage, generated Go/language-neutral handler artifacts, required TypeScript client constants, target/tenant binding, V2-004 metadata, shared guard consumption, and denial/audit coverage.

### Store Selection Boundary

V2-064 does not own customer preferred-store state. The only source of truth for selected/preferred store mutations is the canonical customer store-selection mutation contract exposed as `PUT /v1/customer/store-selection` or its versioned successor. QR APIs may create suggestions, consent records, audit logs, and attribution records, but they must not write preferred-store state directly.

`POST /v1/customer/store-preference-suggestions/{id}/confirm`, `/choose-another`, and `/undo` must use this boundary:

1. Start a server transaction scoped to the authenticated customer, suggestion id, tenant, and the shared V2-004 idempotency record derived from the request `Idempotency-Key`.
2. Lock and refetch the suggestion, campaign, store status, customer current store-selection version, and QR confirmation/audit rows.
3. Reject if the campaign, tenant, merchant, store, suggestion, attribution window, serviceability, object authorization, or feature flags are invalid.
4. If `confirm` or `undo` is protected by V2-026 or by the canonical store-selection owner, consume the registry-backed generated action key through the shared V2-026 guard before calling the canonical mutation. Missing registry row, disabled row, target mismatch, tenant mismatch, stale session, missing capability, or audit failure denies before any preference mutation.
5. For `confirm`, create `preferred_store_confirmation(decision=confirmed)` and call the canonical store-selection mutation with `mutation_reason=merchant_qr_confirmation`, `source_suggestion_id`, `source_campaign_id`, `target_store_id`, and `expected_selection_version`. Idempotency travels only through the `Idempotency-Key` header/shared V2-004 record or a safe `idempotency_record_scope`/`idempotency_key_hash` reference accepted by the canonical owner; no body idempotency field is sent.
6. For `undo`, call the canonical store-selection mutation with `mutation_reason=merchant_qr_undo`, `source_confirmation_id`, `target_store_id=selection_before_store_id`, and the captured `selection_before_version`.
7. For `choose-another`, record `preferred_store_confirmation(decision=choose_another)` and return a handoff to the canonical store-selection UI; V2-064 does not mutate preference.
8. Commit only after the canonical mutation succeeds or after a no-op decision is safely recorded.
9. Emit V2-064 confirmation/skip/choose-another/undo events and consume or correlate the canonical `customer.preferred_store_changed.v1` event emitted by the store-selection owner.
10. Return a customer-facing result that states `changed`, `unchanged`, `blocked`, `undo_available`, `choose_another_required`, and `cart_revalidation_required`.

Route ownership alignment: V2-064 owns QR campaign, touch, suggestion, confirmation, skip, choose-another, undo, metric, abuse, and QR audit records. V2-010 owns the app-first Expo screen for `/store-suggestion/[suggestionId]`. The canonical store-selection owner owns `/store/select` and the selected/preferred-store mutation. QR confirmation may request that mutation only after explicit buyer confirmation, server-side authorization, idempotency, latest-state checks, and any required V2-026 guard. Skip, dismiss, choose-another handoff, expiry, invalidation, attribution, campaign rollback, admin suspend, and campaign revoke must not mutate preference.

Conflict handling:

- If the current store-selection version differs from `expected_selection_version`, return `store_selection_conflict` with the latest safe store summary and require the buyer to reconfirm.
- If the customer already has a different explicit preference, QR confirmation must show replacement copy and still require explicit confirmation.
- If the customer scans the same store QR again while the suggestion is pending, return the existing suggestion or refresh safe display metadata without creating a second active suggestion or mutating preference.
- If the customer scans a different store QR while a pending suggestion exists, mark the older suggestion `superseded`, create/return a replacement suggestion for the new scan, and require explicit confirmation before any preference change.
- If the customer skips a replacement suggestion, record `decision=skipped`, preserve the existing preferred store and selection version, and suppress only that suggestion according to normal expiry rules.
- If undo cannot restore the prior store because the store is suspended, not serviceable, deleted, or version-incompatible, return `merchant_qr_undo_not_available` and `choose_another_required`; no fallback store is selected automatically.
- If canonical store-selection emits a failed or delayed mutation result, keep the QR confirmation in `pending_store_selection` support/debug state and do not show the buyer that preference changed.
- QR rollback never reverses canonical store-selection state; buyer undo, buyer choose-another, or support-assisted correction must be used.

BLOCKED DECISION: Canonical Store-Selection Owner Ratification

- Owner: Customer app/platform API owner.
- Required decision: ratify the canonical store-selection mutation route/version, owner team, `customer.preferred_store_changed.v1` schema ownership, and whether `PUT /v1/customer/store-selection` is the final route or only a placeholder for its versioned successor.
- Engineering gate: QR confirmation, undo, support-assisted correction, and production customer preference mutation remain disabled until this ratification is linked and generated-client schemas match.
- Decision batch 06 note, 2026-06-15: not resolved. V2-064 now defines a deterministic integration boundary, transaction sequence, and event-correlation requirement, but the packet does not contain the owning customer app/platform API approval, final route/version, generated-client schema artifact, or event schema owner ratification needed to close the gate.
- Exact missing evidence: owner role/team approval; final mutation route and version; request/response schema used by generated clients; idempotency and conflict semantics accepted by the owning store-selection service; `customer.preferred_store_changed.v1` schema ownership and registration evidence; staging contract-test output proving QR confirm/undo/support correction call only the canonical mutation.
- Interim implementation rule: disabled-by-default tests may use `PUT /v1/customer/store-selection` as a placeholder contract name only when the test fixture labels it as unratified. No production customer preference mutation may depend on the placeholder name.
- Non-closing repo-default: until the Customer app/platform API owner links a ratified final route/version, generated-client schema artifact, transaction and idempotency/conflict semantics, `customer.preferred_store_changed.v1` registry evidence, and staging contract-test output, V2-064 QR confirm, undo, choose-another handoff, support-assisted correction, and production customer preference mutation remain disabled. V2-064 must not directly write `selected_store` or `preferred_store` state.

### Stable Error Codes

- `merchant_qr_disabled`
- `merchant_qr_campaign_not_found`
- `merchant_qr_campaign_expired`
- `merchant_qr_campaign_suspended`
- `merchant_qr_campaign_signature_invalid`
- `merchant_qr_campaign_replay_detected`
- `merchant_qr_campaign_rate_limited`
- `merchant_qr_store_not_serviceable`
- `merchant_qr_store_not_available`
- `merchant_qr_attribution_expired`
- `merchant_qr_attribution_unsupported`
- `merchant_qr_attribution_conflict`
- `merchant_qr_anonymous_binding_invalid`
- `merchant_qr_anonymous_binding_expired`
- `merchant_qr_undo_not_available`
- `merchant_qr_support_case_required`
- `merchant_qr_abuse_case_not_found`
- `merchant_qr_moderation_sla_unconfigured`
- `store_preference_suggestion_not_found`
- `store_preference_suggestion_expired`
- `store_preference_suggestion_already_decided`
- `store_preference_suggestion_not_authorized`
- `store_preference_confirmation_required`
- `store_preference_choose_another_required`
- `store_selection_conflict`
- `merchant_qr_analytics_threshold_not_met`

### API Schema Contract

All JSON APIs use the V2-004/V2-050 envelope: `{ "data": <payload>, "meta": { "request_id": "string", "schema_version": "v1" } }` on success and V2-050 problem details on error. Mutations require `Idempotency-Key`; duplicate keys return the original result for the same actor, route, and normalized body hash. All ids are UUID strings unless named `*_hash`, `*_code`, or `*_version`.

#### Common Schemas

`CampaignSummary`:

```json
{
  "campaign_id": "uuid",
  "store_id": "uuid",
  "campaign_name": "string",
  "placement_label": "string|null",
  "status": "draft|active|paused|suspended|expired|revoked|archived",
  "starts_at": "iso8601",
  "expires_at": "iso8601",
  "signed_url": "string|null",
  "signed_url_version": "string",
  "qr_asset_upload_id": "uuid|null",
  "version": 1
}
```

`SuggestionState`:

```json
{
  "suggestion_id": "uuid",
  "campaign_id": "uuid",
  "store_id": "uuid",
  "status": "pending|viewed|confirmed|skipped|choose_another|undo_available|undone|expired|invalidated|superseded",
  "expires_at": "iso8601",
  "serviceability_status": "unknown|serviceable|not_serviceable|store_unavailable",
  "current_selection_version": 1,
  "replacement_copy_required": true,
  "undo_available": false,
  "choose_another_available": true
}
```

`PreferenceMutationResult`:

```json
{
  "suggestion_id": "uuid",
  "confirmation_id": "uuid|null",
  "decision": "confirmed|skipped|choose_another|undo",
  "store_selection_result": "changed|unchanged|blocked|pending_store_selection",
  "previous_store_id": "uuid|null",
  "current_store_id": "uuid|null",
  "current_selection_version": 1,
  "undo_available": true,
  "choose_another_required": false,
  "cart_revalidation_required": true,
  "blocked_reason": "string|null"
}
```

`PrintableQr`:

```json
{
  "signed_url": "string|null",
  "qr_asset_upload_id": "uuid|null",
  "template_version": "string",
  "review_status": "approved|required|rejected",
  "download_allowed": true,
  "safe_copy": "string"
}
```

`AdminCampaignSummary`:

```json
{
  "campaign_id": "uuid",
  "tenant_id": "uuid",
  "store_id": "uuid",
  "status": "draft|active|paused|suspended|expired|revoked|archived",
  "risk_score": 0,
  "abuse_case_state": "none|queued|triaged|watching|merchant_action_required|suspended|revoked|closed_false_positive|closed_remediated|escalated_security",
  "privacy_gate_state": "open|blocked|approved",
  "app_link_gate_state": "open|blocked|approved",
  "latest_reason_code": "string|null",
  "updated_at": "iso8601"
}
```

`CampaignAuditLogSafe`:

```json
{
  "audit_id": "uuid",
  "campaign_id": "uuid|null",
  "actor_type": "operator|customer|admin|system|anonymous_public",
  "actor_id_hash": "string|null",
  "action": "string",
  "reason_code": "string|null",
  "case_id": "uuid|null",
  "created_at": "iso8601"
}
```

`RedactedTouchSummary`:

```json
{
  "touch_id": "uuid|null",
  "campaign_id": "uuid|null",
  "platform": "android|ios|web|unknown",
  "source": "signed_route|app_link|universal_link|play_install_referrer|manual_app_open|unknown",
  "attribution_confidence": "direct_link|play_install_referrer|session_only|unsupported|rejected",
  "rejection_code": "string|null",
  "created_at": "iso8601"
}
```

#### Endpoint Schemas

| Endpoint | Owner | Request schema | Response schema | Errors and privacy |
|---|---|---|---|---|
| `GET /s/{signedCampaignCode}` | Growth/platform API owns verification; public web owns rendering | Path `signedCampaignCode`; optional query `platform_hint=android|ios|web|unknown`, `source=qr|poster|receipt|unknown`. Other query fields are ignored for attribution. | HTML/view model `{ campaign_public_state, app_link_url|null, store_redirect_url|null, install_referrer_payload|null, touch_id, attribution_expires_at, error_state|null }`. | Verifies token before tenant lookup; records `merchant_qr.scan_recorded.v1` or `merchant_qr.scan_rejected.v1`; never returns tenant-private data, raw merchant analytics, or customer identity. |
| `POST /v1/operator/qr-campaigns` | Growth/platform API | `{ "store_id": "uuid", "campaign_name": "1..80 chars", "placement_label": "0..40 chars|null", "starts_at": "iso8601", "expires_at": "iso8601", "initial_status": "draft|active" }` | `{ "campaign": CampaignSummary, "printable_qr": PrintableQr }` | Requires tenant/store ownership, eligible active store, non-suspended merchant, finite expiry, printable-template approval. |
| `GET /v1/operator/qr-campaigns` | Growth/platform API | Query `{ "status": "csv statuses|null", "store_id": "uuid|null", "cursor": "string|null", "limit": 1..100 }` | `{ "campaigns": [CampaignSummary], "next_cursor": "string|null" }` | Tenant RLS; no customer ids, touch ids, order ids, or raw attribution rows. |
| `GET /v1/operator/qr-campaigns/{id}` | Growth/platform API | Path `id`; query `{ "include_printable": true|false }` | `{ "campaign": CampaignSummary, "printable_qr": PrintableQr|null, "latest_audit_summary": { "last_action": "string", "last_reason_code": "string|null" } }` | Tenant RLS; printable URL returned only to authorized operators while campaign is not revoked. |
| `POST /v1/operator/qr-campaigns/{id}/pause` | Growth/platform API | `{ "expected_version": 1, "reason_code": "operator_pause|outdated_print|store_issue|other", "reason_note": "0..240 chars|null" }` | `{ "campaign": CampaignSummary }` | Emits audit; forbidden for suspended/revoked/archived campaigns. |
| `POST /v1/operator/qr-campaigns/{id}/resume` | Growth/platform API | `{ "expected_version": 1, "reason_code": "operator_resume|print_replaced|other", "reason_note": "0..240 chars|null" }` | `{ "campaign": CampaignSummary }` | Rechecks expiry, store/merchant status, feature flags, printable-template approval, and admin suspension. |
| `GET /v1/operator/qr-campaigns/{id}/analytics` | Growth analytics | Query `{ "grain": "hour|day|campaign_lifetime", "from": "iso8601", "to": "iso8601", "metric_names": ["string"]|null }` | `{ "campaign_id": "uuid", "freshness_calculated_at": "iso8601", "privacy_status": "displayable|threshold_suppressed", "metrics": [CampaignMetricRow], "suppressed_reason": "threshold_not_met|retention_unapproved|null" }` | Merchant-visible rows are aggregate-only, thresholded, and blocked until privacy threshold/retention artifacts are approved. |
| `POST /v1/customer/attribution/qr-touch` | Growth/platform API and customer app | `{ "signed_campaign_code": "string|null", "touch_id": "uuid|null", "platform": "android|ios|web|unknown", "source": "app_link|universal_link|play_install_referrer|manual_app_open|unknown", "anonymous_scan_id": "string|null", "install_referrer": { "referrer_url_hash": "string", "click_timestamp": "iso8601", "install_begin_timestamp": "iso8601" }|null, "app_instance_nonce": "string", "client_observed_at": "iso8601" }` | `{ "touch_id": "uuid", "attribution_confidence": "direct_link|play_install_referrer|session_only|unsupported|rejected", "attribution_expires_at": "iso8601", "suggestion": SuggestionState|null }` | Auth required before customer binding; rejects expired/reforged/referrer conflicts; no raw referrer URL, advertising id, IP, or device id stored. |
| `GET /v1/customer/store-preference-suggestions/{id}` | Customer app/API | Path `id` | `{ "suggestion": SuggestionState, "store_public_summary": { "store_id": "uuid", "display_name": "string", "availability_status": "active|suspended|unavailable" }, "current_selection": { "store_id": "uuid|null", "selection_version": 1 }, "copy_version": "string" }` | Customer object scope only; serviceability and store status are refetched server-side. |
| `POST /v1/customer/store-preference-suggestions/{id}/confirm` | Customer app/API plus canonical store-selection owner | `{ "confirmation_copy_version": "string", "expected_selection_version": 1, "client_observed_at": "iso8601" }` | `PreferenceMutationResult` | Requires explicit tap; calls canonical store-selection mutation; rejects stale version, unavailable store, suspended merchant, expired attribution, or missing auth. |
| `POST /v1/customer/store-preference-suggestions/{id}/skip` | Customer app/API | `{ "reason_code": "not_now|not_my_store|not_serviceable|changed_mind|other", "client_observed_at": "iso8601" }` | `PreferenceMutationResult` with `decision=skipped`, `store_selection_result=unchanged` | Does not mutate preferred store; records audit and metric only. |
| `POST /v1/customer/store-preference-suggestions/{id}/choose-another` | Customer app/API | `{ "reason_code": "prefer_existing|search_other|not_serviceable|other", "client_observed_at": "iso8601" }` | `{ "decision": "choose_another", "handoff_route": "/store-selection", "store_selection_result": "unchanged", "cart_revalidation_required": false }` | Does not mutate preferred store; canonical store-selection UI owns any later change. |
| `POST /v1/customer/store-preference-suggestions/{id}/undo` | Customer app/API plus canonical store-selection owner | `{ "confirmation_id": "uuid", "expected_selection_version": 1, "client_observed_at": "iso8601" }` | `PreferenceMutationResult` with `decision=undo` | Requires original QR confirmation, undo window, compatible previous store, and canonical mutation success. |
| `GET /v1/admin/qr-campaigns` | Admin dashboard/API | Query `{ "state": "all|active|suspended|abuse_queue|launch_blocked", "tenant_id": "uuid|null", "cursor": "string|null", "limit": 1..100 }` | `{ "campaigns": [AdminCampaignSummary], "abuse_queue_counts": { "queued": 0, "triaged": 0, "escalated_security": 0 }, "launch_blockers": ["string"] }` | Platform-only; customer fields are redacted/hashes. |
| `POST /v1/admin/qr-campaigns/{id}/suspend` | Admin moderation | `{ "expected_version": 1, "reason_code": "abuse|privacy|merchant_suspended|fake_qr|legal|other", "case_id": "uuid", "reason_note": "1..500 chars" }` | `{ "campaign": CampaignSummary, "case_state": "suspended" }` | Requires case, reason, audit, and strong staff proof; blocks future touches/suggestions immediately. |
| `POST /v1/admin/qr-campaigns/{id}/revoke` | Admin moderation | `{ "expected_version": 1, "reason_code": "key_compromise|printed_qr_invalid|abuse|merchant_request|other", "case_id": "uuid", "reason_note": "1..500 chars" }` | `{ "campaign": CampaignSummary, "revoked_at": "iso8601" }` | Revokes future verification and attribution; preserves all audit and explicit customer preferences. |
| `GET /v1/admin/qr-campaigns/{id}/debug` | Admin/support tooling | Query `{ "case_id": "uuid", "include_redacted_touches": true|false, "include_rollup_status": true|false }` | `{ "campaign": AdminCampaignSummary, "recent_audit": [CampaignAuditLogSafe], "recent_touches": [RedactedTouchSummary], "rollup_status": { "last_success_at": "iso8601|null", "lag_minutes": 0, "last_error_code": "string|null" } }` | Requires scoped case; raw customer identity remains hidden unless a separate policy explicitly permits it for the case. |
| `POST /v1/admin/qr-campaigns/{id}/abuse-cases/{caseId}/transition` | Admin moderation | `{ "expected_case_state": "string", "next_state": "triaged|watching|merchant_action_required|suspended|revoked|closed_false_positive|closed_remediated|escalated_security", "admin_action": "none|warn_operator|pause_campaign|suspend_campaign|revoke_campaign|suspend_tenant|escalate_security", "reason_note": "1..500 chars" }` | `{ "case_id": "uuid", "state": "string", "campaign": CampaignSummary|null, "audit_id": "uuid" }` | Requires moderation owner/SLA configuration; emits audit; campaign-changing actions are transactional with case transition. |

`CampaignMetricRow`, `AdminCampaignSummary`, `CampaignAuditLogSafe`, and `RedactedTouchSummary` must contain ids, statuses, counts, reason codes, timestamps, and hashes only. They must not include phone number, email, address, raw IP, raw user agent, order id, payment id, advertising id, or customer name.

## Permissions

| Action | Capability | Allowed actors | Step-up | Notes |
|---|---|---|---|---|
| Create campaign | `merchant_qr.campaign.write` | Tenant owner, delegated operator | V2-026 registry row/action key required when policy, route metadata, or production campaign creation marks it protected | Tenant/store ownership, target binding, tenant binding, generated Go/language-neutral handler artifacts, required TypeScript client constants, V2-004 route metadata, shared guard, denial/audit coverage, and route-diff coverage required. |
| Read own campaign | `merchant_qr.campaign.read` | Tenant owner, delegated operator | No | Aggregate only. |
| Pause/resume campaign | `merchant_qr.campaign.write` | Tenant owner, delegated operator | V2-026 registry row/action key required when protected | Resume checks expiry and suspension; pause/resume target campaign, tenant, and generated Go/language-neutral action artifacts must match registry metadata; UI/web/Expo surfaces use the matching generated TypeScript client constants. |
| Read analytics | `merchant_qr.analytics.read` | Tenant owner, delegated operator | No | Thresholded aggregate data only. |
| Confirm own suggestion | `customer.store_selection.write` or owning equivalent | Customer | V2-026 registry row/action key required when destination/preference mutation is protected | Own suggestion only; explicit buyer confirmation still required and QR attribution is not proof of consent. |
| Skip own suggestion | `customer.store_selection.write` or owning equivalent | Customer | No | Own suggestion only; no preference mutation. |
| Choose another store from suggestion | `customer.store_selection.write` or owning equivalent | Customer | No | Own suggestion only; records decision and hands off to canonical store-selection UI. |
| Undo QR-confirmed preference | `customer.store_selection.write` or owning equivalent | Customer | V2-026 registry row/action key required when destination/preference mutation is protected | Uses canonical store-selection mutation; no preference mutation outside that contract. |
| Suspend/revoke any campaign | `merchant_qr.admin.moderate` | Platform member | V2-026 staff strong proof through registry row/action key; two-person for bulk/key-compromise revoke where policy requires | Reason, case, target binding, tenant binding, shared guard, and audit required. |
| View platform QR health | `merchant_qr.admin.read` | Platform member | No | Aggregate and governance metadata only. |
| Support-safe QR debug lookup | `merchant_qr.support.debug` | Platform support/admin with scoped case | V2-026 registry row/action key required when customer-linked, cross-tenant, or case-scoped detail is protected | Redacted by default; raw customer identity hidden unless separately permitted. |
| Transition abuse case | `merchant_qr.admin.moderate` | Platform member | V2-026 registry row/action key required for any campaign-changing action | Case state, owner, SLA, reason, tenant binding, shared guard, and audit required. |
| Administrative override | `merchant_qr.admin.override` | Platform member with approved case/artifact | V2-026 registry row/action key and two-person approval where policy requires | Cannot bypass consent, no-silent-preference-mutation, raw-identity redaction, production gates, or V2-026 guard enforcement. |

## Feature Flags

| Flag | Default | Owner | Effect |
|---|---|---|---|
| `merchant_qr_campaigns.enabled` | false | Growth/platform | Enables campaign creation/list/read APIs. |
| `merchant_qr_attribution.enabled` | false | Growth/platform | Enables touch recording and suggestion creation. |
| `customer_app.preferred_store_suggestion.enabled` | false | Customer app owner | Enables suggestion route and confirmation UI. |
| `merchant_qr_android_install_referrer.enabled` | false | Mobile owner | Enables Android Play Install Referrer binding after platform tests. |
| `merchant_qr_ios_universal_links.enabled` | false | Mobile owner | Enables iOS Universal Link campaign open after AASA/native config evidence. |
| `operator_qr_campaign_dashboard.enabled` | false | Operator dashboard owner | Enables operator route. |
| `merchant_qr_aggregate_analytics.enabled` | false | Growth/privacy | Enables merchant-visible aggregate campaign analytics after privacy threshold and retention approval. |
| `admin_qr_campaigns.enabled` | false | Admin dashboard owner | Enables admin governance route. |
| `admin_qr_campaign_debug.enabled` | false | Support/admin | Enables redacted support debug lookup for scoped cases. |
| `merchant_qr_abuse_automation.enabled` | false | Security/SRE | Enables automated abuse scoring and moderation queue creation. |
| `merchant_qr_emergency_disable` | false | SRE/security | Blocks new touches, suggestions, and campaign creation while preserving reads/audit. |

No flag may disable consent, auth, RLS, object ownership, campaign signature validation, expiry checks, audit, privacy thresholds, serviceability checks, or checkout revalidation.

## Signed Campaign URL Contract

Campaign QR URLs are unguessable, signed, finite, and revocable. The public URL format is:

`https://{approved_campaign_domain}/s/zq1.{key_id}.{campaign_public_id}.{starts_epoch}.{expires_epoch}.{nonce128}.{signature}`

Rules:

- `campaign_public_id` and `nonce128` are cryptographically random base64url values with at least 128 bits of entropy each.
- `signature = base64url(HMAC-SHA256(signing_key[key_id], canonical_payload))`.
- `canonical_payload = "zq1\n" + key_id + "\n" + campaign_public_id + "\n" + starts_epoch + "\n" + expires_epoch + "\n" + nonce128`.
- The server stores `campaign_code_hash = sha256(full_code)` and never uses campaign ids, tenant ids, store ids, phone numbers, or merchant names inside the public token.
- Verification is constant-time and happens before tenant-private campaign data is loaded.
- `starts_epoch` and `expires_epoch` are advisory token bounds; server campaign status, tenant status, store status, revocation, suspension, and feature flags remain authoritative.
- Static QR scans are expected to repeat. A repeated valid campaign code is not itself a replay attack while the campaign is active.
- Replay detection applies to one-time `touch_binding_token`, install-referrer binding, idempotency keys, revoked code hashes, and suspicious duplicate bursts. Duplicate/replayed binding attempts emit `merchant_qr.scan_rejected.v1` with `rejection_code=merchant_qr_campaign_replay_detected`.
- Key rotation creates new campaigns/printable assets with the active `key_id`; previous keys verify existing unexpired campaigns until their planned retirement unless a key-compromise revoke list disables them.
- Revoking a campaign adds `campaign_code_hash` to the deny list immediately and emits `merchant_qr.campaign_revoked.v1`. Future scans fail closed and no suggestion is created.

## Deferred Attribution And Anonymous-To-Auth Binding

Deferred attribution is allowed only for the platform paths named in this spec and never proves customer consent.

State machine:

| State | Entered by | Exit condition | Failure behavior |
|---|---|---|---|
| `public_touch_recorded` | Valid `/s/{signedCampaignCode}` scan or landing view. | App link open, store redirect, or expiry. | Invalid/expired/suspended campaigns create rejected touch only. |
| `binding_token_issued` | Public route creates a short-lived `touch_binding_token` tied to `campaign_code_hash`, `anonymous_scan_id`, and expiry. | App/customer API submits token or Play Install Referrer payload. | Token expires after 24 hours or campaign expiry, whichever is earlier. |
| `app_context_received` | Installed app, Universal Link, App Link, or Android first open sends attribution context. | Authenticated customer session is present and object checks pass. | Without auth, return auth-required state and do not create customer suggestion. |
| `authenticated_pending_suggestion` | Server binds safe touch to customer and creates/returns pending suggestion. | Buyer confirms, skips, chooses another, or suggestion expires. | If customer or campaign conflicts exist, return explicit prompt or reject with stable code. |
| `binding_rejected` | Invalid signature, expired token, mismatched campaign hash, unsupported platform, bot score, duplicate one-time token, or suspended merchant. | Terminal. | Record rejected touch/audit; no suggestion and no merchant customer identity exposure. |

Binding rules:

- Android Play Install Referrer may bind only when the app receives a referrer through the approved native integration, the campaign is still active, the referrer timestamps are within the attribution window, and the authenticated customer explicitly opens the app.
- iOS has no deterministic deferred attribution in this spec. If the app was not installed at scan time, the buyer must re-open the Universal Link or scan again. This session-only/re-open/re-scan behavior is the default implementation and is sufficient for disabled-by-default buildability.
- Anonymous scan ids, app instance nonces, and binding tokens are not stable device identifiers and cannot be reused across campaigns.
- If multiple valid pending QR touches exist for the same customer, the newest direct app/universal link wins for suggestion display; lower-confidence touches are marked `superseded` and remain aggregate-only.
- If the authenticated customer already has a preferred store, confirmation copy must say the QR suggestion will replace it; no replacement happens until confirm succeeds through canonical store-selection.
- If the account is merged, deleted, suspended, or fails session/device policy, binding fails closed and emits a rejected touch or support-safe audit event.

## Events

Events must be registered through V2-051 before production enablement. V2-064 owns QR campaign, touch, suggestion, metric, and abuse events. The canonical store-selection owner owns `customer.preferred_store_changed.v1`; V2-064 consumes it to reconcile QR confirmations and analytics.

Common envelope for every event:

```json
{
  "event_id": "uuid",
  "event_name": "string",
  "schema_version": "v1",
  "occurred_at": "iso8601",
  "producer": "merchant_qr_api|public_campaign_route|customer_app_api|store_selection_service|order_attribution_job|rollup_job|admin_moderation_api|abuse_scoring_job|expiry_job",
  "tenant_id": "uuid|null",
  "store_id": "uuid|null",
  "campaign_id": "uuid|null",
  "request_id": "string|null",
  "actor_type": "operator|customer|admin|system|anonymous_public",
  "actor_id_hash": "string|null",
  "data": {}
}
```

Payload privacy rules:

- `customer_id` is allowed only in internal service events where the consumer is the canonical customer/store-selection service or customer-owned app API. Merchant dashboards and merchant-visible analytics receive hashes, counts, and aggregates only.
- Raw phone, email, address, payment id, order id, raw IP, raw user agent, advertising id, and raw referrer URL are prohibited.
- Event publication uses the outbox. If event enqueue fails for a state-changing mutation, the mutation fails closed unless the owning V2-051 outbox policy explicitly marks the event as retryable after commit.

| Event | Producer | Consumers | `data` schema | Error behavior and privacy |
|---|---|---|---|---|
| `merchant_qr.campaign_created.v1` | `merchant_qr_api` | Operator dashboard, admin dashboard, audit, rollup seed | `{ "campaign_id", "store_id", "status", "starts_at", "expires_at", "signed_url_version", "template_version", "version" }` | Mutation fails if audit/outbox enqueue fails. |
| `merchant_qr.campaign_paused.v1` | `merchant_qr_api` | Operator dashboard, admin dashboard, audit | `{ "campaign_id", "previous_status", "status", "reason_code", "version" }` | No customer fields. |
| `merchant_qr.campaign_resumed.v1` | `merchant_qr_api` | Operator dashboard, admin dashboard, audit | `{ "campaign_id", "previous_status", "status", "reason_code", "version" }` | Resume blocked if store/tenant/campaign is ineligible. |
| `merchant_qr.campaign_suspended.v1` | `admin_moderation_api` | Operator dashboard, admin dashboard, public route cache, audit | `{ "campaign_id", "case_id", "reason_code", "previous_status", "status", "version" }` | Future touches/suggestions fail closed immediately. |
| `merchant_qr.campaign_revoked.v1` | `admin_moderation_api` | Public route cache, operator dashboard, admin dashboard, audit | `{ "campaign_id", "case_id", "reason_code", "campaign_code_hash", "revoked_at", "version" }` | Preserves prior explicit customer preference; future scans rejected. |
| `merchant_qr.scan_recorded.v1` | `public_campaign_route` | Rollup job, abuse scoring, audit | `{ "touch_id", "campaign_id", "anonymous_scan_id_hash", "platform", "source", "dedupe_key_hash", "attribution_expires_at" }` | Repeated legitimate scans are allowed; duplicate keys are marked in rollups. |
| `merchant_qr.scan_rejected.v1` | `public_campaign_route` or `customer_app_api` | Abuse scoring, admin debug, audit, rollup job | `{ "touch_id|null", "campaign_id|null", "campaign_code_hash|null", "platform", "source", "rejection_code", "signature_validation_result", "dedupe_key_hash|null" }` | Invalid-signature scans use `rejection_code=merchant_qr_campaign_signature_invalid`; no tenant lookup is required before safe audit. |
| `merchant_qr.landing_page_viewed.v1` | `public_campaign_route` | Rollup job, abuse scoring | `{ "touch_id", "campaign_id", "anonymous_scan_id_hash", "platform", "source", "landing_result" }` | Aggregate-only. |
| `merchant_qr.app_link_opened.v1` | `customer_app_api` | Rollup job, customer app analytics, abuse scoring | `{ "touch_id", "campaign_id", "platform", "source", "app_version", "route_allowed": true }` | No protected suggestion state in event. |
| `merchant_qr.store_redirected.v1` | `public_campaign_route` | Rollup job, abuse scoring | `{ "touch_id", "campaign_id", "platform", "storefront": "google_play|app_store|web", "referrer_payload_hash|null" }` | Raw referrer payload prohibited. |
| `merchant_qr.install_referrer_received.v1` | `customer_app_api` | Rollup job, abuse scoring, admin debug | `{ "touch_id", "campaign_id", "platform": "android", "referrer_url_hash", "click_timestamp", "install_begin_timestamp", "validation_result" }` | Android only; invalid/mismatched referrer emits rejected scan. |
| `merchant_qr.first_open_attributed.v1` | `customer_app_api` | Rollup job, customer app analytics | `{ "touch_id", "campaign_id", "customer_id_hash", "attribution_confidence", "binding_state" }` | Internal customer hash only; merchant receives aggregate counts. |
| `customer.store_preference_suggestion_created.v1` | `customer_app_api` | Customer app, rollup job, audit | `{ "suggestion_id", "campaign_id", "store_id", "customer_id_hash", "status", "expires_at", "created_from_touch_id" }` | Requires auth; no merchant-visible customer row. |
| `customer.store_preference_suggestion_viewed.v1` | `customer_app_api` | Customer app analytics, rollup job | `{ "suggestion_id", "campaign_id", "store_id", "customer_id_hash", "status", "copy_version" }` | Customer-owned app event; aggregate for merchant. |
| `customer.store_preference_suggestion_confirmed.v1` | `customer_app_api` | Store-selection owner, rollup job, audit | `{ "suggestion_id", "confirmation_id", "campaign_id", "store_id", "customer_id_hash", "expected_selection_version", "copy_version" }` | Emitted only after explicit confirm tap and canonical mutation request. |
| `customer.store_preference_suggestion_skipped.v1` | `customer_app_api` | Rollup job, audit | `{ "suggestion_id", "confirmation_id", "campaign_id", "store_id", "customer_id_hash", "reason_code" }` | Does not mutate preference. |
| `customer.store_preference_suggestion_choose_another.v1` | `customer_app_api` | Rollup job, audit, customer app | `{ "suggestion_id", "confirmation_id", "campaign_id", "store_id", "customer_id_hash", "reason_code", "handoff_route" }` | Does not mutate preference. |
| `customer.store_preference_suggestion_undone.v1` | `customer_app_api` | Store-selection owner, rollup job, audit | `{ "suggestion_id", "confirmation_id", "undo_of_confirmation_id", "campaign_id", "store_id", "customer_id_hash", "selection_before_version", "selection_after_version|null", "result" }` | Uses canonical store-selection mutation; failure emits audit with blocked reason. |
| `customer.store_preference_suggestion_expired.v1` | `expiry_job` | Customer app, rollup job, audit | `{ "suggestion_id", "campaign_id", "store_id", "status", "expired_at" }` | No preference mutation. |
| `customer.preferred_store_changed.v1` | `store_selection_service` | Customer app, checkout/cart revalidation, V2-064 reconciliation, audit | `{ "store_selection_mutation_id", "customer_id_hash", "previous_store_id|null", "current_store_id|null", "selection_version", "mutation_reason", "source_suggestion_id|null", "source_campaign_id|null", "cart_revalidation_required" }` | Canonical event for actual preference change; V2-064 must not forge or replace it. |
| `merchant_qr.first_order_attributed.v1` | `order_attribution_job` | Rollup job, admin dashboard | `{ "campaign_id", "store_id", "order_id_hash", "customer_id_hash", "confirmation_id", "attribution_confidence", "order_created_at" }` | Order id/customer hash never merchant-visible; merchant sees aggregate counts. |
| `merchant_qr.repeat_order_attributed.v1` | `order_attribution_job` | Rollup job, admin dashboard | `{ "campaign_id", "store_id", "order_id_hash", "customer_id_hash", "confirmation_id", "attribution_confidence", "order_created_at" }` | Aggregate-only for merchant. |
| `merchant_qr.attribution_expired.v1` | `expiry_job` | Rollup job, admin debug, audit | `{ "touch_id|null", "suggestion_id|null", "campaign_id", "expiry_type": "touch|suggestion|order_window|repeat_window", "expired_at" }` | Expiry cannot set preference. |
| `merchant_qr.metric_rollup_completed.v1` | `rollup_job` | Operator dashboard, admin dashboard, monitoring | `{ "campaign_id", "grain", "window_start", "window_end", "metric_names", "freshness_calculated_at", "privacy_status" }` | Dashboard reads must use this freshness state. |
| `merchant_qr.abuse_case_created.v1` | `abuse_scoring_job` | Admin moderation, security/SRE, audit | `{ "case_id", "campaign_id", "risk_reason", "risk_score", "state", "sla_due_at" }` | Requires configured owner/SLA before production. |
| `merchant_qr.abuse_case_transitioned.v1` | `admin_moderation_api` | Admin moderation, operator dashboard where applicable, audit | `{ "case_id", "campaign_id", "previous_state", "state", "admin_action", "reason_code", "audit_id" }` | Campaign-changing actions are audited and permission-gated. |

## Analytics

### Merchant Dashboard Metrics

Merchant-visible analytics must be aggregate and thresholded. If the approved threshold is not configured or not met, show "Not enough data yet" instead of a row that could identify a customer. The dashboard must read from `campaign_metric`; it must not query raw touches, customer-linked suggestions, confirmations, or order attribution rows directly.

Required funnel:

1. scans
2. landing page opens
3. app link opens
4. store redirects
5. attributed installs where platform supports it
6. first opens with campaign
7. suggestion prompts viewed
8. preference confirmations
9. preference skips
10. first orders after QR
11. repeat orders after QR

Required metric definitions:

| Metric | Formula | Unit | Source events | Merchant visibility |
|---|---|---|---|---|
| `merchant_qr_scan_total` | Count accepted `merchant_qr.scan_recorded.v1` events after duplicate filtering. | count | `merchant_qr.scan_recorded.v1` | Displayable only after threshold. |
| `merchant_qr_unique_scan_total` | Count distinct privacy-safe `anonymous_scan_id_hash` values for accepted scans in the window. | count | `merchant_qr.scan_recorded.v1` | Displayable only after threshold; if uniqueness is not privacy-approved, suppress. |
| `merchant_qr_fraud_filtered_scan_total` | Count scan attempts excluded from valid scan metrics because of bot score, duplicate burst, replayed binding token, invalid signature, suspended merchant, or rate limit. | count | `merchant_qr.scan_rejected.v1`, abuse scoring output | Display aggregate count only after threshold; never show raw attempts. |
| `merchant_qr_landing_page_view_total` | Count landing views for valid active campaigns. | count | `merchant_qr.landing_page_viewed.v1` | Displayable only after threshold. |
| `merchant_qr_app_link_open_total` | Count verified app/universal link opens accepted by customer app API. | count | `merchant_qr.app_link_opened.v1` | Displayable only after threshold. |
| `merchant_qr_store_redirect_total` | Count public route redirects to Play Store, App Store, or safe web fallback. | count | `merchant_qr.store_redirected.v1` | Displayable only after threshold. |
| `merchant_qr_install_referrer_total` | Count valid Android Play Install Referrer payloads accepted. | count | `merchant_qr.install_referrer_received.v1` | Android only; suppress if below threshold. |
| `merchant_qr_first_open_attributed_total` | Count first opens that bind to a valid QR touch. | count | `merchant_qr.first_open_attributed.v1` | Displayable only after threshold. |
| `store_preference_suggestion_total` | Count created QR suggestions. | count | `customer.store_preference_suggestion_created.v1` | Displayable only after threshold. |
| `store_preference_confirmation_total` | Count explicit QR confirmations whose canonical store-selection mutation returned changed or unchanged success. | count | `customer.store_preference_suggestion_confirmed.v1`, `customer.preferred_store_changed.v1` | Displayable only after threshold. |
| `store_preference_skip_total` | Count explicit skips. | count | `customer.store_preference_suggestion_skipped.v1` | Displayable only after threshold. |
| `store_preference_choose_another_total` | Count choose-another decisions from QR suggestion UI. | count | `customer.store_preference_suggestion_choose_another.v1` | Displayable only after threshold. |
| `store_preference_undo_total` | Count successful undo actions for QR-confirmed preferences. | count | `customer.store_preference_suggestion_undone.v1`, `customer.preferred_store_changed.v1` | Displayable only after threshold; admin-only if threshold not met. |
| `merchant_qr_first_order_attributed_total` | Count first orders inside the first-order attribution window after confirmation. | count | `merchant_qr.first_order_attributed.v1` | Displayable only after threshold; no order ids. |
| `merchant_qr_repeat_order_attributed_total` | Count repeat orders inside the repeat-order attribution window after confirmation. | count | `merchant_qr.repeat_order_attributed.v1` | Displayable only after threshold; no order ids. |
| `merchant_qr_scan_to_install_conversion_rate` | `merchant_qr_first_open_attributed_total / merchant_qr_unique_scan_total`, null when denominator is zero or suppressed. | ratio | Rollup metrics | Displayable only when numerator and denominator meet threshold. |
| `merchant_qr_scan_to_preference_conversion_rate` | `store_preference_confirmation_total / merchant_qr_unique_scan_total`, null when denominator is zero or suppressed. | ratio | Rollup metrics | Displayable only when numerator and denominator meet threshold. |
| `merchant_qr_preference_to_order_conversion_rate` | `merchant_qr_first_order_attributed_total / store_preference_confirmation_total`, null when denominator is zero or suppressed. | ratio | Rollup metrics | Displayable only when numerator and denominator meet threshold. |
| `merchant_qr_attribution_confidence_mix` | Percentage of attributed touches grouped by `direct_link`, `play_install_referrer`, `session_only`, `unsupported`, and `rejected`. | percentage | Touch/suggestion/order events | Display grouped percentages only when each displayed bucket meets threshold; otherwise combine into `other_or_suppressed`. |
| `merchant_qr_rejected_touch_total` | Count rejected touches by safe `rejection_code` category. | count | `merchant_qr.scan_rejected.v1` | Aggregate categories only; suppress rare categories. |
| `merchant_qr_analytics_threshold_suppressed_total` | Count metric rows hidden due to threshold or missing privacy approval. | count | Rollup job | Admin-only unless privacy approves merchant display. |

`CampaignMetricRow` schema:

```json
{
  "metric_name": "string",
  "grain": "hour|day|campaign_lifetime",
  "window_start": "iso8601",
  "window_end": "iso8601",
  "value": 0,
  "unit": "count|ratio|percentage",
  "privacy_status": "displayable|threshold_suppressed|admin_only",
  "suppressed_reason": "threshold_not_met|retention_unapproved|metric_not_privacy_approved|null",
  "freshness_calculated_at": "iso8601",
  "source_event_names": ["string"]
}
```

Dashboard definitions:

- Operator campaign list panel: `campaign_name`, `status`, `expires_at`, `merchant_qr_unique_scan_total`, `store_preference_confirmation_total`, `merchant_qr_first_order_attributed_total`, `privacy_status`.
- Operator campaign detail funnel: ordered funnel counts, conversion rates, confidence mix, rejected-touch aggregate category, and freshness timestamp.
- Admin control room: all operator metrics plus invalid-signature rate, scan-spike flags, rollup lag, threshold suppression count, abuse case state, app-link/referrer gate state, and blocked-decision gate state.
- Support debug view: redacted touch/suggestion/audit timeline by case id, not a merchant dashboard.

### Attribution Windows

Defaults:

- Scan/session touch expiry: 24 hours.
- Pending suggestion expiry: 7 days or campaign expiry, whichever is earlier.
- First-order attribution window after confirmation: 14 days.
- Repeat-order attribution window after confirmation: 30 days.

Tenant-specific changes require admin approval and privacy review.

### Privacy Threshold And Retention Gate

Production merchant analytics are blocked unless a privacy-approved artifact defines:

- aggregation threshold and whether it is based on unique customers, unique scans, or another approved privacy unit
- suppression behavior for rare rejection reasons and confidence buckets
- retention class for raw touches, customer-linked suggestions, confirmations, audit logs, and aggregate rollups
- customer export/erasure mappings for suggestion, confirmation, and attribution records
- whether `merchant_qr_unique_scan_total` is displayable or admin-only

Until that artifact exists, `merchant_qr_aggregate_analytics.enabled` must remain false in production, and operator dashboards must show launch-blocked or "Not enough data yet" states rather than partial metrics.

BLOCKED DECISION: Merchant Analytics Privacy Threshold And Retention

- Owner: Privacy/growth with V2-052 retention owner.
- Required decision: exact aggregation threshold, retention periods/classes, export/erasure mappings, rare-bucket suppression, and whether privacy-safe unique scan metrics are merchant-displayable.
- Engineering gate: production merchant analytics, operator dashboard metric display, data export mapping, and retention jobs remain disabled until the approved artifact is linked and tested.
- Decision batch 07 note, 2026-06-15: not resolved. Official privacy sources support the gate but do not supply Zapna's internal V2-052 retention classes or approval artifact. The India Digital Personal Data Protection Act, 2023 requires erasure when the specified purpose is no longer served or consent is withdrawn unless retention is legally required, and gives data principals access and erasure rights. The European Data Protection Board states that pseudonymised data remains personal data and anonymised data requires that the individual is not identifiable by means reasonably likely to be used.
- Exact missing human decision/evidence: Privacy/growth with the V2-052 retention owner must provide an approved artifact id or link that names the aggregation privacy unit and minimum threshold, the metric displayability matrix, raw-touch TTL, customer-linked suggestion/confirmation retention classes, aggregate-rollup retention class, audit/legal-hold retention class, export fields, erasure behavior, rare-bucket suppression rules, and test evidence for threshold edge cases.
- Interim implementation rule: engineering may implement disabled-by-default schemas, rollup jobs, and tests with non-production fixtures, but merchant-visible metrics must remain suppressed whenever any artifact field is absent, unapproved, expired, or inconsistent with V2-052.
- Non-closing repo-default: missing approval defaults to disabled merchant analytics, disabled operator metric display, disabled export mapping, and disabled retention jobs. Merchant-facing metrics derived from customer-linked records, unique scans, rare buckets, fraud filters, scan-inflation signals, or abuse cases must be `threshold_suppressed` or admin-only until the approved privacy artifact supplies the displayability matrix.
- Non-closing repo-default: do not introduce placeholder V2-052 retention classes, TTLs, export fields, or erasure behavior. Any unmapped QR record class is labeled `blocked_pending_v2_052_mapping` until the Privacy/growth and V2-052 retention owner artifact supplies exact values.

## Security, Privacy, And Abuse Controls

- Signed campaign codes use HMAC or equivalent server-side signing with key versioning.
- Campaign code verification happens before any tenant/private data is loaded.
- Public route returns non-sensitive campaign landing data only.
- Touch records use anonymous scan ids and privacy-safe hashes, not raw device ids.
- Raw IP, full user agent, raw referrer payloads, phone numbers, emails, addresses, payment identifiers, and device advertising ids are not stored in campaign analytics tables.
- Rate limit by campaign, IP prefix hash, user-agent family, and anomaly score.
- Duplicate scan filtering uses privacy-safe dedupe keys.
- Campaign, merchant, store, or tenant suspension blocks new touches and suggestions immediately.
- Expired campaign codes fail closed.
- Admin revoke invalidates future touches and suggestions but preserves audit.
- Protected QR routes fail closed when V2-026 registry lookup, target binding, tenant binding, shared guard consume, audit write, generated Go/language-neutral handler artifact, required TypeScript client constant, or V2-004 route metadata is missing or unavailable.
- oasdiff and Spectral route-drift gates must block new or changed protected QR routes that do not carry matching `auth_step_up_action` registry coverage and V2-004 route metadata.
- Merchant cannot download customer-level scan logs.
- QR printable assets must include enough visual context that they are not confused with payment QR, GST QR, or invoice QR.
- Abuse review must include fake QR replacement risk, competitor tampering, scan inflation, bot traffic, merchant self-scans, and out-of-service-area advertising.

### Printable QR Asset Controls

- Printable templates must show Zapna branding, merchant/store display name, campaign expiry, "Opens Zapna store suggestion", and "Not a payment QR / not GST / not invoice" copy.
- Templates must be versioned and approved before production campaign creation.
- Operator-provided placement labels are rendered only from safe allowlisted values or reviewed text; no customer data or payment copy is allowed.
- A revoked, suspended, or expired campaign must make the operator dashboard show "replace/remove printed QR" instructions and must prevent QR asset re-download.
- Admin debug must show `template_version`, `review_status`, and latest print/download actor hash for investigations.

### Fraud Filtering And Abuse Policy

Fraud filtering produces a deterministic `risk_score` from 0-100 and a stable `risk_reason`. The policy is disabled for production creation until security/SRE approves the config values, but implementation and tests must support these gates:

| Signal | Required detection | Enforcement |
|---|---|---|
| Invalid signature spike | Rate of `merchant_qr_campaign_signature_invalid` above configured threshold for a campaign/domain window. | Emit rejected touches, create abuse case, and alert admin. |
| Scan burst | Accepted plus rejected scans exceed configured per-campaign/IP-prefix/user-agent-family threshold. | Rate-limit public route; create or update abuse case. |
| Duplicate/replayed binding | Same one-time binding token, install-referrer hash, or idempotency key reused outside allowed retry semantics. | Reject with `merchant_qr_campaign_replay_detected`; no suggestion. |
| Bot-like traffic | High-frequency scans with low app-open/suggestion-view ratio or known automation user-agent family. | Mark fraud-filtered; suppress merchant metric detail; queue review. |
| Merchant self-scan inflation | Repeated scans from operator/admin sessions or merchant network hints where available without customer app progression. | Exclude from conversion metrics; queue review when threshold crossed. |
| Suspended merchant/store/tenant | Any scan, app open, or referrer binding for suspended entity. | Fail closed; no suggestion; create admin-visible audit. |
| Fake QR replacement report | Support/admin case links report to campaign. | Queue moderation; allow suspend/revoke. |
| Out-of-service-area advertising | High rate of suggestion unavailable due to serviceability failures. | Queue review; operator dashboard warning; admin can pause/suspend. |

Queue thresholds and actions:

- `risk_score < 50`: keep aggregate-only metrics; no queue unless manual case exists.
- `risk_score >= 50`: create or update `campaign_abuse_case(state=queued)` and show admin warning.
- `risk_score >= 70`: set state `triaged` or `watching`, require admin review before campaign can be resumed if paused.
- `risk_score >= 85`: pause new suggestion creation for the campaign while still recording rejected touches; admin must choose warn, suspend, revoke, or close false positive.
- `risk_score >= 95` or key-compromise/fake-QR confirmed: revoke campaign or escalate security according to admin action.

Admin moderation workflow:

1. Abuse scoring job creates `campaign_abuse_case(state=queued)` with risk reason, score, owner, and SLA due time.
2. Admin triages to `watching`, `merchant_action_required`, `suspended`, `revoked`, `closed_false_positive`, `closed_remediated`, or `escalated_security`.
3. Campaign-changing actions are transactional with campaign status and emit `merchant_qr.abuse_case_transitioned.v1` plus campaign suspend/revoke events where applicable.
4. Operator dashboard shows suspended/revoked reason and next action, but not customer identities or raw touch rows.
5. SLA breach alerts platform admin/security and marks campaign creation launch-blocked until resolved.

BLOCKED DECISION: Campaign Abuse Owner And SLA

- Owner: Security/SRE/growth leadership.
- Required decision: production moderation owner, queue staffing hours, SLA targets by severity, and escalation path for fake QR/privacy/key-compromise cases.
- Engineering gate: `merchant_qr_abuse_automation.enabled`, production campaign creation, and admin moderation queue rollout remain disabled until the owner/SLA config is approved and linked from this spec.
- Decision batch 07 note, 2026-06-15: not resolved. NIST SP 800-61 Rev. 3 and NIST CSF 2.0 support defined incident-response roles, responsibilities, categorization, prioritization, incident management, analysis, reporting, and communication, but the allowed packet does not contain Zapna's production moderation roster, staffing hours, SLA durations, or escalation approvals.
- Exact missing human decision/evidence: Security/SRE/growth leadership must provide an approved moderation artifact id or link naming the production owner role/team, primary and backup queue coverage, staffed hours and timezone, severity mapping for fake QR, privacy, key-compromise, scan-inflation, and out-of-service-area cases, SLA due times by severity, escalation contacts/queues, customer/support communication ownership, and test evidence that SLA breach alerts block production campaign creation.
- Interim implementation rule: the risk-score bands and queue states above are candidate implementation/test defaults only. Production abuse automation, production campaign creation, and admin moderation queue rollout remain blocked until the approved owner/SLA/escalation artifact is linked and verified.
- Non-closing repo-default: missing approval defaults to disabled abuse automation, disabled production campaign creation, and disabled admin moderation queue rollout. Candidate abuse-case states and severity categories may remain for implementation continuity, but `campaign_abuse_case.owner_team`, `sla_due_at`, escalation routing, staffed coverage, customer/support communication ownership, and SLA-breach evidence remain `blocked_pending_moderation_artifact` until approved.

## Data Retention

Retention must follow V2-052 once registered. Minimum policy:

- Campaign records: retained while active plus audit retention period.
- Aggregate analytics rollups: retained under growth analytics policy.
- Raw touch records: minimized and retained for the shortest period needed for attribution, abuse detection, and audit.
- Customer-linked suggestion and confirmation records: included in customer export/privacy mapping where required.
- Signed code secrets are not retained as raw values after generation.

Production enablement is blocked until the privacy artifact maps these records to exact V2-052 classes:

| Record | Required mapping |
|---|---|
| `merchant_qr_campaign` | Campaign operational record plus audit retention class. |
| `qr_attribution_touch` | Raw/minimized attribution record with shortest approved TTL and abuse exception policy. |
| `store_preference_suggestion` | Customer-linked preference suggestion export/erasure mapping. |
| `preferred_store_confirmation` | Customer-linked consent/recovery record export/erasure mapping. |
| `campaign_metric` | Aggregate growth analytics retention and suppression policy. |
| `campaign_audit_log` | Safe-field audit retention, legal hold, and support access policy. |
| `campaign_abuse_case` | Security/support case retention and redaction policy. |

## Background Jobs

| Job | Trigger/cadence | Behavior | Operational guarantees |
|---|---|---|---|
| `merchant_qr_campaign_expiry_sweep` | Every 15 minutes plus manual backfill | Marks expired campaigns and suggestions; emits expiry events. | Idempotent by campaign/suggestion id; retries with backoff; alert if lag > 30 minutes or failures > 3 consecutive runs. |
| `merchant_qr_touch_rollup` | Outbox stream plus hourly repair backfill | Builds `campaign_metric` rows from registered events and privacy thresholds. | Idempotent by campaign/metric/grain/window; dashboard freshness SLO <= 30 minutes for hourly/day views; alert if lag > 45 minutes. |
| `merchant_qr_abuse_scoring` | Touch/rejection events plus 5-minute aggregate scan | Scores scan inflation, invalid signatures, bot-like traffic, duplicate binding, suspended-merchant attempts, and serviceability abuse. | Idempotent by event id/window; creates/updates one open case per campaign/risk reason; alert on risk_score >= 85. |
| `store_preference_suggestion_expiry` | Every 15 minutes | Expires pending suggestions and undo windows. | Idempotent by suggestion id; no preference mutation; alert if pending expired suggestions exceed configured backlog threshold. |
| `merchant_qr_order_attribution` | Order-created/fulfilled events plus daily reconciliation | Tags first/repeat order attribution without merchant PII exposure. | Idempotent by order hash/campaign/window; never changes order financials; alert if attribution dropoff exceeds monitor threshold. |
| `merchant_qr_audit_retention_export` | Scheduled per V2-052 policy | Applies retention/export/erasure mapping after privacy artifact approval. | Disabled in production until V2-052 mapping exists; audit failures block analytics enablement. |

Backfills must use bounded date ranges, dry-run counts, and admin audit entries. Backfills must not create suggestions, mutate preferences, or expose customer-level data to merchants.

## Monitoring, Support, And Debugging

Required monitors before any production pilot:

| Monitor | Alert threshold | Owner | Runbook action |
|---|---|---|---|
| Scan spike | Campaign scans in 1 hour > 5x trailing 7-day same-hour baseline and > 100 attempts, or configured lower threshold for new campaigns. | Security/SRE | Rate-limit campaign, inspect abuse case, warn/suspend/revoke if needed. |
| Invalid signature spike | Invalid-signature rejected scans > 50/hour for a domain or > 5% of all scans for 2 consecutive 15-minute windows. | Security/SRE | Check key/domain tampering, fake QR reports, and revoke affected campaigns if confirmed. |
| Attribution dropoff | `first_open_attributed / store_redirected` drops by > 50% versus trailing 7-day baseline for 2 consecutive hours, excluding platforms without deterministic attribution. | Mobile/growth | Check App Links, Universal Links, Play Install Referrer integration, app store routing, and release status. |
| Rollup freshness | `merchant_qr_touch_rollup` freshness lag > 45 minutes for active campaigns. | Data/SRE | Pause dashboard freshness claims, rerun backfill, and show stale state. |
| Dashboard suppression | > 80% of active campaign metric rows suppressed for 24 hours due to threshold/retention config. | Privacy/growth | Review privacy threshold artifact and operator messaging; do not lower thresholds without privacy approval. |
| Suspended merchant scan attempt | Any valid scan or binding attempt for suspended merchant/store/tenant. | Admin/security | Keep failed closed, create audit, inspect operator exposure, and remove printed QR if needed. |
| Canonical store-selection mismatch | QR confirmation succeeded but no correlated `customer.preferred_store_changed.v1` or no-op result within configured retry window. | Customer API/SRE | Mark confirmation `pending_store_selection`, hide changed state, and open support/debug case. |

Support/debug requirements:

- Debug lookup requires `case_id`, scoped permission, reason capture, and audit.
- Default debug output is redacted: campaign status, signed code hash, event ids, reason codes, rollup freshness, and hashed actor/customer ids only.
- Raw customer identity is hidden unless an explicitly approved support/privacy policy grants access for the case; the default V2-064 implementation must not include that access.
- Support can explain whether a campaign was expired, suspended, revoked, invalid, unsupported, serviceability-blocked, or waiting on canonical store-selection. Support must not promise that QR preference bypasses checkout or fulfillment.
- Support-assisted correction uses the same canonical store-selection mutation and emits the same audit/events as buyer undo or choose-another.

## UI/UX Requirements

### Buyer

- Confirmation screen must not use dark patterns.
- Primary copy: "Make this supermarket your preferred store?"
- Secondary copy must explain that checkout still checks delivery area, item availability, prices, and store status.
- Initial actions: `Confirm`, `Not now`, `Choose another`.
- Post-confirmation actions: `Undo` while available, and `Choose another` through canonical store selection.
- Expiry and invalid state must be visible.
- If already selected/preferred, show a no-op confirmation state.
- If another explicit preference exists, explain that confirming will replace the current preference.
- If unavailable, show why confirmation cannot proceed.
- Skip must not set preference.
- Choose another must not set preference until the canonical store-selection flow is completed.
- Undo must show success, blocked, or choose-another-required state from the server; client-side rollback is prohibited.
- Back/dismiss must not set preference.

### Operator

- Campaign dashboard shows status, signed URL, QR asset, expiry, placement label, print/download controls, and aggregate funnel.
- Analytics use thresholds and never show customer names, phone numbers, account ids, or order ids.
- Suspended/revoked campaigns show reason and next action.
- Creation form validates campaign name, store eligibility, expiry, and placement label.

### Founder/Admin

- Admin route is part of the existing admin dashboard.
- Control room view shows campaign health, abuse spikes, thresholded funnel, suspended campaigns, privacy gate state, app-link setup gate, and launch blockers.
- Admin actions require reason capture and audit.
- Debug view shows redacted timeline, rollup freshness, signature/rejection reason, abuse case state, and support case scope.

## Testing Plan

### Unit Tests

- Signed URL token canonicalization, constant-time signature validation, expiry, revocation, key rotation, and binding-token replay detection.
- Campaign signature verify/reject.
- Campaign status transitions.
- Expiry rules.
- Suggestion state machine.
- Same-store rescan returns existing/no-op suggestion state without preference mutation.
- Different-store rescan supersedes the older pending suggestion and creates a replacement suggestion without preference mutation.
- Confirm and skip idempotency.
- Choose-another and undo state transitions.
- Skipped replacement suggestion preserves the existing preferred store and selection version.
- Confirmed replacement captures `selection_before_*`, calls the canonical mutation once, and exposes undo when successful.
- Undo after replacement restores only through the canonical mutation or returns `choose_another_required`.
- Explicit buyer choice precedence.
- Store-selection conflict handling.
- Analytics threshold suppression.
- Dashboard formula calculations for unique scans, scan-to-install, scan-to-preference, preference-to-order, fraud-filtered scans, and confidence mix.
- Error code mappings.

### Integration Tests

- Generated-client/API contract tests assert exact request/response schemas, validation constraints, idempotency replay behavior, and V2-050 problem details for every endpoint in the API Schema Contract.
- Protected QR route inventory matches V2-026 `auth_step_up_action.route_patterns`, generated Go/language-neutral handler artifacts, required TypeScript client constants, target binding fixtures, tenant binding fixtures, shared guard fixtures, denial/audit fixtures, and V2-004 route metadata.
- oasdiff plus Spectral route-drift gates fail when a protected QR route is added or changed without matching registry coverage, generated Go/language-neutral handler artifacts, required TypeScript client constants, `protected_action_key`, route metadata, target/tenant binding, and denial/audit coverage.
- Protected QR routes deny base-session-only requests, missing registry rows, shadow/disabled registry rows in production mutation paths, target mismatch, tenant mismatch, action mismatch, route mismatch, stale session, missing capability, missing case, and audit failure before any campaign or preference mutation.
- `POST /v1/operator/qr-campaigns` permission, tenant/store ownership, idempotency, and audit.
- `POST /v1/operator/qr-campaigns`, `/pause`, and `/resume` consume V2-026 shared guard and generated Go/language-neutral action artifacts when policy marks campaign create/pause/resume protected; UI/web/Expo clients use matching generated TypeScript constants.
- Public `/s/{signedCampaignCode}` accepts valid active code and rejects forged, expired, suspended, and revoked codes.
- Public `/s/{signedCampaignCode}` emits `merchant_qr.scan_rejected.v1` with `merchant_qr_campaign_signature_invalid` for invalid signatures without loading tenant-private state.
- `POST /v1/customer/attribution/qr-touch` creates a touch only when feature flags and campaign validation pass.
- Anonymous-to-auth binding accepts valid Android referrer/app-link context, rejects expired/mismatched/duplicate binding tokens, and handles multi-touch conflicts deterministically.
- iOS first open after App Store install remains `session_only` or `unsupported` unless the buyer re-opens the Universal Link or scans again.
- Confirm endpoint records consent and calls the canonical store-selection mutation contract transactionally.
- Confirm and undo endpoints consume the V2-026 registry-backed shared guard before calling canonical store-selection when destination/preference mutation is protected; denial leaves preference and suggestion state unchanged.
- Skip endpoint never mutates store selection.
- Skip on a replacement suggestion records a decision and leaves the previous preferred store unchanged.
- Choose-another endpoint records the decision and returns canonical store-selection handoff without mutating preference.
- Undo endpoint restores prior store only through canonical store-selection mutation and returns choose-another-required when blocked, including after a confirmed replacement.
- Merchant analytics endpoint returns aggregate thresholded data only and matches required metric formulas.
- Merchant analytics endpoint cannot return customer ids, customer hashes, phone numbers, raw device identifiers, raw touch rows, order ids, or per-customer attribution trails.
- Admin suspend/revoke blocks future touches, suggestions, and QR asset downloads.
- Admin debug endpoint requires scoped case and returns redacted campaign/touch/audit/rollup state only.
- Admin suspend/revoke, protected debug, campaign-changing abuse-case transition, and administrative override tests assert V2-026 registry row/action key, target binding, tenant binding, generated Go/language-neutral handler artifacts, required TypeScript client constants, shared guard consumption, denial/audit coverage, and V2-004 route metadata.
- Admin abuse-case transition tests cover queue states, action audit, SLA breach, suspend, revoke, close false positive, escalation, and fail-closed behavior when a campaign-changing action lacks V2-026 registry coverage.

### Mobile And Deep-Link Tests

- Installed Android opens through verified App Link and refetches server state.
- Installed iOS opens through Universal Link and refetches server state.
- Protected suggestion route requires auth and version-policy success.
- Not-installed Android route sends Play Store referrer and first-open binding works where Play Store supports it.
- iOS not-installed path uses session-only/re-open/re-scan behavior by default and does not claim deterministic deferred attribution.
- Firebase Dynamic Links are absent from code, config, docs, and tests.
- Platform association artifact tests must use the approved production/staging campaign domain, `assetlinks.json`, Android package id, SHA-256 signing certificate fingerprint, iOS AASA file, bundle id, team id, and native integration versions. Production rollout is blocked until these artifacts exist.

### Abuse And Privacy Tests

- Bot scan burst is rate-limited.
- Duplicate scan is deduped.
- Competitor-forged campaign code fails closed.
- Suspended tenant/store blocks suggestion creation.
- Suspended merchant blocks scan, app open, install-referrer binding, suggestion creation, resume, and printable QR download.
- Fake QR report creates an abuse case and supports admin suspend/revoke with audit.
- Printable QR templates cannot be approved if they look like payment, GST, or invoice QR artifacts.
- Merchant analytics cannot retrieve raw customer ids, phone numbers, device identifiers, raw IPs, raw referrers, or per-customer order lists.
- Merchant-visible analytics suppress rare rejection/confidence buckets and never expose raw order ids or customer hashes.
- Customer data export/privacy mapping includes suggestion and confirmation records where required.

### E2E Tests

- Operator creates campaign, customer scans installed app, confirms suggestion, store selection updates after explicit confirmation, checkout revalidates.
- Customer scans installed app and skips; no preference changes.
- Customer scans installed app, chooses another store, and preference changes only after completing canonical store-selection.
- Customer confirms QR suggestion, then undoes within the allowed window; checkout/cart revalidation runs and QR audit remains.
- Customer with an existing preferred store scans the same-store QR again; app shows already-preferred/no-op state and no preference mutation occurs.
- Customer with an existing preferred store scans a different-store QR, skips the replacement suggestion, and the original preference remains unchanged.
- Customer with an existing preferred store scans a different-store QR, confirms replacement, and the store changes only through the canonical mutation after explicit confirmation.
- Customer confirms a replacement, then undoes within the allowed window; the previous store is restored only through the canonical mutation, or the buyer receives choose-another-required when restoration is blocked.
- Support-assisted correction under scoped case uses the canonical store-selection mutation and redacted debug view.
- Android install flow records attribution where Play Install Referrer supports it.
- iOS not-installed flow requires re-open/re-scan before suggestion binding and does not claim deterministic deferred attribution.
- Expired campaign fails closed and creates no suggestion.
- Suspended campaign or suspended merchant fails closed and creates no suggestion.
- Existing explicit customer preference wins over QR suggestion unless customer confirms replacement.
- Suggested store not serviceable produces unavailable state and no checkout bypass.
- Merchant dashboard shows aggregate-only thresholded metrics and never exposes raw customer identity or per-customer attribution.

## Rollout Plan

1. Register flags disabled by default.
2. Register V2-026 protected-action rows/action keys in disabled or shadow mode for protected QR campaign admin, protected campaign create/pause/resume, destination/preference mutation, admin suspend/revoke, abuse-case campaign-changing transitions, and administrative override actions; generate constants and V2-004 route metadata before route merge.
3. Enable oasdiff plus Spectral route-diff gates for QR protected-route drift before any protected QR action row can enter enforce mode.
4. Implement schema, signing, public landing route, operator/admin/customer APIs, events, and tests behind flags.
5. Create concrete staging and production campaign domains and publish association artifacts:
   - Android `assetlinks.json`
   - iOS `apple-app-site-association`
   - Android package id and SHA-256 signing certificate fingerprint
   - iOS bundle id and Apple team id
   - Expo/native integration versions for App Links, Universal Links, and Play Install Referrer
6. Verify Android App Links and iOS Universal Links using the actual approved domains and native app builds.
7. Verify Android Play Install Referrer in internal/closed testing, including first-open binding and duplicate/referrer mismatch rejection.
8. Run privacy review for touch minimization, merchant analytics thresholds, retention classes, customer export/erasure mapping, and support debug redaction.
9. Configure monitoring alerts for scan spikes, invalid signatures, attribution dropoff, rollup freshness, dashboard suppression, suspended merchant attempts, protected-action registry drift, and store-selection mismatch.
10. Configure admin moderation owner, SLA, queue states, escalation path, support case policy, and abuse thresholds.
11. Run abuse tests for forged codes, expired/suspended campaigns, suspended merchants/stores/tenants, scan inflation, fake QR reports, and duplicate/replayed binding tokens.
12. Enable in staging for synthetic tenant only.
13. Enable internal pilot only after customer-app, operator dashboard, admin dashboard, V2-026, V2-048, V2-051, V2-052, V2-043, platform artifact, privacy artifact, monitoring, and moderation evidence exists.
14. Production promotion requires explicit approval and must not happen through this candidate spec alone.

## Platform Constraints

Non-closing repo-default: campaign QR links must use approved first-party HTTPS hostnames and native platform association artifacts. Placeholder hostnames, marketing short-link providers, Firebase Dynamic Links, app IDs, signing fingerprints, bundle IDs, and association files are not evidence unless the Mobile/platform owner supplies them with hashes, native build identifiers, and verification output.

Production QR campaign creation, public QR creation, installed-app-open claims, app-link rollout, Android deferred attribution, iOS Universal Link rollout, and mobile rollout are blocked until the platform owner records exact values for:

- campaign domain and HTTPS certificate owner
- Android package id
- Android SHA-256 signing certificate fingerprint for every release channel
- Android `assetlinks.json` URL, content hash, and verification evidence
- iOS bundle id
- Apple team id
- iOS associated domain entitlement
- iOS `apple-app-site-association` URL, content hash, and verification evidence
- Expo/native module versions for deep linking and Play Install Referrer
- Google Play internal/closed testing evidence for referrer payload receipt

Required artifact manifest before closing V2-064-GATE-002:

| Evidence row | Required evidence | Current evidence status | Gate consequence if missing |
|---|---|---|---|
| Staging campaign hostname | Exact staging hostname, DNS owner, HTTPS certificate owner, signed-route path ownership, owner approval link, and review date. | `missing_evidence` | Public QR creation, installed-app-open claims, and staging app-link rollout remain disabled. |
| Production campaign hostname | Exact production hostname, DNS owner, HTTPS certificate owner, signed-route path ownership, owner approval link, and review date. | `missing_evidence` | Production QR campaign creation, installed-app-open claims, and production app-link rollout remain disabled. |
| Android association publication | `assetlinks.json` URL, content hash, Android package id for each release channel, SHA-256 signing certificate fingerprint for each release channel, and Android native build id. | `missing_evidence` | Android App Link open and Android deferred attribution remain disabled. |
| Android verification output | Command or device output showing the approved campaign domain state as `verified` for the approved Android package and build. | `missing_evidence` | Installed-app-open claims remain disabled on Android. |
| Android Play Install Referrer test output | Google Play Console/internal or closed testing evidence that the approved build receives the expected referrer payload and rejects expired, duplicate, campaign-mismatched, and suspended-campaign payloads. | `missing_evidence` | `merchant_qr_android_install_referrer.enabled` remains false and no Android deferred attribution claim is allowed. |
| iOS association publication | `apple-app-site-association` URL, content hash, Apple team id, iOS bundle id, associated-domain entitlement, and iOS native build id. | `missing_evidence` | iOS Universal Link campaign open remains disabled. |
| iOS device verification output | Device verification evidence proving the approved iOS build opens the Universal Link for installed-app or re-open flows. | `missing_evidence` | Installed-app-open claims remain disabled on iOS. |
| Native integration versions | Expo/runtime version if applicable, Android App Links integration version, iOS Universal Links integration version, Play Install Referrer library or native module version, and native build identifiers used in verification. | `missing_evidence` | Mobile rollout and generated-client compatibility claims remain blocked. |
| Mobile/platform owner approval metadata | Named owner or owner team, approval scope, artifact path or durable link, and expiry or review date. | `missing_evidence` | GATE-017 remains blocked. |

Android deferred attribution default: Android installed-app opens require verified Android App Links for the approved campaign host. Android not-installed scan/install attribution, if enabled, must use Google Play Install Referrer evidence tied to the approved package, signing certificate, native build, and referrer payload, and must reject expired, duplicate, mismatched, and suspended-campaign payloads. QR parameters alone are not evidence for Android deferred attribution.

Shared mobile production rollout evidence bundle for V2-064-GATE-002:

| Assertion | Required owner/output | Current evidence status |
|---|---|---|
| Campaign domains | Mobile/platform owner approval for exact first-party staging and production campaign hostnames, DNS owner, HTTPS certificate owner, and signed-route path owner. | `missing_evidence` |
| Android App Links | Mobile/platform owner artifact for `assetlinks.json`, package ids, SHA-256 signing fingerprints, native build ids, and verification output. | `missing_evidence` |
| Android Play Install Referrer | Mobile/platform owner internal or closed testing output for receipt and rejection cases. | `missing_evidence` |
| iOS Universal Links | Mobile/platform owner artifact for AASA publication, Apple team id, bundle id, entitlement, native build id, and device verification output. | `missing_evidence` |
| iOS not-installed attribution policy | Default V2-064 behavior is session-only/re-open/re-scan. A future deterministic provider/path would require separate product/privacy/mobile approval but is not needed for buildability. | `not_required_for_disabled_build` |
| Native integration versions | Build-linked Expo/runtime/native integration version manifest for Android App Links, iOS Universal Links, and Play Install Referrer. | `missing_evidence` |
| Firebase Dynamic Links exclusion | Verification output proving V2-064 implementation, config, operator copy, dashboard copy, and tests do not rely on Firebase Dynamic Links. | `missing_evidence` |

BLOCKED DECISION: Campaign Link Domain And Native Association Artifacts

- Owner: Mobile/platform owner.
- Required decision: approved campaign domain, Android package/signing fingerprint, iOS bundle/team identifiers, association file contents, native integration versions, and verification artifacts.
- Engineering gate: app-link rollout, installed-app open claims, Android deferred attribution, and production QR campaign creation remain disabled until artifacts are linked and tests pass.
- Decision batch 06 note, 2026-06-15: not resolved. Official Android, Google Digital Asset Links, Google Play Install Referrer, and Apple Universal Links documentation define the required artifact classes, but the packet does not contain Zapna-owned domains, certificate/DNS owners, package ids, signing fingerprints, bundle ids, Apple team id, native build ids, file content hashes, or verification output.
- Interim implementation rule: campaign creation APIs, QR signing, signed public landing, app context handoff, suggestion creation, confirm/skip/choose-another/undo, aggregate rollup scaffolding, admin suspend/revoke, and abuse tests may be built behind disabled flags using non-production fixtures. Operator-visible production QR creation, app-link rollout, installed-app-open claims, and Android deferred attribution remain blocked until the manifest above is complete.

RESOLVED POLICY DEFAULT: iOS Deferred Attribution

- Owner: Product/privacy/mobile.
- Decision: V2-064 does not require deterministic iOS deferred attribution for buildability. Default iOS not-installed behavior is `session_only` or `unsupported` until the buyer re-opens the Universal Link or scans again after install.
- Engineering rule: implement only installed-app Universal Link, re-open, and re-scan binding for iOS in the default build. Do not implement deterministic iOS post-install binding, provider SDKs, fingerprinting, merchant metric claims, dashboard labels, operator copy, or support copy that imply deterministic iOS deferred attribution.
- Future override: a named iOS deferred attribution provider/path may be proposed later, but it is a separate production enhancement requiring product/privacy/mobile approval, SDK/data-retention review, consent/copy review, and test evidence. It is not a blocker for disabled-by-default V2-064 implementation.
- Firebase Dynamic Links prohibition: Firebase Dynamic Links cannot be used for any future iOS provider/path because the official Firebase FAQ states the service shut down on August 25, 2025.

## Rollback And Safe Disable

- Set `merchant_qr_emergency_disable=true`.
- Disable `merchant_qr_attribution.enabled` to stop new touches and suggestions.
- Disable `customer_app.preferred_store_suggestion.enabled` to hide confirmation UI while preserving reads/audit as needed.
- Disable `merchant_qr_aggregate_analytics.enabled` to hide merchant metrics while preserving admin rollup diagnostics.
- Disable `admin_qr_campaign_debug.enabled` if support access policy or redaction is suspected unsafe.
- Disable `merchant_qr_abuse_automation.enabled` to stop automated case creation while preserving manual suspend/revoke.
- Pause or revoke affected campaigns.
- Preserve campaign, touch, suggestion, confirmation, rollup, and audit evidence.
- Existing explicitly confirmed store selections remain owned by the store-selection contract and are not deleted by QR rollback.
- Buyer undo and choose-another remain available if the customer app route and canonical store-selection contract are healthy; otherwise support-assisted correction must use the same canonical mutation after case verification.

## Acceptance Criteria

- [ ] V2-064 remains candidate/disabled-by-default unless explicitly promoted.
- [ ] Disabled-by-default implementation is buildable for QR campaign creation, signed URL, public landing, app context handoff, suggestion creation, confirm/skip/choose-another/undo, aggregate analytics scaffolding, admin suspend/revoke, and abuse tests.
- [ ] Public signed route `/s/{signedCampaignCode}` validates signature, status, expiry, and abuse controls.
- [ ] Signed campaign URL format, canonicalization, key rotation, revocation, replay/binding-token detection, and invalid-signature rejection match the Signed Campaign URL Contract.
- [ ] Customer suggestion route requires auth, route allowlist, version policy, and server refetch.
- [ ] QR campaigns can suggest but never silently set customer preference.
- [ ] Confirm requires explicit buyer action and creates auditable confirmation.
- [ ] Skip, choose-another, dismiss, expiry, and invalid states do not set preference.
- [ ] Same-store rescan records only safe touch/no-op suggestion state and does not call the store-selection mutation.
- [ ] Different-store rescan creates or returns a replacement suggestion, supersedes older pending QR suggestions for display, and requires explicit confirmation before preference changes.
- [ ] Skipped replacement suggestion preserves the existing preferred store, current selection version, cart state, and checkout authority.
- [ ] Confirmed replacement captures the previous store/version, calls only the canonical store-selection mutation, emits auditable consent/correlation events, and forces cart/checkout revalidation.
- [ ] Undo after QR confirmation is available within the defined window and uses the canonical store-selection mutation; blocked undo returns choose-another-required without selecting another store.
- [ ] Undo after replacement restores the captured previous store only through the canonical mutation or returns choose-another-required without fallback selection.
- [ ] Support-assisted correction requires a scoped case, redacted debug view, and the same canonical store-selection mutation.
- [ ] Generated-client/API contract tests assert exact schemas, validation errors, idempotency, and problem details for every endpoint.
- [ ] Every protected QR route/action class has V2-026 registry row/action key coverage, target binding, tenant binding, generated Go/language-neutral handler artifacts, required TypeScript client constants, shared guard consumption, denial/audit coverage, and V2-004 route metadata before route merge or protected execution.
- [ ] oasdiff plus Spectral route-diff gates fail on new or changed protected QR routes that lack `auth_step_up_action` registry coverage, generated Go/language-neutral handler artifacts, required TypeScript client constants, `protected_action_key`, target/tenant binding, shared guard consumption, denial/audit coverage, or V2-004 route metadata.
- [ ] QR campaign admin, protected campaign create/pause/resume, destination/preference mutation, admin suspend/revoke, abuse-case campaign-changing transitions, and administrative override actions remain disabled or fail closed until V2-026 readiness evidence is linked.
- [ ] V2-064 has one store-selection source-of-truth path: the canonical store-selection mutation and `customer.preferred_store_changed.v1` event.
- [ ] Explicit buyer choice always wins.
- [ ] Serviceability, inventory, store status, pricing, tax, cart, checkout, and fulfillment gates override suggestion.
- [ ] Merchant analytics are aggregate-only and thresholded through `campaign_metric`, with formulas for unique scans, scan-to-install, scan-to-preference, preference-to-order, fraud-filtered scans, and attribution confidence mix.
- [ ] `campaign_metric`, `campaign_audit_log`, and `campaign_abuse_case` entities have source events, privacy constraints, retention/export gates, support-safe lookup behavior, and dashboard freshness rules.
- [ ] Event schemas are registered for all QR campaign, scan, suggestion, confirmation, skip, choose-another, undo, preferred-store-changed, order attribution, metric rollup, and abuse-case events.
- [ ] Raw customer identity is not exposed to merchants.
- [ ] Merchant dashboard reads aggregate `campaign_metric` rows only and cannot expose raw customer identity, customer hashes, raw device identifiers, raw touch rows, order ids, or per-customer attribution trails.
- [ ] Raw customer identity is hidden from support/admin debug by default unless a separate approved policy explicitly permits case-scoped access.
- [ ] Android uses verified App Links and Play Install Referrer where available.
- [ ] iOS uses Universal Links for installed-app/re-open flows and defaults to session-only/re-scan binding for not-installed scans; deterministic iOS deferred attribution is not required for buildability and is not claimed.
- [ ] Platform association artifact tests use actual approved domain, Android `assetlinks.json`, package id, signing fingerprint, iOS AASA, bundle id, team id, and native integration versions before rollout.
- [ ] Firebase Dynamic Links are not used.
- [ ] Expired campaign, suspended campaign, suspended merchant, forged code, replayed binding token, bot-like scan, and suspended store/tenant attempts fail closed, create no suggestion, and expose only safe rejection state.
- [ ] Serviceability failure shows unavailable state, blocks confirmation, and does not bypass checkout, inventory, pricing, tax, or fulfillment checks.
- [ ] Admin can suspend/revoke campaigns, transition abuse cases, inspect redacted debug state, and audit every action with owner/SLA gates and V2-026 protected-action coverage where required.
- [ ] Monitoring alerts exist for scan spikes, invalid signatures, attribution dropoff, rollup freshness, dashboard suppression, suspended merchant attempts, and store-selection mismatch.
- [ ] Privacy approval artifact defines aggregation thresholds, retention classes, export/erasure mapping, and metric displayability before merchant analytics production enablement.
- [ ] Unit, integration, mobile/deep-link, dashboard formula, admin/support, abuse/privacy, and E2E tests pass in staging before promotion.

## Open Questions Converted To Gates

These gates are intentionally unresolved. V2-064 must not be labeled production-ready while any row remains open. iOS deterministic deferred attribution is not an open gate for the default build; V2-064 uses session-only/re-open/re-scan behavior unless a future enhancement is separately approved.

If a shared V2-064 production-readiness evidence bundle is used, it must contain separate gate-labeled sub-artifacts for GATE-003, GATE-004, and GATE-005. Each sub-artifact requires its own owner authority, approval scope, review or expiry date, artifact link, and verification reference; a single generic launch approval does not satisfy these gates.

| ID | BLOCKED DECISION | Owner | Required decision | Engineering gate |
|---|---|---|---|---|
| V2-064-GATE-001 | Canonical Store-Selection Owner Ratification | Customer app/platform API owner | Final route/version, owner team, generated-client schema, transaction boundary, and canonical `customer.preferred_store_changed.v1` ownership. | QR confirmation, undo, support-assisted correction, and production customer preference mutation. |
| V2-064-GATE-002 | Campaign Link Domain And Native Association Artifacts | Mobile/platform owner | Campaign domain, Android package/signing fingerprint, iOS bundle/team identifiers, association file contents, native integration versions, and verification evidence. | App-link rollout, installed-app open claims, Android deferred attribution, and production QR campaign creation. |
| V2-064-GATE-003 | V2-026 Protected-Action Registry And Route-Diff Readiness | Security/auth with V2-004 API owner and QR route owner | Approved QR `auth_step_up_action` rows/action keys, target binding, tenant binding, generated Go/language-neutral handler artifacts, required TypeScript client constants, shared guard consumption, denial/audit coverage, V2-004 route metadata, and oasdiff/Spectral route-diff gate evidence. | QR campaign admin, protected campaign create/pause/resume, destination/preference mutation, admin suspend/revoke, abuse-case campaign-changing transitions, administrative override actions, and any new protected QR route remain disabled or fail closed until registry and route metadata coverage exists. |
| V2-064-GATE-004 | Merchant Analytics Privacy Threshold And Retention | Privacy/growth with V2-052 owner | Approved privacy artifact id/link with aggregation unit/minimum threshold, metric-displayability matrix, retention classes/TTLs, export/erasure mappings, and rare-bucket suppression. Missing approval defaults to `threshold_suppressed` or admin-only merchant-facing metrics and `blocked_pending_v2_052_mapping` for unmapped QR record classes. | Production merchant analytics, operator metric display, data export mapping, and retention jobs remain disabled while any required privacy, displayability, retention, export, erasure, rare-bucket, or threshold-edge field is absent. |
| V2-064-GATE-005 | Campaign Abuse Owner And SLA | Security/SRE/growth leadership | Approved moderation artifact id/link with production owner role/team, queue hours, severity-to-SLA durations, threshold config, escalation path, communication ownership, and SLA-breach evidence. Missing approval leaves owner/SLA/escalation fields `blocked_pending_moderation_artifact`. | Abuse automation, production campaign creation, and admin moderation queue rollout remain disabled while any required owner/team, staffed-hours, SLA, escalation, communication, or SLA-breach evidence is absent. |

## Definition Of Done

V2-064 is done as a candidate spec when its contracts, UX states, API routes, events, flags, analytics, security controls, tests, rollout gates, and rollback behavior are implementation-ready behind disabled-by-default flags. It is not production-ready until explicit promotion gates, privacy review, deep-link verification, attribution evidence, abuse controls, and launch approval pass.
