# V2-029 S3 Provisioning Contract

The canonical provider-neutral single-node runbook is
[`self-hosted-s3-provisioning.md`](self-hosted-s3-provisioning.md).

Production uses a private, versioned HTTPS S3-compatible endpoint with tested
path-style addressing, SSE-KMS backed by OpenBao transit, least-privilege S3
service identities, mounted Docker secrets, lifecycle cleanup, rotation,
monitoring, independent backup, and clean-stack restore. Provider and KMS
failure must fail closed. Public processed variants are owned by Plan 12's
authenticated cache boundary; raw uploads and finalized stock sheets are never
public.
