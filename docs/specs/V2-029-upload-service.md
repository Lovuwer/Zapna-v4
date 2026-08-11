spec_id: V2-029
title: Phase 1 Workbook And Product Image Upload
status: Active bounded-pilot contract
production_readiness: Not self-approved; requires real-upload evidence
updated_for: single-supermarket pilot
updated_at: 2026-08-10

# V2-029: Phase 1 Workbook And Product Image Upload

## Scope

Accept private `stock_sheet`, `fresh_produce_sheet`, and `product_image`
uploads for the pilot store. The service issues bounded upload intent, verifies
metadata and size, finalizes once, scans the object, strips image metadata,
creates safe variants where already implemented, and exposes only opaque
references to downstream import/image services.

Existing virus/malware scanning, file-signature validation, decompression
limits, formula/macro safeguards, EXIF stripping, private storage, and
idempotent finalization stay in place. They are already useful protections; the
pilot must not spend time generalizing or replacing them.

## Simplifications

One supported storage deployment is enough. Phase 1 does not require
provider-neutral certification, storage migration, multi-region replication,
SeaweedFS, mTLS between storage tiers, customer-facing upload products,
delivery-proof media, or arbitrary attachment kinds. Existing abstraction code
may remain but is frozen.

Raw uploads, signed URLs, credentials, workbook contents, images, and provider
payloads are not checked into evidence or routine logs. Downstream use requires
a successful ready/scan state.

## Acceptance

Focused tests cover type/size/signature rejection, unsafe archive/workbook
rejection, scanner failure/quarantine, EXIF removal, tenant isolation,
idempotent finalize, and private access. The golden journey uses a real
sanitized workbook and at least one real product image.
