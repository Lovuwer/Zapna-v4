spec_id: V2-041
title: V2-041 Resolved Spec: Localization Data Model
contract_status: Locally repaired; globally blocked for engineering start
production_enablement_status: Blocked
source_v2_spec: specs_v2/V2-041-localization-data-model-product-names-categories-notifications-ui-strings.md
worker_source: blocked_unblock_work/V2-041
generated_at: 2026-06-13
repaired_at: 2026-06-15

# V2-041 Resolved Spec: Localization Data Model

## Status

Implementation readiness: blocked for engineering start by shared foundation gates. This spec now defines the local V2-041 contract required for implementation planning, but engineering must not start until the BLOCKED DECISIONS below are closed and the foundation owners accept the endpoint, event, retention, flag, route, and release-gate registrations.

Production enablement: blocked. No production customer-serving locale changes may ship from this spec until the rollout gates, provider coverage gates, V2-051 event registration, V2-052 retention binding, monitoring dashboards, runbooks, and product/legal approval evidence are complete.

Launch policy while blocked: `en-IN` remains the sole required locale. `ml-IN`, `hi-IN`, `kn-IN`, and `ta-IN` remain disabled for production customer serving unless the global locale workflow in this spec approves, enables, monitors, and can roll back the locale.

## BLOCKED DECISIONS

### BD-041-001: Foundation Registry Acceptance

Owner: platform architecture owner with V2-004, V2-048, V2-050, V2-051, and V2-052 owners.

Required decision: accept the concrete API routes, feature flags, error codes, event schemas, metric names, audit events, and retention bindings in this spec into the canonical registries.

Engineering gate: no V2-041 engineering start, release manifest entry, or production traffic until registry acceptance evidence is attached to the release checklist. Stubbed local names in this spec are not sufficient evidence.

### BD-041-002: Retention Durations And Erasure Eligibility

Owner: privacy/DPO owner with V2-052 retention owner and localization owner.

Required decision: assign authoritative retention class IDs, retention periods, legal-hold behavior, export eligibility, erasure eligibility, archival timing, and disposal behavior for every V2-041 table, event, audit event, bundle artifact, provider evidence pointer, and log field.

Engineering gate: no production data writes, support/admin reads, or non-English customer-serving enablement until V2-052 binds the classes in the retention registry. This spec lists required bindings and privacy behavior but does not invent final legal retention periods.

### BD-041-003: Product/Legal Approval Authority Roster

Owner: product/legal owner.

Required decision: publish the named roles, approver groups, assignment rules, evidence upload requirements, expiry rules, and revocation authority for non-English production copy and provider-dispatched notification templates.

Engineering gate: non-English production customer serving and provider-dispatched non-English notifications must remain disabled until this roster is active and referenced by locale approval records.

## Owner

Primary owner: Localization owner.

Review owners: catalog owner, notifications owner, customer app owner, operator dashboard owner, platform admin owner, product/legal owner, privacy/DPO owner, support owner, observability owner, and release owner.

Operational owners:

- API owner: localization platform service owner.
- Event producer owner: localization platform service owner.
- Event consumer owners: UI bundle worker owner, V2-018 search owner, V2-011 notification owner, support dashboard owner, and analytics owner.
- Dashboard owner: observability owner with localization owner on call.
- Runbook owner: support owner with localization owner escalation.
- Retention owner: V2-052 owner with privacy/DPO approval.

## Scope

V2-041 defines the server-owned localization registry, tenant locale policy, translation storage, publishing workflow, fallback rules, cache/versioning contract, UI bundle contract, catalog/search integration, notification template localization, global locale approval workflow, missing translation behavior, APIs, permissions, audit events, analytics, tests, rollout, rollback, monitoring, and support visibility.

## Goals

- Provide a buildable localization foundation for catalog names, categories, notification templates, and UI strings.
- Launch safely with `en-IN` required and all non-English production serving gated.
- Keep fallback deterministic: requested locale may fall back only to `en-IN`.
- Separate platform-global content from tenant-owned display overrides.
- Serve only immutable published content releases selected by a content pointer.
- Make cache keys, search projections, notification rendering, and UI bundles content-version aware.
- Define the locale approval, revocation, emergency disablement, rollback, audit, and support workflows.
- Define accessibility, API, event, metric, dashboard, and rollout requirements needed before customer-facing serving.

## Non-Goals

- Deciding legal invoice language requirements. V2-040 owns invoice legal compliance.
- Sending notifications to providers. V2-011 owns dispatch, delivery state, retry, and provider transport.
- Owning canonical catalog identity, HSN/GST, inventory, price, stock, or checkout snapshots. V2-024 and commerce specs own those facts.
- Owning UI route layout or mobile rendering. V2-010, V2-013, and V2-030 own consuming UI.
- Runtime machine translation in customer flows.
- AI translation suggestions in the V2-041 implementation scope. Future AI suggestions require a separate approved AI spec with model/provider, prompt/output schema, no-training controls, evals, provenance, retention, prompt-injection tests, human-review gates, and audit.
- RTL layout support.

## Source Of Truth

| Domain | Source of truth | Consumers | Non-authoritative copies |
|---|---|---|---|
| Supported locales and global serving status | `i18n_locale` plus `i18n_locale_approval` | locale resolver, tenant policy API, bundle API, notification render, support dashboard | client locale lists, cached locale lists |
| Tenant default and enabled locales | `tenant_locale_policy` | customer app, operator dashboard, notification render, locale resolver | client preferences, search documents |
| Non-production locale test exceptions | `i18n_locale_test_context` | staging/internal resolver, admin preview, automated tests | tenant policy rows |
| Localizable entity/key registry | `i18n_string_key` | translation APIs, bundle generation, catalog render, notification render | UI source files, search projection documents |
| UI namespace and required key registry | `i18n_ui_namespace_registry` and `i18n_ui_key_manifest` | bundle generation, CI completeness checks, accessibility tests | generated bundle artifacts |
| Translation values | `i18n_string_version` | content release builder | UI bundles, search indexes, rendered notifications |
| Active served content release | `i18n_content_pointer` | read APIs, caches, bundle worker, search projection, notification render | `i18n_string_version.status` |
| Immutable content release membership | `i18n_content_release` and `i18n_content_release_item` | rollback, audit, support, replays | bundle manifests |
| Provider template approval coverage | `notification_template_registration` and coverage validation view | notification render, rollout gates, support dashboard | V2-011 provider delivery logs |
| Missing translation observations | `i18n_missing_translation_observation` aggregate rows | dashboards, digest jobs, review queues | request logs |

Rules:

- Search documents, bundles, notification render caches, and client preferences cannot become source of truth for localization content.
- Tenant overrides affect display only. They cannot change canonical product IDs, category hierarchy, brand identity, HSN/GST, MRP, price, inventory, checkout snapshots, order facts, invoice facts, or audit facts.
- `i18n_content_pointer` decides what is actively served. Published string rows are immutable historical inputs and are not reactivated during rollback.

## Launch Locale Policy

| Locale | Initial registry status | Customer serving | Launch required | Fallback locale | Notes |
|---|---|---|---|---|---|
| `en-IN` | `enabled` | true after global gates | true | null | Platform default and required MVP locale. |
| `ml-IN` | `registered` | false | false | `en-IN` | May be staged and tested; production serving requires approval workflow, provider coverage, canary, and rollback drill. |
| `hi-IN` | `disabled` | false | false | `en-IN` | Future locale, disabled until approved. |
| `kn-IN` | `disabled` | false | false | `en-IN` | Future locale, disabled until approved. |
| `ta-IN` | `disabled` | false | false | `en-IN` | Future locale, disabled until approved. |

Rules:

- Exactly one platform default exists: `en-IN`.
- `en-IN` must exist before any non-English string can be approved unless the key is language-neutral.
- Indic locales must not fall back to other Indic locales.
- A locale can be present in the registry while disabled for customer serving.
- Tenant policy cannot enable a locale for production unless the global locale row allows customer serving.
- Non-English production serving requires product/legal approval evidence, active global enablement, tenant enablement, provider registration coverage where notifications are in scope, and monitoring gates.

## Data Model

### `i18n_locale`

| Field | Type | Required constraints |
|---|---|---|
| `locale` | text PK | One of `en-IN`, `ml-IN`, `hi-IN`, `kn-IN`, `ta-IN`. |
| `language_code` | text | Lowercase language subtag. |
| `region_code` | text | Must be `IN`. |
| `script_code` | text | `Latn`, `Mlym`, `Deva`, `Knda`, or `Taml`. |
| `english_name` | text | Required. |
| `native_name` | text | Required. |
| `status` | enum | `enabled`, `registered`, `disabled`. |
| `fallback_locale` | text nullable | Null only for `en-IN`; otherwise `en-IN`. |
| `is_platform_default` | boolean | Unique true row, must be `en-IN`. |
| `is_launch_required` | boolean | True only for `en-IN` by default. |
| `enabled_for_customer_serving` | boolean | True only after global approval and rollout gates. |
| `approval_status` | enum | `not_required`, `pending`, `approved`, `rejected`, `revoked`, `expired`. |
| `current_approval_id` | uuid nullable | Required before non-English customer serving. |
| `serving_disabled_reason` | text nullable | Required when emergency disabled or revoked. |
| `version` | bigint | Optimistic concurrency for registry changes. |
| `created_at`, `updated_at` | timestamptz | Required. |

### `i18n_locale_approval`

| Field | Type | Required constraints |
|---|---|---|
| `approval_id` | uuid PK | Stable evidence ID. |
| `locale` | text FK | Non-English locale unless `approval_type = launch_default_confirmation`. |
| `approval_type` | enum | `locale_copy`, `notification_template`, `provider_coverage`, `launch_default_confirmation`, `revocation`. |
| `status` | enum | `draft`, `submitted`, `approved`, `rejected`, `revoked`, `expired`. |
| `scope` | enum | `global`, `tenant`, `template_channel_provider`. |
| `tenant_id` | uuid nullable | Required for tenant-scoped approval. |
| `template_key`, `channel`, `provider` | text nullable | Required for template-channel-provider approval. |
| `evidence_upload_id` | uuid | V2-029 evidence pointer. Required before `submitted`. |
| `approver_group` | text | Must map to product/legal roster from BD-041-003. |
| `assigned_reviewer_actor_id` | uuid nullable | Required before approval. |
| `approved_by_actor_id` | uuid nullable | Required for approved status. |
| `approved_at` | timestamptz nullable | Required for approved status. |
| `expires_at` | timestamptz nullable | Required when roster policy says approval expires. |
| `revoked_by_actor_id`, `revoked_at`, `revocation_reason` | nullable | Required for revoked status. |
| `version` | bigint | Optimistic concurrency. |
| `created_at`, `updated_at` | timestamptz | Required. |

Approval records are immutable after terminal status except for retention/legal-hold metadata owned by V2-052. Revocation creates an audit event and forces customer-serving disablement before the transaction commits.

### `tenant_locale_policy`

| Field | Type | Required constraints |
|---|---|---|
| `tenant_id` | uuid PK | Tenant RLS scope. |
| `default_locale` | text FK | Must be in `enabled_locales`; default `en-IN`. |
| `enabled_locales` | text[] | Non-empty, contains `en-IN`; default [`en-IN`]. |
| `catalog_fallback_policy` | enum | `fallback_to_en`, `strict`; default `fallback_to_en`. |
| `ui_bundle_policy` | enum | `fallback_to_en`, `strict`; default `fallback_to_en`. |
| `notification_fallback_policy` | enum | `strict`, `transactional_en_allowed`; default `strict`. |
| `production_locale_canary_state` | enum | `not_started`, `active`, `passed`, `failed`, `rolled_back`. |
| `version` | bigint | Optimistic concurrency. |
| `created_at`, `updated_at` | timestamptz | Required. |

Validation:

- A tenant cannot enable a locale whose global `enabled_for_customer_serving` is false in production.
- Staging/internal exceptions require an active `i18n_locale_test_context` and cannot update production tenant policy.
- Disabling a locale does not delete translated content.
- Policy changes require expected version, reason, capability check, RLS, and audit.

### `i18n_locale_test_context`

| Field | Type | Required constraints |
|---|---|---|
| `test_context_id` | uuid PK | Required on non-production locale serving exceptions. |
| `tenant_id` | uuid | Tenant RLS scope. |
| `environment` | enum | `staging`, `internal_test`, `preview`. Production is forbidden. |
| `allowed_locales` | text[] | Non-empty; each locale must be registered or enabled globally. |
| `allowed_surfaces` | text[] | Explicit surfaces only. |
| `expires_at` | timestamptz | Required, maximum 30 days unless renewed. |
| `created_by_actor_id` | uuid | Required. |
| `reason` | text | Required. |
| `version` | bigint | Optimistic concurrency. |
| `created_at`, `updated_at` | timestamptz | Required. |

Every resolver request using a disabled or non-customer-serving locale outside production must include `serving_context.environment` and `test_context_id`; otherwise it fails closed with `i18n.locale_not_enabled`.

### `i18n_ui_namespace_registry`

| Field | Type | Required constraints |
|---|---|---|
| `namespace` | text PK | Dotted lowercase namespace, such as `customer.checkout` or `operator.orders`. |
| `surface` | enum | `customer-app`, `operator-dashboard`, `admin-dashboard`, `owner-portal`, `onboarding-wizard`, `service-email`. |
| `owner_spec_id` | text | Owning UI spec, such as V2-010, V2-013, or V2-030. |
| `owner_team` | text | Required. |
| `accessibility_required` | boolean | True for customer and operator-facing UI. |
| `required_key_manifest_hash` | text | SHA-256 of sorted required keys and metadata. |
| `extraction_source_ref` | text | Release artifact or source manifest reference. |
| `status` | enum | `active`, `deprecated`, `blocked`. |
| `version` | bigint | Optimistic concurrency. |
| `created_at`, `updated_at` | timestamptz | Required. |

### `i18n_ui_key_manifest`

| Field | Type | Required constraints |
|---|---|---|
| `manifest_id` | uuid PK | Stable manifest ID. |
| `namespace` | text FK | Required. |
| `surface` | enum | Must match namespace registry. |
| `key` | text | Dotted key unique within namespace. |
| `field_type` | enum | `label`, `button`, `heading`, `helper_text`, `error_text`, `aria_label`, `aria_description`, `status`, `empty_state`. |
| `required_for_bundle` | boolean | True for production customer-facing keys. |
| `max_expansion_factor` | decimal | Required; default 1.4 for Latin, 1.8 for Indic scripts unless owner overrides with evidence. |
| `screen_reader_required` | boolean | True for actionable controls and status messages. |
| `icu_placeholders_hash` | text nullable | Required when placeholders exist. |
| `owner_actor_group` | text | Required. |
| `created_at`, `updated_at` | timestamptz | Required. |

UI keys enter V2-041 only from this manifest. Bundle generation must fail with `i18n.ui_key_manifest_incomplete` when a required key is missing, has an ICU mismatch, or lacks accessibility metadata.

### `i18n_string_key`

| Field | Type | Required constraints |
|---|---|---|
| `key_id` | uuid PK | Stable ID. |
| `scope` | enum | `platform_global` or `tenant_override`. |
| `tenant_id` | uuid nullable | Required for `tenant_override`; null for `platform_global`. |
| `content_type` | enum | `catalog_product`, `catalog_category`, `catalog_brand`, `notification_template`, `ui_string`. |
| `entity_type` | text | Owning entity type, such as `master_product`, `category`, `notification_template`, or `ui_bundle`. |
| `entity_id` | text | Owning entity ID or dotted UI key. |
| `field` | text | `name`, `description`, `subject`, `body`, `title`, `label`, `helper_text`, `error_text`, `aria_label`, `aria_description`, or owner-approved field. |
| `namespace` | text nullable | Required for UI strings and must exist in `i18n_ui_namespace_registry`. |
| `ui_key_manifest_id` | uuid nullable | Required for UI strings. |
| `is_language_neutral` | boolean | True for identifiers or brands that should not translate by default. |
| `created_by_actor_id` | uuid | Required. |
| `created_at`, `updated_at` | timestamptz | Required. |

Unique indexes:

- Platform-global: `(content_type, entity_type, entity_id, field, namespace)` where `scope = platform_global` and `tenant_id IS NULL`.
- Tenant override: `(tenant_id, content_type, entity_type, entity_id, field, namespace)` where `scope = tenant_override`.

### `i18n_string_version`

| Field | Type | Required constraints |
|---|---|---|
| `version_id` | uuid PK | Stable ID. |
| `key_id` | uuid FK | References `i18n_string_key`. |
| `locale` | text FK | References `i18n_locale`. |
| `source_locale` | text nullable | Required for non-English values unless language-neutral; must be `en-IN`. |
| `source_version_id` | uuid nullable | Required for non-English values unless language-neutral. |
| `value` | text | Valid UTF-8, NFC-normalized, non-empty unless field allows empty. |
| `icu_placeholders_hash` | text nullable | Required for UI and notification strings. |
| `variable_schema_hash` | text nullable | Required for notification template strings. |
| `source` | enum | `human`, `imported`, `system_seeded`. AI-generated sources are not accepted in V2-041. |
| `status` | enum | `draft`, `in_review`, `approved`, `published`, `rejected`, `archived`. |
| `version_no` | bigint | Monotonic per `(key_id, locale)`. |
| `reviewed_by_actor_id` | uuid nullable | Required when approved. |
| `reviewed_at` | timestamptz nullable | Required when approved. |
| `created_by_actor_id` | uuid | Required. |
| `created_at`, `updated_at` | timestamptz | Required. |

Constraints:

- Published rows are immutable and remain historical evidence.
- More than one published string version may exist for a key/locale over time.
- Active serving is determined only by `i18n_content_pointer` selecting an immutable content release.
- Non-English publish requires current `en-IN` source reference unless `is_language_neutral = true`.
- Draft, in-review, approved, rejected, and archived rows are never customer-serving.

### `i18n_publish_batch`

| Field | Type | Required constraints |
|---|---|---|
| `publish_batch_id` | uuid PK | Stable ID. |
| `operation` | enum | `publish` or `rollback`. |
| `scope` | enum | `platform_global` or `tenant_override`. |
| `tenant_id` | uuid nullable | Required for tenant override batches. |
| `locale` | text FK | Required. |
| `content_type` | enum | Required. |
| `status` | enum | `draft`, `validating`, `ready`, `publishing`, `published`, `failed`, `rolled_back`. |
| `target_version_ids` | uuid[] | Approved versions for publish; empty for pointer rollback. |
| `restore_content_version` | bigint nullable | Required when `operation = rollback`. |
| `previous_content_version` | bigint nullable | Filled during publish or rollback. |
| `new_content_version` | bigint nullable | Filled during publish. Null for pointer rollback. |
| `reason` | text | Required for publish and rollback. |
| `incident_id` | text nullable | Required for emergency rollback. |
| `idempotency_key_hash` | text | Required for create, publish, and rollback mutations. |
| `created_by_actor_id` | uuid | Required. |
| `published_by_actor_id` | uuid nullable | Required when published or rolled back. |
| `created_at`, `published_at`, `updated_at` | timestamptz | Required as state allows. |

Publish is atomic per `(scope, tenant_id, locale, content_type)`: all target versions become part of a new immutable release or none do.

### `i18n_content_release`

| Field | Type | Required constraints |
|---|---|---|
| `content_release_id` | uuid PK | Stable ID. |
| `scope` | enum | `platform_global` or `tenant_override`. |
| `tenant_id` | uuid nullable | Required for tenant content. |
| `locale` | text | Required. |
| `content_type` | enum | Required. |
| `content_version` | bigint | Monotonic per `(scope, tenant_id, locale, content_type)`. |
| `publish_batch_id` | uuid | Batch that created this release. |
| `release_hash` | text | SHA-256 of sorted release items. |
| `created_at` | timestamptz | Required. |

### `i18n_content_release_item`

| Field | Type | Required constraints |
|---|---|---|
| `content_release_id` | uuid FK | Required. |
| `key_id` | uuid FK | Required. |
| `version_id` | uuid FK | Must reference a published `i18n_string_version`. |
| `locale` | text | Must match release locale. |

Primary key: `(content_release_id, key_id)`.

### `i18n_content_pointer`

| Field | Type | Required constraints |
|---|---|---|
| `scope` | enum | `platform_global` or `tenant_override`. |
| `tenant_id` | uuid nullable | Required for tenant content. |
| `locale` | text | Required. |
| `content_type` | enum | Required. |
| `active_content_version` | bigint | Points to `i18n_content_release`. |
| `active_content_release_id` | uuid | Current release ID. |
| `active_publish_batch_id` | uuid | Batch that last changed the pointer. |
| `previous_content_version` | bigint nullable | Filled for rollback and observability. |
| `pointer_version` | bigint | Optimistic concurrency. |
| `updated_at` | timestamptz | Required. |

Primary key: `(scope, tenant_id, locale, content_type)`, with null tenant handled by the implementation's standard unique-key pattern.

### `notification_template_registration`

| Field | Type | Required constraints |
|---|---|---|
| `registration_id` | uuid PK | Stable ID. |
| `tenant_id` | uuid nullable | Null for platform default; tenant override only where policy permits. |
| `template_key` | text | Logical key owned by V2-011. |
| `template_version` | bigint | Logical template version. |
| `channel` | enum | `sms`, `whatsapp`, `email`, `push`, `voice`. |
| `locale` | text FK | Required. |
| `provider` | enum | `msg91`, `twilio`, `mailgun`, `fcm`, `internal`. |
| `provider_template_id` | text nullable | Required for providers that use approved templates. |
| `sender_id` | text nullable | Required for SMS where applicable. |
| `principal_entity_id` | text nullable | Required for DLT SMS registrations where applicable. |
| `approval_id` | uuid nullable | Required for non-English active registration. |
| `approval_evidence_upload_id` | uuid nullable | Upload evidence reference from V2-029 when required. |
| `status` | enum | `draft`, `active`, `suspended`, `expired`. |
| `approved_at` | timestamptz nullable | Required for active registrations that require approval. |
| `version` | bigint | Optimistic concurrency. |
| `created_at`, `updated_at` | timestamptz | Required. |

Only one active registration is allowed per `(tenant_id, template_key, template_version, channel, locale, provider)`.

### `i18n_bundle_manifest`

| Field | Type | Required constraints |
|---|---|---|
| `bundle_id` | uuid PK | Stable ID. |
| `surface` | enum | `customer-app`, `operator-dashboard`, `admin-dashboard`, `owner-portal`, `onboarding-wizard`, `service-email`. |
| `locale` | text FK | Required. |
| `namespace` | text FK | Required. |
| `content_version` | bigint | Required. |
| `bundle_hash` | text | SHA-256 of canonical bundle content. |
| `required_key_manifest_hash` | text | Must match namespace registry at generation time. |
| `storage_uri` | text nullable | Required if persisted as an artifact. |
| `status` | enum | `generating`, `ready`, `failed`, `superseded`. |
| `failure_code` | text nullable | Required when failed. |
| `generated_at` | timestamptz nullable | Required for ready bundles. |

### `i18n_missing_translation_observation`

| Field | Type | Required constraints |
|---|---|---|
| `observation_id` | uuid PK | Stable ID. |
| `tenant_id` | uuid nullable | Null for platform-global anonymous contexts. |
| `surface` | enum | `catalog_api`, `search`, `notification`, `ui_bundle`, `admin_preview`. |
| `content_type` | enum | Required. |
| `key_id` | uuid nullable | Null only when the key cannot be resolved. |
| `entity_type`, `entity_id`, `field` | text | Required when key is null. |
| `requested_locale` | text | Required. |
| `served_locale` | text | Required. |
| `hit_count` | bigint | Aggregated count. |
| `first_seen_at`, `last_seen_at` | timestamptz | Required. |

Observations are aggregated by tenant, surface, content type, key, requested locale, and served locale. They must not include user IDs, order IDs, addresses, phone numbers, email addresses, or rendered notification bodies.

## Fallback Rules

Locale resolution order:

1. Explicit URL or deep-link `lang`.
2. Authenticated user preference.
3. `Accept-Language`.
4. Tenant default locale.
5. Platform default `en-IN`.

Behavior:

- Reads may resolve unsupported English variants such as `en-US` to `en-IN`.
- Preference writes must reject unsupported, disabled, or not-customer-serving locales with `422 i18n.locale_unsupported`.
- Catalog and UI bundle fallback is per field or key to `en-IN` when policy is `fallback_to_en`.
- Notification fallback defaults to strict. Transactional fallback to `en-IN` is allowed only when tenant policy, template class, recipient consent requirements, and product/legal approval allow it.
- Marketing notification fallback requires recipient consent to the served locale and tenant policy approval.
- Invoice or invoice-adjacent legal copy must follow V2-040 and product/legal approval.
- Production requests cannot use `i18n_locale_test_context`.

## Translation Workflow

String version state machine:

- `draft -> in_review`
- `in_review -> approved`
- `in_review -> rejected`
- `approved -> published` only inside a successful publish transaction
- `draft`, `approved`, or `rejected -> archived` when retention policy permits

Forbidden:

- `draft -> published`
- `published -> draft`, `published -> approved`, or `published -> archived` without V2-052 archival authority
- Reactivating or editing historical published rows during rollback
- Publishing non-English strings without current `en-IN` source reference, unless language-neutral
- Publishing ICU placeholder mismatches
- Publishing notification templates without required variable schema compatibility
- Publishing provider-dispatched non-English notification templates without active provider registration when fallback is strict
- Accepting AI-generated or machine-translated values in V2-041 implementation scope

Publish batch workflow:

1. Create draft batch from approved versions.
2. Validate locale status, tenant policy, source references, UI key manifest completeness, accessibility metadata, ICU placeholders, duplicate keys, ownership, provider coverage, expected pointer version, and retention registration status.
3. Commit a new immutable content release, release items, pointer update, string status changes from `approved` to `published`, audit log, and outbox event in one transaction.
4. Emit outbox events only after commit.
5. Generate bundles, invalidate caches, enqueue search projection, and reconcile notification registration asynchronously.

Pointer-based rollback workflow:

1. Operator calls rollback with `restore_content_version`, expected `pointer_version`, reason, and incident ID when applicable.
2. Service validates the release exists, is retained, belongs to the same scope/tenant/locale/content type, and is not blocked by retention/legal hold disposal.
3. Service updates only `i18n_content_pointer` to the retained release inside one transaction and writes rollback audit.
4. Service does not change historical `i18n_string_version.status` values.
5. Service emits `i18n.content_version_rolled_back.v1`, invalidates caches, regenerates affected bundles, re-enqueues search projection, and reconciles notification coverage.

## Global Locale Approval And Enablement Workflow

Global locale state changes are state-changing protected actions.

Allowed transitions:

- `registered/not_required -> pending` for launch default confirmation only.
- `registered/pending -> approved` after product/legal evidence and reviewer assignment.
- `approved -> enabled_for_customer_serving=true` only after rollout checklist, provider coverage where required, V2-051/V2-052 registration evidence, dashboard checks, and rollback drill.
- `enabled_for_customer_serving=true -> false` via revocation, expiry, emergency disablement, or rollout failure.
- `enabled -> disabled` only when no production tenant policy currently enables the locale, unless emergency disablement is used.

Approval evidence lifecycle:

- Evidence must be uploaded through V2-029 and referenced by `i18n_locale_approval.evidence_upload_id`.
- Evidence must classify content scope, locale, approver group, affected surfaces, provider coverage if applicable, and expiry policy.
- Approval cannot be self-approved by the author of the translated copy when two-person review applies.
- Revocation is immediate for future serving and must not delete historical content, audit, or evidence pointers.
- Expired approvals must automatically disable customer serving for the affected locale or template coverage before new production renders.

Emergency disablement:

- Requires `i18n.locale.emergency_disable`, case ID, reason, step-up token where V2-026 requires it, and support/on-call notification.
- Sets `enabled_for_customer_serving=false`, records `serving_disabled_reason`, blocks tenant policy additions, forces resolver fallback to `en-IN`, and emits state-change events.
- Existing published content remains retained for audit and rollback analysis.

## Tenant And Global Ownership

- Platform-global content is readable by tenant contexts but writable only by platform localization capabilities.
- Tenant-owned overrides are RLS-protected and require tenant capability.
- Tenant overrides resolve only at display/render time.
- Tenant overrides cannot change canonical commerce, order, invoice, stock, price, or audit facts.
- Platform admins can inspect tenant-owned localized content values only through break-glass with case ID, reason, step-up, short session, redacted default view, and immutable audit.
- Support can view status, locale, content version, failure code, approval status, and cache/projection health without break-glass. Support cannot view localized body values or rendered notification bodies without break-glass.

## UI Key Extraction And Bundle Completeness

Canonical UI key workflow:

1. Each consuming UI spec owns source extraction for its namespaces.
2. CI emits a sorted key manifest with namespace, surface, field type, owner, ICU placeholders, accessibility metadata, and required/optional status.
3. Localization service imports the manifest through an admin endpoint and updates `i18n_ui_namespace_registry` and `i18n_ui_key_manifest`.
4. Bundle generation reads required keys only from the manifest and published content releases.
5. A production bundle is `ready` only when every `required_for_bundle=true` key is present for `en-IN`; non-English bundles may fall back key-by-key to `en-IN` only when policy allows.
6. Missing required `en-IN` keys fail the bundle with `i18n.ui_key_manifest_incomplete` and block rollout.

Bundle failure behavior:

- Customer-facing production views must never show raw keys.
- If a non-English bundle is incomplete and fallback is allowed, the API returns `served_locale` per key and records fallback observations.
- If fallback is strict, the API returns `409 i18n.bundle_incomplete` and the consuming surface must use the previous ready bundle.
- Developer/test builds may expose raw keys only when a non-production build flag is active.

## Accessibility Requirements

Localized UI strings must preserve accessibility semantics:

- Actionable controls must have localized accessible names, not only visual labels.
- `aria_label`, `aria_description`, status messages, validation errors, empty states, and focus announcements are first-class UI string fields.
- ICU placeholders must preserve screen reader order and cannot remove required variable labels.
- Text expansion must be validated against the manifest's expansion factor for each surface and breakpoint.
- Truncation is forbidden for error messages, legal consent text, price-impacting copy, and primary action labels. Other truncation must include an accessible full label.
- Font/script support must render Malayalam, Devanagari, Kannada, and Tamil test strings without tofu boxes before enabling each locale.
- Fallback display must expose the served locale in metadata but must not add user-visible debug text.
- Focus order and focus retention must not change when switching locale or falling back.

## Cache And Versioning

Cache keys must include:

- Tenant ID or `global`.
- Surface.
- Locale.
- Namespace when applicable.
- Content type.
- Active content version.
- Required key manifest hash for UI bundles.

Response metadata must include:

- `requested_locale`
- `served_locale`
- `content_version`
- `content_release_id`
- `fallback_fields` or `fallback_keys` when fallback occurs
- `bundle_hash` for UI bundles
- `ETag` for cacheable bundle responses
- `correlation_id`

Cache invalidation must reach API nodes within 60 seconds. Delayed invalidation continues serving the prior published content version and raises lag metrics. If lag exceeds rollback thresholds, automated rollback actions in the rollout section apply.

## API Contract

All endpoints use `/v1`, V2-004 tenant context, V2-050 error envelopes, cursor pagination for lists, idempotency keys for mutations, expected versions for updates, and correlation IDs.

Common headers:

| Header | Required when | Rule |
|---|---|---|
| `Authorization` | Bearer-required endpoints | Actor identity and capability source. |
| `X-Tenant-Id` | Tenant-scoped public, bearer, and operator endpoints | Must match tenant context and RLS. |
| `X-Correlation-Id` | All endpoints | Generated when absent; returned in response and logs. |
| `Idempotency-Key` | POST/PATCH state-changing requests | Stored and replayed only by V2-004 shared `idempotency_record` with server canonical `request_hash` and V2-004 retention; actor, tenant, route, and body-derived digests are non-authoritative audit metadata only. |
| `If-Match` | PATCH and state transitions | Contains current resource version or pointer version; body `expected_version` must match when both are present. |

Validation order for every state-changing endpoint:

1. Resolve route and tenant context without leaking cross-tenant existence.
2. Authenticate actor and load capabilities.
3. Validate `Idempotency-Key` through V2-004 shared `idempotency_record`; replay only a matching completed response by canonical `request_hash`.
4. Parse request schema and reject unknown write fields.
5. Load resource under RLS and return `404 not_found` or `403 authz.denied` according to V2-050 no-leak rules.
6. Validate `If-Match` and body `expected_version`.
7. Validate state-machine transition, locale status, approval evidence, source references, ICU placeholders, provider coverage, UI key manifest, and retention registration.
8. Commit DB mutation, audit event, and outbox row atomically.
9. Return response with resource version and correlation ID.

### Error Mapping

| Condition | HTTP | Error code | Safe detail |
|---|---|---|---|
| Unsupported or disabled locale | 422 | `i18n.locale_unsupported` | Requested locale is not available for this tenant. |
| Locale registered but not customer-serving | 403 | `i18n.locale_not_enabled` | Locale is not enabled for customer serving. |
| Missing or stale expected version | 409 | `version.conflict` | Reload resource and retry. |
| Missing idempotency key | 400 | `idempotency.required` | Mutation requires `Idempotency-Key`. |
| ICU placeholder mismatch | 422 | `i18n.placeholder_mismatch` | Translation placeholders differ from source. |
| Source version missing | 422 | `i18n.source_version_required` | Non-English value requires `en-IN` source version. |
| UI required key missing | 409 | `i18n.ui_key_manifest_incomplete` | Required bundle key is missing. |
| Provider registration missing | 409 | `i18n.notification_template_missing` | Required provider registration is missing. |
| Approval evidence missing or revoked | 409 | `i18n.locale_approval_required` | Approval evidence is not active. |
| Retention registry not bound | 409 | `i18n.retention_binding_missing` | Production action blocked until retention binding exists. |

Error example:

```json
{
  "error": {
    "code": "i18n.locale_not_enabled",
    "message": "Locale is not enabled for customer serving.",
    "safe_detail": "Choose another supported locale.",
    "correlation_id": "corr_01HY..."
  }
}
```

### Locale And Preference APIs

| Method | Path | Auth | Request schema | Response schema | Errors |
|---|---|---|---|---|---|
| `GET` | `/v1/i18n/locales` | Public tenant context or bearer | Query: `surface`, `include_disabled=false`, `serving_context.environment=production` by default. | `{locales:[{locale,native_name,status,enabled_for_customer_serving,is_platform_default,fallback_locale}], default_locale, tenant_enabled_locales, registry_version}` | `authz.denied`, `i18n.retention_binding_missing` for production closeout checks. |
| `POST` | `/v1/i18n/resolve-locale` | Public tenant context or bearer | Body: `{requested_locale, surface, namespace?, content_types[], serving_context:{environment,test_context_id?}}`. Idempotency not required because read-only. | `{requested_locale, resolved_locale, fallback_locale, fallback_reason, tenant_id, content_versions:{content_type:version}, content_release_ids:{content_type:id}, test_context_id?}` | `i18n.locale_unsupported`, `i18n.locale_not_enabled`, `i18n.test_context_required`. |
| `GET` | `/v1/me/preferences/locale` | Customer bearer | None. | `{stored_locale, effective_locale, tenant_default_locale, supported_locales, version}` | `authz.denied`. |
| `PATCH` | `/v1/me/preferences/locale` | Customer bearer | Headers: `Idempotency-Key`, `If-Match`. Body: `{locale, expected_version, user_confirmed:true}`. | `{stored_locale, effective_locale, version, updated_at}` | `idempotency.required`, `version.conflict`, `i18n.locale_unsupported`, `i18n.locale_not_enabled`. |

Preference write example:

```json
{
  "locale": "ml-IN",
  "expected_version": 7,
  "user_confirmed": true
}
```

Customer locale preference changes require explicit user confirmation. Deep links, campaigns, QR links, and notification links must not silently mutate locale preference.

### Bundle APIs

| Method | Path | Auth | Request schema | Response schema | Errors |
|---|---|---|---|---|---|
| `GET` | `/v1/i18n/bundles/{surface}/{locale}` | Public tenant context or bearer as surface requires | Path: `surface`, `locale`. Query: `namespace`, `content_version?`. Headers: `If-None-Match?`. | `{surface, namespace, requested_locale, served_locale, content_version, content_release_id, bundle_hash, required_key_manifest_hash, messages:{key:value}, fallback_keys:[key], generated_at}` plus `ETag`. | `i18n.locale_not_enabled`, `i18n.bundle_incomplete`, `not_found`. |

Bundle response example:

```json
{
  "surface": "customer-app",
  "namespace": "customer.checkout",
  "requested_locale": "ml-IN",
  "served_locale": "ml-IN",
  "content_version": 42,
  "content_release_id": "6fd4f4c8-2d4f-466d-90c9-31a973f08df0",
  "bundle_hash": "sha256:...",
  "required_key_manifest_hash": "sha256:...",
  "messages": {
    "checkout.place_order": "Place order"
  },
  "fallback_keys": []
}
```

### Global Locale Registry Admin APIs

| Method | Path | Capability | Request schema | Response schema | Audit event |
|---|---|---|---|---|---|
| `GET` | `/v1/admin/i18n/locales` | `i18n.locale.read` | Query: `status?`, `enabled_for_customer_serving?`, cursor. | `{locales:[i18n_locale], next_cursor}` | none |
| `PATCH` | `/v1/admin/i18n/locales/{locale}` | `i18n.locale.registry.write` | Headers: `Idempotency-Key`, `If-Match`. Body: `{status?, native_name?, english_name?, expected_version, reason}`. | `{locale, status, version, updated_at}` | `i18n.locale_registry.updated` |
| `POST` | `/v1/admin/i18n/locales/{locale}/approval-submissions` | `i18n.locale.approval.submit` | Headers: `Idempotency-Key`. Body: `{approval_type, scope, tenant_id?, template_key?, channel?, provider?, evidence_upload_id, approver_group, reason}`. | `{approval_id, status:"submitted", version}` | `i18n.locale_approval.submitted` |
| `POST` | `/v1/admin/i18n/locale-approvals/{approval_id}/approve` | `i18n.locale.approval.approve` | Headers: `Idempotency-Key`, `If-Match`. Body: `{expected_version, approval_notes, expires_at?}`. | `{approval_id, status:"approved", version}` | `i18n.locale_approval.approved` |
| `POST` | `/v1/admin/i18n/locale-approvals/{approval_id}/reject` | `i18n.locale.approval.approve` | Headers: `Idempotency-Key`, `If-Match`. Body: `{expected_version, rejection_reason}`. | `{approval_id, status:"rejected", version}` | `i18n.locale_approval.rejected` |
| `POST` | `/v1/admin/i18n/locale-approvals/{approval_id}/revoke` | `i18n.locale.approval.revoke` | Headers: `Idempotency-Key`, `If-Match`. Body: `{expected_version, revocation_reason, disable_customer_serving:true}`. | `{approval_id, status:"revoked", affected_locale, customer_serving:false}` | `i18n.locale_approval.revoked` |
| `POST` | `/v1/admin/i18n/locales/{locale}/enable-customer-serving` | `i18n.locale.customer_serving.write` | Headers: `Idempotency-Key`, `If-Match`. Body: `{approval_id, expected_version, rollout_checklist_id, provider_coverage_snapshot_id?, rollback_drill_id, reason}`. | `{locale, enabled_for_customer_serving:true, version}` | `i18n.locale_customer_serving.enabled` |
| `POST` | `/v1/admin/i18n/locales/{locale}/emergency-disable` | `i18n.locale.emergency_disable` | Headers: `Idempotency-Key`, `If-Match`. Body: `{expected_version, incident_id, reason, disable_tenant_policies:true}`. | `{locale, enabled_for_customer_serving:false, status, version}` | `i18n.locale_customer_serving.emergency_disabled` |

`enable-customer-serving` validation order adds: approval active, approval not expired, product/legal roster active, provider coverage matrix passing for tenant/channel/locale where notifications are enabled, dashboards green, rollback drill passed, and V2-051/V2-052 registrations accepted.

### Admin Translation APIs

| Method | Path | Capability | Request schema | Response schema | Errors |
|---|---|---|---|---|---|
| `GET` | `/v1/admin/i18n/strings` | `i18n.string.read` | Query: `scope`, `tenant_id?`, `content_type?`, `locale?`, `status?`, `namespace?`, cursor. | `{strings:[{key,string_versions[]}], next_cursor}` | `authz.denied`. |
| `POST` | `/v1/admin/i18n/strings` | `i18n.global_string.write` or `i18n.tenant_string.write` | Headers: `Idempotency-Key`. Body: `{scope, tenant_id?, content_type, entity_type, entity_id, field, namespace?, locale, value, source_locale?, source_version_id?, is_language_neutral=false, reason}`. | `{key_id, version_id, status:"draft", version_no}` | `i18n.source_version_required`, `i18n.ui_key_manifest_incomplete`, `i18n.placeholder_mismatch`. |
| `PATCH` | `/v1/admin/i18n/string-versions/{version_id}` | writer capability for scope | Headers: `Idempotency-Key`, `If-Match`. Body: `{value, expected_version_no, reason}`. | `{version_id, status, version_no, updated_at}` | `version.conflict`, `i18n.value_sanitization_failed`. |
| `POST` | `/v1/admin/i18n/string-versions/{version_id}/submit-review` | writer capability for scope | Headers: `Idempotency-Key`, `If-Match`. Body: `{expected_version_no, reviewer_group, reason}`. | `{version_id, status:"in_review"}` | `version.conflict`. |
| `POST` | `/v1/admin/i18n/string-versions/{version_id}/approve` | `i18n.string.review` | Headers: `Idempotency-Key`, `If-Match`. Body: `{expected_version_no, assignment_id, review_notes}`. | `{version_id, status:"approved", reviewed_at}` | `authz.denied`, `i18n.placeholder_mismatch`. |
| `POST` | `/v1/admin/i18n/string-versions/{version_id}/reject` | `i18n.string.review` | Headers: `Idempotency-Key`, `If-Match`. Body: `{expected_version_no, rejection_reason}`. | `{version_id, status:"rejected"}` | `authz.denied`. |
| `POST` | `/v1/admin/i18n/publish-batches` | `i18n.string.publish` | Headers: `Idempotency-Key`. Body: `{scope, tenant_id?, locale, content_type, target_version_ids[], expected_pointer_version, reason}`. | `{publish_batch_id, status:"draft"}` | `i18n.locale_not_enabled`, `i18n.source_version_required`. |
| `POST` | `/v1/admin/i18n/publish-batches/{batch_id}/validate` | `i18n.string.publish` | Headers: `Idempotency-Key`, `If-Match`. Body: `{expected_batch_version}`. | `{publish_batch_id, status:"ready", validation:{ui_keys,icu,provider_coverage,retention}}` | `i18n.ui_key_manifest_incomplete`, `i18n.notification_template_missing`. |
| `POST` | `/v1/admin/i18n/publish-batches/{batch_id}/publish` | `i18n.string.publish` | Headers: `Idempotency-Key`, `If-Match`. Body: `{expected_batch_version, expected_pointer_version, reason}`. | `{publish_batch_id, status:"published", content_version, content_release_id, pointer_version}` | `version.conflict`. |
| `POST` | `/v1/admin/i18n/publish-batches/{batch_id}/rollback` | `i18n.string.publish` | Headers: `Idempotency-Key`, `If-Match`. Body: `{restore_content_version, expected_pointer_version, reason, incident_id?}`. | `{publish_batch_id, status:"rolled_back", restored_content_version, pointer_version}` | `i18n.content_release_not_retained`, `version.conflict`. |

Create string example:

```json
{
  "scope": "platform_global",
  "content_type": "ui_string",
  "entity_type": "ui_bundle",
  "entity_id": "customer.checkout.place_order",
  "field": "button",
  "namespace": "customer.checkout",
  "locale": "en-IN",
  "value": "Place order",
  "is_language_neutral": false,
  "reason": "Seed checkout button copy"
}
```

### UI Namespace Manifest APIs

| Method | Path | Capability | Request schema | Response schema | Errors |
|---|---|---|---|---|---|
| `POST` | `/v1/admin/i18n/ui-key-manifests/import` | `i18n.ui_manifest.write` | Headers: `Idempotency-Key`. Body: `{surface, namespace, owner_spec_id, owner_team, extraction_source_ref, required_key_manifest_hash, keys:[{key,field_type,required_for_bundle,max_expansion_factor,screen_reader_required,icu_placeholders_hash?}], reason}`. | `{namespace, imported_keys, registry_version, manifest_hash}` | `i18n.ui_manifest_invalid`. |
| `GET` | `/v1/admin/i18n/ui-key-manifests/{namespace}` | `i18n.ui_manifest.read` | Query: `surface`. | `{namespace, surface, owner_spec_id, required_key_manifest_hash, keys:[...]}` | `not_found`. |

### Tenant Override APIs

Tenant override APIs use `/v1/operator/i18n/overrides`, require `i18n.tenant_string.read` or `i18n.tenant_string.write`, are tenant-RLS scoped, and are available only when `i18n.tenant_overrides.enabled` is true for the tenant.

| Method | Path | Capability | Request schema | Response schema |
|---|---|---|---|---|
| `GET` | `/v1/operator/i18n/overrides` | `i18n.tenant_string.read` | Query: `content_type?`, `locale?`, `status?`, cursor. | `{overrides:[...], next_cursor}` |
| `POST` | `/v1/operator/i18n/overrides` | `i18n.tenant_string.write` | Headers: `Idempotency-Key`. Body: `{content_type, entity_type, entity_id, field, namespace?, locale, value, source_version_id?, reason}`. | `{key_id, version_id, status:"draft"}` |
| `PATCH` | `/v1/operator/i18n/overrides/{version_id}` | `i18n.tenant_string.write` | Headers: `Idempotency-Key`, `If-Match`. Body: `{value, expected_version_no, reason}`. | `{version_id, status, version_no}` |
| `POST` | `/v1/operator/i18n/overrides/{version_id}/submit-review` | `i18n.tenant_string.write` | Headers: `Idempotency-Key`, `If-Match`. Body: `{expected_version_no, reason}`. | `{version_id, status:"in_review"}` |
| `POST` | `/v1/operator/i18n/overrides/publish-batches` | `i18n.tenant_string.publish` | Headers: `Idempotency-Key`. Body: `{locale, content_type, target_version_ids[], expected_pointer_version, reason}`. | `{publish_batch_id, status:"draft"}` |
| `POST` | `/v1/operator/i18n/overrides/publish-batches/{batch_id}/publish` | `i18n.tenant_string.publish` | Headers: `Idempotency-Key`, `If-Match`. Body: `{expected_batch_version, expected_pointer_version, reason}`. | `{content_version, content_release_id, pointer_version}` |
| `POST` | `/v1/operator/i18n/overrides/publish-batches/{batch_id}/rollback` | `i18n.tenant_string.publish` | Headers: `Idempotency-Key`, `If-Match`. Body: `{restore_content_version, expected_pointer_version, reason, incident_id?}`. | `{restored_content_version, pointer_version}` |

### Notification Registration APIs

| Method | Path | Capability | Request schema | Response schema | Errors |
|---|---|---|---|---|---|
| `GET` | `/v1/admin/i18n/notification-template-registrations` | `i18n.notification_template.read` | Query: `tenant_id?`, `template_key?`, `channel?`, `locale?`, `provider?`, `status?`, cursor. | `{registrations:[...], coverage_summary:{required,active,missing}, next_cursor}` | `authz.denied`. |
| `POST` | `/v1/admin/i18n/notification-template-registrations` | `i18n.notification_template.write` | Headers: `Idempotency-Key`. Body: `{tenant_id?, template_key, template_version, channel, locale, provider, provider_template_id?, sender_id?, principal_entity_id?, approval_id?, approval_evidence_upload_id?, reason}`. | `{registration_id, status:"draft", version}` | `i18n.locale_approval_required`. |
| `PATCH` | `/v1/admin/i18n/notification-template-registrations/{registration_id}` | `i18n.notification_template.write` | Headers: `Idempotency-Key`, `If-Match`. Body: `{provider_template_id?, sender_id?, approval_id?, expected_version, reason}`. | `{registration_id, status, version}` | `version.conflict`. |
| `POST` | `/v1/admin/i18n/notification-template-registrations/{registration_id}/activate` | `i18n.notification_template.approve` | Headers: `Idempotency-Key`, `If-Match`. Body: `{expected_version, approval_id, reason}`. | `{registration_id, status:"active", version}` | `i18n.locale_approval_required`. |
| `POST` | `/v1/admin/i18n/notification-template-registrations/{registration_id}/suspend` | `i18n.notification_template.approve` | Headers: `Idempotency-Key`, `If-Match`. Body: `{expected_version, suspension_reason}`. | `{registration_id, status:"suspended", version}` | `version.conflict`. |

### Internal Interfaces

Internal interfaces are typed service calls, not public routes. They require service identity, tenant context, correlation ID, and safe logging.

| Interface | Producer | Consumer | Request payload | Response payload | Error behavior |
|---|---|---|---|---|---|
| `resolveLocalizedField` | catalog API | localization service | `{tenant_id, entity_type, entity_id, field, requested_locale, serving_context}` | `{value, requested_locale, served_locale, content_version, fallback_applied}` | Falls back only per policy; otherwise typed error. |
| `renderNotificationTemplate` | V2-011 | localization service | `{tenant_id?, template_key, template_version, channel, requested_locale, variables, notification_class}` | `{subject?, body, requested_locale, served_locale, content_version, registration_id?, blocked_state?}` | Missing registration returns blocked payload below. |
| `generateUiBundle` | bundle worker | localization service | `{surface, namespace, locale, content_version, required_key_manifest_hash}` | `{bundle_id, bundle_hash, status}` | Failure records manifest row and alert metric. |
| `enqueueSearchLocalizationProjection` | localization service | V2-018 | `{content_type, entity_ids[], locale, content_version, content_release_id}` | `{accepted:true, projection_job_id}` | Retry with idempotency key. |

V2-011 blocked-state payload:

```json
{
  "state": "blocked",
  "reason_code": "i18n.notification_template_missing",
  "tenant_id": "tenant_123",
  "template_key": "order.confirmed",
  "template_version": 3,
  "channel": "whatsapp",
  "requested_locale": "ml-IN",
  "fallback_allowed": false,
  "required_registration": {
    "locale": "ml-IN",
    "provider": "msg91"
  },
  "correlation_id": "corr_01HY..."
}
```

## Catalog And Search Integration

- Product/category localized values are stored in V2-041 and linked to canonical V2-024 entity IDs.
- Publish of product/category strings emits `i18n.search_projection_requested.v1`.
- V2-018 consumes projection events and builds derived localized search fields.
- Search index lag must be observable.
- Catalog API responses remain authoritative and include content version metadata.
- Checkout, invoice, and audit flows must not use search documents as localization source of truth.

## Notification Integration

- Notification templates are logical keys with versioned localized subject/body fields.
- Localized template variants must match the source variable schema.
- Provider registrations are tracked per template key, template version, channel, locale, provider, and tenant scope.
- Rendering persists requested locale, served locale, template version, provider registration ID, content version, variable names, and blocked-state reason when applicable.
- Render logs must not persist rendered customer bodies, phone numbers, email addresses, addresses, order line items, or free-text variables.
- If registration is missing and fallback is not approved, rendering fails closed with `i18n.notification_template_missing` and hands the blocked-state payload to V2-011.
- Non-English provider-dispatched production notifications require product/legal approval, active provider registration, and passing provider coverage matrix.

Provider coverage matrix:

| Dimension | Required before non-English serving |
|---|---|
| Tenant | Global default row or tenant-specific row must match serving scope. |
| Template | Every V2-011 production template key and version enabled for the tenant. |
| Channel | Every enabled channel for that template and tenant. |
| Locale | Requested non-English locale. |
| Provider | Active provider configured for tenant/channel. |
| Evidence | Active approval ID and V2-029 evidence pointer where provider approval is required. |
| Failure threshold | Any missing required row blocks enablement and canary promotion. |

## UI Bundle Integration

- UI strings use ICU MessageFormat.
- Bundles are deterministic from active content releases and bundle manifest version.
- Partial non-English bundles fall back key-by-key to `en-IN` when policy allows.
- Customer-facing production views must not show raw string keys.
- Bundle responses use ETags and content version metadata.
- Accessibility metadata from `i18n_ui_key_manifest` is part of bundle readiness.

## Missing Translation Behavior

- Fallback reads emit `i18n_fallback_hits_total` and create or update aggregated missing translation observations.
- Observations must not include user IDs, session IDs, order IDs, addresses, phone numbers, email addresses, raw notification bodies, or free-text variables.
- Digest jobs create prioritized review tasks using hit count, surface, locale, content type, and last seen time.
- Launch-required locale fallback above threshold is an alert. At launch, only `en-IN` is launch-required.

## Background Jobs

| Job | Trigger | Idempotency key | Recovery |
|---|---|---|---|
| `i18n_publish_outbox_dispatch` | Publish or pointer rollback commit | outbox event ID | Replay event after reason capture. |
| `i18n_ui_bundle_generate` | Content version published or pointer rollback | `surface:namespace:locale:content_version:manifest_hash` | Regenerate; serve previous ready bundle while failed. |
| `i18n_search_projection_enqueue` | Catalog/category publish or pointer rollback | `entity_id:locale:content_version` | Re-enqueue after index health check. |
| `i18n_missing_translation_digest` | Daily tenant-local schedule | `tenant_id:date` | Re-run for date range. |
| `i18n_notification_registration_reconcile` | Daily and on template publish | `template_key:channel:locale:date` | Create blocking review tasks for missing required templates. |
| `i18n_approval_expiry_sweeper` | Hourly | `approval_id:expires_at` | Disable affected serving scope and emit state-change event. |

No AI suggestion job, AI flag, AI source enum, or runtime machine-translation path is in scope for V2-041.

## Roles, Permissions, And Audit

| Action | Capability | Denied examples | Required controls | Audit event |
|---|---|---|---|---|
| Read enabled locale registry | public tenant context or `i18n.locale.read` | Unknown tenant for tenant policy | Rate limit, safe fields only | none for public read |
| Update global locale metadata | `i18n.locale.registry.write` | Translator, tenant owner, customer | Expected version, reason, idempotency | `i18n.locale_registry.updated` |
| Submit locale approval evidence | `i18n.locale.approval.submit` | Customer, unassigned tenant actor | Evidence upload, approver group, reason | `i18n.locale_approval.submitted` |
| Approve/reject locale approval | `i18n.locale.approval.approve` | Submitter self-approving when two-person applies | Assignment, expected version, reason | `i18n.locale_approval.approved` or `.rejected` |
| Revoke locale approval | `i18n.locale.approval.revoke` | Translator, support without case | Reason, expected version, disable serving | `i18n.locale_approval.revoked` |
| Enable customer serving | `i18n.locale.customer_serving.write` | Product/legal reviewer alone, translator | Approval, rollout checklist, provider coverage, rollback drill | `i18n.locale_customer_serving.enabled` |
| Emergency disable locale | `i18n.locale.emergency_disable` | Tenant owner, support without incident | Incident, reason, step-up where required | `i18n.locale_customer_serving.emergency_disabled` |
| Update tenant locale policy | `i18n.tenant_locale_policy.write` | Customer, cross-tenant owner | Expected version, reason, RLS | `i18n.tenant_locale_policy.updated` |
| Set own locale preference | `user.preference.write` | Other customers, staff acting as customer | Expected version, explicit confirmation | `i18n.user_locale.updated` |
| Import UI key manifest | `i18n.ui_manifest.write` | Translator-only, customer | Idempotency, owner spec, manifest hash | `i18n.ui_manifest.imported` |
| Create platform-global string | `i18n.global_string.write` | Tenant owner, customer | Idempotency, source validation | `i18n.string.drafted` |
| Create tenant override string | `i18n.tenant_string.write` | Cross-tenant actor, customer | RLS, idempotency, override flag | `i18n.tenant_string.drafted` |
| Approve translation | `i18n.string.review` | Unassigned reviewer, sole author when two-person applies | Reviewer assignment | `i18n.string.approved` |
| Reject translation | `i18n.string.review` | Unassigned reviewer, cross-tenant actor | Reason required | `i18n.string.rejected` |
| Publish batch | `i18n.string.publish` | Translator-only, tenant publisher for global content | Idempotency, expected pointer version, reason, step-up for notification templates | `i18n.publish_batch.published` |
| Roll back batch pointer | `i18n.string.publish` | Support without incident, tenant actor for global batch | Expected pointer version, reason or incident | `i18n.publish_batch.rolled_back` |
| Register provider template | `i18n.notification_template.write` | Translator-only | Evidence upload, expected version | `i18n.notification_registration.created` |
| Activate or suspend registration | `i18n.notification_template.approve` | Writer-only, customer | Reason, expected version, step-up for launch-required templates | `i18n.notification_registration.state_changed` |
| Replay localization job | `i18n.job.replay` | Tenant owner, support without capability | Reason, object reload, job scope check | `i18n.job.replayed` |
| Break-glass tenant content read | `i18n.break_glass.read` | Platform admin without case, all tenant actors | Case ID, reason, step-up, short session | `i18n.break_glass.read` |

Audit payloads must include actor ID, tenant ID where applicable, locale, content type, object ID, expected version, previous state, new state, reason, correlation ID, and safe evidence pointers. Audit payloads must not include full localized values, rendered notification bodies, customer identifiers beyond safe IDs, or free-text variables.

## Events, Metrics, And Flags

All events must be registered in V2-051 before production. Producers must use outbox after DB commit. Consumers must be idempotent by `event_id`. Payload changes require additive-compatible `v1` fields or a new event version.

### Event Schemas

| Event | Producer | Consumers | Partition key | Idempotency key | Payload fields | Privacy |
|---|---|---|---|---|---|---|
| `i18n.locale_registry_state_changed.v1` | localization API | tenant policy service, support dashboard, analytics | `locale` | `event_id` | `event_id`, `occurred_at`, `actor_id`, `locale`, `old_status`, `new_status`, `old_enabled_for_customer_serving`, `new_enabled_for_customer_serving`, `approval_id?`, `reason_code`, `correlation_id` | No localized values or customer PII. |
| `i18n.locale_approval_state_changed.v1` | localization API | support dashboard, release checklist, analytics | `locale` | `event_id` | `event_id`, `occurred_at`, `actor_id`, `approval_id`, `locale`, `approval_type`, `scope`, `tenant_id?`, `old_status`, `new_status`, `evidence_upload_id`, `expires_at?`, `reason_code`, `correlation_id` | Evidence pointer only; no copied legal text. |
| `i18n.tenant_locale_policy_updated.v1` | localization API | customer app cache, support dashboard, analytics | `tenant_id` | `event_id` | `tenant_id`, `old_default_locale`, `new_default_locale`, `old_enabled_locales`, `new_enabled_locales`, `pointer_version`, `actor_id`, `reason_code`, `correlation_id` | Tenant ID allowed; no user PII. |
| `i18n.user_locale_preference_updated.v1` | customer preference API | customer app profile cache, analytics | `user_id_hash` | `event_id` | `user_id_hash`, `tenant_id`, `old_locale`, `new_locale`, `source:"explicit_user"`, `occurred_at`, `correlation_id` | Hash user ID; no raw user contact data. |
| `i18n.content_version_published.v1` | localization API | bundle worker, search projection worker, notification reconcile, support dashboard | `scope:tenant_id:locale:content_type` | `publish_batch_id` | `publish_batch_id`, `content_release_id`, `scope`, `tenant_id?`, `locale`, `content_type`, `content_version`, `release_hash`, `changed_key_count`, `manifest_hash?`, `actor_id`, `correlation_id` | No localized values. |
| `i18n.content_version_rolled_back.v1` | localization API | bundle worker, search projection worker, notification reconcile, support dashboard | `scope:tenant_id:locale:content_type` | `publish_batch_id` | `publish_batch_id`, `scope`, `tenant_id?`, `locale`, `content_type`, `previous_content_version`, `restored_content_version`, `content_release_id`, `incident_id?`, `actor_id`, `reason_code`, `correlation_id` | No localized values. |
| `i18n.ui_bundle_generation_requested.v1` | localization API or bundle coordinator | bundle worker | `surface:namespace:locale` | `content_release_id:namespace` | `surface`, `namespace`, `locale`, `content_version`, `content_release_id`, `required_key_manifest_hash`, `requested_at`, `correlation_id` | No values. |
| `i18n.search_projection_requested.v1` | localization API | V2-018 search projection | `content_type:locale` | `content_release_id:content_type` | `content_type`, `entity_ids`, `locale`, `content_version`, `content_release_id`, `release_hash`, `correlation_id` | Entity IDs only; no values. |
| `i18n.notification_registration_changed.v1` | localization API | V2-011, support dashboard | `tenant_id:template_key:locale` | `registration_id:version` | `registration_id`, `tenant_id?`, `template_key`, `template_version`, `channel`, `locale`, `provider`, `old_status`, `new_status`, `approval_id?`, `correlation_id` | Provider template ID may be sensitive; mask in analytics. |
| `i18n.missing_translation_digest_ready.v1` | digest job | localization review queue, support dashboard | `tenant_id:locale` | `tenant_id:locale:date` | `tenant_id?`, `surface`, `content_type`, `requested_locale`, `served_locale`, `observation_count`, `top_key_ids`, `window_start`, `window_end`, `correlation_id` | Aggregated only; no user IDs or raw values. |

### Metrics And Alerts

| Metric | Type | Labels and cardinality limits | Alert threshold | Owner |
|---|---|---|---|---|
| `i18n_locale_resolution_total` | counter | `tenant_id` capped to active tenants, `requested_locale`, `served_locale`, `surface`, `result` | `result=error` rate > 0.5% for 10 minutes in production | localization owner |
| `i18n_fallback_hits_total` | counter | `tenant_id`, `surface`, `content_type`, `requested_locale`, `served_locale`; no key label | launch-required `en-IN` fallback > 0; non-English canary fallback > 2% for 30 minutes | localization owner |
| `i18n_publish_batch_total` | counter | `scope`, `locale`, `content_type`, `result` | failed publish > 0 in production | localization owner |
| `i18n_translation_review_queue_depth` | gauge | `locale`, `content_type`, `age_bucket` | age over 7 days for launch-blocking content | localization owner |
| `i18n_cache_invalidation_lag_seconds` | histogram | `surface`, `locale`, `content_type` | p95 > 60 seconds for 10 minutes | platform owner |
| `i18n_bundle_generation_seconds` | histogram | `surface`, `namespace`, `locale`, `result` with namespace allowlist | p95 > 120 seconds or `result=failed` > 0 production | UI bundle owner |
| `i18n_search_projection_lag_seconds` | histogram | `content_type`, `locale`, `result` | p95 > 300 seconds for production catalog/category | search owner |
| `i18n_notification_template_missing_total` | counter | `tenant_id`, `template_key`, `channel`, `locale`, `provider`; template key allowlist | any production hit | notifications owner |
| `i18n_icu_validation_failure_total` | counter | `locale`, `content_type`, `field_type` | any production publish validation hit | localization owner |
| `i18n_locale_approval_state_change_total` | counter | `locale`, `approval_type`, `old_status`, `new_status` | revoked or expired active approval triggers page | product/legal owner |
| `i18n_raw_ui_key_render_total` | counter | `surface`, `namespace`, `locale` | any production hit triggers rollback | UI owner |

Metric labels must not include raw localized values, user IDs, order IDs, addresses, phone numbers, email addresses, or free-text variables.

### Dashboards And Runbooks

Dashboard: Localization Health.

Panels:

- Locale serving status by locale and tenant.
- Approval state and expiry timeline.
- Fallback rate by surface/content type.
- Raw UI key render count.
- Bundle generation success, duration, and failed manifests.
- Cache invalidation lag.
- Search projection lag.
- Notification provider coverage and missing template blocks.
- Publish and rollback history with actor, reason, and correlation ID.

Runbooks:

- `RUNBOOK-i18n-fallback-spike`: owner localization on call; first action check latest publish, cache lag, and pointer version; rollback if launch-required fallback > 0 or non-English canary threshold is breached.
- `RUNBOOK-i18n-raw-key`: owner UI on call; immediate action disable remote bundle flag for affected surface and restore previous ready bundle.
- `RUNBOOK-i18n-provider-missing`: owner notifications on call; suspend non-English notification serving for tenant/channel/locale and open provider registration task.
- `RUNBOOK-i18n-approval-revoked`: owner product/legal; emergency disable locale serving and notify support.

### Feature Flags

| Flag | Default | Scope | Owner | Rollback behavior |
|---|---|---|---|---|
| `i18n.locale_picker.enabled` | false | tenant/surface | customer app owner | Hide picker; keep stored preference. |
| `i18n.remote_ui_bundles.enabled` | false | tenant/surface | UI owner | Serve bundled `en-IN` fallback or previous ready bundle. |
| `i18n.search_localized_fields.enabled` | false | tenant | search owner | Query canonical catalog fallback only. |
| `i18n.tenant_overrides.enabled` | false | tenant | operator dashboard owner | Stop applying tenant overrides; keep rows. |
| `i18n.notification_locale_fallback.enabled` | false | tenant/channel | notifications owner | Strict-block non-English notification render. |
| `i18n.strict_missing_template_block.enabled` | true | tenant/channel | notifications owner | Fail closed when missing template coverage. |

`i18n.ai_suggestions.enabled` is intentionally not defined in V2-041.

## Security And Privacy

Authorization and isolation:

- Tenant-scoped rows use RLS and object-level authorization.
- Cross-tenant reads return no existence leaks.
- Break-glass access requires case ID, reason, step-up where required by V2-026, short session, redacted default view, and immutable audit.
- State-changing admin actions require idempotency keys, expected versions, and reason codes.

Privacy:

- Localization tables must not store rendered notification bodies with customer variables.
- Missing translation observations are aggregate records and must not include user IDs by default.
- Logs and traces may include key IDs, locale, content type, content version, and correlation ID, but not localized body values, customer contact details, or free-text variables.
- Provider template IDs and evidence upload IDs are visible only to authorized admin/support surfaces and masked in analytics.
- Locale preference is customer profile data and can only be changed by explicit user confirmation or authorized support flow defined outside V2-041.

Retention binding requirements:

| Data/artifact | Required V2-052 binding before production |
|---|---|
| `i18n_locale`, `tenant_locale_policy`, `i18n_locale_test_context` | Configuration retention class with audit preservation. |
| `i18n_locale_approval` and evidence pointers | Approval/evidence retention class with legal-hold support. |
| `i18n_string_key`, `i18n_string_version`, content releases, pointers | Localization content retention class with archival and rollback lookup rules. |
| UI bundle artifacts | Artifact retention class with superseded bundle disposal rules. |
| Missing translation observations | Aggregated analytics retention class with erasure/export exclusion decision. |
| Events and audit events | Event/audit retention class with safe-field payload list. |
| Logs/traces/metrics | Observability retention class with redaction requirements. |

Final retention durations and erasure eligibility are blocked by BD-041-002.

## Failure Modes

| Failure | Behavior | Error or state | Recovery |
|---|---|---|---|
| Unsupported locale preference write | Reject | `i18n.locale_unsupported` | User chooses supported enabled locale. |
| Disabled non-English production locale | Reject enablement or serving | `i18n.locale_not_enabled` | Record approvals and enable policy through workflow. |
| Non-production exception missing context | Reject | `i18n.test_context_required` | Create active `i18n_locale_test_context`. |
| Non-English translation lacks source | Block approval/publish | `i18n.source_version_required` | Publish `en-IN` source first. |
| ICU placeholders mismatch | Block approval/publish | `i18n.placeholder_mismatch` | Fix placeholders. |
| UI required key missing | Fail bundle and block publish where required | `i18n.ui_key_manifest_incomplete` | Import manifest or add translation. |
| Accessibility metadata missing | Fail bundle readiness | `i18n.accessibility_metadata_missing` | Add manifest metadata and rerun tests. |
| Concurrent publish conflict | One succeeds, stale batch fails | `version.conflict` | Reload pointer and create new batch. |
| Cache invalidation lag | Serve previous content version | lag metric and alert | Replay outbox, purge cache, or rollback pointer. |
| Search projection stale | Catalog remains authoritative | projection lag metric | Re-enqueue projection. |
| Bundle generation fails | Serve previous ready bundle | `i18n.bundle_generation_failed` | Regenerate or rollback pointer. |
| Notification registration missing | Fall back only if approved; else block | `i18n.notification_template_missing` | Register template or replay after policy change. |
| Approval revoked or expired | Disable affected serving scope | `i18n.locale_approval_required` | Renew approval or keep disabled. |
| Unsafe markup | Block publish for plain text fields | `i18n.value_sanitization_failed` | Sanitize or change field schema. |
| Cross-tenant override read/write | Deny without existence leak | `authz.denied` or `not_found` | Use authorized tenant context. |

## Test Plan

Unit tests:

- Locale registry validation, including single `en-IN` default.
- Global locale approval state transitions, revocation, expiry, and emergency disablement.
- Resolver precedence and disabled locale behavior.
- Non-production exception enforcement with `i18n_locale_test_context`.
- No cross-Indic fallback.
- ICU and variable schema validation.
- UI key manifest validation, required-key completeness, and namespace owner mapping.
- Accessibility metadata validation for UI keys.
- String state-machine transition guards.
- Pointer-based rollback rules that never mutate historical published rows.
- NFC normalization and unsafe markup rejection.
- Cache key construction and content pointer selection.

API contract tests:

- Golden request/response/error fixtures for every public, admin, operator, notification registration, and internal interface in this spec.
- Idempotency replay for create, update, approve, publish, rollback, activation, suspension, approval, revocation, and emergency disablement.
- `If-Match` and body `expected_version` conflict cases.
- V2-050 error envelope conformance for every listed error code.
- Validation-order tests proving auth/RLS and idempotency behavior do not leak cross-tenant existence.

Integration tests:

- RLS for tenant locale policy, test contexts, and tenant overrides.
- Platform-global readability and write restrictions.
- Atomic publish batches, content release creation, pointer updates, and pointer rollback.
- Outbox events emitted after commit only.
- Event payload schema conformance and consumer idempotency for every introduced event.
- UI bundle generation from active content pointer and published release items only.
- Search projection enqueue after catalog/category publish and rollback.
- Notification template registration lookup, coverage matrix validation, and strict fallback behavior.
- Missing translation aggregation without user PII.
- Approval evidence upload pointer validation and revocation disabling serving.
- V2-052 retention binding guard returning `i18n.retention_binding_missing` before production actions.

E2E tests:

- `en-IN` default catalog and UI bundle serve successfully after global gates are enabled in test.
- `ml-IN` staging publish uses active test context and remains blocked in production until approval.
- Missing `ml-IN` field records observation and serves `en-IN` only when policy allows.
- Notification render blocks with the V2-011 blocked-state payload when registration is missing and fallback is strict.
- Reviewer approves, publishes, and rolls back a batch via pointer restore.
- Tenant override is visible only for that tenant.
- Customer locale preference change requires explicit confirmation and rejects silent deep-link/campaign mutation.
- UI view tests for accessible names, screen reader labels, text expansion, truncation rules, font/script rendering, focus retention, and fallback display.

Permission tests:

- Positive and negative tests for every permission matrix row.
- Same-tenant actor without capability denied.
- Cross-tenant actor denied without existence leak.
- Customer denied admin, approval, registry, publish, and override actions.
- Tenant owner denied platform-global publish and global locale enablement.
- Translator denied publish and customer-serving enablement.
- Product/legal reviewer denied technical serving enablement without rollout evidence.
- Break-glass denied without case and step-up.
- Service worker denied when job scope does not match object tenant.

Migration tests:

- Forward migration creates all tables, indexes, constraints, and RLS policies.
- Seed migration creates `en-IN`, `ml-IN`, `hi-IN`, `kn-IN`, and `ta-IN` with safe defaults.
- Seed migration is idempotent.
- Backfill imports `en-IN` product/category strings with deterministic keys.
- UI namespace import migration is deterministic and rejects duplicate keys.
- Safe-disable path leaves retained `en-IN` servable through pointer.
- Partial backfill resumes without duplicate keys.

Observability tests:

- Metrics increment with allowed labels and reject high-cardinality raw key/user labels.
- Logs redact localized bodies and include correlation IDs.
- Traces include required publish, render, bundle, approval, rollback, and projection spans.
- Alert rules trigger in staging with synthetic fallback, raw key render, cache lag, bundle failure, provider missing, and approval revocation.
- Dashboard panels load from safe fields only.

Rollout tests:

- Per-tenant canary thresholds pass before tenant policy enables non-English production serving.
- Automated rollback triggers fire on raw key render, provider missing, cache lag, fallback threshold breach, bundle failure, or approval revocation.
- Release checklist fails closed when V2-051/V2-052 registration evidence is missing.

AI exclusion tests:

- API rejects `source = ai_suggested`.
- No `i18n.ai_suggestions.enabled` flag is registered by V2-041.
- No runtime machine translation path is callable from resolver, bundle, catalog, search, notification, or publish flows.

## Acceptance Criteria

- Status section does not mark V2-041 production-ready or engineering-ready while BLOCKED DECISIONS remain open.
- Locale registry and tenant locale policy migrations pass forward, resume, and safe-disable tests.
- `en-IN` is seeded as the only launch-required locale and is the only locale eligible for launch customer serving after global gates.
- `ml-IN` is seeded as registered but not production customer-serving.
- `hi-IN`, `kn-IN`, and `ta-IN` are disabled until approved.
- Resolver rejects disabled preference writes and falls back to `en-IN` for reads only where policy allows.
- Cross-Indic fallback is impossible in tests.
- Non-production locale serving requires an active test context and is impossible in production.
- Versioned translation storage enforces immutable published rows and active serving through content pointers.
- Pointer-based rollback restores prior content releases without changing historical string version statuses.
- Tenant overrides are RLS-protected and cannot affect platform-global catalog identity or commerce facts.
- Bundle API returns deterministic ICU bundles with ETags, content release IDs, manifest hashes, and fallback metadata.
- UI key namespace registry, manifest import, owner mapping, required-key completeness, and bundle failure behavior are tested.
- Accessibility tests pass for accessible names, screen reader output, text expansion, truncation rules, font/script support, focus retention, and fallback display.
- Catalog/search integration emits projection events with content version and release metadata.
- Notification rendering validates variable schema, approval state, and provider registration coverage before V2-011 handoff.
- Missing translations create aggregated observations without customer PII.
- Concrete API schema fixtures pass for every endpoint, including idempotency, expected-version, errors, and examples.
- Event schemas, metric labels, cardinality limits, dashboards, alerts, and runbooks are registered and tested.
- Global locale approval, enablement, revocation, emergency disablement, audit, support visibility, and rollback tests pass.
- Permission matrix allow/deny cases pass.
- V2-051 event registration and V2-052 retention binding evidence exist before production enablement.
- Product/legal approval roster and evidence workflow are active before any non-English locale serves production customers.
- AI suggestions and runtime machine translation are absent from V2-041 implementation scope.

## Rollout, Rollback, Monitoring, And Support

Rollout phases:

1. Register routes, flags, events, metrics, audit events, retention bindings, dashboards, and runbooks in foundation registries. This closes BD-041-001 and BD-041-002 evidence gates.
2. Ship schema migrations behind disabled serving flags.
3. Seed all locale registry rows with safe defaults and `enabled_for_customer_serving=false` except `en-IN` only when global launch gates permit.
4. Import UI namespace manifests and backfill `en-IN` product/category/UI/notification source strings.
5. Enable translation review APIs for platform localization staff only.
6. Run API, event, retention, publish, rollback, fallback, UI bundle, accessibility, search projection, and notification render tests in staging.
7. Enable `i18n.remote_ui_bundles.enabled` and `i18n.search_localized_fields.enabled` for an internal tenant.
8. Run dashboard synthetic alerts and support runbook drills.
9. Keep production tenant policies at [`en-IN`] until product/legal approval, provider coverage, retention binding, event registration, and rollback drill evidence are recorded.
10. Enable non-English production serving tenant by tenant only through `/enable-customer-serving` and tenant policy update after canary passes.

Per-tenant non-English canary success criteria:

- Duration: at least 24 hours or a release-owner-approved traffic window for low-volume tenants.
- Locale resolution error rate <= 0.5%.
- Raw UI key renders = 0.
- Launch-required `en-IN` fallback anomalies = 0.
- Non-English fallback rate <= 2% unless explicitly accepted by localization owner for staged copy gaps.
- Cache invalidation lag p95 <= 60 seconds.
- Bundle generation failure count = 0.
- Required provider coverage missing count = 0.
- Notification template missing count = 0 for enabled tenant/channel/locale.
- Support tickets tagged localization severity 1 or 2 = 0.

Automated rollback triggers:

- Any production raw UI key render.
- Any approval revocation or expiry for an enabled locale.
- Any provider coverage missing event for an enabled non-English notification path.
- Cache invalidation lag p95 > 60 seconds for 10 minutes after publish.
- Bundle generation failure for active production namespace.
- Locale resolution error rate > 0.5% for 10 minutes.
- Non-English fallback rate > 2% for 30 minutes during canary.
- Search projection lag p95 > 300 seconds for production catalog/category after publish.

Rollback actions:

- Disable `i18n.locale_picker.enabled` for affected tenant/surface when locale selection is unsafe.
- Set tenant policy back to [`en-IN`] using expected version and reason.
- Use global emergency disablement for locale-wide legal/provider issues.
- Disable `i18n.search_localized_fields.enabled`.
- Disable `i18n.remote_ui_bundles.enabled` or restore previous ready bundle.
- Disable `i18n.tenant_overrides.enabled` if tenant overrides caused the incident.
- Roll back the content pointer to a retained prior content release.
- Re-enqueue search projection and bundle generation after pointer rollback.
- Keep audit, idempotency records, published rows, content releases, provider registrations, evidence pointers, and observations intact.
- Open support incident, link correlation IDs, and record customer/operator communication decision.

Support visibility:

- Support dashboard shows locale status, tenant enabled locales, current content version, latest publish/rollback actor, approval status, provider coverage, bundle status, cache lag, fallback rate, and open incidents.
- Default support view masks localized values and provider template IDs.
- Break-glass value inspection requires `i18n.break_glass.read`.
- Support runbooks must include first response SLA, escalation owner, rollback owner, and product/legal contact for approval incidents.

## Remaining Gates

These gates block production enablement and, where stated in BLOCKED DECISIONS, engineering start:

- BD-041-001 foundation registry acceptance for APIs, flags, routes, events, metrics, audit, and retention bindings.
- BD-041-002 retention durations, archival, legal hold, export, erasure, and disposal eligibility.
- BD-041-003 product/legal approval authority roster.
- V2-040 confirmation before localized invoice legal copy is served.
- V2-011 provider registration coverage before non-English provider-dispatched notifications.
- V2-018/V2-024 production consumption for localized search/catalog projection.
- V2-051 event registry and V2-052 retention registration before production closeout.
