import React from "react";
import { afterEach, describe, expect, it } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import "@testing-library/jest-dom/vitest";
import { ImportControlRoomView } from "./import-control-room-view";
import type { ImportControlRoomProjection } from "./import-control-room-model";

afterEach(cleanup);

describe("mapping profile review", () => {
  it("golden 41 requires the operator to acknowledge the AI sample disclosure before review", () => {
    const intents: unknown[] = [];
    const projection: ImportControlRoomProjection = {
      kind: "staged",
      serverVersion: 7,
      uploadId: "upload-1",
      parseRunId: "parse-1",
      rowCount: 12,
      parseRunVersion: 7
    };

    render(<ImportControlRoomView
      model={{
        projection,
        tenantLabel: "tenant",
        storeLabel: "store",
        outletLabel: "outlet",
        deviceEpoch: "device",
        actions: ["start_mapping"],
        busy: false
      }}
      onIntent={(intent) => intents.push(intent)}
    />);

    expect(screen.getByText(/only the selected sheet headers and a small sample of rows/i)).toBeTruthy();
    const reviewButton = screen.getByRole("button", { name: /review mapping with ai/i });
    expect(reviewButton).toBeDisabled();
    expect(intents).toEqual([]);

    fireEvent.click(screen.getByRole("checkbox", { name: /i understand/i }));
    expect(reviewButton).not.toBeDisabled();
    fireEvent.click(reviewButton);

    expect(intents).toEqual([{ type: "start_mapping", providerMode: "provider_if_available" }]);
  });
});
