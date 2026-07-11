# Route Namespace Registry

Generated from all rewritten specs on 2026-06-13. V2-050 owns lifecycle enforcement.

## Namespace Counts

| Namespace | Route mentions |
| --- | --- |
| /ondc | 11 |
| /s | 1 |
| /v1/_meta | 7 |
| /v1/admin | 203 |
| /v1/agent | 2 |
| /v1/ai | 1 |
| /v1/auth | 13 |
| /v1/cart | 4 |
| /v1/catalog | 8 |
| /v1/checkout | 6 |
| /v1/customer | 43 |
| /v1/customers | 3 |
| /v1/erp-agent | 4 |
| /v1/erp-agents | 9 |
| /v1/erp-mapping | 10 |
| /v1/finance | 2 |
| /v1/flags | 2 |
| /v1/health | 1 |
| /v1/i18n | 3 |
| /v1/integrations | 1 |
| /v1/internal | 31 |
| /v1/invoices | 2 |
| /v1/location | 6 |
| /v1/magic-list | 6 |
| /v1/me | 10 |
| /v1/mobile | 2 |
| /v1/notifications | 1 |
| /v1/onboarding | 39 |
| /v1/onboarding-act-0-are-you-ready-preflight | 1 |
| /v1/openapi.json | 1 |
| /v1/operator | 192 |
| /v1/orders | 13 |
| /v1/orders?active=true | 1 |
| /v1/outlet-transfers | 5 |
| /v1/outlets | 6 |
| /v1/owner | 19 |
| /v1/payments | 2 |
| /v1/picker | 31 |
| /v1/platform | 16 |
| /v1/pos | 12 |
| /v1/provisioning | 9 |
| /v1/realtime | 1 |
| /v1/refund-intents | 1 |
| /v1/restrictions | 2 |
| /v1/returns | 3 |
| /v1/rider | 30 |
| /v1/risk | 3 |
| /v1/support | 6 |
| /v1/system | 5 |
| /v1/tenant | 6 |
| /v1/tenants | 6 |
| /v1/users | 25 |
| /v1/version | 1 |
| /v1/wallet | 5 |
| /v1/webhooks | 15 |

## Route Mentions

| Namespace | Method | Path | Spec | Integrator Class |
| --- | --- | --- | --- | --- |
| /ondc | POST | /ondc/sandbox/on_subscribe | V2-031 | deferred_or_future_scope |
| /ondc | POST | /ondc/sandbox/search | V2-031 | deferred_or_future_scope |
| /ondc | POST | /ondc/sandbox/select | V2-031 | deferred_or_future_scope |
| /ondc | POST | /ondc/sandbox/init | V2-031 | deferred_or_future_scope |
| /ondc | POST | /ondc/sandbox/confirm | V2-031 | deferred_or_future_scope |
| /ondc | POST | /ondc/sandbox/status | V2-031 | deferred_or_future_scope |
| /ondc | POST | /ondc/sandbox/track | V2-031 | deferred_or_future_scope |
| /ondc | POST | /ondc/sandbox/cancel | V2-031 | deferred_or_future_scope |
| /ondc | POST | /ondc/sandbox/update | V2-031 | deferred_or_future_scope |
| /ondc | POST | /ondc/sandbox/rating | V2-031 | deferred_or_future_scope |
| /ondc | POST | /ondc/sandbox/support | V2-031 | deferred_or_future_scope |
| /s | GET | /s/{signedCampaignCode} | V2-064 | first_stable_default_off_build_start_gated |
| /v1/_meta | ANY | /v1/_meta/api-namespaces | V2-050 | ready_for_immediate_implementation |
| /v1/_meta | ANY | /v1/_meta/openapi.json | V2-050 | ready_for_immediate_implementation |
| /v1/_meta | ANY | /v1/_meta/routes | V2-050 | ready_for_immediate_implementation |
| /v1/_meta | GET | /v1/_meta/version-policy | V2-050 | ready_for_immediate_implementation |
| /v1/_meta | GET | /v1/_meta/version-policy?app={customer} | V2-050 | ready_for_immediate_implementation |
| /v1/_meta | ANY | /v1/_meta/web-build | V2-050 | ready_for_immediate_implementation |
| /v1/_meta | GET | /v1/_meta/web-build?surface={operator} | V2-050 | ready_for_immediate_implementation |
| /v1/agent | POST | /v1/agent/tally/poll | V2-065 | dependency_or_open_question_gated |
| /v1/agent | POST | /v1/agent/tally/results | V2-065 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/3pl/assignments/{assignment_id}/reconcile | V2-019 | deferred_or_future_scope |
| /v1/admin | ANY | /v1/admin/3pl/provider-events/{event_id}/replay | V2-019 | deferred_or_future_scope |
| /v1/admin | ANY | /v1/admin/3pl/providers | V2-019 | deferred_or_future_scope |
| /v1/admin | ANY | /v1/admin/3pl/providers/{provider_code}/certification | V2-019 | deferred_or_future_scope |
| /v1/admin | ANY | /v1/admin/3pl/providers/{provider_code}/rotate-secret | V2-019 | deferred_or_future_scope |
| /v1/admin | ANY | /v1/admin/access-cases | V2-030 | ready_for_immediate_implementation |
| /v1/admin | POST | /v1/admin/account-merge/{case_id}/commit | V2-026 | deferred_future_account_merge_pending_spec_adr |
| /v1/admin | ANY | /v1/admin/analytics/sku-velocity/backfills | V2-047 | ready_but_deferred_scope |
| /v1/admin | ANY | /v1/admin/analytics/sku-velocity/backfills/{job_id} | V2-047 | ready_but_deferred_scope |
| /v1/admin | ANY | /v1/admin/analytics/sku-velocity/backfills/{job_id}/cancel | V2-047 | ready_but_deferred_scope |
| /v1/admin | ANY | /v1/admin/analytics/sku-velocity/health | V2-047 | ready_but_deferred_scope |
| /v1/admin | ANY | /v1/admin/analytics/sku-velocity/jobs/{job_id}/replay | V2-047 | ready_but_deferred_scope |
| /v1/admin | ANY | /v1/admin/api-versioning/compatibility | V2-050 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/api-versioning/eas-rollouts/{rollout_id}/decision | V2-050 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/api-versioning/mobile-policies | V2-050 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/api-versioning/mobile-policies/{policy_id} | V2-050 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/api-versioning/namespaces | V2-050 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/api-versioning/routes | V2-050 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/api-versioning/routes/{route_version_id} | V2-050 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/api-versioning/routes/{route_version_id}/emergency-sunset | V2-050 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/approvals | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/approvals/{requestId} | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/approvals/{requestId}/approve | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/approvals/{requestId}/cancel | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/approvals/{requestId}/reject | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/audit-events | V2-052 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/audit-seals/{batch_id}/verify | V2-052 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/audit/events | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/byo-erp/adapters | V2-032 | phase1_default_off_implementation |
| /v1/admin | ANY | /v1/admin/byo-erp/adapters/{adapter_key} | V2-032 | phase1_default_off_implementation |
| /v1/admin | PATCH | /v1/admin/byo-erp/tenants/{tenant_id}/config | V2-032 | phase1_default_off_implementation |
| /v1/admin | ANY | /v1/admin/byo-erp/tenants/{tenant_id}/resolve-mode | V2-032 | phase1_default_off_implementation |
| /v1/admin | ANY | /v1/admin/catalog/dedup-candidates | V2-025 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/catalog/dedup-candidates/{candidate_id}/decision | V2-025 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/catalog/dedup-candidates/{candidate_id}/preview | V2-025 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/catalog/global-moderation/items/{item_id} | V2-025 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/catalog/global-moderation/items/{item_id}/action | V2-025 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/catalog/global-moderation/queue | V2-025 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/catalog/import-health | V2-025 | dependency_or_open_question_gated |
| /v1/admin | POST | /v1/admin/catalog/index/dlq/{event_id}/replay | V2-018 | ready_for_immediate_implementation |
| /v1/admin | POST | /v1/admin/catalog/index/rebuilds | V2-018 | ready_for_immediate_implementation |
| /v1/admin | GET | /v1/admin/catalog/index/rebuilds/{rebuild_run_id} | V2-018 | ready_for_immediate_implementation |
| /v1/admin | POST | /v1/admin/catalog/index/settings/apply | V2-018 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/catalog/master-products/{id} | V2-024 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/catalog/master-products/{id}/merge | V2-024 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/catalog/master-products/{id}/merge-preview | V2-024 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/compliance/cases | V2-052 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/compliance/cases/{id}/approve | V2-052 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/compliance/exports/{artifact_id}/download | V2-052 | dependency_or_open_question_gated |
| /v1/admin | POST | /v1/admin/compliance/queries | V2-026 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/compliance/queries/{id} | V2-052 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/compliance/queries/{id}/approve | V2-052 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/config | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/config/{key} | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/config/{key}/audit | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/config/{key}/change-requests | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/config/{key}/revert-requests | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/cost/budget-change-requests | V2-049 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/cost/budget-change-requests/{id}/approve | V2-049 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/cost/budgets | V2-049 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/cost/budgets/{budget_policy_id} | V2-049 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/cost/meter-events | V2-049 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/cost/overrides | V2-049 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/cost/overrides/{id}/approve | V2-049 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/cost/overrides/{id}/revoke | V2-049 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/cost/provider-change-requests/{id}/approve | V2-049 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/cost/providers | V2-049 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/cost/providers/{provider_key}/actions/{action_key}/changes | V2-049 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/cost/reconciliation-runs | V2-049 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/cost/test-tenant-webhook | V2-049 | ready_for_immediate_implementation |
| /v1/admin | POST | /v1/admin/customer-data-exports/{request_id}/approve | V2-026 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/erp-sync/connections/{connection_id}/pause | V2-036 | phase1_default_off_implementation |
| /v1/admin | ANY | /v1/admin/erp-sync/connections/{connection_id}/resume | V2-036 | phase1_default_off_implementation |
| /v1/admin | ANY | /v1/admin/erp-sync/jobs/{job_id}/replay | V2-036 | phase1_default_off_implementation |
| /v1/admin | ANY | /v1/admin/exports/{jobId} | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/feature-flags | V2-048 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/feature-flags/{key} | V2-048 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/feature-flags/{key}/approvals | V2-048 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/feature-flags/{key}/archive | V2-048 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/feature-flags/{key}/diff | V2-048 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/feature-flags/{key}/emergency-disable | V2-048 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/feature-flags/{key}/evaluations | V2-048 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/feature-flags/{key}/pause | V2-048 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/feature-flags/{key}/revisions | V2-048 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/feature-flags/{key}/revisions/{revision_no}/activate | V2-048 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/gst/rate-publications | V2-056 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/gst/rate-publications/{id}/activate | V2-056 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/gst/rate-publications/{id}/approve | V2-056 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/gst/rate-publications/{id}/validate | V2-056 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/gst/reslab-runs | V2-056 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/gst/reslab-runs/{id} | V2-056 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/gst/source-documents | V2-056 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/i18n/notification-template-registrations | V2-041 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/i18n/notification-template-registrations/{registration_id} | V2-041 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/i18n/notification-template-registrations/{registration_id}/activate | V2-041 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/i18n/notification-template-registrations/{registration_id}/suspend | V2-041 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/i18n/publish-batches | V2-041 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/i18n/publish-batches/{batch_id}/publish | V2-041 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/i18n/publish-batches/{batch_id}/rollback | V2-041 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/i18n/publish-batches/{batch_id}/validate | V2-041 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/i18n/string-versions/{version_id} | V2-041 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/i18n/string-versions/{version_id}/approve | V2-041 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/i18n/string-versions/{version_id}/reject | V2-041 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/i18n/string-versions/{version_id}/submit-review | V2-041 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/i18n/strings | V2-041 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/inventory/reconciliation/health | V2-057 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/inventory/reconciliation/jobs/{job_id}/replay | V2-057 | dependency_or_open_question_gated |
| /v1/admin | POST | /v1/admin/legal-holds | V2-026 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/legal-holds/{id}/approve | V2-052 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/legal-holds/{id}/release | V2-052 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/legal-holds/{id}/release-approve | V2-052 | dependency_or_open_question_gated |
| /v1/admin | POST | /v1/admin/location/osrm-graphs/{osrm_graph_id}/promote | V2-014 | dependency_or_open_question_gated |
| /v1/admin | POST | /v1/admin/location/osrm-graphs/{osrm_graph_id}/rollback | V2-014 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/location/providers/status | V2-014 | legacy_shape_alias_provenance |
| /v1/admin | PUT | /v1/admin/network-policy/{policy_id} | V2-026 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/notification-templates | V2-011 | legacy_shape_alias_provenance |
| /v1/admin | ANY | /v1/admin/notification-templates/{id}/activate | V2-011 | legacy_shape_alias_provenance |
| /v1/admin | ANY | /v1/admin/notifications/{id}/replay | V2-011 | legacy_shape_alias_provenance |
| /v1/admin | ANY | /v1/admin/notifications/{id}/suppress | V2-011 | legacy_shape_alias_provenance |
| /v1/admin | GET | /v1/admin/notifications/provider-readiness | V2-011 | dependency_or_open_question_gated |
| /v1/admin | POST | /v1/admin/notifications/provider-readiness/{provider}/{channel}/approve | V2-011 | dependency_or_open_question_gated |
| /v1/admin | POST | /v1/admin/notifications/provider-readiness/{provider}/{channel}/suspend | V2-011 | dependency_or_open_question_gated |
| /v1/admin | GET | /v1/admin/notifications/templates | V2-011 | dependency_or_open_question_gated |
| /v1/admin | POST | /v1/admin/notifications/templates/{template_key}/activate | V2-011 | dependency_or_open_question_gated |
| /v1/admin | GET | /v1/admin/ondc/readiness | V2-031 | deferred_or_future_scope |
| /v1/admin | POST | /v1/admin/ondc/readiness/{gate}/approve | V2-031 | deferred_or_future_scope |
| /v1/admin | POST | /v1/admin/ondc/readiness/{gate}/revoke | V2-031 | deferred_or_future_scope |
| /v1/admin | GET | /v1/admin/ondc/sandbox/messages | V2-031 | deferred_or_future_scope |
| /v1/admin | POST | /v1/admin/ondc/sandbox/messages/{message_id}/replay | V2-031 | deferred_or_future_scope |
| /v1/admin | GET | /v1/admin/ondc/sandbox/callbacks | V2-031 | deferred_or_future_scope |
| /v1/admin | POST | /v1/admin/ondc/sandbox/kill-switch | V2-031 | deferred_or_future_scope |
| /v1/admin | GET | /v1/admin/ondc/certification-runs | V2-031 | deferred_or_future_scope |
| /v1/admin | POST | /v1/admin/ondc/certification-runs | V2-031 | deferred_or_future_scope |
| /v1/admin | POST | /v1/admin/payments/razorpay/events/{event_id}/replay | V2-012 | dependency_or_open_question_gated |
| /v1/admin | POST | /v1/admin/payments/razorpay/reconciliation-jobs | V2-012 | dependency_or_open_question_gated |
| /v1/admin | GET | /v1/admin/payments/razorpay/reconciliation-jobs/{job_id} | V2-012 | dependency_or_open_question_gated |
| /v1/admin | GET | /v1/admin/payments/settlements | V2-012 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/phone-change-overrides/{id}/approve | V2-055 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/phone-change-overrides/{id}/deny | V2-055 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/pricing/surge/global-settings | V2-060 | deferred_or_future_scope |
| /v1/admin | ANY | /v1/admin/privacy/requests | V2-027 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/privacy/requests/{request_id} | V2-027 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/privacy/requests/{request_id}/approvals | V2-027 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/privacy/requests/{request_id}/cancel | V2-027 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/privacy/requests/{request_id}/steps/{target_key}/replay | V2-027 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/promotions/global | V2-039 | dependency_or_open_question_gated |
| /v1/admin | GET | /v1/admin/qr-campaigns | V2-064 | first_stable_default_off_build_start_gated |
| /v1/admin | GET | /v1/admin/qr-campaigns/{id}/debug | V2-064 | first_stable_default_off_build_start_gated |
| /v1/admin | POST | /v1/admin/qr-campaigns/{id}/abuse-cases/{caseId}/transition | V2-064 | first_stable_default_off_build_start_gated |
| /v1/admin | POST | /v1/admin/qr-campaigns/{id}/revoke | V2-064 | first_stable_default_off_build_start_gated |
| /v1/admin | POST | /v1/admin/qr-campaigns/{id}/suspend | V2-064 | first_stable_default_off_build_start_gated |
| /v1/admin | ANY | /v1/admin/recycled-number-reviews/{id}/decide | V2-055 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/restrictions/audit | V2-046 | deferred_or_future_scope |
| /v1/admin | ANY | /v1/admin/restrictions/rules/publish | V2-046 | deferred_or_future_scope |
| /v1/admin | ANY | /v1/admin/retention/classes | V2-052 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/retention/classes/{class_key}/approve | V2-052 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/retention/decisions | V2-052 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/retention/table-bindings | V2-052 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/revenue/by-stream | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/revenue/by-tenant | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/revenue/exports | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/revenue/summary | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/revenue/tenants/{tenantId} | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/rider-tips/{tip_id}/reconcile | V2-058 | deferred_or_future_scope |
| /v1/admin | ANY | /v1/admin/risk | V2-043 | ready_for_immediate_implementation |
| /v1/admin | POST | /v1/admin/risk/lists/{list_id}/entries | V2-026 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/risk/rule-sets | V2-043 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/risk/rule-sets/{rule_set_id}/request-activation | V2-043 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/risk/rule-sets/{rule_set_id}/second-approve | V2-043 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/session/bootstrap | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/subscription-config | V2-045 | deferred_or_future_scope |
| /v1/admin | ANY | /v1/admin/support/freshdesk-connections | V2-042 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/support/freshdesk-connections/{connection_id}/rotate-secret | V2-042 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/support/freshdesk-connections/{connection_id}/verify | V2-042 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/support/provider-events/{event_id}/replay | V2-042 | dependency_or_open_question_gated |
| /v1/admin | POST | /v1/admin/tally-agent/pairing-intents | V2-065 | dependency_or_open_question_gated |
| /v1/admin | GET | /v1/admin/tally-agent/status | V2-065 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/team | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/team/invitations | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/team/invitations/{id}/resend | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/team/invitations/{id}/revoke | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/team/{memberId} | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/team/{memberId}/audit | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/team/{memberId}/capability-grants | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/team/{memberId}/capability-grants/{grantId} | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/team/{memberId}/reactivate | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/team/{memberId}/suspend-requests | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/tenant-exports/review | V2-061 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/tenant-exports/{export_id}/dpo-decisions | V2-061 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/tenants | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/tenants/{tenantId}/owners | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/tenants/{tenantId}/owners/pii-reveal | V2-030 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/tenants/{tenant_id}/integration | V2-002 | reserved_no_implementation_until_future_spec |
| /v1/admin | ANY | /v1/admin/tenants/{tenant_id}/integration/cache-invalidate | V2-002 | reserved_no_implementation_until_future_spec |
| /v1/admin | ANY | /v1/admin/tenants/{tenant_id}/integration/cutover-phase | V2-002 | reserved_no_implementation_until_future_spec |
| /v1/admin | ANY | /v1/admin/tenants/{tenant_id}/integration/events | V2-002 | reserved_no_implementation_until_future_spec |
| /v1/admin | ANY | /v1/admin/tenants/{tenant_id}/integration/events/{event_id}/replay | V2-002 | reserved_no_implementation_until_future_spec |
| /v1/admin | ANY | /v1/admin/tenants/{tenant_id}/integration/revoke | V2-002 | reserved_no_implementation_until_future_spec |
| /v1/admin | ANY | /v1/admin/tenants/{tenant_id}/integration/verify | V2-002 | reserved_no_implementation_until_future_spec |
| /v1/admin | POST | /v1/admin/tenants/{tenant_id}/mailgun-domain | V2-020 | deleted_or_merged_tombstone |
| /v1/admin | POST | /v1/admin/trust-safety/evidence/{case_id}/view-session | V2-026 | ready_for_immediate_implementation |
| /v1/admin | ANY | /v1/admin/users/{user_id}/phone-change-overrides | V2-055 | dependency_or_open_question_gated |
| /v1/admin | ANY | /v1/admin/users/{user_id}/phone-security | V2-055 | dependency_or_open_question_gated |
| /v1/ai | POST | /v1/ai/extract/business-registration | V2-022 | deferred_or_future_scope |
| /v1/auth | POST | /v1/auth/logout | V2-026 | ready_for_immediate_implementation |
| /v1/auth | POST | /v1/auth/logout-all | V2-026 | ready_for_immediate_implementation |
| /v1/auth | POST | /v1/auth/otp/request | V2-010 | dependency_or_open_question_gated |
| /v1/auth | POST | /v1/auth/otp/send | V2-026 | ready_for_immediate_implementation |
| /v1/auth | POST | /v1/auth/otp/verify | V2-026 | ready_for_immediate_implementation |
| /v1/auth | ANY | /v1/auth/recycled-number/reviews/{id} | V2-055 | dependency_or_open_question_gated |
| /v1/auth | ANY | /v1/auth/recycled-number/reviews/{id}/evidence | V2-055 | dependency_or_open_question_gated |
| /v1/auth | ANY | /v1/auth/recycled-number/reviews/{id}/verify-current-phone | V2-055 | dependency_or_open_question_gated |
| /v1/auth | POST | /v1/auth/refresh | V2-026 | deferred_superseded_by_Kratos |
| /v1/auth | GET | /v1/auth/sessions | V2-026 | ready_for_immediate_implementation |
| /v1/auth | DELETE | /v1/auth/sessions/{session_id} | V2-026 | ready_for_immediate_implementation |
| /v1/auth | POST | /v1/auth/step-up/challenges | V2-026 | ready_for_immediate_implementation |
| /v1/auth | POST | /v1/auth/step-up/challenges/{challenge_id}/verify | V2-026 | ready_for_immediate_implementation |
| /v1/cart | GET | /v1/cart | V2-010 | dependency_or_open_question_gated |
| /v1/cart | DELETE | /v1/cart/items | V2-010 | dependency_or_open_question_gated |
| /v1/cart | ANY | /v1/cart/items/{cart_item_id}/substitution-preference | V2-059 | ready_for_review_not_integrator_approved |
| /v1/cart | POST | /v1/cart/revalidate | V2-010 | dependency_or_open_question_gated |
| /v1/catalog | ANY | /v1/catalog/barcodes/validate | V2-024 | dependency_or_open_question_gated |
| /v1/catalog | GET | /v1/catalog/categories | V2-018 | ready_for_immediate_implementation |
| /v1/catalog | GET | /v1/catalog/categories/by-id/{category_id} | V2-018 | ready_for_immediate_implementation |
| /v1/catalog | GET | /v1/catalog/categories/{slug} | V2-018 | ready_for_immediate_implementation |
| /v1/catalog | GET | /v1/catalog/gtin/{gtin} | V2-018 | ready_for_immediate_implementation |
| /v1/catalog | GET | /v1/catalog/home | V2-010 | dependency_or_open_question_gated |
| /v1/catalog | GET | /v1/catalog/listings/{listing_id} | V2-010 | dependency_or_open_question_gated |
| /v1/catalog | GET | /v1/catalog/search | V2-018 | ready_for_immediate_implementation |
| /v1/checkout | POST | /v1/checkout/confirm | V2-010 | dependency_or_open_question_gated |
| /v1/checkout | ANY | /v1/checkout/intents/{checkout_intent_id}/coupons/{code} | V2-039 | dependency_or_open_question_gated |
| /v1/checkout | POST | /v1/checkout/preview | V2-010 | dependency_or_open_question_gated |
| /v1/checkout | ANY | /v1/checkout/pricing/preview | V2-039 | dependency_or_open_question_gated |
| /v1/checkout | ANY | /v1/checkout/restriction-preview | V2-046 | deferred_or_future_scope |
| /v1/checkout | ANY | /v1/checkout/route-preview | V2-062 | deferred_or_future_scope |
| /v1/customer | POST | /v1/customer/attribution/qr-touch | V2-064 | first_stable_default_off_build_start_gated |
| /v1/customer | POST | /v1/customer/checkout/intents | V2-003 | dependency_or_open_question_gated |
| /v1/customer | GET | /v1/customer/checkout/intents/{checkout_intent_id} | V2-003 | dependency_or_open_question_gated |
| /v1/customer | POST | /v1/customer/checkout/intents/{checkout_intent_id}/confirm | V2-003 | dependency_or_open_question_gated |
| /v1/customer | POST | /v1/customer/checkout/intents/{id}/confirm | V2-003 | legacy_shape_alias_provenance |
| /v1/customer | ANY | /v1/customer/delivery/options/quote | V2-028 | dependency_or_open_question_gated |
| /v1/customer | ANY | /v1/customer/delivery/slot-holds | V2-028 | dependency_or_open_question_gated |
| /v1/customer | ANY | /v1/customer/delivery/slot-holds/{hold_id} | V2-028 | dependency_or_open_question_gated |
| /v1/customer | ANY | /v1/customer/delivery/slots | V2-028 | dependency_or_open_question_gated |
| /v1/customer | GET | /v1/customer/orders/{id} | V2-003 | legacy_shape_alias_provenance |
| /v1/customer | GET | /v1/customer/orders/{order_id} | V2-003 | dependency_or_open_question_gated |
| /v1/customer | ANY | /v1/customer/orders/{order_id}/prep-cancel | V2-063 | deferred_or_future_scope |
| /v1/customer | ANY | /v1/customer/orders/{order_id}/prep-status | V2-063 | deferred_or_future_scope |
| /v1/customer | ANY | /v1/customer/orders/{order_id}/rider-tip-intents | V2-058 | deferred_or_future_scope |
| /v1/customer | ANY | /v1/customer/orders/{order_id}/rider-tips | V2-058 | deferred_or_future_scope |
| /v1/customer | ANY | /v1/customer/orders/{order_id}/tip-eligibility | V2-058 | deferred_or_future_scope |
| /v1/customer | ANY | /v1/customer/privacy/access-exports | V2-053 | conditionally_ready_but_gated |
| /v1/customer | ANY | /v1/customer/privacy/access-exports/{request_id} | V2-053 | conditionally_ready_but_gated |
| /v1/customer | ANY | /v1/customer/privacy/access-exports/{request_id}/cancel | V2-053 | conditionally_ready_but_gated |
| /v1/customer | ANY | /v1/customer/privacy/access-exports/{request_id}/download | V2-053 | conditionally_ready_but_gated |
| /v1/customer | ANY | /v1/customer/privacy/access-exports/{request_id}/download-grants | V2-053 | conditionally_ready_but_gated |
| /v1/customer | GET | /v1/customer/store-preference-suggestions/{id} | V2-064 | first_stable_default_off_build_start_gated |
| /v1/customer | POST | /v1/customer/store-preference-suggestions/{id}/choose-another | V2-064 | first_stable_default_off_build_start_gated |
| /v1/customer | POST | /v1/customer/store-preference-suggestions/{id}/confirm | V2-064 | first_stable_default_off_build_start_gated |
| /v1/customer | POST | /v1/customer/store-preference-suggestions/{id}/skip | V2-064 | first_stable_default_off_build_start_gated |
| /v1/customer | POST | /v1/customer/store-preference-suggestions/{id}/undo | V2-064 | first_stable_default_off_build_start_gated |
| /v1/customer | PUT | /v1/customer/store-selection | V2-010 | dependency_or_open_question_gated |
| /v1/customer | GET | /v1/customer/stores/eligible | V2-010 | dependency_or_open_question_gated |
| /v1/customer | ANY | /v1/customer/subscription-cycles/{cycle_id}/reconsent | V2-045 | deferred_or_future_scope |
| /v1/customer | ANY | /v1/customer/subscriptions | V2-045 | deferred_or_future_scope |
| /v1/customer | ANY | /v1/customer/subscriptions/{subscription_id} | V2-045 | deferred_or_future_scope |
| /v1/customer | ANY | /v1/customer/subscriptions/{subscription_id}/cancel | V2-045 | deferred_or_future_scope |
| /v1/customer | ANY | /v1/customer/subscriptions/{subscription_id}/items | V2-045 | deferred_or_future_scope |
| /v1/customer | ANY | /v1/customer/subscriptions/{subscription_id}/pause | V2-045 | deferred_or_future_scope |
| /v1/customer | ANY | /v1/customer/subscriptions/{subscription_id}/resume | V2-045 | deferred_or_future_scope |
| /v1/customer | ANY | /v1/customer/subscriptions/{subscription_id}/skip-next | V2-045 | deferred_or_future_scope |
| /v1/customer | ANY | /v1/customer/substitution-preferences | V2-059 | ready_for_review_not_integrator_approved |
| /v1/customer | ANY | /v1/customer/support/nps | V2-042 | dependency_or_open_question_gated |
| /v1/customer | POST | /v1/customer/support/tickets | V2-042 | dependency_or_open_question_gated |
| /v1/customer | ANY | /v1/customer/support/tickets/{ticket_id} | V2-042 | dependency_or_open_question_gated |
| /v1/customer | ANY | /v1/customer/support/tickets/{ticket_id}/close | V2-042 | dependency_or_open_question_gated |
| /v1/customer | ANY | /v1/customer/support/tickets/{ticket_id}/messages | V2-042 | dependency_or_open_question_gated |
| /v1/customer | ANY | /v1/customer/support/tickets/{ticket_id}/reopen | V2-042 | dependency_or_open_question_gated |
| /v1/customers | ANY | /v1/customers/me/age-claims | V2-046 | deferred_or_future_scope |
| /v1/customers | ANY | /v1/customers/me/age-proofs | V2-046 | deferred_or_future_scope |
| /v1/customers | ANY | /v1/customers/me/prescriptions | V2-046 | deferred_or_future_scope |
| /v1/erp-agent | ANY | /v1/erp-agent/bootstrap | V2-034 | reserved_no_implementation_until_future_spec |
| /v1/erp-agent | ANY | /v1/erp-agent/cert-renewal | V2-034 | reserved_no_implementation_until_future_spec |
| /v1/erp-agent | ANY | /v1/erp-agent/local-audit-summary | V2-034 | reserved_no_implementation_until_future_spec |
| /v1/erp-agent | ANY | /v1/erp-agent/poll | V2-034 | reserved_no_implementation_until_future_spec |
| /v1/erp-agents | ANY | /v1/erp-agents/installations | V2-034 | reserved_no_implementation_until_future_spec |
| /v1/erp-agents | ANY | /v1/erp-agents/installations/{install_id} | V2-034 | reserved_no_implementation_until_future_spec |
| /v1/erp-agents | ANY | /v1/erp-agents/installations/{install_id}/approve-allowlist | V2-034 | reserved_no_implementation_until_future_spec |
| /v1/erp-agents | ANY | /v1/erp-agents/installations/{install_id}/approve-update | V2-034 | reserved_no_implementation_until_future_spec |
| /v1/erp-agents | ANY | /v1/erp-agents/installations/{install_id}/audit-summary | V2-034 | reserved_no_implementation_until_future_spec |
| /v1/erp-agents | ANY | /v1/erp-agents/installations/{install_id}/manual-recovery | V2-034 | reserved_no_implementation_until_future_spec |
| /v1/erp-agents | ANY | /v1/erp-agents/installations/{install_id}/revoke | V2-034 | reserved_no_implementation_until_future_spec |
| /v1/erp-agents | ANY | /v1/erp-agents/installations/{install_id}/rotate-certificate | V2-034 | reserved_no_implementation_until_future_spec |
| /v1/erp-agents | ANY | /v1/erp-agents/registration-intents | V2-034 | reserved_no_implementation_until_future_spec |
| /v1/erp-mapping | GET | /v1/erp-mapping/profiles/active?backend=&dialect= | V2-035 | phase1_default_off_implementation |
| /v1/erp-mapping | POST | /v1/erp-mapping/profiles/{profile_id}/activate | V2-035 | phase1_default_off_implementation |
| /v1/erp-mapping | POST | /v1/erp-mapping/profiles/{profile_id}/rollback | V2-035 | phase1_default_off_implementation |
| /v1/erp-mapping | GET | /v1/erp-mapping/proposals/{proposal_id} | V2-035 | phase1_default_off_implementation |
| /v1/erp-mapping | POST | /v1/erp-mapping/proposals/{proposal_id}/approve | V2-035 | phase1_default_off_implementation |
| /v1/erp-mapping | PUT | /v1/erp-mapping/proposals/{proposal_id}/edits | V2-035 | phase1_default_off_implementation |
| /v1/erp-mapping | POST | /v1/erp-mapping/proposals/{proposal_id}/reject | V2-035 | phase1_default_off_implementation |
| /v1/erp-mapping | POST | /v1/erp-mapping/runs | V2-035 | phase1_default_off_implementation |
| /v1/erp-mapping | GET | /v1/erp-mapping/runs/{run_id} | V2-035 | phase1_default_off_implementation |
| /v1/erp-mapping | POST | /v1/erp-mapping/runs/{run_id}/proposals | V2-035 | phase1_default_off_implementation |
| /v1/finance | ANY | /v1/finance/wallet/reconciliation | V2-044 | deferred_or_future_scope |
| /v1/finance | ANY | /v1/finance/wallet/reconciliation/run | V2-044 | deferred_or_future_scope |
| /v1/flags | ANY | /v1/flags/bootstrap | V2-048 | ready_for_immediate_implementation |
| /v1/flags | ANY | /v1/flags/evaluate | V2-048 | ready_for_immediate_implementation |
| /v1/health | ANY | /v1/health/ping | V2-006 | dependency_or_open_question_gated |
| /v1/i18n | ANY | /v1/i18n/bundles/{surface}/{locale} | V2-041 | dependency_or_open_question_gated |
| /v1/i18n | ANY | /v1/i18n/locales | V2-041 | dependency_or_open_question_gated |
| /v1/i18n | ANY | /v1/i18n/resolve-locale | V2-041 | dependency_or_open_question_gated |
| /v1/integrations | ANY | /v1/integrations/erpnext/events | V2-002 | reserved_no_implementation_until_future_spec |
| /v1/internal | ANY | /v1/internal/catalog/checkout-snapshot | V2-024 | dependency_or_open_question_gated |
| /v1/internal | POST | /v1/internal/catalog-image-regeneration/requests | V2-066 | dependency_or_open_question_gated |
| /v1/internal | ANY | /v1/internal/e2e/first-tenant/runs | V2-007 | dependency_or_open_question_gated |
| /v1/internal | ANY | /v1/internal/e2e/first-tenant/runs/{run_id} | V2-007 | dependency_or_open_question_gated |
| /v1/internal | ANY | /v1/internal/e2e/first-tenant/runs/{run_id}/rollback-rehearsal | V2-007 | dependency_or_open_question_gated |
| /v1/internal | ANY | /v1/internal/e2e/first-tenant/runs/{run_id}/seal | V2-007 | dependency_or_open_question_gated |
| /v1/internal | ANY | /v1/internal/e2e/first-tenant/runs/{run_id}/steps/{step_key} | V2-007 | dependency_or_open_question_gated |
| /v1/internal | ANY | /v1/internal/erp-adapter/tally/catalog-pulls | V2-033 | reserved_no_implementation_until_future_spec |
| /v1/internal | ANY | /v1/internal/erp-adapter/tally/stock-pulls | V2-033 | reserved_no_implementation_until_future_spec |
| /v1/internal | ANY | /v1/internal/inventory/adjustments/blockers | V2-057 | dependency_or_open_question_gated |
| /v1/internal | ANY | /v1/internal/inventory/adjustments/{adjustment_id}/erp-mirror-result | V2-057 | dependency_or_open_question_gated |
| /v1/internal | ANY | /v1/internal/inventory/balances/{id} | V2-024 | dependency_or_open_question_gated |
| /v1/internal | ANY | /v1/internal/inventory/freeze-precheck | V2-057 | dependency_or_open_question_gated |
| /v1/internal | ANY | /v1/internal/launch-gates/abort | V2-023 | conditionally_ready_but_gated |
| /v1/internal | ANY | /v1/internal/launch-gates/approve-go | V2-023 | conditionally_ready_but_gated |
| /v1/internal | ANY | /v1/internal/launch-gates/evaluate | V2-023 | conditionally_ready_but_gated |
| /v1/internal | ANY | /v1/internal/launch-gates/freeze | V2-023 | conditionally_ready_but_gated |
| /v1/internal | ANY | /v1/internal/orders/{order_id}/3pl/assign | V2-019 | deferred_or_future_scope |
| /v1/internal | ANY | /v1/internal/orders/{order_id}/3pl/quote | V2-019 | deferred_or_future_scope |
| /v1/internal | ANY | /v1/internal/orders/{order_id}/invoice-issuance | V2-040 | dependency_or_open_question_gated |
| /v1/internal | ANY | /v1/internal/pricing/adjustments/quote | V2-039 | dependency_or_open_question_gated |
| /v1/internal | ANY | /v1/internal/pricing/freeze | V2-039 | dependency_or_open_question_gated |
| /v1/internal | ANY | /v1/internal/pricing/surge/evaluate | V2-060 | deferred_or_future_scope |
| /v1/internal | ANY | /v1/internal/pricing/surge/finalize | V2-060 | deferred_or_future_scope |
| /v1/internal | ANY | /v1/internal/pricing/surge/refund-adjustment | V2-060 | deferred_or_future_scope |
| /v1/internal | ANY | /v1/internal/pricing/{pricing_snapshot_id}/commit | V2-039 | dependency_or_open_question_gated |
| /v1/internal | ANY | /v1/internal/pricing/{pricing_snapshot_id}/release | V2-039 | dependency_or_open_question_gated |
| /v1/internal | POST | /v1/internal/retention/decisions:classify | V2-052 | dependency_or_open_question_gated |
| /v1/internal | ANY | /v1/internal/returns/{return_event_id}/credit-note | V2-040 | dependency_or_open_question_gated |
| /v1/internal | POST | /v1/internal/uploads/materialize-external-image | V2-029 | dependency_or_open_question_gated |
| /v1/internal | POST | /v1/internal/uploads/materialize-generated-image | V2-029 | dependency_or_open_question_gated |
| /v1/invoices | GET | /v1/invoices/{invoice_id} | V2-040 | dependency_or_open_question_gated |
| /v1/invoices | GET | /v1/invoices/{invoice_id}/pdf | V2-010 | dependency_or_open_question_gated |
| /v1/location | ANY | /v1/location/eta | V2-014 | legacy_shape_alias_provenance |
| /v1/location | ANY | /v1/location/geocode | V2-014 | legacy_shape_alias_provenance |
| /v1/location | POST | /v1/location/geocode/forward | V2-014 | dependency_or_open_question_gated |
| /v1/location | POST | /v1/location/geocode/reverse | V2-014 | dependency_or_open_question_gated |
| /v1/location | ANY | /v1/location/reverse-geocode | V2-014 | legacy_shape_alias_provenance |
| /v1/location | POST | /v1/location/serviceability/check | V2-014 | dependency_or_open_question_gated |
| /v1/magic-list | POST | /v1/magic-list/jobs | V2-022 | deferred_or_future_scope |
| /v1/magic-list | GET | /v1/magic-list/jobs/{id} | V2-022 | legacy_shape_alias_provenance |
| /v1/magic-list | GET | /v1/magic-list/jobs/{job_id} | V2-022 | deferred_or_future_scope |
| /v1/magic-list | POST | /v1/magic-list/jobs/{job_id}/apply-to-cart | V2-022 | deferred_or_future_scope |
| /v1/magic-list | POST | /v1/magic-list/jobs/{job_id}/cancel | V2-022 | deferred_or_future_scope |
| /v1/magic-list | POST | /v1/magic-list/jobs/{job_id}/feedback | V2-022 | deferred_or_future_scope |
| /v1/me | ANY | /v1/me/notification-preferences | V2-011 | dependency_or_open_question_gated |
| /v1/me | GET | /v1/me/notifications/pending | V2-011 | dependency_or_open_question_gated |
| /v1/me | PUT | /v1/me/notifications/preferences | V2-020 | deleted_or_merged_tombstone |
| /v1/me | POST | /v1/me/notifications/{notification_id}/ack | V2-011 | dependency_or_open_question_gated |
| /v1/me | ANY | /v1/me/preferences/locale | V2-041 | dependency_or_open_question_gated |
| /v1/me | ANY | /v1/me/push-tokens | V2-011 | dependency_or_open_question_gated |
| /v1/me | ANY | /v1/me/push-tokens/{token_id} | V2-011 | dependency_or_open_question_gated |
| /v1/me | ANY | /v1/me/wallet | V2-044 | deferred_or_future_scope |
| /v1/me | ANY | /v1/me/wallet/ledger | V2-044 | deferred_or_future_scope |
| /v1/me | ANY | /v1/me/wallet/preferences | V2-044 | deferred_or_future_scope |
| /v1/mobile | GET | /v1/mobile/customer/bootstrap | V2-010 | dependency_or_open_question_gated |
| /v1/mobile | POST | /v1/mobile/customer/device | V2-010 | dependency_or_open_question_gated |
| /v1/notifications | POST | /v1/notifications/intents | V2-011 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/catalog-scopes/{scope_id}/review | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/documents/{document_id}/review | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/go-live-gate/runs/{gate_run_id} | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/go-live-gate/runs/{gate_run_id}/activate | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/go-live-gate/runs/{gate_run_id}/approve | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/inventory-baseline/lines/{line_id} | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/inventory-baseline/sessions/{count_session_id}/reconcile | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/preflight/bootstrap | V2-006 | dependency_or_open_question_gated |
| /v1/onboarding | POST | /v1/onboarding/preflight/complete | V2-006 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/preflight/sessions | V2-006 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/preflight/sessions/{id} | V2-006 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/preflight/sessions/{id}/cancel | V2-006 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/preflight/sessions/{id}/document-readiness | V2-006 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/preflight/sessions/{id}/network-check | V2-006 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/preflight/sessions/{id}/support-exceptions | V2-006 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/resume | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/sessions | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/sessions/{session_id} | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/sessions/{session_id}/act-state | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/sessions/{session_id}/act1/complete | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/sessions/{session_id}/act2/complete | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/sessions/{session_id}/act3/complete | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/sessions/{session_id}/act4/complete | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/sessions/{session_id}/act5/complete | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/sessions/{session_id}/catalog/imports | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/sessions/{session_id}/documents | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/sessions/{session_id}/go-live-gate/runs | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/sessions/{session_id}/inventory-baseline/sessions | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/sessions/{session_id}/owner-store-profile | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/sessions/{session_id}/payment-setup/check | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/sessions/{session_id}/pos-erp-checks/run | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/sessions/{session_id}/pos-test-sale/run | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/sessions/{session_id}/resume-link | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/sessions/{session_id}/store-setup | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/sessions/{session_id}/training/assignments | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/tenants/{tenant_id}/audit | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/tenants/{tenant_id}/readiness-summary | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/tenants/{tenant_id}/rollback-to-not-live | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding | ANY | /v1/onboarding/training/assignments/{assignment_id}/complete | V2-017 | dependency_or_open_question_gated |
| /v1/onboarding-act-0-are-you-ready-preflight | ANY | /v1/onboarding-act-0-are-you-ready-preflight | V2-006 | dependency_or_open_question_gated |
| /v1/openapi.json | ANY | /v1/openapi.json | V2-004 | ready_for_immediate_implementation |
| /v1/operator | ANY | /v1/operator/audit | V2-013 | dependency_or_open_question_gated |
| /v1/operator | GET | /v1/operator/bootstrap | V2-013 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/cancellations | V2-013 | dependency_or_open_question_gated |
| /v1/operator | POST | /v1/operator/catalog-image-regeneration/requests | V2-066 | dependency_or_open_question_gated |
| /v1/operator | GET | /v1/operator/catalog-image-regeneration/requests/{run_id} | V2-066 | dependency_or_open_question_gated |
| /v1/operator | POST | /v1/operator/catalog-image-regeneration/requests/{run_id}/retry | V2-066 | dependency_or_open_question_gated |
| /v1/operator | POST | /v1/operator/catalog-image-regeneration/requests/{run_id}/source-upload | V2-066 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/catalog/change-requests | V2-024 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/catalog/image-extractions | V2-025 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/catalog/import-batches | V2-025 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/catalog/import-batches/{batch_id} | V2-025 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/catalog/import-batches/{batch_id}/cancel | V2-025 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/catalog/import-batches/{batch_id}/retry | V2-025 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/catalog/import-batches/{batch_id}/rows | V2-025 | dependency_or_open_question_gated |
| /v1/operator | GET | /v1/operator/catalog/index/status | V2-018 | ready_for_immediate_implementation |
| /v1/operator | ANY | /v1/operator/catalog/listings | V2-024 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/catalog/listings/{id}/overrides | V2-024 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/catalog/moderation/bulk-action | V2-025 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/catalog/moderation/items/{item_id} | V2-025 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/catalog/moderation/items/{item_id}/action | V2-025 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/catalog/moderation/queue | V2-025 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/cold-chain-sla-policy | V2-059 | ready_for_review_not_integrator_approved |
| /v1/operator | ANY | /v1/operator/cold-chain/alerts | V2-059 | ready_for_review_not_integrator_approved |
| /v1/operator | ANY | /v1/operator/cold-chain/alerts/{breach_id}/resolve | V2-059 | ready_for_review_not_integrator_approved |
| /v1/operator | ANY | /v1/operator/delivery/orders/{order_id}/cancellation-preview | V2-028 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/delivery/orders/{order_id}/force-cancel | V2-028 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/delivery/slot-templates | V2-028 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/delivery/slot-templates/{template_id} | V2-028 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/delivery/slots | V2-028 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/delivery/slots/{slot_id}/close | V2-028 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/delivery/stock-review/{case_id}/resolve | V2-028 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/delivery/stock-review/{case_id}/retry | V2-028 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/erp-sync/conflicts | V2-036 | phase1_default_off_implementation |
| /v1/operator | ANY | /v1/operator/erp-sync/conflicts/{conflict_id} | V2-036 | phase1_default_off_implementation |
| /v1/operator | ANY | /v1/operator/erp-sync/conflicts/{conflict_id}/resolve | V2-036 | phase1_default_off_implementation |
| /v1/operator | ANY | /v1/operator/erp-sync/jobs | V2-036 | phase1_default_off_implementation |
| /v1/operator | ANY | /v1/operator/erp-sync/jobs/{job_id} | V2-036 | phase1_default_off_implementation |
| /v1/operator | ANY | /v1/operator/erp-sync/reconciliation/runs | V2-036 | phase1_default_off_implementation |
| /v1/operator | ANY | /v1/operator/erp-sync/reconciliation/runs/{run_id} | V2-036 | phase1_default_off_implementation |
| /v1/operator | ANY | /v1/operator/erp-sync/reconciliation/runs/{run_id}/export.csv | V2-036 | phase1_default_off_implementation |
| /v1/operator | GET | /v1/operator/erp-sync/status | V2-036 | phase1_default_off_implementation |
| /v1/operator | PUT | /v1/operator/gstn-credentials | V2-026 | ready_for_immediate_implementation |
| /v1/operator | ANY | /v1/operator/i18n/overrides | V2-041 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/i18n/overrides/{version_id}/submit-review | V2-041 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/inventory-hints | V2-047 | ready_but_deferred_scope |
| /v1/operator | ANY | /v1/operator/inventory-hints/{hint_id} | V2-047 | ready_but_deferred_scope |
| /v1/operator | ANY | /v1/operator/inventory-hints/{hint_id}/acknowledge | V2-047 | ready_but_deferred_scope |
| /v1/operator | ANY | /v1/operator/inventory/count-sessions | V2-057 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/inventory/count-sessions/{session_id} | V2-057 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/inventory/count-sessions/{session_id}/apply-adjustments | V2-057 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/inventory/count-sessions/{session_id}/approve | V2-057 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/inventory/count-sessions/{session_id}/cancel | V2-057 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/inventory/count-sessions/{session_id}/items/{item_id}/captures | V2-057 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/inventory/count-sessions/{session_id}/items/{item_id}/review | V2-057 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/inventory/count-sessions/{session_id}/release-freeze | V2-057 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/inventory/count-sessions/{session_id}/start-freeze | V2-057 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/inventory/count-sessions/{session_id}/submit | V2-057 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/inventory/shrinkage/by-listing | V2-057 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/inventory/shrinkage/export | V2-057 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/inventory/shrinkage/summary | V2-057 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/inventory/shrinkage/{store_listing_id} | V2-057 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/invoices/export | V2-040 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/invoices/{invoice_id}/irp/cancel | V2-040 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/invoices/{invoice_id}/irp/resubmit | V2-040 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/notifications | V2-011 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/notifications/{id} | V2-011 | dependency_or_open_question_gated |
| /v1/operator | GET | /v1/operator/notifications/failures | V2-011 | dependency_or_open_question_gated |
| /v1/operator | POST | /v1/operator/notifications/{notification_id}/replay | V2-011 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/orders | V2-013 | dependency_or_open_question_gated |
| /v1/operator | GET | /v1/operator/orders/{id}/saga | V2-003 | legacy_shape_alias_provenance |
| /v1/operator | ANY | /v1/operator/orders/{order_id} | V2-013 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/orders/{order_id}/3pl | V2-019 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/orders/{order_id}/3pl/assign | V2-019 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/orders/{order_id}/3pl/cancel | V2-019 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/orders/{order_id}/3pl/fallback-first-party | V2-019 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/orders/{order_id}/accept | V2-013 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/orders/{order_id}/assign-picker | V2-013 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/orders/{order_id}/assign-rider | V2-013 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/orders/{order_id}/cancel | V2-013 | dependency_or_open_question_gated |
| /v1/operator | POST | /v1/operator/orders/{order_id}/recovery-actions | V2-003 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/orders/{order_id}/reject | V2-013 | dependency_or_open_question_gated |
| /v1/operator | GET | /v1/operator/orders/{order_id}/saga | V2-003 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/outlets/{outlet_id}/3pl-config | V2-019 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/overnight-prep/exceptions/{exception_id}/resolve | V2-063 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/overnight-prep/slots | V2-063 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/overnight-prep/slots/{slot_id}/force-dispatch | V2-063 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/overnight-prep/slots/{slot_id}/pause | V2-063 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/overnight-prep/windows | V2-063 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/overnight-prep/windows/{window_id} | V2-063 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/picking-tasks | V2-013 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/pricing/surge/curves | V2-060 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/pricing/surge/curves/{curve_id} | V2-060 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/pricing/surge/curves/{curve_id}:approve | V2-060 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/pricing/surge/curves/{curve_id}:pause | V2-060 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/pricing/surge/curves/{curve_id}:preview | V2-060 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/pricing/surge/curves/{curve_id}:submit-approval | V2-060 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/pricing/surge/orders/{order_id} | V2-060 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/privacy/access-exports | V2-053 | conditionally_ready_but_gated |
| /v1/operator | ANY | /v1/operator/privacy/access-exports/{request_id} | V2-053 | conditionally_ready_but_gated |
| /v1/operator | ANY | /v1/operator/privacy/access-exports/{request_id}/approve-cost | V2-053 | conditionally_ready_but_gated |
| /v1/operator | ANY | /v1/operator/privacy/access-exports/{request_id}/approve-on-behalf | V2-053 | conditionally_ready_but_gated |
| /v1/operator | ANY | /v1/operator/privacy/access-exports/{request_id}/cancel | V2-053 | conditionally_ready_but_gated |
| /v1/operator | ANY | /v1/operator/privacy/access-exports/{request_id}/escalate | V2-053 | conditionally_ready_but_gated |
| /v1/operator | ANY | /v1/operator/privacy/access-exports/{request_id}/rebuild | V2-053 | conditionally_ready_but_gated |
| /v1/operator | GET | /v1/operator/post-delivery/exceptions | V2-038 | dependency_or_open_question_gated |
| /v1/operator | GET | /v1/operator/post-delivery/exceptions/{id} | V2-038 | dependency_or_open_question_gated |
| /v1/operator | POST | /v1/operator/post-delivery/exceptions/{id}/approve | V2-038 | dependency_or_open_question_gated |
| /v1/operator | POST | /v1/operator/post-delivery/exceptions/{id}/reject | V2-038 | dependency_or_open_question_gated |
| /v1/operator | POST | /v1/operator/post-delivery/exceptions/{id}/request-info | V2-038 | dependency_or_open_question_gated |
| /v1/operator | POST | /v1/operator/post-delivery/exceptions/{id}/co-sign | V2-038 | dependency_or_open_question_gated |
| /v1/operator | POST | /v1/operator/post-delivery/exceptions/{id}/qc | V2-038 | dependency_or_open_question_gated |
| /v1/operator | POST | /v1/operator/post-delivery/exceptions/{id}/retry-refund | V2-038 | dependency_or_open_question_gated |
| /v1/operator | POST | /v1/operator/post-delivery/exceptions/{id}/reconcile | V2-038 | dependency_or_open_question_gated |
| /v1/operator | GET | /v1/operator/post-delivery/exceptions/{id}/debug | V2-038 | dependency_or_open_question_gated |
| /v1/operator | POST | /v1/operator/post-delivery/exceptions/{id}/repair | V2-038 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/promotions | V2-039 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/promotions/{promotion_id} | V2-039 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/promotions/{promotion_id}/approve | V2-039 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/promotions/{promotion_id}/archive | V2-039 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/promotions/{promotion_id}/budget-periods | V2-039 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/promotions/{promotion_id}/clone | V2-039 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/promotions/{promotion_id}/pause | V2-039 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/promotions/{promotion_id}/schedule | V2-039 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/promotions/{promotion_id}/submit-approval | V2-039 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/promotions/{promotion_id}/usage | V2-039 | dependency_or_open_question_gated |
| /v1/operator | POST | /v1/operator/qr-campaigns | V2-064 | first_stable_default_off_build_start_gated |
| /v1/operator | GET | /v1/operator/qr-campaigns | V2-064 | first_stable_default_off_build_start_gated |
| /v1/operator | GET | /v1/operator/qr-campaigns/{id} | V2-064 | first_stable_default_off_build_start_gated |
| /v1/operator | GET | /v1/operator/qr-campaigns/{id}/analytics | V2-064 | first_stable_default_off_build_start_gated |
| /v1/operator | POST | /v1/operator/qr-campaigns/{id}/pause | V2-064 | first_stable_default_off_build_start_gated |
| /v1/operator | POST | /v1/operator/qr-campaigns/{id}/resume | V2-064 | first_stable_default_off_build_start_gated |
| /v1/operator | ANY | /v1/operator/restrictions/prescriptions/{prescription_id}/review | V2-046 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/restrictions/proofs/{proof_id}/review | V2-046 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/rider-assignments | V2-013 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/rider-tips | V2-058 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/rider-tips/{tip_id} | V2-058 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/rider-tips/{tip_id}/assignment-corrections | V2-058 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/rider-tips/{tip_id}/refund-intents | V2-058 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/risk | V2-043 | ready_for_immediate_implementation |
| /v1/operator | ANY | /v1/operator/risk/allowlist | V2-043 | ready_for_immediate_implementation |
| /v1/operator | ANY | /v1/operator/risk/denylist | V2-043 | ready_for_immediate_implementation |
| /v1/operator | ANY | /v1/operator/risk/false-positive-cases | V2-043 | ready_for_immediate_implementation |
| /v1/operator | ANY | /v1/operator/risk/false-positive-cases/{case_id}/close | V2-043 | ready_for_immediate_implementation |
| /v1/operator | ANY | /v1/operator/risk/lists | V2-043 | ready_for_immediate_implementation |
| /v1/operator | ANY | /v1/operator/risk/lists/{entry_id}/revoke | V2-043 | ready_for_immediate_implementation |
| /v1/operator | ANY | /v1/operator/risk/review-cases | V2-043 | ready_for_immediate_implementation |
| /v1/operator | ANY | /v1/operator/risk/review-cases/{case_id} | V2-043 | ready_for_immediate_implementation |
| /v1/operator | ANY | /v1/operator/risk/review-cases/{case_id}/assign | V2-043 | ready_for_immediate_implementation |
| /v1/operator | ANY | /v1/operator/risk/review-cases/{case_id}/resolve | V2-043 | ready_for_immediate_implementation |
| /v1/operator | ANY | /v1/operator/risk/review-cases/{case_id}/second-approve | V2-043 | ready_for_immediate_implementation |
| /v1/operator | GET | /v1/operator/service-areas | V2-014 | dependency_or_open_question_gated |
| /v1/operator | POST | /v1/operator/service-areas | V2-014 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/service-areas/{zone_id} | V2-014 | legacy_shape_alias_provenance |
| /v1/operator | ANY | /v1/operator/service-areas/{zone_id}/archive | V2-014 | legacy_shape_alias_provenance |
| /v1/operator | ANY | /v1/operator/service-areas/{zone_id}/versions | V2-014 | legacy_shape_alias_provenance |
| /v1/operator | POST | /v1/operator/service-areas/{zone_id}/versions/{version_id}/approve | V2-014 | dependency_or_open_question_gated |
| /v1/operator | POST | /v1/operator/service-areas/{zone_id}/versions/{version_id}/publish | V2-014 | dependency_or_open_question_gated |
| /v1/operator | POST | /v1/operator/service-areas/{zone_id}/versions/{version_id}/request-approval | V2-014 | dependency_or_open_question_gated |
| /v1/operator | POST | /v1/operator/service-areas/{zone_id}/versions/{version_id}/rollback | V2-014 | dependency_or_open_question_gated |
| /v1/operator | POST | /v1/operator/service-areas/{zone_id}/versions/{version_id}/validate | V2-014 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/settlement | V2-013 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/settlement/export | V2-013 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/staging-locations | V2-063 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/staging-locations/{location_id} | V2-063 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/stock-corrections | V2-057 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/stock-corrections/{correction_id}/action | V2-057 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/subscription-cycles/review | V2-045 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/subscriptions | V2-045 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/subscriptions/{subscription_id} | V2-045 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/subscriptions/{subscription_id}/cancel-request | V2-045 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/subscriptions/{subscription_id}/pause | V2-045 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/subscriptions/{subscription_id}/resume | V2-045 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/substitution-policy | V2-059 | ready_for_review_not_integrator_approved |
| /v1/operator | ANY | /v1/operator/substitution-proposals | V2-059 | ready_for_review_not_integrator_approved |
| /v1/operator | ANY | /v1/operator/substitution-rollups | V2-059 | ready_for_review_not_integrator_approved |
| /v1/operator | ANY | /v1/operator/substitutions | V2-013 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/substitutions/{substitution_id}/action | V2-013 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/support-handoffs | V2-013 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/support-handoffs/{handoff_id}/retry | V2-013 | dependency_or_open_question_gated |
| /v1/operator | POST | /v1/operator/support/tickets | V2-042 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/support/tickets/{ticket_id} | V2-042 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/support/tickets/{ticket_id}/escalate | V2-042 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/support/tickets/{ticket_id}/internal-notes | V2-042 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/support/tickets/{ticket_id}/public-replies | V2-042 | dependency_or_open_question_gated |
| /v1/operator | ANY | /v1/operator/support/tickets/{ticket_id}/refund-intents | V2-042 | dependency_or_open_question_gated |
| /v1/operator | POST | /v1/operator/tenant-exports/{export_id}/download-session | V2-026 | ready_for_immediate_implementation |
| /v1/operator | ANY | /v1/operator/wallet/accounts/{wallet_account_id} | V2-044 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/wallet/accounts/{wallet_account_id}/freeze | V2-044 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/wallet/accounts/{wallet_account_id}/manual-credits | V2-044 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/wallet/accounts/{wallet_account_id}/unfreeze | V2-044 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/wallet/search | V2-044 | deferred_or_future_scope |
| /v1/operator | ANY | /v1/operator/wallet/transactions/{transaction_id}/reverse | V2-044 | deferred_or_future_scope |
| /v1/orders | GET | /v1/orders/{commerce_order_id}/payments | V2-012 | dependency_or_open_question_gated |
| /v1/orders | POST | /v1/orders/{commerce_order_id}/payments/razorpay/order | V2-012 | dependency_or_open_question_gated |
| /v1/orders | POST | /v1/orders/{commerce_order_id}/payments/razorpay/verify | V2-012 | dependency_or_open_question_gated |
| /v1/orders | POST | /v1/orders/{commerce_order_id}/refund-intents | V2-012 | dependency_or_open_question_gated |
| /v1/orders | GET | /v1/orders/{order_id} | V2-010 | dependency_or_open_question_gated |
| /v1/orders | POST | /v1/orders/{order_id}/cancel | V2-010 | dependency_or_open_question_gated |
| /v1/orders | ANY | /v1/orders/{order_id}/cold-chain-decisions | V2-059 | ready_for_review_not_integrator_approved |
| /v1/orders | ANY | /v1/orders/{order_id}/gst-reconsent | V2-056 | dependency_or_open_question_gated |
| /v1/orders | ANY | /v1/orders/{order_id}/gst-reconsent/accept | V2-056 | dependency_or_open_question_gated |
| /v1/orders | ANY | /v1/orders/{order_id}/gst-reconsent/decline | V2-056 | dependency_or_open_question_gated |
| /v1/orders | GET | /v1/orders/{order_id}/invoice | V2-010 | dependency_or_open_question_gated |
| /v1/orders | ANY | /v1/orders/{order_id}/substitution-proposals | V2-059 | ready_for_review_not_integrator_approved |
| /v1/orders | ANY | /v1/orders/{order_id}/substitution-proposals/{proposal_id}/respond | V2-059 | ready_for_review_not_integrator_approved |
| /v1/orders | GET | /v1/orders/{orderId}/post-delivery-eligibility | V2-038 | dependency_or_open_question_gated |
| /v1/orders | POST | /v1/orders/{orderId}/returns | V2-038 | dependency_or_open_question_gated |
| /v1/orders?active=true | GET | /v1/orders?active=true | V2-010 | dependency_or_open_question_gated |
| /v1/outlet-transfers | ANY | /v1/outlet-transfers | V2-062 | deferred_or_future_scope |
| /v1/outlet-transfers | ANY | /v1/outlet-transfers/{transfer_id}/cancel | V2-062 | deferred_or_future_scope |
| /v1/outlet-transfers | ANY | /v1/outlet-transfers/{transfer_id}/dispatch | V2-062 | deferred_or_future_scope |
| /v1/outlet-transfers | ANY | /v1/outlet-transfers/{transfer_id}/receive | V2-062 | deferred_or_future_scope |
| /v1/outlet-transfers | ANY | /v1/outlet-transfers/{transfer_id}/reconcile | V2-062 | deferred_or_future_scope |
| /v1/outlets | ANY | /v1/outlets | V2-062 | deferred_or_future_scope |
| /v1/outlets | ANY | /v1/outlets/{outlet_id} | V2-062 | deferred_or_future_scope |
| /v1/outlets | ANY | /v1/outlets/{outlet_id}/listings/{listing_id} | V2-062 | deferred_or_future_scope |
| /v1/outlets | ANY | /v1/outlets/{outlet_id}/service-areas | V2-062 | deferred_or_future_scope |
| /v1/outlets | ANY | /v1/outlets/{outlet_id}/service-areas/{service_area_id} | V2-062 | deferred_or_future_scope |
| /v1/outlets | ANY | /v1/outlets/{outlet_id}/set-primary | V2-062 | deferred_or_future_scope |
| /v1/owner | ANY | /v1/owner/cost/alerts | V2-049 | ready_for_immediate_implementation |
| /v1/owner | ANY | /v1/owner/cost/budgets/{budget_policy_id} | V2-049 | ready_for_immediate_implementation |
| /v1/owner | ANY | /v1/owner/cost/notification-settings | V2-049 | ready_for_immediate_implementation |
| /v1/owner | ANY | /v1/owner/cost/otp-fail-closed-opt-in | V2-049 | ready_for_immediate_implementation |
| /v1/owner | ANY | /v1/owner/cost/providers/{provider_key} | V2-049 | ready_for_immediate_implementation |
| /v1/owner | ANY | /v1/owner/cost/summary | V2-049 | ready_for_immediate_implementation |
| /v1/owner | ANY | /v1/owner/cost/test-webhook | V2-049 | ready_for_immediate_implementation |
| /v1/owner | ANY | /v1/owner/erp-connections/{connection_id}/capabilities | V2-033 | reserved_no_implementation_until_future_spec |
| /v1/owner | ANY | /v1/owner/erp-connections/{connection_id}/check | V2-033 | reserved_no_implementation_until_future_spec |
| /v1/owner | ANY | /v1/owner/gst-profile | V2-040 | dependency_or_open_question_gated |
| /v1/owner | ANY | /v1/owner/inventory-insights/exports | V2-047 | ready_but_deferred_scope |
| /v1/owner | ANY | /v1/owner/inventory-insights/exports/{export_id} | V2-047 | ready_but_deferred_scope |
| /v1/owner | ANY | /v1/owner/inventory-insights/exports/{export_id}/download | V2-047 | ready_but_deferred_scope |
| /v1/owner | ANY | /v1/owner/inventory-insights/hints | V2-047 | ready_but_deferred_scope |
| /v1/owner | ANY | /v1/owner/inventory-insights/hints/{hint_id} | V2-047 | ready_but_deferred_scope |
| /v1/owner | ANY | /v1/owner/inventory-insights/hints/{hint_id}/acknowledge | V2-047 | ready_but_deferred_scope |
| /v1/owner | ANY | /v1/owner/inventory-insights/skus/{store_listing_id} | V2-047 | ready_but_deferred_scope |
| /v1/owner | ANY | /v1/owner/inventory-insights/summary | V2-047 | ready_but_deferred_scope |
| /v1/owner | ANY | /v1/owner/restrictions/licences | V2-046 | deferred_or_future_scope |
| /v1/payments | POST | /v1/payments/{payment_intent_id}/client-return | V2-010 | dependency_or_open_question_gated |
| /v1/payments | GET | /v1/payments/{payment_intent_id}/handoff | V2-010 | dependency_or_open_question_gated |
| /v1/picker | GET | /v1/picker/bootstrap | V2-016 | dependency_or_open_question_gated |
| /v1/picker | ANY | /v1/picker/devices/{device_id}/certificates/renew | V2-016 | dependency_or_open_question_gated |
| /v1/picker | POST | /v1/picker/devices/{device_id}/pairing-claims | V2-016 | dependency_or_open_question_gated |
| /v1/picker | ANY | /v1/picker/devices/{device_id}/push-token | V2-016 | dependency_or_open_question_gated |
| /v1/picker | ANY | /v1/picker/handoff-sessions/{handoff_id}/bags/{bag_id}/confirm | V2-063 | deferred_or_future_scope |
| /v1/picker | ANY | /v1/picker/offline-sync | V2-016 | dependency_or_open_question_gated |
| /v1/picker | ANY | /v1/picker/orders | V2-016 | dependency_or_open_question_gated |
| /v1/picker | ANY | /v1/picker/orders/{order_id} | V2-016 | dependency_or_open_question_gated |
| /v1/picker | ANY | /v1/picker/orders/{order_id}/cold-chain/pack-complete | V2-059 | ready_for_review_not_integrator_approved |
| /v1/picker | ANY | /v1/picker/orders/{order_id}/cold-chain/pick | V2-059 | ready_for_review_not_integrator_approved |
| /v1/picker | ANY | /v1/picker/orders/{order_id}/cold-chain/temperature-readings | V2-059 | ready_for_review_not_integrator_approved |
| /v1/picker | ANY | /v1/picker/orders/{order_id}/handoff-challenges | V2-016 | dependency_or_open_question_gated |
| /v1/picker | ANY | /v1/picker/orders/{order_id}/handoff-confirmations | V2-016 | dependency_or_open_question_gated |
| /v1/picker | ANY | /v1/picker/orders/{order_id}/items/{order_item_id}/remove | V2-059 | ready_for_review_not_integrator_approved |
| /v1/picker | ANY | /v1/picker/orders/{order_id}/items/{order_item_id}/substitution-candidates | V2-059 | ready_for_review_not_integrator_approved |
| /v1/picker | ANY | /v1/picker/orders/{order_id}/items/{order_item_id}/substitution-policy | V2-059 | ready_for_review_not_integrator_approved |
| /v1/picker | ANY | /v1/picker/orders/{order_id}/items/{order_item_id}/substitution-proposals | V2-059 | ready_for_review_not_integrator_approved |
| /v1/picker | ANY | /v1/picker/orders/{order_id}/lines/{line_id}/scan-validations | V2-016 | dependency_or_open_question_gated |
| /v1/picker | ANY | /v1/picker/orders/{order_id}/lines/{line_id}/substitution-candidates | V2-016 | dependency_or_open_question_gated |
| /v1/picker | ANY | /v1/picker/orders/{order_id}/lines/{line_id}/substitutions | V2-016 | dependency_or_open_question_gated |
| /v1/picker | POST | /v1/picker/orders/{order_id}/lines/{line_id}/unavailable | V2-016 | dependency_or_open_question_gated |
| /v1/picker | ANY | /v1/picker/orders/{order_id}/lines/{line_id}/weight-captures | V2-016 | dependency_or_open_question_gated |
| /v1/picker | ANY | /v1/picker/orders/{order_id}/pack | V2-016 | dependency_or_open_question_gated |
| /v1/picker | POST | /v1/picker/orders/{order_id}/pick-sessions | V2-016 | dependency_or_open_question_gated |
| /v1/picker | GET | /v1/picker/orders?status=assigned | V2-016 | dependency_or_open_question_gated |
| /v1/picker | ANY | /v1/picker/prep-batches/active | V2-063 | deferred_or_future_scope |
| /v1/picker | ANY | /v1/picker/prep-batches/{batch_id}/claim | V2-063 | deferred_or_future_scope |
| /v1/picker | ANY | /v1/picker/prep-lines/{line_id}/pick | V2-063 | deferred_or_future_scope |
| /v1/picker | ANY | /v1/picker/staged-bags | V2-063 | deferred_or_future_scope |
| /v1/picker | ANY | /v1/picker/staged-bags/{bag_id}/move | V2-063 | deferred_or_future_scope |
| /v1/picker | ANY | /v1/picker/staging-locations/{location_id}/temperature-readings | V2-063 | deferred_or_future_scope |
| /v1/platform | POST | /v1/platform/admin-action-requests | V2-021 | dependency_or_open_question_gated |
| /v1/platform | POST | /v1/platform/admin-action-requests/{request_id}/approve | V2-021 | dependency_or_open_question_gated |
| /v1/platform | POST | /v1/platform/admin-action-requests/{request_id}/execute | V2-021 | dependency_or_open_question_gated |
| /v1/platform | POST | /v1/platform/admin-action-requests/{request_id}/reject | V2-021 | dependency_or_open_question_gated |
| /v1/platform | POST | /v1/platform/admin-requests/{request_id}/approve | V2-026 | ready_for_immediate_implementation |
| /v1/platform | PUT | /v1/platform/config/pricing/{key} | V2-026 | ready_for_immediate_implementation |
| /v1/platform | ANY | /v1/platform/events/consumers | V2-051 | ready_for_immediate_implementation |
| /v1/platform | ANY | /v1/platform/events/dead-letters | V2-051 | ready_for_immediate_implementation |
| /v1/platform | ANY | /v1/platform/events/dead-letters/{id}/acknowledge | V2-051 | ready_for_immediate_implementation |
| /v1/platform | ANY | /v1/platform/events/outbox | V2-051 | ready_for_immediate_implementation |
| /v1/platform | ANY | /v1/platform/events/replay-requests | V2-051 | ready_for_immediate_implementation |
| /v1/platform | ANY | /v1/platform/events/schemas | V2-051 | ready_for_immediate_implementation |
| /v1/platform | ANY | /v1/platform/events/schemas/{event_type}/versions/{schema_version} | V2-051 | ready_for_immediate_implementation |
| /v1/platform | POST | /v1/platform/memberships | V2-021 | dependency_or_open_question_gated |
| /v1/platform | PATCH | /v1/platform/memberships/{membership_id} | V2-021 | dependency_or_open_question_gated |
| /v1/platform | POST | /v1/platform/team/{member_id}/suspend | V2-026 | ready_for_immediate_implementation |
| /v1/pos | ANY | /v1/pos/billing-sessions | V2-008 | reserved_no_implementation_until_future_spec |
| /v1/pos | ANY | /v1/pos/billing-sessions/{session_id} | V2-008 | reserved_no_implementation_until_future_spec |
| /v1/pos | ANY | /v1/pos/billing-sessions/{session_id}/finalize | V2-008 | reserved_no_implementation_until_future_spec |
| /v1/pos | ANY | /v1/pos/billing-sessions/{session_id}/lines | V2-008 | reserved_no_implementation_until_future_spec |
| /v1/pos | ANY | /v1/pos/billing-sessions/{session_id}/lines/{line_no} | V2-008 | reserved_no_implementation_until_future_spec |
| /v1/pos | ANY | /v1/pos/billing-sessions/{session_id}/lines:validate-barcode | V2-008 | reserved_no_implementation_until_future_spec |
| /v1/pos | ANY | /v1/pos/billing-sessions/{session_id}/print-jobs | V2-008 | reserved_no_implementation_until_future_spec |
| /v1/pos | ANY | /v1/pos/billing-sessions/{session_id}/reserve | V2-008 | reserved_no_implementation_until_future_spec |
| /v1/pos | ANY | /v1/pos/billing-sessions/{session_id}/stock-corrections | V2-008 | reserved_no_implementation_until_future_spec |
| /v1/pos | ANY | /v1/pos/offline-replays | V2-008 | reserved_no_implementation_until_future_spec |
| /v1/pos | ANY | /v1/pos/shifts/open | V2-008 | reserved_no_implementation_until_future_spec |
| /v1/pos | ANY | /v1/pos/terminals/{terminal_id}/hardware-status | V2-008 | reserved_no_implementation_until_future_spec |
| /v1/provisioning | GET | /v1/provisioning/runs/{run_id} | V2-021 | dependency_or_open_question_gated |
| /v1/provisioning | POST | /v1/provisioning/runs/{run_id}/cancel | V2-021 | dependency_or_open_question_gated |
| /v1/provisioning | POST | /v1/provisioning/runs/{run_id}/recover-terminal | V2-021 | dependency_or_open_question_gated |
| /v1/provisioning | POST | /v1/provisioning/runs/{run_id}/retry | V2-021 | dependency_or_open_question_gated |
| /v1/provisioning | POST | /v1/provisioning/tenants/{tenant_id}/deprovision-requests | V2-021 | dependency_or_open_question_gated |
| /v1/provisioning | POST | /v1/provisioning/tenants/{tenant_id}/resume | V2-021 | dependency_or_open_question_gated |
| /v1/provisioning | POST | /v1/provisioning/tenants/{tenant_id}/runs | V2-021 | dependency_or_open_question_gated |
| /v1/provisioning | POST | /v1/provisioning/tenants/{tenant_id}/secrets/{purpose}:rotate | V2-021 | dependency_or_open_question_gated |
| /v1/provisioning | POST | /v1/provisioning/tenants/{tenant_id}/suspend | V2-021 | dependency_or_open_question_gated |
| /v1/realtime | GET | /v1/realtime/events | V2-005 | dependency_or_open_question_gated |
| /v1/refund-intents | GET | /v1/refund-intents/{refund_intent_id}/provider-attempts | V2-012 | dependency_or_open_question_gated |
| /v1/restrictions | ANY | /v1/restrictions/categories | V2-046 | deferred_or_future_scope |
| /v1/restrictions | ANY | /v1/restrictions/eligibility | V2-046 | deferred_or_future_scope |
| /v1/returns | GET | /v1/returns/{exceptionId} | V2-038 | dependency_or_open_question_gated |
| /v1/returns | POST | /v1/returns/{exceptionId}/cancel | V2-038 | dependency_or_open_question_gated |
| /v1/returns | POST | /v1/returns/{exceptionId}/evidence | V2-038 | dependency_or_open_question_gated |
| /v1/rider | ANY | /v1/rider/assignments | V2-015 | dependency_or_open_question_gated |
| /v1/rider | POST | /v1/rider/assignments/{assignment_id}/deliver | V2-015 | dependency_or_open_question_gated |
| /v1/rider | ANY | /v1/rider/assignments/{id} | V2-015 | dependency_or_open_question_gated |
| /v1/rider | ANY | /v1/rider/assignments/{id}/accept | V2-015 | dependency_or_open_question_gated |
| /v1/rider | ANY | /v1/rider/assignments/{id}/arrive-customer | V2-015 | dependency_or_open_question_gated |
| /v1/rider | ANY | /v1/rider/assignments/{id}/arrive-store | V2-015 | dependency_or_open_question_gated |
| /v1/rider | ANY | /v1/rider/assignments/{id}/customer-unavailable | V2-015 | dependency_or_open_question_gated |
| /v1/rider | ANY | /v1/rider/assignments/{id}/en-route | V2-015 | dependency_or_open_question_gated |
| /v1/rider | ANY | /v1/rider/assignments/{id}/pickup | V2-015 | dependency_or_open_question_gated |
| /v1/rider | ANY | /v1/rider/assignments/{id}/proof-alternate | V2-015 | dependency_or_open_question_gated |
| /v1/rider | ANY | /v1/rider/assignments/{id}/reject | V2-015 | dependency_or_open_question_gated |
| /v1/rider | ANY | /v1/rider/assignments/{id}/rto-returned | V2-015 | dependency_or_open_question_gated |
| /v1/rider | ANY | /v1/rider/availability | V2-015 | dependency_or_open_question_gated |
| /v1/rider | GET | /v1/rider/bootstrap | V2-015 | dependency_or_open_question_gated |
| /v1/rider | ANY | /v1/rider/devices | V2-015 | dependency_or_open_question_gated |
| /v1/rider | ANY | /v1/rider/handoffs/current | V2-063 | deferred_or_future_scope |
| /v1/rider | ANY | /v1/rider/handoffs/{handoff_id}/accept-bags | V2-063 | deferred_or_future_scope |
| /v1/rider | ANY | /v1/rider/handoffs/{handoff_id}/arrive | V2-063 | deferred_or_future_scope |
| /v1/rider | ANY | /v1/rider/handoffs/{handoff_id}/scan | V2-063 | deferred_or_future_scope |
| /v1/rider | POST | /v1/rider/location/batches | V2-015 | dependency_or_open_question_gated |
| /v1/rider | ANY | /v1/rider/offline-operations | V2-015 | dependency_or_open_question_gated |
| /v1/rider | ANY | /v1/rider/offline-operations/sync | V2-015 | dependency_or_open_question_gated |
| /v1/rider | GET | /v1/rider/orders/{orderId}/failed-delivery-policy | V2-038 | dependency_or_open_question_gated |
| /v1/rider | POST | /v1/rider/orders/{orderId}/failed-delivery | V2-038 | dependency_or_open_question_gated |
| /v1/rider | ANY | /v1/rider/orders/{order_id}/restricted-delivery-check | V2-046 | deferred_or_future_scope |
| /v1/rider | ANY | /v1/rider/orders/{order_id}/restricted-delivery-refusal | V2-046 | deferred_or_future_scope |
| /v1/rider | POST | /v1/rider/return-pickups/{exceptionId}/handoff | V2-038 | dependency_or_open_question_gated |
| /v1/rider | ANY | /v1/rider/tips | V2-058 | deferred_or_future_scope |
| /v1/rider | ANY | /v1/rider/tips/summary?window=7d | V2-058 | deferred_or_future_scope |
| /v1/rider | ANY | /v1/rider/tips/{tip_id} | V2-058 | deferred_or_future_scope |
| /v1/risk | ANY | /v1/risk | V2-043 | ready_for_immediate_implementation |
| /v1/risk | ANY | /v1/risk/evaluations | V2-043 | ready_for_immediate_implementation |
| /v1/risk | ANY | /v1/risk/evaluations/{decision_id} | V2-043 | ready_for_immediate_implementation |
| /v1/support | GET | /v1/support/tickets | V2-010 | dependency_or_open_question_gated |
| /v1/support | POST | /v1/support/tickets | V2-010 | dependency_or_open_question_gated |
| /v1/support | POST | /v1/support/tickets/{ticket_id}/messages | V2-010 | dependency_or_open_question_gated |
| /v1/support | POST | /v1/support/orders/{orderId}/post-delivery-exceptions | V2-038 | dependency_or_open_question_gated |
| /v1/support | POST | /v1/support/post-delivery/exceptions/{id}/link-ticket | V2-038 | dependency_or_open_question_gated |
| /v1/support | POST | /v1/support/post-delivery/exceptions/{id}/message | V2-038 | dependency_or_open_question_gated |
| /v1/system | ANY | /v1/system/cold-chain/evaluate-breach | V2-059 | ready_for_review_not_integrator_approved |
| /v1/system | ANY | /v1/system/delivery/confirm-selection | V2-028 | dependency_or_open_question_gated |
| /v1/system | ANY | /v1/system/delivery/orders/{order_id}/dispatch-ready | V2-028 | dependency_or_open_question_gated |
| /v1/system | ANY | /v1/system/order-adjustments/{adjustment_event_id}/ack | V2-059 | ready_for_review_not_integrator_approved |
| /v1/system | ANY | /v1/system/substitution/proposals/{proposal_id}/timeout | V2-059 | ready_for_review_not_integrator_approved |
| /v1/tenant | POST | /v1/tenant/exports | V2-061 | dependency_or_open_question_gated |
| /v1/tenant | ANY | /v1/tenant/exports/{export_id} | V2-061 | dependency_or_open_question_gated |
| /v1/tenant | ANY | /v1/tenant/exports/{export_id}/approvals | V2-061 | dependency_or_open_question_gated |
| /v1/tenant | ANY | /v1/tenant/exports/{export_id}/cancel | V2-061 | dependency_or_open_question_gated |
| /v1/tenant | POST | /v1/tenant/exports/{export_id}/download-grants | V2-061 | dependency_or_open_question_gated |
| /v1/tenant | GET | /v1/tenant/exports/{export_id}/download/{grant_id} | V2-061 | dependency_or_open_question_gated |
| /v1/tenants | GET | /v1/tenants/{tenant_id}/bootstrap-config | V2-021 | dependency_or_open_question_gated |
| /v1/tenants | ANY | /v1/tenants/{tenant_id}/hardware-profile | V2-006 | dependency_or_open_question_gated |
| /v1/tenants | POST | /v1/tenants/{tenant_id}/memberships | V2-021 | dependency_or_open_question_gated |
| /v1/tenants | PATCH | /v1/tenants/{tenant_id}/memberships/{membership_id} | V2-021 | dependency_or_open_question_gated |
| /v1/tenants | GET | /v1/tenants/{tenant_id}/payment-profiles/razorpay | V2-012 | dependency_or_open_question_gated |
| /v1/tenants | PUT | /v1/tenants/{tenant_id}/payout-config | V2-026 | ready_for_immediate_implementation |
| /v1/users | GUARD | /v1/users/me account-erasure step-up dependency | V2-026 | guard_dependency_for_V2-027_canonical_route |
| /v1/users | DELETE | /v1/users/me | V2-027 | dependency_or_open_question_gated |
| /v1/users | PATCH | /v1/users/me | V2-010 | dependency_or_open_question_gated |
| /v1/users | GET | /v1/users/me/addresses | V2-014 | dependency_or_open_question_gated |
| /v1/users | POST | /v1/users/me/addresses | V2-014 | dependency_or_open_question_gated |
| /v1/users | DELETE | /v1/users/me/addresses | V2-010 | legacy_shape_alias_provenance |
| /v1/users | DELETE | /v1/users/me/addresses/{address_id} | V2-014 | dependency_or_open_question_gated |
| /v1/users | PATCH | /v1/users/me/addresses/{address_id} | V2-014 | dependency_or_open_question_gated |
| /v1/users | POST | /v1/users/me/data-exports/{export_id}/download-session | V2-026 | ready_for_immediate_implementation |
| /v1/users | POST | /v1/users/me/deletion-request | V2-010 | dependency_or_open_question_gated |
| /v1/users | GET | /v1/users/me/export | V2-053 | conditionally_ready_but_gated |
| /v1/users | DELETE | /v1/users/me/payment-methods/{token_id} | V2-026 | ready_for_immediate_implementation |
| /v1/users | POST | /v1/users/me/phone-change/requests | V2-055 | dependency_or_open_question_gated |
| /v1/users | ANY | /v1/users/me/phone-change/requests/current | V2-055 | dependency_or_open_question_gated |
| /v1/users | ANY | /v1/users/me/phone-change/requests/{id}/cancel | V2-055 | dependency_or_open_question_gated |
| /v1/users | ANY | /v1/users/me/phone-change/requests/{id}/verify-new-phone | V2-055 | dependency_or_open_question_gated |
| /v1/users | ANY | /v1/users/me/phone-change/requests/{id}/verify-old-phone | V2-055 | dependency_or_open_question_gated |
| /v1/users | POST | /v1/users/me/phone-change/{request_id}/commit | V2-026 | ready_for_immediate_implementation |
| /v1/users | PATCH | /v1/users/me/preferences | V2-010 | dependency_or_open_question_gated |
| /v1/users | ANY | /v1/users/me/privacy/download-sessions/{download_session_id}/artifact | V2-027 | dependency_or_open_question_gated |
| /v1/users | POST | /v1/users/me/privacy/erasure-requests | V2-027 | dependency_or_open_question_gated |
| /v1/users | ANY | /v1/users/me/privacy/erasure-requests/{request_id} | V2-027 | dependency_or_open_question_gated |
| /v1/users | POST | /v1/users/me/privacy/export-requests | V2-027 | dependency_or_open_question_gated |
| /v1/users | ANY | /v1/users/me/privacy/export-requests/{request_id} | V2-027 | dependency_or_open_question_gated |
| /v1/users | POST | /v1/users/me/privacy/export-requests/{request_id}/download-sessions | V2-027 | dependency_or_open_question_gated |
| /v1/version | ANY | /v1/version | V2-004 | ready_for_immediate_implementation |
| /v1/wallet | ANY | /v1/wallet/credit-grants | V2-044 | deferred_or_future_scope |
| /v1/wallet | ANY | /v1/wallet/holds | V2-044 | deferred_or_future_scope |
| /v1/wallet | ANY | /v1/wallet/holds/{hold_id}/capture | V2-044 | deferred_or_future_scope |
| /v1/wallet | ANY | /v1/wallet/holds/{hold_id}/release | V2-044 | deferred_or_future_scope |
| /v1/wallet | ANY | /v1/wallet/refund-credits | V2-044 | deferred_or_future_scope |
| /v1/webhooks | POST | /v1/webhooks/3pl/{provider} | V2-019 | deferred_or_future_scope |
| /v1/webhooks | ANY | /v1/webhooks/email | V2-020 | deleted_or_merged_tombstone |
| /v1/webhooks | ANY | /v1/webhooks/freshdesk/{connection_id} | V2-042 | dependency_or_open_question_gated |
| /v1/webhooks | ANY | /v1/webhooks/mailgun | V2-020 | deleted_or_merged_tombstone |
| /v1/webhooks | ANY | /v1/webhooks/notifications/fcm | V2-011 | legacy_shape_alias_provenance |
| /v1/webhooks | POST | /v1/webhooks/notifications/mailgun | V2-020 | deleted_or_merged_tombstone |
| /v1/webhooks | ANY | /v1/webhooks/notifications/msg91 | V2-011 | legacy_shape_alias_provenance |
| /v1/webhooks | ANY | /v1/webhooks/notifications/twilio | V2-011 | legacy_shape_alias_provenance |
| /v1/webhooks | ANY | /v1/webhooks/notifications/{provider} | V2-011 | legacy_shape_alias_provenance |
| /v1/webhooks | POST | /v1/webhooks/expo-push/receipts | V2-011 | dependency_or_open_question_gated |
| /v1/webhooks | POST | /v1/webhooks/mailgun/events | V2-011 | dependency_or_open_question_gated |
| /v1/webhooks | POST | /v1/webhooks/msg91/notifications | V2-011 | dependency_or_open_question_gated |
| /v1/webhooks | POST | /v1/webhooks/twilio/whatsapp | V2-011 | dependency_or_open_question_gated |
| /v1/webhooks | POST | /v1/webhooks/razorpay | V2-012 | dependency_or_open_question_gated |
| /v1/webhooks | ANY | /v1/webhooks/{provider}/{event_family} | V2-050 | policy_provenance_only |

## Namespace Rules

- `/v1/operator/*` is the tenant/operator operations namespace.
- `/v1/admin/*` is the platform/admin governance namespace.
- `/v1/users/me/*` is the current customer self-service namespace.
- New unversioned routes are forbidden except existing signed/public exceptions explicitly registered here: `/s/{signedCampaignCode}` and V2-031 disabled non-production `/ondc/sandbox/*`.
- `/s/{signedCampaignCode}` is a V2-064 public signed campaign landing route, not a general API namespace; it remains default-off/gated until the V2-064 route, app-link, attribution, privacy, and abuse gates close.
- `/ondc/sandbox/*` is the V2-031 disabled sandbox protocol family. Only the exact `POST /ondc/sandbox/...` rows above are active; `/ondc/staging/*`, `/ondc/preprod/*`, `/ondc/production/*`, and `/ondc/live/*` are not registered active routes.
- Historical `/v1/op/*` shorthand rows may remain as extracted mentions, but new routes must not use `/v1/op/*`; use `/v1/operator/*`.
- Query-string entries are extracted route mentions only. Canonical namespace enforcement is based on the path before `?` unless V2-050 explicitly registers a query variant.
- Rows marked `deleted_or_merged_tombstone`, `legacy_shape_alias_provenance`, or `policy_provenance_only` are registry history or policy metadata only and must not be treated as implementable routes.
- Exact-path `ANY` rows that remain in the Route Mentions table are legacy source-spec mentions where the owning spec did not declare an HTTP method; they reserve only that exact path. They do not reserve subpaths, and any concrete method row for the same path supersedes an `ANY` mention.

### Namespace Reservation Provenance

These broad namespace reservations are provenance only, not active route ownership rows. Concrete Method+Path rows in the Route Mentions table above own implementable routes.

- `/v1/*` - V2-004 (`ready_for_immediate_implementation`); V2-052 (`dependency_or_open_question_gated`)
- `/v1/_meta/*` - V2-050 (`ready_for_immediate_implementation`)
- `/v1/admin` - V2-042 (`dependency_or_open_question_gated`)
- `/v1/admin/byo-erp/*` - V2-032 (`phase1_default_off_implementation`)
- `/v1/admin/erp-sync/*` - V2-036 (`phase1_default_off_implementation`)
- `/v1/admin/mailgun/*` - V2-020 (`deleted_or_merged_tombstone`)
- `/v1/admin/ondc/catalog/publications`, `/v1/admin/ondc/keys/*`, `/v1/admin/ondc/kill-switch`, `/v1/admin/ondc/messages*`, `/v1/admin/ondc/orders*`, `/v1/admin/ondc/settlements*`, and `/v1/admin/ondc/tenants*` - V2-031 production-oriented provenance only; active V2-031 ownership is the disabled `/ondc/sandbox/*` route family plus sandbox admin rows.
- `/v1/auth/*` - V2-004 (`ready_for_immediate_implementation`); V2-026 (`ready_for_immediate_implementation`)
- `/v1/customer/*` - V2-004 (`ready_for_immediate_implementation`); V2-050 (`ready_for_immediate_implementation`)
- `/v1/customer` - V2-042 (`dependency_or_open_question_gated`)
- `/v1/email/*` - V2-020 (`deleted_or_merged_tombstone`)
- `/v1/mailgun/*` - V2-020 (`deleted_or_merged_tombstone`)
- `/v1/mobile/customer/*` - V2-050 (`ready_for_immediate_implementation`)
- `/v1/mobile/picker/*` - V2-050 (`ready_for_immediate_implementation`)
- `/v1/mobile/rider/*` - V2-050 (`ready_for_immediate_implementation`)
- `/v1/op/*` - V2-004 (`ready_for_immediate_implementation`); V2-013 (`dependency_or_open_question_gated`); V2-050 (`ready_for_immediate_implementation`)
- `/v1/operator` - V2-042 (`dependency_or_open_question_gated`)
- `/v1/operator/erp-sync/*` - V2-036 (`phase1_default_off_implementation`)
- `/v1/operator/erp-sync/reconciliation/*` - V2-036 (`phase1_default_off_implementation`)
- `/v1/operator/returns*` and `/v1/operator/rto*` - V2-013 (`dependency_or_open_question_gated`) legacy provenance only; V2-038 owns active post-delivery exception, returns, failed-delivery, and RTO review routes under `/v1/operator/post-delivery/exceptions*`.
- `/v1/owner/*` - V2-050 (`ready_for_immediate_implementation`)
- `/v1/platform/*` - V2-004 (`ready_for_immediate_implementation`); V2-050 (`ready_for_immediate_implementation`)
- `/v1/provisioning/*` - V2-021 (`dependency_or_open_question_gated`)
- `/v1/public/*` - V2-004 (`ready_for_immediate_implementation`)
- `/v1/system/*` - V2-004 (`ready_for_immediate_implementation`)
- `/v1/tenants/*/memberships` - V2-021 (`dependency_or_open_question_gated`)
- `/v1/users/me/addresses*` - V2-014 (`dependency_or_open_question_gated`)
- `/v1/web/{surface}/*` - V2-050 (`ready_for_immediate_implementation`)
- `/v1/webhooks` - V2-042 (`dependency_or_open_question_gated`)
- `/v1/webhooks/{provider}/*` - V2-004 (`ready_for_immediate_implementation`); V2-050 policy/provenance only. Concrete provider specs own implementable webhook routes; V2-050 must not register an active wildcard route row.

### Demoted Exact-Path Provenance

These exact-path legacy `ANY` mentions are provenance only, not active route ownership rows. Concrete Method+Path rows in the Route Mentions table above own implementation.

- `ANY /v1/rider/assignments/{id}/deliver` - V2-015 legacy method-unspecified mention; active owner is `POST /v1/rider/assignments/{assignment_id}/deliver`.
- `ANY /v1/webhooks/3pl/{provider_code}` - V2-019 legacy method-unspecified mention; active owner is `POST /v1/webhooks/3pl/{provider}`.
- `POST /v1/customer/checkout/intents/{id}/confirm` - V2-003 legacy parameter-name alias; active owner is `POST /v1/customer/checkout/intents/{checkout_intent_id}/confirm`.
- `GET /v1/customer/orders/{id}` - V2-003 legacy parameter-name alias; active owner is `GET /v1/customer/orders/{order_id}`.
- `GET /v1/magic-list/jobs/{id}` - V2-022 legacy parameter-name alias; active owner is `GET /v1/magic-list/jobs/{job_id}`.
- `GET /v1/operator/orders/{id}/saga` - V2-003 legacy parameter-name alias; active owner is `GET /v1/operator/orders/{order_id}/saga`.
- `ANY /v1/location/geocode`, `ANY /v1/location/reverse-geocode`, and `ANY /v1/location/eta` - V2-014 legacy method-unspecified aliases; active owners are the concrete V2-014 `POST /v1/location/geocode/forward`, `POST /v1/location/geocode/reverse`, and `POST /v1/location/serviceability/check` rows.
- `ANY /v1/admin/location/providers/status` - V2-014 legacy provider status mention; current active OSRM graph actions are the concrete promote and rollback rows.
- `ANY /v1/operator/service-areas/{zone_id}`, `/archive`, and `/versions` - V2-014 legacy service-area aliases; active owners are the concrete V2-014 service-area list/create and version action rows.
- `DELETE /v1/users/me/addresses` - V2-010 legacy address collection mention; active address ownership is V2-014 `GET`/`POST /v1/users/me/addresses` and `PATCH`/`DELETE /v1/users/me/addresses/{address_id}`.
- `ANY /v1/webhooks/notifications/{provider}` and provider-specific `/v1/webhooks/notifications/*` rows - V2-011 old draft notification webhook aliases; active owners are the concrete `POST /v1/webhooks/msg91/notifications`, `POST /v1/webhooks/twilio/whatsapp`, `POST /v1/webhooks/mailgun/events`, and `POST /v1/webhooks/expo-push/receipts` rows.
- `POST /v1/auth/refresh` - V2-026 pre-ADR-099 local refresh mention; superseded by Kratos session continuation and refresh/session rotation. It is deferred provenance only, not an active Zapna-owned route contract.
- `POST /v1/admin/account-merge/{case_id}/commit` - V2-026 pre-registry account-merge mention. It is deferred future provenance only until an accepted account-merge spec or ADR supplies ownership, capability, target hashing, route metadata, shared guard tests, denial coverage, audit coverage, and route-diff gates.
