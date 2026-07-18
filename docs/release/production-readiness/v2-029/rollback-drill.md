# V2-029 Rollback Drill

This drill validates that upload-domain rollback stops unsafe new work without erasing recovery evidence.

## Procedure

1. Capture the candidate revision, environment, bounded dashboard state, and guard snapshot through sanitized evidence.
2. Set stock-sheet create false, product-image create false, scan enforcement true, public variants false, and emergency pause true using the controlled guard workflow. Record that rollback blocks creation, finalization, processing-to-ready transitions, and public-variant publication.
3. Prove new create and finalize requests fail with the canonical feature-disabled problem.
4. Prove existing safe metadata, audit, idempotency, quarantine, failed-validation, versioned objects, processed variants, and ready rows remain present.
5. Prove processing cannot newly transition an upload to ready and public variants cannot be newly published. Existing ready stock-sheet metadata/readiness remains readable unless maintenance or an incident-specific read pause is active. Unsafe or uncertain work remains non-ready under scanner, validation, quarantine, and readiness gates. Published catalog, checkout, and orders remain unchanged under their owning specs.
6. Simulate scanner outage and stale signatures. Confirm bounded alerts fire, queue work remains non-ready, and no raw scanner/provider/content data enters evidence.
7. Restore scanner health and fresh signature evidence. Keep processing-to-ready fenced until the guarded-resume inputs in `ops/runbooks/v2-029-upload-incident.md` pass.
8. Restore create guards independently, resume workers/readiness, and confirm queue age falls and lease reclaims converge. Restore public variants only after fresh image recovery evidence. Clear emergency pause last.

The drill record contains exact commands, exit codes, UTC windows, candidate/environment identifiers, bounded metric outcomes, aggregate preserved-row counts, audit references, and scrub result. Real staging execution is required for production readiness; synthetic/local execution cannot satisfy that requirement.
