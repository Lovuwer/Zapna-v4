import React from "react";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { OperatorDashboardApiClient } from "../api-client";
import type { OperatorSession } from "../auth/operator-session-bootstrap";
import type { OperatorTotpApi } from "../auth/operator-totp-api";
import {
  expectedFulfilmentTemplateVersion,
  OperatorSettingsView,
  parseCoordinateE7,
  parseRupeesToPaise
} from "./operator-settings-route";

describe("operator settings", () => {
  afterEach(cleanup);

  it("converts INR strings to exact integer paise", () => {
    expect(parseRupeesToPaise("0")).toBe(0);
    expect(parseRupeesToPaise("149.5")).toBe(14_950);
    expect(parseRupeesToPaise("149.05")).toBe(14_905);
    expect(parseRupeesToPaise("1.005")).toBeNull();
    expect(parseRupeesToPaise("-1")).toBeNull();
  });

  it("converts bounded decimal coordinates to E7 integers", () => {
    expect(parseCoordinateE7("9.594", -90, 90)).toBe(95_940_000);
    expect(parseCoordinateE7("76.5238", -180, 180)).toBe(765_238_000);
    expect(parseCoordinateE7("91", -90, 90)).toBeNull();
    expect(parseCoordinateE7("9.12345678", -90, 90)).toBeNull();
  });

  it("derives the write version only from the same delivery effective date", () => {
    const templates = [
      fulfilmentTemplate({ effective_from: "2026-08-14T00:00:00+05:30", version: 3 }),
      fulfilmentTemplate({ effective_from: "2026-08-15T00:00:00+05:30", version: 2 })
    ];

    expect(expectedFulfilmentTemplateVersion(templates, "2026-08-14")).toBe(3);
    expect(expectedFulfilmentTemplateVersion(templates, "2026-08-16")).toBe(0);
  });

  it("defaults to a same-day window that is still bookable after picker release", () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date("2026-08-14T04:00:00.000Z"));
    try {
      render(<OperatorSettingsView
        api={{} as OperatorDashboardApiClient}
        initialCommercial={{ configured: false, version: 0 }}
        initialFulfilmentTemplates={[]}
        initialStoreSettings={storeSettings()}
        scope={{ storeId: STORE_ID, outletId: OUTLET_ID }}
        session={session([
          "commercial.configuration.read",
          "fulfilment_windows.owner.configure"
        ])}
        workspace={workspace()}
      />);

      const localStart = (screen.getByLabelText("Window starts") as HTMLInputElement).value;
      const preparationLead = Number(
        (screen.getByLabelText("Preparation lead (minutes)") as HTMLInputElement).value
      );
      const effectiveFrom = (screen.getByLabelText("Effective from") as HTMLInputElement).value;
      expect(localStart).toBe("10:00");
      expect(preparationLead).toBe(10);
      expect(effectiveFrom).toBe("2026-08-14");

      const startsAt = Date.parse(`${effectiveFrom}T${localStart}:00+05:30`);
      expect(startsAt - 60 * 60 * 1_000).toBeLessThanOrEqual(Date.now());
      expect(startsAt - preparationLead * 60 * 1_000).toBeGreaterThan(Date.now());
    } finally {
      vi.useRealTimers();
    }
  });

  it("sends server-scoped serviceability input and records only matching scope success", async () => {
    const configureOutletServiceability = vi.fn(async () => ({
      ok: true as const,
      status: 200,
      data: {
        center_latitude_e7: 95_940_000,
        center_longitude_e7: 765_238_000,
        delivery_radius_meters: 5000,
        outlet_id: OUTLET_ID,
        store_id: STORE_ID,
        version: 1
      }
    }));
    render(<OperatorSettingsView
      api={{ configureOutletServiceability } as unknown as OperatorDashboardApiClient}
      initialCommercial={{ configured: false, version: 0 }}
      initialFulfilmentTemplates={[]}
      initialStoreSettings={storeSettings()}
      scope={{ storeId: STORE_ID, outletId: OUTLET_ID }}
      session={session(["commercial.configuration.read", "operator.owner"])}
      workspace={workspace()}
    />);
    fireEvent.change(screen.getByLabelText("Latitude"), { target: { value: "9.594" } });
    fireEvent.change(screen.getByLabelText("Longitude"), { target: { value: "76.5238" } });
    fireEvent.click(screen.getByRole("button", { name: "Save delivery radius" }));
    expect(await screen.findByText("Delivery radius saved at policy version 1.")).toBeTruthy();
    expect(configureOutletServiceability).toHaveBeenCalledWith(expect.objectContaining({
      body: {
        center_latitude_e7: 95_940_000,
        center_longitude_e7: 765_238_000,
        delivery_radius_meters: 5000,
        expected_version: 0
      },
      idempotencyKey: expect.any(String)
    }));
  });

  it("renders the persisted serviceability policy as the refresh baseline", () => {
    render(<OperatorSettingsView
      api={{} as OperatorDashboardApiClient}
      initialCommercial={{ configured: false, version: 0 }}
      initialFulfilmentTemplates={[]}
      initialServiceability={{
        center_latitude_e7: 95_940_000,
        center_longitude_e7: 765_238_000,
        delivery_radius_meters: 7500,
        outlet_id: OUTLET_ID,
        store_id: STORE_ID,
        version: 3
      }}
      initialStoreSettings={storeSettings()}
      scope={{ storeId: STORE_ID, outletId: OUTLET_ID }}
      session={session(["commercial.configuration.read", "operator.owner"])}
      workspace={workspace()}
    />);

    expect((screen.getByLabelText("Latitude") as HTMLInputElement).value).toBe("9.594");
    expect((screen.getByLabelText("Longitude") as HTMLInputElement).value).toBe("76.5238");
    expect((screen.getByLabelText("Radius in metres") as HTMLInputElement).value).toBe("7500");
    expect((screen.getByLabelText("Current policy version") as HTMLInputElement).value).toBe("3");
  });

  it("keeps protected commercial activation disabled without a fresh proof source", () => {
    render(<OperatorSettingsView
      api={{} as OperatorDashboardApiClient}
      initialCommercial={{
        configured: true,
        version: 4,
        minimum_order_subtotal_paise: 50_000,
        delivery_fee_paise: 4_000,
        free_delivery_subtotal_threshold_paise: 100_000
      }}
      initialFulfilmentTemplates={[]}
      initialStoreSettings={storeSettings()}
      scope={{ storeId: STORE_ID, outletId: OUTLET_ID }}
      session={session(["commercial.configuration.read", "commercial.configuration.activate"])}
      workspace={workspace()}
    />);
    expect(screen.getByRole("button", { name: "Activate checkout pricing" }).hasAttribute("disabled")).toBe(true);
    expect(screen.getByText(/Fresh staff step-up is unavailable/)).toBeTruthy();
    expect(screen.getByDisplayValue("500.00")).toBeTruthy();
  });

  it("activates exact-paise pricing only after a resource-bound fresh step-up", async () => {
    const activateCommercialConfiguration = vi.fn(async () => ({
      ok: true as const,
      status: 200,
      data: {
        version: 5,
        minimum_order_subtotal_paise: 50_000,
        delivery_fee_paise: 4_000,
        free_delivery_subtotal_threshold_paise: 100_000
      }
    }));
    const createStepUpChallenge = vi.fn(async () => ({
      ok: true as const,
      status: 201,
      data: {
        actionKey: "commercial_configuration_activate",
        challengeId: "challenge-1",
        expiresInSeconds: 120,
        nonce: "nonce-1",
        requiredProofMethods: ["totp"]
      }
    }));
    const verifyStepUpChallenge = vi.fn(async () => ({
      ok: true as const,
      status: 200,
      data: {
        action_key: "commercial_configuration_activate",
        expires_in_seconds: 90,
        step_up_token: "opaque-step-up-token",
        token_claims: {
          aud: "step_up",
          capability: "commercial.configuration.activate",
          target_hash: "v1:target-hash",
          nonce_hash: "v1:nonce-hash"
        }
      }
    }));
    const current = session(
      ["commercial.configuration.read", "commercial.configuration.activate"],
      { createStepUpChallenge, verifyStepUpChallenge }
    );
    const evidenceSource = vi.fn(async () => ({
      proofMethod: "totp",
      proofEvidenceRef: "opaque-proof-evidence"
    }));
    const defaultBeginEnrollment = vi.fn();
    render(<OperatorSettingsView
      api={{ activateCommercialConfiguration } as unknown as OperatorDashboardApiClient}
      initialCommercial={{
        configured: true,
        version: 4,
        minimum_order_subtotal_paise: 50_000,
        delivery_fee_paise: 4_000,
        free_delivery_subtotal_threshold_paise: 100_000
      }}
      initialFulfilmentTemplates={[]}
      initialStoreSettings={storeSettings()}
      scope={{ storeId: STORE_ID, outletId: OUTLET_ID }}
      session={current}
      stepUpEvidenceSource={evidenceSource}
      totpApi={{
        beginEnrollment: defaultBeginEnrollment,
        confirmEnrollment: vi.fn(),
        createChallengeEvidence: vi.fn()
      } as unknown as OperatorTotpApi}
      workspace={workspace()}
    />);

    fireEvent.click(screen.getByRole("button", { name: "Activate checkout pricing" }));

    expect(await screen.findByText("Checkout pricing activated at version 5.")).toBeTruthy();
    expect(current.createStepUpChallenge).toHaveBeenCalledWith(expect.objectContaining({
      actionKey: "commercial_configuration_activate",
      targetType: "commercial_configuration",
      targetId: `commercial-configuration-v1:${STORE_ID}:${OUTLET_ID}`,
      expectedVersion: 4
    }));
    expect(activateCommercialConfiguration).toHaveBeenCalledWith(expect.objectContaining({
      body: {
        delivery_fee_paise: 4_000,
        expected_version: 4,
        free_delivery_subtotal_threshold_paise: 100_000,
        minimum_order_subtotal_paise: 50_000
      },
      proof: expect.objectContaining({
        action: "commercial_configuration_activate",
        expectedVersion: 4,
        opaqueProof: "opaque-step-up-token"
      })
    }));
    expect(defaultBeginEnrollment).not.toHaveBeenCalled();
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("enrolls TOTP when needed and uses a fresh code for the default cookie-mode proof", async () => {
    const activateCommercialConfiguration = vi.fn(async () => ({
      ok: true as const,
      status: 200,
      data: {
        version: 1,
        minimum_order_subtotal_paise: 50_000,
        delivery_fee_paise: 4_000,
        free_delivery_subtotal_threshold_paise: 100_000
      }
    }));
    const beginEnrollment = vi.fn(async () => ({
      ok: true as const,
      status: 201,
      data: {
        enrollmentId: "enrollment-1",
        provisioningUri: "otpauth://totp/Zapna%3Aowner?secret=JBSWY3DPEHPK3PXP&issuer=Zapna",
        expiresInSeconds: 300
      }
    }));
    const confirmEnrollment = vi.fn(async () => ({
      ok: true as const,
      status: 200,
      data: { state: "enrolled" as const }
    }));
    const createChallengeEvidence = vi.fn(async () => ({
      ok: true as const,
      status: 200,
      data: {
        proofMethod: "totp" as const,
        proofEvidenceRef: "opaque-proof-evidence"
      }
    }));
    const current = commercialSession();
    render(<OperatorSettingsView
      api={{ activateCommercialConfiguration } as unknown as OperatorDashboardApiClient}
      initialCommercial={{
        configured: false,
        version: 0,
        minimum_order_subtotal_paise: 50_000,
        delivery_fee_paise: 4_000,
        free_delivery_subtotal_threshold_paise: 100_000
      }}
      initialFulfilmentTemplates={[]}
      initialStoreSettings={storeSettings()}
      scope={{ storeId: STORE_ID, outletId: OUTLET_ID }}
      session={current}
      totpApi={{
        beginEnrollment,
        confirmEnrollment,
        createChallengeEvidence
      } satisfies OperatorTotpApi}
      workspace={workspace()}
    />);

    fireEvent.click(screen.getByRole("button", { name: "Activate checkout pricing" }));
    expect(await screen.findByRole("dialog", { name: "Confirm with authenticator" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Set up authenticator" }));

    expect(await screen.findByText("JBSWY3DPEHPK3PXP")).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Enrollment code"), {
      target: { value: "123456" }
    });
    fireEvent.submit(screen.getByLabelText("Enrollment code").closest("form")!);

    expect(await screen.findByLabelText("Fresh authenticator code")).toBeTruthy();
    expect(screen.queryByText("JBSWY3DPEHPK3PXP")).toBeNull();
    fireEvent.change(screen.getByLabelText("Fresh authenticator code"), {
      target: { value: "654321" }
    });
    fireEvent.submit(screen.getByLabelText("Fresh authenticator code").closest("form")!);

    expect(await screen.findByText("Checkout pricing activated at version 1.")).toBeTruthy();
    expect(beginEnrollment).toHaveBeenCalledWith(expect.objectContaining({
      idempotencyKey: expect.any(String)
    }));
    expect(confirmEnrollment).toHaveBeenCalledWith(expect.objectContaining({
      enrollmentId: "enrollment-1",
      totpCode: "123456",
      idempotencyKey: expect.any(String)
    }));
    expect(createChallengeEvidence).toHaveBeenCalledWith(expect.objectContaining({
      challengeId: "challenge-1",
      challengeNonce: "nonce-1",
      totpCode: "654321",
      idempotencyKey: expect.any(String)
    }));
    expect(current.verifyStepUpChallenge).toHaveBeenCalledWith(expect.objectContaining({
      proofMethod: "totp",
      proofEvidenceRef: "opaque-proof-evidence"
    }));
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("cancels the default TOTP dialog without activating or retaining setup material", async () => {
    let confirmSignal: AbortSignal | undefined;
    const totpApi = {
      beginEnrollment: vi.fn(async () => ({
        ok: true as const,
        status: 201,
        data: {
          enrollmentId: "enrollment-1",
          provisioningUri: "otpauth://totp/Zapna%3Aowner?secret=JBSWY3DPEHPK3PXP&issuer=Zapna",
          expiresInSeconds: 300
        }
      })),
      confirmEnrollment: vi.fn(({ signal }: { signal?: AbortSignal }) => {
        confirmSignal = signal;
        return new Promise((_resolve, reject) => {
          signal?.addEventListener("abort", () => {
            reject(new DOMException("aborted", "AbortError"));
          }, { once: true });
        });
      }),
      createChallengeEvidence: vi.fn()
    } as unknown as OperatorTotpApi;
    const activateCommercialConfiguration = vi.fn();
    render(<OperatorSettingsView
      api={{ activateCommercialConfiguration } as unknown as OperatorDashboardApiClient}
      initialCommercial={{
        configured: false,
        version: 0,
        minimum_order_subtotal_paise: 50_000,
        delivery_fee_paise: 4_000,
        free_delivery_subtotal_threshold_paise: 100_000
      }}
      initialFulfilmentTemplates={[]}
      initialStoreSettings={storeSettings()}
      scope={{ storeId: STORE_ID, outletId: OUTLET_ID }}
      session={commercialSession()}
      totpApi={totpApi}
      workspace={workspace()}
    />);

    fireEvent.click(screen.getByRole("button", { name: "Activate checkout pricing" }));
    await screen.findByRole("dialog");
    fireEvent.click(screen.getByRole("button", { name: "Set up authenticator" }));
    await screen.findByText("JBSWY3DPEHPK3PXP");
    fireEvent.change(screen.getByLabelText("Enrollment code"), {
      target: { value: "123456" }
    });
    fireEvent.submit(screen.getByLabelText("Enrollment code").closest("form")!);
    await screen.findByRole("button", { name: "Confirming setup…" });
    fireEvent.click(screen.getByRole("button", { name: "Cancel verification" }));

    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(confirmSignal?.aborted).toBe(true);
    expect(screen.queryByText("JBSWY3DPEHPK3PXP")).toBeNull();
    expect(activateCommercialConfiguration).not.toHaveBeenCalled();
  });

  it("persists the minimal store profile and records only matching server scope", async () => {
    const updateOperatorStoreSettings = vi.fn(async () => ({
      ok: true as const,
      status: 200,
      data: { ...storeSettings(), version: 4, legal_name: "Zapna Pilot Market" }
    }));
    render(<OperatorSettingsView
      api={{ updateOperatorStoreSettings } as unknown as OperatorDashboardApiClient}
      initialCommercial={{ configured: false, version: 0 }}
      initialFulfilmentTemplates={[]}
      initialStoreSettings={storeSettings()}
      scope={{ storeId: STORE_ID, outletId: OUTLET_ID }}
      session={session(["commercial.configuration.read", "operator.owner"])}
      workspace={workspace()}
    />);

    fireEvent.change(screen.getByLabelText("Legal name"), {
      target: { value: "Zapna Pilot Market" }
    });
    fireEvent.click(screen.getByRole("button", { name: "Save store details" }));

    expect(await screen.findByText("Store details saved at version 4.")).toBeTruthy();
    expect(updateOperatorStoreSettings).toHaveBeenCalledWith(expect.objectContaining({
      body: {
        expected_version: 3,
        legal_name: "Zapna Pilot Market",
        support_phone_e164: "+919876543210",
        address_line_1: "12 Market Road",
        address_line_2: "",
        city: "Kottayam",
        state: "Kerala",
        postal_code: "686001",
        time_zone: "Asia/Kolkata",
        opens_at_local: "08:00",
        closes_at_local: "22:00"
      },
      idempotencyKey: expect.any(String)
    }));
  });

  it("creates one delivery-only two-hour window from the latest server template version", async () => {
    const existing = fulfilmentTemplate({
      template_id: "30000000-0000-4000-8000-000000000001",
      version: 3
    });
    const created = fulfilmentTemplate({
      template_id: "30000000-0000-4000-8000-000000000002",
      version: 4,
      local_start_minute: 720
    });
    const createOperatorFulfilmentWindowTemplate = vi.fn(async () => ({
      ok: true as const,
      status: 201,
      data: created
    }));
    render(<OperatorSettingsView
      api={{ createOperatorFulfilmentWindowTemplate } as unknown as OperatorDashboardApiClient}
      initialCommercial={{ configured: false, version: 0 }}
      initialFulfilmentTemplates={[existing]}
      initialStoreSettings={storeSettings()}
      scope={{ storeId: STORE_ID, outletId: OUTLET_ID }}
      session={session([
        "commercial.configuration.read",
        "fulfilment_windows.owner.configure"
      ])}
      workspace={workspace()}
    />);

    fireEvent.change(screen.getByLabelText("Window starts"), {
      target: { value: "12:00" }
    });
    fireEvent.change(screen.getByLabelText("Effective from"), {
      target: { value: "2026-08-14" }
    });
    fireEvent.click(screen.getByRole("button", { name: "Create delivery window" }));

    expect(await screen.findByText("Delivery window saved at server version 4.")).toBeTruthy();
    expect(createOperatorFulfilmentWindowTemplate).toHaveBeenCalledWith({
      scope: { storeId: STORE_ID, outletId: OUTLET_ID },
      idempotencyKey: expect.any(String),
      body: {
        mode: "delivery",
        local_start_minute: 720,
        capacity: 10,
        preparation_lead_minutes: 10,
        effective_from: "2026-08-14",
        state: "enabled",
        expected_version: 3
      }
    });
    expect(screen.getByText(/2-hour delivery/)).toBeTruthy();
    expect(screen.queryByText(/pickup/i)).toBeNull();
  });
});

const STORE_ID = "20000000-0000-4000-8000-000000000003";
const OUTLET_ID = "20000000-0000-4000-8000-000000000004";

function workspace() {
  return {
    actor_id: "20000000-0000-4000-8000-000000000001",
    tenant_id: "20000000-0000-4000-8000-000000000002",
    store_id: STORE_ID,
    outlet_id: OUTLET_ID,
    name: "Pilot Supermarket",
    status: "active"
  };
}

function storeSettings() {
  return {
    store_id: STORE_ID,
    outlet_id: OUTLET_ID,
    configured: true,
    version: 3,
    legal_name: "Pilot Supermarket Private Limited",
    support_phone_e164: "+919876543210",
    address_line_1: "12 Market Road",
    city: "Kottayam",
    state: "Kerala",
    postal_code: "686001",
    time_zone: "Asia/Kolkata",
    opens_at_local: "08:00",
    closes_at_local: "22:00"
  };
}

function fulfilmentTemplate(overrides: Record<string, unknown> = {}) {
  return {
    template_id: "30000000-0000-4000-8000-000000000001",
    version: 1,
    mode: "delivery" as const,
    local_start_minute: 600,
    duration_minutes: 120,
    capacity: 10,
    preparation_lead_minutes: 60,
    effective_from: "2026-08-14T00:00:00+05:30",
    state: "enabled" as const,
    ...overrides
  };
}

function commercialSession(): OperatorSession {
  return session(
    ["commercial.configuration.read", "commercial.configuration.activate"],
    {
      createStepUpChallenge: vi.fn(async () => ({
        ok: true as const,
        status: 201,
        data: {
          actionKey: "commercial_configuration_activate",
          challengeId: "challenge-1",
          expiresInSeconds: 120,
          nonce: "nonce-1",
          requiredProofMethods: ["totp"]
        }
      })),
      verifyStepUpChallenge: vi.fn(async () => ({
        ok: true as const,
        status: 200,
        data: {
          action_key: "commercial_configuration_activate",
          expires_in_seconds: 90,
          step_up_token: "opaque-step-up-token",
          token_claims: {
            aud: "step_up",
            capability: "commercial.configuration.activate",
            target_hash: "v1:target-hash",
            nonce_hash: "v1:nonce-hash"
          }
        }
      }))
    }
  );
}

function session(
  capabilities: string[],
  overrides: Partial<OperatorSession> = {}
): OperatorSession {
  return {
    facts: {
      actorId: "20000000-0000-4000-8000-000000000001",
      actorType: "tenant_member",
      tenantId: "20000000-0000-4000-8000-000000000002",
      deviceBindingId: "20000000-0000-4000-8000-000000000005",
      assuranceLevel: "aal2",
      expiresAt: "2099-01-01T00:00:00Z",
      capabilities
    },
    access: {
      allowed: true,
      role: "owner",
      capabilities: new Set(capabilities)
    },
    createStepUpChallenge: vi.fn(),
    verifyStepUpChallenge: vi.fn(),
    ...overrides
  };
}
