// @vitest-environment jsdom

import { afterEach, describe, expect, it, vi } from "vitest";
import type { OperatorDashboardApiClient } from "../api-client";
import {
  clearOperatorDeviceBindingProof,
  ensureOperatorDeviceBindingProof,
  retainOperatorDeviceBindingProof
} from "./operator-device-binding";

describe("operator device binding", () => {
  afterEach(() => {
    clearOperatorDeviceBindingProof();
    vi.unstubAllGlobals();
    globalThis.localStorage.clear();
    globalThis.sessionStorage.clear();
  });

  it("enrolls once, retains only runtime proof, and never writes browser storage", async () => {
    const enroll = vi.fn(async (input: { deviceBindingId: string }) => ({
      ok: true as const,
      status: 201,
      data: {
        device_binding_id: input.deviceBindingId,
        client_surface: "operator_web",
        created_at: "2026-08-10T04:00:00Z"
      }
    }));
    vi.stubGlobal("crypto", {
      randomUUID: () => "10000000-0000-4000-8000-000000000003",
      getRandomValues: (bytes: Uint8Array) => {
        bytes.fill(1);
        return bytes;
      }
    });
    const api = { enrollAuthDeviceBinding: enroll } as unknown as OperatorDashboardApiClient;

    const first = await ensureOperatorDeviceBindingProof(api, "https://core.example.test");
    const second = await ensureOperatorDeviceBindingProof(api, "https://core.example.test");

    expect(first).toBe(second);
    expect(first).toMatch(/^v1:10000000-0000-4000-8000-000000000003:[A-Za-z0-9_-]{43}$/);
    expect(enroll).toHaveBeenCalledTimes(1);
    expect(enroll.mock.calls[0]?.[0]).toMatchObject({
      deviceBindingId: "10000000-0000-4000-8000-000000000003",
      deviceBindingSecret: expect.stringMatching(/^[A-Za-z0-9_-]{43}$/)
    });
    expect(globalThis.localStorage.length).toBe(0);
    expect(globalThis.sessionStorage.length).toBe(0);
  });

  it("reuses the exact proof enrolled during OTP verification without a second enrollment", async () => {
    const proof = "v1:10000000-0000-4000-8000-000000000004:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA";
    retainOperatorDeviceBindingProof("https://core.example.test", proof);
    const enroll = vi.fn();
    const api = { enrollAuthDeviceBinding: enroll } as unknown as OperatorDashboardApiClient;

    await expect(ensureOperatorDeviceBindingProof(api, "https://core.example.test")).resolves.toBe(proof);
    expect(enroll).not.toHaveBeenCalled();
    expect(globalThis.localStorage.length).toBe(0);
    expect(globalThis.sessionStorage.length).toBe(0);
  });
});
