# V2-029 Capability Provisioning

Deployment identities arrive through the approved secure operator channel. Evidence uses role names and aggregate results, never personal identifiers, tokens, secrets, or caller-selected scope.

## Least-privilege matrix

| Identity | Required authority |
|---|---|
| owner/operator | create, metadata, cancel; finalize request only |
| server finalizer | narrow finalize execution authority; cannot create support scope |
| upload worker | platform discovery/observation plus tenant-derived claim/process authority |
| support/security | exact active case-bound metadata read with canonical support-case header |
| security/admin break-glass | `upload.quarantine_resolve` only through approved step-up/audit path |
| V2-033 consumer | stock-sheet readiness read only |
| V2-025/V2-024 consumer | product-image readiness read only where owned |

The canonical action `v2_029_upload_support_case_bind` begins disabled/shadow and may move to enabled/enforce only through the V2-026 registry workflow after proof. Its exact operation identity is `CLI upload-access-provision bind`, proof policy is staff strong plus two person, target binding is resource, and registry audit event remains `auth.step_up.consumed`.

Bind/revoke must call the existing `PostgresV2029UploadSupportCaseStore` transaction authority. The CLI cannot grant capability, create a case, accept binder/scope from the caller, duplicate target hashing, consume approval outside the V2-026 primitive, or expose HTTP. Bind and revoke use separate subcommands and approvals.

Sanitized evidence records environment, deployment role, action registry version/mode, bounded decision/result, aggregate grant/guard counts, transaction/audit success, command/exit metadata, and scrub result.
