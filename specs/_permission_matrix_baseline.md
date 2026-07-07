# Permission Matrix Baseline

Generated on 2026-06-13. This is the shared minimum; owning specs still define their exact per-route matrices. This baseline is not a product implementation spec and does not make any route production-ready.

| Actor | Allowed baseline | Denied baseline | Required evidence |
| --- | --- | --- | --- |
| Public/anonymous | Only explicit public discovery/auth-init routes | No tenant-private data, no raw existence leaks | Problem+json non-disclosing errors, rate limits, abuse metrics |
| Customer | Own account, own cart, own orders, own exports | Cross-account/tenant objects, staff actions | Object predicate tests, step-up for delete/export/payment-token removal |
| Tenant owner | Own tenant/outlet configuration and read visibility granted by spec | Platform config, other tenant data, legal holds | Capability grants, tenant predicate tests, audit |
| Operator/store staff | Outlet operations assigned to actor | Owner/platform actions, finance/legal data unless granted | Capability, outlet binding, denied-route tests |
| Picker | Assigned pick tasks and handoff evidence | Unassigned orders and customer PII outside task need | Assignment predicate, offline conflict tests |
| Rider | Assigned delivery tasks and permitted proof capture | Unassigned delivery/customer data after task expiry | Assignment predicate, location/OTP audit, stale task tests |
| Support/platform member | Case-scoped support/admin actions | Role-only cross-tenant access | Case id, capability, fresh proof, sealed audit |
| DPO/compliance | Approved privacy/legal workflows | General data browsing | Two-person where required, retention/legal-hold policy, export audit |
| Service principal/worker | Narrow queue or provider action for owning spec | Interactive user bypass and broad tenant scans | Service-token scope, idempotency, replay, RLS/service policy tests |

## Step-Up Protected Actions

BLOCKED DECISION: The DPDP action rows intentionally retain unresolved capability, actor, proof-policy, TTL, target, two-person, and protected-route values until repo-local source artifacts approve them. They are placeholders only and must not be treated as actionable route requirements. DPDP protected actions default to deny-closed until a V2-026 capability-registry entry, approved actor set, proof policy, TTL seconds, target scope, two-person rule, protected route list, and route authorization evidence exist.

Required owner roles to close the DPDP rows: DPO, privacy, or compliance owner for DPDP workflow legality; IAM or security owner for step-up proof, TTL, target scoping, and two-person control; and each owning route spec owner for exact route coverage and route-diff tests. Required evidence to close: V2-026 capability registry entries, selected actor set, proof policy, TTL seconds, target scope, two-person rule, protected route list, and passing authorization tests for the affected DPDP routes. Official DPDP obligations and IAM guidance establish context, but they do not assign Zapna capability strings, actor IDs, route IDs, TTL seconds, target scopes, or two-person-control values; those remain internal product, compliance, IAM/security, and route-owner decisions.

GATE-024 evidence must include positive grants, denied actor cases, stale proof cases, expired proof cases, target-scope failures, route-diff checks, and two-person-control cases wherever the approved matrix requires two-person control. Future edits may replace BLOCKED DECISION cells only with approved capability, actor, proof-policy, TTL seconds, target scope, two-person, protected-route, and route-test values from dated source artifacts or approved source-system links.

For V2-061 tenant export, platform support, SRE/storage, and DPO/compliance roles are safe-metadata, storage-reconcile, or DPO-decision actors only. They must not receive tenant export content download grants; support and SRE content download is forbidden, and DPO access remains limited to approved review/decision metadata unless a separate legal workflow is approved by the owning spec.

| Action key | Owner | Capability | Actors | Proof policy | TTL seconds | Target | Two-person | Protected routes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `account_delete` | V2-027 | `customer.account.delete` | customer | customer OTP plus same device | 180 | actor | no | `DELETE /v1/users/me` |
| `payment_method_remove` | V2-012 | `customer.payment_method.delete` | customer | customer OTP plus same device | 180 | resource | no | `DELETE /v1/users/me/payment-methods/{token_id}` |
| `address_delete` | V2-010 | `customer.address.delete` | customer | customer OTP plus same device | 180 | resource | no | `DELETE /v1/users/me/addresses/{address_id}` |
| `phone_number_change_commit` | V2-055 | `customer.phone.change` | customer | old factor plus new phone proof plus same device | 120 | actor | no | `POST /v1/users/me/phone-change/{request_id}/commit` |
| `account_merge` | V2-055 | `support.account_merge.write` | platform_member | staff strong plus two-person | 120 | case | yes | `POST /v1/admin/account-merge/{case_id}/commit` |
| `payout_config_change` | V2-030 | `tenant.payout_config.write` | tenant_member, platform_member | staff strong plus two-person | 120 | tenant | conditional | `PUT /v1/tenants/{tenant_id}/payout-config` |
| `platform_config_pricing_write` | V2-030/V2-039 | `platform.config.pricing.write` | platform_member | staff strong plus two-person | 120 | resource | yes | `PUT /v1/platform/config/pricing/{key}` |
| `team_member_suspend` | V2-030 | `platform.team.suspend` | platform_member | staff strong | 180 | resource | conditional | `POST /v1/platform/team/{member_id}/suspend` |
| `two_person_approve` | V2-030 | `governance.approval.approve` | tenant_member, platform_member | staff strong | 120 | resource | second actor | `POST /v1/platform/admin-requests/{request_id}/approve` |
| `risk_list_write` | V2-043 | `risk.list.write` | platform_member | staff strong | 120 | resource | conditional | `POST /v1/admin/risk/lists/{list_id}/entries` |
| `legal_hold_write` | V2-052 | `legal_hold.write` | platform_member | staff strong plus two-person | 120 | case | yes | `POST /v1/admin/legal-holds` |
| `compliance_query_run` | V2-052 | `compliance.query.run` | platform_member | staff strong plus two-person | 120 | case | yes | `POST /v1/admin/compliance/queries` |
| `customer_data_export_download` | V2-053 | `customer.data_export.download` | customer | customer OTP plus same device | 120 | resource | no | `POST /v1/users/me/data-exports/{export_id}/download-session` |
| `customer_data_export_on_behalf` | V2-053 | `dpo.customer_export.on_behalf` | platform_member | staff strong plus two-person | 120 | case | yes | `POST /v1/admin/customer-data-exports/{request_id}/approve` |
| `tenant_data_export_download` | V2-061 | `tenant.data_export.download` | tenant_owner, tenant_admin | tenant owner/admin fresh step-up plus two-person | 120 | resource | yes | `POST /v1/tenant/exports/{export_id}/download-grants`; `GET /v1/tenant/exports/{export_id}/download/{grant_id}` |
| `csam_evidence_view` | V2-022 | `trust_safety.evidence.view` | platform_member | staff strong plus two-person | 60 | case | yes | `POST /v1/admin/trust-safety/evidence/{case_id}/view-session` |
| `gstn_credential_update` | V2-040 | `tenant.gstn_credentials.write` | tenant_member | staff strong | 120 | tenant | conditional | `PUT /v1/operator/gstn-credentials` |
| `network_policy_change` | V2-030 | `platform.network_policy.write` | platform_member | staff strong plus two-person | 120 | resource | yes | `PUT /v1/admin/network-policy/{policy_id}` |
| `dpdp_erasure_request` | V2-027 | BLOCKED DECISION: V2-026 registry migration | BLOCKED DECISION | Fresh proof required | BLOCKED DECISION | resource/case | BLOCKED DECISION | BLOCKED DECISION: owning routes must add route-diff tests |
| `dpdp_export_request` | V2-027 | BLOCKED DECISION: V2-026 registry migration | BLOCKED DECISION | Fresh proof required | BLOCKED DECISION | resource/case | BLOCKED DECISION | BLOCKED DECISION: owning routes must add route-diff tests |
| `dpdp_export_download` | V2-027 | BLOCKED DECISION: V2-026 registry migration | BLOCKED DECISION | Fresh proof required | BLOCKED DECISION | resource/case | BLOCKED DECISION | BLOCKED DECISION: owning routes must add route-diff tests |
| `dpdp_dpo_approve` | V2-027 | BLOCKED DECISION: V2-026 registry migration | BLOCKED DECISION | Fresh proof required | BLOCKED DECISION | resource/case | BLOCKED DECISION | BLOCKED DECISION: owning routes must add route-diff tests |
| `dpdp_job_replay` | V2-027 | BLOCKED DECISION: V2-026 registry migration | BLOCKED DECISION | Fresh proof required | BLOCKED DECISION | resource/case | BLOCKED DECISION | BLOCKED DECISION: owning routes must add route-diff tests |
