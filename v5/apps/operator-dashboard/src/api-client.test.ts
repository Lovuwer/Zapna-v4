import { describe, expect, it } from "vitest";
import { createOperatorDashboardApiClient } from "./api-client";

const testDeviceBindingProof = async () => "opaque-device-proof";
const uploadSha256 = `sha256:${"a".repeat(64)}`;

describe("operator generated client boundary", () => {
  it("rejects bearer mode without a transient provider", () => {
    expect(() => createOperatorDashboardApiClient({ baseUrl: "https://api.example.test", authMode: "bearer" })).toThrow("bearer_auth_token_provider_required");
  });

  it("rejects ambiguous cookie plus bearer configuration", () => {
    expect(() => createOperatorDashboardApiClient({ baseUrl: "https://api.example.test", authMode: "cookie", authToken: async () => "sentinel" })).toThrow("cookie_bearer_ambiguity");
  });

  it("constructs cookie mode without persisting a credential", () => {
    const client = createOperatorDashboardApiClient({ baseUrl: "https://api.example.test", authMode: "cookie", fetch: async () => new Response(null, { status: 503 }) });
    expect(client.generated).toBeTruthy();
  });

  it("adds a transient device-binding proof to protected import requests only", async () => {
    const requests: Request[] = [];
    const proofSignals: Array<AbortSignal | undefined> = [];
    const client = createOperatorDashboardApiClient({
      baseUrl: "https://api.example.test",
      authMode: "cookie",
      deviceBindingProof: async (signal) => {
        proofSignals.push(signal);
        return " opaque-device-proof ";
      },
      fetch: async (request) => {
        requests.push(request);
        return new Response(JSON.stringify({
          data: {},
          meta: { api_version: "v1", request_id: "request-1", served_at: new Date().toISOString() }
        }), { status: 200, headers: { "content-type": "application/json" } });
      }
    });

    await client.readImportRun({
      importRunId: "11111111-1111-4111-8111-111111111111",
      scope: { storeId: "store-1", outletId: "outlet-1" }
    });
    await client.getAuthSessionContext({
      idempotencyKey: "session-1",
      deviceBindingProof: "opaque-device-proof"
    });

    expect(requests[0].headers.get("X-Device-Binding-Proof")).toBe("opaque-device-proof");
    expect(requests[1].headers.get("X-Device-Binding-Proof")).toBeNull();
    expect(proofSignals).toHaveLength(1);
    expect(proofSignals[0]).toBeInstanceOf(AbortSignal);
  });

  it("reads the authenticated operator workspace through the protected generated route", async () => {
    const requests: Request[] = [];
    const client = createOperatorDashboardApiClient({
      baseUrl: "https://api.example.test",
      authMode: "cookie",
      deviceBindingProof: testDeviceBindingProof,
      fetch: async (request) => {
        requests.push(request);
        return new Response(JSON.stringify({
          data: {
            actor_id: "11111111-1111-4111-8111-111111111111",
            tenant_id: "22222222-2222-4222-8222-222222222222",
            store_id: "33333333-3333-4333-8333-333333333333",
            outlet_id: "44444444-4444-4444-8444-444444444444",
            name: "Pilot supermarket",
            status: "setup"
          },
          meta: { api_version: "v1", request_id: "request-1", served_at: new Date().toISOString() }
        }), { status: 200, headers: { "content-type": "application/json" } });
      }
    });

    const result = await client.readOperatorWorkspace({});

    expect(result.ok).toBe(true);
    if (result.ok) expect(result.data.outlet_id).toBe("44444444-4444-4444-8444-444444444444");
    expect(new URL(requests[0].url).pathname).toBe("/v1/operator/workspace");
    expect(requests[0].headers.get("X-Device-Binding-Proof")).toBe("opaque-device-proof");
    expect(requests[0].credentials).toBe("include");
  });

  it("requests raw staged values only when the caller explicitly needs source evidence", async () => {
    const requests: Request[] = [];
    const client = createOperatorDashboardApiClient({
      baseUrl: "https://api.example.test",
      authMode: "cookie",
      deviceBindingProof: testDeviceBindingProof,
      fetch: async (request) => {
        requests.push(request);
        return new Response(JSON.stringify({
          data: {
            rows: [],
            page: { limit: 25, next_cursor: "", has_more: false, sort: "source_sheet_name,source_row_number,staged_row_id" },
          },
          meta: { api_version: "v1", request_id: "request-raw-1", served_at: new Date().toISOString() }
        }), { status: 200, headers: { "content-type": "application/json" } });
      }
    });

    await client.listParseRows({
      parseRunId: "11111111-1111-4111-8111-111111111111",
      scope: { storeId: "store-1", outletId: "outlet-1" },
      pageSize: 25,
      includeRaw: true,
    });

    const url = new URL(requests[0].url);
    expect(url.pathname).toBe("/v1/imports/parse-runs/11111111-1111-4111-8111-111111111111/rows");
    expect(url.searchParams.get("include_raw")).toBe("true");
  });

  it("reads persisted operator orders through the protected generated route", async () => {
    const requests: Request[] = [];
    const client = createOperatorDashboardApiClient({
      baseUrl: "https://api.example.test",
      authMode: "cookie",
      deviceBindingProof: testDeviceBindingProof,
      fetch: async (request) => {
        requests.push(request);
        return new Response(JSON.stringify({
          data: [{
            order_id: "55555555-5555-4555-8555-555555555555",
            order_number: "ZPN-1001",
            payment_method: "cod",
            status: "packed",
            lines: [{
              listing_id: "66666666-6666-4666-8666-666666666666",
              product_id: "77777777-7777-4777-8777-777777777777",
              order_line_id: "88888888-8888-4888-8888-888888888888",
              approved_name: "Toor dal",
              quantity: 2,
              state: "picked",
              unit_price_paise: 15900,
              line_total_paise: 31800,
              pack_snapshot: {}
            }],
            subtotal_paise: 31800,
            delivery_fee_paise: 2500,
            total_paise: 34300,
            cod_due_paise: 34300,
            cod_collected_paise: 0,
            picker_task_state: "packed",
            delivery_task_state: "available",
            window_snapshot: {},
            updated_at: "2026-08-12T00:00:00Z",
            version: 7
          }],
          meta: { api_version: "v1", request_id: "request-1", served_at: new Date().toISOString() }
        }), { status: 200, headers: { "content-type": "application/json" } });
      }
    });

    const result = await client.listOperatorOrders({});

    expect(result.ok).toBe(true);
    if (result.ok) expect(result.data[0]?.order_id).toBe("55555555-5555-4555-8555-555555555555");
    expect(new URL(requests[0].url).pathname).toBe("/v1/operator/orders");
    expect(requests[0].headers.get("X-Device-Binding-Proof")).toBe("opaque-device-proof");
    expect(requests[0].credentials).toBe("include");
  });

  it("acquires and sends a device-binding proof for step-up verification", async () => {
    const requests: Request[] = [];
    let proofCalls = 0;
    const client = createOperatorDashboardApiClient({
      baseUrl: "https://api.example.test",
      authMode: "cookie",
      deviceBindingProof: async () => {
        proofCalls += 1;
        return "opaque-device-proof";
      },
      fetch: async (request) => {
        requests.push(request);
        return new Response(JSON.stringify({
          data: {},
          meta: { api_version: "v1", request_id: "request-1", served_at: new Date().toISOString() }
        }), { status: 200, headers: { "content-type": "application/json" } });
      }
    });

    await client.verifyAuthStepUpChallenge({
      challengeId: "challenge-1",
      nonce: "nonce-1",
      proofMethod: "totp",
      proofEvidenceRef: "evidence-1",
      idempotencyKey: "verify-1"
    });

    expect(requests[0].headers.get("X-Device-Binding-Proof")).toBe("opaque-device-proof");
    expect(proofCalls).toBe(1);
  });

  it("fails closed before transport when the transient device proof is unavailable", async () => {
    let fetchCalls = 0;
    const client = createOperatorDashboardApiClient({
      baseUrl: "https://api.example.test",
      authMode: "cookie",
      deviceBindingProof: async () => "",
      fetch: async () => {
        fetchCalls += 1;
        return new Response(null, { status: 200 });
      }
    });

    const result = await client.readImportRun({
      importRunId: "11111111-1111-4111-8111-111111111111",
      scope: { storeId: "store-1", outletId: "outlet-1" }
    });

    expect(result.ok).toBe(false);
    if (!result.ok) expect(result.error.code).toBe("system.dependency_unready");
    expect(fetchCalls).toBe(0);
  });

  it("fails closed before non-auth transport when the proof source is missing", async () => {
    let fetchCalls = 0;
    const client = createOperatorDashboardApiClient({
      baseUrl: "https://api.example.test",
      authMode: "cookie",
      fetch: async () => {
        fetchCalls += 1;
        return new Response(null, { status: 200 });
      }
    });

    const result = await client.readImportRun({
      importRunId: "11111111-1111-4111-8111-111111111111",
      scope: { storeId: "store-1", outletId: "outlet-1" }
    });

    expect(result.ok).toBe(false);
    if (!result.ok) expect(result.error.code).toBe("system.dependency_unready");
    expect(fetchCalls).toBe(0);
  });

  it("unwraps generated response envelopes before exposing backend facts", async () => {
    const client = createOperatorDashboardApiClient({
      baseUrl: "https://api.example.test",
      authMode: "cookie",
      deviceBindingProof: testDeviceBindingProof,
      fetch: async () => new Response(JSON.stringify({ data: { upload_id: "upload-1", transfer: { url: "https://storage.example.test/post", expires_at: new Date(Date.now() + 30_000).toISOString(), fields: { policy: "p", signature: "s" } } }, meta: { api_version: "v1", request_id: "request-1", served_at: new Date().toISOString() } }), { status: 201, headers: { "content-type": "application/json" } })
    });
    const result = await client.createUpload({ kind: "fresh_produce_sheet", filename: "fixture.csv", contentType: "text/csv", sizeBytes: 12, sha256: uploadSha256, idempotencyKey: "idem-1", scope: { storeId: "store-1", outletId: "outlet-1" } });
    expect(result.ok).toBe(true);
    if (result.ok) expect(result.data.upload_id).toBe("upload-1");
  });

  it("binds the ordinary stock upload lifecycle to the authenticated store and outlet", async () => {
    const requests: Request[] = [];
    const client = createOperatorDashboardApiClient({
      baseUrl: "https://api.example.test",
      authMode: "cookie",
      deviceBindingProof: testDeviceBindingProof,
      fetch: async (request) => {
        requests.push(request);
        const path = new URL(request.url).pathname;
        return new Response(JSON.stringify(path === "/v1/uploads/stock-sheets" ? {
          data: {
            upload_id: "upload-1",
            transfer: {
              url: "https://storage.example.test/post",
              expires_at: new Date(Date.now() + 30_000).toISOString(),
              fields: { policy: "p", signature: "s" }
            }
          }
        } : {
          data: {
            upload_id: "upload-1",
            state: "ready",
            scan_state: "clean",
            processing_state: "complete"
          }
        }), { status: path === "/v1/uploads/stock-sheets" ? 201 : 200, headers: { "content-type": "application/json" } });
      }
    });

    const result = await client.createUpload({
      kind: "stock_sheet",
      filename: "fixture.xlsx",
      contentType: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
      sizeBytes: 12,
      sha256: uploadSha256,
      idempotencyKey: "idem-stock-1",
      scope: { storeId: "store-1", outletId: "outlet-1" }
    });
    await client.finalizeUpload({
      uploadId: "upload-1",
      scope: { storeId: "store-1", outletId: "outlet-1" },
      idempotencyKey: "idem-finalize-1"
    });
    await client.cancelUpload({
      uploadId: "upload-1",
      scope: { storeId: "store-1", outletId: "outlet-1" },
      idempotencyKey: "idem-cancel-1"
    });

    expect(result.ok).toBe(true);
    expect(requests).toHaveLength(3);
    expect(new URL(requests[0].url).pathname).toBe("/v1/uploads/stock-sheets");
    expect(requests[0].headers.get("X-Zapna-Store-ID")).toBe("store-1");
    expect(requests[0].headers.get("X-Zapna-Outlet-ID")).toBe("outlet-1");
    expect(requests[0].headers.get("Idempotency-Key")).toBe("idem-stock-1");
    expect(await requests[0].json()).toMatchObject({ sha256: "a".repeat(64) });
    expect(new URL(requests[1].url).pathname).toBe("/v1/uploads/upload-1/finalize");
    expect(requests[1].headers.get("X-Zapna-Store-ID")).toBe("store-1");
    expect(requests[1].headers.get("X-Zapna-Outlet-ID")).toBe("outlet-1");
    expect(new URL(requests[2].url).pathname).toBe("/v1/uploads/upload-1/cancel");
    expect(requests[2].headers.get("X-Zapna-Store-ID")).toBe("store-1");
    expect(requests[2].headers.get("X-Zapna-Outlet-ID")).toBe("outlet-1");
  });

  it("lists pending catalogue rows and attaches a processed product image", async () => {
    const requests: Request[] = [];
    const client = createOperatorDashboardApiClient({
      baseUrl: "https://api.example.test",
      authMode: "cookie",
      deviceBindingProof: testDeviceBindingProof,
      fetch: async (request) => {
        requests.push(request);
        const path = new URL(request.url).pathname;
        const data = path === "/v1/operator/catalog/listings"
          ? { listings: [{ listing_id: "44444444-4444-4444-8444-444444444444", product_id: "55555555-5555-4555-8555-555555555555", display_name: "Pilot rice", pack_size: "1", unit_of_measure: "kg", primary_image_state: "pending", status: "published", is_orderable: false, version: 42, source_import_run_id: "77777777-7777-4777-8777-777777777777" }], has_more: false }
          : path === "/v1/uploads/product-images"
            ? { upload_id: "88888888-8888-4888-8888-888888888888", transfer: { url: "https://storage.example.test/post", expires_at: new Date(Date.now() + 30_000).toISOString(), fields: { policy: "p" } } }
            : path.endsWith("/primary-image")
              ? { listing: { listing_id: "44444444-4444-4444-8444-444444444444", product_id: "55555555-5555-4555-8555-555555555555", image_upload_id: "88888888-8888-4888-8888-888888888888", primary_image_ref: "images/safe.webp", primary_image_state: "ready", status: "published", is_orderable: true, version: 43, source_import_run_id: "77777777-7777-4777-8777-777777777777" }, audit_event_ref: `sha256:${"b".repeat(64)}` }
              : { upload_id: "88888888-8888-4888-8888-888888888888", state: "ready", scan_state: "clean", processing_state: "complete" };
        return new Response(JSON.stringify({ data, meta: { api_version: "v1", request_id: "request-1", served_at: new Date().toISOString() } }), { status: path === "/v1/uploads/product-images" ? 201 : 200, headers: { "content-type": "application/json" } });
      }
    });
    const scope = { storeId: "store-1", outletId: "outlet-1" };

    const catalog = await client.listOperatorCatalog({ pageSize: 50 });
    const upload = await client.createUpload({ kind: "product_image", filename: "rice.jpg", contentType: "image/jpeg", sizeBytes: 12, sha256: uploadSha256, idempotencyKey: "image-create-1", scope });
    await client.finalizeUpload({ uploadId: "88888888-8888-4888-8888-888888888888", scope, idempotencyKey: "image-finalize-1" });
    await client.readUploadMetadata({ uploadId: "88888888-8888-4888-8888-888888888888", scope });
    const attached = await client.attachCatalogPrimaryImage({ listingId: "44444444-4444-4444-8444-444444444444", imageUploadId: "88888888-8888-4888-8888-888888888888", expectedListingVersion: 42, scope, idempotencyKey: "image-attach-1" });

    expect(catalog.ok && catalog.data.listings[0]?.primary_image_state).toBe("pending");
    expect(upload.ok).toBe(true);
    expect(attached.ok && attached.data.listing.is_orderable).toBe(true);
    expect(requests.map((request) => new URL(request.url).pathname)).toEqual([
      "/v1/operator/catalog/listings",
      "/v1/uploads/product-images",
      "/v1/uploads/88888888-8888-4888-8888-888888888888/finalize",
      "/v1/uploads/88888888-8888-4888-8888-888888888888",
      "/v1/operator/catalog/listings/44444444-4444-4444-8444-444444444444/primary-image"
    ]);
    expect(await requests[4].clone().json()).toMatchObject({
      listing_id: "44444444-4444-4444-8444-444444444444",
      image_upload_id: "88888888-8888-4888-8888-888888888888",
      expected_listing_version: 42
    });
    expect(requests[4].headers.get("Idempotency-Key")).toBe("image-attach-1");
  });

  it("rejects a malformed upload checksum before transport", async () => {
    let fetchCalls = 0;
    const client = createOperatorDashboardApiClient({
      baseUrl: "https://api.example.test",
      authMode: "cookie",
      deviceBindingProof: testDeviceBindingProof,
      fetch: async () => {
        fetchCalls += 1;
        return new Response(null, { status: 500 });
      }
    });

    const result = await client.createUpload({
      kind: "stock_sheet",
      filename: "fixture.xlsx",
      contentType: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
      sizeBytes: 12,
      sha256: "sha256:invalid",
      idempotencyKey: "idem-stock-invalid",
      scope: { storeId: "store-1", outletId: "outlet-1" }
    });

    expect(result.ok).toBe(false);
    if (!result.ok) expect(result.error.code).toBe("request.validation_failed");
    expect(fetchCalls).toBe(0);
  });

  it("transports mapping-profile operations through generated paths and controls", async () => {
    const requests: Request[] = [];
    const profile = {
      mapping_profile_id: "11111111-1111-4111-8111-111111111111",
      parse_run_id: "22222222-2222-4222-8222-222222222222",
      import_kind: "stock_sheet",
      profile_version: 3,
      field_map: {
        display_name: "column:1",
        selling_price_paise: "column:2",
        stock_quantity: "column:3"
      },
      created_from_run_id: "33333333-3333-4333-8333-333333333333",
      state: "active",
      state_version: 8,
      created_at: "2026-08-01T10:00:00.000Z",
      updated_at: "2026-08-01T10:01:00.000Z"
    } as const;
    const client = createOperatorDashboardApiClient({
      baseUrl: "https://api.example.test",
      authMode: "cookie",
      deviceBindingProof: testDeviceBindingProof,
      fetch: async (request) => {
        requests.push(request);
        const status = requests.length === 1 ? 201 : 200;
        return new Response(JSON.stringify({ data: { profile }, meta: { api_version: "v1", request_id: "request-1", served_at: profile.updated_at } }), { status, headers: { "content-type": "application/json" } });
      }
    });
    const proof = {
      opaqueProof: "opaque-step-up",
      action: "mapping_profile_activate",
      actorReference: "actor-1",
      scopeReference: "scope-1",
      targetHash: "target-1",
      expectedVersion: 8,
      expiresAt: "2026-08-01T10:02:00.000Z"
    };

    await client.createMappingProfile({ mappingRunId: profile.created_from_run_id, scope: { storeId: "store-1", outletId: "outlet-1" }, idempotencyKey: "profile-create-1" });
    await client.readMappingProfile({ mappingProfileId: profile.mapping_profile_id, scope: { storeId: "store-1", outletId: "outlet-1" } });
    await client.activateMappingProfile({ mappingProfileId: profile.mapping_profile_id, expectedVersion: 8, scope: { storeId: "store-1", outletId: "outlet-1" }, idempotencyKey: "profile-activate-1", proof });
    await client.revokeMappingProfile({ mappingProfileId: profile.mapping_profile_id, expectedVersion: 8, scope: { storeId: "store-1", outletId: "outlet-1" }, idempotencyKey: "profile-revoke-1", proof });

    expect(new URL(requests[0].url).pathname).toBe("/v1/mapping/runs/33333333-3333-4333-8333-333333333333/profiles");
    expect(requests[0].headers.get("Idempotency-Key")).toBe("profile-create-1");
    expect(requests[0].headers.get("X-Zapna-Store-ID")).toBe("store-1");
    expect(await requests[0].clone().json()).toEqual({ mapping_run_id: profile.created_from_run_id });
    expect(new URL(requests[1].url).pathname).toBe("/v1/mapping/profiles/11111111-1111-4111-8111-111111111111");
    expect(requests[1].headers.get("Idempotency-Key")).toBeNull();
    expect(new URL(requests[2].url).pathname).toBe("/v1/mapping/profiles/11111111-1111-4111-8111-111111111111/activate");
    expect(requests[2].headers.get("Idempotency-Key")).toBe("profile-activate-1");
    expect(requests[2].headers.get("X-Step-Up-Token")).toBe("opaque-step-up");
    expect(await requests[2].clone().json()).toEqual({ expected_version: 8 });
    expect(new URL(requests[3].url).pathname).toBe("/v1/mapping/profiles/11111111-1111-4111-8111-111111111111/revoke");
    expect(requests[3].headers.get("Idempotency-Key")).toBe("profile-revoke-1");
    expect(requests[3].headers.get("X-Step-Up-Token")).toBe("opaque-step-up");
    expect(await requests[3].clone().json()).toEqual({ expected_version: 8 });
  });

  it("sends a resource expected version, including zero, and omits it for unversioned challenges", async () => {
    const requests: Request[] = [];
    const client = createOperatorDashboardApiClient({
      baseUrl: "https://api.example.test",
      authMode: "cookie",
      fetch: async (input) => {
        requests.push(input);
        return new Response(JSON.stringify({ data: {
          challenge_id: "challenge-1",
          action_key: "commercial_configuration_activate",
          required_proof_methods: ["totp"],
          expires_in_seconds: 120,
          nonce: "nonce-1"
        }, meta: { api_version: "v1", request_id: "request-1", served_at: new Date().toISOString() } }), { status: 201, headers: { "content-type": "application/json" } });
      }
    });

    await client.createAuthStepUpChallenge({
      actionKey: "commercial_configuration_activate",
      targetType: "commercial_configuration",
      targetId: "store-1:outlet-1",
      caseId: null,
      expectedVersion: 0,
      deviceBindingProof: "opaque-device-proof",
      idempotencyKey: "challenge-1"
    });
    await client.createAuthStepUpChallenge({
      actionKey: "payment_method_remove",
      targetType: "payment_method",
      targetId: "payment-method-1",
      caseId: null,
      deviceBindingProof: "opaque-device-proof",
      idempotencyKey: "challenge-2"
    });

    expect(await requests[0].clone().json()).toEqual({
      action_key: "commercial_configuration_activate",
      target_type: "commercial_configuration",
      target_id: "store-1:outlet-1",
      case_id: null,
      expected_version: 0,
      device_binding_proof: "opaque-device-proof"
    });
    expect(requests[0].headers.get("X-Zapna-Client-Surface")).toBe("operator_web");
    expect(await requests[1].clone().json()).toEqual({
      action_key: "payment_method_remove",
      target_type: "payment_method",
      target_id: "payment-method-1",
      case_id: null,
      device_binding_proof: "opaque-device-proof"
    });
    expect(requests[1].headers.get("X-Zapna-Client-Surface")).toBe("operator_web");
  });

  it("reads and configures serviceability through the generated protected route", async () => {
    const requests: Request[] = [];
    const client = createOperatorDashboardApiClient({
      baseUrl: "https://api.example.test",
      authMode: "cookie",
      deviceBindingProof: testDeviceBindingProof,
      fetch: async (request) => {
        requests.push(request);
        return new Response(JSON.stringify({
          data: {
            center_latitude_e7: 95940000,
            center_longitude_e7: 765238000,
            delivery_radius_meters: 5000,
            outlet_id: "20000000-0000-4000-8000-000000000004",
            store_id: "20000000-0000-4000-8000-000000000003",
            version: 1
          },
          meta: {
            api_version: "v1",
            request_id: "request-1",
            served_at: new Date().toISOString()
          }
        }), { status: 200, headers: { "content-type": "application/json" } });
      }
    });

    await client.readOutletServiceability({});
    await client.configureOutletServiceability({
      body: {
        center_latitude_e7: 95940000,
        center_longitude_e7: 765238000,
        delivery_radius_meters: 5000,
        expected_version: 0
      },
      idempotencyKey: "serviceability-policy-1"
    });

    expect(requests).toHaveLength(2);
    expect(requests[0].method).toBe("GET");
    expect(new URL(requests[0].url).pathname).toBe("/v1/operator/serviceability/policy");
    expect(requests[0].headers.get("X-Device-Binding-Proof")).toBe("opaque-device-proof");
    expect(requests[1].method).toBe("PUT");
    expect(new URL(requests[1].url).pathname).toBe("/v1/operator/serviceability/policy");
    expect(requests[1].headers.get("Idempotency-Key")).toBe("serviceability-policy-1");
    expect(requests[1].headers.get("X-Device-Binding-Proof")).toBe("opaque-device-proof");
    expect(await requests[1].clone().json()).toEqual({
      center_latitude_e7: 95940000,
      center_longitude_e7: 765238000,
      delivery_radius_meters: 5000,
      expected_version: 0
    });
  });

  it("reads and updates store settings through generated server-scoped routes", async () => {
    const requests: Request[] = [];
    const payload = {
      store_id: "20000000-0000-4000-8000-000000000003",
      outlet_id: "20000000-0000-4000-8000-000000000004",
      configured: true,
      version: 1,
      legal_name: "Pilot Supermarket Private Limited",
      support_phone_e164: "+919876543210",
      address_line_1: "12 Market Road",
      city: "Kottayam",
      state: "Kerala",
      postal_code: "686001",
      time_zone: "Asia/Kolkata" as const,
      opens_at_local: "08:00",
      closes_at_local: "22:00"
    };
    const client = createOperatorDashboardApiClient({
      baseUrl: "https://api.example.test",
      authMode: "cookie",
      deviceBindingProof: testDeviceBindingProof,
      fetch: async (request) => {
        requests.push(request);
        return new Response(JSON.stringify({
          data: payload,
          meta: {
            api_version: "v1",
            request_id: "request-1",
            served_at: new Date().toISOString()
          }
        }), { status: 200, headers: { "content-type": "application/json" } });
      }
    });

    await client.readOperatorStoreSettings({});
    await client.updateOperatorStoreSettings({
      body: {
        expected_version: 0,
        legal_name: payload.legal_name,
        support_phone_e164: payload.support_phone_e164,
        address_line_1: payload.address_line_1,
        city: payload.city,
        state: payload.state,
        postal_code: payload.postal_code,
        time_zone: payload.time_zone,
        opens_at_local: payload.opens_at_local,
        closes_at_local: payload.closes_at_local
      },
      idempotencyKey: "operator-store-settings-1"
    });

    expect(requests.map((request) => [request.method, new URL(request.url).pathname])).toEqual([
      ["GET", "/v1/operator/store-settings"],
      ["PUT", "/v1/operator/store-settings"]
    ]);
    expect(requests[1].headers.get("Idempotency-Key")).toBe("operator-store-settings-1");
    expect(requests[1].headers.get("X-Device-Binding-Proof")).toBe("opaque-device-proof");
    expect(await requests[1].clone().json()).not.toHaveProperty("tenant_id");
    expect(await requests[1].clone().json()).not.toHaveProperty("store_id");
    expect(await requests[1].clone().json()).not.toHaveProperty("outlet_id");
  });

  it("lists and creates the one delivery-only fulfilment template with server scope", async () => {
    const requests: Request[] = [];
    const template = {
      template_id: "30000000-0000-4000-8000-000000000001",
      version: 2,
      mode: "delivery" as const,
      local_start_minute: 600,
      duration_minutes: 120,
      capacity: 10,
      preparation_lead_minutes: 60,
      effective_from: "2026-08-14T00:00:00+05:30",
      state: "enabled" as const
    };
    const client = createOperatorDashboardApiClient({
      baseUrl: "https://api.example.test",
      authMode: "cookie",
      deviceBindingProof: testDeviceBindingProof,
      fetch: async (request) => {
        requests.push(request);
        return request.method === "GET"
          ? new Response(JSON.stringify({ items: [template] }), {
              status: 200,
              headers: { "content-type": "application/json" }
            })
          : new Response(JSON.stringify({ data: { template } }), {
              status: 201,
              headers: { "content-type": "application/json" }
            });
      }
    });

    const listed = await client.listOperatorFulfilmentWindowTemplates({
      scope: { storeId: "store-1", outletId: "outlet-1" },
      pageSize: 20
    });
    const created = await client.createOperatorFulfilmentWindowTemplate({
      scope: { storeId: "store-1", outletId: "outlet-1" },
      idempotencyKey: "fulfilment-template-1",
      body: {
        mode: "delivery",
        local_start_minute: 600,
        capacity: 10,
        preparation_lead_minutes: 60,
        effective_from: "2026-08-14",
        state: "enabled",
        expected_version: 1
      }
    });

    expect(listed).toEqual({ ok: true, data: { items: [template] }, status: 200 });
    expect(created).toEqual({ ok: true, data: template, status: 201 });
    expect(requests.map((request) => [request.method, new URL(request.url).pathname])).toEqual([
      ["GET", "/v1/operator/fulfilment-window-templates"],
      ["POST", "/v1/operator/fulfilment-window-templates"]
    ]);
    expect(new URL(requests[0].url).searchParams.get("limit")).toBe("20");
    expect(requests[0].headers.get("X-Zapna-Store-ID")).toBe("store-1");
    expect(requests[0].headers.get("X-Zapna-Outlet-ID")).toBe("outlet-1");
    expect(requests[1].headers.get("Idempotency-Key")).toBe("fulfilment-template-1");
    expect(await requests[1].clone().json()).toEqual({
      mode: "delivery",
      local_start_minute: 600,
      capacity: 10,
      preparation_lead_minutes: 60,
      effective_from: "2026-08-14",
      state: "enabled",
      expected_version: 1
    });
  });
});
