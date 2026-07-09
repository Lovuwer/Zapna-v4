# Feature Flag Registry

Generated from all worker `introduced_flags` on 2026-06-13. V2-048 owns flag evaluation, audit, emergency disable, cache, SDK behavior, and stale-flag review.

Registry guardrails for machine consumption:
- Flag keys must be scalar strings. Inline JSON objects are not valid values in the `Flag` column; any extracted default, owner, purpose, or status metadata is merged into the single owner row for that flag.
- Flag keys must have one owner spec for rollout and stale-flag review. If more than one owner spec claims the same flag key, every duplicate row remains registry-only and is treated as `dependency_or_open_question_gated` until the owning specs resolve a single owner.
- This registry does not define flag evaluation, audit, emergency disable, cache, SDK behavior, stale-flag review, or implementation behavior; V2-048 remains the foundation owner for those details.

Known duplicate flag ownership conflicts pending owner resolution:

| Flag | Claimed owner specs | Registry status |
| --- | --- | --- |
| _none_ | _none_ | Downstream V2-048 reserved keys are assigned to their owning specs below. |

| Flag | Owner Spec | Default State | Integrator Class |
| --- | --- | --- | --- |
| admin_approvals_ui.enabled | V2-030 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| admin_dashboard.enabled | V2-030 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| admin_platform_config_ui.enabled | V2-030 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| admin_platform_config_writes.enabled | V2-030 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| admin_qr_campaign_debug.enabled | V2-064 | default false; first stable build-start only; support debug gated by scoped-case approval and V2-064 production gates | first_stable_default_off_build_start_gated |
| admin_qr_campaigns.enabled | V2-064 | default false; first stable build-start only; admin governance route production rollout gated | first_stable_default_off_build_start_gated |
| admin_recovery_actions.enabled | V2-030 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| admin_revenue_dashboard.enabled | V2-030 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| admin_team_management.enabled | V2-030 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| admin_tenant_owner_visibility.enabled | V2-030 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| ai.gateway.business_registration_extract_enabled | V2-022 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| ai.gateway.cache_enabled | V2-022 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| ai.gateway.prompt_registry_enforced | V2-022 | enforced after foundation gate acceptance | deferred_or_future_scope |
| ai.gateway.provider_calls_enabled | V2-022 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| api_versioning.deprecation_headers_enabled | V2-050 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| api_versioning.eas_rollout_guard_enabled | V2-050 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| api_versioning.force_upgrade_enforcement | V2-050 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| api_versioning.generated_client_required | V2-050 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| api_versioning.mobile_policy_observe_enabled | V2-050 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| api_versioning.registry_enforcement_enabled | V2-050 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| api_versioning.sunset_interceptor_enabled | V2-050 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| audit_worm_sealing_enabled | V2-052 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| auth.device_risk.high_risk_enforce | V2-026 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| auth.number_intelligence.required | V2-026 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| auth.otp.non_disclosure.enforce | V2-026 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| auth.otp.provider_fail_closed | V2-026 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| auth.protected_action.disable | V2-026 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| auth.recycled_number_gate.enforce | V2-026 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| auth.refresh_cas.enforce | V2-026 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| auth.step_up.enforce | V2-026 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| auth.step_up.shadow_mode | V2-026 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| auth_kratos_identity_adapter_v1 | V2-026 | default off; disabled until owning rollout evidence passes; no bypass flag exists | ready_for_immediate_implementation |
| auth_number_intelligence_fail_closed_v1 | V2-026 | default off; disabled until owning rollout evidence passes; no bypass flag exists | ready_for_immediate_implementation |
| auth_postgres_rate_limit_fallback_v1 | V2-026 | default off; disabled until owning rollout evidence passes; no bypass flag exists | ready_for_immediate_implementation |
| auth_proof_send_policy_v1 | V2-026 | default off; disabled until owning rollout evidence passes; no bypass flag exists | ready_for_immediate_implementation |
| auth_route_diff_gates_v1 | V2-026 | default off; disabled until owning rollout evidence passes; no bypass flag exists | ready_for_immediate_implementation |
| auth_step_up_enforce_all_tenants_v1 | V2-026 | default off; disabled until owning rollout evidence passes; no bypass flag exists | ready_for_immediate_implementation |
| auth_step_up_enforce_pilot_tenant_v1 | V2-026 | default off; disabled until owning rollout evidence passes; no bypass flag exists | ready_for_immediate_implementation |
| auth_step_up_enforce_staff_v1 | V2-026 | default off; disabled until owning rollout evidence passes; no bypass flag exists | ready_for_immediate_implementation |
| auth_step_up_shadow_v1 | V2-026 | default off; disabled until owning rollout evidence passes; no bypass flag exists | ready_for_immediate_implementation |
| auth_support_recovery_case_v1 | V2-026 | default off; disabled until owning rollout evidence passes; no bypass flag exists | ready_for_immediate_implementation |
| source_truth.guardrail_checks.enabled | V2-032 | default on in tests/staging; enables explicit guardrail assertion checks; no bypass flag exists | phase1_default_on_test_staging |
| source_truth.import_emergency_pause | V2-032 | default off; emergency pause stops new upload/parse/map/approve/apply actions while preserving published reads, audit, support diagnostics, and repair paths; no bypass flag exists | phase1_default_off_implementation |
| source_truth.diagnostics.enabled | V2-032 | default off; enables case-bound safe support diagnostics only; no bypass flag exists | phase1_default_off_implementation |
| byo_erp.adapter_enabled | V2-032 | tombstoned legacy name; must not be read by active V2-032 runtime; migrate active source-truth behavior to source_truth.guardrail_checks.enabled | migration_rejection_only |
| byo_erp.connector_marketplace_catalog_enabled | V2-032 | default false; reserved Zapna-owned connector marketplace/catalog distribution scope; no activation allowed until a future accepted numbered spec/ADR approves this scope | reserved_no_implementation_until_future_spec |
| byo_erp.direct_erp_http_api_transport_enabled | V2-032 | default false; reserved direct ERP HTTP/API transport scope; no activation allowed until a future accepted numbered spec/ADR approves this scope | reserved_no_implementation_until_future_spec |
| byo_erp.emergency_pause | V2-032 | tombstoned legacy name; must not be read by active V2-032 runtime; migrate to source_truth.import_emergency_pause | migration_rejection_only |
| byo_erp.enabled | V2-033 | default false; Phase 1 buildable only for generic CSV/XLSX manual-upload parsing | phase1_default_off_implementation |
| byo_erp.external_checkout_enabled | V2-032 | invalid; reject if present outside migration cleanup | migration_rejection_only |
| byo_erp.file_drop_enabled | V2-032 | default false; reserved file-drop transport scope; no activation allowed until a future accepted numbered spec/ADR approves this scope | reserved_no_implementation_until_future_spec |
| byo_erp.global_enabled | V2-032 | tombstoned legacy name; must not be read by active V2-032 runtime; migration cleanup only | migration_rejection_only |
| byo_erp.local_agent_transport_enabled | V2-032 | default false; reserved local-agent transport scope; no activation allowed until a future accepted numbered spec/ADR approves this scope | reserved_no_implementation_until_future_spec |
| byo_erp.sync_jobs_enabled | V2-032 | tombstoned legacy name; must not be read by active V2-032 runtime; migration cleanup only | migration_rejection_only |
| byo_erp.tenant_enabled | V2-032 | tombstoned legacy name; must not be read by active V2-032 runtime; migration cleanup only | migration_rejection_only |
| byo_erp.voucher_writeback_enabled | V2-032 | invalid; reject if present outside migration cleanup | migration_rejection_only |
| byo_erp_external_flip_enabled | V2-037 | invalid; reject if present outside migration cleanup; legacy external-mode flip name must not enable Phase 1 behavior | migration_rejection_only |
| byo_erp_mapping_agent_sample_enabled | V2-035 | invalid until a future local-agent spec enables sample provenance | reserved_no_implementation_until_future_spec |
| byo_erp_mapping_drift_remap_enabled | V2-035 | default false; Phase 1 buildable for manual-upload drift review only | phase1_default_off_implementation |
| byo_erp_mapping_enabled | V2-035 | default false; Phase 1 buildable for proposal-only mapping | phase1_default_off_implementation |
| byo_erp_mapping_llm_enabled | V2-035 | default false; Phase 1 buildable only through approved AI Gateway mapping controls | phase1_default_off_implementation |
| byo_erp_mapping_profile_activation_enabled | V2-035 | default false; Phase 1 buildable for human-approved profiles only | phase1_default_off_implementation |
| byo_erp_onboarding_act_enabled | V2-037 | default false; disabled until owning rollout evidence passes; allows eligible tenants to enter the V2-037 onboarding act | dependency_or_open_question_gated |
| byo_erp_onboarding_dry_run_enabled | V2-037 | default false; disabled until owning rollout evidence passes; allows dry-run worker execution for the V2-037 onboarding act | dependency_or_open_question_gated |
| byo_erp_rollback_native_enabled | V2-037 | default true; keeps rollback available for tenants already in the V2-037 act or legacy external-mode cleanup; does not enable new BYO onboarding | dependency_or_open_question_gated |
| catalog.ai_extraction_enabled | V2-025 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| catalog.checkout_snapshot_enabled | V2-024 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| catalog.dedup.global_apply_enabled | V2-025 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| catalog.dedup.global_scan_enabled | V2-025 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| catalog.dedup.tenant_scan_enabled | V2-025 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| catalog.global_merge_enabled | V2-024 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| catalog.gs1_lookup_enabled | V2-025 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| catalog.image_enrichment.auto_apply_internal_enabled | V2-025 | default false; disabled until catalog image enrichment rollout evidence passes; allows only approved internal-source auto-apply after V2-052/V2-051/V2-029 gates pass | dependency_or_open_question_gated |
| catalog.image_enrichment.brand_feed_enabled | V2-025 | default false; disabled until active brand/manufacturer license evidence, V2-052 bindings, and rollout evidence pass | dependency_or_open_question_gated |
| catalog.image_enrichment.bulk_apply_enabled | V2-025 | default false; disabled until explicit legal/catalog approval and sustained rollout evidence pass | dependency_or_open_question_gated |
| catalog.image_enrichment.emergency_pause | V2-025 | default false; when true fail-closed blocks source-fetch ticket issue/use, provider lookup, external materialization, public variant creation, and listing image apply/removal | fail_closed_emergency_stop |
| catalog.image_enrichment.enabled | V2-025 | default false; disabled until source registry, retention bindings, V2-029 upload integration, V2-051 events, takedown, support, and rollout evidence pass | dependency_or_open_question_gated |
| catalog.image_enrichment.gs1_datakart_enabled | V2-025 | default false; disabled until GS1/DataKart contract, brand authorization where required, V2-052 bindings, and rollout evidence pass | dependency_or_open_question_gated |
| catalog.image_enrichment.internal_lookup_enabled | V2-025 | default false; disabled until same-tenant/internal lookup isolation and retention binding evidence pass | dependency_or_open_question_gated |
| catalog.image_enrichment.manual_upload_fallback_enabled | V2-025 | default false; disabled until tenant-upload rights attestation, V2-029 product_image policy, and retention binding evidence pass | dependency_or_open_question_gated |
| catalog.image_enrichment.materialize_external_enabled | V2-025 | default false; disabled until V2-029 `external_provider_fetch`, one-use source fetch tickets, rights evidence, and V2-052 bindings pass | dependency_or_open_question_gated |
| catalog.image_enrichment.open_food_facts_enabled | V2-025 | default false; disabled until Open Food Facts attribution/share-alike controls, no-bulk-cache approval, V2-052 bindings, and rollout evidence pass | dependency_or_open_question_gated |
| catalog.image_enrichment.provider.<provider_key>.enabled | V2-025 | default false; disabled until that provider's source registry, license/rights evidence, rate/cost gates, V2-052 bindings, and rollout evidence pass | dependency_or_open_question_gated |
| catalog.image_enrichment.provider.<provider_key>.kill_switch | V2-025 | default false; when true fail-closed disables that provider's lookup, source-fetch tickets, and external materialization without enabling alternatives | fail_closed_emergency_stop |
| catalog.image_enrichment.provider_lookup_enabled | V2-025 | default false; disabled until provider registry, source fetch ticket issuer, legal/source evidence, cost/rate gates, V2-052 bindings, and V2-051 events pass | dependency_or_open_question_gated |
| catalog.import.batch_create_enabled | V2-025 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| catalog.import.matching_enabled | V2-025 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| catalog.import.validation_enabled | V2-025 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| catalog.index.capture_enabled | V2-018 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| catalog.index.dlq_replay_enabled | V2-018 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| catalog.index.drain_enabled | V2-018 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| catalog.index.rebuild_enabled | V2-018 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| catalog.index.settings_apply_enabled | V2-018 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| catalog.inventory_balance_reservable | V2-024 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| catalog.legacy_views_enabled | V2-024 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| catalog.moderation.apply_enabled | V2-025 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| catalog.moderation.tenant_enabled | V2-025 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| catalog.search.meilisearch_enabled | V2-018 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| catalog.search.postgres_fallback_enabled | V2-018 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| catalog.v2_writes_enabled | V2-024 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| checkout.reservation_saga_v2.capture_enabled | V2-003 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| checkout.reservation_saga_v2.enabled | V2-003 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| checkout.reservation_saga_v2.internal_live_smoke_enabled | V2-003 | disabled except explicitly approved internal live-money smoke with finance/legal evidence | dependency_or_open_question_gated |
| checkout.reservation_saga_v2.operator_recovery_actions_enabled | V2-003 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| checkout.reservation_saga_v2.payment_order_enabled | V2-003 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| checkout.reservation_saga_v2.recovery_enabled | V2-003 | default off before first rollout; enabled during rollback only until terminal recovery | dependency_or_open_question_gated |
| checkout.reservation_saga_v2.shadow_reserve_enabled | V2-003 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| checkout.reservation_saga_v2.tenant_paid_checkout_enabled | V2-003 | disabled until all production checkout gates pass | dependency_or_open_question_gated |
| commerce.surge_pricing.checkout_evaluate | V2-060 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| commerce.surge_pricing.enabled | V2-060 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| commerce.surge_pricing.enforce_disclosure_ack | V2-060 | enforced after foundation gate acceptance | deferred_or_future_scope |
| commerce.surge_pricing.global_kill_switch | V2-060 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| commerce.surge_pricing.operator_editor_enabled | V2-060 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| compliance_query_enabled | V2-052 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| compliance_query_exports_enabled | V2-052 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| cost_guard.admin_dashboard.enabled | V2-049 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| cost_guard.emergency_observe_only.enabled | V2-049 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| cost_guard.hard_enforcement.enabled | V2-049 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| cost_guard.observe_only.enabled | V2-049 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| cost_guard.otp.fail_open.enabled | V2-049 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| cost_guard.owner_portal.enabled | V2-049 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| cost_guard.payment.observe_only.enabled | V2-049 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| cost_guard.provider.<provider_key>.<action_key>.hard_enforcement.enabled | V2-049 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| cost_guard.provider.<provider_key>.enabled | V2-049 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| cost_guard.reconciliation.enabled | V2-049 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| cost_guard.soft_alerts.enabled | V2-049 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| cost_guard.tenant_webhooks.enabled | V2-049 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| cost_guard.upload_required_evidence.observe_only.enabled | V2-049 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| customer_app.account_privacy.enabled | V2-010 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| customer_app.checkout.enabled | V2-010 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| customer_app.cod.enabled | V2-010 | disabled until checkout/payment owner approval passes | dependency_or_open_question_gated |
| customer_app.data_export.enabled | V2-010 | disabled until privacy/export owner approval passes | dependency_or_open_question_gated |
| customer_app.enabled | V2-010 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| customer_app.notifications.enabled | V2-010 | disabled until V2-011 payload contract approval passes | dependency_or_open_question_gated |
| customer_app.payment_handoff.enabled | V2-010 | disabled until payment gate approval passes; no provider SDK handoff while disabled | dependency_or_open_question_gated |
| customer_app.phone_change.enabled | V2-010 | disabled until target-bound step-up and phone-change gates pass | dependency_or_open_question_gated |
| customer_app.preferred_store_suggestion.enabled | V2-064 | default false; first stable build-start only; customer preference mutation requires V2-064-GATE-001 | first_stable_default_off_build_start_gated |
| customer_app.self_serve_returns.enabled | V2-010 | default false; non-goal unless an owning returns/RTO spec approves rollout | deferred_or_future_scope |
| customer_app.support.enabled | V2-010 | disabled until support runbook and owner approval pass | dependency_or_open_question_gated |
| dpdp_access_export.cost_guard_enforced | V2-053 | enforced after foundation gate acceptance | conditionally_ready_but_gated |
| dpdp_access_export.download_stream_enabled | V2-053 | disabled until owning rollout evidence passes | conditionally_ready_but_gated |
| dpdp_access_export.enabled | V2-053 | disabled until owning rollout evidence passes | conditionally_ready_but_gated |
| dpdp_access_export.include_attachments_enabled | V2-053 | disabled until owning rollout evidence passes | conditionally_ready_but_gated |
| dpdp_access_export.include_optional_classes_enabled | V2-053 | disabled until owning rollout evidence passes | conditionally_ready_but_gated |
| dpdp_access_export.legacy_endpoint_disabled | V2-053 | disabled until owning rollout evidence passes | conditionally_ready_but_gated |
| dpdp_access_export.notifications_enabled | V2-053 | disabled until owning rollout evidence passes | conditionally_ready_but_gated |
| dpdp_access_export.operator_on_behalf_enabled | V2-053 | disabled until owning rollout evidence passes | conditionally_ready_but_gated |
| dpdp_access_export.self_serve_enabled | V2-053 | disabled until owning rollout evidence passes | conditionally_ready_but_gated |
| dr.ai_region_fallback_enabled | V2-054 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| dr.allow_hyderabad_customer_traffic | V2-054 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| dr.degraded_search_banner_enabled | V2-054 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| dr.evidence_bundle_mutations_enabled | V2-054 | disabled until source-of-truth DR evidence gates pass | deferred_or_future_scope |
| dr.failback_enabled | V2-054 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| dr.failover_promotions_enabled | V2-054 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| dr.invoice_pending_banner_enabled | V2-054 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| dr.mobile_dr_retry_policy_enabled | V2-054 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| dr.pause_primary_writes | V2-054 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| dr.restore_drill_scheduling_enabled | V2-054 | disabled until isolated India DR drill scheduling gates pass | deferred_or_future_scope |
| dr.warm_standby_enabled | V2-054 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| e2e.first_tenant.contract_seed_enabled | V2-007 | true only in local/CI test fixtures; false in staging/production until accepted | dependency_or_open_question_gated |
| e2e.first_tenant.enabled | V2-007 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| e2e.first_tenant.evidence_upload_enabled | V2-007 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| e2e.first_tenant.rollback_rehearsal_enabled | V2-007 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| e2e.first_tenant.staging_test_mode_enabled | V2-007 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| edge.gateway.allow_offline_existing_sessions | V2-009 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| edge.gateway.enable_cash_drawer | V2-009 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| edge.gateway.enable_customer_display | V2-009 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| edge.gateway.enable_label_printing | V2-009 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| edge.gateway.enable_managed_updates | V2-009 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| edge.gateway.enable_support_bundle | V2-009 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| edge.gateway.enabled | V2-009 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| edge.gateway.require_cloud_for_new_sessions | V2-009 | enforced after foundation gate acceptance | dependency_or_open_question_gated |
| erp_adapter_tally_catalog_pull_enabled | V2-033 | invalid for V2-033; live Tally pulls move to future local-agent work only | reserved_no_implementation_until_future_spec |
| erp_adapter_tally_connection_checks_enabled | V2-033 | invalid for V2-033; live Tally connection checks move to future local-agent work only | reserved_no_implementation_until_future_spec |
| erp_adapter_tally_enabled | V2-033 | default false; only certification metadata/manual-upload parsing may be scaffolded | phase1_default_off_certification_required |
| erp_adapter_tally_live_agent_enabled | V2-033 | invalid for V2-033; V2-034/future owns local-agent live reads | reserved_no_implementation_until_future_spec |
| erp_adapter_tally_odbc_enabled | V2-033 | invalid for live access; values-only tenant-export certification remains separate and default off | reserved_no_implementation_until_future_spec |
| erp_adapter_tally_stock_pull_enabled | V2-033 | invalid for V2-033; live stock pulls move to future local-agent work only | reserved_no_implementation_until_future_spec |
| erp_import.enabled | V2-033 | default false; ERP import source registration and parse APIs gated by V2-033 production gates | phase1_default_off_implementation |
| erp_import.tally_file_enabled | V2-033 | default false; certified Tally file export parsing requires V2-032 approval, current V2-033 certification, tenant/vendor fixture evidence, and rollout gates | phase1_default_off_certification_required |
| erp_import.marg_file_enabled | V2-033 | default false; certified Marg file export parsing requires V2-032 approval, current V2-033 certification, tenant/vendor fixture evidence, and rollout gates | phase1_default_off_certification_required |
| erp_import.infoshoppe_file_enabled | V2-033 | default false; certified InfoShoppe file export parsing requires V2-032 approval, current V2-033 certification, tenant/vendor fixture evidence, and rollout gates | phase1_default_off_certification_required |
| erp_import.generic_csv_xlsx_manual_upload_enabled | V2-033 | default false; manual-upload generic CSV/XLSX field-dictionary import gated by V2-029 finalized-upload evidence and V2-033 gates | phase1_default_off_implementation |
| erp_import.adapter_certification_enabled | V2-033 | default false; certification APIs and jobs gated by integrations/security approval and fixture evidence | phase1_default_off_certification_required |
| erp_import.production_apply_handoff_enabled | V2-033 | default false; V2-025 handoff only after accepted staging refs and downstream apply approval; no canonical writes without V2-025 gate | phase1_default_off_implementation |
| erp_import.one_time_password_handoff_enabled | V2-033 | default false; one-time secret-reference handoff only after V2-029 and security-owner approval; blocks by default | phase1_default_off_implementation |
| erp_import.emergency_stop | V2-033 | default false; fail-closed emergency stop cancels in-flight runs at checkpoints and blocks all new V2-033 writes when on | fail_closed_emergency_stop |
| erp_agent.allowlist_update_enabled | V2-034 | reserved; no implementation in this phase | reserved_no_implementation_until_future_spec |
| erp_agent.enabled | V2-034 | reserved; no implementation in this phase | reserved_no_implementation_until_future_spec |
| erp_agent.production_enablement_enabled | V2-034 | reserved; no activation until a future accepted numbered spec/ADR reopens the local agent | reserved_no_implementation_until_future_spec |
| erp_agent.proxy_config_enabled | V2-034 | reserved; no implementation in this phase | reserved_no_implementation_until_future_spec |
| erp_agent.reduced_security_keystore_exception_enabled | V2-034 | reserved; no implementation in this phase | reserved_no_implementation_until_future_spec |
| erp_agent.registration_enabled | V2-034 | reserved; no implementation in this phase | reserved_no_implementation_until_future_spec |
| erp_agent.sales_voucher_writeback_enabled | V2-034 | invalid; reject if present outside migration cleanup | migration_rejection_only |
| erp_agent.tenant_enabled | V2-034 | reserved; no implementation in this phase | reserved_no_implementation_until_future_spec |
| erp_agent.update_notices_enabled | V2-034 | reserved; no implementation in this phase | reserved_no_implementation_until_future_spec |
| erp_agent.work_units_enabled | V2-034 | reserved; no activation until a future accepted numbered spec/ADR reopens the local agent | reserved_no_implementation_until_future_spec |
| erp_agent.write_operations_enabled | V2-034 | invalid; reject if present outside migration cleanup | migration_rejection_only |
| erp_reconciliation_reports_enabled | V2-036 | default false; Phase 1 buildable for read-only reports only | phase1_default_off_implementation |
| erp_sync_catalog_import_enabled | V2-036 | default false; Phase 1 buildable for candidate materialization only | phase1_default_off_implementation |
| erp_sync_csv_export_enabled | V2-036 | default false; Phase 1 buildable for safe report exports only | phase1_default_off_implementation |
| erp_sync_engine_enabled | V2-036 | default false; Phase 1 buildable for manual-upload snapshots only | phase1_default_off_implementation |
| erp_sync_inventory_import_enabled | V2-036 | default false; optional Phase 1 stream only; must accept inventory-deferred profiles | phase1_default_off_implementation |
| erp_sync_operator_manual_run_enabled | V2-036 | default false; Phase 1 buildable for operator-triggered report-only jobs | phase1_default_off_implementation |
| erp_sync_price_import_enabled | V2-036 | default false; Phase 1 buildable for candidate materialization only | phase1_default_off_implementation |
| events.catalog.generation.enabled | V2-051 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| events.outbox.dispatcher.enabled | V2-051 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| events.outbox.publisher_validation_mode | V2-051 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| events.outbox.replay.enabled | V2-051 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| events.retention.archiver.enabled | V2-051 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| events.schema.dual_publish.enabled | V2-051 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| events.schema.enforce_pii_gate | V2-051 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| feature_flags.admin_writes_enabled | V2-048 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| feature_flags.experiment_logging_enabled | V2-048 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| feature_flags.remote_evaluation_enabled | V2-048 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| gst_b2c_dynamic_qr_enabled | V2-040 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| gst_catalog_reslab_enabled | V2-056 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| gst_credit_note_issue_enabled | V2-040 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| gst_future_b2c_irp_enabled | V2-040 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| gst_invoice_customer_download_enabled | V2-040 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| gst_invoice_exports_enabled | V2-040 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| gst_invoice_fail_closed_on_rate_unknown | V2-040 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| gst_invoice_native_enabled | V2-040 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| gst_invoice_pdf_enabled | V2-040 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| gst_irp_submission_enabled | V2-040 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| gst_notification_ingest_enabled | V2-056 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| gst_rate_pinning_enabled | V2-056 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| gst_rate_registry_enabled | V2-056 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| gst_reconsent_enabled | V2-056 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| i18n.ai_suggestions.enabled | V2-041 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| i18n.locale_picker.enabled | V2-041 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| i18n.notification_locale_fallback.enabled | V2-041 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| i18n.remote_ui_bundles.enabled | V2-041 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| i18n.search_localized_fields.enabled | V2-041 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| i18n.strict_missing_template_block.enabled | V2-041 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| i18n.tenant_overrides.enabled | V2-041 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| integration.adapter_mutating_commands.enabled | V2-002 | reserved; must remain disabled/absent until a future accepted native-connector spec reopens V2-002 | reserved_no_implementation_until_future_spec |
| integration.adapter_shadow_reads.enabled | V2-002 | reserved; must remain disabled/absent until a future accepted native-connector spec reopens V2-002 | reserved_no_implementation_until_future_spec |
| integration.byo_erp_read_only_import.enabled | V2-002 | reserved legacy name; Phase 1 BYO manual import uses V2-032+ flags instead | reserved_no_implementation_until_future_spec |
| integration.connector_inbound.enabled | V2-002 | reserved; must remain disabled/absent until a future accepted native-connector spec reopens V2-002 | reserved_no_implementation_until_future_spec |
| integration.cutover.enabled | V2-002 | reserved; must remain disabled/absent until a future accepted native-connector spec reopens V2-002 | reserved_no_implementation_until_future_spec |
| integration.replay.enabled | V2-002 | reserved; must remain disabled/absent until a future accepted native-connector spec reopens V2-002 | reserved_no_implementation_until_future_spec |
| integration.spine.enabled | V2-002 | reserved; must remain disabled/absent until a future accepted native-connector spec reopens V2-002 | reserved_no_implementation_until_future_spec |
| inter_outlet_transfer_enabled | V2-062 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| inventory.adjustment_apply.enabled | V2-057 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| inventory.auto_adjust.enabled | V2-057 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| inventory.erp_mirror.enabled | V2-057 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| inventory.scheduled_counts.enabled | V2-057 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| inventory.shrinkage_rollups.enabled | V2-057 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| inventory.spot_counts.enabled | V2-057 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| inventory.stock_corrections.enabled | V2-057 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| legal_hold_admin_enabled | V2-052 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| location.geocoding.enabled | V2-014 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| location.mapmyindia.route_fallback.enabled | V2-014 | reserved; no activation until a future accepted ADR/spec reopens MapmyIndia Routes; active boundary remains OSRM -> Redis/H3 cache -> low-confidence/unavailable | reserved_no_implementation_until_future_spec |
| location.osrm.routing.enabled | V2-014 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| location.osrm_graph_promote.enabled | V2-014 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| location.polygon_editor.enabled | V2-014 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| location.serviceability.enabled | V2-014 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| location.zone_publish.enabled | V2-014 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| magic_list.cart_apply_enabled | V2-022 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| magic_list.enabled | V2-022 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| magic_list.safety_case_creation_enabled | V2-022 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| magic_list.training_retention_enabled | V2-022 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| magic_list.worker_enabled | V2-022 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| merchant_qr_abuse_automation.enabled | V2-064 | default false; first stable build-start only; abuse automation requires V2-064-GATE-005 | first_stable_default_off_build_start_gated |
| merchant_qr_aggregate_analytics.enabled | V2-064 | default false; first stable build-start only; merchant analytics require V2-064-GATE-004 | first_stable_default_off_build_start_gated |
| merchant_qr_android_install_referrer.enabled | V2-064 | default false; first stable build-start only; Android attribution requires V2-064-GATE-002 evidence | first_stable_default_off_build_start_gated |
| merchant_qr_attribution.enabled | V2-064 | default false; first stable build-start only; production attribution gated by V2-064 evidence | first_stable_default_off_build_start_gated |
| merchant_qr_campaigns.enabled | V2-064 | default false; first stable build-start only; production campaign creation gated by V2-064 evidence | first_stable_default_off_build_start_gated |
| merchant_qr_emergency_disable | V2-064 | default false; first stable build-start kill switch; blocks new QR touches, suggestions, and campaign creation | first_stable_default_off_build_start_gated |
| merchant_qr_ios_universal_links.enabled | V2-064 | default false; first stable build-start only; Universal Links require V2-064-GATE-002 evidence | first_stable_default_off_build_start_gated |
| multi_outlet.routing_enabled | V2-062 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| multi_outlet_checkout_routing_enabled | V2-062 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| multi_outlet_enabled | V2-062 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| onboarding.act0.enabled | V2-006 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| onboarding.act0.hardware_preflight_required | V2-006 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| onboarding.act0.self_serve_otp_enabled | V2-006 | disabled until V2-006 and V2-026 proof-channel gates pass | dependency_or_open_question_gated |
| onboarding.act0.support_assisted_exceptions_enabled | V2-006 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| ondc.callbacks.dispatch.enabled | V2-031 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| ondc.catalog.publish.enabled | V2-031 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| ondc.channel_enabled | V2-031 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| ondc.igm.enabled | V2-031 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| ondc.np_msn.enabled | V2-031 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| ondc.order.confirm.enabled | V2-031 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| ondc.protocol.ingress.enabled | V2-031 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| ondc.registry.production.enabled | V2-031 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| ondc.rsf.enabled | V2-031 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| ondc.tax_ledger.enabled | V2-031 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| operator.inventory_counts_ui.enabled | V2-057 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator.shrinkage_ui.enabled | V2-057 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_audit_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_cancellations_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_home_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_login_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_notification_preferences_update_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_notifications_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_order_detail_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_orders_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_picking_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_platform_investigation_mode_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_production_actions_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_production_data_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_returns_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_riders_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_rto_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_scope_select_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_settlement_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_stock_corrections_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_substitutions_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_support_case_mode_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_support_handoff_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_support_provider_sync_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_console_v2_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_dashboard.v2_enabled | V2-013 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| operator_outlet_management_enabled | V2-062 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| operator_qr_campaign_dashboard.enabled | V2-064 | default false; first stable build-start only; operator route production rollout gated | first_stable_default_off_build_start_gated |
| operator_reorder_hint_alerts_enabled | V2-047 | disabled until owning rollout evidence passes | ready_but_deferred_scope |
| outlet_scoped_search_enabled | V2-062 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| overnight_prep.cod.enabled | V2-063 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| overnight_prep.cold_staging.enforce | V2-063 | enforced after foundation gate acceptance | deferred_or_future_scope |
| overnight_prep.customer_status.enabled | V2-063 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| overnight_prep.enabled | V2-063 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| overnight_prep.frozen.enabled | V2-063 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| overnight_prep.operator_ui.enabled | V2-063 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| owner_inventory_insights_enabled | V2-047 | disabled until owning rollout evidence passes | ready_but_deferred_scope |
| phone_change.self_service_enabled | V2-055 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| phone_change_flow_enabled | V2-055 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| phone_change_sensitive_action_freeze_enabled | V2-055 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| phone_change_support_override_enabled | V2-055 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| phone_recycle_passive_sweep_enabled | V2-055 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| phone_recycled_guard_enforce_high | V2-055 | enforced after foundation gate acceptance | dependency_or_open_question_gated |
| phone_recycled_guard_shadow_mode | V2-055 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| picker.device_pairing.enabled | V2-016 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| picker.edge_device_token.enabled | V2-016 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| picker.expo.enabled | V2-016 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| picker.handoff_otp_fallback.enabled | V2-016 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| picker.handoff_qr.enabled | V2-016 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| picker.native_mtls.required | V2-016 | default false for Phase 1; later mTLS gate requires Security/Product approval | dependency_or_open_question_gated |
| picker.offline_queue.enabled | V2-016 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| picker.scan_validation.enabled | V2-016 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| picker.substitution.enabled | V2-016 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| picker.weight_capture.enabled | V2-016 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| pilot.launch.checkout_enabled | V2-023 | disabled until owning rollout evidence passes | conditionally_ready_but_gated |
| pilot.launch.mobile_required | V2-023 | enforced after foundation gate acceptance | conditionally_ready_but_gated |
| pilot.launch.production_smoke_required | V2-023 | enforced after foundation gate acceptance | conditionally_ready_but_gated |
| pilot.launch.support_hours_enforced | V2-023 | enforced after foundation gate acceptance | conditionally_ready_but_gated |
| pilot.launch.tenant_enabled | V2-023 | disabled until owning rollout evidence passes | conditionally_ready_but_gated |
| platform.kill_switch.checkout_create_order_enabled | V2-048 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| platform.kill_switch.order_fulfillment_mutations_enabled | V2-048 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| platform.kill_switch.payment_capture_enabled | V2-048 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| platform.kill_switch.provider_webhook_processing_enabled | V2-048 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| post_delivery.auto_approval.enabled | V2-038 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| post_delivery.cold_chain_claims.enabled | V2-038 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| post_delivery.customer_returns.enabled | V2-038 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| post_delivery.high_value_two_person.enabled | V2-038 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| post_delivery.manual_bank_refunds.enabled | V2-038 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| post_delivery.operator_queue.enabled | V2-038 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| post_delivery.return_collection.enabled | V2-038 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| post_delivery.rider_failed_delivery.enabled | V2-038 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| post_delivery.support_create_on_behalf.enabled | V2-038 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| post_delivery.wallet_refunds.enabled | V2-038 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| post_delivery_exceptions.enabled | V2-038 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| pricing.adjustment_pricing_enabled | V2-039 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| pricing.atomic_budget_locking_required | V2-039 | enforced after foundation gate acceptance | dependency_or_open_question_gated |
| pricing.coupons_enabled | V2-039 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| pricing.enforce_mrp_cap | V2-039 | enforced after foundation gate acceptance | dependency_or_open_question_gated |
| pricing.global_promos_enabled | V2-039 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| pricing.operator_promo_crud_enabled | V2-039 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| pricing.platform_funded_promos_enabled | V2-039 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| pricing.promotions_enabled | V2-039 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| pricing.v2_engine_enabled | V2-039 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| privacy.destructive_actions_enabled | V2-027 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| privacy.erasure_intake_enabled | V2-027 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| privacy.export_intake_enabled | V2-027 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| privacy.provider_redaction_enabled | V2-027 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| privacy.secure_download_enabled | V2-027 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| privacy.support_on_behalf_enabled | V2-027 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| privacy.workers_execute_enabled | V2-027 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| provisioning.admin_action_requests.enabled | V2-021 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| provisioning.agent_allowlist.enforced | V2-021 | enforced after foundation gate acceptance | dependency_or_open_question_gated |
| provisioning.deprovision_dry_run.enabled | V2-021 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| provisioning.erp_auto_update_audit.enabled | V2-021 | reserved future-only; native ERPNext/Frappe auto-update evidence is not a current provisioning or launch blocker | reserved_no_implementation_until_future_spec |
| provisioning.module_graduation.enabled | V2-021 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| provisioning.secret_rotation.enabled | V2-021 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| provisioning.store_edge_bootstrap.enabled | V2-021 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| purchase_order_suggestion_bridge_enabled | V2-047 | default false; V2-047 remains deferred and this flag only reserves future advisory BYO export/bridge behavior | ready_but_deferred_scope |
| realtime.channel.orders_customer.enabled | V2-005 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| realtime.channel.picker_assignments.enabled | V2-005 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| realtime.channel.rider_assignments.enabled | V2-005 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| realtime.channel.support_incidents.enabled | V2-005 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| realtime.channel.tenant_orders.enabled | V2-005 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| realtime.event_dispatch.enabled | V2-005 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| realtime.event_log.shadow_write.enabled | V2-005 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| realtime.polling_fallback.enabled | V2-005 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| realtime.resume_hints.enqueue.enabled | V2-005 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| realtime.ws.auth_refresh.enabled | V2-005 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| realtime.ws.connect.enabled | V2-005 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| release.require_expo_runtime_check | V2-001 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| release.require_manifest_for_promotion | V2-001 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| release.require_migration_manifest | V2-001 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| release.require_smoke_before_close | V2-001 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| reorder_hint_bi_webhooks_enabled | V2-047 | disabled until owning rollout evidence passes | ready_but_deferred_scope |
| reorder_hints.enabled | V2-047 | disabled until owning rollout evidence passes | ready_but_deferred_scope |
| reorder_hints_enabled | V2-047 | disabled until owning rollout evidence passes | ready_but_deferred_scope |
| repo.enforce_dependency_policy | V2-001 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| repo.enforce_generated_client_drift | V2-001 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| repo.enforce_generic_spec_lint | V2-001 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| repo.enforce_stale_mobile_terms | V2-001 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| restricted_sku.enforcement_required | V2-046 | enforced after owning compliance gate acceptance | deferred_or_future_scope |
| restriction.category.age_18_plus_general.enabled | V2-046 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| restriction.category.alcohol_beer.enabled | V2-046 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| restriction.category.alcohol_spirits.enabled | V2-046 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| restriction.category.alcohol_wine.enabled | V2-046 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| restriction.category.lottery.enabled | V2-046 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| restriction.category.medicine_schedule_h.enabled | V2-046 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| restriction.category.medicine_schedule_x.enabled | V2-046 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| restriction.category.nicotine_or_vape.enabled | V2-046 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| restriction.category.regulated_food_or_colorant.enabled | V2-046 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| restriction.category.sharp_blade.enabled | V2-046 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| restriction.category.tobacco.enabled | V2-046 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| restriction.delivery_evidence_upload.enabled | V2-046 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| restriction.global.enabled | V2-046 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| restriction.proof_upload.enabled | V2-046 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| retention_cold_storage_migrate_enabled | V2-052 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| retention_physical_delete_enabled | V2-052 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| retention_policy_admin_enabled | V2-052 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| rider_tipping.enabled | V2-058 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| rider_tipping_customer_expo_enabled | V2-058 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| rider_tipping_enabled | V2-058 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| rider_tipping_operator_console_enabled | V2-058 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| rider_tipping_operator_refund_enabled | V2-058 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| rider_tipping_rider_expo_summary_enabled | V2-058 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| rider_tipping_transfer_worker_enabled | V2-058 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| risk_enforce_auth | V2-043 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| risk_enforce_checkout | V2-043 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| risk_enforce_cod | V2-043 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| risk_enforce_coupon | V2-043 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| risk_enforce_payment_refund | V2-043 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| risk_enforce_support | V2-043 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| risk_engine_enabled | V2-043 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| risk_operator_queue_enabled | V2-043 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| risk_rule_editor_enabled | V2-043 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| risk_shadow_mode | V2-043 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| sku_velocity_rollup_enabled | V2-047 | disabled until owning rollout evidence passes | ready_but_deferred_scope |
| subscriptions.auto_substitution_enabled | V2-045 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| subscriptions.customer_create_enabled | V2-045 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| subscriptions.enabled | V2-045 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| subscriptions.fake_payment_adapter_enabled | V2-045 | disabled in production; permitted only for local/CI/staging fixture paths after owning test gates pass | ready_for_immediate_implementation |
| subscriptions.generator_enabled | V2-045 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| subscriptions.live_recurring_payments_enabled | V2-045 | disabled until RBI/provider/legal/payment gates pass | deferred_or_future_scope |
| subscriptions.operator_manage_enabled | V2-045 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| subscriptions.wallet_settlement_enabled | V2-045 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| substitution_policy.enabled | V2-059 | disabled until owning rollout evidence passes | ready_for_review_not_integrator_approved |
| support.attachment_external_sync.enabled | V2-042 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| support.concierge.enabled | V2-042 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| support.email_channel.enabled | V2-042 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| support.freshdesk_sync.enabled | V2-042 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| support.in_app_ticketing.enabled | V2-042 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| support.nps_prompt.enabled | V2-042 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| surge_pricing.enabled | V2-060 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| tally.live_agent.enabled | V2-065 | default false; enables only production use of the accepted V2-065 Tally local-agent lane after production gates pass | dependency_or_open_question_gated |
| tally.writeback.sales_voucher_enabled | V2-065 | default false; tenant-scoped after TallyConnector fork, support, finance/tax, and duplicate-write gates pass | dependency_or_open_question_gated |
| tally.writeback.emergency_pause | V2-065 | default false; fail-closed pause for new Tally write commands while preserving receipt ingestion | fail_closed_emergency_stop |
| tenant.ondc.enabled | V2-031 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| tenant_data_export.enabled | V2-061 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| tenant_export.download.enabled | V2-061 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| tenant_export.enabled | V2-061 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| tenant_export.full_pii.enabled | V2-061 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| tenant_export.offboarding_window.enabled | V2-061 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| tenant_export.standard.enabled | V2-061 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| tenant_export.worker.enabled | V2-061 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| third_party_delivery.fake_provider.enabled | V2-019 | disabled until owning rollout evidence passes; no live provider traffic authorized | deferred_or_future_scope |
| third_party_delivery.global_enabled | V2-019 | default false in all environments unless explicit rollout evidence changes it | deferred_or_future_scope |
| third_party_delivery.live_booking.enabled | V2-019 | disabled until provider contracts, credentials, city/SLA/commercial terms, privacy/security approvals, and support runbooks pass | deferred_or_future_scope |
| third_party_delivery.provider.borzo.production_enabled | V2-019 | disabled until Borzo production certification and owning rollout evidence pass | deferred_or_future_scope |
| third_party_delivery.provider.borzo.sandbox_enabled | V2-019 | disabled until Borzo sandbox certification and owning rollout evidence pass | deferred_or_future_scope |
| third_party_delivery.provider.dunzo.retired | V2-019 | default true; Dunzo remains retired unless a future accepted provider spec reopens it | reserved_no_implementation_until_future_spec |
| third_party_delivery.provider.porter.production_enabled | V2-019 | disabled until Porter production certification and owning rollout evidence pass | deferred_or_future_scope |
| third_party_delivery.provider.porter.sandbox_enabled | V2-019 | disabled until Porter sandbox certification and owning rollout evidence pass | deferred_or_future_scope |
| third_party_delivery.shadow_quote.enabled | V2-019 | disabled until owning rollout evidence passes; quote output remains advisory only | deferred_or_future_scope |
| uploads.client_uploads.enabled | V2-029 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| uploads.external_provider_fetch.enabled | V2-029 | default false; disabled until V2-029 external materialization, source fetch ticket, SSRF, scan/process, V2-052 retention binding, and catalog image enrichment gates pass | dependency_or_open_question_gated |
| uploads.invoice_artifact_registration.enabled | V2-029 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| uploads.malware_quarantine.enforce | V2-029 | enforced after foundation gate acceptance | ready_for_immediate_implementation |
| uploads.public_catalog_cdn.enabled | V2-029 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| uploads.retention_sweeper.apply | V2-029 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| uploads.sensitive_downloads.enabled | V2-029 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| uploads.service.enabled | V2-029 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| uploads.support_attachments.enabled | V2-029 | disabled until owning rollout evidence passes | ready_for_immediate_implementation |
| v2_059_auto_substitution_enabled | V2-059 | disabled until owning rollout evidence passes | ready_for_review_not_integrator_approved |
| v2_059_cold_chain_delivery_decision_enabled | V2-059 | disabled until owning rollout evidence passes | ready_for_review_not_integrator_approved |
| v2_059_cold_chain_dispatch_block_enabled | V2-059 | disabled until owning rollout evidence passes | ready_for_review_not_integrator_approved |
| v2_059_cold_chain_sla_enabled | V2-059 | disabled until owning rollout evidence passes | ready_for_review_not_integrator_approved |
| v2_059_customer_preferences_enabled | V2-059 | disabled until owning rollout evidence passes | ready_for_review_not_integrator_approved |
| v2_059_manual_temperature_required | V2-059 | enforced after foundation gate acceptance | ready_for_review_not_integrator_approved |
| v2_059_operator_breach_override_enabled | V2-059 | disabled until owning rollout evidence passes | ready_for_review_not_integrator_approved |
| v2_059_picker_proposals_enabled | V2-059 | disabled until owning rollout evidence passes | ready_for_review_not_integrator_approved |
| v2_059_price_protection_enabled | V2-059 | disabled until owning rollout evidence passes | ready_for_review_not_integrator_approved |
| v2_059_substitution_policy_enabled | V2-059 | disabled until owning rollout evidence passes | ready_for_review_not_integrator_approved |
| wallet.accounting_export_enabled | V2-044 | disabled until finance/legal/accounting export gates pass | deferred_or_future_scope |
| wallet.checkout_redemption_enabled | V2-044 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| wallet.cod_refund_to_wallet_enabled | V2-044 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| wallet.customer_surface_enabled | V2-044 | disabled until wallet customer-surface rollout gates pass | deferred_or_future_scope |
| wallet.discount_before_tax_enabled | V2-044 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| wallet.enabled | V2-044 | disabled until owning rollout evidence passes | dependency_or_open_question_gated |
| wallet.expiry_sweeper_enabled | V2-044 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| wallet.freeze_tools_enabled | V2-044 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| wallet.legal_tax_policy_approved | V2-044 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| wallet.loyalty_tiers_enabled | V2-044 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| wallet.manual_adjustments_enabled | V2-044 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| wallet.manual_credit_enabled | V2-044 | disabled until manual goodwill approval workflow and finance gates pass | deferred_or_future_scope |
| wallet.migration_import_enabled | V2-044 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| wallet.promotional_credits_enabled | V2-044 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| wallet.refund_to_wallet_enabled | V2-044 | disabled until owning rollout evidence passes | deferred_or_future_scope |
| wallet.subscription_perks_enabled | V2-044 | disabled until owning rollout evidence passes | deferred_or_future_scope |
