# V2-052 V2-029 WORM Object Lock Disabled Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Keep WORM, Object Lock, KMS, object legal-hold release, sealed downloads, and recovery claims disabled until V2-029 and GATE-052-004 evidence exist.
**Architecture:** Can-do-now work may record sealed evidence metadata shapes, but cannot claim object immutability or enforce object retention.
**Tech Stack:** V2-029 object storage primitives, KMS, object metadata, V2-052 sealed evidence metadata.

---

## Status

`DISABLED`

## Blockers

- V2-029 upload/object storage implementation and review must exist.
- GATE-052-004 must approve object storage region, KMS key ownership, Object Lock mode, IAM separation, backup retention, recovery runbook, and legal-hold authority.

## Mandatory Worker Skills

- [ ] Use `superpowers:verification-before-completion` before changing object evidence behavior.
- [ ] Use `superpowers:requesting-code-review` for storage and KMS integration.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for object metadata, safe summaries, and evidence artifacts.
- [ ] Use `superpowers:systematic-debugging` for object verification failures.

## Scope Guard

- [ ] Do not claim live WORM, Object Lock, KMS, IAM, backup, recovery, or sealed-download production readiness.
- [ ] Do not stream sealed artifacts to users, support, admins, or compliance actors.
- [ ] Do not release object legal holds or shorten retain-until values.
- [ ] Do not store raw object keys or bearer URLs in audit, metrics, traces, support surfaces, or reviewer evidence.

## Activation Criteria

- [ ] V2-029 provides object metadata, KMS, Object Lock, scan, and streaming primitives with approved evidence.
- [ ] Object fake or staging evidence proves mode, version ID, retain-until, legal-hold status, KMS key reference, deny-public policy, and recovery restore hash match.
- [ ] Security, SRE, and legal owners approve the object storage contract in V2-052 production approval records.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/retention -run "TestObjectLockEvidence|TestSealedArtifactMetadata" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:observability -- --spec V2-052 --report json
corepack pnpm repo:production-ready -- --spec V2-052 --packet docs/release/production-readiness/v2-052/reviewer-packet.md --report json
```

Expected output:

- Object Lock and sealed-download readiness remain blocked until V2-029 and GATE-052-004 evidence exists.

## Acceptance Criteria

- [ ] Can-do-now V2-052 work cannot make live WORM/Object Lock claims.
- [ ] Sealed artifact downloads and object legal-hold release remain disabled.
