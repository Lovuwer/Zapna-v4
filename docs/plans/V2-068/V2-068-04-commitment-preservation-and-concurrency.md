# V2-068 Commitment Preservation And Concurrency Plan

**Goal:** Prove the focused account/rebase remains safe when the future
current-head orderroot commitment producers land, and prove V2-025 apply shares
the exact stock lock order with admission.

**Architecture:** The account counters are the rebase inputs. Future orderroot
transactions are the sole writers of commitment/consumption/suppression
counters and ledgers. Import changes only imported source facts and the derived
available projection while holding the same rows.

## Bounded preservation proof

Do not create or enable the full order schema in this plan. Prove preservation
now with nonzero active-commitment and post-observation-consumption counters
seeded through V2-068-owned test fixtures and with a test transaction that
holds the same account lock while changing those counters. This is sufficient
to prove the import rebase never overwrites accepted stock facts.

The later full V2-068 order schema remains the production source of those
counters and ledgers. Its absence blocks full V2-068/order-admission readiness,
but does not block this focused repository implementation or its nonzero
commitment-preservation tests. The stale branch does not satisfy the later
prerequisite and no parallel commitment schema may be invented.

## Shared lock contract

Both import apply and admission:

1. bind/lock their V2-004 idempotency record first;
2. lock operation-specific run/quote/window roots;
3. normalize unique listing IDs and reject duplicates before SQL;
4. for each ascending listing ID, lock V2-024 `stock_snapshot` then V2-068
   `listing_stock_account`;
5. recheck versions/source/time after all protecting locks;
6. write children/evidence and exact idempotency completion before commit.

All release/consume/suppress writers use the same account lock before changing
counters. No in-process retry of deadlock/serialization/ambiguous commit.

## Required integration cases

Use barrier channels and independent connections, never sleeps:

- import versus a V2-068 test transaction representing last-stock commitment
  admission in both arrival orders;
- import versus commitment release;
- import versus consumption before, equal to, and after observation;
- lower import while commitments exceed on-hand: availability zero, one
  exception, no commitment/order cancellation;
- picker unavailable versus import: suppression survives and projection zero;
- identical import replay during concurrent admission;
- different listings in reverse input order normalize without deadlock;
- injected `40P01`, `40001`, cancellation, rollback, and commit ambiguity leave
  no partial account/projection/exception/idempotency result;
- two tenants and wrong outlet cannot block/read/mutate each other's rows.

After each transaction, assert imported source facts change only through
rebase while the nonzero active-commitment and post-observation-consumption
counters remain exact. Also prove the zero-commitment lane and that unknown
bootstrap cannot become orderable until a provenance-valid apply.

## Evidence and review

Run these exact commands through `zapna-cloud-worker`; the integration URL is
the dedicated authority-test cluster and absence or a selected skip is a hard
failure:

```powershell
Push-Location services/core; $env:ZAPNA_REQUIRE_INTEGRATION_DB='1'; go test -tags=integration -p=1 -v ./internal/db ./internal/catalogimport -run '^TestV2068(CommitmentPreservation|ImportConcurrency|StockLockOrder)$' -count=1; $code=$LASTEXITCODE; Remove-Item Env:ZAPNA_REQUIRE_INTEGRATION_DB; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; $env:ZAPNA_REQUIRE_INTEGRATION_DB='1'; go test -race -tags=integration -p=1 -v ./internal/db ./internal/catalogimport -run '^TestV2068(CommitmentPreservation|ImportConcurrency|StockLockOrder)$' -count=1; $code=$LASTEXITCODE; Remove-Item Env:ZAPNA_REQUIRE_INTEGRATION_DB; Pop-Location; if ($code -ne 0) { exit $code }
```

Require `ZAPNA_AUTHORITY_TEST_CLUSTER_URL`, record lock traces, database
outcomes, exact selected/pass/fail/skip counts (zero skips), durations, report
paths, and disposable-resource cleanup. `codex-auto-review` at `xhigh`
independently reviews concurrency/failure/RLS. Terra adjudicates any mismatch between the focused
slice and the later current-head orderroot schema.
