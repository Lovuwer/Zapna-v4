# V2-029 Capability Provisioning

Deployment identities arrive through the approved secure operator channel. Evidence uses role names and aggregate results, never personal identifiers, tokens, secrets, or caller-selected scope.

## Least-privilege matrix

| Identity | Required authority |
|---|---|
| owner/operator | create, metadata, cancel; finalize request only |
| server finalizer | narrow finalize execution authority; cannot create support scope |
| upload worker | platform discovery/observation plus tenant-derived claim/process authority |
| one-time variant activation | `upload.variant_origin.activate` for one fixed tenant/store/outlet only; never grant to core or the long-running upload worker |
| support/security | exact active case-bound metadata read with canonical support-case header |
| security/admin break-glass | `upload.quarantine_resolve` only through approved step-up/audit path |
| V2-033 consumer | stock-sheet readiness read only |
| V2-025/V2-024 consumer | product-image readiness read only where owned |

The canonical action `v2_029_upload_support_case_bind` begins disabled/shadow and may move to enabled/enforce only through the V2-026 registry workflow after proof. Its exact operation identity is `CLI upload-access-provision bind`, proof policy is staff strong plus two person, target binding is resource, and registry audit event remains `auth.step_up.consumed`.

Bind/revoke must call the existing `PostgresV2029UploadSupportCaseStore` transaction authority. The CLI cannot grant capability, create a case, accept binder/scope from the caller, duplicate target hashing, consume approval outside the V2-026 primitive, or expose HTTP. Bind and revoke use separate subcommands and approvals.

Before variant-origin enablement, stop image workers and keep the public-variant guard, readiness listener, and cache origin disabled. Mount a one-time, single-line authorization file binding `service:v2-029-upload-variant-activation`, `upload.variant_origin.activate`, the credential SHA-256, the exact tenant/store/outlet scope, a revocation ID, and `image_workers_stopped=true`. Mount the raw credential and the credential-bearing database URL as separate single-line files, then set only their absolute paths in `ZAPNA_UPLOAD_VARIANT_ACTIVATION_TOKEN_FILE` and `ZAPNA_UPLOAD_VARIANT_ACTIVATION_DATABASE_URL_FILE`. Mount the production keyring JSON with exact `"schema_version":"v2-029.storage-reference-keyring.v1"` and `"synthetic":false` fields; a missing marker or `"synthetic":true` release-candidate keyring is denied. Set only its absolute path in `ZAPNA_UPLOAD_STORAGE_REFERENCE_KEYRING_FILE`. Bind the non-secret deployment scope through `ZAPNA_UPLOAD_VARIANT_ACTIVATION_TENANT_ID`, `ZAPNA_UPLOAD_VARIANT_ACTIVATION_STORE_ID`, and `ZAPNA_UPLOAD_VARIANT_ACTIVATION_OUTLET_ID`; reuse `ZAPNA_CORE_UPLOAD_S3_*` provider configuration and `AWS_SHARED_CREDENTIALS_FILE`. Run `go run ./cmd/upload-variant-activate --authorization-file <absolute-mounted-authorization> --report <evidence-path>` until the report records `remaining=0` and `complete=true`. Do not pass secret values as arguments or place them in logs or reports. A provider mismatch, partial row, guard change, or nonzero remaining count is a failed activation and must leave origin enablement closed.

After the zero-null result, remove the authorization, token, database URL, and keyring mounts, revoke the deployment identity, and prove that a subsequent invocation is denied before re-enabling guarded runtime components. The command is idempotent for committed rows; its static credential is intentionally not described as replay-proof. Reports contain only aggregate counts and domain-separated SHA-256 row identities.

Sanitized evidence records environment, deployment role, action registry version/mode, bounded decision/result, aggregate grant/guard counts, transaction/audit success, command/exit metadata, and scrub result.
