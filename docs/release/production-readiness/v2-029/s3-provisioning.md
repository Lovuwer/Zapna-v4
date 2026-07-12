# V2-029 Production S3 Provisioning Contract

Production uses the existing V2-029 `UploadStorage` boundary and AWS workload identity. Static credentials and custom endpoints are forbidden.

## Required controls

- A dedicated private, versioned bucket in the approved region.
- All four S3 Block Public Access settings enabled and Object Ownership set to bucket-owner-enforced.
- Default SSE-KMS with an approved customer-managed key. Bucket and key policies grant only the upload workload identity and named security/backup administration paths.
- Least privilege for pending create/sign/inspect/abandon, finalized read/delete, processed variant write, and required version operations. No wildcard bucket, account, principal, or KMS authority.
- CORS permits only the approved operator origin, POST, the exact signed form headers, and no credentials or broad origins.
- Processed public variants use CloudFront Origin Access Control. Raw/finalized objects are never public and never addressed through a public bucket URL.
- Lifecycle rules retain recoverable versions for the approved retention window and remove abandoned pending objects/orphaned variants through the audited cleanup workflow.

## Storage-reference keyring

Secret Manager delivers one primary key ID/material pair and zero or more decrypt-only pairs at runtime. Configuration files and deployment artifacts contain references, never key material. Startup rejects empty, duplicate, or reused IDs/material. Inventory counts are attributed only after every live envelope authenticates against its exact tenant/store/outlet/upload/kind/phase context. Removing a decrypt-only key is blocked until the verified live-envelope count reaches zero by natural deletion/retention. Unknown or corrupt envelopes fail closed.

V2-029 does not provide online rewrap or early retirement. A requirement to retire before the natural count reaches zero blocks production readiness and requires accepted future scope.

## Sanitized evidence schema

The production evidence record contains environment identifier, AWS account alias, region, bucket policy revision hash, KMS policy revision hash, workload role name, boolean control results, lifecycle rule names, rotation owner, observation timestamps, verified envelope counts by key role, command/exit metadata, and scrub result. It excludes bucket names, ARNs, object keys, URLs, signed fields, credential material, key IDs/material, policies, upload identifiers, filenames, and checksums.

Rollback removes new create/finalize authority through upload guards first, preserves objects and versions, restores the last approved bucket/key policy revision, and validates authenticated envelope inventory before traffic resumes.
