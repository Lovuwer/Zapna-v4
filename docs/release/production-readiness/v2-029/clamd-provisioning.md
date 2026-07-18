# V2-029 Private clamd Provisioning Contract

The scanner is private, digest-pinned, network-isolated, and operated by Security/SRE. Container and host clocks use UTC synchronization.

## Effective configuration

| Setting | Required value |
|---|---:|
| `StreamMaxLength` | at least `15728640` bytes |
| `MaxScanSize` | `160M` |
| `MaxFileSize` | `40M` |
| `MaxRecursion` | `8` |
| `MaxFiles` | `5000` |
| `AlertExceedsMax` | `yes` |
| CPU request / limit | `500m` / `2` |
| Memory request / limit | `2Gi` / `4Gi` |

Health checks use bounded `zPING`. Version/freshness uses bounded `zVERSION` parsing and records only observation timestamp, signature timestamp, age, and fresh/stale outcome. Raw replies, engine/database strings, threat names, payloads, and unrelated configuration are forbidden in telemetry and evidence.

Signature maximum age is 24 hours with five minutes future-skew tolerance. Cache expiry is `min(observed_at + 5 minutes, signature_timestamp + 24 hours)`. A backward deployment-clock jump forces refresh. Crossing the 24-hour boundary invalidates a cached value even when network TTL remains.

## Required verification

- Mechanical comparison of sanitized effective `clamconf` lines and deployment resources to the table above.
- Fresh, stale, malformed, excessively-future, cache-boundary, backward-clock, and outage tests.
- Clean synthetic, EICAR, archive/ratio/entry/aggregate limit, and partial-scan tests. Limit results remain failed-validation and non-ready.
- Health probe, update schedule, named signature-update owner, 24-hour SLO, image-license approval, and security approval.

Any missing, lower, disabled, unparseable, stale, or unreachable value blocks readiness. Recovery follows `ops/runbooks/v2-029-upload-incident.md` and resumes only with fresh bounded evidence and idempotent worker retry.
