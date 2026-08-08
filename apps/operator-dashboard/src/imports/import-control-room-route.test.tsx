import React, { StrictMode } from "react";
import { webcrypto } from "node:crypto";
import { fireEvent, render, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { IMPORT_CONTROL_ROOM_CAPABILITIES } from "../auth/operator-access";
import {
  bindImportRunURL,
  ConnectedImportControlRoom
} from "./import-control-room-route";

const session = {
  facts: {
    actorId: "actor",
    actorType: "owner",
    tenantId: "tenant",
    deviceBindingId: "device",
    assuranceLevel: "strong",
    expiresAt: "2999-01-01T00:00:00.000Z",
    capabilities: [...IMPORT_CONTROL_ROOM_CAPABILITIES]
  },
  access: {
    allowed: true,
    role: "owner",
    capabilities: new Set(IMPORT_CONTROL_ROOM_CAPABILITIES)
  }
} as never;

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("connected import control room", () => {
  it("binds the server import-run coordinate to the current route without dropping unrelated query state", () => {
    expect(bindImportRunURL(
      "http://127.0.0.1:43110/operator/imports?view=compact#workspace",
      "run/with unsafe delimiters"
    )).toBe("/operator/imports?view=compact&import_run_id=run%2Fwith+unsafe+delimiters#workspace");
    expect(bindImportRunURL(
      "http://127.0.0.1:43110/operator/imports?import_run_id=run-1",
      "run-1"
    )).toBeUndefined();
    expect(bindImportRunURL(
      "http://127.0.0.1:43110/operator/imports",
      ""
    )).toBeUndefined();
  });

  it("keeps the upload controller active after a Strict Mode effect replay", async () => {
    vi.stubGlobal("crypto", webcrypto);
    const createUpload = vi.fn(async () => {
      throw new Error("focused upload boundary");
    });
    const { container } = render(
      <StrictMode>
        <ConnectedImportControlRoom
          adapter={{ createUpload } as never}
          session={session}
          scope={{ storeId: "store", outletId: "outlet" }}
          hostCallbacks={{}}
        />
      </StrictMode>
    );
    const input = container.querySelector<HTMLInputElement>('input[type="file"]');
    expect(input).not.toBeNull();

    fireEvent.change(input!, {
      target: { files: [stockSheet()] }
    });

    await waitFor(() => expect(createUpload).toHaveBeenCalledTimes(1));
  });

  it("keeps the replacement controller active when its host callback changes", async () => {
    vi.stubGlobal("crypto", webcrypto);
    const createUpload = vi.fn(async () => {
      throw new Error("focused upload boundary");
    });
    const adapter = { createUpload } as never;
    const firstApprovalSource = vi.fn();
    const secondApprovalSource = vi.fn();
    const { container, rerender } = render(
      <ConnectedImportControlRoom
        adapter={adapter}
        session={session}
        scope={{ storeId: "store", outletId: "outlet" }}
        hostCallbacks={{ approvalInputSource: firstApprovalSource as never }}
      />
    );

    rerender(
      <ConnectedImportControlRoom
        adapter={adapter}
        session={session}
        scope={{ storeId: "store", outletId: "outlet" }}
        hostCallbacks={{ approvalInputSource: secondApprovalSource as never }}
      />
    );

    const input = container.querySelector<HTMLInputElement>('input[type="file"]');
    expect(input).not.toBeNull();
    fireEvent.change(input!, {
      target: { files: [stockSheet()] }
    });

    await waitFor(() => expect(createUpload).toHaveBeenCalledTimes(1));
  });
});

function stockSheet(): File {
  const contents = "sku,name\n1,Tomato";
  const file = new File([contents], "ITEMS NEW.xlsx", {
    type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
  });
  Object.defineProperty(file, "arrayBuffer", {
    value: async () => new TextEncoder().encode(contents).buffer
  });
  return file;
}
