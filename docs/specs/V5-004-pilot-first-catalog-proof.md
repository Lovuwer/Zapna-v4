# V5-004 — Pilot first-catalog proof

**Status:** Ready for ticketing

**Scope:** Issue #83 first real supermarket catalog-publication proof; a bounded subset of the full Phase 1 Owner Run

## Problem Statement

Zapna must prove that one already-created pilot supermarket can turn its real inventory export into the exact catalog shown in the real Customer app. The current V5 product path already has Mapping Profiles, Source SKU validation, durable enrichment, publication, and customer projection, but its source-input path is not yet self-contained: V5 can be made to consume staged parser-row transport from outside the V5 import model and then understand transport-specific row/storage details to continue the catalog journey.

That shape is the wrong architecture for the V5 reboot. V5-001 and `v5/AGENTS.md` require V5 to own its architecture rather than depend on or extend V4 services and seams. The source-input path therefore needs to become one V5-owned import module whose behavior is defined from V5-002: accept the complete CSV/XLSX once, detect the table, preserve immutable source evidence and parser exceptions, apply the confirmed Mapping Profile, and materialize Source SKU candidates without an external parser-row data plane.

The pilot additionally defers OTP/Kratos and device/session bootstrap. That must simplify authentication only; it must not let the browser choose Supermarket/Outlet authority or let any layer manufacture capabilities to make the proof pass.

## Solution

The Owner uses the production Operator journey against one configured existing pilot supermarket. The real workbook is uploaded once to the V5 HTTP application. A V5-owned TypeScript import module performs bounded table detection and deterministic parsing in-process, persists the source evidence/provenance needed for restart-safe work, and exposes only V5 domain behavior to the rest of the application. The detected table and Source Product Identity are confirmed before Source SKU materialization proceeds.

Within V5, the import module owns source-file identity, Import Snapshot identity/version, selected table/source shape, row coordinates, parser outcomes, source evidence, and deterministic Source SKU materialization after Mapping Profile confirmation. The catalog modules then own enrichment/canonicalization, Ready / Needs attention / Excluded review, publication, and customer-facing catalog state. Parser storage representation remains private to the import module and is not an application-wide contract.

For the pilot, the browser does not perform OTP/Kratos, device binding, or protected-session bootstrap. The runtime is instead bound server-side to one configured existing pilot actor plus exact Supermarket/Outlet scope. Downstream operations still use real server authority and fail closed on scope or capability mismatch; no route may synthesize whatever capability it needs.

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
16. As an Owner, I want the counts in those groups to reconcile with the complete V5 Import Snapshot/source evidence, so that I can trust what will and will not be published.
17. As an Owner, I want customer preview to use the same server-authored Product, Variant, Store Listing, price, stock, and availability facts as the Customer app, so that preview cannot lie about publication.
18. As an Owner, I want to publish the Ready subset while unresolved products remain unpublished, so that safe catalog progress is not blocked by exceptions.
19. As a Customer, I want the published supermarket products to appear through the real catalog source, so that the pilot proof exercises the real customer experience rather than a demo projection.
20. As a Customer, I want applicable categories/PLPs/PDP/Product+Variants, search/filter/sort behavior, imagery/placeholders, price/MRP, stock/sold-out state, and exact variant/listing identity to reflect the published supermarket facts, so that catalog behavior is consistent end to end.
21. As an acceptance reviewer, I want beginning, middle, and end products from the real source file traceable to the customer projection, so that silent truncation or first-batch-only success is detectable.
22. As a platform maintainer, I want one V5 import module to own upload, table detection, parsing, source evidence, and Source SKU materialization, so that parser representation stays local instead of leaking across the application.
23. As a platform maintainer, I want supermarket-scale Source SKU preparation to operate on durable V5 import state rather than repeatedly fetch an external paginated parser feed, so that correctness and throughput do not depend on another architecture's read interface.
24. As a platform maintainer, I want pilot authentication simplification isolated from domain authority, so that later production auth can replace the pilot entry without rewriting catalog semantics.
25. As a platform maintainer, I want every newly discovered real-world failure class captured by a small deterministic regression before rerunning the pilot proof, so that the proof leaves the codebase stronger.
26. As an Owner, I want to be told before first-time AI-assisted mapping that Zapna uses AI to understand the inventory format and may send a bounded sample of column names and representative product data, so that provider disclosure matches the actual bounded request.
27. As an acceptance reviewer, I want the real proof to contain at least one genuine Needs attention/Excluded case or a deliberately selected real-like exception, so that partial publication is demonstrated rather than inferred from an all-green run.
28. As an Owner, I want any deferred controls still visible in the production shell to be clearly unavailable/non-actionable, so that the pilot does not pretend unsupported operations succeeded.

## Implementation Decisions

1. **V5 owns the complete import path.** The V5 TypeScript backend accepts the complete CSV/XLSX, detects the table, parses rows/cells deterministically, and records the Import Snapshot/source evidence needed by later V5 catalog behavior. No V4/Core upload, parser, persistence model, API, or service is a dependency or design authority for this path.
2. **Keep one deep V5 import module.** V5-002 already calls for CSV/XLSX table detection and deterministic parse/normalization behind one import module. Upload handling, source-shape detection, immutable parsed evidence, parser issues, Mapping Profile application, and Source SKU materialization belong behind that module's small interface; parser storage details do not become a second cross-application seam.
3. **The HTTP application remains the external backend seam.** The production Operator uploads through the V5 HTTP application and later import actions use the same V5 application. Do not introduce a parser microservice, source-projection service, service identity, or legacy bridge merely to satisfy this proof.
4. **Source evidence is durable and complete enough for the proof.** For the selected table, V5 preserves stable row provenance, source row coordinates, original source values needed by the confirmed Mapping Profile, parser/validation issues, source-shape identity, and honest detected/valid/error counts. Parser-error source rows remain reviewable evidence rather than disappearing from the import accounting.
5. **Mapping assigns meaning.** The confirmed Mapping Profile decides which source columns represent item code, barcode, display-name source, price, MRP, stock, and any explicitly selected stable source field. Parsing does not assign commerce meaning.
6. **Source SKU materialization is internal domain behavior.** After Mapping Profile confirmation, the import module deterministically materializes snapshot-scoped Source SKU candidates plus provenance/validation outcomes from the persisted source evidence. Field-specific normalization happens only after meaning is assigned. A malformed-present source row and a genuinely absent Source SKU remain distinct cases.
7. **Raw source evidence and normalized values remain distinct.** The source strings used as evidence remain preserved and traceable independently of deterministic normalized commerce values; normalized values never replace the source evidence they were derived from.
8. **Persistence is V5-owned and implementation-driven.** The durable V5 Postgres runtime may store Import Snapshot/source-evidence records in the simplest form sufficient for pilot scale and restart safety. Exact SQL decomposition and raw-file retention are implementation choices; no table/service is created solely to mirror V4.
9. **Supermarket-scale work is local to the import module.** Internal iteration/chunking may be used for memory bounds, but V5 must not turn its own source evidence into a paginated network dependency between parsing and Source SKU materialization.
10. **The standalone V5 API owns catalog state.** V5 Mapping Profiles, Source SKU materialization, durable preparation, enrichment, review, publication, and customer catalog state remain inside the V5 backend. The Operator web layer stays thin.
11. **Pilot entry is authless, not authority-less.** The browser performs no OTP/Kratos, device binding, or session bootstrap for this proof. The server configuration identifies one existing pilot actor and exact Supermarket/Outlet scope, and normal downstream authority checks use that identity/scope. The browser cannot supply a replacement actor or broader scope.
12. **Capabilities are never fabricated from the requested operation.** A route requiring capability X cannot create an actor that automatically has X. Missing capability or wrong scope fails closed.
13. **Pilot composition is centralized.** The fixed pilot actor/scope is established once at the V5 runtime edge and passed through normal server-owned V5 contracts rather than re-created independently across Operator routes and catalog modules.
14. **Durable preparation reuses the existing #80 contract.** Bounded Gemini batches, persisted progress, bounded concurrency, structured-output validation, retry/resume, and restart survival remain required. Progress is measured over materialized Source SKU/enrichment work, not parser-row fetching. This spec changes the source-input implementation, not the durable-enrichment contract.
15. **Partial publication remains required.** Ready products may publish while Needs attention and Excluded products remain unpublished; publication cannot invent missing source facts to force a product through.
16. **Preview and Customer app share publication facts.** The Owner preview must be a read-only projection of the same server-authored Product, Variant, and Store Listing facts the Customer app reads, not a separate spreadsheet/demo model.
17. **No production topology is added merely for the proof.** New queues, parser microservices, caches, route registries, or deployment abstractions are out unless an observed requirement proves they are needed.
18. **First-time AI disclosure remains binding.** Before the first provider request for an unknown/new Mapping Profile, the Operator journey states that Zapna uses AI to understand the inventory format and that a bounded sample of column names and representative product data may be sent to the configured provider. The actual mapping request remains bounded; the complete workbook is not routinely sent.
19. **Deferred controls cannot fake success.** Deferred V5-003 options may remain visible for product continuity, but while they are out of scope they must be clearly unavailable/non-actionable and must not persist fake state or block catalog publication.

## Testing Decisions

1. Tests verify behavior through public or explicitly agreed trusted interfaces, not private implementation helpers.
2. The highest critical seam is the V5 HTTP application. One vertical import behavior test starts with a real CSV/XLSX payload and proves table detection, durable source evidence, Mapping Profile coordinates, and Source SKU outcomes without calling V4/Core or mocking an external parser feed.
3. The V5 import-module behavior must include a supermarket-scale case large enough to prove that upload/parse/materialization is bounded and complete without a paginated network hop between parser evidence and Source SKU creation. Tests assert observable import behavior, not private iteration or SQL call counts.
4. V5's public Source SKU/preparation behavior must produce deterministic Ready/error outcomes, preserve commerce truth, retain parser/source exceptions, distinguish malformed-present rows from absent rows, detect mapping/layout drift, and reconcile review counts with the V5 Import Snapshot evidence.
5. Existing V5 Source SKU and catalog-publication behavior tests remain prior art; they should be adapted to feed the V5-owned import path rather than preserve a legacy parser-bridge abstraction solely for test convenience.
6. Pilot runtime tests must prove that no browser-authored actor or Supermarket/Outlet scope can widen configured authority and that missing real authority is rejected rather than patched over by synthetic capabilities.
7. Durable preparation tests continue to prove bounded batching, persistence, idempotent retry, browser refresh, API-process restart, and provider-failure recovery.
8. Publication tests prove that only Ready products become customer-visible and unresolved products stay unpublished.
9. First-time mapping tests prove the Gate U disclosure appears before the first provider request and that the request contains only the bounded mapping sample described to the Owner.
10. The final acceptance test for this spec is the real pilot first-catalog proof through production Operator and Customer applications, real API/Postgres state, and the configured real Gemini provider wherever the accepted catalog contract requires provider work. Automated fixtures, mocked Gemini, API-only calls, or direct database inspection remain supporting evidence only.
11. The real proof must include at least one genuine Needs attention/Excluded case or a deliberately selected real-like exception, and must show that Ready products publish while that unresolved evidence stays unpublished.
12. The Customer-app proof covers applicable categories/PLPs/PDP/Product+Variants, search/filter/sort behavior, imagery/placeholders, price/MRP/stock/sold-out state, and exact variant/listing identity through the real catalog source.
13. If deferred controls are visible during the proof, the acceptance test confirms they are unavailable/non-actionable rather than pretending to succeed.
14. The real proof records a safe source-file identity/reference without committing private source data; the detected row count and valid Source SKU count; Mapping Profile identity/revision; V5 import reconciliation counts where useful; preparation candidate count, durable completed count, failed/retried batch count, and final preparation completion state; Ready / Needs attention / Excluded counts; published count; restart/resume result; sampled source-to-customer verification; and final PASS/FAIL without committing the private workbook or secrets.
15. Any real-world failure discovered by the proof gets the smallest deterministic regression at the highest useful seam before the proof is repeated.

## Out of Scope

- Recurring next-day inventory reuse and #82 acceptance.
- Production OTP/Kratos, device binding, session bootstrap, step-up auth, or public self-service signup.
- Creating or configuring a new supermarket/outlet as part of this proof.
- Location/serviceability, weekly hours, fulfilment expansion, pickup admission, Razorpay Route, printers, team provisioning, notifications, or broader Operator workspace productionization.
- Reusing, extending, or depending on V4/Core upload, parser, persistence, API, auth, or service architecture for the V5 import path.
- A generic raw-workbook browsing interface outside the V5 import module.
- Parser microservices or a network source-projection layer between V5 parsing and Source SKU materialization.
- Replacing the V5 Mapping Profile model with a legacy mapping model merely to reuse existing infrastructure.
- New queue/service/deployment topology without a demonstrated requirement.
- Committing the real owner workbook, secrets, OTPs, or unnecessary supermarket/customer PII.

## Further Notes

- V5-001 defines the architecture foundation: V5 is a self-contained TypeScript reboot. Under the current V5 architecture rules, V5 design is derived from V5 requirements, V5 specs, V5 domain language, and current V5 code; V4/Core architecture is neither an implementation dependency nor a design reference. V5-002 remains the business authority for catalog/import semantics, and V5-003 remains the Operator UX/design authority. This specification governs only the narrow Issue #83 pilot first-catalog proof and must not be used to redefine the full Phase 1 Owner Run.
- The failed #83 attempt remains useful evidence only for what **not** to preserve: making V5 consume a legacy paginated parser-row/raw-value path created network/rate-limit coupling, leaked parser representation into Source SKU logic, and made parser-error accounting difficult. The corrected design does not deepen that legacy seam; it removes the dependency and places the required behavior inside V5's existing TypeScript import architecture.
- V5-002 already specifies the desired shape: CSV/XLSX table detection + deterministic parse/normalization behind one import module, followed by Mapping Profile confirmation and Source SKU validation. Ticketing should deepen that V5 module rather than translate legacy parser/service structure.
- The pilot first-catalog proof may use a local pilot composition, but local convenience must not create demo catalog state, fixture-only routes, manual database repair, or weaker Supermarket/Outlet isolation.
- When this spec is accepted, the next Matt workflow phase is `to-tickets`; implementation does not begin directly from this document.
