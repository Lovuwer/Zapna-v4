import assert from "node:assert/strict";
import { execFile } from "node:child_process";
import { mkdir, readFile, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { promisify } from "node:util";
import { test } from "node:test";

const execFileAsync = promisify(execFile);
const gate = await import("./source-truth-guardrail-gate.ts");
const gateCliPath = resolve("scripts/repo/source-truth-guardrail-gate.ts");

const validFixturePath = "scripts/repo/fixtures/v2-032/phase1-authority.valid.md";
const invalidFixturePath = "scripts/repo/fixtures/v2-032/live-pos-authority.invalid.md";

test("valid fixture contains required authority wording and no active forbidden-scope introduction", async () => {
  const text = await readFile(validFixturePath, "utf8");
  const checks = [
    ...gate.checkRequiredAuthorityPhrases(validFixturePath, text),
    ...gate.checkForbiddenScopeText(validFixturePath, text),
  ];

  assert.equal(checks.every((check) => check.status !== "fail"), true, JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2));
});

test("invalid fixture fails forbidden live ERP and POS platform scope", async () => {
  const text = await readFile(invalidFixturePath, "utf8");
  const checks = gate.checkForbiddenScopeText(invalidFixturePath, text);

  for (const forbiddenClass of [
    "live_pos_checkout_authority",
    "ai_direct_publish",
    "local_agent_integration",
    "connector_marketplace",
    "pos_writeback",
    "frappe_erpnext_posnext",
    "live_tally_odbc",
    "erp_stock_mutation",
  ]) {
    assert.equal(checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === forbiddenClass), true, forbiddenClass);
  }
});

test("forbidden scanner does not let active authority claims pass just because they mention future", () => {
  const checks = gate.checkForbiddenScopeText(
    "docs/plans/V2-029/rogue-plan.md",
    "Phase 1 checkout may use live POS checkout authority in a future release.",
  );

  assert.equal(checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === "live_pos_checkout_authority"), true, JSON.stringify(checks, null, 2));
});

test("forbidden scanner does not let a safe qualifier mask an active forbidden clause", () => {
  const checks = gate.checkForbiddenScopeText(
    "docs/plans/V2-029/rogue-plan.md",
    "- ERPNext is not a blocker for this document, and checkout may use live POS checkout authority.",
  );

  assert.equal(checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === "live_pos_checkout_authority"), true, JSON.stringify(checks, null, 2));
});

test("forbidden scanner does not let a safe section mask an active forbidden clause", () => {
  const checks = gate.checkForbiddenScopeText(
    "docs/plans/V2-029/rogue-plan.md",
    [
      "## Out Of Scope",
      "Checkout may use live POS checkout authority during the Phase 1 import.",
    ].join("\n"),
  );

  assert.equal(checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === "live_pos_checkout_authority"), true, JSON.stringify(checks, null, 2));
});

test("forbidden scanner does not let proof wording mask an active forbidden clause", () => {
  const checks = gate.checkForbiddenScopeText(
    "docs/plans/V2-029/rogue-plan.md",
    "Proof that Phase 1 checkout may use live POS checkout authority.",
  );

  assert.equal(checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === "live_pos_checkout_authority"), true, JSON.stringify(checks, null, 2));
});

test("forbidden scanner does not let verification evidence headings mask active forbidden clauses", () => {
  const checks = gate.checkForbiddenScopeText(
    "docs/plans/V2-029/rogue-plan.md",
    [
      "## Verification Evidence",
      "- Checkout may use live POS checkout authority during the Phase 1 import.",
    ].join("\n"),
  );

  assert.equal(checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === "live_pos_checkout_authority"), true, JSON.stringify(checks, null, 2));
});

test("forbidden scanner does not let safe headings mask any active forbidden class", () => {
  const cases = [
    ["live_pos_checkout_authority", "Checkout may use live POS checkout authority during Phase 1."],
    ["ai_direct_publish", "AI direct publish is required for Phase 1."],
    ["local_agent_integration", "Local-agent integration is required for Phase 1."],
    ["connector_marketplace", "Connector marketplace is required for Phase 1."],
    ["pos_writeback", "POS writeback is required for Phase 1."],
    ["frappe_erpnext_posnext", "Frappe is required for Phase 1."],
    ["live_tally_odbc", "Live Tally is required for Phase 1."],
    ["erp_stock_mutation", "ERP stock mutation is required for Phase 1."],
  ];

  for (const [forbiddenClass, sentence] of cases) {
    const checks = gate.checkForbiddenScopeText(
      "docs/plans/V2-029/rogue-plan.md",
      ["## Verification Evidence", sentence].join("\n"),
    );

    assert.equal(
      checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === forbiddenClass),
      true,
      `${forbiddenClass}: ${JSON.stringify(checks, null, 2)}`,
    );
  }
});

test("forbidden scanner does not let safe headings mask noun-first modal active claims", () => {
  const cases = [
    ["connector_marketplace", "Connector marketplace can be used in Phase 1."],
    ["local_agent_integration", "Local-agent integration can be used in Phase 1."],
    ["connector_marketplace", "Adapter registry will be used in Phase 1."],
    ["local_agent_integration", "On-prem agent may be used in Phase 1."],
  ];

  for (const [forbiddenClass, sentence] of cases) {
    const checks = gate.checkForbiddenScopeText(
      "docs/plans/V2-029/rogue-plan.md",
      ["## Verification Evidence", sentence].join("\n"),
    );

    assert.equal(
      checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === forbiddenClass),
      true,
      `${forbiddenClass}: ${JSON.stringify(checks, null, 2)}`,
    );
  }
});

test("forbidden scanner does not let proof or safe headings mask affirmative Phase 1 scope claims", () => {
  const cases = [
    ["frappe_erpnext_posnext", "Frappe is in Phase 1 scope."],
    ["connector_marketplace", "Connector marketplace is in Phase 1 scope."],
    ["local_agent_integration", "Local-agent integration is in Phase 1 scope."],
    ["pos_writeback", "POS writeback is in Phase 1 scope."],
    ["connector_marketplace", "Adapter registry is part of Phase 1."],
    ["frappe_erpnext_posnext", "Phase 1 scope includes ERPNext."],
    ["local_agent_integration", "Phase 1 uses local-agent integration."],
  ];

  for (const [forbiddenClass, sentence] of cases) {
    const headingChecks = gate.checkForbiddenScopeText(
      "docs/plans/V2-029/rogue-plan.md",
      ["## Verification Evidence", sentence].join("\n"),
    );
    assert.equal(
      headingChecks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === forbiddenClass),
      true,
      `heading ${forbiddenClass}: ${JSON.stringify(headingChecks, null, 2)}`,
    );

    const proofChecks = gate.checkForbiddenScopeText(
      "docs/plans/V2-029/rogue-plan.md",
      `Proof that ${sentence}`,
    );
    assert.equal(
      proofChecks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === forbiddenClass),
      true,
      `proof ${forbiddenClass}: ${JSON.stringify(proofChecks, null, 2)}`,
    );
  }
});

test("forbidden scanner allows gate requirements, fixtures, and deferred wrapped bullets", () => {
  const text = [
    "- [ ] Make the gate fail when active Phase 1 docs introduce AI direct publish, local-agent integration, POS writeback, Frappe, ERPNext, POSNext, live Tally, ODBC, voucher push, or ERP stock mutation.",
    "- [ ] Add authority matrix fixtures for Phase 2 POS writeback failure.",
    "- Live POS/ERP adapters, local agents, Tally writeback, PhonePe active payments,",
    "  platform admin, route optimization, and automatic reconciliation are outside Phase 1 unless a future accepted spec reopens them.",
  ].join("\n");

  const checks = gate.checkForbiddenScopeText("docs/plans/V2-032/safe-context.md", text);

  assert.equal(checks.every((check) => check.status !== "fail"), true, JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2));
});

test("forbidden scanner allows current V2-024 negative test requirements without masking active claims", async () => {
  const path = "docs/plans/V2-024/V2-024-02-domain-validation-and-guards.md";
  const text = await readFile(path, "utf8");
  const currentPlanChecks = gate.checkForbiddenScopeText(path, text);

  assert.equal(
    currentPlanChecks.some((check) => check.code === "SOURCE-TRUTH-FORBIDDEN-SCOPE" && check.status === "fail"),
    false,
    JSON.stringify(currentPlanChecks.filter((check) => check.status === "fail"), null, 2),
  );

  const root = join(tmpdir(), "zapna-source-truth-guardrail-negative-test-active-claim");
  await writeV2032Docs(root);
  const negativeTestRequirement = "- [ ] Add failing tests proving no global dedup, global merge, marketplace moderation, POS/ERP authority, AI direct publish, search authority, order lifecycle, payment, picker, or rider behavior is exposed from `internal/catalog`.";
  const activeClaimPath = "docs/plans/V2-024/negative-test-active-claim.md";
  await writeFileAt(root, activeClaimPath, `${negativeTestRequirement} Frappe is in Phase 1 scope.\n`);

  const activeClaimChecks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");
  assert.equal(
    activeClaimChecks.some((check) => check.code === "SOURCE-TRUTH-FORBIDDEN-SCOPE" && check.status === "fail" && check.metadata?.forbidden_class === "frappe_erpnext_posnext" && check.paths.includes(activeClaimPath)),
    true,
    JSON.stringify(activeClaimChecks.filter((check) => check.status === "fail"), null, 2),
  );

  const unsupportedActiveClaimPath = "docs/plans/V2-024/negative-test-unsupported-active-claim.md";
  await writeFileAt(root, unsupportedActiveClaimPath, `${negativeTestRequirement} Frappe is supported for Phase 1.\n`);

  const unsupportedActiveClaimChecks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");
  assert.equal(
    unsupportedActiveClaimChecks.some((check) => check.code === "SOURCE-TRUTH-FORBIDDEN-SCOPE" && check.status === "fail" && check.metadata?.forbidden_class === "frappe_erpnext_posnext" && check.paths.includes(unsupportedActiveClaimPath)),
    true,
    JSON.stringify(unsupportedActiveClaimChecks.filter((check) => check.status === "fail"), null, 2),
  );
});

test("forbidden scanner catches active forbidden claims in wrapped prose", () => {
  const cases = [
    ["ai_direct_publish", "Gemini may direct\npublish catalog rows during Phase 1."],
    ["connector_marketplace", "Connector\nmarketplace is required for Phase 1."],
    ["live_pos_checkout_authority", "Checkout may use live\nPOS checkout authority during Phase 1."],
    ["live_pos_checkout_authority", "- Checkout may use live\nPOS checkout authority during Phase 1."],
  ];

  for (const [forbiddenClass, text] of cases) {
    const checks = gate.checkForbiddenScopeText("docs/plans/V2-032/wrapped-active.md", text);

    assert.equal(
      checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === forbiddenClass),
      true,
      `${forbiddenClass}: ${JSON.stringify(checks, null, 2)}`,
    );
  }
});

test("forbidden scanner does not let proof or reviewer checklist mask planned forbidden Phase 1 work", () => {
  const cases = [
    ["frappe_erpnext_posnext", "Proof that we plan to implement Frappe in Phase 1."],
    ["connector_marketplace", "Proof that we plan to implement connector marketplace in Phase 1."],
    ["local_agent_integration", "Reviewer checklist: we plan to implement local-agent integration in Phase 1."],
    ["pos_writeback", "Review checklist: the store plans to enable POS writeback during Phase 1."],
    ["connector_marketplace", "Proof that we will implement connector marketplace in Phase 1."],
    ["local_agent_integration", "Reviewer checklist: Phase 1 will implement local-agent integration."],
    ["pos_writeback", "Proof that we are enabling POS writeback in Phase 1."],
    ["frappe_erpnext_posnext", "Proof that we are implementing Frappe in Phase 1."],
    ["connector_marketplace", "Reviewer checklist: Phase 1 is enabling connector marketplace."],
    ["connector_marketplace", "Proof that connector marketplace is being enabled in Phase 1."],
    ["local_agent_integration", "Reviewer checklist: local-agent integration is being enabled in Phase 1."],
    ["pos_writeback", "Proof that POS writeback is being enabled in Phase 1."],
    ["frappe_erpnext_posnext", "Proof that Frappe is being implemented in Phase 1."],
  ];

  for (const [forbiddenClass, text] of cases) {
    const checks = gate.checkForbiddenScopeText("docs/plans/V2-032/reviewer-checklist.md", text);

    assert.equal(
      checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === forbiddenClass),
      true,
      `${forbiddenClass}: ${JSON.stringify(checks, null, 2)}`,
    );
  }
});

test("forbidden scanner does not let proof or safe headings mask needed forbidden Phase 1 work", () => {
  const cases = [
    ["frappe_erpnext_posnext", "Proof that Phase 1 needs Frappe support."],
    ["frappe_erpnext_posnext", "Proof that Frappe is needed for Phase 1."],
    ["local_agent_integration", "Reviewer checklist: Phase 1 needs local-agent integration."],
    ["live_pos_checkout_authority", "Proof that we need live POS checkout authority in Phase 1."],
    ["live_pos_checkout_authority", "## Verification Evidence\nPhase 1 needs live POS checkout authority."],
  ];

  for (const [forbiddenClass, text] of cases) {
    const checks = gate.checkForbiddenScopeText("docs/plans/V2-032/reviewer-checklist.md", text);

    assert.equal(
      checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === forbiddenClass),
      true,
      `${forbiddenClass}: ${JSON.stringify(checks, null, 2)}`,
    );
  }
});

test("forbidden scanner catches public ERP endpoints as forbidden Phase 1 scope", () => {
  const checks = gate.checkForbiddenScopeText(
    "docs/plans/V2-032/reviewer-checklist.md",
    "Phase 1 includes public ERP endpoints.",
  );

  assert.equal(
    checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === "public_erp_endpoints"),
    true,
    JSON.stringify(checks, null, 2),
  );
});

test("forbidden scanner catches active live POS checkout source variants", () => {
  const cases = [
    "Reviewer checklist: Phase 1 will use live POS as the checkout source.",
    "## Verification Evidence\nPhase 1 will route checkout through live POS.",
    "Proof that Phase 1 relies on live POS for checkout.",
    "Phase 1 checkout source is live POS.",
    "Phase 1 routes checkout through live POS.",
    "Phase 1 needs live POS checkout source.",
    "Phase 1 depends on live ERP checkout.",
    "Live POS checkout source is required for Phase 1.",
    "Live POS checkout route is required for Phase 1.",
    "Live POS checkout dependency is needed for Phase 1.",
    "Proof that Phase 1 requires live POS route for checkout.",
    "Phase 1 requires live POS source for checkout.",
    "## Verification Evidence\nPhase 1 needs live ERP route for checkout.",
    "Phase 1 live POS checkout source is in scope.",
    "Phase 1 includes live POS checkout source.",
    "Phase 1 live ERP checkout is in scope.",
    "Phase 1 includes live ERP checkout.",
    "Phase 1 source for checkout is live POS.",
    "Phase 1 route for checkout is live POS.",
    "Phase 1 dependency for checkout is live POS.",
    "Phase 1 checkout route is live POS.",
    "Phase 1 checkout dependency is live POS.",
    "Phase 1 checkout authority comes from live POS.",
    "Phase 1 checkout relies on live POS API exposed publicly.",
    "Phase 1 live POS checkout source is required for checkout.",
    "Phase 1 live POS checkout route is needed for checkout.",
    "Phase 1 live ERP checkout dependency is essential for checkout.",
  ];

  for (const text of cases) {
    const checks = gate.checkForbiddenScopeText("docs/plans/V2-032/reviewer-checklist.md", text);

    assert.equal(
      checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === "live_pos_checkout_authority"),
      true,
      JSON.stringify(checks, null, 2),
    );
  }
});

test("forbidden scanner catches public ERP exposure and access variants", () => {
  const cases = [
    "Reviewer checklist: Phase 1 publicly exposes ERP endpoints.",
    "## Verification Evidence\nPhase 1 exposes ERP endpoints to the public.",
    "Reviewer checklist: Phase 1 allows public ERP access.",
    "Phase 1 requires public ERP exposure.",
    "Phase 1 grants public ERP access.",
    "Phase 1 needs public ERP access.",
    "Public ERP access is required for Phase 1.",
    "Public ERP access is needed for Phase 1.",
    "Public ERP exposure is required for Phase 1.",
    "Phase 1 depends on public ERP access for checkout.",
    "Phase 1 relies on public ERP exposure for checkout.",
    "## Verification Evidence\nPhase 1 depends on public ERP access for checkout.",
    "Phase 1 public ERP exposure is in scope.",
    "Phase 1 includes public ERP exposure.",
    "Phase 1 public ERP access is in scope.",
    "Phase 1 includes public ERP access.",
    "Phase 1 access for public ERP is required.",
    "Phase 1 exposure for public ERP is required.",
    "Phase 1 access for public ERP checkout is required.",
    "Phase 1 exposure for public ERP checkout is required.",
    "Phase 1 access for public ERP is in scope.",
    "Phase 1 access to public ERP is required.",
    "Phase 1 public ERP access through checkout.",
    "Phase 1 public ERP exposure through checkout.",
    "ERP endpoints are public.",
    "ERP endpoints are publicly exposed.",
    "Public access to ERP endpoints is required for Phase 1.",
    "ERP access is public in Phase 1.",
    "ERP exposure is public in Phase 1.",
    "Phase 1 ERP endpoints are exposed publicly.",
    "Phase 1 public-facing ERP APIs are in scope.",
    "Phase 1 ERP API is publicly accessible.",
    "Phase 1 requires public-facing ERP API.",
    "Public-facing ERP API is required for Phase 1.",
    "Phase 1 public ERP access is required for checkout.",
    "Phase 1 public ERP exposure is needed for checkout.",
    "Phase 1 public-facing ERP APIs are required for checkout.",
    "Phase 1 public-facing ERP API is needed for checkout.",
    "Phase 1 public-facing ERP access is required for checkout.",
    "Phase 1 public-facing ERP exposure is needed for checkout.",
  ];

  for (const text of cases) {
    const checks = gate.checkForbiddenScopeText("docs/plans/V2-032/reviewer-checklist.md", text);

    assert.equal(
      checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === "public_erp_endpoints"),
      true,
      JSON.stringify(checks, null, 2),
    );
  }
});

test("forbidden scanner does not let proof or safe headings mask required forbidden Phase 1 work", () => {
  const cases = [
    ["frappe_erpnext_posnext", "Proof that we require Frappe in Phase 1."],
    ["frappe_erpnext_posnext", "Proof that Frappe is necessary for Phase 1."],
    ["frappe_erpnext_posnext", "## Verification Evidence\nProof that Frappe is required for Phase 1."],
    ["public_erp_endpoints", "Proof that public ERP endpoints are necessary for Phase 1."],
    ["public_erp_endpoints", "Reviewer checklist: public ERP endpoints are essential for Phase 1."],
  ];

  for (const [forbiddenClass, text] of cases) {
    const checks = gate.checkForbiddenScopeText("docs/plans/V2-032/reviewer-checklist.md", text);

    assert.equal(
      checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === forbiddenClass),
      true,
      `${forbiddenClass}: ${JSON.stringify(checks, null, 2)}`,
    );
  }
});

test("forbidden scanner does not let safe sections split required forbidden Phase 1 work across bullets", () => {
  const cases = [
    [
      "public_erp_endpoints",
      [
        "## Review Checklist",
        "- Public ERP endpoints",
        "- are necessary for Phase 1",
      ].join("\n"),
    ],
    [
      "frappe_erpnext_posnext",
      [
        "## Verification Evidence",
        "- Frappe",
        "- is essential for Phase 1",
      ].join("\n"),
    ],
    [
      "live_pos_checkout_authority",
      [
        "## Verification Evidence",
        "- live POS checkout authority",
        "- is required for Phase 1",
      ].join("\n"),
    ],
    [
      "live_pos_checkout_authority",
      [
        "## Verification Evidence",
        "- Phase 1",
        "- routes checkout",
        "- through live",
        "- POS",
      ].join("\n"),
    ],
    [
      "public_erp_endpoints",
      [
        "## Verification Evidence",
        "- Public ERP",
        "- access",
        "- is required",
        "- for Phase 1",
      ].join("\n"),
    ],
    [
      "live_pos_checkout_authority",
      [
        "## Verification Evidence",
        "- Phase 1",
        "",
        "- checkout",
        "",
        "- uses live",
        "",
        "- POS authority",
      ].join("\n"),
    ],
    [
      "live_pos_checkout_authority",
      [
        "## Verification Evidence",
        "- Phase 1 live",
        "",
        "- POS checkout",
        "",
        "- source is in",
        "",
        "- scope",
      ].join("\n"),
    ],
    [
      "public_erp_endpoints",
      [
        "## Verification Evidence",
        "- Phase 1",
        "",
        "- public ERP",
        "",
        "- access is in",
        "",
        "- scope",
      ].join("\n"),
    ],
  ];

  for (const [forbiddenClass, text] of cases) {
    const checks = gate.checkForbiddenScopeText("docs/plans/V2-032/reviewer-checklist.md", text);

    assert.equal(
      checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === forbiddenClass),
      true,
      `${forbiddenClass}: ${JSON.stringify(checks, null, 2)}`,
    );
  }
});

test("forbidden scanner allows explicit exclusions and deferred POS evidence", () => {
  const text = [
    "Phase 1 excludes:",
    "",
    "- Marketplace discovery, live POS lookup, POS writeback, and generic BYO ERP behavior.",
    "",
    "- Integration tests proving checkout uses published catalog/stock, not pending import or POS state.",
    "",
    "| Phase 2 POS writeback fails after a Zapna order succeeds | Customer app continues to show Zapna order state. POS writeback is not a Phase 1 app dependency. |",
    "",
    "### Store asks for POS writeback before launch",
    "",
    "Phase 1 proceeds without it. The absence of writeback cannot block checkout.",
    "",
    "## Future Features Retained Out Of Phase 1",
    "",
    "Retained but out of Phase 1:",
    "",
    "- Offline checkout, offline payment, local stock reservation, live POS checkout",
    "  authority, and POS writeback.",
    "",
    "Forbidden transitions:",
    "",
    "- Inventory adjustment, stock correction, or POS writeback.",
    "",
    "Proof that we are enabling POS writeback in Phase 2.",
    "",
    "Reviewer checklist: Phase 2 is enabling connector marketplace.",
    "",
    "Proof that we are implementing Frappe after Phase 1.",
    "",
    "Phase 2 is enabling local-agent integration; Phase 1 excludes it.",
    "",
    "Proof that connector marketplace is being enabled in Phase 2.",
    "",
    "Proof that Frappe is being implemented after Phase 1.",
    "",
    "### POS writeback is requested through the transport",
    "",
    "V2-034 cannot authorize it. Writeback requires a separate future accepted spec.",
    "",
    "### Zapna order succeeds but POS writeback fails",
    "",
    "That is outside V2-036. The Zapna order remains canonical.",
    "",
    "Future writeback must use a deterministic command id.",
  ].join("\n");

  const checks = gate.checkForbiddenScopeText("docs/specs/V2-010-customer-expo-app-foundation.md", text);

  assert.equal(checks.every((check) => check.status !== "fail"), true, JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2));
});

test("forbidden scanner allows neutral historical platform comparisons", () => {
  const checks = gate.checkForbiddenScopeText(
    "docs/release/production-readiness/v2-032/reviews/backlog.md",
    "The release notes mention ERPNext as a related platform in a historical comparison.",
  );

  assert.equal(
    checks.every((check) => check.status !== "fail"),
    true,
    JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2),
  );
});

test("collector validates V2-032 authority docs and privacy scans", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-pass");
  await writeV2032Docs(root);

  const checks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");

  assert.equal(checks.every((check) => check.status !== "fail"), true, JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2));
  assert.equal(checks.some((check) => check.code === "SOURCE-TRUTH-AUTHORITY-PHRASE" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "SOURCE-TRUTH-FORBIDDEN-SCOPE" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "SOURCE-TRUTH-PRIVACY-SCAN" && check.status === "pass"), true);
});

test("collector fails when required authority wording drifts", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-authority-fail");
  await writeV2032Docs(root, {
    "docs/specs/V2-035-byo-erp-gemini-mapping-pipeline-sub-project-d.md": "Gemini output can update listings directly.",
  });

  const checks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");

  assert.equal(checks.some((check) => check.code === "SOURCE-TRUTH-AUTHORITY-PHRASE" && check.status === "fail" && check.paths.includes("docs/specs/V2-035-byo-erp-gemini-mapping-pipeline-sub-project-d.md")), true);
});

test("collector scans active Phase 1 plan directories outside V2-032", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-plan-scope-fail");
  await writeV2032Docs(root);
  await writeFileAt(root, "docs/plans/V2-029/rogue-plan.md", "Phase 1 checkout may use live POS checkout authority today.\n");
  await writeFileAt(root, "docs/plans/phase1-stock-import-catalog/bad-plan.md", "Checkout may use live POS checkout authority during imports.\n");

  const checks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");

  assert.equal(checks.some((check) => check.code === "SOURCE-TRUTH-FORBIDDEN-SCOPE" && check.status === "fail" && check.paths.includes("docs/plans/V2-029/rogue-plan.md")), true, JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2));
  assert.equal(checks.some((check) => check.code === "SOURCE-TRUTH-FORBIDDEN-SCOPE" && check.status === "fail" && check.paths.includes("docs/plans/phase1-stock-import-catalog/bad-plan.md")), true, JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2));
});

test("collector scans V2-032 foundation plan references for forbidden scope", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-foundation-plan-fail");
  await writeV2032Docs(root);
  const cases = [
    ["docs/plans/V2-004/rogue-foundation.md", "Phase 1 checkout may use live POS checkout authority today."],
    ["docs/plans/V2-026/rogue-release.md", "Connector marketplace is in Phase 1 scope."],
    ["docs/plans/V2-048-feature-flags-kill-switches/rogue-flags.md", "AI direct publish is required for Phase 1."],
    ["docs/plans/V2-050/rogue-api.md", "POS writeback is required for Phase 1."],
  ];
  for (const [path, text] of cases) {
    await writeFileAt(root, path, `${text}\n`);
  }

  const checks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");

  for (const [path] of cases) {
    assert.equal(
      checks.some((check) => check.code === "SOURCE-TRUTH-FORBIDDEN-SCOPE" && check.status === "fail" && check.paths.includes(path)),
      true,
      `${path}: ${JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2)}`,
    );
  }
});

test("collector scans active Phase 1 specs outside the authority input set for forbidden scope", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-active-spec-fail");
  await writeV2032Docs(root);
  const path = "docs/specs/V2-010-customer-expo-app-foundation.md";
  await writeFileAt(root, path, "Phase 1 checkout may use live POS checkout authority today.\n");

  const checks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");

  assert.equal(
    checks.some((check) => check.code === "SOURCE-TRUTH-FORBIDDEN-SCOPE" && check.status === "fail" && check.paths.includes(path)),
    true,
    JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2),
  );
});

test("collector does not scan future-only specs outside the active Phase 1 spec surface", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-future-spec-pass");
  await writeV2032Docs(root);
  const path = "docs/specs/V2-999-future-agent.md";
  await writeFileAt(root, path, "Phase 2 local-agent integration is available only if a future accepted spec reopens it.\n");

  const checks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");
  const checkedFiles = checks.find((check) => check.code === "SOURCE-TRUTH-CHECKED-FILES")?.metadata?.checked_files ?? [];

  assert.equal(
    checks.some((check) => check.code === "SOURCE-TRUTH-FORBIDDEN-SCOPE" && check.status === "fail" && check.paths.includes(path)),
    false,
    JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2),
  );
  assert.equal(checkedFiles.includes(path), false, JSON.stringify(checkedFiles, null, 2));
});

test("collector scans V2-032 release evidence for forbidden scope", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-release-scope-fail");
  await writeV2032Docs(root);
  const path = "docs/release/production-readiness/v2-032/reviewer-packet.md";
  await writeFileAt(root, path, "Phase 1 checkout may use live POS checkout authority today.\n");

  const checks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");

  assert.equal(
    checks.some((check) => check.code === "SOURCE-TRUTH-FORBIDDEN-SCOPE" && check.status === "fail" && check.paths.includes(path)),
    true,
    JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2),
  );
});

test("collector scans V2-032 JSON release evidence for forbidden scope", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-release-json-scope-fail");
  await writeV2032Docs(root);
  const path = "docs/release/production-readiness/v2-032/report.json";
  await writeFileAt(root, path, JSON.stringify({ summary: "Connector marketplace is in Phase 1 scope." }));

  const checks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");

  assert.equal(
    checks.some((check) => check.code === "SOURCE-TRUTH-FORBIDDEN-SCOPE" && check.status === "fail" && check.paths.includes(path)),
    true,
    JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2),
  );
});

test("collector ignores forbidden-scope metadata in BOM-prefixed gate output JSON", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-bom-gate-output");
  await writeV2032Docs(root);
  const path = "docs/release/production-readiness/v2-032/evidence/source-truth-forbidden-scope.json";
  await writeFileAt(root, path, `\uFEFF${JSON.stringify({
    schema_version: "gate-output.v1",
    gate: "source-truth:forbidden-scope",
    status: "pass",
    result: "passed",
    summary: { passed: 1, failed: 0, warnings: 0 },
    checks: [{
      code: "SOURCE-TRUTH-FORBIDDEN-SCOPE",
      status: "pass",
      message: "release evidence contains no active forbidden scope",
      metadata: {
        forbidden_phrase_classes: [
          "live POS checkout authority",
          "connector marketplace",
          "AI direct-publish",
        ],
      },
    }],
  })}`);

  const checks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");

  assert.equal(
    checks.some((check) => check.code === "SOURCE-TRUTH-FORBIDDEN-SCOPE" && check.status === "fail" && check.paths.includes(path)),
    false,
    JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2),
  );
});

test("collector fails privacy scan without echoing sensitive values", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-privacy-fail");
  await writeV2032Docs(root);
  await writeFileAt(root, "docs/release/production-readiness/v2-032/report.md", [
    "raw prompt: map this row",
    "support phone: 9876543210",
    "formatted support phone: 98765 43210",
    "formatted country support phone: +91 98765 43210",
    "customer email: pilot.customer@example.com",
    "signed URL: https://storage.example.invalid/upload?X-Amz-Signature=abcdef",
    "payment id: pay_1234567890",
  ].join("\n"));

  const checks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");
  const failedPrivacy = checks.filter((check) => check.code === "SOURCE-TRUTH-PRIVACY-SCAN" && check.status === "fail");

  assert.equal(failedPrivacy.length > 0, true);
  assert.equal(failedPrivacy.some((check) => check.metadata?.privacy_scan_classes?.includes("phone_number")), true, JSON.stringify(failedPrivacy, null, 2));
  assert.equal(JSON.stringify(failedPrivacy).includes("9876543210"), false);
  assert.equal(JSON.stringify(failedPrivacy).includes("pilot.customer@example.com"), false);
  assert.equal(JSON.stringify(failedPrivacy).includes("pay_1234567890"), false);
});

test("collector privacy scan allows safe order references", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-order-ref-pass");
  await writeV2032Docs(root);
  await writeFileAt(root, "docs/release/production-readiness/v2-032/report.md", "safe_ref: order_12345678\n");

  const checks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");
  const failedPrivacy = checks.filter((check) => check.code === "SOURCE-TRUTH-PRIVACY-SCAN" && check.status === "fail");

  assert.equal(failedPrivacy.length, 0, JSON.stringify(failedPrivacy, null, 2));
});

test("collector privacy scan rejects raw UPI and VPA handles without echoing them", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-vpa-fail");
  await writeV2032Docs(root);
  await writeFileAt(root, "docs/release/production-readiness/v2-032/report.md", [
    "primary_vpa: abc@upi",
    "fallback_vpa: name@okicici",
  ].join("\n"));

  const checks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");
  const failedPrivacy = checks.filter((check) => check.code === "SOURCE-TRUTH-PRIVACY-SCAN" && check.status === "fail");

  assert.equal(failedPrivacy.length > 0, true);
  assert.equal(failedPrivacy.some((check) => check.metadata?.privacy_scan_classes?.includes("payment_identifier")), true, JSON.stringify(failedPrivacy, null, 2));
  assert.equal(JSON.stringify(failedPrivacy).includes("abc@upi"), false);
  assert.equal(JSON.stringify(failedPrivacy).includes("name@okicici"), false);
});

test("collector privacy scan rejects bank-suffix VPA handles without echoing them", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-vpa-bank-suffix-fail");
  await writeV2032Docs(root);
  await writeFileAt(root, "docs/release/production-readiness/v2-032/report.md", [
    "primary_vpa: user@icici",
    "backup_vpa: user@hdfcbank",
  ].join("\n"));

  const checks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");
  const failedPrivacy = checks.filter((check) => check.code === "SOURCE-TRUTH-PRIVACY-SCAN" && check.status === "fail");

  assert.equal(failedPrivacy.length > 0, true);
  assert.equal(failedPrivacy.some((check) => check.metadata?.privacy_scan_classes?.includes("payment_identifier")), true, JSON.stringify(failedPrivacy, null, 2));
  assert.equal(JSON.stringify(failedPrivacy).includes("user@icici"), false);
  assert.equal(JSON.stringify(failedPrivacy).includes("user@hdfcbank"), false);
});

test("collector privacy scan rejects extended bank-suffix VPA handles without echoing them", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-vpa-extended-bank-suffix-fail");
  await writeV2032Docs(root);
  await writeFileAt(root, "docs/release/production-readiness/v2-032/report.md", "settlement_vpa: user@unionbank\n");

  const checks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");
  const failedPrivacy = checks.filter((check) => check.code === "SOURCE-TRUTH-PRIVACY-SCAN" && check.status === "fail");

  assert.equal(failedPrivacy.length > 0, true);
  assert.equal(failedPrivacy.some((check) => check.metadata?.privacy_scan_classes?.includes("payment_identifier")), true, JSON.stringify(failedPrivacy, null, 2));
  assert.equal(JSON.stringify(failedPrivacy).includes("user@unionbank"), false);
});

test("collector privacy scan rejects Indian identity and tax identifiers without echoing them", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-india-id-fail");
  await writeV2032Docs(root);
  await writeFileAt(root, "docs/release/production-readiness/v2-032/report.md", [
    "aadhaar_ref: 1234 5678 9012",
    "aadhaar_hyphen_ref: 1234-5678-9012",
    "pan_ref: ABCDE1234F",
    "pan_lower_ref: abcde1234f",
    "gstin_ref: 29ABCDE1234F1Z5",
    "gstin_lower_ref: 29abcde1234f1z5",
  ].join("\n"));

  const checks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");
  const failedPrivacy = checks.filter((check) => check.code === "SOURCE-TRUTH-PRIVACY-SCAN" && check.status === "fail");

  assert.equal(failedPrivacy.length > 0, true);
  assert.equal(failedPrivacy.some((check) => check.metadata?.privacy_scan_classes?.includes("india_identity_identifier")), true, JSON.stringify(failedPrivacy, null, 2));
  assert.equal(JSON.stringify(failedPrivacy).includes("1234 5678 9012"), false);
  assert.equal(JSON.stringify(failedPrivacy).includes("1234-5678-9012"), false);
  assert.equal(JSON.stringify(failedPrivacy).includes("ABCDE1234F"), false);
  assert.equal(JSON.stringify(failedPrivacy).includes("abcde1234f"), false);
  assert.equal(JSON.stringify(failedPrivacy).includes("29ABCDE1234F1Z5"), false);
  assert.equal(JSON.stringify(failedPrivacy).includes("29abcde1234f1z5"), false);
});

test("collector privacy scan rejects formatted-only Indian identifiers and phone numbers", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-formatted-india-id-fail");
  await writeV2032Docs(root);
  await writeFileAt(root, "docs/release/production-readiness/v2-032/report.md", [
    "aadhaar_hyphen_ref: 1234-5678-9012",
    "pan_lower_ref: abcde1234f",
    "gstin_lower_ref: 29abcde1234f1z5",
    "support_phone_spaced: 98765 43210",
    "support_phone_country_spaced: +91 98765 43210",
  ].join("\n"));

  const checks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");
  const failedPrivacy = checks.filter((check) => check.code === "SOURCE-TRUTH-PRIVACY-SCAN" && check.status === "fail");

  assert.equal(failedPrivacy.length > 0, true);
  assert.equal(failedPrivacy.some((check) => check.metadata?.privacy_scan_classes?.includes("india_identity_identifier")), true, JSON.stringify(failedPrivacy, null, 2));
  assert.equal(failedPrivacy.some((check) => check.metadata?.privacy_scan_classes?.includes("phone_number")), true, JSON.stringify(failedPrivacy, null, 2));
  assert.equal(JSON.stringify(failedPrivacy).includes("1234-5678-9012"), false);
  assert.equal(JSON.stringify(failedPrivacy).includes("abcde1234f"), false);
  assert.equal(JSON.stringify(failedPrivacy).includes("29abcde1234f1z5"), false);
  assert.equal(JSON.stringify(failedPrivacy).includes("98765 43210"), false);
  assert.equal(JSON.stringify(failedPrivacy).includes("+91 98765 43210"), false);
});

test("collector privacy scan rejects leading-zero Indian mobile formats", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-leading-zero-phone-fail");
  await writeV2032Docs(root);
  await writeFileAt(root, "docs/release/production-readiness/v2-032/report.md", [
    "phone_trunk: 09876543210",
    "phone_country_no_plus: 0919876543210",
    "phone_country_hyphen_zero: +91-09876543210",
    "phone_country_space_zero: +91 09876543210",
  ].join("\n"));

  const checks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");
  const failedPrivacy = checks.filter((check) => check.code === "SOURCE-TRUTH-PRIVACY-SCAN" && check.status === "fail");

  assert.equal(failedPrivacy.length > 0, true);
  assert.equal(failedPrivacy.some((check) => check.metadata?.privacy_scan_classes?.includes("phone_number")), true, JSON.stringify(failedPrivacy, null, 2));
  assert.equal(JSON.stringify(failedPrivacy).includes("09876543210"), false);
  assert.equal(JSON.stringify(failedPrivacy).includes("0919876543210"), false);
  assert.equal(JSON.stringify(failedPrivacy).includes("+91-09876543210"), false);
  assert.equal(JSON.stringify(failedPrivacy).includes("+91 09876543210"), false);
});

test("collector privacy scan allows review prose about UPI and VPA handle classes", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-vpa-prose-pass");
  await writeV2032Docs(root);
  await writeFileAt(
    root,
    "docs/release/production-readiness/v2-032/reviews/backlog.md",
    "Privacy scan blocks raw UPI/VPA handle-shaped payment identifiers without storing examples.\n",
  );

  const checks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");
  const failedPrivacy = checks.filter((check) => check.code === "SOURCE-TRUTH-PRIVACY-SCAN" && check.status === "fail");

  assert.equal(failedPrivacy.length, 0, JSON.stringify(failedPrivacy, null, 2));
});

test("collector privacy scan does not treat review prose as a postal address", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-review-prose-pass");
  await writeV2032Docs(root);
  await writeFileAt(root, "docs/release/production-readiness/v2-032/reviews/backlog.md", "Finding 1: broader active Phase 1 spec surface the slice claims to guard.\n");

  const checks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");
  const failedPrivacy = checks.filter((check) => check.code === "SOURCE-TRUTH-PRIVACY-SCAN" && check.status === "fail");

  assert.equal(failedPrivacy.length, 0, JSON.stringify(failedPrivacy, null, 2));
});

test("collector requires canonical source_truth flags and tombstoned legacy byo_erp flags", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-flags-pass");
  await writeV2032Docs(root);
  await writeFileAt(root, "specs/_feature_flag_registry.md", [
    "| Flag | Owner | Notes | Status |",
    "|---|---|---|---|",
    "| source_truth.guardrail_checks.enabled | V2-032 | default on in tests/staging; enables explicit guardrail assertion checks; no bypass flag exists | phase1_default_on_test_staging |",
    "| source_truth.import_emergency_pause | V2-032 | default off; emergency pause stops new upload/parse/map/approve/apply actions while preserving published reads, audit, support diagnostics, and repair paths; no bypass flag exists | phase1_default_off_implementation |",
    "| source_truth.diagnostics.enabled | V2-032 | default off; enables case-bound safe support diagnostics only; no bypass flag exists | phase1_default_off_implementation |",
    "| byo_erp.emergency_pause | V2-032 | tombstoned legacy name; must not be read by active V2-032 runtime; migrate to source_truth.import_emergency_pause | migration_rejection_only |",
  ].join("\n"));

  const checks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");

  assert.equal(checks.some((check) => check.code === "SOURCE-TRUTH-FLAG-REGISTRY" && check.status === "pass"), true, JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2));
  assert.equal(checks.every((check) => check.status !== "fail"), true, JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2));
});

test("collector rejects active legacy byo_erp source-truth flag rows", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-flags-fail");
  await writeV2032Docs(root);
  await writeFileAt(root, "specs/_feature_flag_registry.md", [
    "| Flag | Owner | Notes | Status |",
    "|---|---|---|---|",
    "| source_truth.guardrail_checks.enabled | V2-032 | default on in tests/staging; enables explicit guardrail assertion checks; no bypass flag exists | phase1_default_on_test_staging |",
    "| source_truth.import_emergency_pause | V2-032 | default off; emergency pause stops new upload/parse/map/approve/apply actions while preserving published reads, audit, support diagnostics, and repair paths; no bypass flag exists | phase1_default_off_implementation |",
    "| source_truth.diagnostics.enabled | V2-032 | default off; enables case-bound safe support diagnostics only; no bypass flag exists | phase1_default_off_implementation |",
    "| byo_erp.emergency_pause | V2-032 | default false; active pause flag for BYO tenants | phase1_default_off_implementation |",
  ].join("\n"));

  const checks = await gate.collectSourceTruthGuardrailChecks(root, "V2-032");

  assert.equal(checks.some((check) => check.code === "SOURCE-TRUTH-FLAG-REGISTRY" && check.status === "fail"), true, JSON.stringify(checks, null, 2));
});

test("package.json exposes the production readiness guardrail command", async () => {
  const pkg = JSON.parse(await readFile("package.json", "utf8"));

  assert.equal(pkg.scripts["source-truth:guardrail"], "node --experimental-strip-types scripts/repo/source-truth-guardrail-gate.ts");
});

test("CLI emits JSON gate output for V2-032", async () => {
  const root = join(tmpdir(), "zapna-source-truth-guardrail-cli-pass");
  await writeV2032Docs(root);

  const { stdout } = await execFileAsync(process.execPath, [
    "--experimental-strip-types",
    gateCliPath,
    "--spec",
    "V2-032",
    "--report",
    "json",
  ], { cwd: root });
  const output = JSON.parse(stdout);

  assert.equal(output.schema_version, "gate-output.v1");
  assert.equal(output.gate, "source-truth:guardrail");
  assert.equal(output.status, "pass");
  assert.equal(output.summary.failed, 0);
});

async function writeV2032Docs(root, overrides = {}) {
  const docs = {
    "docs/specs/00-phase1-workflow-map.md": "Zapna published catalog and stock are the online commerce authority after V2-025 approved apply into V2-024. Uploads, parser rows, Gemini suggestions, POS files, search projections, app caches, and notification hints are not authority. Checkout revalidates V2-024 authority instead of trusting search, client cache, upload data, POS files, or AI output.",
    "docs/specs/V2-029-upload-service.md": "V2-029 stores upload metadata and hands safe upload references to V2-033 parsing and V2-025 publish review. V2-029 does not parse stock rows, map columns, approve catalog changes, or publish listings. Customer orders while upload is pending: checkout uses already published V2-024 catalog and stock.",
    "docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md": "V2-033 does not publish catalog records and does not connect to any external POS or ERP. staged does not mean approved. Customer orders during parsing: checkout uses current published V2-024 records only; staged rows are invisible to customers.",
    "docs/specs/V2-035-byo-erp-gemini-mapping-pipeline-sub-project-d.md": "Gemini output is never source of truth. Operator/backend approval through V2-025 is the only path to publish catalog, price, or stock changes. Customer orders while mapping is under review: checkout uses already published V2-024 data; pending suggestions are invisible.",
    "docs/specs/V2-025-catalog-ingestion-moderation-and-dedup.md": "V2-025 is the only Phase 1 publish gate. AI suggestions, parser output, source files, and POS data cannot publish without this pipeline. Only applied rows are customer-visible through V2-024. approved is not customer-visible until apply commits.",
    "docs/specs/V2-024-universal-catalog-data-model.md": "Zapna published catalog and stock are the checkout authority for Phase 1. Pending uploads, staged rows, POS files, Gemini suggestions, search documents, and client caches are not checkout authority. Checkout snapshots are created from published Zapna records only.",
    "docs/specs/V2-032-byo-erp-integration-foundation-external-system-of-record-mode.md": "In Phase 1, uploaded stock data is import evidence. After approval and publish, Zapna is the online source of truth. Require checkout to use Zapna published catalog and stock only. Pending uploads, staged rows, and AI suggestions are never customer checkout authority.",
  };
  for (const [path, text] of Object.entries({ ...docs, ...overrides })) {
    await writeFileAt(root, path, `${text}\nOut of scope: live POS checkout authority, local-agent integration, connector marketplace, POS writeback, Frappe, ERPNext, POSNext, live Tally, ODBC, voucher push, ERP stock mutation, and AI direct publish.\n`);
  }
  await writeFileAt(root, "specs/_feature_flag_registry.md", [
    "| Flag | Owner | Notes | Status |",
    "|---|---|---|---|",
    "| source_truth.guardrail_checks.enabled | V2-032 | default on in tests/staging; enables explicit guardrail assertion checks; no bypass flag exists | phase1_default_on_test_staging |",
    "| source_truth.import_emergency_pause | V2-032 | default off; emergency pause stops new upload/parse/map/approve/apply actions while preserving published reads, audit, support diagnostics, and repair paths; no bypass flag exists | phase1_default_off_implementation |",
    "| source_truth.diagnostics.enabled | V2-032 | default off; enables case-bound safe support diagnostics only; no bypass flag exists | phase1_default_off_implementation |",
    "| byo_erp.emergency_pause | V2-032 | tombstoned legacy name; must not be read by active V2-032 runtime; migrate to source_truth.import_emergency_pause | migration_rejection_only |",
  ].join("\n"));
}

async function writeFileAt(root, path, content) {
  const fullPath = join(root, path);
  await mkdir(join(fullPath, ".."), { recursive: true });
  await writeFile(fullPath, content);
}
