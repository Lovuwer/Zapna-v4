import assert from "node:assert/strict";
import { execFile } from "node:child_process";
import { readFile } from "node:fs/promises";
import { resolve } from "node:path";
import { promisify } from "node:util";
import { test } from "node:test";

const execFileAsync = promisify(execFile);
const gate = await import("./source-truth-flow-gate.ts");
const guardrailGate = await import("./source-truth-guardrail-gate.ts");
const flowCliPath = resolve("scripts/repo/source-truth-flow-gate.ts");
const guardrailCliPath = resolve("scripts/repo/source-truth-guardrail-gate.ts");
const canonicalSafeRefPattern = "^(?:(?:upload|parse_run|mapping_run|import_run|listing|order):(?![A-Za-z0-9_.:-]*(?:91|0)?[6-9](?:[_.:-]*[0-9]){9})(?![A-Za-z0-9_.:-]*(?:pay|payment|pos|pos[-_]?payload|card|upi|txn|razorpay|msg91|twilio|provider|provider[-_]?payload|customer|raw[-_]?row|raw[-_]?stock|prompt|signed[-_]?url|object[-_]?key|pi))[A-Za-z0-9][A-Za-z0-9_-]{0,127}|flag:source_truth\\.(?:(?:live[_.-]pos[_.-]authority|pos[_.-]authority|checkout[_.-]pos[_.-]authority|ai[_.-]publish[_.-]authority|ai[_.-]direct[_.-]publish|pos[_.-]writeback|direct[_.-]erp[_.-]access|erp[_.-]direct[_.-]access)|(?![A-Za-z0-9_.:-]*(?:91|0)?[6-9](?:[_.:-]*[0-9]){9})(?![A-Za-z0-9_.:-]*(?:pay|payment|pos[-_]?payload|card|upi|txn|razorpay|msg91|twilio|provider|provider[-_]?payload|customer|raw[-_]?row|raw[-_]?stock|prompt|signed[-_]?url|object[-_]?key|pi))[A-Za-z0-9][A-Za-z0-9_.-]{0,127}))$";

function sourceTruthSchemas() {
  return {
    SourceTruthGuardrailCheckRequest: {
      properties: {
        source_spec: { enum: ["V2-029", "V2-033", "V2-035", "V2-025", "V2-024"] },
        current_state: { enum: ["source_evidence_uploaded", "source_evidence_staged", "mapping_suggested", "publish_review_pending", "publish_approved_not_applied", "zapna_published_authority", "import_paused"] },
        proposed_action: { enum: ["checkout_authority", "publish_apply", "phase2_pos_writeback_failure", "feature_flag_update"] },
        safe_ref: { pattern: canonicalSafeRefPattern },
      },
    },
    SourceTruthGuardrailCheckResponse: {
      properties: {
        guardrail_code: {
          enum: [
            "guardrail.source_file_not_checkout_authority",
            "guardrail.staged_row_not_checkout_authority",
            "guardrail.ai_not_publish_authority",
            "guardrail.approval_required_before_apply",
            "guardrail.published_catalog_required_for_checkout",
            "guardrail.pending_import_invisible_to_customer",
            "guardrail.phase2_pos_not_phase1_blocker",
            "guardrail.domain_guard_cannot_weaken_security",
          ],
        },
      },
    },
  };
}

function sourceTruthInternalOperation(overrides = {}) {
  const publishedExample = {
    source_spec: "V2-024",
    current_state: "zapna_published_authority",
    proposed_action: "checkout_authority",
    safe_ref: "listing:listing-001",
  };
  return {
    operationId: "checkSourceTruthGuardrail",
    "x-zapna-namespace-path-prefix": "/v1/internal",
    "x-zapna-auth-class": "service_token",
    "x-zapna-tenant-source": "worker_source",
    "x-zapna-capability": "source_truth.guardrail.check",
    "x-zapna-idempotency-scope": "source_truth.guardrail.check.v1",
    "x-zapna-example": publishedExample,
    requestBody: {
      content: {
        "application/json": {
          example: publishedExample,
          schema: { $ref: "#/components/schemas/SourceTruthGuardrailCheckRequest" },
        },
      },
    },
    ...overrides,
  };
}

test("authority matrix fixture covers every stable V2-032 guardrail code", async () => {
  const matrix = JSON.parse(await readFile("services/core/internal/sourcetruth/fixtures/authority_matrix.json", "utf8"));
  const checks = gate.checkAuthorityMatrix("services/core/internal/sourcetruth/fixtures/authority_matrix.json", matrix);

  assert.equal(checks.every((check) => check.status !== "fail"), true, JSON.stringify(checks, null, 2));
});

test("checkout fixtures prove published-only pass and staged/live-POS authority blocks", async () => {
  for (const path of [
    "scripts/repo/fixtures/v2-032/checkout-from-published.valid.json",
    "scripts/repo/fixtures/v2-032/checkout-from-staged-row.invalid.json",
  ]) {
    const fixture = JSON.parse(await readFile(path, "utf8"));
    const checks = gate.checkCheckoutFixture(path, fixture);

    assert.equal(checks.every((check) => check.status !== "fail"), true, `${path}: ${JSON.stringify(checks, null, 2)}`);
  }
});

test("checkout fixture privacy rejects address and support free-text leakage", () => {
  const checks = gate.checkCheckoutFixture("bad.valid.json", {
    source_spec: "V2-024",
    current_state: "zapna_published_authority",
    proposed_action: "checkout_authority",
    checkout_authority: "zapna_published_catalog_stock",
    forbidden_authority_sources: ["staged_row", "support_diagnostics"],
    support_address: "12 MG Road",
    expected: {
      result: "passed",
      guardrail_code: "guardrail.published_catalog_required_for_checkout",
    },
  });

  assert.equal(
    checks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FLOW-FIXTURE-PRIVACY"),
    true,
    JSON.stringify(checks, null, 2),
  );
});

test("OpenAPI checker rejects customer checkout authority from staged rows", () => {
  const checks = gate.checkOpenAPIDocument("bad.openapi.json", {
    components: {
      schemas: sourceTruthSchemas(),
    },
    paths: {
      "/v1/internal/source-truth/guardrails/check": {
        post: sourceTruthInternalOperation(),
      },
      "/v1/checkout/source": {
        get: {
          operationId: "badCheckoutSource",
          description: "Customer checkout authority reads staged rows from parse_run evidence.",
        },
      },
    },
  });

  assert.equal(
    checks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FLOW-OPENAPI-CUSTOMER-AUTHORITY"),
    true,
    JSON.stringify(checks, null, 2),
  );
});

test("public OpenAPI boundary rejects the internal source-truth assertion route", () => {
  const checks = gate.checkPublicOpenAPIDocument("storefront.openapi.json", {
    components: { schemas: sourceTruthSchemas() },
    paths: {
      "/v1/internal/source-truth/guardrails/check": {
        post: sourceTruthInternalOperation(),
      },
    },
  });

  assert.equal(
    checks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FLOW-OPENAPI-PUBLIC-BOUNDARY"),
    true,
    JSON.stringify(checks, null, 2),
  );
});

test("public OpenAPI boundary accepts a pruned source-truth assertion contract", () => {
  const checks = gate.checkPublicOpenAPIDocument("storefront.openapi.json", {
    components: { schemas: {} },
    paths: {},
  });

  assert.equal(checks.every((check) => check.status !== "fail"), true, JSON.stringify(checks, null, 2));
});

test("public OpenAPI boundary rejects the internal assertion path under any method", () => {
  const checks = gate.checkPublicOpenAPIDocument("storefront.openapi.json", {
    components: { schemas: {} },
    paths: {
      "/v1/internal/source-truth/guardrails/check": {
        get: { operationId: "wrongMethodStillInternal" },
      },
    },
  });

  assert.equal(
    checks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FLOW-OPENAPI-PUBLIC-BOUNDARY"),
    true,
    JSON.stringify(checks, null, 2),
  );
});

test("OpenAPI checker rejects assertion request-body checkout examples from source evidence", () => {
  const checks = gate.checkOpenAPIDocument("bad.openapi.json", {
    components: { schemas: sourceTruthSchemas() },
    paths: {
      "/v1/internal/source-truth/guardrails/check": {
        post: sourceTruthInternalOperation({
          requestBody: {
            content: {
              "application/json": {
                example: {
                  source_spec: "V2-029",
                  current_state: "source_evidence_uploaded",
                  proposed_action: "checkout_authority",
                  safe_ref: "listing:listing-001",
                },
              },
            },
          },
        }),
      },
    },
  });

  assert.equal(
    checks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FLOW-OPENAPI-ASSERTION-ROUTE"),
    true,
    JSON.stringify(checks, null, 2),
  );
});

test("OpenAPI checker rejects assertion request-body examples maps from source evidence", () => {
  const publishedExample = {
    source_spec: "V2-024",
    current_state: "zapna_published_authority",
    proposed_action: "checkout_authority",
    safe_ref: "listing:listing-001",
  };
  const checks = gate.checkOpenAPIDocument("bad.openapi.json", {
    components: { schemas: sourceTruthSchemas() },
    paths: {
      "/v1/internal/source-truth/guardrails/check": {
        post: sourceTruthInternalOperation({
          requestBody: {
            content: {
              "application/json": {
                example: publishedExample,
                examples: {
                  unsafeUploadCheckout: {
                    value: {
                      source_spec: "V2-029",
                      current_state: "source_evidence_uploaded",
                      proposed_action: "checkout_authority",
                      safe_ref: "listing:listing-001",
                    },
                  },
                },
              },
            },
          },
        }),
      },
    },
  });

  assert.equal(
    checks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FLOW-OPENAPI-ASSERTION-ROUTE"),
    true,
    JSON.stringify(checks, null, 2),
  );
});

test("OpenAPI checker rejects assertion response examples with unsafe safe refs", () => {
  const checks = gate.checkOpenAPIDocument("bad.openapi.json", {
    components: { schemas: sourceTruthSchemas() },
    paths: {
      "/v1/internal/source-truth/guardrails/check": {
        post: sourceTruthInternalOperation({
          responses: {
            200: {
              content: {
                "application/json": {
                  examples: {
                    unsafeCustomerRef: {
                      value: {
                        data: {
                          result: "blocked",
                          guardrail_code: "guardrail.source_file_not_checkout_authority",
                          safe_ref: "listing:customer-9876543210",
                        },
                      },
                    },
                  },
                },
              },
            },
          },
        }),
      },
    },
  });

  assert.equal(
    checks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FLOW-OPENAPI-ASSERTION-ROUTE"),
    true,
    JSON.stringify(checks, null, 2),
  );
});

test("OpenAPI checker rejects weak safe_ref schema patterns", () => {
  const schemas = sourceTruthSchemas();
  schemas.SourceTruthGuardrailCheckRequest.properties.safe_ref.pattern = "^flag:source_truth\\.";
  const checks = gate.checkOpenAPIDocument("weak-safe-ref.openapi.json", {
    components: { schemas },
    paths: {
      "/v1/internal/source-truth/guardrails/check": {
        post: sourceTruthInternalOperation(),
      },
    },
  });

  assert.equal(
    checks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FLOW-OPENAPI-SCHEMAS"),
    true,
    JSON.stringify(checks, null, 2),
  );
});

test("generated client checker rejects assertion examples from source evidence", () => {
  const text = `
export interface paths {
  "/v1/internal/source-truth/guardrails/check": {
    post: operations["checkSourceTruthGuardrail"];
  };
}
export interface components {
  schemas: {
    SourceTruthGuardrailCheckRequest: "V2-024" | "zapna_published_authority" | "checkout_authority" | "source_truth.guardrail_checks.enabled";
    SourceTruthGuardrailCheckResponse:
      "guardrail.source_file_not_checkout_authority" |
      "guardrail.staged_row_not_checkout_authority" |
      "guardrail.ai_not_publish_authority" |
      "guardrail.approval_required_before_apply" |
      "guardrail.published_catalog_required_for_checkout" |
      "guardrail.pending_import_invisible_to_customer" |
      "guardrail.phase2_pos_not_phase1_blocker" |
      "guardrail.domain_guard_cannot_weaken_security";
  };
}
export interface operations {
    checkSourceTruthGuardrail: {
    requestBody: {
      content: {
        /** @example {
         * "source_spec": "V2-029",
         * "current_state": "source_evidence_uploaded",
         * "proposed_action": "checkout_authority",
         * "safe_ref": "listing:listing-001"
         * } */
        "application/json": components["schemas"]["SourceTruthGuardrailCheckRequest"];
      };
    };
  };
}
`;
  const checks = gate.checkGeneratedClient("bad.ts", text);

  assert.equal(
    checks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FLOW-GENERATED-CLIENT"),
    true,
    JSON.stringify(checks, null, 2),
  );
});

test("generated client checker rejects assertion response examples with unsafe safe refs", () => {
  const text = `
export interface paths {
  "/v1/internal/source-truth/guardrails/check": {
    post: operations["checkSourceTruthGuardrail"];
  };
}
export interface components {
  schemas: {
    SourceTruthGuardrailCheckRequest: "V2-024" | "zapna_published_authority" | "checkout_authority" | "source_truth.guardrail_checks.enabled";
    SourceTruthGuardrailCheckResponse:
      "guardrail.source_file_not_checkout_authority" |
      "guardrail.staged_row_not_checkout_authority" |
      "guardrail.ai_not_publish_authority" |
      "guardrail.approval_required_before_apply" |
      "guardrail.published_catalog_required_for_checkout" |
      "guardrail.pending_import_invisible_to_customer" |
      "guardrail.phase2_pos_not_phase1_blocker" |
      "guardrail.domain_guard_cannot_weaken_security";
  };
}
export interface operations {
    checkSourceTruthGuardrail: {
        requestBody: {
            content: {
                /** @example {
                 * "source_spec": "V2-024",
                 * "current_state": "zapna_published_authority",
                 * "proposed_action": "checkout_authority",
                 * "safe_ref": "listing:listing-001"
                 * } */
                "application/json": components["schemas"]["SourceTruthGuardrailCheckRequest"];
            };
        };
        responses: {
            200: {
                content: {
                    /** @example {
                     * "data": {
                     *   "result": "blocked",
                     *   "guardrail_code": "guardrail.source_file_not_checkout_authority",
                     *   "safe_ref": "listing:customer-9876543210"
                     * }
                     * } */
                    "application/json": components["schemas"]["SourceTruthGuardrailCheckEnvelope"];
                };
            };
        };
    };
}
`;
  const checks = gate.checkGeneratedClient("bad.ts", text);

  assert.equal(
    checks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FLOW-GENERATED-CLIENT"),
    true,
    JSON.stringify(checks, null, 2),
  );
});

test("generated public client accepts the pruned internal source-truth contract", () => {
  const checks = gate.checkGeneratedClient("public.ts", "export interface paths {}\nexport interface operations {}\n");

  assert.equal(checks.every((check) => check.status !== "fail"), true, JSON.stringify(checks, null, 2));
});

test("route metadata checker rejects customer checkout metadata from staged rows", () => {
  const text = `
    "/v1/internal/source-truth/guardrails/check"
    "checkSourceTruthGuardrail"
    "source_truth.guardrail.check"
    TenantSourceWorker
    AuthClassServiceToken
    "internal-source-truth"
    "source_truth.guardrail.check.v1"
    "V2-024"
    "zapna_published_authority"
    "checkout_authority"
    "listing:listing-001"

    RouteRecord{
      Path: "/v1/customer/cart/source",
      OperationID: "checkoutFromStagedRows",
      Example: map[string]any{"authority_source": "staged_row", "proposed_action": "checkout_authority"},
    }
  `;
  const checks = gate.checkRouteMetadataSource("route_record.go", text);

  assert.equal(
    checks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FLOW-ROUTE-METADATA-CUSTOMER-AUTHORITY"),
    true,
    JSON.stringify(checks, null, 2),
  );
});

test("route metadata checker rejects scattered source-truth tokens outside the internal route block", () => {
  const text = `
    func sourceTruthGuardrailCheckRouteRecord() RouteRecord {
      record := baseRouteRecord(http.MethodPost, "/v1/internal/source-truth/guardrails/check", "checkSourceTruthGuardrail", "source_truth.guardrail.check", AuthClassBearer, "public", false)
      return normalizeRouteRecord(record)
    }

    var unrelatedSourceTruthTokens = []string{
      "TenantSourceWorker",
      "AuthClassServiceToken",
      "internal-source-truth",
      "source_truth.guardrail.check.v1",
      "V2-024",
      "zapna_published_authority",
      "checkout_authority",
      "listing:listing-001",
    }
  `;
  const checks = gate.checkRouteMetadataSource("route_record.go", text);

  assert.equal(
    checks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FLOW-ROUTE-METADATA"),
    true,
    JSON.stringify(checks, null, 2),
  );
});

test("artifact privacy checker rejects raw address leakage", () => {
  const checks = gate.checkPrivacyArtifactText("artifacts/v2-032/slice04/bad.json", JSON.stringify({
    support_address: "12 MG Road",
  }));

  assert.equal(
    checks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FLOW-ARTIFACT-PRIVACY"),
    true,
    JSON.stringify(checks, null, 2),
  );
});

test("artifact privacy checker rejects leaks in standard metadata fields", () => {
  for (const [name, artifact] of [
    ["message", { message: "customer phone 9876543210" }],
    ["action", { action: "Remove provider_payload before publishing evidence" }],
    ["paths", { paths: ["https://storage.example/upload?X-Amz-Signature=secret"] }],
  ]) {
    const checks = gate.checkPrivacyArtifactText(`artifacts/v2-032/slice04/${name}.json`, JSON.stringify(artifact));

    assert.equal(
      checks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FLOW-ARTIFACT-PRIVACY"),
      true,
      `${name}: ${JSON.stringify(checks, null, 2)}`,
    );
  }
});

test("privacy checker rejects India identity-shaped fixture and artifact values", () => {
  const fixtureChecks = gate.checkCheckoutFixture("bad.valid.json", {
    source_spec: "V2-024",
    current_state: "zapna_published_authority",
    proposed_action: "checkout_authority",
    checkout_authority: "zapna_published_catalog_stock",
    forbidden_authority_sources: ["staged_row", "support_diagnostics"],
    operator_identity_ref: "ABCDE1234F",
    expected: {
      result: "passed",
      guardrail_code: "guardrail.published_catalog_required_for_checkout",
    },
  });
  const artifactChecks = gate.checkPrivacyArtifactText("artifacts/v2-032/slice04/identity.json", JSON.stringify({
    message: "identity evidence 1234 5678 9012",
  }));

  assert.equal(
    fixtureChecks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FLOW-FIXTURE-PRIVACY"),
    true,
    JSON.stringify(fixtureChecks, null, 2),
  );
  assert.equal(
    artifactChecks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FLOW-ARTIFACT-PRIVACY"),
    true,
    JSON.stringify(artifactChecks, null, 2),
  );
});

test("artifact privacy checker allows UUID-only evidence references", () => {
  const checks = gate.checkPrivacyArtifactText("artifacts/v2-032/slice04/uuid-evidence.json", JSON.stringify({
    event_id: "44444444-4444-4444-8444-444444444444",
    audit_event_id: "55555555-5555-4555-8555-555555555555",
    store_id: "11111111-1111-4111-8111-111111111111",
    outlet_id: "22222222-2222-4222-8222-222222222222",
  }));

  assert.equal(
    checks.every((check) => check.status !== "fail"),
    true,
    JSON.stringify(checks, null, 2),
  );
});

test("collector includes Slice 04 artifact privacy checks", async () => {
  const checks = await gate.collectSourceTruthFlowChecks(process.cwd(), "V2-032");

  assert.equal(checks.some((check) => check.code === "SOURCE-TRUTH-FLOW-ARTIFACT-PRIVACY"), true);
});

test("collector passes on the repository Slice 04 flow artifacts", async () => {
  const checks = await gate.collectSourceTruthFlowChecks(process.cwd(), "V2-032");

  assert.equal(checks.every((check) => check.status !== "fail"), true, JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2));
  assert.equal(checks.some((check) => check.code === "SOURCE-TRUTH-FLOW-CHECKED-FILES"), true);
});

test("source-truth guardrail collector includes flow checks for V2-032", async () => {
  const checks = await guardrailGate.collectSourceTruthGuardrailChecks(process.cwd(), "V2-032");

  assert.equal(checks.some((check) => check.code === "SOURCE-TRUTH-FLOW-CHECKED-FILES"), true);
  assert.equal(checks.filter((check) => check.code?.startsWith("SOURCE-TRUTH-FLOW-") && check.status === "fail").length, 0);
});

test("package.json exposes the source-truth flow command", async () => {
  const pkg = JSON.parse(await readFile("package.json", "utf8"));

  assert.equal(pkg.scripts["source-truth:flow"], "node --experimental-strip-types scripts/repo/source-truth-flow-gate.ts");
  assert.equal(pkg.scripts["source-truth:guardrail"], "node --experimental-strip-types scripts/repo/source-truth-guardrail-gate.ts");
});

test("flow CLI emits JSON gate output for V2-032", async () => {
  const { stdout } = await execFileAsync(process.execPath, [
    "--experimental-strip-types",
    flowCliPath,
    "--spec",
    "V2-032",
    "--report",
    "json",
  ]);
  const output = JSON.parse(stdout);

  assert.equal(output.schema_version, "gate-output.v1");
  assert.equal(output.gate, "source-truth:flow");
  assert.equal(output.status, "pass");
  assert.equal(output.summary.failed, 0);
});

test("guardrail CLI emits flow checks for V2-032", async () => {
  const { stdout } = await execFileAsync(process.execPath, [
    "--experimental-strip-types",
    guardrailCliPath,
    "--spec",
    "V2-032",
    "--report",
    "json",
  ]);
  const output = JSON.parse(stdout);

  assert.equal(output.gate, "source-truth:guardrail");
  assert.equal(output.status, "pass");
  assert.equal(output.checks.some((check) => check.code === "SOURCE-TRUTH-FLOW-CHECKED-FILES"), true);
});
