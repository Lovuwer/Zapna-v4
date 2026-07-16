# V2-029 Rollback Drill

This drill validates that upload-domain rollback stops unsafe new work without erasing recovery evidence.

## Procedure

1. Capture the candidate revision, environment, bounded dashboard state, and guard snapshot through sanitized evidence.
2. Set stock-sheet create false, product-image create false, scan enforcement true, public variants false, and emergency pause true using the controlled guard workflow. Record that the emergency-pause guard blocks create and finalize, while the public-variant guard is the separate control blocking new public-variant recovery.
3. Prove new create and finalize requests fail with the canonical feature-disabled problem.
4. Prove existing safe metadata, audit, idempotency, quarantine, failed-validation, and ready rows remain present.
5. Prove already-finalized, clean uploads may continue through recovery and become ready. Prove unsafe or uncertain work remains non-ready under scanner, validation, quarantine, and readiness gates. Published catalog, checkout, and orders remain unchanged under their owning specs.
6. Simulate scanner outage and stale signatures. Confirm bounded alerts fire, queue work remains non-ready, and no raw scanner/provider/content data enters evidence.
7. Restore scanner health and fresh signature evidence. If a separate deployment or worker control was explicitly applied and recorded as a worker/readiness freeze, resume idempotent workers through that control; otherwise workers continue recovery during emergency pause. Confirm queue age falls and lease reclaims converge.
8. Restore create guards independently. Clear emergency pause last. Restore public variants only after fresh image recovery evidence.

The drill record contains exact commands, exit codes, UTC windows, candidate/environment identifiers, bounded metric outcomes, aggregate preserved-row counts, audit references, and scrub result. Real staging execution is required for production readiness; synthetic/local execution cannot satisfy that requirement.
