# Auth Step-Up Hardening Runbook

### OTP provider outage

Owner team: Security/SRE.
Dashboard: infra/observability/auth-step-up-dashboard.grafana.json.
Alerts: AuthProviderUnavailableRateP1 and AuthOTPRateLimitSpikeP2.
First checks: confirm proof send outcomes, provider latency, rate-limit denials, audit writes, and client-visible problem codes.
Rollback: disable affected entry points or registry rows; never enable a bypass flag.
Evidence: preserve traces, metrics, audit rows, alert state, and staging drill artifacts.
Privacy: do not collect raw OTPs, bearer tokens, phone numbers, full IPs, provider payloads, private keys, or full addresses.

### Number-intelligence outage

Owner team: Security/SRE.
Dashboard: infra/observability/auth-step-up-dashboard.grafana.json.
Alerts: AuthNumberIntelligenceCircuitOpenP1.
First checks: confirm provider_unknown risk state, fail-closed decisions, manual monitoring volume, audit writes, and client-visible problem codes.
Rollback: disable affected entry points or registry rows; never enable a bypass flag.
Evidence: preserve traces, metrics, audit rows, alert state, and staging drill artifacts.
Privacy: do not collect raw OTPs, bearer tokens, phone numbers, full IPs, provider payloads, private keys, or full addresses.

### Kratos outage

Owner team: Security/SRE.
Dashboard: infra/observability/auth-step-up-dashboard.grafana.json.
Alerts: AuthKratosUnavailableRatioP1.
First checks: confirm identity-adapter context denials, session evidence failures, proof verification failures, audit writes, and client-visible problem codes.
Rollback: disable affected entry points or registry rows; never enable a bypass flag.
Evidence: preserve traces, metrics, audit rows, alert state, and staging drill artifacts.
Privacy: do not collect raw OTPs, bearer tokens, phone numbers, full IPs, provider payloads, private keys, or full addresses.

### Assurance downgrade

Owner team: Security/SRE.
Dashboard: infra/observability/auth-step-up-dashboard.grafana.json.
Alerts: AuthKratosUnavailableRatioP1.
First checks: confirm assurance_downgraded reason codes, proof-policy decisions, session evidence, audit writes, and client-visible problem codes.
Rollback: disable affected entry points or registry rows; never enable a bypass flag.
Evidence: preserve traces, metrics, audit rows, alert state, and staging drill artifacts.
Privacy: do not collect raw OTPs, bearer tokens, phone numbers, full IPs, provider payloads, private keys, or full addresses.

### Ambiguous mapping

Owner team: Security/SRE.
Dashboard: infra/observability/auth-step-up-dashboard.grafana.json.
Alerts: AuthIdentityAmbiguousP0.
First checks: confirm identity_ambiguous reason codes, target hashes, capability scope, audit writes, and client-visible problem codes.
Rollback: disable affected entry points or registry rows; never enable a bypass flag.
Evidence: preserve traces, metrics, audit rows, alert state, and staging drill artifacts.
Privacy: do not collect raw OTPs, bearer tokens, phone numbers, full IPs, provider payloads, private keys, or full addresses.

### Registry drift

Owner team: Security/SRE.
Dashboard: infra/observability/auth-step-up-dashboard.grafana.json.
Alerts: AuthUnregisteredRouteConsumeSuccessP0.
First checks: confirm route drift gate status, protected-route registry rows, token consume outcomes, audit writes, and release window.
Rollback: disable affected entry points or registry rows; never enable a bypass flag.
Evidence: preserve traces, metrics, audit rows, alert state, and staging drill artifacts.
Privacy: do not collect raw OTPs, bearer tokens, phone numbers, full IPs, provider payloads, private keys, or full addresses.

### Audit writer outage

Owner team: Security/SRE.
Dashboard: infra/observability/auth-step-up-dashboard.grafana.json.
Alerts: AuthAuditWriteFailureP0.
First checks: confirm audit write failure counts, database health, queue health, fail-closed user impact, and client-visible problem codes.
Rollback: disable affected entry points or registry rows; never enable a bypass flag.
Evidence: preserve traces, metrics, alert state, failed audit write records, and staging drill artifacts.
Privacy: do not collect raw OTPs, bearer tokens, phone numbers, full IPs, provider payloads, private keys, or full addresses.

### Phone-risk false positive

Owner team: Security/SRE.
Dashboard: infra/observability/auth-step-up-dashboard.grafana.json.
Alerts: AuthNumberIntelligenceCircuitOpenP1.
First checks: confirm bounded risk states, support review queue, denial reason distribution, audit writes, and client-visible problem codes.
Rollback: disable affected entry points or registry rows; never enable a bypass flag.
Evidence: preserve traces, metrics, audit rows, support-safe case references, and staging drill artifacts.
Privacy: do not collect raw OTPs, bearer tokens, phone numbers, full IPs, provider payloads, private keys, or full addresses.

### Support recovery rollback

Owner team: Security/SRE.
Dashboard: infra/observability/auth-step-up-dashboard.grafana.json.
Alerts: AuthSupportRecoveryWithoutTwoPersonP0.
First checks: confirm support recovery status, two-person approval evidence, rollback audit rows, support dashboard visibility, and client-visible problem codes.
Rollback: disable affected entry points or registry rows; never enable a bypass flag.
Evidence: preserve traces, metrics, audit rows, support-safe case references, and staging drill artifacts.
Privacy: do not collect raw OTPs, bearer tokens, phone numbers, full IPs, provider payloads, private keys, or full addresses.

### Two-person approval expiry

Owner team: Security/SRE.
Dashboard: infra/observability/auth-step-up-dashboard.grafana.json.
Alerts: AuthSupportRecoveryWithoutTwoPersonP0.
First checks: confirm approval age, second-approver status, expiry job health, audit writes, and client-visible problem codes.
Rollback: disable affected entry points or registry rows; never enable a bypass flag.
Evidence: preserve traces, metrics, audit rows, expiry job records, and staging drill artifacts.
Privacy: do not collect raw OTPs, bearer tokens, phone numbers, full IPs, provider payloads, private keys, or full addresses.

### Emergency action disable

Owner team: Security/SRE.
Dashboard: infra/observability/auth-step-up-dashboard.grafana.json.
Alerts: AuthAuditWriteFailureP0, AuthIdentityAmbiguousP0, AuthUnregisteredRouteConsumeSuccessP0, and AuthSupportRecoveryWithoutTwoPersonP0.
First checks: confirm disabled registry row behavior, no downstream mutation, audit writes, support dashboard visibility, and same-gate re-enable status.
Rollback: disable affected entry points or registry rows; never enable a bypass flag.
Evidence: preserve traces, metrics, audit rows, disabled-action drill rows, and staging drill artifacts.
Privacy: do not collect raw OTPs, bearer tokens, phone numbers, full IPs, provider payloads, private keys, or full addresses.
