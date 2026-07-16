# SeaweedFS POST-policy authorization patch

This directory is the complete Zapna-owned build surface for the local
`zapna/seaweedfs:4.29-postpolicy-auth-v1` image. It downloads the exact
Apache-2.0 SeaweedFS 4.29 commit, checks the archive and patch hashes, verifies
upstream `go.sum` module content, runs focused upstream-package tests, builds a
static `weed` binary, and replaces only that binary in the accepted 4.29
runtime image.

Compose passes `SOURCE_DATE_EPOCH=1779774085`, the exact UTC commit timestamp
of `1355c7a102194d6c461baf090eff50367b575afb`, and disables BuildKit's default
provenance attestation for this local single-node image. Together with the
Dockerfile's pinned inputs, `-trimpath`, disabled VCS stamping, and empty Go
build ID, this makes the binary content reproducible. Docker Compose 5.1 may
still emit a new manifest-list identity for cached builds because of exporter
attestation metadata. The capability gate therefore records both image IDs but
binds authority to exact source/patch/base labels and equality of the rebuilt
and running `/usr/bin/weed` SHA-256 values.

The patch passes the POST handler's already expanded, normalized object key to
both SigV4 and SigV2 authentication. A valid signature is checked before the
existing identity is authorized to `Write` that exact object. The application
adapter remains provider-neutral and the runtime identity remains limited to
the `raw/*` and `variants/*` prefixes.

The patch also routes POST-policy object writes through the same versioning
state boundary as PUT. It reuses SeaweedFS's existing enabled, suspended, and
never-configured write paths and derives lifecycle TTL from the uploaded file
size rather than the enclosing multipart body. This preserves immutable
version IDs and historical bytes for browser uploads without duplicating the
provider's version-layout, encryption, checksum, or response-header logic.
The source-build gate executes exact upstream tests for enabled dispatch,
never-configured canonical overwrite, and suspended null-version replacement,
in addition to the POST-policy authorization and upstream PUT/POST regression
tests. Source-pattern matching is retained only as a provenance guardrail.

Remove this patch only after a released SeaweedFS revision both includes an
equivalent key-aware SigV4 and SigV2 POST-policy authorization path, routes
POST-policy writes through its versioning state machine, and passes the focused
tests in `postpolicy-prefix-auth.patch` plus V2-029's full live capability gate
without widening the runtime identity. Rebase it only by
updating the source commit/tag/archive hash, rebuilding the focused patch
against that source, reviewing the complete upstream diff from 4.29, updating
the pinned builder/runtime manifests and file hashes, and rerunning the same
live gate. A failed patch application, changed archive, changed build input, or
mismatched local/running image ID blocks startup.
