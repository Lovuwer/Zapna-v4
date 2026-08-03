# Capability Registry

Generated from all worker `introduced_capabilities` on 2026-06-13.

Capabilities are owner-scoped contract names. Implementation agents must add permission predicates, route tests, audit events, and rollout evidence in the owning spec before exposing a capability.

Registry caveat: this file is an index, not implementation approval. Duplicate capability names are not canonical until the owning specs resolve a single owner or explicitly split the capability into distinct names. If ownership is unknowable from this registry, the duplicate row remains a BLOCKED DECISION and must not be exposed.

## Registry Decision Notes

- `risk.list.write`: Decision batch 07, 2026-06-15: canonical owner is V2-043. V2-026 owns the step-up action registry enforcement row that consumes this capability; it is not a capability owner. Evidence: V2-026's `risk_list_write` row names V2-043 as owner, and V2-043 defines the risk list tables, APIs, permission predicates, audit events, and tests. Implementation agents may expose `risk.list.write` only through the V2-043 route/audit/test contract with the V2-026 step-up guard where registered.

## Capabilities

| Capability | Owner Spec | Integrator Class | Worker Status |
| --- | --- | --- | --- |
| admin.approvals.approve.<action> | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| admin.approvals.read | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| admin.audit.read | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| admin.config.audit.read | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| admin.config.network_policy.write | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| admin.config.read | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| admin.config.write.copy | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| admin.config.write.ops | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| admin.config.write.pricing | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| admin.erp_onboarding.rollback_override | V2-037 | dependency_or_open_question_gated | Blocked by Open Question |
| admin.revenue.export | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| admin.revenue.read | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| admin.revenue.tenant.read | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| admin.shell.access | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| admin.team.audit.read | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| admin.team.capability.write | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| admin.team.invite | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| admin.team.read | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| admin.team.suspend.approve | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| admin.team.suspend.request | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| admin.tenant_owner.pii.read | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| admin.tenant_owner.read | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| admin.tenants.read | V2-030 | ready_for_immediate_implementation | Ready for Implementation |
| ai.business_registration.extract | V2-022 | deferred_or_future_scope | deferred_production_contract_candidate_dependency_gated |
| ai.call.internal | V2-022 | deferred_or_future_scope | deferred_production_contract_candidate_dependency_gated |
| ai.cost.read | V2-022 | deferred_or_future_scope | deferred_production_contract_candidate_dependency_gated |
| ai.job.replay | V2-022 | deferred_or_future_scope | deferred_production_contract_candidate_dependency_gated |
| ai.prompt.activate | V2-022 | deferred_or_future_scope | deferred_production_contract_candidate_dependency_gated |
| ai.prompt.read | V2-022 | deferred_or_future_scope | deferred_production_contract_candidate_dependency_gated |
| ai.prompt.rollback | V2-022 | deferred_or_future_scope | deferred_production_contract_candidate_dependency_gated |
| ai.safety_case.read | V2-022 | deferred_or_future_scope | deferred_production_contract_candidate_dependency_gated |
| ai.safety_evidence.access | V2-022 | deferred_or_future_scope | deferred_production_contract_candidate_dependency_gated |
| analytics.velocity.admin.read | V2-047 | ready_but_deferred_scope | ready_for_deferred_implementation |
| analytics.velocity.backfill.read | V2-047 | ready_but_deferred_scope | ready_for_deferred_implementation |
| analytics.velocity.backfill.write | V2-047 | ready_but_deferred_scope | ready_for_deferred_implementation |
| analytics.velocity.job.replay | V2-047 | ready_but_deferred_scope | ready_for_deferred_implementation |
| api.versioning.eas_rollout.write | V2-050 | ready_for_immediate_implementation | Ready for Implementation |
| api.versioning.emergency_sunset | V2-050 | ready_for_immediate_implementation | Ready for Implementation |
| api.versioning.mobile_policy.write | V2-050 | ready_for_immediate_implementation | Ready for Implementation |
| api.versioning.namespace.write | V2-050 | ready_for_immediate_implementation | Ready for Implementation |
| api.versioning.read | V2-050 | ready_for_immediate_implementation | Ready for Implementation |
| api.versioning.route.write | V2-050 | ready_for_immediate_implementation | Ready for Implementation |
| audit.event.read.platform_case | V2-052 | dependency_or_open_question_gated | blocked_by_legal_decision |
| audit.event.read.tenant | V2-052 | dependency_or_open_question_gated | blocked_by_legal_decision |
| audit.seal.verify | V2-052 | dependency_or_open_question_gated | blocked_by_legal_decision |
| auth.phone_blocklist.write | V2-026 | ready_for_immediate_implementation | Ready for Implementation |
| auth.session.read_any | V2-026 | ready_for_immediate_implementation | Ready for Implementation |
| auth.session.revoke_any | V2-026 | ready_for_immediate_implementation | Ready for Implementation |
| byo_erp.adapter_registry.read | V2-032 | phase1_default_off_implementation | Read manual-upload source registry metadata |
| byo_erp.adapter_registry.write | V2-032 | phase1_default_off_implementation | Write read-only manual-upload registry entries only |
| byo_erp.credential_ref.write | V2-032 | migration_rejection_only | No Phase 1 credential refs; reject or migrate legacy references |
| byo_erp.global_toggle.write | V2-032 | phase1_default_off_implementation | Default-off foundation flag control |
| byo_erp.mode.resolve | V2-032 | phase1_default_off_implementation | Resolve assisted-import state only |
| byo_erp.recompute.write | V2-032 | phase1_default_off_implementation | Recompute assisted-import readiness only |
| byo_erp.tenant_config.read | V2-032 | phase1_default_off_implementation | Read assisted-import tenant config |
| byo_erp.tenant_config.write | V2-032 | phase1_default_off_implementation | Write assisted-import tenant config with gates |
| canonical_substitution_adjustment_events | V2-059 | ready_for_review_not_integrator_approved | ready_for_implementation_review |
| catalog.change_request.submit | V2-024 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| catalog.dedup.global.decide | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.dedup.global.read | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.dedup.global.run | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.duplicate.tenant.allow | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.duplicate_exception.write | V2-024 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| catalog.global.merge | V2-024 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| catalog.global.write | V2-024 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| catalog.gtin.lookup | V2-018 | ready_for_immediate_implementation | Ready for Implementation |
| catalog.gtin.lookup.cross_outlet | V2-018 | ready_for_immediate_implementation | Ready for Implementation |
| catalog.image_enrichment.admin.pause | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.image_enrichment.candidate.read | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.image_enrichment.decision.apply | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.image_enrichment.decision.write | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.image_enrichment.materialize_external.write | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.image_enrichment.row.read | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.image_enrichment.run.read | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.image_enrichment.run.write | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.image_enrichment.takedown.read | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.image_enrichment.takedown.write | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.import.apply | V2-025 | ready_for_immediate_implementation | Protected current operator import milestone apply |
| catalog.import.approve | V2-025 | ready_for_immediate_implementation | Protected current operator import milestone approval |
| catalog.import.batch.cancel | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.import.batch.create | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.import.batch.read | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.import.batch.retry | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.import.decision.write | V2-025 | ready_for_immediate_implementation | Write staged-row operator decisions |
| catalog.import.extract.create | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.import.health.read | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.import.repair | V2-025 | ready_for_immediate_implementation | Protected current operator import milestone recovery |
| catalog.import.row.read | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.import.run.create | V2-025 | ready_for_immediate_implementation | Create a current operator import run |
| catalog.import.run.read | V2-025 | ready_for_immediate_implementation | Read scoped current operator import projections |
| catalog.import.validate | V2-025 | ready_for_immediate_implementation | Validate and freeze a current operator import preview |
| catalog.index.dlq.replay | V2-018 | ready_for_immediate_implementation | Ready for Implementation |
| catalog.index.rebuild.write | V2-018 | ready_for_immediate_implementation | Ready for Implementation |
| catalog.index.settings.write | V2-018 | ready_for_immediate_implementation | Ready for Implementation |
| catalog.index.status.read | V2-018 | ready_for_immediate_implementation | Ready for Implementation |
| catalog.listing.override.write | V2-024 | ready_for_immediate_implementation | Tenant-scoped routine listing visibility write; expected-version, idempotency, object-predicate, and audit guarded |
| catalog.listing.read | V2-024 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| catalog.substitute_relationship.write | V2-024 | ready_for_immediate_implementation | Tenant-scoped routine merchandising relation write; expected-version, idempotency, object-predicate, and audit guarded |
| catalog.moderation.apply.replay | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.moderation.apply.service | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.moderation.global.decide | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.moderation.global.read | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.moderation.tenant.decide | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.moderation.tenant.read | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.outlet_listing.read | V2-062 | deferred_or_future_scope | Deferred |
| catalog.outlet_listing.write | V2-062 | deferred_or_future_scope | Deferred |
| catalog.quarantine.read | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.quarantine.release | V2-025 | dependency_or_open_question_gated | hardened_contract_dependency_gated |
| catalog.reslab.run | V2-056 | dependency_or_open_question_gated | Hardened contract; implementation can begin behind disabled flags after upstream contract acceptance; production rollout blocked by legal/tax approval |
| catalog.restriction.write | V2-046 | deferred_or_future_scope | Deferred - Blocked by Open Question |
| catalog.search.read | V2-018 | ready_for_immediate_implementation | Ready for Implementation |
| catalog.tax_profile.write | V2-056 | dependency_or_open_question_gated | Hardened contract; implementation can begin behind disabled flags after upstream contract acceptance; production rollout blocked by legal/tax approval |
| ci_gate_matrix | V2-001 | ready_for_immediate_implementation | Ready for Implementation |
| cold_chain_catalog_classification | V2-059 | ready_for_review_not_integrator_approved | ready_for_implementation_review |
| cold_chain_delivery_customer_decisions | V2-059 | ready_for_review_not_integrator_approved | ready_for_implementation_review |
| cold_chain_dispatch_blocking | V2-059 | ready_for_review_not_integrator_approved | ready_for_implementation_review |
| cold_chain_pack_and_dispatch_timers | V2-059 | ready_for_review_not_integrator_approved | ready_for_implementation_review |
| commercial.configuration.activate | V2-039 | ready_for_immediate_implementation | Protected append-only commercial activation |
| cold_chain_rto_discard_or_restock_inputs | V2-059 | ready_for_review_not_integrator_approved | ready_for_implementation_review |
| compliance.artifact.download | V2-052 | dependency_or_open_question_gated | blocked_by_legal_decision |
| compliance.case.approve | V2-052 | dependency_or_open_question_gated | blocked_by_legal_decision |
| compliance.case.create | V2-052 | dependency_or_open_question_gated | blocked_by_legal_decision |
| compliance.query.approve | V2-052 | dependency_or_open_question_gated | blocked_by_legal_decision |
| compliance.query.large_range | V2-052 | dependency_or_open_question_gated | blocked_by_legal_decision |
| compliance.query.read | V2-052 | dependency_or_open_question_gated | blocked_by_legal_decision |
| compliance.query.request | V2-052 | dependency_or_open_question_gated | blocked_by_legal_decision |
| compliance.query.run | V2-026 | ready_for_immediate_implementation | Ready for Implementation |
| cost.budget.approve | V2-049 | ready_for_immediate_implementation | Ready for Implementation |
| cost.budget.read | V2-049 | ready_for_immediate_implementation | Ready for Implementation |
| cost.budget.write | V2-049 | ready_for_immediate_implementation | Ready for Implementation |
| cost.global_budget.approve | V2-049 | ready_for_immediate_implementation | Ready for Implementation |
| cost.global_budget.write | V2-049 | ready_for_immediate_implementation | Ready for Implementation |
| cost.guard.call | V2-049 | ready_for_immediate_implementation | Ready for Implementation |
| cost.meter.read | V2-049 | ready_for_immediate_implementation | Ready for Implementation |
| cost.notification_settings.write | V2-049 | ready_for_immediate_implementation | Ready for Implementation |
| cost.override.approve | V2-049 | ready_for_immediate_implementation | Ready for Implementation |
| cost.override.request | V2-049 | ready_for_immediate_implementation | Ready for Implementation |
| cost.override.revoke | V2-049 | ready_for_immediate_implementation | Ready for Implementation |
| cost.provider_catalog.approve | V2-049 | ready_for_immediate_implementation | Ready for Implementation |
| cost.provider_catalog.read | V2-049 | ready_for_immediate_implementation | Ready for Implementation |
| cost.provider_catalog.write | V2-049 | ready_for_immediate_implementation | Ready for Implementation |
| cost.reconcile.read | V2-049 | ready_for_immediate_implementation | Ready for Implementation |
| cost.reconcile.write | V2-049 | ready_for_immediate_implementation | Ready for Implementation |
| cost.tenant.read | V2-049 | ready_for_immediate_implementation | Ready for Implementation |
| cost.tenant_budget.write | V2-049 | ready_for_immediate_implementation | Ready for Implementation |
| cost.webhook.test | V2-049 | ready_for_immediate_implementation | Ready for Implementation |
| coupon.apply_own | V2-039 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| customer.account.delete | V2-026 | ready_for_immediate_implementation | Ready for Implementation |
| customer.address.delete | V2-026 | ready_for_immediate_implementation | Ready for Implementation |
| customer.data_export.download | V2-026 | ready_for_immediate_implementation | Ready for Implementation |
| customer.payment_method.delete | V2-026 | ready_for_immediate_implementation | Ready for Implementation |
| customer.phone.change | V2-026 | ready_for_immediate_implementation | Ready for Implementation |
| customer.supermarket.apply | V2-074 | conditionally_ready_but_gated | Accepted onboarding contract; pending ready capsule and V2-026 registry migration |
| customer.phone_change.cancel | V2-055 | dependency_or_open_question_gated | hardened_draft_dependency_gated |
| customer.phone_change.start | V2-055 | dependency_or_open_question_gated | hardened_draft_dependency_gated |
| customer.phone_recycle.review_status | V2-055 | dependency_or_open_question_gated | hardened_draft_dependency_gated |
| customer.store_selection.write | V2-064 | first_stable_default_off_build_start_gated | Consumer capability for QR confirm/skip/choose-another/undo; canonical store-selection owner ratification required |
| customer.returns.attach_evidence | V2-038 | dependency_or_open_question_gated | Hardened Draft - Dependency Blocked |
| customer.returns.create | V2-038 | dependency_or_open_question_gated | Hardened Draft - Dependency Blocked |
| customer.returns.view | V2-038 | dependency_or_open_question_gated | Hardened Draft - Dependency Blocked |
| customer_substitution_preferences | V2-059 | ready_for_review_not_integrator_approved | ready_for_implementation_review |
| customer_substitution_proposal_approval | V2-059 | ready_for_review_not_integrator_approved | ready_for_implementation_review |
| dpo.customer_export.on_behalf | V2-026 | ready_for_immediate_implementation | Ready for Implementation |
| dr.drill.run | V2-054 | deferred_or_future_scope | Deferred |
| dr.evidence.read | V2-054 | deferred_or_future_scope | Deferred |
| dr.failback.execute | V2-054 | deferred_or_future_scope | Deferred |
| dr.failback.prepare | V2-054 | deferred_or_future_scope | Deferred |
| dr.failover.declare | V2-054 | deferred_or_future_scope | Deferred |
| dr.failover.fence_primary | V2-054 | deferred_or_future_scope | Deferred |
| dr.failover.promote | V2-054 | deferred_or_future_scope | Deferred |
| dr.failover.validate_standby | V2-054 | deferred_or_future_scope | Deferred |
| dr.provider_region.manage | V2-054 | deferred_or_future_scope | Deferred |
| dr.rpo.accept_risk | V2-054 | deferred_or_future_scope | Deferred |
| dr.secrets.rotate | V2-054 | deferred_or_future_scope | Deferred |
| dr.status.read | V2-054 | deferred_or_future_scope | Deferred |
| edge_cash_drawer_command | V2-009 | dependency_or_open_question_gated | draft_production_contract_written |
| edge_cloud_outbox_flush | V2-009 | dependency_or_open_question_gated | draft_production_contract_written |
| edge_customer_display_stream | V2-009 | dependency_or_open_question_gated | draft_production_contract_written |
| edge_device_registry | V2-009 | dependency_or_open_question_gated | draft_production_contract_written |
| edge_durable_command_log | V2-009 | dependency_or_open_question_gated | draft_production_contract_written |
| edge_durable_event_outbox | V2-009 | dependency_or_open_question_gated | draft_production_contract_written |
| edge_fleet_observability | V2-009 | dependency_or_open_question_gated | draft_production_contract_written |
| edge_gateway_install_and_claim | V2-009 | dependency_or_open_question_gated | draft_production_contract_written |
| edge_local_picker_api | V2-009 | dependency_or_open_question_gated | draft_production_contract_written |
| edge_local_pos_api | V2-009 | dependency_or_open_question_gated | draft_production_contract_written |
| edge_printer_job_api | V2-009 | dependency_or_open_question_gated | draft_production_contract_written |
| edge_scale_reading_api | V2-009 | dependency_or_open_question_gated | draft_production_contract_written |
| edge_scanner_event_stream | V2-009 | dependency_or_open_question_gated | draft_production_contract_written |
| edge_signed_update_and_rollback | V2-009 | dependency_or_open_question_gated | draft_production_contract_written |
| edge_support_bundle_redaction | V2-009 | dependency_or_open_question_gated | draft_production_contract_written |
| erp.integration.manage | V2-033 | phase1_default_off_implementation | Manual-upload source registration only; no live connection or credentials |
| erp.integration.replay_extract | V2-033 | phase1_default_off_implementation | Replays finalized upload parsing only |
| erp.integration.rotate_credentials | V2-033 | reserved_no_implementation_until_future_spec | No Phase 1 credentials or live connection surface |
| erp.integration.run_connection_check | V2-033 | reserved_no_implementation_until_future_spec | Live Tally/ERP connection checks are removed from V2-033 |
| erp.integration.view_health | V2-033 | phase1_default_off_implementation | Parser/import health only; no live ERP health |
| erp.mapping.audit.read | V2-035 | phase1_default_off_implementation | Default-off Phase 1 mapping audit |
| erp.mapping.override_cost_cap | V2-035 | phase1_default_off_implementation | Default-off governed override |
| erp.mapping.profile.activate | V2-035 | phase1_default_off_implementation | Human-approved profile activation only |
| erp.mapping.profile.approve | V2-035 | phase1_default_off_implementation | Human approval only |
| erp.mapping.profile.rollback | V2-035 | phase1_default_off_implementation | Evidence-preserving rollback |
| erp.mapping.proposal.edit | V2-035 | phase1_default_off_implementation | Proposal edit only |
| erp.mapping.proposal.read | V2-035 | phase1_default_off_implementation | Proposal read only |
| erp.mapping.run.create | V2-035 | phase1_default_off_implementation | Manual-upload mapping run only |
| erp_agent.audit.read_summary | V2-034 | reserved_no_implementation_until_future_spec | Reserved; no implementation in this phase |
| erp_agent.install.approve_allowlist | V2-034 | reserved_no_implementation_until_future_spec | Reserved; no implementation in this phase |
| erp_agent.install.approve_update | V2-034 | reserved_no_implementation_until_future_spec | Reserved; no implementation in this phase |
| erp_agent.install.read | V2-034 | reserved_no_implementation_until_future_spec | Reserved; no implementation in this phase |
| erp_agent.install.revoke | V2-034 | reserved_no_implementation_until_future_spec | Reserved; no implementation in this phase |
| erp_agent.install.rotate_certificate | V2-034 | reserved_no_implementation_until_future_spec | Reserved; no implementation in this phase |
| erp_agent.proxy.configure_local | V2-034 | reserved_no_implementation_until_future_spec | Reserved; no implementation in this phase |
| erp_agent.queue.export_redacted | V2-034 | reserved_no_implementation_until_future_spec | Reserved; no implementation in this phase |
| erp_agent.registration.create | V2-034 | reserved_no_implementation_until_future_spec | Reserved; no implementation in this phase |
| erp_agent.work_unit.issue | V2-034 | reserved_no_implementation_until_future_spec | Reserved; no implementation in this phase |
| erp_agent.work_unit.recover | V2-034 | reserved_no_implementation_until_future_spec | Reserved; no implementation in this phase |
| erp_sync.export | V2-036 | phase1_default_off_implementation | Report-only export |
| erp_sync.pause | V2-036 | phase1_default_off_implementation | Pause read-only sync/reconciliation jobs |
| erp_sync.read | V2-036 | phase1_default_off_implementation | Read-only reports/status |
| erp_sync.replay | V2-036 | phase1_default_off_implementation | Replay deterministic jobs from safe snapshots |
| erp_sync.review | V2-036 | phase1_default_off_implementation | Review drift/conflict reports |
| erp_sync.run | V2-036 | phase1_default_off_implementation | Run default-off manual-upload sync/reconciliation |
| events.dlq.manage | V2-051 | ready_for_immediate_implementation | ready_for_implementation |
| events.dlq.read | V2-051 | ready_for_immediate_implementation | ready_for_implementation |
| events.outbox.read | V2-051 | ready_for_immediate_implementation | ready_for_implementation |
| events.publish.<event_type> | V2-051 | ready_for_immediate_implementation | ready_for_implementation |
| events.publish.inventory.count_session.created | V2-057 | dependency_or_open_question_gated | hardened_ready_for_v2_review_dependency_gated |
| events.publish.inventory.stock_adjustment.applied | V2-057 | dependency_or_open_question_gated | hardened_ready_for_v2_review_dependency_gated |
| events.registry.read | V2-051 | ready_for_immediate_implementation | ready_for_implementation |
| events.replay.execute | V2-051 | ready_for_immediate_implementation | ready_for_implementation |
| expo_eas_workspace_release_baseline | V2-001 | ready_for_immediate_implementation | Ready for Implementation |
| feature_flags.activate | V2-048 | ready_for_immediate_implementation | Ready for Implementation - core engine, evaluator, SDKs, cache, audit, stale audit, release gates, and emergency kill switches |
| feature_flags.approve | V2-048 | ready_for_immediate_implementation | Ready for Implementation - core engine, evaluator, SDKs, cache, audit, stale audit, release gates, and emergency kill switches |
| feature_flags.archive | V2-048 | ready_for_immediate_implementation | Ready for Implementation - core engine, evaluator, SDKs, cache, audit, stale audit, release gates, and emergency kill switches |
| feature_flags.emergency_disable | V2-048 | ready_for_immediate_implementation | Ready for Implementation - core engine, evaluator, SDKs, cache, audit, stale audit, release gates, and emergency kill switches |
| feature_flags.read | V2-048 | ready_for_immediate_implementation | Ready for Implementation - core engine, evaluator, SDKs, cache, audit, stale audit, release gates, and emergency kill switches |
| feature_flags.telemetry.read | V2-048 | ready_for_immediate_implementation | Ready for Implementation - core engine, evaluator, SDKs, cache, audit, stale audit, release gates, and emergency kill switches |
| feature_flags.write | V2-048 | ready_for_immediate_implementation | Ready for Implementation - core engine, evaluator, SDKs, cache, audit, stale audit, release gates, and emergency kill switches |
| finance.exceptions.reconcile | V2-038 | dependency_or_open_question_gated | Hardened Draft - Dependency Blocked |
| finance.refunds.retry | V2-038 | dependency_or_open_question_gated | Hardened Draft - Dependency Blocked |
| generated_api_artifact_drift_gate | V2-001 | ready_for_immediate_implementation | Go-emitted OpenAPI, generated Go/backend artifacts where applicable, and generated TypeScript UI clients remain in sync |
| generic_spec_boilerplate_lint | V2-001 | ready_for_immediate_implementation | Ready for Implementation |
| governance.approval.approve | V2-026 | ready_for_immediate_implementation | Ready for Implementation |
| gst.job.replay | V2-056 | dependency_or_open_question_gated | Hardened contract; implementation can begin behind disabled flags after upstream contract acceptance; production rollout blocked by legal/tax approval |
| gst.rate_publication.activate | V2-056 | dependency_or_open_question_gated | Hardened contract; implementation can begin behind disabled flags after upstream contract acceptance; production rollout blocked by legal/tax approval |
| gst.rate_publication.approve | V2-056 | dependency_or_open_question_gated | Hardened contract; implementation can begin behind disabled flags after upstream contract acceptance; production rollout blocked by legal/tax approval |
| gst.rate_publication.read | V2-056 | dependency_or_open_question_gated | Hardened contract; implementation can begin behind disabled flags after upstream contract acceptance; production rollout blocked by legal/tax approval |
| gst.rate_publication.validate | V2-056 | dependency_or_open_question_gated | Hardened contract; implementation can begin behind disabled flags after upstream contract acceptance; production rollout blocked by legal/tax approval |
| gst.reslab.read | V2-056 | dependency_or_open_question_gated | Hardened contract; implementation can begin behind disabled flags after upstream contract acceptance; production rollout blocked by legal/tax approval |
| gst.reslab.run | V2-056 | dependency_or_open_question_gated | Hardened contract; implementation can begin behind disabled flags after upstream contract acceptance; production rollout blocked by legal/tax approval |
| gst.source_document.create | V2-056 | dependency_or_open_question_gated | Hardened contract; implementation can begin behind disabled flags after upstream contract acceptance; production rollout blocked by legal/tax approval |
| i18n.break_glass.read | V2-041 | dependency_or_open_question_gated | Blocked by Open Question |
| i18n.global_string.write | V2-041 | dependency_or_open_question_gated | Blocked by Open Question |
| i18n.job.replay | V2-041 | dependency_or_open_question_gated | Blocked by Open Question |
| i18n.locale.read | V2-041 | dependency_or_open_question_gated | Blocked by Open Question |
| i18n.notification_template.approve | V2-041 | dependency_or_open_question_gated | Blocked by Open Question |
| i18n.notification_template.read | V2-041 | dependency_or_open_question_gated | Blocked by Open Question |
| i18n.notification_template.write | V2-041 | dependency_or_open_question_gated | Blocked by Open Question |
| i18n.string.publish | V2-041 | dependency_or_open_question_gated | Blocked by Open Question |
| i18n.string.read | V2-041 | dependency_or_open_question_gated | Blocked by Open Question |
| i18n.string.review | V2-041 | dependency_or_open_question_gated | Blocked by Open Question |
| i18n.tenant_locale_policy.write | V2-041 | dependency_or_open_question_gated | Blocked by Open Question |
| i18n.tenant_string.read | V2-041 | dependency_or_open_question_gated | Blocked by Open Question |
| i18n.tenant_string.write | V2-041 | dependency_or_open_question_gated | Blocked by Open Question |
| immutable_artifact_promotion | V2-001 | ready_for_immediate_implementation | Ready for Implementation |
| import.parser.handoff.read | V2-033 | ready_for_immediate_implementation | V2-025 service reads only scoped staged references and safe validation values |
| import.parser.row.raw.read | V2-033 | ready_for_immediate_implementation | Explicit tenant operator access to scoped staged raw values under redaction/audit |
| import.parser.row.read | V2-033 | ready_for_immediate_implementation | Tenant owner/operator reads scoped safe staged rows |
| import.parser.run.create | V2-033 | ready_for_immediate_implementation | Tenant owner/operator starts parse from one scan-clean V2-029 upload |
| import.parser.run.read | V2-033 | ready_for_immediate_implementation | Tenant owner/operator reads scoped safe parse status |
| import.parser.run.retry | V2-033 | ready_for_immediate_implementation | Tenant operator retries one retryable failed parse run |
| import.parser.sample.read | V2-033 | ready_for_immediate_implementation | V2-035 service reads only bounded scrubbed samples |
| import.parser.worker.execute | V2-033 | ready_for_immediate_implementation | Parser service consumes verified V2-029 bytes and writes only V2-033 staging |
| internal_e2e.evidence_read | V2-007 | dependency_or_open_question_gated | hardened_candidate_dependency_gated |
| internal_e2e.read | V2-007 | dependency_or_open_question_gated | hardened_candidate_dependency_gated |
| internal_e2e.rollback_rehearse | V2-007 | dependency_or_open_question_gated | hardened_candidate_dependency_gated |
| internal_e2e.run | V2-007 | dependency_or_open_question_gated | hardened_candidate_dependency_gated |
| internal_e2e.seal_evidence | V2-007 | dependency_or_open_question_gated | hardened_candidate_dependency_gated |
| inventory.adjustment.apply | V2-057 | dependency_or_open_question_gated | hardened_ready_for_v2_review_dependency_gated |
| inventory.adjustment.approve | V2-057 | dependency_or_open_question_gated | hardened_ready_for_v2_review_dependency_gated |
| inventory.adjustment.approve_high_value | V2-057 | dependency_or_open_question_gated | hardened_ready_for_v2_review_dependency_gated |
| inventory.balance.read | V2-024 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| inventory.count.capture | V2-057 | ready_for_immediate_implementation | Assigned picker records one count in a bounded active allowlisted session |
| inventory.count.manual_entry | V2-057 | dependency_or_open_question_gated | hardened_ready_for_v2_review_dependency_gated |
| inventory.count.read | V2-057 | dependency_or_open_question_gated | hardened_ready_for_v2_review_dependency_gated |
| inventory.count_session.create | V2-057 | ready_for_immediate_implementation | Tenant operator creates one expiring allowlisted physical-count session |
| inventory.count_session.freeze | V2-057 | ready_for_immediate_implementation | Tenant operator submits and freezes one current count session |
| inventory.reconcile.write | V2-062 | deferred_or_future_scope | Deferred |
| inventory.reconciliation.admin | V2-057 | dependency_or_open_question_gated | hardened_ready_for_v2_review_dependency_gated |
| inventory.shrinkage.export | V2-057 | dependency_or_open_question_gated | hardened_ready_for_v2_review_dependency_gated |
| inventory.shrinkage.read | V2-057 | dependency_or_open_question_gated | hardened_ready_for_v2_review_dependency_gated |
| inventory.stock_correction.create | V2-057 | dependency_or_open_question_gated | hardened_ready_for_v2_review_dependency_gated |
| inventory.stock_correction.review | V2-057 | dependency_or_open_question_gated | hardened_ready_for_v2_review_dependency_gated |
| inventory.transfer.dispatch | V2-062 | deferred_or_future_scope | Deferred |
| inventory.transfer.read | V2-062 | deferred_or_future_scope | Deferred |
| inventory.transfer.receive | V2-062 | deferred_or_future_scope | Deferred |
| inventory.transfer.write | V2-062 | deferred_or_future_scope | Deferred |
| inventory.variance.review | V2-057 | ready_for_immediate_implementation | Tenant operator rejects a submitted variance without stock mutation |
| invoice.credit_note.issue | V2-040 | dependency_or_open_question_gated | blocked_by_legal_and_external_platform_readiness |
| invoice.export.monthly | V2-040 | dependency_or_open_question_gated | blocked_by_legal_and_external_platform_readiness |
| invoice.gst_profile.manage | V2-040 | dependency_or_open_question_gated | blocked_by_legal_and_external_platform_readiness |
| invoice.irp.cancel | V2-040 | dependency_or_open_question_gated | blocked_by_legal_and_external_platform_readiness |
| invoice.irp.resubmit | V2-040 | dependency_or_open_question_gated | blocked_by_legal_and_external_platform_readiness |
| invoice.irp.submit | V2-040 | dependency_or_open_question_gated | blocked_by_legal_and_external_platform_readiness |
| invoice.issue.system | V2-040 | dependency_or_open_question_gated | blocked_by_legal_and_external_platform_readiness |
| invoice.job.replay | V2-040 | dependency_or_open_question_gated | blocked_by_legal_and_external_platform_readiness |
| invoice.pdf.download | V2-040 | dependency_or_open_question_gated | blocked_by_legal_and_external_platform_readiness |
| invoice.pdf.render | V2-040 | dependency_or_open_question_gated | blocked_by_legal_and_external_platform_readiness |
| invoice.read.own | V2-040 | dependency_or_open_question_gated | blocked_by_legal_and_external_platform_readiness |
| invoice.read.tenant | V2-040 | dependency_or_open_question_gated | blocked_by_legal_and_external_platform_readiness |
| launch.abort | V2-023 | conditionally_ready_but_gated | ready_for_v2_review |
| launch.evidence.freeze | V2-023 | conditionally_ready_but_gated | ready_for_v2_review |
| launch.evidence.read | V2-023 | conditionally_ready_but_gated | ready_for_v2_review |
| launch.gate.evaluate | V2-023 | conditionally_ready_but_gated | ready_for_v2_review |
| launch.gate.evidence.submit | V2-023 | conditionally_ready_but_gated | ready_for_v2_review |
| launch.gate.waiver.write | V2-023 | conditionally_ready_but_gated | ready_for_v2_review |
| launch.go.approve | V2-023 | conditionally_ready_but_gated | ready_for_v2_review |
| launch.window.write | V2-023 | conditionally_ready_but_gated | ready_for_v2_review |
| legal_hold.approve | V2-052 | dependency_or_open_question_gated | blocked_by_legal_decision |
| legal_hold.create | V2-052 | dependency_or_open_question_gated | blocked_by_legal_decision |
| legal_hold.release_approve | V2-052 | dependency_or_open_question_gated | blocked_by_legal_decision |
| legal_hold.release_request | V2-052 | dependency_or_open_question_gated | blocked_by_legal_decision |
| legal_hold.write | V2-026 | ready_for_immediate_implementation | Ready for Implementation |
| location.address.self.write | V2-014 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| location.geocode.self | V2-014 | ready_for_immediate_implementation | Authenticated customer may search/resolve a candidate pin for their own address flow |
| location.job.replay | V2-014 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| location.osrm.promote | V2-014 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| location.overlap.sealed_read | V2-014 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| location.provider.read | V2-014 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| location.serviceability.read | V2-014 | ready_for_immediate_implementation | Authenticated customer resolves only their own confirmed address version |
| location.zone.archive | V2-014 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| location.zone.publish | V2-014 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| location.zone.read | V2-014 | ready_for_immediate_implementation | Bound owner reads only their sole-outlet serviceability configuration/readiness |
| location.zone.write | V2-014 | ready_for_immediate_implementation | Owner may submit the sole-outlet serviceability center/radius proposal; activation remains separately protected |
| loyalty.tier.read | V2-044 | deferred_or_future_scope | Deferred - blocked by legal and business decisions |
| loyalty.tier.recompute | V2-044 | deferred_or_future_scope | Deferred - blocked by legal and business decisions |
| magic_list.cart_suggestion.apply_own | V2-022 | deferred_or_future_scope | deferred_production_contract_candidate_dependency_gated |
| magic_list.feedback.write_own | V2-022 | deferred_or_future_scope | deferred_production_contract_candidate_dependency_gated |
| magic_list.job.cancel_own | V2-022 | deferred_or_future_scope | deferred_production_contract_candidate_dependency_gated |
| magic_list.job.create | V2-022 | deferred_or_future_scope | deferred_production_contract_candidate_dependency_gated |
| magic_list.job.read_own | V2-022 | deferred_or_future_scope | deferred_production_contract_candidate_dependency_gated |
| magic_list.job.read_redacted_support | V2-022 | deferred_or_future_scope | deferred_production_contract_candidate_dependency_gated |
| mapping.profile.activate | V2-035 | ready_for_immediate_implementation | Protected activation of a reviewed kind-scoped profile |
| mapping.profile.create | V2-035 | ready_for_immediate_implementation | Create a reviewed kind-scoped profile candidate |
| mapping.profile.read | V2-035 | ready_for_immediate_implementation | Read the active kind-scoped profile |
| mapping.profile.revoke | V2-035 | ready_for_immediate_implementation | Protected revoke of a reviewed kind-scoped profile |
| mapping.run.create | V2-035 | ready_for_immediate_implementation | Start deterministic or optional-provider suggestions |
| mapping.run.read | V2-035 | ready_for_immediate_implementation | Read scoped mapping runs and safe suggestion metadata |
| mapping.suggestion.review | V2-035 | ready_for_immediate_implementation | Accept, edit, or reject advisory suggestions |
| merchant_qr.admin.moderate | V2-064 | first_stable_default_off_build_start_gated | Default-off admin suspend/revoke/abuse transition; production gated |
| merchant_qr.admin.read | V2-064 | first_stable_default_off_build_start_gated | Default-off platform QR health/governance read; production gated |
| merchant_qr.analytics.read | V2-064 | first_stable_default_off_build_start_gated | Default-off thresholded aggregate analytics; V2-064-GATE-004 required |
| merchant_qr.campaign.read | V2-064 | first_stable_default_off_build_start_gated | Default-off tenant/operator campaign read; production gated |
| merchant_qr.campaign.write | V2-064 | first_stable_default_off_build_start_gated | Default-off campaign create/pause/resume; production gated |
| merchant_qr.support.debug | V2-064 | first_stable_default_off_build_start_gated | Default-off redacted support debug lookup; scoped-case approval required |
| manual_temperature_evidence | V2-059 | ready_for_review_not_integrator_approved | ready_for_implementation_review |
| migration_manifest_gate | V2-001 | ready_for_immediate_implementation | Ready for Implementation |
| onboarding.erp_act.manage | V2-037 | dependency_or_open_question_gated | Blocked by Open Question |
| onboarding.erp_act.read | V2-037 | dependency_or_open_question_gated | Blocked by Open Question |
| onboarding.erp_credentials.handoff | V2-037 | dependency_or_open_question_gated | Blocked by Open Question |
| onboarding.erp_dry_run.read | V2-037 | dependency_or_open_question_gated | Blocked by Open Question |
| onboarding.erp_dry_run.run | V2-037 | dependency_or_open_question_gated | Blocked by Open Question |
| onboarding.erp_mapping.approve | V2-037 | dependency_or_open_question_gated | Blocked by Open Question |
| onboarding.erp_mapping.review | V2-037 | dependency_or_open_question_gated | Blocked by Open Question |
| onboarding.erp_reconciliation.review | V2-037 | dependency_or_open_question_gated | Blocked by Open Question |
| ondc.catalog.publish | V2-031 | deferred_or_future_scope | deferred_blocked_by_business_legal_commercial_tax_security_support_and_certification_readiness |
| ondc.key.rotate | V2-031 | deferred_or_future_scope | deferred_blocked_by_business_legal_commercial_tax_security_support_and_certification_readiness |
| ondc.kill_switch.write | V2-031 | deferred_or_future_scope | deferred_blocked_by_business_legal_commercial_tax_security_support_and_certification_readiness |
| ondc.legal_gate.approve | V2-031 | deferred_or_future_scope | deferred_blocked_by_business_legal_commercial_tax_security_support_and_certification_readiness |
| ondc.message.read_redacted | V2-031 | deferred_or_future_scope | deferred_blocked_by_business_legal_commercial_tax_security_support_and_certification_readiness |
| ondc.message.replay | V2-031 | deferred_or_future_scope | deferred_blocked_by_business_legal_commercial_tax_security_support_and_certification_readiness |
| ondc.protocol_log.view_restricted | V2-031 | deferred_or_future_scope | deferred_blocked_by_business_legal_commercial_tax_security_support_and_certification_readiness |
| ondc.readiness.read | V2-031 | deferred_or_future_scope | deferred_blocked_by_business_legal_commercial_tax_security_support_and_certification_readiness |
| ondc.seller_profile.write | V2-031 | deferred_or_future_scope | deferred_blocked_by_business_legal_commercial_tax_security_support_and_certification_readiness |
| ondc.settlement.reconcile | V2-031 | deferred_or_future_scope | deferred_blocked_by_business_legal_commercial_tax_security_support_and_certification_readiness |
| ondc.tax.close_period | V2-031 | deferred_or_future_scope | deferred_blocked_by_business_legal_commercial_tax_security_support_and_certification_readiness |
| ondc.tenant.enable | V2-031 | deferred_or_future_scope | deferred_blocked_by_business_legal_commercial_tax_security_support_and_certification_readiness |
| operator.inventory_hints.acknowledge | V2-047 | ready_but_deferred_scope | ready_for_deferred_implementation |
| operator.inventory_hints.read | V2-047 | ready_but_deferred_scope | ready_for_deferred_implementation |
| operator.cod_custody.confirm | V2-028 | conditionally_ready_but_gated | Accepted delivery contract; pending ready capsule and V2-026 registry migration |
| operator.delivery_task.read | V2-028 | ready_for_immediate_implementation | Tenant operator reads bounded outlet delivery/route/tracking/exception projections |
| operator.return_disposition.write | V2-028 | conditionally_ready_but_gated | Accepted return-disposition contract; pending ready capsule and V2-026 registry migration |
| operator.stock_count.approve | V2-057 | conditionally_ready_but_gated | Accepted physical-count contract; pending ready capsule and V2-026 registry migration |
| operator.fulfilment_window.close | V2-071 | conditionally_ready_but_gated | Accepted capacity contract; pending additive V2-026 registry migration |
| operator.fulfilment_window.read | V2-071 | ready_for_immediate_implementation | Tenant operator reads bounded outlet window configuration and capacity projections |
| operator.fulfilment_window_template.write | V2-071 | conditionally_ready_but_gated | Accepted capacity contract; pending additive V2-026 registry migration |
| operator.post_delivery.approve | V2-038 | dependency_or_open_question_gated | Hardened Draft - Dependency Blocked |
| operator.post_delivery.approve_high_value | V2-038 | dependency_or_open_question_gated | Hardened Draft - Dependency Blocked |
| operator.post_delivery.qc | V2-038 | dependency_or_open_question_gated | Hardened Draft - Dependency Blocked |
| operator.post_delivery.reject | V2-038 | dependency_or_open_question_gated | Hardened Draft - Dependency Blocked |
| operator.post_delivery.request_info | V2-038 | dependency_or_open_question_gated | Hardened Draft - Dependency Blocked |
| operator.post_delivery.view | V2-038 | dependency_or_open_question_gated | Hardened Draft - Dependency Blocked |
| operator_cold_chain_alert_resolution | V2-059 | ready_for_review_not_integrator_approved | ready_for_implementation_review |
| operator_substitution_policy_dashboard | V2-059 | ready_for_review_not_integrator_approved | ready_for_implementation_review |
| outlet.primary.write | V2-062 | deferred_or_future_scope | Deferred |
| outlet.read | V2-062 | deferred_or_future_scope | Deferred |
| outlet.service_area.read | V2-062 | deferred_or_future_scope | Deferred |
| outlet.service_area.write | V2-062 | deferred_or_future_scope | Deferred |
| outlet.write | V2-062 | deferred_or_future_scope | Deferred |
| overnight_prep.batch.claim | V2-063 | deferred_or_future_scope | Deferred - hand-authored hardening draft |
| overnight_prep.exception.resolve | V2-063 | deferred_or_future_scope | Deferred - hand-authored hardening draft |
| overnight_prep.handoff.confirm | V2-063 | deferred_or_future_scope | Deferred - hand-authored hardening draft |
| overnight_prep.handoff.start | V2-063 | deferred_or_future_scope | Deferred - hand-authored hardening draft |
| overnight_prep.job.replay | V2-063 | deferred_or_future_scope | Deferred - hand-authored hardening draft |
| overnight_prep.pick.write | V2-063 | deferred_or_future_scope | Deferred - hand-authored hardening draft |
| overnight_prep.slot.read | V2-063 | deferred_or_future_scope | Deferred - hand-authored hardening draft |
| overnight_prep.staging_location.write | V2-063 | deferred_or_future_scope | Deferred - hand-authored hardening draft |
| overnight_prep.temperature.write | V2-063 | deferred_or_future_scope | Deferred - hand-authored hardening draft |
| overnight_prep.window.write | V2-063 | deferred_or_future_scope | Deferred - hand-authored hardening draft |
| owner.insights.export | V2-047 | ready_but_deferred_scope | ready_for_deferred_implementation |
| owner.insights.hints.acknowledge | V2-047 | ready_but_deferred_scope | ready_for_deferred_implementation |
| owner.insights.hints.read | V2-047 | ready_but_deferred_scope | ready_for_deferred_implementation |
| owner.insights.velocity.read | V2-047 | ready_but_deferred_scope | ready_for_deferred_implementation |
| per_order_item_preference_snapshot | V2-059 | ready_for_review_not_integrator_approved | ready_for_implementation_review |
| picker.fulfilment_task.execute | V2-016 | ready_for_immediate_implementation | Paired assigned picker may claim and submit bounded current-task operational facts |
| picker_substitution_candidate_api | V2-059 | ready_for_review_not_integrator_approved | ready_for_implementation_review |
| platform.admin_action.approve | V2-021 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| platform.admin_action.request | V2-021 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| platform.catalog_taxonomy.create | V2-024 | conditionally_ready_but_gated | Accepted taxonomy contract; pending ready capsule and V2-026 registry migration |
| platform.catalog_taxonomy.update | V2-024 | conditionally_ready_but_gated | Accepted taxonomy contract; pending ready capsule and V2-026 registry migration |
| platform.config.pricing.write | V2-026 | ready_for_immediate_implementation | Ready for Implementation |
| platform.membership.manage | V2-021 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| platform.network_policy.write | V2-026 | ready_for_immediate_implementation | Ready for Implementation |
| platform.supermarket.activate | V2-074 | conditionally_ready_but_gated | Accepted onboarding contract; pending ready capsule and V2-026 registry migration |
| platform.supermarket.close | V2-074 | conditionally_ready_but_gated | Accepted onboarding contract; pending ready capsule and V2-026 registry migration |
| platform.supermarket.pause | V2-074 | conditionally_ready_but_gated | Accepted onboarding contract; pending ready capsule and V2-026 registry migration |
| platform.supermarket.read | V2-074 | ready_for_immediate_implementation | Platform onboarding queue and bounded readiness detail read |
| platform.supermarket.reject | V2-074 | conditionally_ready_but_gated | Accepted onboarding contract; pending ready capsule and V2-026 registry migration |
| supermarket.onboarding.read | V2-074 | ready_for_immediate_implementation | Bound owner reads only their own draft/readiness/decision state |
| supermarket.onboarding.write | V2-074 | ready_for_immediate_implementation | Bound owner edits and submits only their own draft supermarket |
| platform.team.suspend | V2-026 | ready_for_immediate_implementation | Ready for Implementation |
| pricing.adjustment.price | V2-039 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| pricing.commit | V2-039 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| pricing.freeze | V2-039 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| pricing.quote | V2-039 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| pricing.release | V2-039 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| privacy.access_export.approve_on_behalf | V2-053 | conditionally_ready_but_gated | Ready for implementation behind disabled feature flags; production enablement legally gated |
| privacy.access_export.artifact_delete_override | V2-053 | conditionally_ready_but_gated | Ready for implementation behind disabled feature flags; production enablement legally gated |
| privacy.access_export.cancel | V2-053 | conditionally_ready_but_gated | Ready for implementation behind disabled feature flags; production enablement legally gated |
| privacy.access_export.cost_override | V2-053 | conditionally_ready_but_gated | Ready for implementation behind disabled feature flags; production enablement legally gated |
| privacy.access_export.escalate | V2-053 | conditionally_ready_but_gated | Ready for implementation behind disabled feature flags; production enablement legally gated |
| privacy.access_export.job_replay | V2-053 | conditionally_ready_but_gated | Ready for implementation behind disabled feature flags; production enablement legally gated |
| privacy.access_export.queue.read | V2-053 | conditionally_ready_but_gated | Ready for implementation behind disabled feature flags; production enablement legally gated |
| privacy.access_export.rebuild | V2-053 | conditionally_ready_but_gated | Ready for implementation behind disabled feature flags; production enablement legally gated |
| privacy.access_export.registry.write | V2-053 | conditionally_ready_but_gated | Ready for implementation behind disabled feature flags; production enablement legally gated |
| privacy.access_export.request_on_behalf | V2-053 | conditionally_ready_but_gated | Ready for implementation behind disabled feature flags; production enablement legally gated |
| privacy.access_export.request_self | V2-053 | conditionally_ready_but_gated | Ready for implementation behind disabled feature flags; production enablement legally gated |
| privacy.export_artifact.destroy | V2-027 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| privacy.job.replay | V2-027 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| privacy.manifest.read | V2-027 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| privacy.phone_lock.release | V2-027 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| privacy.request.cancel | V2-027 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| privacy.request.create_on_behalf | V2-027 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| privacy.request.read | V2-027 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| privacy.retention.approve | V2-027 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| promotion.approve | V2-039 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| promotion.archive | V2-039 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| promotion.budget.read | V2-039 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| promotion.global.write | V2-039 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| promotion.pause | V2-039 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| promotion.platform_fund.write | V2-039 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| promotion.read | V2-039 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| promotion.reconcile | V2-039 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| promotion.usage.read | V2-039 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| promotion.write | V2-039 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| protected_branch_quality_gates | V2-001 | ready_for_immediate_implementation | Ready for Implementation |
| provisioning.audit.read | V2-021 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| provisioning.run.cancel | V2-021 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| provisioning.run.read | V2-021 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| provisioning.run.recover_terminal | V2-021 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| provisioning.run.request | V2-021 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| provisioning.run.retry | V2-021 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| release_manifest_evidence_bundle | V2-001 | ready_for_immediate_implementation | Ready for Implementation |
| repo_workspace_layout_baseline | V2-001 | ready_for_immediate_implementation | Ready for Implementation |
| restriction.audit.read | V2-046 | deferred_or_future_scope | Deferred - Blocked by Open Question |
| restriction.delivery.override | V2-046 | deferred_or_future_scope | Deferred - Blocked by Open Question |
| restriction.job.replay | V2-046 | deferred_or_future_scope | Deferred - Blocked by Open Question |
| restriction.licence.review | V2-046 | deferred_or_future_scope | Deferred - Blocked by Open Question |
| restriction.licence.submit | V2-046 | deferred_or_future_scope | Deferred - Blocked by Open Question |
| restriction.prescription.review | V2-046 | deferred_or_future_scope | Deferred - Blocked by Open Question |
| restriction.proof.document.read | V2-046 | deferred_or_future_scope | Deferred - Blocked by Open Question |
| restriction.proof.review | V2-046 | deferred_or_future_scope | Deferred - Blocked by Open Question |
| restriction.rule.publish | V2-046 | deferred_or_future_scope | Deferred - Blocked by Open Question |
| retention.binding.read | V2-052 | dependency_or_open_question_gated | blocked_by_legal_decision |
| retention.class.approve | V2-052 | dependency_or_open_question_gated | blocked_by_legal_decision |
| retention.class.propose | V2-052 | dependency_or_open_question_gated | blocked_by_legal_decision |
| retention.class.read | V2-052 | dependency_or_open_question_gated | blocked_by_legal_decision |
| retention.decision.read | V2-052 | dependency_or_open_question_gated | blocked_by_legal_decision |
| retention.job.replay | V2-052 | dependency_or_open_question_gated | blocked_by_legal_decision |
| rider.failed_delivery.submit | V2-038 | dependency_or_open_question_gated | Hardened Draft - Dependency Blocked |
| rider.delivery_task.execute | V2-028 | ready_for_immediate_implementation | Paired assigned rider may submit bounded operational facts for the current task/route only |
| rider.return_pickup.handoff | V2-038 | dependency_or_open_question_gated | Hardened Draft - Dependency Blocked |
| rider_tip.assignment_correction.request | V2-058 | deferred_or_future_scope | Deferred - blocked by tax, accounting, rider payout, and labor-policy sign-off |
| rider_tip.finance.export | V2-058 | deferred_or_future_scope | Deferred - blocked by tax, accounting, rider payout, and labor-policy sign-off |
| rider_tip.flag.manage | V2-058 | deferred_or_future_scope | Deferred - blocked by tax, accounting, rider payout, and labor-policy sign-off |
| rider_tip.read | V2-058 | deferred_or_future_scope | Deferred - blocked by tax, accounting, rider payout, and labor-policy sign-off |
| rider_tip.reconcile.replay | V2-058 | deferred_or_future_scope | Deferred - blocked by tax, accounting, rider payout, and labor-policy sign-off |
| rider_tip.refund.approve | V2-058 | deferred_or_future_scope | Deferred - blocked by tax, accounting, rider payout, and labor-policy sign-off |
| rider_tip.refund.request | V2-058 | deferred_or_future_scope | Deferred - blocked by tax, accounting, rider payout, and labor-policy sign-off |
| risk.decision.read | V2-043 | ready_for_immediate_implementation | ready_for_implementation |
| risk.decision.read_sensitive | V2-043 | ready_for_immediate_implementation | ready_for_implementation |
| risk.evaluate | V2-043 | ready_for_immediate_implementation | ready_for_implementation |
| risk.false_positive.resolve | V2-043 | ready_for_immediate_implementation | ready_for_implementation |
| risk.false_positive.write | V2-043 | ready_for_immediate_implementation | ready_for_implementation |
| risk.list.read | V2-043 | ready_for_immediate_implementation | ready_for_implementation |
| risk.list.second_approve | V2-043 | ready_for_immediate_implementation | ready_for_implementation |
| risk.list.write | V2-043 | ready_for_immediate_implementation | ready_for_implementation - canonical owner; V2-026 enforces the step-up guard where registered |
| risk.review.assign | V2-043 | ready_for_immediate_implementation | ready_for_implementation |
| risk.review.read | V2-043 | ready_for_immediate_implementation | ready_for_implementation |
| risk.review.resolve | V2-043 | ready_for_immediate_implementation | ready_for_implementation |
| risk.review.second_approve | V2-043 | ready_for_immediate_implementation | ready_for_implementation |
| risk.rules.activate | V2-043 | ready_for_immediate_implementation | ready_for_implementation |
| risk.rules.read | V2-043 | ready_for_immediate_implementation | ready_for_implementation |
| risk.rules.second_approve | V2-043 | ready_for_immediate_implementation | ready_for_implementation |
| risk.rules.write | V2-043 | ready_for_immediate_implementation | ready_for_implementation |
| risk.signal.manual_write | V2-043 | ready_for_immediate_implementation | ready_for_implementation |
| routing.outlet_debug.read | V2-062 | deferred_or_future_scope | Deferred |
| server_resolved_substitution_policy | V2-059 | ready_for_review_not_integrator_approved | ready_for_implementation_review |
| service.erp_adapter.pull_catalog | V2-033 | reserved_no_implementation_until_future_spec | Live adapter catalog pulls are not V2-033 Phase 1 surfaces |
| service.erp_adapter.pull_stock | V2-033 | reserved_no_implementation_until_future_spec | Live adapter stock pulls are not V2-033 Phase 1 surfaces |
| stale_mobile_term_spec_lint | V2-001 | ready_for_immediate_implementation | Ready for Implementation |
| subscription.cancel.request | V2-045 | deferred_or_future_scope | Deferred - hardened contract, not implementation-ready |
| subscription.config.read | V2-045 | deferred_or_future_scope | Deferred - hardened contract, not implementation-ready |
| subscription.config.write | V2-045 | deferred_or_future_scope | Deferred - hardened contract, not implementation-ready |
| subscription.job.replay | V2-045 | deferred_or_future_scope | Deferred - hardened contract, not implementation-ready |
| subscription.manage | V2-045 | deferred_or_future_scope | Deferred - hardened contract, not implementation-ready |
| subscription.read | V2-045 | deferred_or_future_scope | Deferred - hardened contract, not implementation-ready |
| subscription.review | V2-045 | deferred_or_future_scope | Deferred - hardened contract, not implementation-ready |
| support.account_merge.write | V2-026 | ready_for_immediate_implementation | Ready for Implementation |
| support.context.pii_reveal | V2-042 | dependency_or_open_question_gated | Draft - blocked for production enablement |
| support.erp_onboarding.assist | V2-037 | dependency_or_open_question_gated | Blocked by Open Question |
| support.erp_onboarding.escalate | V2-037 | dependency_or_open_question_gated | Blocked by Open Question |
| support.integration.replay | V2-042 | dependency_or_open_question_gated | Draft - blocked for production enablement |
| support.integration.write | V2-042 | dependency_or_open_question_gated | Draft - blocked for production enablement |
| support.phone_change.override.approve | V2-055 | dependency_or_open_question_gated | hardened_draft_dependency_gated |
| support.phone_change.override.request | V2-055 | dependency_or_open_question_gated | hardened_draft_dependency_gated |
| support.phone_recycle.decide | V2-055 | dependency_or_open_question_gated | hardened_draft_dependency_gated |
| support.phone_security.full_reveal | V2-055 | dependency_or_open_question_gated | hardened_draft_dependency_gated |
| support.phone_security.read | V2-055 | dependency_or_open_question_gated | hardened_draft_dependency_gated |
| support.post_delivery.create_on_behalf | V2-038 | dependency_or_open_question_gated | Hardened Draft - Dependency Blocked |
| support.post_delivery.link_ticket | V2-038 | dependency_or_open_question_gated | Hardened Draft - Dependency Blocked |
| support.post_delivery.message | V2-038 | dependency_or_open_question_gated | Hardened Draft - Dependency Blocked |
| support.refund.request | V2-042 | dependency_or_open_question_gated | Draft - blocked for production enablement |
| support.ticket.escalate | V2-042 | dependency_or_open_question_gated | Draft - blocked for production enablement |
| support.ticket.note | V2-042 | dependency_or_open_question_gated | Draft - blocked for production enablement |
| support.ticket.note.read | V2-042 | dependency_or_open_question_gated | Draft - blocked for production enablement |
| support.ticket.read | V2-042 | dependency_or_open_question_gated | Draft - blocked for production enablement |
| support.ticket.reply | V2-042 | dependency_or_open_question_gated | Draft - blocked for production enablement |
| support.ticket.write | V2-042 | dependency_or_open_question_gated | Draft - blocked for production enablement |
| surge.curve.approve | V2-060 | deferred_or_future_scope | Deferred |
| surge.curve.disable | V2-060 | deferred_or_future_scope | Deferred |
| surge.curve.read | V2-060 | deferred_or_future_scope | Deferred |
| surge.curve.write | V2-060 | deferred_or_future_scope | Deferred |
| surge.global.disable | V2-060 | deferred_or_future_scope | Deferred |
| surge.global.read | V2-060 | deferred_or_future_scope | Deferred |
| surge.global.write | V2-060 | deferred_or_future_scope | Deferred |
| surge.order.read | V2-060 | deferred_or_future_scope | Deferred |
| surge.reconcile.run | V2-060 | deferred_or_future_scope | Deferred |
| system.phone_change.migrate | V2-055 | dependency_or_open_question_gated | hardened_draft_dependency_gated |
| system.phone_recycle.passive_sweep | V2-055 | dependency_or_open_question_gated | hardened_draft_dependency_gated |
| system.post_delivery.dispatch_outbox | V2-038 | dependency_or_open_question_gated | Hardened Draft - Dependency Blocked |
| system.post_delivery.reconcile | V2-038 | dependency_or_open_question_gated | Hardened Draft - Dependency Blocked |
| system.retention.classify | V2-052 | dependency_or_open_question_gated | blocked_by_legal_decision |
| tally_agent.command.lease | V2-065 | dependency_or_open_question_gated | Local/default-off scaffold accepted; production command leasing blocked until agent command gates pass |
| tally_agent.manual_reconciliation.read | V2-065 | dependency_or_open_question_gated | Local/default-off support projection accepted; production support and privacy gate evidence required |
| tally_agent.pairing.create | V2-065 | dependency_or_open_question_gated | Local/default-off pairing scaffold accepted; production pairing blocked until consent and installer gates pass |
| tally_agent.result.ingest | V2-065 | dependency_or_open_question_gated | Local/default-off result ingestion scaffold accepted; production disabled until mTLS, idempotency, and redaction gates pass |
| tally_agent.status.read | V2-065 | dependency_or_open_question_gated | Local/default-off tenant status scaffold accepted; production tenant status exposure blocked until status gates pass |
| tenant.data_export.download | V2-026 | ready_for_immediate_implementation | Ready for Implementation |
| tenant.deprovision.request | V2-021 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| tenant.erp_mode.write | V2-037 | dependency_or_open_question_gated | Blocked by Open Question |
| tenant.gstn_credentials.write | V2-026 | ready_for_immediate_implementation | Ready for Implementation |
| tenant.lifecycle.resume | V2-021 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| tenant.lifecycle.suspend | V2-021 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| tenant.member.manage | V2-021 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| tenant.membership.bootstrap | V2-021 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| tenant.payout_config.write | V2-026 | ready_for_immediate_implementation | Ready for Implementation |
| tenant.secret.rotate | V2-021 | dependency_or_open_question_gated | production_contract_candidate_dependency_gated |
| tenant_bi.webhook.manage | V2-047 | ready_but_deferred_scope | ready_for_deferred_implementation |
| tenant_export.approve | V2-061 | dependency_or_open_question_gated | Blocked by Open Question |
| tenant_export.cancel | V2-061 | dependency_or_open_question_gated | Blocked by Open Question |
| tenant_export.download | V2-061 | dependency_or_open_question_gated | Blocked by Open Question |
| tenant_export.dpo_decide | V2-061 | dependency_or_open_question_gated | Blocked by Open Question |
| tenant_export.dpo_review | V2-061 | dependency_or_open_question_gated | Blocked by Open Question |
| tenant_export.purge | V2-061 | dependency_or_open_question_gated | Blocked by Open Question |
| tenant_export.read | V2-061 | dependency_or_open_question_gated | Blocked by Open Question |
| tenant_export.request | V2-061 | dependency_or_open_question_gated | Blocked by Open Question |
| tenant_export.retry_build | V2-061 | dependency_or_open_question_gated | Blocked by Open Question |
| tenant_funded_substitution_price_protection | V2-059 | ready_for_review_not_integrator_approved | ready_for_implementation_review |
| tenant_substitution_policy | V2-059 | ready_for_review_not_integrator_approved | ready_for_implementation_review |
| trust_safety.evidence.view | V2-026 | ready_for_immediate_implementation | Ready for Implementation |
| upload.admin_download | V2-029 | ready_for_immediate_implementation | Ready for Implementation |
| upload.admin_metadata_read | V2-029 | ready_for_immediate_implementation | Ready for Implementation |
| upload.backup | V2-029 | ready_for_immediate_implementation | Maintenance-only configured-scope backup service identity |
| upload.external_materialize.write | V2-029 | ready_for_immediate_implementation | Ready for Implementation |
| upload.finalize | V2-029 | ready_for_immediate_implementation | Ready for Implementation |
| upload.legal_hold_write | V2-029 | ready_for_immediate_implementation | Ready for Implementation |
| upload.logical_delete | V2-029 | ready_for_immediate_implementation | Ready for Implementation |
| upload.metadata_read | V2-029 | ready_for_immediate_implementation | Ready for Implementation |
| upload.object_reconcile | V2-029 | ready_for_immediate_implementation | Ready for Implementation |
| upload.private_download_url_mint | V2-029 | ready_for_immediate_implementation | Ready for Implementation |
| upload.public_catalog_variant_read | V2-029 | ready_for_immediate_implementation | Ready for Implementation |
| upload.quarantine_queue_read | V2-029 | ready_for_immediate_implementation | Ready for Implementation |
| upload.quarantine_resolve | V2-029 | ready_for_immediate_implementation | Ready for Implementation |
| upload.reference.write | V2-029 | ready_for_immediate_implementation | Ready for Implementation |
| upload.request | V2-029 | ready_for_immediate_implementation | Ready for Implementation |
| upload.readiness.image.read | V2-029 | ready_for_immediate_implementation | V2-024/V2-025 services read only clean processed-image readiness metadata |
| upload.readiness.parse.read | V2-029 | ready_for_immediate_implementation | V2-033 service reads only clean sheet readiness metadata |
| waiver_ledger_with_expiry | V2-001 | ready_for_immediate_implementation | Ready for Implementation |
| wallet.account.freeze | V2-044 | deferred_or_future_scope | Deferred - blocked by legal and business decisions |
| wallet.account.read_case | V2-044 | deferred_or_future_scope | Deferred - blocked by legal and business decisions |
| wallet.account.read_finance | V2-044 | deferred_or_future_scope | Deferred - blocked by legal and business decisions |
| wallet.account.read_own | V2-044 | deferred_or_future_scope | Deferred - blocked by legal and business decisions |
| wallet.account.search | V2-044 | deferred_or_future_scope | Deferred - blocked by legal and business decisions |
| wallet.account.unfreeze | V2-044 | deferred_or_future_scope | Deferred - blocked by legal and business decisions |
| wallet.credit_grant.create | V2-044 | deferred_or_future_scope | Deferred - blocked by legal and business decisions |
| wallet.hold.capture | V2-044 | deferred_or_future_scope | Deferred - blocked by legal and business decisions |
| wallet.hold.create | V2-044 | deferred_or_future_scope | Deferred - blocked by legal and business decisions |
| wallet.hold.release | V2-044 | deferred_or_future_scope | Deferred - blocked by legal and business decisions |
| wallet.job.replay | V2-044 | deferred_or_future_scope | Deferred - blocked by legal and business decisions |
| wallet.manual_credit.approve | V2-044 | deferred_or_future_scope | Deferred - blocked by legal and business decisions |
| wallet.manual_credit.create | V2-044 | deferred_or_future_scope | Deferred - blocked by legal and business decisions |
| wallet.preference.update_own | V2-044 | deferred_or_future_scope | Deferred - blocked by legal and business decisions |
| wallet.reconciliation.read | V2-044 | deferred_or_future_scope | Deferred - blocked by legal and business decisions |
| wallet.reconciliation.run | V2-044 | deferred_or_future_scope | Deferred - blocked by legal and business decisions |
| wallet.refund_credit.create | V2-044 | deferred_or_future_scope | Deferred - blocked by legal and business decisions |
| wallet.transaction.reverse | V2-044 | deferred_or_future_scope | Deferred - blocked by legal and business decisions |
