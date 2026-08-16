// @vitest-environment jsdom

import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import React from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { OperatorSignIn } from "./operator-sign-in";

const mocks = vi.hoisted(() => ({
  replace: vi.fn(),
  start: vi.fn(),
  complete: vi.fn(),
  clearProof: vi.fn(),
  retainProof: vi.fn(),
  generated: { POST: vi.fn() }
}));

vi.mock("next/navigation", () => ({
  useRouter: () => ({ replace: mocks.replace })
}));

vi.mock("@zapna/api-client-ts", async (importOriginal) => {
  const original = await importOriginal<typeof import("@zapna/api-client-ts")>();
  return {
    ...original,
    startZapnaNativePhoneCode: mocks.start,
    completeZapnaBrowserPhoneCode: mocks.complete
  };
});

vi.mock("../api-client", () => ({
  createOperatorDashboardApiClient: () => ({ generated: mocks.generated })
}));

vi.mock("./operator-device-binding", () => ({
  clearOperatorDeviceBindingProof: mocks.clearProof,
  retainOperatorDeviceBindingProof: mocks.retainProof
}));

describe("OperatorSignIn", () => {
  beforeEach(() => {
    mocks.replace.mockReset();
    mocks.start.mockReset();
    mocks.complete.mockReset();
    mocks.clearProof.mockReset();
    mocks.retainProof.mockReset();
    mocks.start.mockResolvedValue({
      flowId: "flow-owner-login-123",
      kind: "login",
      phoneE164: "+919876543210",
      expiresAt: "2099-01-01T00:00:00.000Z"
    });
  });

  it("cancels a pending verification and restores the phone form", async () => {
    mocks.complete.mockImplementation(({ signal }: { signal?: AbortSignal }) =>
      new Promise((_resolve, reject) => {
        signal?.addEventListener("abort", () => {
          reject(new DOMException("aborted", "AbortError"));
        }, { once: true });
      }));

    render(<OperatorSignIn runtimeInput={{
      authMode: "cookie",
      apiOrigin: "http://localhost:3000",
      production: false
    }} />);

    fireEvent.change(screen.getByLabelText("Mobile number"), {
      target: { value: "9876543210" }
    });
    fireEvent.submit(screen.getByLabelText("Mobile number").closest("form")!);
    await screen.findByLabelText("6-digit code");

    fireEvent.change(screen.getByLabelText("6-digit code"), {
      target: { value: "123456" }
    });
    fireEvent.submit(screen.getByLabelText("6-digit code").closest("form")!);
    await waitFor(() => {
      expect((screen.getByRole("button", { name: /Verifying/ }) as HTMLButtonElement).disabled)
        .toBe(true);
    });

    fireEvent.click(screen.getByRole("button", { name: "Use another number" }));

    await waitFor(() => {
      expect(screen.getByLabelText("Mobile number")).toBeTruthy();
      expect((screen.getByRole("button", { name: "Send SMS code" }) as HTMLButtonElement).disabled)
        .toBe(false);
    });
    expect(screen.queryByText("The code could not be verified.")).toBeNull();
    expect(mocks.replace).not.toHaveBeenCalled();
  });

  it("keeps the UI while completing through Core and retaining the enrolled proof", async () => {
    const proof = "v1:10000000-0000-4000-8000-000000000004:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA";
    mocks.complete.mockResolvedValue({
      deviceBindingProof: proof,
      identityContext: { actor_type: "tenant_member" }
    });
    render(<OperatorSignIn runtimeInput={{
      authMode: "cookie",
      apiOrigin: "http://localhost:3000",
      production: false
    }} />);

    fireEvent.change(screen.getByLabelText("Mobile number"), {
      target: { value: "9876543210" }
    });
    fireEvent.submit(screen.getByLabelText("Mobile number").closest("form")!);
    await screen.findByLabelText("6-digit code");
    fireEvent.change(screen.getByLabelText("6-digit code"), {
      target: { value: "123456" }
    });
    fireEvent.submit(screen.getByLabelText("6-digit code").closest("form")!);

    await waitFor(() => expect(mocks.replace).toHaveBeenCalledWith("/operator/imports"));
    expect(mocks.start).toHaveBeenCalledWith(expect.objectContaining({
      client: mocks.generated,
      clientSurface: "operator_web",
      phoneE164: "9876543210"
    }));
    expect(mocks.complete).toHaveBeenCalledWith(expect.objectContaining({
      client: mocks.generated,
      clientSurface: "operator_web",
      code: "123456"
    }));
    expect(mocks.retainProof).toHaveBeenCalledWith("http://localhost:3000", proof);
  });
});
