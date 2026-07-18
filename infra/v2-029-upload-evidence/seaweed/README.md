# SeaweedFS deployment secret contract

The deployment owns two independent persistent authorities outside the
checkout: `upload_s3_credentials` and `openbao_transit_token`. SeaweedFS reads
those files through `render-seaweed-config.sh`, validates their bounded grammar,
and renders the combined `s3.json` only under the container's
`/run/seaweed-config` tmpfs. The combined file is never a Compose secret,
deployment file, evidence artifact, or command output.

The static runtime identity grants only `Read` and `Write` for
`zapna-private-uploads/raw/*` and `zapna-private-uploads/variants/*`. It has no
Admin, IAM, bucket, tagging, or cross-prefix action. The OpenBao provider is
fixed to verified private TLS and the named transit mount/key.

Caddy rejects the S3 bucket-key request header before proxying. SeaweedFS 4.29
does not rely on the parsed-but-unused OpenBao cache configuration fields, so
the configuration does not make a false cache-control claim. The standard-S3
bootstrap applies a private ACL, enables versioning, aborts incomplete uploads
after one day, and expires noncurrent raw/variant versions after 30 days. The
bootstrap endpoint is TLS-only on the isolated `storage-bootstrap` network and
is removed before production SeaweedFS/Caddy starts.
