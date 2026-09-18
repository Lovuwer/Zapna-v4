import { describe, expect, it } from "vitest";
import { createImportSnapshotClient } from "./import-snapshot-client";

const awaitingSnapshot = {
  snapshotId: "11111111-1111-4111-8111-111111111111",
  version: 1,
  state: "awaiting_table_selection",
  scope: { storeId: "store:pilot", outletId: "outlet:pilot" },
  file: {
    name: "stock.csv",
    contentType: "text/csv",
    sizeBytes: 45,
    sha256: `sha256:${"a".repeat(64)}`,
  },
  detection: {
    suggestedSheetName: "CSV",
    ambiguous: false,
    tables: [{
      sheetName: "CSV",
      suggestedHeaderRowNumber: 1,
      headers: ["Item Code", "Name"],
      detectedRowCount: 2,
    }],
  },
} as const;

const readySnapshot = {
  ...awaitingSnapshot,
  version: 2,
  state: "ready_for_mapping",
  selection: {
    sheetName: "CSV",
    headerRowNumber: 1,
    headers: ["Item Code", "Name"],
    sourceShapeHash: `sha256:${"b".repeat(64)}`,
    counts: { detected: 6_144, parseValid: 6_144, parserError: 0 },
  },
} as const;

describe("import snapshot client", () => {
  it("uploads the complete inventory file to the unscoped server-owned endpoint", async () => {
    const requests: Array<{ url: string; init?: RequestInit }> = [];
    const client = createImportSnapshotClient({
      baseUrl: "https://api.example.test",
      fetch: async (input, init) => {
        requests.push({ url: String(input), init });
        return Response.json(awaitingSnapshot, { status: 201 });
      },
    });
    const file = new File(["Item Code,Name\n1001,Milk\n1002,Bread\n"], "stock.csv", { type: "text/csv" });

    const result = await client.upload({ file, idempotencyKey: "upload-1" });

    expect(result).toEqual({ ok: true, data: awaitingSnapshot });
    expect(requests).toHaveLength(1);
    expect(requests[0]?.url).toBe("https://api.example.test/api/v1/operator/import-snapshots");
    expect(requests[0]?.init?.method).toBe("POST");
    expect(requests[0]?.init?.body).toBe(file);
    const headers = new Headers(requests[0]?.init?.headers);
    expect(headers.get("content-type")).toBe("text/csv");
    expect(headers.get("x-zapna-file-name")).toBe("stock.csv");
    expect(headers.get("idempotency-key")).toBe("upload-1");
    expect(headers.get("x-zapna-store-id")).toBeNull();
    expect(headers.get("x-zapna-outlet-id")).toBeNull();
    expect(headers.get("x-zapna-actor-id")).toBeNull();
    expect(headers.get("authorization")).toBeNull();
    expect(headers.get("x-device-binding-proof")).toBeNull();
  });

  it("encodes a Unicode inventory filename into ASCII-safe upload metadata", async () => {
    const requests: Array<{ url: string; init?: RequestInit }> = [];
    const unicodeName = "किराना.xlsx";
    const responseSnapshot = {
      ...awaitingSnapshot,
      file: {
        ...awaitingSnapshot.file,
        name: unicodeName,
        contentType: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
      },
    } as const;
    const client = createImportSnapshotClient({
      baseUrl: "https://api.example.test",
      fetch: async (input, init) => {
        requests.push({ url: String(input), init });
        return Response.json(responseSnapshot, { status: 201 });
      },
    });
    const file = new File(["xlsx-bytes"], unicodeName, {
      type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
    });

    const result = await client.upload({ file, idempotencyKey: "unicode-upload" });

    expect(result).toEqual({ ok: true, data: responseSnapshot });
    expect(requests).toHaveLength(1);
    const header = new Headers(requests[0]?.init?.headers).get("x-zapna-file-name");
    expect(header).toBe("zapna-utf8/%E0%A4%95%E0%A4%BF%E0%A4%B0%E0%A4%BE%E0%A4%A8%E0%A4%BE.xlsx");
    expect(header).toMatch(/^[\x20-\x7e]+$/);
  });

  it("reads the durable current snapshot and explicitly saves table selection", async () => {
    const selected = {
      ...awaitingSnapshot,
      version: 2,
      state: "ready_for_mapping",
      selection: {
        sheetName: "CSV",
        headerRowNumber: 1,
        headers: ["Item Code", "Name"],
        sourceShapeHash: `sha256:${"b".repeat(64)}`,
        counts: { detected: 2, parseValid: 2, parserError: 0 },
      },
    } as const;
    const requests: Array<{ url: string; init?: RequestInit }> = [];
    const client = createImportSnapshotClient({
      baseUrl: "https://api.example.test/",
      fetch: async (input, init) => {
        requests.push({ url: String(input), init });
        return Response.json(requests.length === 1 ? awaitingSnapshot : selected);
      },
    });

    expect(await client.readCurrent()).toEqual({ ok: true, data: awaitingSnapshot });
    expect(await client.selectTable({
      snapshotId: awaitingSnapshot.snapshotId,
      expectedVersion: 1,
      sheetName: "CSV",
      headerRowNumber: 1,
    })).toEqual({ ok: true, data: selected });

    expect(requests[0]?.url).toBe("https://api.example.test/api/v1/operator/import-snapshots/current");
    expect(requests[0]?.init?.method).toBe("GET");
    expect(requests[1]?.url).toBe(`https://api.example.test/api/v1/operator/import-snapshots/${awaitingSnapshot.snapshotId}/table-selection`);
    expect(requests[1]?.init?.method).toBe("PUT");
    expect(JSON.parse(String(requests[1]?.init?.body))).toEqual({
      expectedVersion: 1,
      sheetName: "CSV",
      headerRowNumber: 1,
    });
    expect(new Headers(requests[1]?.init?.headers).get("authorization")).toBeNull();
  });

  it("reads the operator-selected header preview from server-owned source evidence", async () => {
    const requests: Array<{ url: string; init?: RequestInit }> = [];
    const preview = {
      sheetName: "CSV",
      headerRowNumber: 2,
      headers: ["Store SKU", "Item Name", "MRP"],
      detectedRowCount: 1,
    } as const;
    const client = createImportSnapshotClient({
      baseUrl: "https://api.example.test",
      fetch: async (input, init) => {
        requests.push({ url: String(input), init });
        return Response.json(preview);
      },
    });

    const result = await client.readTablePreview({
      snapshotId: awaitingSnapshot.snapshotId,
      expectedVersion: awaitingSnapshot.version,
      sheetName: "CSV",
      headerRowNumber: 2,
    });

    expect(result).toEqual({ ok: true, data: preview });
    expect(requests[0]?.url).toBe(
      `https://api.example.test/api/v1/operator/import-snapshots/${awaitingSnapshot.snapshotId}/table-preview?expectedVersion=1&sheetName=CSV&headerRowNumber=2`,
    );
    expect(requests[0]?.init?.method).toBe("GET");
    expect(new Headers(requests[0]?.init?.headers).get("authorization")).toBeNull();
  });

  it("fails closed on an incompatible server projection", async () => {
    const client = createImportSnapshotClient({
      baseUrl: "https://api.example.test",
      fetch: async () => Response.json({ ...awaitingSnapshot, state: "future_state" }),
    });

    const result = await client.readCurrent();

    expect(result).toEqual({
      ok: false,
      problem: {
        code: "contract.incompatible",
        title: "The inventory snapshot response is not usable.",
        retryable: false,
      },
    });
  });

  it("fails closed when ambiguous detection still claims a suggested sheet", async () => {
    const client = createImportSnapshotClient({
      baseUrl: "https://api.example.test",
      fetch: async () => Response.json({
        ...awaitingSnapshot,
        detection: {
          ...awaitingSnapshot.detection,
          ambiguous: true,
        },
      }),
    });

    expect(await client.readCurrent()).toEqual({
      ok: false,
      problem: {
        code: "contract.incompatible",
        title: "The inventory snapshot response is not usable.",
        retryable: false,
      },
    });
  });

  it("restores server-owned catalog preparation with a mutation-free Import Snapshot GET", async () => {
    const requests: Array<{ url: string; init?: RequestInit }> = [];
    const progress = {
      stage: "preparing_products",
      totalProducts: 6_144,
      completedProducts: 300,
      failedProducts: 0,
      totalBatches: 62,
      completedBatches: 3,
      failedBatches: 0,
      retriedBatches: 0,
      remainingBatches: 59,
    } as const;
    const client = createImportSnapshotClient({
      baseUrl: "https://api.example.test",
      fetch: async (input, init) => {
        requests.push({ url: String(input), init });
        return Response.json({
          importSnapshotId: readySnapshot.snapshotId,
          importSnapshotVersion: readySnapshot.version,
          mappingProfile: { mappingProfileId: "profile-96" },
          enrichmentProposal: null,
          enrichmentProgress: progress,
        });
      },
    });

    const result = await client.readPreparation({
      snapshot: readySnapshot,
      mappingProfileId: "profile-96",
    });

    expect(result).toEqual({
      ok: true,
      data: {
        state: "processing",
        mappingProfileId: "profile-96",
        importSnapshotId: readySnapshot.snapshotId,
        importSnapshotVersion: readySnapshot.version,
        progress,
      },
    });
    expect(requests).toHaveLength(1);
    expect(requests[0]?.url).toBe(
      `https://api.example.test/api/v1/stores/store%3Apilot/outlets/outlet%3Apilot/operator/owner-import-session?importSnapshotId=${readySnapshot.snapshotId}&importSnapshotVersion=2`,
    );
    expect(requests[0]?.init?.method).toBe("GET");
    expect(requests[0]?.init?.body).toBeUndefined();
  });

  it("fails closed when a confirmed Mapping Profile has no durable owner import session", async () => {
    const client = createImportSnapshotClient({
      baseUrl: "https://api.example.test",
      fetch: async () => Response.json({
        code: "catalog.owner_import_session_not_found",
        title: "No saved catalog setup exists for this import yet.",
      }, { status: 404 }),
    });

    expect(await client.readPreparation({
      snapshot: readySnapshot,
      mappingProfileId: "profile-96",
    })).toEqual({
      ok: false,
      problem: {
        code: "catalog.owner_import_session_not_found",
        title: "No saved catalog setup exists for this import yet.",
        retryable: false,
      },
    });
  });

  it("uses snapshot-native preparation coordinates and preserves explicit failed/retried progress", async () => {
    const requests: Array<{ url: string; init?: RequestInit }> = [];
    const progress = {
      stage: "preparing_products",
      totalProducts: 6_144,
      completedProducts: 6_044,
      failedProducts: 100,
      totalBatches: 62,
      completedBatches: 61,
      failedBatches: 1,
      retriedBatches: 2,
      remainingBatches: 1,
    } as const;
    const client = createImportSnapshotClient({
      baseUrl: "https://api.example.test",
      fetch: async (input, init) => {
        requests.push({ url: String(input), init });
        return Response.json({
          code: "catalog.enrichment_provider_invalid_response",
          title: "One preparation group needs another try.",
          progress,
        }, { status: 502 });
      },
    });

    const result = await client.prepareCatalog({
      snapshot: readySnapshot,
      mappingProfileId: "profile-96",
    });

    expect(result).toEqual({
      ok: true,
      data: {
        state: "retry_required",
        mappingProfileId: "profile-96",
        importSnapshotId: readySnapshot.snapshotId,
        importSnapshotVersion: readySnapshot.version,
        progress,
        problem: {
          code: "catalog.enrichment_provider_invalid_response",
          title: "One preparation group needs another try.",
          retryable: true,
        },
      },
    });
    expect(requests).toHaveLength(1);
    expect(requests[0]?.init?.method).toBe("POST");
    expect(JSON.parse(String(requests[0]?.init?.body))).toEqual({
      mappingProfileId: "profile-96",
      importSnapshotId: readySnapshot.snapshotId,
      importSnapshotVersion: readySnapshot.version,
    });
  });

});
