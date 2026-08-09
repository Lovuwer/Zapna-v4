// @vitest-environment jsdom

import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import React from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { OperatorSignIn } from "./operator-sign-in";

const mocks = vi.hoisted(() => ({
  replace: vi.fn(),
  start: vi.fn(),
  complete: vi.fn()
}));

vi.mock("next/navigation", () => ({
  useRouter: () => ({ replace: mocks.replace })
}));

vi.mock("./kratos-code-login", async (importOriginal) => {
  const original = await importOriginal<typeof import("./kratos-code-login")>();
  return {
    ...original,
    startKratosCodeLogin: mocks.start,
    completeKratosCodeLogin: mocks.complete
  };
});

describe("OperatorSignIn", () => {
  beforeEach(() => {
    mocks.replace.mockReset();
    mocks.start.mockReset();
    mocks.complete.mockReset();
    mocks.start.mockResolvedValue({
      flowId: "flow-owner-login-123",
      csrfToken: "csrf-owner-login-123",
      identifier: "+919876543210"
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
      kratosPublicOrigin: "http://localhost:3000",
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
});
