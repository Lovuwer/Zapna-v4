import assert from "node:assert/strict";
import { mkdir, mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import path from "node:path";
import { test } from "node:test";
import { Agent } from "undici";
import {
  AndroidHTTPBridge,
  safeBridgeExchange,
  safeBridgeFailure,
} from "./android-bridge.mjs";
import {
  agentDeviceInvocation,
  androidAgentDeviceTarget,
  AndroidGoldenDriver,
  expoDevServerArguments,
  prewarmExpoBundle,
  expoDevServerProcess,
  safeStepDescription,
  safeUIFailureCode,
} from "./android.mjs";
import { rateLimitDelayMs, safeProblemMessage } from "./http.mjs";
import { HumanInputRequired } from "./prompt.mjs";
import { SecretStore } from "./secret-store.mjs";
import {
  buildReviewBatch,
  catalogApprovalEvidenceRef,
  catalogPublicationResumeAction,
  checkoutQuoteRefreshRequired,
  customerAddressFormRoute,
  customerCODAndroidSteps,
  customerCartAndroidSteps,
  customerCartReplaceBody,
  customerCartReplacePlanBody,
  demoImmediateWindowPlan,
  demoImmediateWindowPlanUsable,
  executeAndroidWhenInputReady,
  fulfilmentTemplateServiceDate,
  listingNeedsUnhide,
  mappingSuggestionDecision,
  minimumWholePackCartPlan,
  minimumWholePackCartQuantity,
  operatorFulfilmentTemplateItems,
  pickerFulfilmentAndroidSteps,
  pickerDeferredWindowRecoveryRequired,
  readCatalogPreview,
  readTrustedCatalogValidationRows,
  recentSessionRefreshRequired,
  safeUploadTransferDiagnostic,
  sendOTPWhenInputReady,
  selectImmediatePickingWindow,
  riderDeliveryAndroidSteps,
  staffSessionRefreshRequired,
  subtractFixedQuantity,
  terminalSuccess,
  uploadProductImage,
  withRecentOwnerSessionRetry,
} from "./operations.mjs";
import { assertSafeRecord, safeError } from "./redaction.mjs";
import { goldenHelp, loadConfig, parseCommonArgs } from "./config.mjs";
import { disposableResourceNames } from "./local-postgres.mjs";
import { bootstrapGolden, checkGolden, runGolden } from "./runner.mjs";
import {
  ensurePrivateRoot,
  loadRun,
  markStagePassed,
  migrateRun,
  newRun,
  runtimeIdentity,
  saveRun,
} from "./state.mjs";
import { GOLDEN_STAGES } from "./stages.mjs";
import { RetainedWorker } from "./worker.mjs";
import { buildFastSteps } from "./verify-fast.mjs";

const runtime = {
  image_digest: `sha256:${"1".repeat(64)}`,
  migration_head: "202608130034_phase1_golden.sql",
  configuration_digest: `sha256:${"2".repeat(64)}`,
};

test("golden HTTP rate-limit backoff honors bounded Retry-After values", () => {
  assert.equal(rateLimitDelayMs("7", 0), 7_000);
  assert.equal(rateLimitDelayMs("999", 0), 60_000);
  assert.equal(rateLimitDelayMs("invalid", 0), 1_000);
  assert.equal(rateLimitDelayMs(null, 6), 30_000);
});

test("golden parser polling accepts the server staged terminal state", () => {
  assert.equal(terminalSuccess("staged"), true);
  assert.equal(terminalSuccess("review_ready"), true);
  assert.equal(terminalSuccess("parsing"), false);
  assert.equal(terminalSuccess("failed_upload_not_ready"), false);
});

test("golden mapping accepts only deterministic exact column suggestions", () => {
  assert.equal(mappingSuggestionDecision({
    suggestion_type: "column_mapping",
    reason_code: "header_dictionary_exact_v1",
    provider_key: "none",
    confidence: 100,
    source_ref: "column:4",
    target_field: "display_name",
  }), "accept");
  assert.equal(mappingSuggestionDecision({
    suggestion_type: "display_name",
    reason_code: "normalized_candidate_v1",
    provider_key: "none",
    confidence: 100,
    source_ref: "row:fixture",
    target_field: "display_name",
  }), "reject");
  assert.equal(mappingSuggestionDecision({
    suggestion_type: "column_mapping",
    reason_code: "header_dictionary_ambiguous_v1",
    provider_key: "none",
    confidence: 100,
    source_ref: "column:4",
    target_field: "display_name",
  }), "reject");
});

test("catalog validation input is derived from paginated safe parse rows", async () => {
  const requests = [];
  const client = {
    async request(method, requestPath, options) {
      requests.push({ method, requestPath, options });
      if (requests.length === 1) {
        return {
          data: {
            import_kind: "stock_sheet",
            rows: [{
              staged_row_id: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
              source_sheet_name: "Stock",
              source_row_number: 2,
              normalized_values: {
                item_code: "SKU-1",
                display_name: "Tea",
                selling_price_paise: "1000",
                stock_quantity: "5.000",
              },
              parser_errors: [],
              row_hash: `sha256:${"1".repeat(64)}`,
              row_state: "staged",
            }],
            page: { has_more: true, next_cursor: "cursor-2" },
          },
        };
      }
      return {
        data: {
          import_kind: "stock_sheet",
          rows: [{
            staged_row_id: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
            source_sheet_name: "Stock",
            source_row_number: 3,
            normalized_values: {
              item_code: "SKU-2",
              display_name: "Invalid quantity",
              stock_quantity: "3.500",
            },
            parser_errors: [{
              code: "import_parser.whole_pack_quantity_required",
              field_path: "raw_values[5]",
            }],
            row_hash: `sha256:${"2".repeat(64)}`,
            row_state: "parser_error",
          }],
          page: { has_more: false, next_cursor: "" },
        },
      };
    },
  };
  const headers = {
    "X-Zapna-Store-ID": "cccccccc-cccc-4ccc-8ccc-cccccccccccc",
    "X-Zapna-Outlet-ID": "dddddddd-dddd-4ddd-8ddd-dddddddddddd",
  };
  const rows = await readTrustedCatalogValidationRows(
    client,
    "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee",
    headers,
    {
      importKind: "stock_sheet",
      fieldMap: {
        item_code: "column:1",
        display_name: "column:4",
        selling_price_paise: "column:5",
        stock_quantity: "column:6",
      },
    },
  );
  assert.equal(requests.length, 2);
  assert.match(requests[0].requestPath, /\?limit=99$/);
  assert.match(requests[1].requestPath, /\?limit=99&cursor=cursor-2$/);
  assert.deepEqual(requests[0].options, { headers, idempotent: false });
  assert.deepEqual(rows, [
    {
      coordinate: {
        staged_row_id: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
        source_sheet_name: "Stock",
        source_row_number: 2,
        row_sha256: `sha256:${"1".repeat(64)}`,
      },
      candidate: {
        fields: {
          item_code: "SKU-1",
          catalog_kind: "packaged",
          product_name: "Tea",
          selling_price_paise: "1000",
          stock_quantity: "5.000",
        },
      },
      issues: [],
      duplicate_candidates: [],
      decision: "hold",
      decision_version: 1,
    },
    {
      coordinate: {
        staged_row_id: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
        source_sheet_name: "Stock",
        source_row_number: 3,
        row_sha256: `sha256:${"2".repeat(64)}`,
      },
      candidate: {
        fields: {
          item_code: "SKU-2",
          product_name: "Invalid quantity",
          catalog_kind: "packaged",
        },
      },
      issues: ["catalog_import.missing_required_field"],
      duplicate_candidates: [],
      decision: "hold",
      decision_version: 1,
    },
  ]);
});

test("catalog approval evidence uses the persisted API namespace", () => {
  assert.equal(
    catalogApprovalEvidenceRef("phase1-golden-demo-catalog-r4"),
    "approval:golden-phase1-golden-demo-catalog-r4",
  );
  assert.throws(
    () => catalogApprovalEvidenceRef("invalid run id"),
    /cannot form a catalog approval evidence reference/,
  );
});

test("catalog publication resume skips completed approval and apply mutations", () => {
  assert.equal(catalogPublicationResumeAction("reviewed"), "approve");
  assert.equal(catalogPublicationResumeAction("approved"), "apply");
  assert.equal(catalogPublicationResumeAction("applying"), "apply");
  assert.equal(catalogPublicationResumeAction("applied"), "complete");
});

test("upload transfer diagnostics retain only fixed provider classifications and a digest", () => {
  const diagnostic = safeUploadTransferDiagnostic({
    status: 500,
    server: "nginx/1.30.0",
    pathname: "/zapna-private-uploads",
    body: Buffer.from("<Error><Code>InternalError</Code><Message>private detail</Message></Error>"),
  });
  assert.match(
    diagnostic,
    /^upload transfer failed status=500 server=nginx path=upload_bucket provider_code=InternalError reason=unknown body_sha256=sha256:[a-f0-9]{64}$/,
  );
  assert.doesNotMatch(diagnostic, /private detail/);
});

test("product-image resume reuses an already-ready server upload without another mutation", async () => {
  const root = await mkdtemp(path.join(tmpdir(), "phase1-golden-image-resume-"));
  const imageFile = path.join(root, "image.png");
  await writeFile(imageFile, "png-fixture");
  const requests = [];
  const client = {
    async request(method, route) {
      requests.push([method, route]);
      return { data: { state: "ready", scan_state: "clean" } };
    },
    async poll() {
      throw new Error("ready upload must not be polled");
    },
  };
  const secrets = new SecretStore(root);
  await secrets.init();
  const uploadID = "01a005b4-4c2d-7f2f-8fbc-9810a89be008";
  assert.equal(
    await uploadProductImage(
      { config: { inputs: {} }, secrets },
      client,
      {},
      imageFile,
      uploadID,
    ),
    uploadID,
  );
  assert.deepEqual(requests, [["GET", `/v1/uploads/${uploadID}`]]);
});

test("published orderable listings do not call the visibility mutation again", () => {
  assert.equal(listingNeedsUnhide({ status: "published", is_orderable: true }), false);
  assert.equal(listingNeedsUnhide({ status: "hidden", is_orderable: false }), true);
  assert.equal(listingNeedsUnhide({ status: "published", is_orderable: false }), true);
});

test("customer cart replacement uses the integer quantity required by Core", () => {
  assert.deepEqual(
    customerCartReplaceBody(4, "88888888-8888-4888-8888-888888888888"),
    {
      expected_version: 4,
      lines: [{
        listing_id: "88888888-8888-4888-8888-888888888888",
        quantity: 1,
      }],
    },
  );
});

test("customer cart quantity satisfies the commercial minimum without exceeding stock", () => {
  assert.equal(
    minimumWholePackCartQuantity({
      sellingPricePaise: 9000,
      minimumOrderSubtotalPaise: 50000,
      quantityAvailable: "15.000",
    }),
    6,
  );
  assert.deepEqual(
    customerCartReplaceBody(4, "88888888-8888-4888-8888-888888888888", 6),
    {
      expected_version: 4,
      lines: [{
        listing_id: "88888888-8888-4888-8888-888888888888",
        quantity: 6,
      }],
    },
  );
  assert.throws(
    () => minimumWholePackCartQuantity({
      sellingPricePaise: 9000,
      minimumOrderSubtotalPaise: 50000,
      quantityAvailable: "5.000",
    }),
    /cannot satisfy the minimum order/,
  );
});

test("customer cart plan combines orderable whole-pack stock to satisfy the commercial minimum", () => {
  const plan = minimumWholePackCartPlan({
    preferredListingID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
    minimumOrderSubtotalPaise: 50_000,
    listings: [
      {
        listing_id: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
        is_orderable: true,
        price: { selling_price_paise: 6_000 },
        stock: { quantity_available: "3.000" },
      },
      {
        listing_id: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
        is_orderable: true,
        price: { selling_price_paise: 9_000 },
        stock: { quantity_available: "3.000" },
      },
      {
        listing_id: "cccccccc-cccc-4ccc-8ccc-cccccccccccc",
        is_orderable: true,
        price: { selling_price_paise: 7_500 },
        stock: { quantity_available: "2.000" },
      },
    ],
  });
  assert.deepEqual(
    plan.map(({ listing_id, quantity }) => ({ listing_id, quantity })),
    [
      { listing_id: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", quantity: 3 },
      { listing_id: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", quantity: 3 },
      { listing_id: "cccccccc-cccc-4ccc-8ccc-cccccccccccc", quantity: 1 },
    ],
  );
  assert.deepEqual(
    customerCartReplacePlanBody(4, plan),
    {
      expected_version: 4,
      lines: [
        { listing_id: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", quantity: 3 },
        { listing_id: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", quantity: 3 },
        { listing_id: "cccccccc-cccc-4ccc-8ccc-cccccccccccc", quantity: 1 },
      ],
    },
  );
  assert.deepEqual(
    customerCartAndroidSteps(plan),
    [
      {
        action: "wait",
        selector: "id='golden-add-product-bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb'",
        timeout_ms: 60_000,
      },
      { action: "press", selector: "id='golden-add-product-bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb'" },
      { action: "press", selector: "id='golden-increase-product-bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb'" },
      { action: "press", selector: "id='golden-increase-product-bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb'" },
      {
        action: "wait",
        selector: "id='golden-add-product-aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa'",
        timeout_ms: 60_000,
      },
      { action: "press", selector: "id='golden-add-product-aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa'" },
      { action: "press", selector: "id='golden-increase-product-aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa'" },
      { action: "press", selector: "id='golden-increase-product-aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa'" },
      {
        action: "wait",
        selector: "id='golden-add-product-cccccccc-cccc-4ccc-8ccc-cccccccccccc'",
        timeout_ms: 60_000,
      },
      { action: "press", selector: "id='golden-add-product-cccccccc-cccc-4ccc-8ccc-cccccccccccc'" },
      {
        action: "wait",
        selector: "id='golden-open-cart'",
        timeout_ms: 60_000,
      },
      { action: "press", selector: "id='golden-open-cart'" },
      {
        action: "wait",
        selector: "id='instamart-cart-webview'",
        timeout_ms: 60_000,
      },
      { action: "press", selector: "label='Proceed to pay'" },
      {
        action: "wait",
        selector: "id='golden-delivery-window-first'",
        timeout_ms: 60_000,
      },
      { action: "press", selector: "id='golden-delivery-window-first'" },
      { action: "press", selector: "label='Proceed to pay'" },
      {
        action: "wait",
        selector: "id='instamart-payment-webview'",
        timeout_ms: 60_000,
      },
    ],
  );
});

test("customer cart plan rejects catalog stock whose combined subtotal is below the minimum", () => {
  assert.throws(
    () => minimumWholePackCartPlan({
      preferredListingID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
      minimumOrderSubtotalPaise: 50_000,
      listings: [{
        listing_id: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
        is_orderable: true,
        price: { selling_price_paise: 9_000 },
        stock: { quantity_available: "5.000" },
      }],
    }),
    /cannot satisfy the minimum order/,
  );
});

test("COD admission refreshes only ephemeral stale or unavailable quotes", () => {
  assert.equal(
    checkoutQuoteRefreshRequired({ code: "order.quote_stale" }),
    true,
  );
  assert.equal(
    checkoutQuoteRefreshRequired({ code: "order.window_unavailable" }),
    true,
  );
  assert.equal(
    checkoutQuoteRefreshRequired({ code: "order.insufficient_stock" }),
    false,
  );
  assert.equal(
    checkoutQuoteRefreshRequired({ code: "system.dependency_unready" }),
    false,
  );
});

test("COD Android admission reconstructs checkout after a cold app restart", () => {
  assert.deepEqual(
    customerCODAndroidSteps(),
    [
      {
        action: "wait",
        selector: "id='golden-open-cart'",
        timeout_ms: 60_000,
      },
      { action: "press", selector: "id='golden-open-cart'" },
      {
        action: "wait",
        selector: "id='instamart-cart-webview'",
        timeout_ms: 60_000,
      },
      { action: "press", selector: "label='Proceed to pay'" },
      {
        action: "wait",
        selector: "id='golden-delivery-window-first'",
        timeout_ms: 60_000,
      },
      { action: "press", selector: "id='golden-delivery-window-first'" },
      { action: "press", selector: "label='Proceed to pay'" },
      {
        action: "wait",
        selector: "id='instamart-payment-webview'",
        timeout_ms: 60_000,
      },
      {
        action: "press",
        selector: "label='Cash on delivery. Pay when your order arrives. Place order'",
      },
      {
        action: "wait",
        text: "Your order",
        timeout_ms: 60_000,
      },
    ],
  );
});

test("picker Android resume skips login and already-terminal lines", () => {
  const configured = [
    {
      action: "fill",
      selector: "id='golden-picker-phone-input'",
      secret_path: "picker-phone",
    },
    { action: "press", selector: "id='golden-picker-send-code'" },
    {
      action: "fill",
      selector: "id='golden-picker-otp-input'",
      secret_path: "demo-code",
    },
    { action: "press", selector: "id='golden-picker-verify'" },
  ];
  const steps = pickerFulfilmentAndroidSteps(configured, {
    order_id: "40000000-0000-4000-8000-000000000001",
    picker_task_state: "claimed",
    lines: [
      {
        order_line_id: "60000000-0000-4000-8000-000000000001",
        state: "picked",
      },
      {
        order_line_id: "60000000-0000-4000-8000-000000000002",
        state: "reserved",
      },
    ],
  });
  assert.equal(steps[0].action, "wait_any");
  assert.equal(steps[1].action, "fill_if_present");
  assert.equal(steps[3].action, "fill_if_present");
  assert.equal(
    steps.some((step) =>
      step.selector ===
        "id='golden-picker-line-picked-60000000-0000-4000-8000-000000000001'"),
    false,
  );
  assert.equal(
    steps.some((step) =>
      step.selector ===
        "id='golden-picker-line-picked-60000000-0000-4000-8000-000000000002'"),
    true,
  );
  assert.equal(
    steps.at(-1).selector,
    "id='golden-picker-pack-40000000-0000-4000-8000-000000000001'",
  );
});

test("rider Android resume starts from the authoritative task state", () => {
  const configured = [
    {
      action: "fill",
      selector: "id='golden-rider-phone-input'",
      secret_path: "rider-phone",
    },
    { action: "press", selector: "id='golden-rider-send-code'" },
    {
      action: "fill",
      selector: "id='golden-rider-otp-input'",
      secret_path: "demo-code",
    },
    { action: "press", selector: "id='golden-rider-verify'" },
  ];
  const steps = riderDeliveryAndroidSteps(configured, {
    order_id: "41000000-0000-4000-8000-000000000001",
    delivery_task_state: "out_for_delivery",
    cod_due_paise: 15_000,
    cod_collected_paise: 15_000,
  });
  assert.equal(
    steps.some((step) =>
      step.selector ===
        "id='golden-rider-cod-41000000-0000-4000-8000-000000000001'"),
    false,
  );
  assert.deepEqual(
    steps.slice(-2),
    [
      {
        action: "wait",
        selector:
          "id='golden-rider-delivered-41000000-0000-4000-8000-000000000001'",
        timeout_ms: 60_000,
      },
      {
        action: "press",
        selector:
          "id='golden-rider-delivered-41000000-0000-4000-8000-000000000001'",
      },
    ],
  );
});

test("staff task stages refresh only invalid or expired identity sessions", () => {
  for (const code of [
    "auth.identity_session_invalid",
    "auth.session_expired",
    "auth.session_invalid",
    "auth.session_missing",
  ]) {
    assert.equal(staffSessionRefreshRequired({ code }), true);
  }
  assert.equal(staffSessionRefreshRequired({ code: "auth.capability_denied" }), false);
  assert.equal(staffSessionRefreshRequired(new Error("network failed")), false);
});

test("demo runner schedules a bookable window whose picker release has already passed", () => {
  const now = new Date("2026-08-15T17:45:30.000Z");
  const plan = demoImmediateWindowPlan(now);
  assert.deepEqual(plan, {
    serviceDate: "2026-08-16",
    localStartMinute: 10,
  });
  const startsAt = new Date("2026-08-15T18:40:00.000Z");
  const selected = selectImmediatePickingWindow([
    {
      slot_id: "88888888-8888-4888-8888-888888888888",
      version: 1,
      local_service_date: "2026-08-16",
      starts_at: startsAt.toISOString(),
      cutoff_at: startsAt.toISOString(),
    },
  ], now, plan);
  assert.equal(selected?.slot_id, "88888888-8888-4888-8888-888888888888");
  assert.equal(
    demoImmediateWindowPlan(new Date("2026-08-15T17:00:00.000Z")),
    null,
  );
});

test("demo runner replaces a persisted immediate window after its start time passes", () => {
  const persisted = {
    serviceDate: "2026-08-16",
    localStartMinute: 578,
  };
  assert.equal(
    demoImmediateWindowPlanUsable(
      persisted,
      new Date("2026-08-16T03:50:00.000Z"),
    ),
    true,
  );
  assert.equal(
    demoImmediateWindowPlanUsable(
      persisted,
      new Date("2026-08-16T04:10:00.000Z"),
    ),
    false,
  );
});

test("demo runner reads the canonical fulfilment template items envelope", () => {
  const items = [{
    mode: "delivery",
    effective_from: "2026-08-16",
    local_start_minute: 675,
    version: 1,
  }];
  assert.equal(
    operatorFulfilmentTemplateItems({ items }),
    items,
  );
  assert.deepEqual(
    operatorFulfilmentTemplateItems({ templates: items }),
    items,
  );
  assert.deepEqual(operatorFulfilmentTemplateItems({}), []);
});

test("demo runner normalizes fulfilment template dates from the API", () => {
  assert.equal(
    fulfilmentTemplateServiceDate("2026-08-16T00:00:00Z"),
    "2026-08-16",
  );
  assert.equal(fulfilmentTemplateServiceDate("2026-08-16"), "2026-08-16");
  assert.equal(fulfilmentTemplateServiceDate("not-a-date"), "");
});

test("picker recovery is limited to a demo order whose release is still in the future", () => {
  const context = { config: { mode: "demo" } };
  const task = {
    status: "confirmed",
    picker_task_state: "available",
    window_snapshot: { starts_at: "2026-08-16T04:30:00.000Z" },
  };
  const now = new Date("2026-08-15T17:45:00.000Z");
  assert.equal(
    pickerDeferredWindowRecoveryRequired(
      context,
      task,
      { code: "order.lifecycle_invalid_transition" },
      now,
    ),
    true,
  );
  assert.equal(
    pickerDeferredWindowRecoveryRequired(
      { config: { mode: "production" } },
      task,
      { code: "order.lifecycle_invalid_transition" },
      now,
    ),
    false,
  );
  assert.equal(
    pickerDeferredWindowRecoveryRequired(
      context,
      {
        ...task,
        window_snapshot: { starts_at: "2026-08-15T18:30:00.000Z" },
      },
      { code: "order.lifecycle_invalid_transition" },
      now,
    ),
    false,
  );
});

test("runtime identity ignores documentation and source commits", () => {
  const first = runtimeIdentity(runtime);
  const second = runtimeIdentity({ ...runtime, documentation_sha: "changed", source_sha: "changed" });
  assert.deepEqual(second, first);
});

test("legacy runner state migrates to the current fixed 16-stage schema", () => {
  const legacy = newRun({
    runtime,
  }, {
    runId: "phase1-legacy-state",
    mode: "demo",
    target: "single-vm",
    catalogMode: "sampled",
    deviceMode: "android",
    device: "zapna_pixel",
  });
  legacy.schema_version = "phase1-golden-run.v0";
  for (const stage of legacy.stages) delete stage.android_required;
  const migrated = migrateRun(legacy);
  assert.equal(migrated.schema_version, "phase1-golden-run.v1");
  assert.equal(migrated.stages.length, 16);
  assert.equal(
    migrated.stages.filter((stage) => stage.android_required).length,
    GOLDEN_STAGES.filter((stage) => stage.androidRequired).length,
  );
});

test("safe state permits opaque OTP references but rejects OTP values", () => {
  assert.doesNotThrow(() => assertSafeRecord({
    otp_challenge_id: "challenge_c5c98477",
    phone_binding_ref: "sha256:opaque",
  }));
  assert.throws(() => assertSafeRecord({ otp_code: "not-persisted" }), /not safe persistent state/);
  assert.throws(() => assertSafeRecord({ detail: "The code was 123456" }), /secret or PII-shaped/);
  assert.deepEqual(safeError(new Error("ENOENT C:\\private\\owner-phone-e164")), {
    name: "GoldenStageError",
    code: "phase1.golden.failed",
    message: "The golden stage failed; inspect the private diagnostic.",
  });
});

test("safe state persists an allowlisted stage failure code without permitting OTP fields", () => {
  assert.doesNotThrow(() => assertSafeRecord({
    stages: [{
      error: {
        name: "GoldenStageError",
        code: "request.validation_failed",
        message: "The golden stage failed; inspect the private diagnostic.",
        meta: {
          field: "expected_run_version",
          reason_code: "zero_version",
        },
      },
    }],
  }));
  assert.throws(
    () => assertSafeRecord({
      stages: [{
        error: {
          meta: {
            field: "expected_run_version",
            reason_code: "actual-value-929020",
          },
        },
      }],
    }),
    /not safe persistent state/,
  );
  assert.throws(
    () => assertSafeRecord({ stages: [{ error: { otp_code: "not-persistable" } }] }),
    /not safe persistent state/,
  );
});

test("golden problem diagnostics retain only allowlisted field and reason metadata", () => {
  assert.equal(safeProblemMessage({
    code: "request.validation_failed",
    meta: { field: "expected_run_version", reason_code: "zero_version" },
  }), "request.validation_failed: expected_run_version zero_version");
  assert.equal(safeProblemMessage({
    code: "request.validation_failed",
    meta: { field: "issue_code", reason_code: "unknown_issue" },
  }), "request.validation_failed: issue_code unknown_issue");
  assert.equal(safeProblemMessage({
    code: "request.validation_failed",
    meta: { field: "selling_price_paise", reason_code: "invalid_v2_024_paise" },
  }), "request.validation_failed: selling_price_paise invalid_v2_024_paise");
  assert.equal(safeProblemMessage({
    code: "request.validation_failed",
    meta: { field: "raw_workbook_value", reason_code: "actual-value-929020" },
  }), "request.validation_failed");
  assert.equal(safeProblemMessage({
    code: "request.validation_failed",
    meta: { field: "phone_e164", reason_code: "+919876543210" },
  }), "request.validation_failed");
  const error = new Error("safe");
  error.code = "request.validation_failed";
  error.safeMessage = "request.validation_failed: expected_run_version zero_version";
  error.safeMeta = { field: "expected_run_version", reason_code: "zero_version" };
  assert.deepEqual(safeError(error), {
    name: "GoldenStageError",
    code: "request.validation_failed",
    message: "request.validation_failed: expected_run_version zero_version",
    meta: { field: "expected_run_version", reason_code: "zero_version" },
  });
});

test("run resumes at the first incomplete stage without rerunning passed work", async () => {
  const fixture = await fixtureConfig("api-only");
  const calls = [];
  const operations = () => Object.fromEntries(GOLDEN_STAGES.map((stage) => [
    stage.id,
    async () => {
      calls.push(stage.id);
      return { identifiers: { [`${stage.id.replaceAll("-", "_")}_ref`]: `opaque_${calls.length}` } };
    },
  ]));

  const first = await runGolden(fixture.repoRoot, {
    config: fixture.configPath,
    until: "owner-bootstrap",
    resume: true,
  }, { config: fixture.config, operations });
  assert.equal(first.exitCode, 0);
  assert.deepEqual(calls, ["candidate-runtime", "owner-bootstrap"]);

  calls.length = 0;
  const resumed = await runGolden(fixture.repoRoot, {
    config: fixture.configPath,
    runId: first.run.run_id,
    until: "store-outlet-configuration",
    resume: true,
  }, { config: fixture.config, operations });
  assert.equal(resumed.run.stages[0].attempts, 1);
  assert.deepEqual(calls, ["store-outlet-configuration"]);
});

test("bootstrap imports only an ordered non-Android prefix", async () => {
  const fixture = await fixtureConfig("android");
  fixture.config.bootstrap = {
    run_id: "phase1-bootstrap-invalid-order",
    completed_stages: ["candidate-runtime", "store-outlet-configuration"],
    identifiers: {},
  };
  await writeFile(fixture.configPath, JSON.stringify(fixture.config), "utf8");
  await assert.rejects(
    bootstrapGolden(fixture.repoRoot, { config: fixture.configPath }),
    /ordered prefix/,
  );

  fixture.config.bootstrap = {
    run_id: "phase1-bootstrap-android-proof",
    completed_stages: GOLDEN_STAGES.slice(0, 9).map(({ id }) => id),
    identifiers: {},
  };
  await writeFile(fixture.configPath, JSON.stringify(fixture.config), "utf8");
  await assert.rejects(
    bootstrapGolden(fixture.repoRoot, { config: fixture.configPath }),
    /cannot import Android acceptance/,
  );
});

test("bootstrap requires the identifiers and private session files needed to resume", async () => {
  const fixture = await fixtureConfig("api-only");
  fixture.config.bootstrap = {
    run_id: "phase1-bootstrap-missing-owner-state",
    completed_stages: ["candidate-runtime", "owner-bootstrap"],
    identifiers: {
      owner_actor_id: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
      tenant_id: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
      store_id: "cccccccc-cccc-4ccc-8ccc-cccccccccccc",
      outlet_id: "dddddddd-dddd-4ddd-8ddd-dddddddddddd",
    },
  };
  await writeFile(fixture.configPath, JSON.stringify(fixture.config), "utf8");
  await assert.rejects(
    bootstrapGolden(fixture.repoRoot, { config: fixture.configPath }),
    /cookie and device-proof/,
  );
});

test("production human input pauses with exit code 2 and persists no OTP", async () => {
  const fixture = await fixtureConfig("android", "production");
  const execution = await runGolden(fixture.repoRoot, {
    config: fixture.configPath,
    until: "candidate-runtime",
  }, {
    config: fixture.config,
    operations: () => ({
      "candidate-runtime": async () => {
        throw new HumanInputRequired();
      },
    }),
  });
  assert.equal(execution.exitCode, 2);
  assert.equal(execution.run.status, "human_input_required");
  const bytes = await readFile(path.join(fixture.privateRoot, "runs", `${execution.run.run_id}.json`), "utf8");
  assert.equal(/\b\d{6}\b/.test(bytes), false);
});

test("production OTP transport does not send before masked input is available", async () => {
  let sends = 0;
  await assert.rejects(
    sendOTPWhenInputReady(
      { config: { mode: "production" } },
      async () => {
        sends += 1;
        return { state: "sent" };
      },
      { isTTY: false },
      { isTTY: true },
    ),
    HumanInputRequired,
  );
  assert.equal(sends, 0);
  assert.deepEqual(
    await sendOTPWhenInputReady(
      { config: { mode: "demo" } },
      async () => {
        sends += 1;
        return { state: "sent" };
      },
      { isTTY: false },
      { isTTY: false },
    ),
    { state: "sent" },
  );
  assert.equal(sends, 1);
});

test("production Android resume does not press send-code before masked input is available", async () => {
  let executions = 0;
  const plan = {
    actor: "customer",
    steps: [
      {
        action: "press_if_present",
        selector: "id='golden-customer-send-code'",
      },
    ],
  };
  const context = {
    config: { mode: "production" },
    android: {
      execute: async () => {
        executions += 1;
        return { outcome: "unexpected" };
      },
    },
  };
  await assert.rejects(
    executeAndroidWhenInputReady(
      context,
      plan,
      { isTTY: false },
      { isTTY: true },
    ),
    HumanInputRequired,
  );
  assert.equal(executions, 0);
});

test("final check requires all stages and Android evidence", async () => {
  const fixture = await fixtureConfig("api-only");
  await ensurePrivateRoot(fixture.privateRoot);
  const run = newRun(fixture.config, {
    runId: "phase1-complete-api-only",
    mode: "demo",
    target: "single-vm",
    catalogMode: "sampled",
    deviceMode: "api-only",
    device: "zapna_pixel",
  });
  for (const stage of GOLDEN_STAGES) markStagePassed(run, stage.id);
  await saveRun(fixture.privateRoot, run);
  await assert.rejects(
    checkGolden(fixture.repoRoot, { config: fixture.configPath, runId: run.run_id }),
    /Android-backed run/,
  );
});

test("final check requires named Android outcomes for every Android stage", async () => {
  const fixture = await fixtureConfig("android");
  await ensurePrivateRoot(fixture.privateRoot);
  const run = newRun(fixture.config, {
    runId: "phase1-complete-missing-android-proof",
    mode: "demo",
    target: "single-vm",
    catalogMode: "sampled",
    deviceMode: "android",
    device: "zapna_pixel",
  });
  for (const stage of GOLDEN_STAGES) markStagePassed(run, stage.id);
  await saveRun(fixture.privateRoot, run);
  await assert.rejects(
    checkGolden(fixture.repoRoot, { config: fixture.configPath, runId: run.run_id }),
    /Android evidence/,
  );
});

test("demo and production configuration keep OTP authority separate", async () => {
  const demo = await fixtureConfig("api-only");
  delete demo.config.authority;
  demo.config.secret_files = { demo_otp_code: path.join(demo.privateRoot, "demo-code") };
  await writeFile(demo.configPath, JSON.stringify(demo.config), "utf8");
  const loadedDemo = await loadConfig(demo.configPath, {});
  assert.deepEqual(loadedDemo.authority, {
    operator_step_up_mode: "recent_session",
    catalog_approval_mode: "owner",
  });

  const production = await fixtureConfig("api-only", "production");
  production.config.secret_files = { demo_otp_code: path.join(production.privateRoot, "forbidden") };
  await writeFile(production.configPath, JSON.stringify(production.config), "utf8");
  await assert.rejects(loadConfig(production.configPath, {}), /demo OTP configuration is forbidden/);
});

test("single-VM tunnel TLS requires a CA-bound loopback connector", async () => {
  const fixture = await fixtureConfig("api-only");
  fixture.config.tls = {
    ca_file: path.join(fixture.privateRoot, "internal-ca.pem"),
    server_name: "images.example.test",
    connect_host: "127.0.0.1",
    connect_port: 18443,
  };
  await writeFile(fixture.configPath, JSON.stringify(fixture.config), "utf8");
  const loaded = await loadConfig(fixture.configPath, {});
  assert.deepEqual(loaded.tls, fixture.config.tls);

  fixture.config.tls.connect_host = "203.0.113.10";
  await writeFile(fixture.configPath, JSON.stringify(fixture.config), "utf8");
  await assert.rejects(loadConfig(fixture.configPath, {}), /must be loopback/);
});

test("disposable Postgres resources are uniquely runner-owned", () => {
  const first = disposableResourceNames("aaaaaaaaaaaa");
  const second = disposableResourceNames("bbbbbbbbbbbb");
  assert.deepEqual(first, {
    container: "zapna-phase1-integration-aaaaaaaaaaaa",
    volume: "zapna-phase1-integration-aaaaaaaaaaaa-data",
  });
  assert.notDeepEqual(first, second);
  assert.throws(() => disposableResourceNames("../unsafe"), /invalid disposable Postgres suffix/);
});

test("fast API verification uses drift and typecheck without the exhaustive legacy lint", () => {
  const steps = buildFastSteps([
    "packages/api-contracts/openapi/storefront-api.v1.openapi.json",
    "packages/api-client-ts/src/generated/core.ts",
  ]);
  assert.equal(steps.filter((step) => step.id === "api-drift").length, 1);
  assert.equal(steps.filter((step) => step.id === "typecheck-api-client").length, 1);
  assert.equal(steps.some((step) => step.id === "test--zapna-api-contracts"), false);
  assert.equal(steps.some((step) => step.args?.includes("lint")), false);
  assert.equal(steps.some((step) => step.args?.includes("repo:test:unit")), false);
  assert.deepEqual(
    buildFastSteps([], { base: "base-sha", head: "head-sha" })[0].args,
    ["diff", "--check", "base-sha...head-sha"],
  );
});

test("fast Core verification keeps external database suites out of the unit path", () => {
  const steps = buildFastSteps([
    "services/core/internal/catalogimport/review_batch.go",
    "services/core/internal/mapping/handlers.go",
    "services/core/internal/uploads/handlers.go",
  ]);
  const units = steps.find((step) => step.id === "core-modules");
  const compile = steps.find((step) => step.id === "core-compile");
  assert.deepEqual(units.args, ["test", "./internal/catalogimport"]);
  assert.deepEqual(compile.args, [
    "test",
    "./internal/mapping",
    "./internal/uploads",
    "-run",
    "^$",
  ]);
});

test("root pnpm command separator is accepted by golden CLI parsing", () => {
  assert.deepEqual(
    parseCommonArgs(["--", "--mode", "demo", "--resume", "--device", "zapna_pixel"]),
    {
      resume: true,
      fresh: false,
      mode: "demo",
      device: "zapna_pixel",
    },
  );
});

test("golden CLI help documents the executable contract without loading private config", () => {
  const help = goldenHelp("run");
  for (const flag of [
    "--mode demo|production",
    "--resume",
    "--fresh --confirm-fresh <name>",
    "--catalog-mode sampled|full",
    "--device-mode android|api-only",
    "--target single-vm",
    "--config <absolute-private-json>",
    "--until <stage>",
  ]) {
    assert.equal(help.includes(flag), true, `missing help flag ${flag}`);
  }
});

test("catalog sampled and full modes select stable safe rows", () => {
  const rows = [
    previewRow("b", 9, "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "sha256:b", "5.000"),
    previewRow("a", 3, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "sha256:c", "2.000"),
    previewRow("a", 1, "cccccccc-cccc-4ccc-8ccc-cccccccccccc", "sha256:a", "1.000"),
    previewRow("c", 1, "ffffffff-ffff-4fff-8fff-ffffffffffff", "sha256:f", "6.000"),
    previewRow("a", 2, "dddddddd-dddd-4ddd-8ddd-dddddddddddd", "sha256:d", "1.500"),
    {
      ...previewRow("a", 4, "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee", "sha256:e", "4.000"),
      issues: [{ code: "unsafe" }],
    },
  ];
  const sampled = buildReviewBatch({ config: { catalog_mode: "sampled", inputs: {} } }, rows);
  assert.deepEqual(
    sampled.accepted.map((row) => row.staged_row_id),
    [
      "cccccccc-cccc-4ccc-8ccc-cccccccccccc",
      "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
      "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
    ],
  );
  const full = buildReviewBatch({ config: { catalog_mode: "full", inputs: {} } }, rows);
  assert.deepEqual(full.accepted.map((row) => row.staged_row_id), [
    ...sampled.accepted.map((row) => row.staged_row_id),
    "ffffffff-ffff-4fff-8fff-ffffffffffff",
  ]);
  assert.equal(
    full.accepted.every((row) =>
      ["category", "product", "listing", "stock"].every(
        (kind) => row.identity_selection[kind].disposition === "create_new",
      )),
    true,
  );
});

test("catalog review treats an omitted duplicate-candidate list as no duplicates", () => {
  const row = previewRow(
    "a",
    2,
    "00000000-0000-4000-8000-000000000001",
    "sha256:1",
    "1.000",
  );
  delete row.duplicate_candidates;
  const sampled = buildReviewBatch({
    config: {
      catalog_mode: "sampled",
      inputs: { catalog_identity_matches: {} },
    },
  }, [
    row,
    previewRow("a", 3, "00000000-0000-4000-8000-000000000002", "sha256:2", "2.000"),
    previewRow("a", 4, "00000000-0000-4000-8000-000000000003", "sha256:3", "3.000"),
  ]);
  assert.equal(sampled.accepted.length, 3);
});

test("catalog review enriches first-publication rows only from explicit item-code facts", () => {
  const rows = [
    previewRow("a", 1, "00000000-0000-4000-8000-000000000001", "sha256:1", "1.000"),
    previewRow("a", 2, "00000000-0000-4000-8000-000000000002", "sha256:2", "2.000"),
    previewRow("a", 3, "00000000-0000-4000-8000-000000000003", "sha256:3", "3.000"),
  ];
  for (const row of rows) {
    delete row.candidate.fields.category_hint;
    delete row.candidate.fields.pack_size;
    delete row.candidate.fields.unit_of_measure;
  }
  const facts = Object.fromEntries(rows.map((row) => [
    row.candidate.fields.item_code,
    { category_hint: "Paper goods", pack_size: "1", unit_of_measure: "pack" },
  ]));
  const batch = buildReviewBatch({
    config: {
      catalog_mode: "sampled",
      inputs: { catalog_creation_facts: facts },
    },
  }, rows);
  assert.equal(batch.accepted.length, 3);
  assert.deepEqual(batch.accepted[0].approved_candidate.fields, {
    ...rows[0].candidate.fields,
    category_hint: "Paper goods",
    pack_size: "1",
    unit_of_measure: "pack",
  });
  assert.throws(
    () => buildReviewBatch({ config: { catalog_mode: "sampled", inputs: {} } }, rows),
    /requires category_hint/,
  );
});

test("catalog approval refreshes only for stale recent-session authority", () => {
  for (const code of [
    "auth.step_up_required",
    "auth.session_expired",
    "auth.session_missing",
    "auth.device_binding_failed",
  ]) {
    assert.equal(recentSessionRefreshRequired({ code }), true, code);
  }
  for (const code of [
    "auth.rate_limited",
    "catalog_import.approval_required",
    "auth.step_up_target_not_owned",
  ]) {
    assert.equal(recentSessionRefreshRequired({ code }), false, code);
  }
});

test("protected owner mutations retry once after a fresh demo session", async () => {
  const calls = [];
  let refreshed = 0;
  const result = await withRecentOwnerSessionRetry(
    "recent_session",
    async (afterRefresh) => {
      calls.push(afterRefresh);
      if (!afterRefresh) {
        const error = new Error("fresh proof required");
        error.code = "auth.step_up_required";
        throw error;
      }
      return { state: "active" };
    },
    async () => {
      refreshed += 1;
    },
  );
  assert.deepEqual(calls, [false, true]);
  assert.equal(refreshed, 1);
  assert.deepEqual(result, { state: "active" });

  await assert.rejects(
    withRecentOwnerSessionRetry(
      "totp",
      async () => {
        const error = new Error("strict proof required");
        error.code = "auth.step_up_required";
        throw error;
      },
      async () => {
        refreshed += 1;
      },
    ),
    /strict proof required/,
  );
  assert.equal(refreshed, 1);
});

test("private session refresh atomically updates a bootstrap source file", async () => {
  const root = await mkdtemp(path.join(tmpdir(), "zapna-golden-secret-"));
  const privateRoot = path.join(root, "private");
  const source = path.join(root, "owner-cookie");
  const secrets = new SecretStore(privateRoot);
  await secrets.init();
  await secrets.writePath(source, "first-session");
  await secrets.writePath(source, "refreshed-session");
  assert.equal((await readFile(source, "utf8")).trim(), "refreshed-session");
});

test("catalog review supplies deterministic operator provenance when the preview omits it", () => {
  const rows = [
    previewRow("a", 1, "00000000-0000-4000-8000-000000000001", "sha256:1", "1.000"),
    previewRow("a", 2, "00000000-0000-4000-8000-000000000002", "sha256:2", "2.000"),
    previewRow("a", 3, "00000000-0000-4000-8000-000000000003", "sha256:3", "3.000"),
  ];
  for (const row of rows) delete row.observation;
  const context = {
    config: { catalog_mode: "sampled", inputs: {} },
    run: {
      run_id: "phase1-golden-demo",
      started_at: "2026-08-15T10:30:48.555Z",
      identifiers: { workbook_sha256: `sha256:${"f".repeat(64)}` },
    },
  };
  const first = buildReviewBatch(context, rows);
  const second = buildReviewBatch(context, rows);
  assert.deepEqual(second, first);
  assert.deepEqual(first.accepted[0].observation, {
    kind: "operator_attested",
    source_reference: "attestation:phase1-golden",
    original_value: "2026-08-15T10:30:48.555Z",
    timezone: "UTC",
    precision: "instant",
    evidence_hash: first.accepted[0].observation.evidence_hash,
  });
  assert.match(first.accepted[0].observation.evidence_hash, /^sha256:[a-f0-9]{64}$/);
});

test("catalog rereview strips response-only observation authority", () => {
  const rows = [
    previewRow("a", 1, "00000000-0000-4000-8000-000000000001", "sha256:1", "1.000"),
    previewRow("a", 2, "00000000-0000-4000-8000-000000000002", "sha256:2", "2.000"),
    previewRow("a", 3, "00000000-0000-4000-8000-000000000003", "sha256:3", "3.000"),
  ];
  rows[0].observation.attested_by_actor_id = "11111111-1111-4111-8111-111111111111";
  rows[0].observation.normalized_at = "2026-08-15T10:30:48.555Z";
  rows[0].observation.server_received_at = "2026-08-15T10:30:48.555Z";
  const batch = buildReviewBatch({ config: { catalog_mode: "sampled", inputs: {} } }, rows);
  assert.deepEqual(Object.keys(batch.accepted[0].observation).sort(), [
    "evidence_hash",
    "kind",
    "original_value",
    "precision",
    "source_reference",
    "timezone",
  ]);
});

test("catalog review uses one authoritative version and hash across preview pages", async () => {
  const pages = [
    {
      run_version: 7,
      preview_hash: `sha256:${"a".repeat(64)}`,
      approved_decision_set_hash: `sha256:${"b".repeat(64)}`,
      rows: [{ id: "one" }],
      page: { next_cursor: "next" },
    },
    {
      run_version: 7,
      preview_hash: `sha256:${"a".repeat(64)}`,
      approved_decision_set_hash: `sha256:${"b".repeat(64)}`,
      rows: [{ id: "two" }],
      page: {},
    },
  ];
  const paths = [];
  const preview = await readCatalogPreview({
    async request(_method, pathname) {
      paths.push(pathname);
      return { data: pages.shift() };
    },
  }, "run-id", {});
  assert.deepEqual(preview, {
    rows: [{ id: "one" }, { id: "two" }],
    runVersion: 7,
    previewHash: `sha256:${"a".repeat(64)}`,
    approvedDecisionSetHash: `sha256:${"b".repeat(64)}`,
  });
  assert.match(paths[1], /cursor=next/);
});

test("catalog review rejects preview authority drift during pagination", async () => {
  const pages = [
    {
      run_version: 7,
      preview_hash: `sha256:${"a".repeat(64)}`,
      rows: [{ id: "one" }],
      page: { next_cursor: "next" },
    },
    {
      run_version: 8,
      preview_hash: `sha256:${"c".repeat(64)}`,
      rows: [{ id: "two" }],
      page: {},
    },
  ];
  await assert.rejects(
    () => readCatalogPreview({
      async request() {
        return { data: pages.shift() };
      },
    }, "run-id", {}),
    /authority changed/,
  );
});

test("catalog review reuses only explicit exact identities and rejects ambiguity", () => {
  const first = previewRow("a", 1, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "sha256:a", "1.000");
  const second = previewRow("a", 2, "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "sha256:b", "2.000");
  const third = previewRow("a", 3, "cccccccc-cccc-4ccc-8ccc-cccccccccccc", "sha256:c", "3.000");
  const fourth = previewRow("a", 4, "dddddddd-dddd-4ddd-8ddd-dddddddddddd", "sha256:d", "4.000");
  const match = {
    binding_row_id: first.coordinate.staged_row_id,
    category: {
      disposition: "existing",
      selected_id: "11111111-1111-4111-8111-111111111111",
      expected_version: 0,
      rename_intent: "preserve",
      approved_name: "",
    },
    product: {
      disposition: "existing",
      selected_id: "22222222-2222-4222-8222-222222222222",
      expected_version: 0,
      rename_intent: "preserve",
      approved_name: "",
    },
    listing: {
      disposition: "existing",
      selected_id: "33333333-3333-4333-8333-333333333333",
      expected_version: 7,
      rename_intent: "not_applicable",
      approved_name: "",
    },
    stock: {
      disposition: "existing",
      selected_id: "44444444-4444-4444-8444-444444444444",
      expected_version: 9,
      rename_intent: "not_applicable",
      approved_name: "",
    },
  };
  const batch = buildReviewBatch({
    config: {
      catalog_mode: "sampled",
      inputs: {
        catalog_identity_matches: {
          [first.coordinate.staged_row_id]: match,
          [second.coordinate.staged_row_id]: { ambiguous: true },
        },
      },
    },
  }, [fourth, second, third, first]);
  assert.deepEqual(
    batch.accepted.map(({ staged_row_id }) => staged_row_id),
    [first.coordinate.staged_row_id, third.coordinate.staged_row_id, fourth.coordinate.staged_row_id],
  );
  assert.deepEqual(batch.accepted[0].identity_selection, match);
  assert.equal(batch.accepted[1].identity_selection.category.disposition, "create_new");

  assert.throws(
    () => buildReviewBatch({
      config: {
        catalog_mode: "sampled",
        inputs: { catalog_identity_matches: { [first.coordinate.staged_row_id]: { ambiguous: true } } },
      },
    }, [first, second, third]),
    /at least three/,
  );
});

test("catalog review modes handle the 6,144-row pilot workbook deterministically", () => {
  const rows = Array.from({ length: 6_144 }, (_, index) => {
    const ordinal = index + 1;
    const id = `${ordinal.toString(16).padStart(8, "0")}-aaaa-4aaa-8aaa-${ordinal.toString(16).padStart(12, "0")}`;
    return previewRow(
      `sheet-${String((index % 8) + 1).padStart(2, "0")}`,
      ordinal,
      id,
      `sha256:${ordinal.toString(16).padStart(64, "0")}`,
      `${(index % 25) + 1}.000`,
    );
  }).reverse();

  const sampled = buildReviewBatch({ config: { catalog_mode: "sampled", inputs: {} } }, rows);
  const full = buildReviewBatch({ config: { catalog_mode: "full", inputs: {} } }, rows);
  assert.equal(sampled.accepted.length, 3);
  assert.equal(full.accepted.length, 6_144);
  assert.deepEqual(sampled.accepted, full.accepted.slice(0, 3));
  assert.equal(new Set(full.accepted.map((row) => row.staged_row_id)).size, 6_144);
});

test("the generated service contract contains every golden-runner API edge", async () => {
  const contract = JSON.parse(await readFile(new URL(
    "../../../packages/api-contracts/openapi/core-service.v1.openapi.json",
    import.meta.url,
  ), "utf8"));
  const requiredOperations = [
    ["get", "/health"],
    ["post", "/v1/owner/signup/start"],
    ["post", "/v1/owner/signup/complete"],
    ["post", "/v1/auth/otp/send"],
    ["post", "/v1/auth/otp/verify"],
    ["post", "/v1/auth/session/context"],
    ["get", "/v1/operator/workspace"],
    ["get", "/v1/operator/store-settings"],
    ["put", "/v1/operator/store-settings"],
    ["get", "/v1/operator/serviceability/policy"],
    ["put", "/v1/operator/serviceability/policy"],
    ["get", "/v1/operator/commercial-configuration"],
    ["post", "/v1/operator/commercial-configuration/activations"],
    ["get", "/v1/operator/fulfilment-window-templates"],
    ["post", "/v1/operator/fulfilment-window-templates"],
    ["post", "/v1/uploads/stock-sheets"],
    ["post", "/v1/uploads/product-images"],
    ["get", "/v1/uploads/{upload_id}"],
    ["post", "/v1/uploads/{upload_id}/finalize"],
    ["post", "/v1/imports/parse-runs"],
    ["get", "/v1/imports/parse-runs/{parse_run_id}"],
    ["get", "/v1/imports/parse-runs/{parse_run_id}/rows"],
    ["post", "/v1/mapping/runs"],
    ["get", "/v1/mapping/runs/{mapping_run_id}"],
    ["post", "/v1/mapping/runs/{mapping_run_id}/profiles"],
    ["post", "/v1/catalog-import/runs"],
    ["get", "/v1/catalog-import/runs/{import_run_id}"],
    ["post", "/v1/catalog-import/runs/{import_run_id}/validate"],
    ["get", "/v1/catalog-import/runs/{import_run_id}/preview"],
    ["post", "/v1/catalog-import/runs/{import_run_id}/review-batches"],
    ["post", "/v1/catalog-import/runs/{import_run_id}/approve"],
    ["post", "/v1/catalog-import/runs/{import_run_id}/apply"],
    ["get", "/v1/operator/imports/{import_run_id}/published-confirmation"],
    ["get", "/v1/operator/catalog/listings"],
    ["post", "/v1/operator/catalog/listings/{listing_id}/primary-image"],
    ["post", "/v1/operator/catalog/listings/{listing_id}/visibility"],
    ["get", "/v1/catalog/listings"],
    ["get", "/v1/customer/addresses/selected"],
    ["post", "/v1/customer/addresses/confirm"],
    ["get", "/v1/customer/cart"],
    ["put", "/v1/customer/cart"],
    ["get", "/v1/customer/fulfilment-windows"],
    ["post", "/v1/customer/checkout/preview"],
    ["get", "/v1/customer/orders"],
    ["post", "/v1/customer/orders"],
    ["get", "/v1/operator/orders"],
    ["get", "/v1/picker/tasks"],
    ["post", "/v1/picker/orders/{order_id}/actions"],
    ["get", "/v1/rider/delivery-tasks"],
    ["post", "/v1/rider/orders/{order_id}/actions"],
  ];
  for (const [method, pathname] of requiredOperations) {
    assert.ok(contract.paths?.[pathname]?.[method], `${method.toUpperCase()} ${pathname}`);
  }
});

test("final stock readback uses exact fixed-scale quantity arithmetic", () => {
  assert.equal(subtractFixedQuantity("14.000", "1.000"), "13.000");
  assert.equal(subtractFixedQuantity("1.125", "0.125"), "1.000");
  assert.throws(() => subtractFixedQuantity("0.500", "1.000"), /exceeds/);
  assert.throws(() => subtractFixedQuantity("1", "1.000"), /fixed-scale/);
});

test("retained worker starts only from STOPPED and has no teardown path", async () => {
  const calls = [];
  const worker = new RetainedWorker("C:\\repo");
  assert.equal(worker.shell, process.platform === "win32" ? "pwsh.exe" : "pwsh");
  worker.invoke = async (args) => {
    calls.push(args);
    if (args[0] === "status") return { stdout: "STOPPED\n" };
    if (args[0] === "start") return { stdout: "RUNNING\n" };
    throw new Error("unexpected");
  };
  assert.deepEqual(await worker.ensureRunning(), {
    status: "RUNNING",
    started: true,
    reason: "unexpectedly_stopped",
  });
  assert.deepEqual(calls.map((args) => args[0]), ["status", "start"]);
  assert.equal(typeof worker.stop, "undefined");
  assert.equal(typeof worker.delete, "undefined");

  const unsafe = new RetainedWorker("C:\\repo");
  unsafe.invoke = async () => ({ stdout: "PROVISIONING\n" });
  await assert.rejects(unsafe.ensureRunning(), /cannot be started/);
});

test("production golden runner targets its configured single VM without changing the demo worker", async (t) => {
  const calls = [];
  let remoteCommand;
  let flagsPath;
  const temporaryRoot = await mkdtemp(path.join(tmpdir(), "zapna gcloud & (flags) "));
  t.after(async () => await rm(temporaryRoot, { recursive: true, force: true }));
  const worker = new RetainedWorker("C:\\repo", {
    platform: "win32",
    temporaryRoot,
    remote: {
      project: "project-af259118-12be-4c1f-ad9",
      zone: "asia-south1-a",
      instance: "zapna-production",
      sudo: true,
    },
    processRunner: async (command, args, options) => {
      calls.push({ command, args, options });
      if (command === "where.exe") {
        return {
          exitCode: 0,
          stdout: "C:\\Cloud SDK & Tools\\google-cloud-sdk\\bin\\gcloud.cmd\n",
          stderr: "",
        };
      }
      if (args.includes("describe")) return { exitCode: 0, stdout: "RUNNING\n", stderr: "" };
      const flagsArgument = args.find((argument) => argument.startsWith("--flags-file="));
      if (flagsArgument) {
        flagsPath = flagsArgument.slice("--flags-file=".length);
        const flags = JSON.parse(await readFile(flagsPath, "utf8"));
        remoteCommand = flags["--command"];
      }
      return { exitCode: 0, stdout: "remote-ok\n", stderr: "" };
    },
  });
  assert.deepEqual(await worker.ensureRunning(), { status: "RUNNING", started: false });
  assert.equal((await worker.run("docker inspect zapna-production-core-1")).stdout, "remote-ok\n");
  const gcloudCalls = calls.filter(({ command }) => command !== "where.exe");
  assert.equal(gcloudCalls.length, 2);
  assert.ok(gcloudCalls.every(({ command }) => command.endsWith("\\platform\\bundledpython\\python.exe")));
  assert.ok(gcloudCalls.every(({ args }) => args[0] === "-S" && args[1].endsWith("\\lib\\gcloud.py")));
  assert.ok(gcloudCalls.every(({ args }) => args.includes("zapna-production")));
  assert.ok(gcloudCalls.every(({ args }) => args.includes("--project=project-af259118-12be-4c1f-ad9")));
  assert.ok(gcloudCalls.every(({ args }) => args.includes("--zone=asia-south1-a")));
  assert.ok(calls.every(({ options }) => options.shell === false));
  assert.ok(flagsPath.includes("zapna gcloud & (flags) "));
  assert.match(remoteCommand, /^sudo -- bash -c /);
  assert.equal(typeof worker.stop, "undefined");
});

test("production golden runner starts only an exact TERMINATED configured VM", async () => {
  let describeCalls = 0;
  const calls = [];
  const worker = new RetainedWorker("C:\\repo", {
    platform: "linux",
    remote: {
      project: "project-af259118-12be-4c1f-ad9",
      zone: "asia-south1-a",
      instance: "zapna-production",
      sudo: true,
    },
    processRunner: async (command, args) => {
      calls.push({ command, args });
      if (args.includes("describe")) {
        describeCalls += 1;
        return {
          exitCode: 0,
          stdout: describeCalls === 1 ? "TERMINATED\n" : "RUNNING\n",
          stderr: "",
        };
      }
      if (args.includes("start")) return { exitCode: 0, stdout: "", stderr: "" };
      throw new Error("unexpected gcloud invocation");
    },
  });
  assert.deepEqual(await worker.ensureRunning(), {
    status: "RUNNING",
    started: true,
    reason: "unexpectedly_stopped",
  });
  assert.deepEqual(
    calls.map(({ args }) => args.find((value) => value === "describe" || value === "start")),
    ["describe", "start", "describe"],
  );
});

test("Core rebind preserves every stateful dependency", async () => {
  const worker = new RetainedWorker("C:\\repo");
  const commands = [];
  worker.run = async (command) => {
    commands.push(command);
    return { stdout: "" };
  };
  await worker.rebindCore({
    compose_project: "zapna-phase1-retained",
    snapshot_root: "/var/tmp/zapna-snapshot",
    compose_file: "/var/tmp/zapna-snapshot/compose.yaml",
    compose_overrides: ["/var/tmp/zapna-snapshot/compose.demo.yaml"],
    env_files: ["/var/tmp/zapna-private/demo.env"],
  });
  assert.equal(commands.length, 1);
  assert.match(commands[0], /up --no-deps -d --wait core/);
  assert.match(commands[0], /up --no-deps -d --wait variant-cache/);
  assert.doesNotMatch(commands[0], /\b(?:postgres|kratos|openbao|seaweed|storage-ingress)\b/);
});

test("staff authority refresh uses a private one-shot input and the real provisioning command", async () => {
  const worker = new RetainedWorker("C:\\repo");
  const commands = [];
  worker.run = async (command) => {
    commands.push(command);
    return {
      stdout: JSON.stringify({
        actor_id: "11111111-1111-4111-8111-111111111111",
        tenant_id: "22222222-2222-4222-8222-222222222222",
        store_id: "33333333-3333-4333-8333-333333333333",
        outlet_id: "44444444-4444-4444-8444-444444444444",
        role: "picker",
        state: "provisioned",
      }),
    };
  };
  const result = await worker.provisionStaffFresh({
    compose_project: "zapna-phase1-retained",
    compose_file: "/var/tmp/zapna-snapshot/compose.yaml",
    compose_overrides: ["/var/tmp/zapna-snapshot/compose.demo.yaml"],
    env_files: ["/var/tmp/zapna-private/demo.env"],
  }, "/var/tmp/zapna-private/picker-input.json");
  assert.equal(result.role, "picker");
  assert.equal(commands.length, 1);
  const encodedRewrite = commands[0].match(/b64decode\('([^']+)'\)/)?.[1];
  assert.ok(encodedRewrite);
  const rewrite = Buffer.from(encodedRewrite, "base64").toString("utf8");
  assert.match(rewrite, /json\.load/);
  assert.match(rewrite, /operation_id/);
  assert.match(rewrite, /O_EXCL/);
  assert.match(commands[0], /trap 'rm -f "\$temporary"' EXIT/);
  assert.match(commands[0], /run-staff-provision\.sh < "\$temporary"/);
  assert.doesNotMatch(commands[0], /phone_e164|private-token|otp/i);
});

test("retained worker restores an initialized sealed OpenBao from a private share", async () => {
  const commands = [];
  const worker = new RetainedWorker(process.cwd());
  worker.run = async (command) => {
    commands.push(command);
    return {
      stdout: "openbao_was_sealed=true\nopenbao_unsealed=yes\n",
      stderr: "",
      exitCode: 0,
    };
  };
  const result = await worker.ensureOpenBaoUnsealed({
    openbao_container: "zapna-phase1-golden-openbao-r1",
    openbao_unseal_file: "/var/tmp/zapna-golden/openbao-unseal",
  });
  assert.deepEqual(result, { configured: true, was_sealed: true, unsealed: true });
  assert.match(commands[0], /stat -c '%a'/);
  assert.match(commands[0], /bao operator unseal -format=json/);
  assert.match(commands[0], /openbao_unsealed=yes/);
  assert.doesNotMatch(commands[0], /(?:token|share)=/i);
});

test("retained worker leaves OpenBao alone when no private share is configured", async () => {
  const worker = new RetainedWorker(process.cwd());
  worker.run = async () => {
    throw new Error("remote command must not run");
  };
  assert.deepEqual(await worker.ensureOpenBaoUnsealed({}), {
    configured: false,
    was_sealed: false,
    unsealed: false,
  });
});

test("runtime probe binds image, migration head, and deployed configuration digest", async () => {
  const worker = new RetainedWorker("C:\\repo");
  const commands = [];
  worker.run = async (command) => {
    commands.push(command);
    return { stdout: "healthy\n" };
  };
  const result = await worker.probeRuntime({
    compose_project: "zapna-phase1-retained",
    core_container: "zapna-phase1-retained-core-1",
    core_image_ref: "zapna/core@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
    expected_repo_digest: "zapna/core@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
    runtime_identity_file: "/var/tmp/zapna-private/runtime-identity.env",
  }, {
    image_digest: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
    migration_head: "202608130034_phase1_golden.sql",
    configuration_digest: "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
  });
  assert.deepEqual(result, {
    health: "healthy",
    worker: "RUNNING",
    runtime_identity_verified: true,
  });
  assert.match(commands[0], /runtime-identity\.env/);
  assert.match(commands[0], /migration_head=202608130034_phase1_golden\.sql/);
  assert.match(commands[0], /configuration_digest=sha256:b{64}/);
  assert.match(commands[0], /image_digest=sha256:a{64}/);
  assert.match(commands[0], /docker image inspect --format '\{\{\.Id\}\}'/);
  assert.match(commands[0], /docker inspect --format '\{\{\.Image\}\}'/);
  assert.doesNotMatch(commands[0], /RepoDigests/);
});

test("fresh mode requires a config-declared isolated project", async () => {
  const fixture = await fixtureConfig("api-only");
  fixture.config.deployment = {
    compose_project: "zapna-phase1-fresh",
    fresh_isolated: false,
  };
  await assert.rejects(
    runGolden(fixture.repoRoot, {
      config: fixture.configPath,
      fresh: true,
      confirmFresh: "zapna-phase1-fresh",
    }, { config: fixture.config, operations: () => ({}) }),
    /isolated Compose project/,
  );
});

test("Android driver uses durable selectors and always closes its session", async () => {
  const commands = [];
  const driver = new AndroidGoldenDriver({
    device: "zapna_pixel",
    mode: "demo",
    secretStore: { read: async () => "000000" },
  });
  driver.command = async (args) => {
    commands.push(args);
    if (args[0] === "open" && args[1]?.includes("address-details")) {
      const transition = new Error("activity replaced the command target");
      transition.result = { exitCode: 2, stdout: "", stderr: "" };
      throw transition;
    }
    return { exitCode: 0, stdout: "", stderr: "" };
  };
  const result = await driver.execute({
    actor: "customer",
    package: "com.zapna.customer",
    expected_outcome: "customer cart confirmed",
    steps: [
      { action: "set_location", latitude: 9.594, longitude: 76.5238 },
      { action: "grant_permission", permission: "location" },
      { action: "press", selector: "id='golden-open-cart'" },
      { action: "scroll", direction: "bottom" },
      { action: "press_if_present", selector: "label='Not Now'", timeout_ms: 1_000 },
      { action: "wait", selector: "id='golden-proceed-to-checkout'" },
    ],
  });
  assert.deepEqual(result, {
    actor: "customer",
    package: "com.zapna.customer",
    outcome: "customer cart confirmed",
  });
  assert.deepEqual(
    commands.map((args) => args[0]),
    ["open", "snapshot", "settings", "settings", "press", "scroll", "wait", "press", "wait", "close"],
  );
  assert.deepEqual(commands[2].slice(0, 5), ["settings", "location", "set", "9.594", "76.5238"]);
  assert.deepEqual(commands[3].slice(0, 4), ["settings", "permission", "grant", "location"]);
  assert.equal(commands.at(-1).includes("--session"), true);
});

test("Android driver stops before UI steps when the named device is unavailable", async () => {
  const commands = [];
  const driver = new AndroidGoldenDriver({
    device: "zapna_pixel",
    mode: "demo",
    secretStore: {},
  });
  driver.command = async (args) => {
    commands.push(args);
    return {
      exitCode: ["open", "snapshot", "close"].includes(args[0]) ? 1 : 0,
      stdout: "",
      stderr: "",
    };
  };
  await assert.rejects(
    driver.execute({
      actor: "customer",
      package: "com.zapna.customer",
      expected_outcome: "customer cart confirmed",
      steps: [{ action: "wait", selector: "id='golden-open-cart'" }],
    }),
    /named Android device or app could not be opened/,
  );
  assert.equal(commands.some((args) => args[0] === "wait"), false);
});

test("Android driver does not accept a home-screen snapshot after app open fails", async () => {
  const commands = [];
  const driver = new AndroidGoldenDriver({
    device: "zapna_pixel",
    mode: "demo",
    secretStore: {},
  });
  driver.command = async (args) => {
    commands.push(args);
    if (args[0] === "snapshot") {
      return {
        exitCode: 0,
        stdout: "[node] bundleId=com.google.android.apps.nexuslauncher",
        stderr: "",
      };
    }
    return {
      exitCode: args[0] === "close" ? 0 : 1,
      stdout: "",
      stderr: "",
    };
  };
  await assert.rejects(
    driver.execute({
      actor: "customer",
      package: "com.zapna.customer",
      host_app: "Expo Go",
      url: "exp://10.0.2.2:18081",
      expected_outcome: "customer cart confirmed",
      steps: [{ action: "wait", selector: "id='golden-open-cart'" }],
    }),
    /named Android device or app could not be opened/,
  );
  assert.equal(commands.some((args) => args[0] === "wait"), false);
});

test("Android customer address form opens through an allowlisted Expo route", async () => {
  const commands = [];
  const deepLinks = [];
  const driver = new AndroidGoldenDriver({
    device: "zapna_pixel",
    mode: "demo",
    secretStore: {},
  });
  driver.command = async (args) => {
    commands.push(args);
    return { exitCode: 0, stdout: "", stderr: "" };
  };
  driver.openDeepLink = async (uri) => {
    deepLinks.push(uri);
    return { exitCode: 0, stdout: "", stderr: "" };
  };
  const route = customerAddressFormRoute({
    address_line_1: "Pilot Road",
    city: "Kottayam",
    state: "Kerala",
    postal_code: "686001",
    latitude_e7: 95_940_000,
    longitude_e7: 765_238_000,
  });
  await driver.execute({
    actor: "customer",
    package: "com.zapna.customer",
    host_app: "Expo Go",
    url: "exp://10.0.2.2:18081",
    address_route: route,
    expected_outcome: "address form opened",
    steps: [{ action: "open_customer_address_form" }],
  });
  const openRoute = commands.find((args) => args[0] === "open" && args[2]?.includes("address-details"));
  assert.equal(openRoute[1], "Exponent");
  assert.equal(openRoute[2], `exp://10.0.2.2:18081${route}`);
  assert.equal(openRoute.includes("--platform"), true);
  assert.equal(openRoute.includes("--device"), true);
  assert.deepEqual(deepLinks, [`exp://10.0.2.2:18081${route}`]);
  assert.equal(route.includes("Pilot+Road"), true);
});

test("Android resume steps continue from an already-open OTP screen without refilling phone", async () => {
  const commands = [];
  const driver = new AndroidGoldenDriver({
    device: "zapna_pixel",
    mode: "demo",
    secretStore: {
      async readPath() {
        throw new Error("phone secret must not be read when the phone field is absent");
      },
    },
  });
  driver.command = async (args) => {
    commands.push(args);
    if (args[0] === "wait") {
      return {
        exitCode: args[1] === "id='golden-customer-otp-input'" ? 0 : 1,
        stdout: "",
        stderr: "",
      };
    }
    return { exitCode: 0, stdout: "", stderr: "" };
  };
  await driver.step("phase1-customer", {
    action: "wait_any",
    selectors: [
      "id='golden-customer-phone-input'",
      "id='golden-customer-otp-input'",
    ],
    timeout_ms: 1_000,
  });
  await driver.step("phase1-customer", {
    action: "fill_if_present",
    selector: "id='golden-customer-phone-input'",
    secret_path: "private-phone-path",
    timeout_ms: 250,
  });
  assert.equal(commands.some((args) => args[0] === "fill"), false);
});

test("Android conditional fill accepts an immediate navigation only at the declared destination", async () => {
  const commands = [];
  const driver = new AndroidGoldenDriver({
    device: "zapna_pixel",
    mode: "demo",
    secretStore: {
      async readPath() {
        return "private-demo-value";
      },
    },
  });
  driver.command = async (args) => {
    commands.push(args);
    if (args[0] === "fill") return { exitCode: 1, stdout: "", stderr: "" };
    return { exitCode: 0, stdout: "", stderr: "" };
  };
  await driver.step("phase1-customer", {
    action: "fill_if_present",
    selector: "id='golden-customer-otp-input'",
    secret_path: "private-demo-code",
    timeout_ms: 250,
    success_selectors: [
      "id='golden-customer-location-screen'",
      "id='golden-customer-map-screen'",
    ],
    success_timeout_ms: 30_000,
  });
  assert.deepEqual(commands.map((args) => args[0]), ["wait", "fill", "wait"]);
  assert.deepEqual(commands.at(-1).slice(0, 3), [
    "wait",
    "id='golden-customer-location-screen'",
    "250",
  ]);
  assert.equal(commands.flat().includes("private-demo-value"), true);
});

test("Android driver launches the installed Windows package without a shell shim", () => {
  const invocation = agentDeviceInvocation(["--version"], {
    platform: "win32",
    pathValue: "C:\\tools;C:\\agent-device",
    nodeExecutable: "C:\\node\\node.exe",
    exists: (candidate) => candidate === path.win32.join(
      "C:\\agent-device",
      "node_modules",
      "agent-device",
      "bin",
      "agent-device.mjs",
    ),
  });
  assert.deepEqual(invocation, {
    command: "C:\\node\\node.exe",
    args: [
      path.win32.join(
        "C:\\agent-device",
        "node_modules",
        "agent-device",
        "bin",
        "agent-device.mjs",
      ),
      "--version",
    ],
  });
});

test("Android demo opens Expo Go by its installed package", () => {
  assert.equal(androidAgentDeviceTarget({
    host_app: "Expo Go",
    package: "com.zapna.customer",
  }), "Exponent");
  assert.equal(androidAgentDeviceTarget({
    package: "com.zapna.customer",
  }), "com.zapna.customer");
});

test("Android demo reuses Metro cache while starting the current worktree", () => {
  assert.deepEqual(expoDevServerArguments({
    dev_server: {
      filter: "@zapna/customer-app",
      port: 18081,
    },
  }), [
    "--filter",
    "@zapna/customer-app",
    "exec",
    "expo",
    "start",
    "--go",
    "--port",
    "18081",
  ]);
});

test("Android demo keeps the Windows pnpm wrapper alive as the owned process root", () => {
  const launch = expoDevServerProcess(["--filter", "@zapna/customer-app"], {
    platform: "win32",
    pnpmHome: "C:\\pnpm",
    pathEnvironment: "",
    exists: (candidate) => candidate === "C:\\pnpm\\pnpm.ps1",
  });
  assert.equal(launch.command, "pwsh.exe");
  assert.equal(path.win32.basename(launch.args[4]), "pnpm.ps1");
  assert.equal(path.win32.isAbsolute(launch.args[4]), true);
  assert.deepEqual(launch.args.slice(-2), ["--filter", "@zapna/customer-app"]);
});

test("Android demo prewarms the exact manifest-owned bundle before opening Expo Go", async () => {
  const calls = [];
  const result = await prewarmExpoBundle(18081, {
    fetchImpl: async (url, options) => {
      calls.push({ url: String(url), options });
      if (calls.length === 1) {
        return new Response(JSON.stringify({
          launchAsset: {
            url: "http://10.0.2.2:18081/node_modules/expo-router/entry.bundle?platform=android",
          },
          extra: {
            expoClient: {
              extra: {
                zapna: {
                  goldenDevSession: "dev-session-1",
                },
              },
            },
          },
        }), {
          status: 200,
          headers: { "content-type": "application/expo+json" },
        });
      }
      return new Response(new Uint8Array([1, 2, 3]), {
        status: 200,
        headers: { "content-length": "3" },
      });
    },
    expectedDevSession: "dev-session-1",
  });
  assert.deepEqual(result, { receivedBytes: 3 });
  assert.equal(calls[0].url, "http://127.0.0.1:18081");
  assert.equal(calls[0].options.headers["expo-platform"], "android");
  assert.equal(
    calls[1].url,
    "http://127.0.0.1:18081/node_modules/expo-router/entry.bundle?platform=android",
  );
});

test("Android demo rejects a manifest owned by an older Metro process", async () => {
  await assert.rejects(
    prewarmExpoBundle(18081, {
      fetchImpl: async () => new Response(JSON.stringify({
        launchAsset: {
          url: "http://10.0.2.2:18081/node_modules/expo-router/entry.bundle?platform=android",
        },
        extra: {
          expoClient: {
            extra: {
              zapna: {
                goldenDevSession: "older-session",
              },
            },
          },
        },
      }), {
        status: 200,
        headers: { "content-type": "application/expo+json" },
      }),
      expectedDevSession: "current-session",
    }),
    /stale dev server/,
  );
});

test("Android demo binds Expo Go before opening its project URL", async () => {
  const commands = [];
  const driver = new AndroidGoldenDriver({
    device: "zapna_pixel",
    mode: "demo",
    secretStore: {},
    repoRoot: "C:\\repo",
    appApiOrigin: "http://10.0.2.2:18080",
  });
  driver.startDevServer = async () => ({
    launchURL: "exp://10.0.2.2:18081?goldenDevSession=current-session",
    close: async () => {},
  });
  driver.command = async (args) => {
    commands.push(args);
    return { exitCode: 0, stdout: "", stderr: "" };
  };
  await driver.execute({
    actor: "customer",
    package: "com.zapna.customer",
    host_app: "Expo Go",
    url: "exp://10.0.2.2:18081",
    dev_server: {
      filter: "@zapna/customer-app",
      project_dir: "apps/customer-app",
      port: 18081,
    },
    expected_outcome: "customer session resolved",
    steps: [{ action: "wait", selector: "id='login-primary'" }],
  });
  assert.deepEqual(commands[0].slice(0, 2), ["open", "Exponent"]);
  assert.equal(commands[0].includes("--relaunch"), true);
  assert.deepEqual(commands[1], [
    "open",
    "exp://10.0.2.2:18081?goldenDevSession=current-session",
    "--session",
    "phase1-customer",
  ]);
});

test("Android bridge diagnostics retain only route, status, and allowlisted problem facts", () => {
  const failure = safeBridgeFailure(
    "POST",
    "/v1/auth/otp/send",
    400,
    Buffer.from(JSON.stringify({
      code: "request.validation_failed",
      meta: {
        field: "phone_e164",
        reason_code: "invalid_format",
        rejected_value: "private-phone-sentinel",
      },
      token: "private-token-sentinel",
    })),
  );
  assert.deepEqual(failure, {
    method: "POST",
    pathname: "/v1/auth/otp/send",
    status: 400,
    code: "request.validation_failed",
    meta: {
      field: "phone_e164",
      reason_code: "invalid_format",
    },
  });
  assert.doesNotMatch(JSON.stringify(failure), /private-(?:phone|token)-sentinel/);
});

test("Android bridge exchange diagnostics omit queries and response bodies", () => {
  assert.deepEqual(
    safeBridgeExchange("POST", "/v1/auth/otp/send", 202),
    {
      method: "POST",
      pathname: "/v1/auth/otp/send",
      status: 202,
    },
  );
});

test("Android driver reports the latest redacted bridge failure", async () => {
  const driver = new AndroidGoldenDriver({
    device: "zapna_pixel",
    mode: "demo",
    secretStore: {},
    diagnostics: {
      clearSafeFailures() {},
      latestSafeFailure() {
        return {
          method: "POST",
          pathname: "/v1/auth/otp/send",
          status: 426,
          code: "auth.unsupported_client_version",
        };
      },
    },
  });
  driver.command = async (args) => {
    if (args[0] === "wait") throw new Error("private command detail");
    return { exitCode: 0, stdout: "", stderr: "" };
  };
  await assert.rejects(
    driver.execute({
      actor: "customer",
      package: "com.zapna.customer",
      expected_outcome: "customer session resolved",
      steps: [{ action: "wait", selector: "id='golden-customer-otp-input'" }],
    }),
    /Android POST \/v1\/auth\/otp\/send failed with HTTP 426 \(auth\.unsupported_client_version\)/,
  );
});

test("Android driver reports its last safe API exchange when UI navigation stalls", async () => {
  const driver = new AndroidGoldenDriver({
    device: "zapna_pixel",
    mode: "demo",
    secretStore: {},
    diagnostics: {
      clearSafeFailures() {},
      latestSafeFailure() {
        return undefined;
      },
      latestSafeExchange() {
        return {
          method: "POST",
          pathname: "/v1/auth/otp/send",
          status: 202,
        };
      },
    },
  });
  driver.command = async (args) => {
    if (args[0] === "wait") throw new Error("Android golden step failed: wait");
    return { exitCode: 0, stdout: "", stderr: "" };
  };
  await assert.rejects(
    driver.execute({
      actor: "customer",
      package: "com.zapna.customer",
      expected_outcome: "customer session resolved",
      steps: [{ action: "wait", selector: "id='golden-customer-otp-input'" }],
    }),
    /last API exchange POST \/v1\/auth\/otp\/send HTTP 202/,
  );
});

test("Android step diagnostics name the durable selector without its entered value", () => {
  const description = safeStepDescription({
    action: "fill",
    selector: "id='golden-customer-phone-input'",
    value: "private-phone-sentinel",
  });
  assert.equal(description, "fill id='golden-customer-phone-input'");
  assert.doesNotMatch(description, /private-phone-sentinel/);
});

test("Android UI diagnostics extract only an allowlisted auth failure code", () => {
  const code = safeUIFailureCode(
    "@e4 id=golden-customer-send-error-client_type_error "
    + "text=private-phone-sentinel",
  );
  assert.equal(code, "android.auth.client_type_error");
  assert.equal(
    safeUIFailureCode("@e5 id=golden-customer-send-pending text=private-phone-sentinel"),
    "android.auth.send_pending",
  );
  assert.equal(
    safeUIFailureCode("@e6 id=golden-customer-phone-ready text=private-phone-sentinel"),
    "android.auth.phone_ready",
  );
  assert.equal(
    safeUIFailureCode("@e7 id=golden-customer-phone-not-ready text=private-phone-sentinel"),
    "android.auth.phone_not_ready",
  );
  assert.equal(safeUIFailureCode("private-phone-sentinel"), undefined);
});

test("Android UI diagnostics probe exact allowlisted selectors when snapshots omit ids", async () => {
  const driver = new AndroidGoldenDriver({
    device: "zapna_pixel",
    mode: "demo",
    secretStore: {},
  });
  driver.command = async (args) => {
    if (args[0] === "snapshot") return { exitCode: 0, stdout: "", stderr: "" };
    return {
      exitCode: args.includes("id='golden-customer-phone-not-ready'") ? 0 : 1,
      stdout: "",
      stderr: "",
    };
  };
  assert.equal(
    await driver.safeUIFailureCode("phase1-customer"),
    "android.auth.phone_not_ready",
  );
});

test("Android bridge stays loopback-only and forwards safe API responses", async () => {
  const upstream = await listenHTTP((request, response) => {
    assert.equal(request.url, "/health?surface=android");
    assert.equal(request.headers["x-request-id"], "bridge-request");
    response.writeHead(200, {
      "Content-Type": "application/json",
      "Set-Cookie": "zapna_session=opaque; HttpOnly; Path=/",
    });
    response.end('{"data":{"status":"healthy"}}');
  });
  const bridge = new AndroidHTTPBridge({
    origin: `http://127.0.0.1:${upstream.port}`,
    host: "127.0.0.1",
    port: 0,
  });
  await bridge.start();
  const address = bridge.server.address();
  try {
    const response = await fetch(`http://127.0.0.1:${address.port}/health?surface=android`, {
      headers: { "X-Request-ID": "bridge-request" },
    });
    assert.equal(response.status, 200);
    assert.deepEqual(await response.json(), { data: { status: "healthy" } });
    assert.match(response.headers.get("set-cookie"), /^zapna_session=opaque/);
  } finally {
    await bridge.close();
    await upstream.close();
  }
});

test("Android bridge classifies proxy transport failures without retaining request details", async () => {
  const bridge = new AndroidHTTPBridge({
    origin: "http://127.0.0.1:1",
    host: "127.0.0.1",
    port: 0,
  });
  await bridge.start();
  const address = bridge.server.address();
  try {
    const response = await fetch(`http://127.0.0.1:${address.port}/v1/auth/otp/send`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: '{"private":"must-not-survive"}',
    });
    assert.equal(response.status, 502);
    assert.deepEqual(bridge.latestSafeFailure(), {
      method: "POST",
      pathname: "/v1/auth/otp/send",
      status: 502,
      code: "android.bridge_unavailable",
      meta: { field: "bridge", reason_code: "upstream_fetch" },
    });
    assert.doesNotMatch(JSON.stringify(bridge.latestSafeFailure()), /must-not-survive/);
  } finally {
    await bridge.close();
  }
});

test("Android bridge recalculates buffered request length for the golden dispatcher", async () => {
  let receivedBody = "";
  const upstream = await listenHTTP(async (request, response) => {
    for await (const chunk of request) receivedBody += chunk;
    response.writeHead(202, { "Content-Type": "application/json" });
    response.end('{"data":{"state":"accepted"}}');
  });
  const dispatcher = new Agent();
  const bridge = new AndroidHTTPBridge({
    origin: `http://127.0.0.1:${upstream.port}`,
    dispatcher,
    host: "127.0.0.1",
    port: 0,
  });
  await bridge.start();
  const address = bridge.server.address();
  try {
    const response = await fetch(`http://127.0.0.1:${address.port}/v1/auth/otp/send`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: '{"surface":"customer_app"}',
    });
    assert.equal(response.status, 202);
    assert.equal(receivedBody, '{"surface":"customer_app"}');
    assert.equal(bridge.latestSafeFailure(), undefined);
  } finally {
    await bridge.close();
    await dispatcher.close();
    await upstream.close();
  }
});

test("Android bridge retains only the verified native session and device proof in private storage", async () => {
  const proof = `v1:11111111-1111-4111-8111-111111111111:${"a".repeat(43)}`;
  const token = "native-session-test-token";
  const stored = new Map();
  const upstream = await listenHTTP(async (request, response) => {
    for await (const _chunk of request) {
      // Consume the bounded request body without retaining phone or OTP fields.
    }
    response.writeHead(200, {
      "Content-Type": "application/json",
      "X-Zapna-Native-Session": token,
    });
    response.end('{"data":{"identity_context":{"actor_type":"customer"}}}');
  });
  const bridge = new AndroidHTTPBridge({
    origin: `http://127.0.0.1:${upstream.port}`,
    secretStore: {
      async write(name, value) {
        stored.set(name, value);
      },
    },
    host: "127.0.0.1",
    port: 0,
  });
  bridge.beginSessionCapture("customer");
  await bridge.start();
  const address = bridge.server.address();
  try {
    const response = await fetch(`http://127.0.0.1:${address.port}/v1/auth/otp/verify`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        client_surface: "customer_app",
        phone_e164: "+919999999999",
        otp_code: "000000",
        device_binding_proof: proof,
      }),
    });
    assert.equal(response.status, 200);
    assert.equal(stored.get("customer.device-proof"), proof);
    assert.equal(stored.get("customer.bearer"), token);
    assert.deepEqual([...stored.keys()].sort(), ["customer.bearer", "customer.device-proof"]);
  } finally {
    bridge.endSessionCapture("customer");
    await bridge.close();
    await upstream.close();
  }
});

async function listenHTTP(handler) {
  const { createServer } = await import("node:http");
  const server = createServer(handler);
  await new Promise((resolve, reject) => {
    server.once("error", reject);
    server.listen(0, "127.0.0.1", resolve);
  });
  return {
    port: server.address().port,
    close: async () => await new Promise((resolve, reject) => {
      server.close((error) => (error ? reject(error) : resolve()));
    }),
  };
}

function previewRow(sheet, row, id, hash, stock) {
  return {
    coordinate: {
      source_sheet_name: sheet,
      source_row_number: row,
      staged_row_id: id,
      row_sha256: hash,
    },
    decision_version: 1,
    issues: [],
    duplicate_candidates: [],
    candidate: {
      fields: {
        item_code: `SKU-${row}`,
        product_name: `Product ${row}`,
        category_hint: "Pilot category",
        catalog_kind: "packaged",
        pack_size: "1",
        unit_of_measure: "pack",
        selling_price_paise: "1000",
        stock_quantity: stock,
      },
    },
    observation: {
      kind: "operator_attested",
      source_reference: `golden:${row}`,
      original_value: stock,
      timezone: "Asia/Kolkata",
      precision: "exact",
      evidence_hash: `sha256:${String(row).padStart(64, "0")}`,
    },
  };
}

async function fixtureConfig(deviceMode, mode = "demo") {
  const root = await mkdtemp(path.join(tmpdir(), "zapna-golden-"));
  const repoRoot = path.join(root, "repo");
  const privateRoot = path.join(root, "private");
  const configPath = path.join(root, "config.json");
  const config = {
    mode,
    demo: mode === "demo",
    target: "single-vm",
    catalog_mode: "sampled",
    device_mode: deviceMode,
    device: "zapna_pixel",
    private_root: privateRoot,
    api_origin: "https://example.test",
    ...(deviceMode === "android"
      ? {
          android: {
            bridge: { host: "127.0.0.1", port: 18080 },
            app_api_origin: "http://10.0.2.2:18080",
            stages: {},
          },
        }
      : {}),
    runtime,
    deployment: {},
    ...(mode === "demo"
      ? { secret_files: { demo_otp_code: path.join(privateRoot, "demo-otp-code") } }
      : {}),
  };
  await mkdir(repoRoot, { recursive: true });
  await ensurePrivateRoot(privateRoot);
  await writeFile(configPath, JSON.stringify(config), "utf8");
  return { root, repoRoot, privateRoot, configPath, config };
}
