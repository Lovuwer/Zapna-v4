# Step-Up Action Registry

Generated from V2-026 and worker `introduced_step_up_actions` on 2026-06-13.

Contract additions accepted on 2026-08-03 are canonical below but remain
fail-closed until an additive V2-026 registry migration, route metadata, guard
generation, and route-diff tests land. Existing applied seed migrations are not
rewritten.

V2-026 owns the canonical registry. Other specs may introduce candidate actions only through a V2-026 registry migration, route-diff test, target-binding test, audit event, and permission-denial test.

| Action key | Owner | Capability | Actors | Proof policy | TTL seconds | Target | Two-person | Protected routes or operation identity | Registry audit event |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `account_delete` | V2-027 | `customer.account.delete` | customer | `customer_otp_device` | 180 | actor | `not_required` | `DELETE /v1/users/me` | `auth.step_up.denied` |
| `payment_method_remove` | V2-012 | `customer.payment_method.delete` | customer | `customer_otp_device` | 180 | resource | `not_required` | `DELETE /v1/users/me/payment-methods/{token_id}` | `auth.step_up.denied` |
| `address_delete` | V2-010 | `customer.address.delete` | customer | `customer_otp_device` | 180 | resource | `not_required` | `DELETE /v1/users/me/addresses/{address_id}` | `auth.step_up.denied` |
| `catalog_import_apply` | V2-025 | `catalog.import.apply` | tenant_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/catalog-import/runs/{import_run_id}/apply` | `auth.step_up.denied` |
| `catalog_import_approve` | V2-025 | `catalog.import.approve` | tenant_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/catalog-import/runs/{import_run_id}/approve` | `auth.step_up.denied` |
| `catalog_import_repair` | V2-025 | `catalog.import.repair` | tenant_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/catalog-import/runs/{import_run_id}/repair` | `auth.step_up.denied` |
| `catalog_taxonomy_category_create` | V2-024 | `platform.catalog_taxonomy.create` | platform_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/admin/catalog/taxonomy/categories`; `CLI cmd/catalog-taxonomy create-category` | `auth.step_up.denied` |
| `catalog_taxonomy_category_update` | V2-024 | `platform.catalog_taxonomy.update` | platform_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `PATCH /v1/admin/catalog/taxonomy/categories/{category_id}`; `CLI cmd/catalog-taxonomy update-category` | `auth.step_up.denied` |
| `commercial_configuration_activate` | V2-039 | `commercial.configuration.activate` | tenant_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/operator/commercial-configuration/activations` | `auth.step_up.denied` |
| `mapping_profile_activate` | V2-035 | `mapping.profile.activate` | tenant_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/mapping/profiles/{mapping_profile_id}/activate` | `auth.step_up.denied` |
| `mapping_profile_revoke` | V2-035 | `mapping.profile.revoke` | tenant_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/mapping/profiles/{mapping_profile_id}/revoke` | `auth.step_up.denied` |
| `phone_number_change_commit` | V2-055 | `customer.phone.change` | customer | `customer_old_and_new_phone_device` | 120 | actor | `not_required` | `POST /v1/users/me/phone-change/{request_id}/commit` | `auth.step_up.denied` |
| `support_recovery_risk_unlock` | V2-026/V2-055 | `support.auth_recovery.risk_unlock` | platform_member | `staff_strong_plus_two_person` | 120 | case | `required` | `POST /v1/admin/auth-support-recovery/{case_id}/risk-unlock` | `auth.step_up.denied` |
| `payout_config_change` | V2-030 | `tenant.payout_config.write` | tenant_member, platform_member | `staff_totp_or_webauthn` | 120 | tenant | `conditional_by_payload` | `PUT /v1/tenants/{tenant_id}/payout-config` | `auth.step_up.denied` |
| `platform_config_pricing_write` | V2-030/V2-039 | `platform.config.pricing.write` | platform_member | `staff_strong_plus_two_person` | 120 | resource | `required` | `PUT /v1/platform/config/pricing/{key}` | `auth.step_up.denied` |
| `team_member_suspend` | V2-030 | `platform.team.suspend` | platform_member | `staff_totp_or_webauthn` | 180 | resource | `conditional_by_payload` | `POST /v1/platform/team/{member_id}/suspend` | `auth.step_up.denied` |
| `two_person_approve` | V2-030 | `governance.approval.approve` | tenant_member, platform_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/platform/admin-requests/{request_id}/approve` | `auth.step_up.denied` |
| `risk_list_write` | V2-043 | `risk.list.write` | platform_member | `staff_totp_or_webauthn` | 120 | resource | `conditional_by_payload` | `POST /v1/admin/risk/lists/{list_id}/entries` | `auth.step_up.denied` |
| `legal_hold_write` | V2-052 | `legal_hold.write` | platform_member | `staff_strong_plus_two_person` | 120 | case | `required` | `POST /v1/admin/legal-holds` | `auth.step_up.denied` |
| `compliance_query_run` | V2-052 | `compliance.query.run` | platform_member | `staff_strong_plus_two_person` | 120 | case | `required` | `POST /v1/admin/compliance/queries` | `auth.step_up.denied` |
| `customer_data_export_download` | V2-053 | `customer.data_export.download` | customer | `customer_otp_device` | 120 | resource | `not_required` | `POST /v1/users/me/data-exports/{export_id}/download-session` | `auth.step_up.denied` |
| `session_logout_all` | V2-026 | `auth.session.logout_all_own` | customer, tenant_member, platform_member | `customer_or_staff_strong` | 120 | actor | `not_required` | `POST /v1/auth/logout-all`, `DELETE /v1/auth/sessions/{session_id}` | `auth.step_up.denied` |
| `session_read_any` | V2-026 | `auth.session.read_any` | platform_member | `staff_totp_or_webauthn` | 120 | case | `not_required` | `GET /v1/auth/sessions` | `auth.step_up.denied` |
| `session_revoke_any` | V2-026 | `auth.session.revoke_any` | platform_member | `staff_totp_or_webauthn` | 120 | case | `not_required` | `DELETE /v1/auth/sessions/{session_id}`, `POST /v1/auth/logout-all` | `auth.step_up.denied` |
| `customer_data_export_on_behalf` | V2-053 | `dpo.customer_export.on_behalf` | platform_member | `staff_strong_plus_two_person` | 120 | case | `required` | `POST /v1/admin/customer-data-exports/{request_id}/approve` | `auth.step_up.denied` |
| `tenant_data_export_download` | V2-061 | `tenant.data_export.download` | tenant_member, platform_member | `staff_strong_plus_two_person` | 120 | resource | `required` | `POST /v1/operator/tenant-exports/{export_id}/download-session` | `auth.step_up.denied` |
| `csam_evidence_view` | V2-022 | `trust_safety.evidence.view` | platform_member | `staff_strong_plus_two_person` | 60 | case | `required` | `POST /v1/admin/trust-safety/evidence/{case_id}/view-session` | `auth.step_up.denied` |
| `gstn_credential_update` | V2-040 | `tenant.gstn_credentials.write` | tenant_member | `staff_totp_or_webauthn` | 120 | tenant | `conditional_by_payload` | `PUT /v1/operator/gstn-credentials` | `auth.step_up.denied` |
| `network_policy_change` | V2-030 | `platform.network_policy.write` | platform_member | `staff_strong_plus_two_person` | 120 | resource | `required` | `PUT /v1/admin/network-policy/{policy_id}` | `auth.step_up.denied` |
| `supermarket_activate` | V2-074 | `platform.supermarket.activate` | platform_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/admin/onboarding/supermarkets/{store_id}/activate`; `CLI cmd/supermarket-onboarding activate` | `auth.step_up.denied` |
| `supermarket_reject` | V2-074 | `platform.supermarket.reject` | platform_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/admin/onboarding/supermarkets/{store_id}/reject`; `CLI cmd/supermarket-onboarding reject` | `auth.step_up.denied` |
| `supermarket_pause` | V2-074 | `platform.supermarket.pause` | platform_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/admin/onboarding/supermarkets/{store_id}/pause`; `CLI cmd/supermarket-onboarding pause` | `auth.step_up.denied` |
| `supermarket_close` | V2-074 | `platform.supermarket.close` | platform_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/admin/onboarding/supermarkets/{store_id}/close`; `CLI cmd/supermarket-onboarding close` | `auth.step_up.denied` |
| `delivery_cod_deposit_confirm` | V2-028 | `operator.cod_custody.confirm` | tenant_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/operator/delivery-tasks/{task_id}/deposit-confirmed` | `auth.step_up.denied` |
| `delivery_return_disposition` | V2-028 | `operator.return_disposition.write` | tenant_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/operator/delivery-tasks/{task_id}/return-disposition` | `auth.step_up.denied` |
| `stock_count_approve` | V2-057 | `operator.stock_count.approve` | tenant_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/operator/stock-counts/{session_id}/approve` | `auth.step_up.denied` |
| `fulfilment_window_template_create` | V2-071 | `operator.fulfilment_window_template.write` | tenant_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/operator/fulfilment-window-templates` | `auth.step_up.denied` |
| `fulfilment_window_close` | V2-071 | `operator.fulfilment_window.close` | tenant_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/operator/fulfilment-windows/{slot_id}/close` | `auth.step_up.denied` |
| `v2_029_upload_disaster_restore` | V2-029 | `upload.backup` | platform_member | `staff_strong_plus_two_person` | 120 | resource | `required` | `CLI upload-recovery restore apply` | `auth.step_up.consumed` |
| `v2_029_upload_support_case_bind` | V2-029 | `upload.metadata_read` | platform_member | `staff_strong_plus_two_person` | 120 | resource | `required` | `CLI upload-access-provision bind` | `auth.step_up.consumed` |

Deferred/future action note: `account_merge` is excluded from active registry rows, migration seed data, generated constants, and active route metadata. It must remain absent or fail closed as unregistered/disabled until a future accepted account-merge spec or ADR supplies ownership, capability, target hashing, route metadata, shared guard tests, denial coverage, audit coverage, and route-diff gates.

## Blocked Candidate Actions

The following keys are intentionally not registered protected actions. No downstream spec may rely on them until V2-026 lands a registry migration with concrete capability, actors, proof policy, TTL seconds, target, two-person policy, protected routes, route-diff tests, target-binding tests, audit events, and permission-denial tests.

| Candidate action key | Originating owner | BLOCKED DECISION |
| --- | --- | --- |
| `dpdp_erasure_request` | V2-027 | Missing concrete capability, actors, proof policy, TTL seconds, target, two-person policy, protected routes, audit event, and V2-026 migration tests. |
| `dpdp_export_request` | V2-027 | Missing concrete capability, actors, proof policy, TTL seconds, target, two-person policy, protected routes, audit event, and V2-026 migration tests. |
| `dpdp_export_download` | V2-027 | Missing concrete capability, actors, proof policy, TTL seconds, target, two-person policy, protected routes, audit event, and V2-026 migration tests. |
| `dpdp_dpo_approve` | V2-027 | Missing concrete capability, actors, proof policy, TTL seconds, target, two-person policy, protected routes, audit event, and V2-026 migration tests. |
| `dpdp_job_replay` | V2-027 | Missing concrete capability, actors, proof policy, TTL seconds, target, two-person policy, protected routes, audit event, and V2-026 migration tests. |
