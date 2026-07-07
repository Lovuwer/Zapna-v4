# Metric And Alert Registry

Seeded from worker `introduced_metrics` on 2026-06-13 and reconciled against active `specs/V2-*.md` metric tables/lists on 2026-06-17. Owning specs define exact thresholds; this file centralizes names and review severity.

| Metric | Owner Spec | Baseline Alert Review | Integrator Class |
| --- | --- | --- | --- |
| admin_approval_expired_total | V2-030 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| admin_approval_pending_total | V2-030 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| admin_config_apply_seconds | V2-030 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| admin_config_change_requests_total | V2-030 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| admin_dashboard_bootstrap_total | V2-030 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| admin_dashboard_route_load_seconds | V2-030 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| admin_permission_denied_total | V2-030 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| admin_product_analytics_emit_total | V2-030 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| admin_recovery_actions_total | V2-030 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| admin_revenue_export_jobs_total | V2-030 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| admin_revenue_queries_total | V2-030 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| admin_team_mutations_total | V2-030 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| admin_tenant_owner_pii_copy_events_total | V2-030 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| admin_tenant_owner_pii_reveals_total | V2-030 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| ai_cost_settlement_retry_total | V2-022 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ai_gateway_cache_hits_total | V2-022 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ai_gateway_call_duration_seconds | V2-022 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ai_gateway_calls_total | V2-022 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ai_gateway_cost_actual_paise_total | V2-022 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ai_gateway_cost_reserved_paise_total | V2-022 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ai_gateway_pii_scrubs_total | V2-022 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ai_gateway_provider_failures_total | V2-022 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| ai_gateway_rate_limited_total | V2-022 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ai_gateway_schema_rejections_total | V2-022 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ai_gateway_tokens_total | V2-022 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ai_region_policy_blocks_total | V2-022 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ai_safety_case_open_total | V2-022 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| api_client_compatibility_decisions_total | V2-050 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| api_contract_breaking_change_detected_total | V2-050 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| api_version_blocked_client_support_requests_total | V2-050 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| api_version_deprecation_headers_total | V2-050 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| api_version_eas_rollout_decisions_total | V2-050 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| api_version_registry_mismatch_total | V2-050 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| api_version_route_requests_total | V2-050 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| api_version_sunset_gate_pass | V2-050 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| api_version_sunset_responses_total | V2-050 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| api_version_unsupported_route_requests_total | V2-050 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| auth_audit_write_failure_total | V2-026 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| auth_device_risk_decision_total | V2-026 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| auth_identity_adapter_context_total | V2-026 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| auth_identity_adapter_latency_seconds | V2-026 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| auth_kratos_session_evidence_total | V2-026 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| auth_number_intelligence_check_total | V2-026 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| auth_proof_handoff_total | V2-026 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| auth_proof_provider_latency_seconds | V2-026 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| auth_proof_send_total | V2-026 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| auth_rate_limit_denied_total | V2-026 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| auth_rate_limit_postgres_fallback_active | V2-026 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| auth_raw_phone_access_total | V2-026 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| auth_step_up_challenge_total | V2-026 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| auth_step_up_denied_total | V2-026 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| auth_step_up_token_consume_total | V2-026 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| auth_step_up_unregistered_route_consume_success_total | V2-026 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| auth_support_recovery_two_person_violation_total | V2-026 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| auth_support_recovery_total | V2-026 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| auth_two_person_approval_total | V2-026 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| byo_erp_ai_mapping_eval_result_total | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| byo_erp_canonical_apply_total | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| byo_erp_dependency_gate_blocked_total | V2-037 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| byo_erp_dry_run_total | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| byo_erp_forbidden_external_authority_attempt_total | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| byo_erp_mapping_review_total | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| byo_erp_onboarding_sessions_total | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| byo_erp_onboarding_step_duration_seconds | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| byo_erp_rate_limited_total | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| byo_erp_reconciliation_gate_total | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| byo_erp_rollback_native_manual_total | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| byo_erp_sample_upload_total | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| byo_erp_source_selection_total | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| byo_erp_support_escalations_total | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| byo_erp_validation_failures_total | V2-037 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| catalog_admin_correction_reopens_total | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_admin_corrections_total | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_ai_extraction_requests_total | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_ai_mapping_false_accepts_total | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_ai_mapping_field_corrections_total | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_ai_mapping_override_rate | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_apply_failures_total | V2-025 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| catalog_barcode_conflicts_total | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_checkout_snapshot_rejections_total | V2-024 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_compat_view_read_total | V2-024 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_dedup_blast_radius_listings | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_dedup_candidates_total | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_duplicate_candidate_total | V2-024 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_duplicate_exception_abuse_total | V2-024 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_global_merge_affected_listings | V2-024 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_import_apply_failures_total | V2-024 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| catalog_import_approval_abuse_total | V2-024 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_import_rows_total | V2-024 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_import_scan_results_total | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_import_stage_duration_seconds | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_import_time_to_completion_seconds | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_import_validation_errors_total | V2-025 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| catalog_index_dlq_rows | V2-018 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| catalog_index_document_divergence_total | V2-018 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| catalog_index_events_emitted_total | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_index_events_processed_total | V2-018 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| catalog_index_freshness_seconds | V2-018 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| catalog_index_outbox_backlog_rows | V2-018 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| catalog_index_outbox_lag_seconds | V2-018 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| catalog_index_rebuild_duration_seconds | V2-018 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| catalog_ingestion_batch_duration_seconds | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_ingestion_batches_total | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_ingestion_rows_total | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_inventory_sync_lag_seconds | V2-024 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_listing_sync_lag_seconds | V2-024 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_mapping_proposals_total | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_match_candidates_total | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_meilisearch_task_failures_total | V2-018 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| catalog_moderation_decision_latency_seconds | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_moderation_items_total | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_moderation_sla_seconds | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_mrp_violation_total | V2-024 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_quantity_precision_rejections_total | V2-024 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_quarantine_open_total | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_rls_denied_total | V2-024 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_search_latency_seconds | V2-018 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| catalog_search_requests_total | V2-018 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| catalog_search_tenant_filter_denied_total | V2-018 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| catalog_stock_confidence_manipulation_total | V2-024 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| catalog_support_cases_total | V2-025 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| checkout_confirm_requests_total | V2-003 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| checkout_intent_requests_total | V2-003 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| cold_chain_breaches_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| cold_chain_claim_total | V2-038 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| cold_chain_classification_unknown_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| cold_chain_customer_reject_items_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| cold_chain_customer_reject_order_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| cold_chain_dispatch_blocked_total | V2-059 | P0/P1 candidate; confirm in owning spec alert table | ready_for_review_not_integrator_approved |
| cold_chain_dispatch_to_delivery_seconds | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| cold_chain_item_events_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| cold_chain_packed_dwell_seconds | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| cold_chain_pick_to_pack_seconds | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| cold_chain_rto_discard_required_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| cold_chain_substitution_denied_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| cold_chain_temperature_reading_missing_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| cold_chain_temperature_readings_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| cold_chain_total_outside_control_seconds | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| commerce_order_state_transitions_total | V2-003 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| commerce_outbox_dlq_total | V2-003 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| commerce_outbox_lag_seconds | V2-003 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| connector_inbound_events_total | V2-002 | P2/P3 unless future owning spec states higher | reserved_no_implementation_until_future_spec |
| connector_signature_failures_total | V2-002 | P0/P1 candidate if future native connector scope reopens | reserved_no_implementation_until_future_spec |
| delivery_options_quote_duration_seconds | V2-028 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| delivery_options_quote_total | V2-028 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| delivery_rider_assignment_fail_total | V2-028 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| delivery_slot_hold_conflict_total | V2-028 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| delivery_slot_hold_expired_total | V2-028 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| delivery_slot_hold_total | V2-028 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| delivery_store_closed_after_payment_total | V2-028 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| dpdp_access_export_active | V2-053 | P2/P3 unless owning spec states higher | conditionally_ready_but_gated |
| dpdp_access_export_artifact_bytes | V2-053 | P2/P3 unless owning spec states higher | conditionally_ready_but_gated |
| dpdp_access_export_artifact_delete_lag_seconds | V2-053 | P2/P3 unless owning spec states higher | conditionally_ready_but_gated |
| dpdp_access_export_class_duration_seconds | V2-053 | P2/P3 unless owning spec states higher | conditionally_ready_but_gated |
| dpdp_access_export_dlq_total | V2-053 | P2/P3 unless owning spec states higher | conditionally_ready_but_gated |
| dpdp_access_export_download_attempts_total | V2-053 | P2/P3 unless owning spec states higher | conditionally_ready_but_gated |
| dpdp_access_export_grant_active | V2-053 | P2/P3 unless owning spec states higher | conditionally_ready_but_gated |
| dpdp_access_export_job_lag_seconds | V2-053 | P2/P3 unless owning spec states higher | conditionally_ready_but_gated |
| dpdp_access_export_packaging_duration_seconds | V2-053 | P2/P3 unless owning spec states higher | conditionally_ready_but_gated |
| dpdp_access_export_requests_total | V2-053 | P2/P3 unless owning spec states higher | conditionally_ready_but_gated |
| dpdp_access_export_sla_seconds_remaining | V2-053 | P2/P3 unless owning spec states higher | conditionally_ready_but_gated |
| dpdp_access_export_state_transition_total | V2-053 | P2/P3 unless owning spec states higher | conditionally_ready_but_gated |
| dr_active_region | V2-054 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| dr_alert_route_missing_total | V2-054 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| dr_backup_chain_gap_total | V2-054 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| dr_backup_restore_last_success_timestamp | V2-054 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| dr_dependency_blocked_total | V2-054 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| dr_dns_flip_duration_seconds | V2-054 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| dr_evidence_redaction_failures_total | V2-054 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| dr_failover_rto_seconds | V2-054 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| dr_last_drill_age_days | V2-054 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| dr_mobile_compat_smoke_success | V2-054 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| dr_object_replication_lag_seconds | V2-054 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| dr_object_restore_failures_total | V2-054 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| dr_outbox_replay_lag_seconds | V2-054 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| dr_payment_replay_smoke_success | V2-054 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| dr_promotion_state | V2-054 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| dr_replication_lag_seconds | V2-054 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| dr_restore_drill_duration_seconds | V2-054 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| dr_restore_drill_failures_total | V2-054 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| dr_rpo_breach_total | V2-054 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| dr_search_reindex_lag_seconds | V2-054 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| dr_secret_replica_age_seconds | V2-054 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| dr_webhook_reconciliation_lag_seconds | V2-054 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| e2e_first_tenant_assertion_total | V2-007 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| e2e_first_tenant_catalog_sync_seconds | V2-007 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| e2e_first_tenant_checkout_saga_seconds | V2-007 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| e2e_first_tenant_evidence_redaction_failure_total | V2-007 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| e2e_first_tenant_fake_contract_missing_total | V2-007 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| e2e_first_tenant_idempotency_replay_total | V2-007 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| e2e_first_tenant_isolation_failure_total | V2-007 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| e2e_first_tenant_rollback_rehearsal_total | V2-007 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| e2e_first_tenant_run_total | V2-007 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| e2e_first_tenant_step_duration_seconds | V2-007 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| e2e_first_tenant_ws_event_seconds | V2-007 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| eas_update_rollout_error_rate | V2-050 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| edge_auth_denials_total | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_auth_denied_total | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_cert_days_until_expiry | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_cloud_sync_state | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_command_duration_seconds | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_command_total | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_dead_letter_total | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_disk_free_bytes | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_egress_blocked_total | V2-009 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| edge_event_delivery_total | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_event_outbox_depth | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_event_outbox_oldest_age_seconds | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_gateway_state | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_gateway_up | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_hardware_device_online | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_hardware_failure_total | V2-009 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| edge_hardware_health_status | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_hardware_read_errors_total | V2-009 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| edge_outbox_dlq_total | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_outbox_drain_rate_events_per_minute | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_outbox_duplicate_delivery_total | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_outbox_oldest_unsynced_age_seconds | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_outbox_queue_depth | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_outbox_tenant_mismatch_total | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_preflight_check_duration_ms | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_preflight_run_total | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_print_job_total | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_scale_reading_total | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_scanner_events_total | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_support_bundle_access_total | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_support_bundle_generated_total | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_update_attempt_total | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_update_rollback_total | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| edge_update_total | V2-009 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_adapter_agent_roundtrip_seconds | V2-033 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_adapter_connection_check_stage_total | V2-033 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_adapter_cursor_replay_total | V2-033 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| erp_adapter_dropped_rows_total | V2-033 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_adapter_extract_rows_total | V2-033 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_adapter_readonly_violation_total | V2-033 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_adapter_request_duration_seconds | V2-033 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_adapter_requests_total | V2-033 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_adapter_source_change_total | V2-033 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_auto_update_audit_total | V2-021 | P2/P3 if future native ERPNext/Frappe scope reopens | reserved_no_implementation_until_future_spec |
| erp_auto_update_drift_total | V2-021 | P2/P3 if future native ERPNext/Frappe scope reopens | reserved_no_implementation_until_future_spec |
| erp_connector_call_duration_seconds | V2-036 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_connector_selection_total | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_credentials_handoff_failures_total | V2-037 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| erp_dry_run_duration_seconds | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_dry_run_failures_total | V2-037 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| erp_external_flip_total | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_import_certification_total | V2-033 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_import_checksum_mismatch_total | V2-033 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_import_downstream_blocked_batches_total | V2-033 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| erp_import_parse_duration_seconds | V2-033 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_import_parser_errors_total | V2-033 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_import_pii_detected_total | V2-033 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_import_rows_total | V2-033 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_import_source_files_total | V2-033 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_import_worker_retries_total | V2-033 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_import_writeback_blocked_total | V2-033 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| erp_mapping_business_conversion_total | V2-035 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_mapping_confidence_bucket_total | V2-035 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_mapping_cost_blocked_total | V2-035 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| erp_mapping_cost_reserved_paise_total | V2-035 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_mapping_drift_detected_total | V2-035 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_mapping_duration_ms | V2-035 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_mapping_hot_path_violation_total | V2-035 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_mapping_llm_call_total | V2-035 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_mapping_operator_edit_total | V2-035 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_mapping_profile_activation_total | V2-035 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_mapping_profile_rollback_total | V2-035 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| erp_mapping_provider_call_total | V2-035 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_mapping_required_field_gap_total | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_mapping_review_completion_seconds | V2-035 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_mapping_run_total | V2-035 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_mapping_sample_rejected_total | V2-035 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_mapping_schema_rejection_total | V2-035 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_mapping_token_estimate_total | V2-035 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_mapping_unknown_tool_call_total | V2-035 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_mapping_validation_failure_total | V2-035 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| erp_native_rollback_total | V2-037 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| erp_onboarding_blockers_total | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_onboarding_sessions_total | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_onboarding_step_duration_seconds | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_onboarding_support_escalations_total | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| erp_operator_review_queue_depth | V2-036 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_reconciliation_delta_rows_total | V2-036 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_reconciliation_gate_failures_total | V2-037 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| erp_reconciliation_run_total | V2-036 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_sample_upload_failures_total | V2-037 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| erp_sync_auto_apply_blocked_total | V2-036 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| erp_sync_conflict_total | V2-036 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_sync_cursor_lag_seconds | V2-036 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_sync_dlq_total | V2-036 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_sync_export_total | V2-036 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_sync_job_duration_seconds | V2-036 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_sync_job_total | V2-036 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_sync_rows_total | V2-036 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_sync_source_snapshot_total | V2-036 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_sync_stale_drop_total | V2-036 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_sync_stale_snapshot_total | V2-036 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| erp_sync_writeback_blocked_total | V2-036 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| event_catalog_generation_failures_total | V2-051 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| event_consumer_idempotency_replays_total | V2-051 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| event_mvp_schema_gate_failures_total | V2-051 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| event_payload_validation_failures_total | V2-051 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| event_pii_policy_violations_total | V2-051 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| event_registry_snapshot_mismatch_total | V2-051 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| event_schema_compatibility_failures_total | V2-051 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| express_sla_at_risk_total | V2-028 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| express_sla_breach_total | V2-028 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| express_sla_refund_intent_total | V2-028 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| external_checkout_block_violation_total | V2-037 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| failed_delivery_attempt_total | V2-038 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| failed_delivery_gps_rejected_total | V2-038 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| feature_experiment_conversion_total | V2-048 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| feature_experiment_estimated_exposure_total | V2-048 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| feature_experiment_event_rejected_total | V2-048 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| feature_experiment_exposure_total | V2-048 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| feature_flag_admin_write_total | V2-048 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| feature_flag_cache_hit_total | V2-048 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| feature_flag_cache_invalidation_lag_seconds | V2-048 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| feature_flag_default_fallback_total | V2-048 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| feature_flag_emergency_disable_total | V2-048 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| feature_flag_evaluation_latency_ms | V2-048 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| feature_flag_evaluation_total | V2-048 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| feature_flag_event_schema_lint_total | V2-048 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| feature_flag_runbook_command_total | V2-048 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| feature_flag_sdk_parity_mismatch_total | V2-048 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| feature_flag_stale_open_total | V2-048 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| gst_audit_write_failed_total | V2-056 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| gst_b2c_qr_generate_total | V2-040 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_b2c_qr_verify_fail_total | V2-040 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| gst_correction_case_total | V2-040 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_credit_note_issue_fail_total | V2-040 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| gst_credit_note_issue_total | V2-040 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_gate_evidence_missing_total | V2-040 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_invoice_cross_tenant_denial_total | V2-040 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_invoice_export_bytes_total | V2-040 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_invoice_export_duration_ms | V2-040 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_invoice_irp_cancel_total | V2-040 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_invoice_irp_deadline_risk_total | V2-040 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_invoice_irp_lag_seconds | V2-040 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_invoice_irp_reject_total | V2-040 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_invoice_irp_submit_total | V2-040 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_invoice_issue_duration_ms | V2-040 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_invoice_issue_fail_total | V2-040 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| gst_invoice_issue_total | V2-040 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_invoice_legal_hold_total | V2-040 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_invoice_pdf_hash_mismatch_total | V2-040 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_invoice_pdf_render_duration_ms | V2-040 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_invoice_pdf_render_fail_total | V2-040 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| gst_invoice_reconcile_mismatch_total | V2-040 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_invoice_retention_due_total | V2-040 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_pin_created_total | V2-056 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_pin_expired_total | V2-056 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_production_gate_block_total | V2-056 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_publication_activation_total | V2-056 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_rate_drift_total | V2-056 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_rate_lookup_duration_ms | V2-056 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_rate_lookup_missing_total | V2-056 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_rate_lookup_total | V2-056 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_rate_reconcile_mismatch_total | V2-056 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_reconsent_cases | V2-056 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_reconsent_timeout_total | V2-056 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_refund_intent_created_total | V2-056 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| gst_refund_intent_failed_total | V2-056 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| gst_reslab_items_total | V2-056 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_reslab_lag_seconds | V2-056 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| gst_shadow_compare_total | V2-056 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| i18n_bundle_generation_seconds | V2-041 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| i18n_cache_invalidation_lag_seconds | V2-041 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| i18n_fallback_hits_total | V2-041 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| i18n_icu_validation_failure_total | V2-041 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| i18n_locale_approval_state_change_total | V2-041 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| i18n_locale_resolution_total | V2-041 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| i18n_notification_template_missing_total | V2-041 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| i18n_publish_batch_total | V2-041 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| i18n_raw_ui_key_render_total | V2-041 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| i18n_search_projection_lag_seconds | V2-041 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| i18n_translation_review_queue_depth | V2-041 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| integration_cutover_mismatch_total | V2-002 | P0/P1 candidate if future native connector scope reopens | reserved_no_implementation_until_future_spec |
| integration_erp_call_latency_seconds | V2-002 | P2/P3 if future native connector scope reopens | reserved_no_implementation_until_future_spec |
| integration_erp_call_total | V2-002 | P2/P3 if future native connector scope reopens | reserved_no_implementation_until_future_spec |
| integration_erp_circuit_open_total | V2-002 | P2/P3 if future native connector scope reopens | reserved_no_implementation_until_future_spec |
| integration_event_consumer_errors_total | V2-002 | P2/P3 if future native connector scope reopens | reserved_no_implementation_until_future_spec |
| integration_event_consumer_lag_seconds | V2-002 | P2/P3 if future native connector scope reopens | reserved_no_implementation_until_future_spec |
| integration_outbox_depth | V2-002 | P2/P3 if future native connector scope reopens | reserved_no_implementation_until_future_spec |
| integration_outbox_events_total | V2-002 | P2/P3 if future native connector scope reopens | reserved_no_implementation_until_future_spec |
| integration_outbox_lag_seconds | V2-002 | P2/P3 if future native connector scope reopens | reserved_no_implementation_until_future_spec |
| integration_replay_requests_total | V2-002 | P0/P1 candidate if future native connector scope reopens | reserved_no_implementation_until_future_spec |
| integration_retention_purge_total | V2-002 | P2/P3 if future native connector scope reopens | reserved_no_implementation_until_future_spec |
| integration_setup_funnel_total | V2-002 | P2/P3 if future native connector scope reopens | reserved_no_implementation_until_future_spec |
| integration_tenant_resolver_latency_seconds | V2-002 | P2/P3 if future native connector scope reopens | reserved_no_implementation_until_future_spec |
| integration_tenant_resolver_lookup_total | V2-002 | P2/P3 if future native connector scope reopens | reserved_no_implementation_until_future_spec |
| integration_worker_tenant_context_errors_total | V2-002 | P0/P1 candidate if future native connector scope reopens | reserved_no_implementation_until_future_spec |
| inter_outlet_transfer_stale_seconds | V2-062 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| inter_outlet_transfer_state_total | V2-062 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| inventory_adjustment_apply_failures_total | V2-057 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| inventory_adjustment_failed_reconcile_total | V2-057 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| inventory_adjustment_forward_fix_total | V2-057 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| inventory_adjustment_reversal_total | V2-057 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| inventory_adjustment_separation_denied_total | V2-057 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| inventory_adjustments_applied_total | V2-057 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| inventory_balance_unknown_total | V2-024 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| inventory_count_dlq_total | V2-057 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| inventory_count_freeze_active | V2-057 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| inventory_count_freeze_duration_seconds | V2-057 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| inventory_count_items_total | V2-057 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| inventory_count_manual_entry_ratio | V2-057 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| inventory_count_sessions_total | V2-057 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| inventory_customer_stock_quantity_leak_denied_total | V2-057 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| inventory_erp_mirror_lag_seconds | V2-057 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| inventory_movement_ledger_append_total | V2-024 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| inventory_rls_denied_total | V2-057 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| inventory_shrinkage_rollup_lag_seconds | V2-057 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| inventory_stock_correction_direct_apply_denied_total | V2-057 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| inventory_support_recovery_actions_total | V2-057 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| inventory_unknown_recategorization_rate | V2-057 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| inventory_variance_qty_milliunits_abs_total | V2-057 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| inventory_variance_value_paise_abs_total | V2-057 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| location_cache_invalidation_lag_seconds | V2-014 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| location_delivery_zone_invalid_total | V2-014 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| location_delivery_zone_overlap_total | V2-014 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| location_delivery_zone_publish_total | V2-014 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| location_eta_duration_seconds | V2-014 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| location_eta_requests_total | V2-014 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| location_geocode_duration_seconds | V2-014 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| location_geocode_requests_total | V2-014 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| location_osrm_graph_age_seconds | V2-014 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| location_osrm_route_failures_total | V2-014 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| location_osrm_up | V2-014 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| location_provider_cache_hit_total | V2-014 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| location_provider_rate_limited_total | V2-014 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| location_serviceability_checks_total | V2-014 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| location_serviceability_duration_seconds | V2-014 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| loyalty_tier_changed_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| loyalty_tier_recomputed_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| magic_list_image_deleted_total | V2-022 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| magic_list_jobs_total | V2-022 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| magic_list_manual_fallback_total | V2-022 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| magic_list_match_confidence_bucket_total | V2-022 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| magic_list_safety_rejections_total | V2-022 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| magic_list_stage_duration_seconds | V2-022 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| merchant_qr_abuse_case_created_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_abuse_case_transitioned_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_abuse_scoring_risk_high_total | V2-064 | P0/P1 candidate; confirm in owning spec alert table | first_stable_default_off_build_start_gated |
| merchant_qr_analytics_threshold_suppressed_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_app_link_open_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_attribution_confidence_mix | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_attribution_dropoff_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_attribution_expired_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_campaign_created_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_campaign_expired_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_campaign_expiry_sweep_failures_total | V2-064 | P0/P1 candidate; confirm in owning spec alert table | first_stable_default_off_build_start_gated |
| merchant_qr_campaign_expiry_sweep_lag_seconds | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_campaign_rate_limited_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_campaign_replay_detected_total | V2-064 | P0/P1 candidate; confirm in owning spec alert table | first_stable_default_off_build_start_gated |
| merchant_qr_campaign_revoked_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_campaign_signature_invalid_total | V2-064 | P0/P1 candidate; confirm in owning spec alert table | first_stable_default_off_build_start_gated |
| merchant_qr_campaign_suspended_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_dashboard_suppression_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_first_open_attributed_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_first_order_attributed_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_fraud_filtered_scan_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_install_referrer_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_invalid_signature_spike_total | V2-064 | P0/P1 candidate; confirm in owning spec alert table | first_stable_default_off_build_start_gated |
| merchant_qr_landing_page_view_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_preference_to_order_conversion_rate | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_rejected_touch_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_repeat_order_attributed_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_scan_spike_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_scan_to_install_conversion_rate | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_scan_to_preference_conversion_rate | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_scan_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_store_redirect_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_suspended_merchant_scan_attempt_total | V2-064 | P0/P1 candidate; confirm in owning spec alert table | first_stable_default_off_build_start_gated |
| merchant_qr_touch_rollup_freshness_lag_seconds | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| merchant_qr_unique_scan_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| mobile_active_installs | V2-050 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| mobile_force_upgrade_responses_total | V2-050 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| multi_outlet_backfill_lag_seconds | V2-062 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| multi_outlet_route_reconcile_mismatch_total | V2-062 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| onboarding_preflight_api_errors_total | V2-006 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| onboarding_preflight_api_latency_seconds | V2-006 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| onboarding_preflight_audit_read_total | V2-006 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| onboarding_preflight_completion_total | V2-006 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| onboarding_preflight_deferral_expired_total | V2-006 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| onboarding_preflight_denied_security_total | V2-006 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| onboarding_preflight_gate_completed_total | V2-006 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| onboarding_preflight_hardware_evidence_total | V2-006 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| onboarding_preflight_sessions_started_total | V2-006 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| onboarding_preflight_state_transition_total | V2-006 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| onboarding_preflight_support_exception_total | V2-006 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| ondc_callback_dead_letters_total | V2-031 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ondc_callback_dispatch_total | V2-031 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ondc_callback_lag_seconds | V2-031 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ondc_catalog_compliance_failures_total | V2-031 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| ondc_catalog_publication_items_total | V2-031 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ondc_certification_artifact_failures_total | V2-031 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| ondc_feature_flag_state | V2-031 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ondc_igm_sla_breaches_total | V2-031 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ondc_log_validation_failures_total | V2-031 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| ondc_order_commit_failures_total | V2-031 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| ondc_order_reconciliation_mismatch_total | V2-031 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ondc_order_transitions_total | V2-031 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ondc_protocol_messages_total | V2-031 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ondc_protocol_nacks_total | V2-031 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ondc_protocol_signature_failures_total | V2-031 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| ondc_readiness_gate_missing_total | V2-031 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ondc_registry_key_cache_age_seconds | V2-031 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ondc_rsf_messages_total | V2-031 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ondc_rsf_reconciliation_lag_seconds | V2-031 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ondc_sandbox_callback_blocked_total | V2-031 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| ondc_sandbox_callback_dead_letters_total | V2-031 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ondc_sandbox_callback_dispatch_total | V2-031 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ondc_sandbox_event_outbox_failures_total | V2-031 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| ondc_sandbox_job_queue_age_seconds | V2-031 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ondc_sandbox_live_endpoint_blocks_total | V2-031 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ondc_sandbox_nacks_total | V2-031 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ondc_sandbox_protocol_messages_total | V2-031 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| ondc_sandbox_redaction_failures_total | V2-031 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| ondc_sandbox_replay_attempts_total | V2-031 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| ondc_sandbox_signature_failures_total | V2-031 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| ondc_tax_ledger_blockers_total | V2-031 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| operator_console_action_total | V2-013 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| operator_console_case_scope_read_total | V2-013 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| operator_console_conflict_total | V2-013 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| operator_console_export_total | V2-013 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| operator_console_notification_preference_update_total | V2-013 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| operator_console_permission_denied_total | V2-013 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| operator_console_production_gate_disabled_total | V2-013 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| operator_console_queue_oldest_age_seconds | V2-013 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| operator_console_realtime_state | V2-013 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| operator_console_route_load_seconds | V2-013 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| operator_console_scrubber_reject_total | V2-013 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| operator_console_support_handoff_total | V2-013 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| order_manual_reconciliation_open_total | V2-003 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| order_saga_lease_expired_total | V2-003 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| order_saga_recovery_actions_total | V2-003 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| order_saga_step_duration_seconds_bucket | V2-003 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| outbox_archive_manifest_completed_total | V2-051 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| outbox_archive_restore_failures_total | V2-051 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| outbox_dead_letters_total | V2-051 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| outbox_delivery_attempt_duration_seconds | V2-051 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| outbox_delivery_attempts_total | V2-051 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| outbox_delivery_failures_total | V2-051 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| outbox_delivery_materialized_total | V2-051 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| outbox_delivery_succeeded_total | V2-051 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| outbox_dispatch_lag_seconds | V2-051 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| outbox_event_status_transitions_total | V2-051 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| outbox_events_publish_rejected_total | V2-051 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| outbox_events_published_total | V2-051 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| outbox_partition_lag_seconds | V2-051 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| outbox_publish_rejections_total | V2-051 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| outbox_replay_noop_total | V2-051 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| outbox_replay_requests_total | V2-051 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| outbox_replay_succeeded_total | V2-051 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| outlet_cross_scope_denied_total | V2-062 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| outlet_listing_override_total | V2-062 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| outlet_primary_swap_total | V2-062 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| outlet_rollback_state_total | V2-062 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| outlet_route_no_candidate_total | V2-062 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| outlet_route_partial_required_total | V2-062 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| outlet_route_preview_latency_ms | V2-062 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| outlet_route_preview_total | V2-062 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| outlet_search_projection_lag_seconds | V2-062 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| outlet_selected_distribution_ratio | V2-062 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| outlet_stock_reservation_conflict_total | V2-062 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| overnight_prep_bag_stage_total | V2-063 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| overnight_prep_batch_lines_total | V2-063 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| overnight_prep_cancel_during_prep_total | V2-063 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| overnight_prep_dispatch_lag_seconds | V2-063 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| overnight_prep_dispatch_total | V2-063 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| overnight_prep_evidence_gap_total | V2-063 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| overnight_prep_feature_disabled_inflight_total | V2-063 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| overnight_prep_force_dispatch_total | V2-063 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| overnight_prep_handoff_overdue_total | V2-063 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| overnight_prep_job_replay_total | V2-063 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| overnight_prep_notification_outcome_total | V2-063 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| overnight_prep_reconciliation_mismatch_total | V2-063 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| overnight_prep_slot_pause_total | V2-063 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| overnight_prep_stock_exception_total | V2-063 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| overnight_prep_temperature_breach_total | V2-063 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| overnight_prep_temperature_reading_total | V2-063 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| payment_captured_without_platform_finalization_total | V2-003 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| payment_orphan_cases_total | V2-003 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| payment_razorpay_provider_order_total | V2-012 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| payment_razorpay_capture_total | V2-012 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| payment_razorpay_webhook_total | V2-012 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| payment_razorpay_webhook_duplicate_total | V2-012 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| payment_razorpay_webhook_unmapped_total | V2-012 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| payment_razorpay_refund_total | V2-012 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| payment_razorpay_transfer_reversal_total | V2-012 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| payment_razorpay_reconciliation_mismatch_total | V2-012 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| payment_razorpay_settlement_close_blocked_total | V2-012 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| payment_razorpay_provider_latency_ms | V2-012 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| payment_razorpay_unknown_state_age_seconds | V2-012 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| payment_razorpay_support_action_total | V2-012 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| phone_change_migration_duration_seconds | V2-055 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| phone_change_migration_failures_total | V2-055 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| phone_change_notification_intents_total | V2-055 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| phone_change_otp_verifications_total | V2-055 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| phone_change_recovery_cases_opened_total | V2-055 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| phone_change_requests_cancelled_total | V2-055 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| phone_change_requests_completed_total | V2-055 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| phone_change_requests_staged_total | V2-055 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| phone_change_requests_started_total | V2-055 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| phone_change_session_revocation_lag_seconds | V2-055 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| phone_change_session_revocations_total | V2-055 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| phone_change_step_up_required_total | V2-055 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| phone_recycle_guard_triggered_total | V2-055 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| phone_recycle_passive_sweep_provider_lookups_total | V2-055 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| phone_recycle_reviews_decided_total | V2-055 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| phone_security_sensitive_action_blocks_total | V2-055 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| pilot_launch_abort_total | V2-023 | P2/P3 unless owning spec states higher | conditionally_ready_but_gated |
| pilot_launch_evidence_scrub_failures_total | V2-023 | P0/P1 candidate; confirm in owning spec alert table | conditionally_ready_but_gated |
| pilot_launch_gate_duration_seconds | V2-023 | P2/P3 unless owning spec states higher | conditionally_ready_but_gated |
| pilot_launch_gate_evaluations_total | V2-023 | P2/P3 unless owning spec states higher | conditionally_ready_but_gated |
| pilot_launch_prod_smoke_failures_total | V2-023 | P0/P1 candidate; confirm in owning spec alert table | conditionally_ready_but_gated |
| pilot_launch_waiver_active_total | V2-023 | P2/P3 unless owning spec states higher | conditionally_ready_but_gated |
| pilot_launch_waiver_expired_total | V2-023 | P2/P3 unless owning spec states higher | conditionally_ready_but_gated |
| platform_admin_action_request_total | V2-021 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| pos_barcode_validation_total | V2-008 | P2/P3 if future POSNext cashier scope reopens | reserved_no_implementation_until_future_spec |
| pos_bill_abandoned_total | V2-008 | P2/P3 if future POSNext cashier scope reopens | reserved_no_implementation_until_future_spec |
| pos_billing_sessions_completed_total | V2-008 | P2/P3 if future POSNext cashier scope reopens | reserved_no_implementation_until_future_spec |
| pos_billing_sessions_started_total | V2-008 | P2/P3 if future POSNext cashier scope reopens | reserved_no_implementation_until_future_spec |
| pos_coexistence_report_generated_total | V2-008 | P2/P3 if future POSNext cashier scope reopens | reserved_no_implementation_until_future_spec |
| pos_cross_outlet_denied_total | V2-008 | P2/P3 if future POSNext cashier scope reopens | reserved_no_implementation_until_future_spec |
| pos_duplicate_reprint_total | V2-008 | P2/P3 if future POSNext cashier scope reopens | reserved_no_implementation_until_future_spec |
| pos_finalize_latency_ms | V2-008 | P2/P3 if future POSNext cashier scope reopens | reserved_no_implementation_until_future_spec |
| pos_line_void_total | V2-008 | P2/P3 if future POSNext cashier scope reopens | reserved_no_implementation_until_future_spec |
| pos_manual_weight_total | V2-008 | P2/P3 if future POSNext cashier scope reopens | reserved_no_implementation_until_future_spec |
| pos_offline_queue_depth | V2-008 | P2/P3 if future POSNext cashier scope reopens | reserved_no_implementation_until_future_spec |
| pos_offline_replay_conflict_total | V2-008 | P0/P1 candidate if future POSNext cashier scope reopens | reserved_no_implementation_until_future_spec |
| pos_price_override_denied_total | V2-008 | P2/P3 if future POSNext cashier scope reopens | reserved_no_implementation_until_future_spec |
| pos_print_job_total | V2-008 | P2/P3 if future POSNext cashier scope reopens | reserved_no_implementation_until_future_spec |
| pos_restricted_sku_block_total | V2-008 | P2/P3 if future POSNext cashier scope reopens | reserved_no_implementation_until_future_spec |
| pos_sales_invoice_idempotency_replay_total | V2-008 | P0/P1 candidate if future POSNext cashier scope reopens | reserved_no_implementation_until_future_spec |
| pos_stock_reservation_failure_total | V2-008 | P0/P1 candidate if future POSNext cashier scope reopens | reserved_no_implementation_until_future_spec |
| pos_store_edge_unreachable_total | V2-008 | P2/P3 if future POSNext cashier scope reopens | reserved_no_implementation_until_future_spec |
| pos_support_action_total | V2-008 | P2/P3 if future POSNext cashier scope reopens | reserved_no_implementation_until_future_spec |
| pos_tender_exception_total | V2-008 | P2/P3 if future POSNext cashier scope reopens | reserved_no_implementation_until_future_spec |
| post_delivery_compensation_created_total | V2-038 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| post_delivery_compensation_open_total | V2-038 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| post_delivery_credit_note_pending_age_seconds | V2-038 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| post_delivery_credit_note_pending_total | V2-038 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| post_delivery_dlq_total | V2-038 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| post_delivery_exception_approval_latency_seconds | V2-038 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| post_delivery_exception_conflict_total | V2-038 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| post_delivery_exception_created_total | V2-038 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| post_delivery_exception_idempotency_replay_total | V2-038 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| post_delivery_exception_sla_breach_total | V2-038 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| post_delivery_exception_state_total | V2-038 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| post_delivery_inventory_discard_total | V2-038 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| post_delivery_inventory_quarantine_total | V2-038 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| post_delivery_inventory_restock_total | V2-038 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| post_delivery_no_collection_review_total | V2-038 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| post_delivery_operator_override_total | V2-038 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| post_delivery_privacy_redaction_total | V2-038 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| post_delivery_reconciliation_mismatch_total | V2-038 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| post_delivery_refund_intent_created_total | V2-038 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| post_delivery_refund_manual_reconciliation_total | V2-038 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| post_delivery_refund_pending_age_seconds | V2-038 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| post_delivery_refund_retry_total | V2-038 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| post_delivery_retention_class_missing_total | V2-038 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| post_delivery_risk_review_total | V2-038 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| preferred_store_changed_by_merchant_qr_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| preferred_store_selection_mismatch_total | V2-064 | P0/P1 candidate; confirm in owning spec alert table | first_stable_default_off_build_start_gated |
| pricing_adjustment_requests_total | V2-039 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| pricing_freeze_latency_seconds | V2-039 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| pricing_freeze_requests_total | V2-039 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| pricing_mrp_validation_failures_total | V2-039 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| pricing_outbox_lag_seconds | V2-039 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| pricing_quantity_validation_failures_total | V2-039 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| pricing_quote_latency_seconds | V2-039 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| pricing_quote_requests_total | V2-039 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| pricing_snapshot_stale_total | V2-039 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| pricing_tax_snapshot_failures_total | V2-039 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| privacy_bearer_url_blocked_total | V2-027 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| privacy_download_denied_total | V2-027 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| privacy_download_sessions_total | V2-027 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| privacy_dpo_approval_pending_seconds | V2-027 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| privacy_erasure_step_duration_seconds | V2-027 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| privacy_export_artifact_bytes | V2-027 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| privacy_gate_denials_total | V2-027 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| privacy_job_dlq_total | V2-027 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| privacy_manifest_integrity_failures_total | V2-027 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| privacy_phone_lock_lookup_failures_total | V2-027 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| privacy_queue_depth | V2-027 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| privacy_request_state_transitions_total | V2-027 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| privacy_requests_total | V2-027 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| privacy_retention_conflict_total | V2-027 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| privacy_rollback_queue_drain_seconds | V2-027 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| privacy_sla_seconds_until_deadline | V2-027 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| privacy_support_escalations_total | V2-027 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| privacy_vendor_redaction_age_seconds | V2-027 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| privacy_vendor_redaction_failures_total | V2-027 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| promotion_budget_lock_wait_seconds | V2-039 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| promotion_budget_reconciliation_mismatch_total | V2-039 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| promotion_budget_releases_total | V2-039 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| promotion_budget_reservations_total | V2-039 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| promotion_coupon_attempt_total | V2-039 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| promotion_coupon_rate_limited_total | V2-039 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| promotion_discount_paise_total | V2-039 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| provisioning_agent_arg_rejected_total | V2-021 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| provisioning_agent_command_total | V2-021 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| provisioning_audit_write_failure_total | V2-021 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| provisioning_dlq_replay_total | V2-021 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| provisioning_evidence_bundle_seal_total | V2-021 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| provisioning_handoff_total | V2-021 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| provisioning_job_dlq_total | V2-021 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| provisioning_rate_limited_total | V2-021 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| provisioning_reconcile_mismatch_total | V2-021 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| provisioning_run_duration_seconds | V2-021 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| provisioning_run_total | V2-021 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| provisioning_step_duration_seconds | V2-021 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| provisioning_step_retry_total | V2-021 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| purchase_order_suggestion_advisory_export_dlq_age_seconds | V2-047 | P2/P3 unless owning spec states higher | ready_but_deferred_scope |
| purchase_order_suggestion_advisory_export_total | V2-047 | P2/P3 unless owning spec states higher | ready_but_deferred_scope |
| realtime_client_stale_state_seconds | V2-005 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| realtime_event_backfill_requests_total | V2-005 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| realtime_event_cursor_gap_total | V2-005 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| realtime_event_delivery_lag_seconds | V2-005 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| realtime_event_projection_total | V2-005 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| realtime_fallback_recovery_total | V2-005 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| realtime_force_logout_notice_total | V2-005 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| realtime_rate_limited_total | V2-005 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| realtime_resume_hint_total | V2-005 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| realtime_revocation_reconciliation_total | V2-005 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| realtime_snapshot_required_recovery_total | V2-005 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| realtime_ws_auth_refresh_total | V2-005 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| realtime_ws_connection_attempts_total | V2-005 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| realtime_ws_connection_duration_seconds | V2-005 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| realtime_ws_connections_active | V2-005 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| realtime_ws_force_logout_total | V2-005 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| realtime_ws_messages_total | V2-005 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| realtime_ws_subscription_total | V2-005 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| release_artifact_promotions_total | V2-001 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| release_rollback_started_total | V2-001 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| reorder_hint_generation_duration_seconds | V2-047 | P2/P3 unless owning spec states higher | ready_but_deferred_scope |
| reorder_hints_acknowledged_total | V2-047 | P2/P3 unless owning spec states higher | ready_but_deferred_scope |
| reorder_hints_actionable_ack_ratio | V2-047 | P2/P3 unless owning spec states higher | ready_but_deferred_scope |
| reorder_hints_active | V2-047 | P2/P3 unless owning spec states higher | ready_but_deferred_scope |
| reorder_hints_false_positive_proxy_ratio | V2-047 | P2/P3 unless owning spec states higher | ready_but_deferred_scope |
| reorder_hints_generated_total | V2-047 | P2/P3 unless owning spec states higher | ready_but_deferred_scope |
| repo_ci_gate_duration_seconds | V2-001 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| repo_ci_gate_failures_total | V2-001 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| repo_dependency_policy_blocks_total | V2-001 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| repo_expo_release_blocks_total | V2-001 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| repo_generated_drift_detected_total | V2-001 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| repo_migration_gate_blocks_total | V2-001 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| repo_secret_scan_findings_total | V2-001 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| restricted_substitution_denied_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| restriction_abuse_signal_total | V2-046 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| restriction_audit_write_failure_total | V2-046 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| restriction_category_seed_invalid_total | V2-046 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| restriction_checkout_block_total | V2-046 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| restriction_delivery_completion_denied_total | V2-046 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| restriction_delivery_refusal_total | V2-046 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| restriction_delivery_verification_total | V2-046 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| restriction_false_positive_appeal_total | V2-046 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| restriction_flag_bypass_attempt_total | V2-046 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| restriction_legal_source_stale_total | V2-046 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| restriction_licence_expiring_total | V2-046 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| restriction_proof_review_duration_seconds | V2-046 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| restriction_proof_submission_total | V2-046 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| restriction_rule_eval_total | V2-046 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| restriction_search_hidden_total | V2-046 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| restriction_search_projection_lag_seconds | V2-046 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| restriction_substitution_denied_total | V2-046 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| rider_tip_amount_paise_bucket | V2-058 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| rider_tip_dlq_total | V2-058 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| rider_tip_eligibility_requests_total | V2-058 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| rider_tip_flag_disabled_requests_total | V2-058 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| rider_tip_fraud_blocks_total | V2-058 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| rider_tip_fraud_holds_total | V2-058 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| rider_tip_gate_revocations_total | V2-058 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| rider_tip_intents_total | V2-058 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| rider_tip_payment_events_total | V2-058 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| rider_tip_reconciliation_mismatches_total | V2-058 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| rider_tip_refund_intents_total | V2-058 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| rider_tip_support_cases_open_total | V2-058 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| rider_tip_transfer_attempts_total | V2-058 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| rider_tip_transfer_lag_seconds | V2-058 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| risk_decision_override_total | V2-043 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| risk_evaluation_latency_seconds | V2-043 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| risk_evaluations_total | V2-043 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| risk_false_positive_total | V2-043 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| risk_job_dlq_total | V2-043 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| risk_list_mutations_total | V2-043 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| risk_override_active | V2-043 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| risk_rate_limited_total | V2-043 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| risk_raw_pii_rejected_total | V2-043 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| risk_review_case_age_seconds | V2-043 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| risk_review_cases_open | V2-043 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| risk_rule_set_activation_total | V2-043 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| risk_signal_data_quality_skipped_total | V2-043 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| risk_signal_dedupe_total | V2-043 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| risk_signal_recorded_total | V2-043 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| rto_refund_latency_seconds | V2-038 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| rto_retry_scheduled_total | V2-038 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| scheduled_dispatch_lag_seconds | V2-028 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| scheduled_stock_validation_total | V2-028 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| scheduled_stock_validation_unknown_age_seconds | V2-028 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| scheduled_stock_validation_unknown_total | V2-028 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| sku_velocity_backfill_checksum_mismatch_total | V2-047 | P2/P3 unless owning spec states higher | ready_but_deferred_scope |
| sku_velocity_backfill_jobs_total | V2-047 | P2/P3 unless owning spec states higher | ready_but_deferred_scope |
| sku_velocity_backfill_rows_processed_total | V2-047 | P2/P3 unless owning spec states higher | ready_but_deferred_scope |
| sku_velocity_bi_webhook_delivery_total | V2-047 | P2/P3 unless owning spec states higher | ready_but_deferred_scope |
| sku_velocity_bi_webhook_signature_failure_total | V2-047 | P0/P1 candidate; confirm in owning spec alert table | ready_but_deferred_scope |
| sku_velocity_export_jobs_total | V2-047 | P2/P3 unless owning spec states higher | ready_but_deferred_scope |
| sku_velocity_partial_rows_total | V2-047 | P2/P3 unless owning spec states higher | ready_but_deferred_scope |
| sku_velocity_rollup_duration_seconds | V2-047 | P2/P3 unless owning spec states higher | ready_but_deferred_scope |
| sku_velocity_rollup_lag_seconds | V2-047 | P2/P3 unless owning spec states higher | ready_but_deferred_scope |
| sku_velocity_rows_upserted_total | V2-047 | P2/P3 unless owning spec states higher | ready_but_deferred_scope |
| sku_velocity_score_recompute_total | V2-047 | P2/P3 unless owning spec states higher | ready_but_deferred_scope |
| sku_velocity_source_watermark_lag_seconds | V2-047 | P2/P3 unless owning spec states higher | ready_but_deferred_scope |
| stock_reservation_atomic_conflicts_total | V2-003 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| stock_reservation_attempts_total | V2-003 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| stock_reservation_ttl_remaining_seconds_bucket | V2-003 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| stock_validation_unknown_total | V2-003 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| store_preference_choose_another_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| store_preference_confirmation_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| store_preference_override_block_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| store_preference_replacement_suggestion_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| store_preference_skip_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| store_preference_suggestion_expired_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| store_preference_suggestion_expiry_backlog_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| store_preference_suggestion_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| store_preference_undo_total | V2-064 | P2/P3 unless owning spec states higher | first_stable_default_off_build_start_gated |
| storefront_api_audit_write_failures_total | V2-004 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| storefront_api_authz_denials_total | V2-004 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| storefront_api_generated_client_contract_drift_total | V2-004 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| storefront_api_http_request_duration_seconds_bucket | V2-004 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| storefront_api_http_requests_total | V2-004 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| storefront_api_idempotency_conflicts_total | V2-004 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| storefront_api_idempotency_replays_total | V2-004 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| storefront_api_openapi_access_total | V2-004 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| storefront_api_rate_limit_policy_sync_total | V2-004 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| storefront_api_rate_limited_total | V2-004 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| storefront_api_rls_denials_total | V2-004 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| storefront_api_webhook_receipts_total | V2-004 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| storefront_api_webhook_tenant_resolution_seconds_bucket | V2-004 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| subscription_capacity_exhausted_total | V2-045 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| subscription_capacity_hold_share | V2-045 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| subscription_cycle_generated_total | V2-045 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| subscription_cycle_generation_lag_seconds | V2-045 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| subscription_cycle_skipped_total | V2-045 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| subscription_cycle_state_transition_total | V2-045 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| subscription_inventory_reservation_failure_total | V2-045 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| subscription_job_dlq_total | V2-045 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| subscription_past_due_total | V2-045 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| subscription_payment_attempt_total | V2-045 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| subscription_predebit_notice_lag_seconds | V2-045 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| subscription_reconciliation_mismatch_total | V2-045 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| subscription_reconsent_pending_total | V2-045 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| substitution_abuse_signal_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| substitution_adjustment_ack_latency_seconds | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| substitution_adjustment_events_requested_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| substitution_auto_committed_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| substitution_candidate_excluded_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| substitution_candidate_unavailable_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| substitution_candidates_returned_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| substitution_commit_failed_total | V2-059 | P0/P1 candidate; confirm in owning spec alert table | ready_for_review_not_integrator_approved |
| substitution_dispute_total | V2-038 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| substitution_operator_review_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| substitution_pending_customer_age_seconds | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| substitution_policy_resolution_latency_ms | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| substitution_policy_resolutions_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| substitution_policy_resolved_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| substitution_price_protection_paise_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| substitution_proposal_accept_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| substitution_proposal_accepted_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| substitution_proposal_created_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| substitution_proposal_expired_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| substitution_proposal_reject_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| substitution_proposal_rejected_total | V2-059 | P0/P1 candidate; confirm in owning spec alert table | ready_for_review_not_integrator_approved |
| substitution_proposal_timeout_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| substitution_proposals_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| substitution_refund_due_paise_total | V2-059 | P0/P1 candidate; confirm in owning spec alert table | ready_for_review_not_integrator_approved |
| substitution_support_case_opened_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| support_cross_tenant_denied_total | V2-042 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| support_freshdesk_rate_limited_total | V2-042 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| support_freshdesk_sync_attempt_total | V2-042 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| support_message_created_total | V2-042 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| support_provider_event_total | V2-042 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| support_provider_sync_backlog_total | V2-042 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| support_queue_lag_seconds | V2-042 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| support_queue_open_total | V2-042 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| support_redaction_failure_total | V2-042 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| support_replay_attempt_total | V2-042 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| support_scrubber_failure_total | V2-042 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| support_sla_breach_total | V2-042 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| support_ticket_age_seconds | V2-042 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| support_ticket_created_total | V2-042 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| support_webhook_quarantine_total | V2-042 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| surge_cap_clipped_total | V2-060 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| surge_curve_change_total | V2-060 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| surge_disclosure_ack_missing_total | V2-060 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| surge_evaluation_total | V2-060 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| surge_fee_paise_bucket | V2-060 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| surge_positive_blocked_total | V2-060 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| surge_positive_quote_total | V2-060 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| surge_quote_lowered_on_confirm_total | V2-060 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| surge_reconciliation_mismatch_total | V2-060 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| surge_scheduler_lag_seconds | V2-060 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| surge_simulated_quote_total | V2-060 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| tally_agent_last_seen_seconds | V2-065 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| tally_command_created_total | V2-065 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| tally_command_leased_total | V2-065 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| tally_command_result_total | V2-065 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| tally_command_retry_scheduled_total | V2-065 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| tally_manual_reconciliation_required_total | V2-065 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| tenant_export_approvals_total | V2-061 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| tenant_export_build_duration_seconds | V2-061 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| tenant_export_bundle_bytes | V2-061 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| tenant_export_cross_tenant_denials_total | V2-061 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| tenant_export_dataset_failures_total | V2-061 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| tenant_export_dataset_rows_total | V2-061 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| tenant_export_download_grants_total | V2-061 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| tenant_export_purge_failures_total | V2-061 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| tenant_export_requests_total | V2-061 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| tenant_export_storage_reconcile_mismatches_total | V2-061 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| tenant_lifecycle_transition_total | V2-021 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| tenant_membership_grant_total | V2-021 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| tenant_secret_previous_version_age_seconds | V2-021 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| tenant_secret_rotation_total | V2-021 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| v2_059_adjustment_events_failed_total | V2-059 | P0/P1 candidate; confirm in owning spec alert table | ready_for_review_not_integrator_approved |
| v2_059_adjustment_events_requested_total | V2-059 | P2/P3 unless owning spec states higher | ready_for_review_not_integrator_approved |
| version_policy_latency_ms | V2-050 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| wallet_account_created_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_account_frozen_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_api_latency_ms | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_credit_grant_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_double_refund_risk_total | V2-044 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| wallet_expiry_swept_paise_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_expiry_swept_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_hold_capture_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_hold_created_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_hold_expired_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_hold_latency_seconds | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_hold_release_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_idempotency_conflict_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_idempotency_replay_total | V2-044 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| wallet_insufficient_balance_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_ledger_invariant_failure_total | V2-044 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| wallet_manual_credit_approval_latency_seconds | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_manual_credit_requested_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_mutation_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_outbox_dlq_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_promotional_grant_block_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_reconciliation_mismatch_paise | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_reconciliation_mismatch_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_reconciliation_run_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_redemption_paise_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_redemption_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| wallet_refund_credit_total | V2-044 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| wallet_tax_treatment_block_total | V2-044 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_3pl_assignment_requests_total | V2-019 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_3pl_cancel_requests_total | V2-019 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_3pl_dead_letter_total | V2-019 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_3pl_fallback_to_first_party_total | V2-019 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_3pl_out_of_order_events_total | V2-019 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_3pl_quote_latency_ms | V2-019 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_3pl_quote_requests_total | V2-019 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_3pl_reconciliation_mismatch_total | V2-019 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_3pl_webhook_events_total | V2-019 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_3pl_webhook_signature_failures_total | V2-019 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| zapna_audit_events_total | V2-052 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| zapna_audit_seal_lag_seconds | V2-052 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| zapna_audit_seal_verification_failures_total | V2-052 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| zapna_audit_unsafe_fields_rejected_total | V2-052 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| zapna_audit_write_failures_total | V2-052 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| zapna_byo_erp_abuse_rejection_total | V2-032 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| zapna_byo_erp_adapter_registry_status | V2-032 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_byo_erp_config_write_total | V2-032 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_byo_erp_dependency_blocker_total | V2-032 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_byo_erp_effective_state_total | V2-032 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_byo_erp_gate_status_total | V2-032 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_byo_erp_guard_denial_total | V2-032 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_byo_erp_import_completion_total | V2-032 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_byo_erp_kill_switch_state | V2-032 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_byo_erp_mapping_review_quality_total | V2-032 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_byo_erp_mode_resolution_total | V2-032 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_byo_erp_profile_write_total | V2-032 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_byo_erp_public_transport_rejection_total | V2-032 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| zapna_byo_erp_recompute_lag_seconds | V2-032 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_byo_erp_reconciliation_drift_resolution_seconds | V2-032 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_byo_erp_secret_ref_validation_total | V2-032 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| zapna_byo_erp_source_registry_write_total | V2-032 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_byo_erp_writeback_rejection_total | V2-032 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| zapna_compliance_download_denials_total | V2-052 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| zapna_compliance_export_bytes_total | V2-052 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| zapna_compliance_queries_total | V2-052 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| zapna_cost_adjustment_total | V2-049 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_cost_budget_verifier_mismatch_total | V2-049 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_cost_consumed_paise_total | V2-049 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_cost_dashboard_data_age_seconds | V2-049 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_cost_deferred_meter_queue_depth | V2-049 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_cost_degraded_total | V2-049 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_cost_hard_block_total | V2-049 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_cost_otp_fail_open_total | V2-049 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| zapna_cost_override_total | V2-049 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_cost_persistence_outage_total | V2-049 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_cost_reconcile_drift_paise | V2-049 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_cost_reservation_total | V2-049 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_cost_reserved_paise_total | V2-049 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_cost_settlement_total | V2-049 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_cost_stale_reservation_total | V2-049 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_cost_webhook_delivery_total | V2-049 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_erp_agent_allowlist_refusal_total | V2-034 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_erp_agent_cert_days_remaining | V2-034 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_erp_agent_idempotency_replay_total | V2-034 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| zapna_erp_agent_local_audit_write_failure_total | V2-034 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| zapna_erp_agent_loopback_violation_total | V2-034 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_erp_agent_pii_scrub_drop_total | V2-034 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_erp_agent_poll_latency_seconds | V2-034 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_erp_agent_poll_total | V2-034 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_erp_agent_proxy_connect_failure_total | V2-034 | P0/P1 candidate; confirm in owning spec alert table | deferred_or_future_scope |
| zapna_erp_agent_public_erp_denial_total | V2-034 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_erp_agent_response_buffer_depth | V2-034 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_erp_agent_response_buffer_oldest_age_seconds | V2-034 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_erp_agent_update_total | V2-034 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_erp_agent_work_unit_latency_seconds | V2-034 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_erp_agent_work_unit_total | V2-034 | P2/P3 unless owning spec states higher | deferred_or_future_scope |
| zapna_legal_holds_active | V2-052 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| zapna_object_lock_failures_total | V2-052 | P0/P1 candidate; confirm in owning spec alert table | dependency_or_open_question_gated |
| zapna_retention_class_legal_review_overdue_total | V2-052 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| zapna_retention_decisions_total | V2-052 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| zapna_retention_delete_lag_seconds | V2-052 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| zapna_retention_job_dlq_total | V2-052 | P2/P3 unless owning spec states higher | dependency_or_open_question_gated |
| zapna_upload_active_references | V2-029 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_upload_bytes_total | V2-029 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_upload_cdn_mint_error_total | V2-029 | P0/P1 candidate; confirm in owning spec alert table | ready_for_immediate_implementation |
| zapna_upload_dlq_total | V2-029 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_upload_download_grant_total | V2-029 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_upload_finalize_total | V2-029 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_upload_orphan_object_total | V2-029 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_upload_processing_seconds | V2-029 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_upload_quarantine_total | V2-029 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_upload_request_total | V2-029 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_upload_retention_action_total | V2-029 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
| zapna_upload_scan_total | V2-029 | P2/P3 unless owning spec states higher | ready_for_immediate_implementation |
