# V2-029 Guard Provisioning

Provision exactly six tenant/store/outlet-scoped rows through the existing transactional guard store. Missing rows use compiled defaults; duplicate, malformed, unreadable, or scan-disabled state fails closed.

| Guard | Initial production value | Authority |
|---|---:|---|
| `uploads.stock_sheet.enabled` | `false` | owner/operator controlled activation |
| `uploads.fresh_produce_sheet.enabled` | `false` | owner/operator controlled activation |
| `uploads.product_image.enabled` | `false` | owner/operator controlled activation |
| `uploads.scan.enforce` | `true` | mandatory; cannot be disabled |
| `uploads.product_image.public_variants.enabled` | `false` | Security-approved image recovery |
| `uploads.emergency_pause` | `false` | SRE/Security break-glass |

Provisioning derives tenant/store/outlet from the authenticated deployment scope; callers cannot inject scope or updater identity. Evidence contains only deployment identity role, environment, aggregate row count, exact guard names/booleans, transaction time, audit reference, command/exit metadata, and scrub result.

Emergency rollback sets all three create guards false, scan enforcement true, public variants false unless Security explicitly preserves already-safe recovery, and emergency pause true in one controlled change. Rows, audit, idempotency, quarantine, and ready metadata are preserved. V2-048 is not a dependency.
