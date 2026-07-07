spec_id: V2-065
title: TallyConnector Live Local Agent Order Writeback
contract_status: Accepted for local/default-off implementation and build-start only
production_enablement_status: Blocked until production gates pass

# V2-065: TallyConnector Live Local Agent Order Writeback

## Status

| Field | Value |
|---|---|
| spec_id | V2-065 |
| contract_status | Accepted for local/default-off implementation and build-start only |
| implementation_status | Local/default-off build-start may implement only the post-commit sales-voucher writeback lane and minimal support/pairing health verification; production remains disabled |
| production_enablement_status | Blocked until production gates pass |
| owner | Integrations with Security, SRE, Product, Finance/GST/Legal, Support, and Notifications reviewers |
| default_posture | Default-off, tenant-scoped, fail-closed |
| current_scope_boundary | Narrow Tally local-agent order writeback only after Zapna order commit |

V2-065 is not production enablement. It accepts a local/default-off build-start contract lane only. Runtime flags, routes, events, capabilities, write commands, installers, fork usage, dashboard claims, and tenant rollout must remain default-off and production-blocked until every required production gate below has approved evidence.

## Summary

V2-065 narrowly reopens local Tally integration for merchants who opt into a Zapna-owned TallyConnector local agent, for default-off local implementation only. It does not reopen generic BYO ERP writeback. Zapna remains online commerce authority. After order commit, Zapna creates an idempotent command for the merchant-local agent to create one controlled Tally sales-voucher transaction that reduces Tally stock.

## Non-Goals

- No Tally_sync usage.
- No public Tally endpoint.
- No direct ERPNext/Odoo/vendor cloud APIs.
- No generic BYO ERP writeback.
- No connector marketplace/catalog.
- No live ERP lookup during cart, reservation, payment, or checkout decisioning.
- No company list, stock-item list, current-stock snapshot, continuous inventory read, or ERP read used for checkout, reservation, cart, payment, or online inventory authority.
- No arbitrary XML/import/execute/TDL operations.

## Operation Vocabulary

- `tally.health.check.v1` is support/pairing-only, tenant-consented, non-checkout, non-authoritative, non-production-writeback, not exposed to carts/reservation/payment, and blocked from continuous inventory reads.
- `tally.sales_voucher.create.v1` is post-commit sales-voucher writeback only, default-off, idempotent, tenant-scoped, and production-blocked until all production gates pass.

V2-065 does not authorize `tally.company.list.v1`, `tally.stock_items.list.v1`, `tally.current_stock.snapshot.v1`, live ERP lookup, continuous stock reads, online inventory authority, checkout authority, reservation authority, cart decisioning, or payment decisioning.

## Source Of Truth

Zapna order, reservation, payment, price, tax, and online inventory snapshots remain canonical. Tally writeback failure never uncommits a Zapna order and never silently changes Zapna inventory. Failed or unknown writebacks create retry or manual reconciliation tasks.

## Idempotency

Every cloud command uses `idempotency_record(tenant_id, scope, key)`. Every order write command has a unique `(tenant_id, operation, logical_command_id)` where `logical_command_id = tally:sales_voucher:order:<order_id>`. The Tally voucher `RemoteId` is deterministic: `zapna:{tenant_id}:{outlet_id}:order:{order_id}:commit:{commit_id}:v1`.

## Required Production Gates

- License/provenance/security approval for TallyConnector fork.
- Signed agent installer, SBOM, checksum manifest, rollback MSI.
- Tenant consent and support readiness.
- Exact Tally transaction type approval by Product, Integrations, Security, Finance/GST/Legal.
- Dashboard, alert, DLQ, retry, and manual reconciliation runbook.
- Duplicate replay, timeout-after-success, Tally unavailable, Tally ambiguous result, and kill-switch drills.

## Preserved Closures

V2-032, V2-033, V2-034, V2-036, and V2-037 remain closed for Phase 1 generic BYO ERP writeback, public ERP connectivity, direct cloud-to-ERP access, direct ERPNext/Odoo/vendor APIs, connector marketplaces, live ERP checkout authority, and general local-agent transport. V2-065 is the only accepted local/default-off exception, and only for the post-commit Tally local-agent sales-voucher lane.

The V2-065 lane does not modify checkout, reservation, payment, refund, tax, invoice, fulfillment, catalog import, or online inventory authority. It creates one post-commit mirror command and leaves Zapna order state intact when Tally writeback is delayed, failed, unknown, or paused.

## Dependencies

| Spec | Relationship |
|---|---|
| V2-001 | Repo gates, package policy, signed artifacts, SBOM, release manifest, branch protection, and hook wiring. |
| V2-003 | Order commit and reservation source of truth. Tally writeback runs only after commit. |
| V2-004 | API envelope, auth, tenant context, RLS, and shared idempotency model. |
| V2-011 | Merchant notification template and provider gates. |
| V2-026 | Step-up and protected action policy for pairing, revocation, and support-sensitive reads. |
| V2-032 | BYO ERP source registry and current forbidden public/writeback defaults. |
| V2-033 | Adapter certification discipline and safe Tally source evidence. |
| V2-034 | Generic local-agent design-reference constraints; V2-065 narrows the write operation for Tally only. |
| V2-048 | Feature flags, emergency pause, audit, and stale-flag ownership. |
| V2-050 | Versioned route namespace and generated-client compatibility. |
| V2-051 | Event schema ownership, compatibility, replay, and retention linkage. |
| V2-052 | Audit retention, privacy classes, support export redaction, and evidence policy. |

## Feature Flags

| Flag | Default | Owner | Effect |
|---|---|---|---|
| `tally.live_agent.enabled` | false | Integrations/SRE | Enables only production use of the accepted V2-065 Tally local-agent lane after production gates pass. |
| `tally.writeback.sales_voucher_enabled` | false | Integrations/Product/Finance | Enables tenant-scoped sales voucher write commands after fork, support, finance/tax, and duplicate-write gates pass. |
| `tally.writeback.emergency_pause` | false | SRE/Security | Stops new Tally write commands while preserving receipt/result ingestion and support visibility. |

No flag may bypass tenant consent, auth, RLS, idempotency, operation allowlists, loopback-only enforcement, support case scoping, audit, V2-011 notification gates, or privacy redaction.

## Routes

| Method | Path | Service | Controls |
|---|---|---|---|
| POST | `/v1/admin/tally-agent/pairing-intents` | storefront-api | Step-up, tenant scope, `Idempotency-Key`, consent capture, no installer download until gates pass. |
| POST | `/v1/agent/tally/poll` | bridge | Agent mTLS, tenant/install binding, zero-or-one signed work unit, idempotent lease. |
| POST | `/v1/agent/tally/results` | bridge | Agent mTLS, tenant/install binding, scrubbed result, idempotent replay. |
| GET | `/v1/admin/tally-agent/status` | storefront-api | Tenant-scoped read projection only; no raw Tally XML, local paths, hostnames, IPs, or secrets. |

## Events

| Event | Producer | Consumers | Privacy |
|---|---|---|---|
| `tally.write.pending.v1` | bridge | notifications, owner/operator status, audit, SRE | Safe refs and hashes only. |
| `tally.write.succeeded.v1` | bridge | notifications, owner/operator status, audit, SRE | Safe refs and deterministic voucher ref hash only. |
| `tally.write.failed.v1` | bridge | notifications, owner/operator status, audit, support | Stable safe error code only. |
| `tally.write.retry_scheduled.v1` | bridge | notifications, owner/operator status, SRE | Retry time and safe reason only. |
| `tally.write.manual_reconciliation_required.v1` | bridge | notifications, support, owner/operator status, audit | Support case ref and safe reason only. |

Event payloads must not contain raw Tally XML, voucher bodies, customer phone/address, payment identifiers, local machine paths, hostnames, public IPs, private keys, tokens, pairing codes, or raw exception strings.

## Metrics And Alerts

| Metric | Labels | Alert intent |
|---|---|---|
| `tally_command_created_total` | `result`, `environment`, `operation` | Track command creation and blocked command rates. |
| `tally_command_leased_total` | `result`, `environment`, `operation` | Track agent leasing and denied lease attempts. |
| `tally_command_result_total` | `state`, `environment`, `operation` | Track success, retryable failure, terminal failure, unknown, and manual reconciliation states. |
| `tally_command_retry_scheduled_total` | `reason`, `environment` | Track retry pressure and unsafe retry causes. |
| `tally_manual_reconciliation_required_total` | `reason`, `environment` | Page when manual reconciliation crosses owner-approved thresholds. |
| `tally_agent_last_seen_seconds` | `tenant_hash`, `environment` | Alert when a pilot tenant's agent is offline beyond the approved SLO. |

P0 alert conditions: duplicate Tally write detected or any public Tally endpoint accepted. P1 alert conditions: unknown command state above threshold or retry queue age above SLO. P2 alert condition: pilot tenant agent offline beyond the approved window.

Metric labels must not include raw tenant id, outlet id, order id, customer data, company name, GSTIN, local hostname, local path, IP address, voucher number, or raw Tally error text.

## Capabilities

| Capability | Scope | Controls |
|---|---|---|
| `tally_agent.pairing.create` | Tenant owner/operator pairing intent | Step-up when policy requires, tenant consent, idempotent mutation, audit. |
| `tally_agent.status.read` | Tenant owner/operator status read | Tenant scope, support-safe projection, no raw local diagnostics. |
| `tally_agent.command.lease` | Agent install poll | Agent mTLS, tenant/install binding, command signature verification. |
| `tally_agent.result.ingest` | Agent install result submission | Agent mTLS, tenant/install binding, idempotent replay, redaction before persistence. |
| `tally_agent.manual_reconciliation.read` | Support or tenant owner status | Case-scoped support reads when PII or sensitive diagnostics are requested. |

## Rollout

1. Keep all V2-065 flags false.
2. Keep ADR-098 and this spec scoped to local/default-off build-start; collect separate production gate evidence from Product, Integrations, Security, Finance/GST/Legal, Support, Notifications, and SRE.
3. Complete TallyConnector fork license, provenance, SBOM, dependency, and security review.
4. Prove local-agent outbound-only, tenant-bound, loopback-only behavior using fake Tally and fake cloud tests.
5. Prove duplicate-write prevention, timeout-after-success recovery, ambiguous result handling, and kill-switch drills.
6. Approve V2-011 merchant notification templates before live merchant sends.
7. Approve support runbook, dashboard, alerts, DLQ handling, manual reconciliation, rollback drill, and tenant consent copy.
8. Enable only scoped internal or merchant pilot tenants with written gate evidence and immediate emergency pause capability.

## Rollback And Safe Disable

- Set `tally.writeback.emergency_pause=true` to stop new command creation.
- Leave result ingestion enabled so an agent can submit cached results from already executed local Tally operations.
- Revoke or suspend affected agent installs from the tenant status surface.
- Preserve command ledger, receipt, result, audit, notification, and support evidence.
- Create manual reconciliation tasks for pending, unknown, or ambiguous commands.
- Do not uncommit Zapna orders or change Zapna inventory during rollback.
- Disable tenant-scoped `tally.writeback.sales_voucher_enabled` before disabling result ingestion or status visibility.

## Acceptance Criteria

- [ ] ADR-098 and V2-065 are accepted only for local/default-off implementation and build-start; production enablement remains blocked until every production gate has approved evidence.
- [ ] Feature flags are registered as default false and gate-bound.
- [ ] Event schema registry rows exist for pending, succeeded, failed, retry scheduled, and manual reconciliation required states.
- [ ] Route namespace registry rows exist for pairing intent, poll, results, and status routes, all gate-bound.
- [ ] Metrics and capabilities are registered with V2-065 ownership and do not claim production enablement.
- [ ] V2-032 through V2-037 forbiddances remain intact outside the narrow V2-065 lane.
- [ ] Source references include Tally XML/HTTP, upstream TallyConnector provenance, and Windows service guidance.
- [ ] Feature and runbook docs carry `last_reviewed: 2026-06-18` and owner metadata.
- [ ] `corepack pnpm repo:spec --report json` and `corepack pnpm repo:docs --report json` pass without stale-doc or registry-format failures from this change.

## Definition Of Done

This governance task is done when ADR-098, V2-065, registries, source references, open production gates, feature doc, and runbook exist and pass the repo spec/docs gates. Local/default-off implementation may start under this contract, and production Tally writeback remains blocked until every Required Production Gate has approved evidence.
