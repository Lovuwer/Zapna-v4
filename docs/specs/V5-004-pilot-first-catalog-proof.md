# V5-004 — Pilot first-catalog proof

**Status:** Ready for ticketing

**Scope:** Issue #83 first real supermarket catalog-publication proof; a bounded subset of the full Phase 1 Owner Run

## Problem Statement

Zapna must prove that one already-created pilot supermarket can turn its real inventory export into the exact catalog shown in the real Customer app. The current product path already has the necessary pieces—Core upload/parsing, a confirmed V5 Mapping Profile, Source SKU validation, durable enrichment, publication, and customer projection—but the missing composition between Core and V5 is unsafe and inefficient if V5 has to drain public parser-row pages or understand Core's persisted raw-row representation.

That shape creates the wrong ownership: Core owns parsing and source evidence, while V5 would be forced to reproduce Core's header-key/storage rules merely to apply a Mapping Profile. It also makes supermarket-scale imports depend on dozens or hundreds of public parser reads, encourages rate-limit workarounds, and can lose parser-error rows from the Owner's review counts.

The pilot additionally defers OTP/Kratos and device/session bootstrap. That must simplify authentication only; it must not let the browser choose tenant/store/outlet authority or let any layer manufacture capabilities to make the proof pass.

## Solution

The Owner uses the production Operator journey against one configured existing pilot supermarket. The real workbook is uploaded once through Core, the detected table and Source Product Identity are confirmed, and V5 prepares Source SKUs from a narrow Core-owned source projection rather than from raw parser rows.

Core remains the authority for parse-run ownership, row coordinates, row state, parser issues, source-layout identity, and the exact source values requested by the confirmed Mapping Profile. V5 remains the authority for what those approved source columns mean, Source SKU validation, deterministic normalization after mapping, enrichment/canonicalization, Ready / Needs attention / Excluded review, publication, and customer-facing catalog preparation.

For the pilot, the browser does not perform OTP/Kratos, device binding, or protected-session bootstrap. The runtime is instead bound server-side to one configured existing pilot actor plus tenant/store/outlet scope. Downstream operations still use real server authority and fail closed on scope or capability mismatch; no route may synthesize whatever capability it needs.

The acceptance authority for this specification is the real pilot first-catalog proof: upload the real owner-supplied export, survive browser refresh and API restart during durable preparation, review honest complete counts including genuine parser/source exceptions, preview the actual customer projection, publish only Ready products, and verify representative products in the real Customer app. Passing this proof does not claim the recurring, rollback, cross-store reuse, or other gates of the full Phase 1 Owner Run.

## User Stories

1. As an Owner, I want to open the configured pilot Operator runtime without completing production authentication setup, so that catalog behavior can be proven before identity infrastructure is finished.
2. As an Owner, I want the runtime to be fixed to my already-created pilot supermarket, so that the browser cannot choose or impersonate another store.
3. As an Owner, I want to upload my supermarket's real CSV/XLSX once without Zapna-specific preprocessing or manually splitting it into AI-sized chunks, so that Zapna proves the path on the source format I actually use.
4. As an Owner, I want Zapna to detect the product table and ask only for genuine mapping decisions, so that I do not have to understand parser internals.
5. As an Owner, I want to explicitly confirm the Source Product Identity, so that later Source SKUs are tied to a stable store-scoped identity.
6. As an Owner, I want the confirmed Mapping Profile to determine which source columns matter, so that unrelated workbook columns do not enter the catalog path.
7. As an Owner, I want every real source row to be accounted for, including rows the parser could not fully accept, so that Ready / Needs attention / Excluded counts are honest.
8. As an Owner, I want parser-error rows to remain visible as exceptions rather than disappear, so that invalid source evidence cannot silently reduce the catalog.
9. As an Owner, I want safe products to continue when a small set of rows has problems, so that one bad row does not block the supermarket launch.
10. As an Owner, I want Zapna to preserve source item code, barcode/GTIN, price, MRP, and stock as commerce truth, so that AI cannot silently rewrite the supermarket's facts.
11. As an Owner, I want customer-facing names, categories, grouping, and imagery prepared from trusted source evidence, so that the resulting catalog is useful without changing commerce truth.
12. As an Owner, I want long-running preparation progress to survive browser refresh, so that leaving the page does not waste completed work.
13. As an Owner, I want preparation progress to survive an API-process restart, so that completed enrichment work is durable rather than process memory.
14. As an Owner, I want failed provider batches to retry without re-uploading or remapping the workbook, so that transient AI failures are recoverable.
15. As an Owner, I want the review grouped into Ready, Needs attention, and Excluded, so that I can focus on genuine exceptions instead of approving every product.
16. As an Owner, I want the counts in those groups to reconcile with the complete parse-run evidence, so that I can trust what will and will not be published.
17. As an Owner, I want customer preview to use the same server-authored Product, Variant, Store Listing, price, stock, and availability facts as the Customer app, so that preview cannot lie about publication.
18. As an Owner, I want to publish the Ready subset while unresolved products remain unpublished, so that safe catalog progress is not blocked by exceptions.
19. As a Customer, I want the published supermarket products to appear through the real catalog source, so that the pilot proof exercises the real customer experience rather than a demo projection.
20. As a Customer, I want applicable categories/PLPs/PDP/Product+Variants, search/filter/sort behavior, imagery/placeholders, price/MRP, stock/sold-out state, and exact variant/listing identity to reflect the published supermarket facts, so that catalog behavior is consistent end to end.
21. As an acceptance reviewer, I want beginning, middle, and end products from the real source file traceable to the customer projection, so that silent truncation or first-batch-only success is detectable.
22. As a platform maintainer, I want Core to expose only mapping-approved source values rather than generic raw rows, so that storage representation remains local to Core.
23. As a platform maintainer, I want the Source SKU path to perform one logical trusted projection of the parse run rather than drain a public paginated parser interface, so that supermarket-scale imports do not depend on public read-rate budgets.
24. As a platform maintainer, I want pilot authentication simplification isolated from domain authority, so that later production auth can replace the pilot entry without rewriting catalog semantics.
25. As a platform maintainer, I want every newly discovered real-world failure class captured by a small deterministic regression before rerunning the pilot proof, so that the proof leaves the codebase stronger.
26. As an Owner, I want to be told before first-time AI-assisted mapping that Zapna uses AI to understand the inventory format and may send a bounded sample of column names and representative product data, so that provider disclosure matches the actual bounded request.
27. As an acceptance reviewer, I want the real proof to contain at least one genuine Needs attention/Excluded case or a deliberately selected real-like exception, so that partial publication is demonstrated rather than inferred from an all-green run.
28. As an Owner, I want any deferred controls still visible in the production shell to be clearly unavailable/non-actionable, so that the pilot does not pretend unsupported operations succeeded.

## Implementation Decisions

1. **Core owns source evidence.** Parsing produces source sheets, row coordinates, row state, parser issues, row hashes, layout identity, and cell evidence. V5 must not reverse-engineer Core's persisted raw-row keys or header de-duplication rules.
2. **V5 owns Mapping Profile meaning.** The confirmed V5 Mapping Profile decides which source columns represent item code, barcode, display-name source, price, MRP, stock, and any explicitly selected stable source field. Core does not need to adopt V5's Mapping Profile model to serve source evidence.
3. **Introduce one narrow trusted Core→V5 source-projection interface.** Trusted server context supplies the exact actor/tenant/store/outlet authority; the request supplies the parse-run identity/version and canonical one-based `column:N` references required by the confirmed Mapping Profile. Payload data cannot widen or replace server-owned scope. The output contains only those requested source values plus safe row evidence needed to account for the import.
4. **The projection is complete for eligible rows.** It includes both staged rows and parser-error rows belonging to the selected parse run. Each returned row carries a neutral persistent source-row evidence identifier, source sheet, source row number, row state, row hash, parser issue codes, and values keyed by the requested canonical source references. Core may back that identifier with its internal `staged_row_id`, including for parser-error rows, but the trusted seam does not expose that storage-specific name.
5. **The projection returns reconciliation evidence.** The response carries parse-run/source-layout identity, authoritative total/staged/parser-error counts, and the projected-row count so V5 can prove that its Source SKU review accounts for the eligible row evidence. V5 must not assume `row_count_total = row_count_staged + row_count_error`; ignored blank/source rows may be represented in the parser totals without becoming projected Source SKU evidence.
6. **The projection does not expose a generic raw object.** It does not return arbitrary unrequested columns, Core's persisted header-key representation, or the full workbook row merely because V5 might need it later.
7. **The projection is one logical operation at the V5 seam.** Core may internally optimize, stream, or chunk the read, but V5 must not implement supermarket-scale preparation by repeatedly paging the public parser-row interface.
8. **The public parser-row interface remains a public parser read.** Issue #83 does not raise or weaken its rate-limit/security policy merely to make bulk V5 preparation fit through it.
9. **Privileged raw-parser access remains separate.** The pilot proof must not require a special raw-values capability, raw database login, or pilot-only raw-data grant when mapping-approved projection is sufficient.
10. **Source SKU materialization consumes projected facts, not parser storage semantics.** After Mapping Profile confirmation, V5 deterministically materializes snapshot-scoped Source SKU candidates plus provenance/validation outcomes from projected source evidence. Field-specific normalization happens only after meaning is assigned. A parser error and a genuinely absent Source SKU remain distinct cases.
11. **Raw source evidence and normalized values remain distinct.** The source strings used as evidence remain preserved and traceable independently of deterministic normalized commerce values; normalized values never replace the source evidence they were derived from.
12. **Existing module ownership is preserved.** Core remains the real upload/parser/source-evidence authority. The standalone V5 API remains the owner of V5 Mapping Profiles, Source SKU materialization, durable preparation, enrichment, review, publication, and customer catalog state. The Operator web layer stays thin.
13. **Pilot entry is authless, not authority-less.** The browser performs no OTP/Kratos, device binding, or session bootstrap for this proof. The server configuration identifies one existing pilot actor and exact tenant/store/outlet scope, and normal downstream authority checks use that identity/scope. The browser cannot supply a replacement actor or broader scope.
14. **Capabilities are never fabricated from the requested operation.** A route requiring capability X cannot create an actor that automatically has X. Missing capability or wrong scope fails closed.
15. **Pilot composition is centralized.** The fixed pilot actor/scope is established once at the runtime edge and passed through normal server-owned contracts rather than re-created independently in Operator, V5, and Core.
16. **Durable preparation reuses the existing #80 contract.** Bounded Gemini batches, persisted progress, bounded concurrency, structured-output validation, retry/resume, and restart survival remain required. Progress is measured over materialized Source SKU/enrichment work, not parser-row fetching. This spec changes the source-data seam, not the durable-enrichment contract.
17. **Partial publication remains required.** Ready products may publish while Needs attention and Excluded products remain unpublished; publication cannot invent missing source facts to force a product through.
18. **Preview and Customer app share publication facts.** The Owner preview must be a read-only projection of the same server-authored Product, Variant, and Store Listing facts the Customer app reads, not a separate spreadsheet/demo model.
19. **No production topology is added merely for the proof.** New queues, parser microservices, caches, route registries, or deployment abstractions are out unless an observed requirement proves they are needed.
20. **First-time AI disclosure remains binding.** Before the first provider request for an unknown/new Mapping Profile, the Operator journey states that Zapna uses AI to understand the inventory format and that a bounded sample of column names and representative product data may be sent to the configured provider. The actual mapping request remains bounded; the complete workbook is not routinely sent.
21. **Deferred controls cannot fake success.** Deferred V5-003 options may remain visible for product continuity, but while they are out of scope they must be clearly unavailable/non-actionable and must not persist fake state or block catalog publication.

## Testing Decisions

1. Tests verify behavior through public or explicitly agreed trusted interfaces, not private implementation helpers.
2. The first critical seam is the trusted Core source-projection interface. It must prove exact scope binding, parse-run/version binding, requested-column minimization, staged plus parser-error inclusion, honest counts, stable ordering/coordinates, layout consistency, cancellation/failure behavior, and fail-closed behavior for cross-store or malformed requests.
3. The Core projection contract must include a supermarket-scale case large enough to prove that V5 does not need to drain the public parser-row endpoint. The test should assert the projection behavior, not an internal SQL call count.
4. The second critical seam is V5's public Source SKU/preparation behavior. Given a confirmed Mapping Profile and trusted projection, it must produce deterministic Ready/error outcomes, preserve commerce truth, distinguish parser-error rows from absent rows, detect mapping/layout drift, and reconcile review counts with the Core evidence.
5. Existing Source SKU and catalog-publication behavior tests remain prior art; tests should be adapted around the new source-projection seam rather than duplicated around private helpers.
6. Pilot runtime tests must prove that no browser-authored tenant/store/outlet/actor can widen configured scope and that missing real authority is rejected rather than patched over by synthetic capabilities.
7. Durable preparation tests continue to prove bounded batching, persistence, idempotent retry, browser refresh, API-process restart, and provider-failure recovery.
8. Publication tests prove that only Ready products become customer-visible and unresolved products stay unpublished.
9. First-time mapping tests prove the Gate U disclosure appears before the first provider request and that the request contains only the bounded mapping sample described to the Owner.
10. The final acceptance test for this spec is the real pilot first-catalog proof through production Operator and Customer applications, real API/Postgres state, and the configured real Gemini provider wherever the accepted catalog contract requires provider work. Automated fixtures, mocked Gemini, API-only calls, or direct database inspection remain supporting evidence only.
11. The real proof must include at least one genuine Needs attention/Excluded case or a deliberately selected real-like exception, and must show that Ready products publish while that unresolved evidence stays unpublished.
12. The Customer-app proof covers applicable categories/PLPs/PDP/Product+Variants, search/filter/sort behavior, imagery/placeholders, price/MRP/stock/sold-out state, and exact variant/listing identity through the real catalog source.
13. If deferred controls are visible during the proof, the acceptance test confirms they are unavailable/non-actionable rather than pretending to succeed.
14. The real proof records a safe source-file identity/reference without committing private source data; the detected row count and valid Source SKU count; Mapping Profile identity/revision; projection/reconciliation counts where useful; preparation candidate count, durable completed count, failed/retried batch count, and final preparation completion state; Ready / Needs attention / Excluded counts; published count; restart/resume result; sampled source-to-customer verification; and final PASS/FAIL without committing the private workbook or secrets.
15. Any real-world failure discovered by the proof gets the smallest deterministic regression at the highest useful seam before the proof is repeated.

## Out of Scope

- Recurring next-day inventory reuse and #82 acceptance.
- Production OTP/Kratos, device binding, session bootstrap, step-up auth, or public self-service signup.
- Creating or configuring a new supermarket/outlet as part of this proof.
- Location/serviceability, weekly hours, fulfilment expansion, pickup admission, Razorpay Route, printers, team provisioning, notifications, or broader Operator workspace productionization.
- A generic raw-workbook or raw-parser-row interface for V5.
- Reimplementing Core's parser storage/header-key algorithm in TypeScript.
- Changing public parser-read rate limits as the solution to supermarket-scale Source SKU preparation.
- Replacing the V5 Mapping Profile model with Core's catalog-import mapping model merely to reuse an existing preview path.
- New queue/service/deployment topology without a demonstrated requirement.
- Committing the real owner workbook, secrets, OTPs, or unnecessary supermarket/customer PII.

## Further Notes

- V5-002 remains the business authority for catalog/import semantics. V5-003 remains the Operator UX/design authority. This specification governs only the narrow Issue #83 pilot first-catalog proof and resolves the Core↔V5 source-evidence seam needed to make that proof trustworthy. It must not be used to redefine the full Phase 1 Owner Run.
- The existing Core profile-source-values primitive is the preferred implementation foundation because it already projects only requested canonical source references under exact tenant/store/outlet/parse-run scope and accepts staged plus parser-error rows. The spec intentionally defines behavior rather than requiring a particular internal implementation.
- The new Core→V5 seam is justified by an observed #83 failure, not speculative architecture: supermarket-scale Source SKU preparation through the public parser-row path required many paginated reads, hit the route's read budget, encouraged privileged raw-row access/storage reconstruction in V5, and failed to account cleanly for parser-error rows. The codebase-design review found that the existing profile-source-values projection is the deeper module to extend rather than layering another raw-data path.
- The pilot first-catalog proof may use a local pilot composition, but local convenience must not create demo catalog state, fixture-only routes, manual database repair, or weaker tenant/store/outlet isolation.
- When this spec is accepted, the next Matt workflow phase is `to-tickets`; implementation does not begin directly from this document.
