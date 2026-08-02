import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";
import { importControlRoomQueryKey, loadImportControlRoomProjection } from "./import-control-room-query";
import { toImportControlRoomProjection } from "./import-control-room-model";

const hashA = `sha256:${"a".repeat(64)}`;
const hashB = `sha256:${"b".repeat(64)}`;
const hashC = `sha256:${"c".repeat(64)}`;

describe("design-interface repair reproductions", () => {
  it("keeps the React view behind a safe deep-module interface", () => {
    const view = readFileSync(resolve(process.cwd(), "src/imports/import-control-room-view.tsx"), "utf8");
    const route = readFileSync(resolve(process.cwd(), "src/imports/import-control-room-route.tsx"), "utf8");

    expect(view).not.toContain("ImportControlRoomPort");
    expect(view).not.toContain("OperatorSession");
    expect(view).not.toContain("expectedVersion: 0");
    expect(view).not.toContain("pilot / current");
    expect(route).not.toContain("async () => null");
  });

  it("partitions safe query state by tenant, store, outlet, device epoch, and resources", () => {
    expect(importControlRoomQueryKey({
      tenantId: "tenant-1",
      storeId: "store-1",
      outletId: "outlet-1",
      deviceEpoch: "device-epoch-1",
      uploadId: "upload-1",
      parseRunId: "parse-1",
      mappingRunId: "mapping-1",
      importRunId: "import-1"
    } as never)).toEqual([
      "operator-import-control-room",
      "tenant-1",
      "store-1",
      "outlet-1",
      "device-epoch-1",
      "upload-1",
      "parse-1",
      "mapping-1",
      "import-1"
    ]);
  });

  it("quarantines additive states instead of exposing upload or retry actions", () => {
    const projection = toImportControlRoomProjection({
      version: 7,
      state: "future_backend_state"
    });

    expect(projection.kind).toBe("quarantined");
  });

  it("does not replace durable failed apply state when confirmation is unavailable", async () => {
    const projection = await loadImportControlRoomProjection({
      adapter: {
        readImportRun: async () => ({
          ok: true,
          data: {
            importRunId: "import-1",
            state: "apply_failed",
            version: 8,
            previewHash: hashA,
            approvedDecisionSetHash: hashB,
            identityBindingSetHash: hashC
          },
          serverVersion: 8
        }),
        readPublishedImportConfirmation: async () => ({
          ok: false,
          problem: {
            code: "system.dependency_unready",
            title: "Confirmation unavailable.",
            retryable: true
          },
          serverVersion: 8
        })
      } as never,
      session: {} as never,
      importRunId: "import-1"
    });

    expect(projection.kind).toBe("quarantined");
    expect(projection.serverVersion).toBe(8);
    expect("importRunId" in projection && projection.importRunId).toBe("import-1");
  });

  it("never turns absent confirmed counts into observed zero", async () => {
    const projection = await loadImportControlRoomProjection({
      adapter: {
        readImportRun: async () => ({
          ok: true,
          data: {
            importRunId: "import-1",
            state: "applied",
            version: 9,
            previewHash: hashA,
            approvedDecisionSetHash: hashB,
            identityBindingSetHash: hashC
          },
          serverVersion: 9
        }),
        readPublishedImportConfirmation: async () => ({
          ok: true,
          data: {
            importRunId: "import-1",
            importRunState: "applied",
            applyState: "applied",
            confirmationState: "confirmed",
            projectionState: "current",
            version: 9,
            applyLedgerId: "apply-1",
            catalogPublishLedgerId: "publish-1"
          },
          serverVersion: 9
        })
      } as never,
      session: {} as never,
      importRunId: "import-1"
    });

    expect(projection.kind).toBe("quarantined");
    expect(JSON.stringify(projection)).not.toContain('"publishedListingCount":0');
    expect(JSON.stringify(projection)).not.toContain('"stockConfirmationCount":0');
  });
});
