# EAS Mobile Release Baseline

Generated on 2026-06-13.

Baseline caveat: this file defines required mobile release gates and responsible specs only. It does not prove that EAS profiles exist, runtime compatibility has been validated, store account approvals are complete, or release-manifest evidence has been attached. Those proof artifacts remain required before store submission or EAS Update rollout.

| Spec | Mobile release responsibility |
| --- | --- |
| V2-001 | Workspace, EAS profiles, release manifests, runtime/version gate, mobile release evidence baseline |
| V2-010 | Customer Expo app routes, permissions, storage, API compatibility, internal/closed testing until OQ-010 resolved |
| V2-015 | Rider Expo app location/background/battery/OTP release gates and permission rationale |
| V2-016 | Picker Expo app device pairing, scanner boundary, offline queue, handoff release gates |
| V2-050 | Version policy endpoint, runtime/channel compatibility, force-upgrade fallback |
| V2-023 | Launch readiness gates for app-store/account ownership, smoke, staged rollout, rollback, and support staffing |

## Required Gates

- `development`, `preview`, and `production` EAS profiles exist for each mobile app.
- Runtime version compatibility is validated before EAS Update rollout.
- Store submission remains blocked until Apple Developer and Google Play ownership/approval are resolved.
- Permission rationales, privacy disclosures, staged rollout, rollback, and device-lab smoke evidence attach to the release manifest.

## Evidence Status

- EAS profile existence and runtime compatibility validation evidence are required release-manifest attachments; this baseline does not attach that proof.
- Permission rationale, privacy disclosure, staged rollout, rollback, and device-lab smoke artifacts are required release-manifest attachments; this baseline does not attach that proof.
- Store submission remains blocked until Apple Developer and Google Play ownership/approval evidence is attached.
