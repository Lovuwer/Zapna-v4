import { describe, expect, it } from "vitest";
import {
  decideOperatorAccess,
  IMPORT_CONTROL_ROOM_CAPABILITIES,
  OPERATOR_IMPORT_WORKSPACE_CAPABILITIES
} from "./operator-access";

const facts = {
  actorId: "actor-1",
  actorType: "operator",
  tenantId: "tenant-1",
  deviceBindingId: "device-1",
  assuranceLevel: "strong",
  expiresAt: "2999-01-01T00:00:00.000Z",
  capabilities: IMPORT_CONTROL_ROOM_CAPABILITIES
};

describe("operator access", () => {
  it("requires the exact backend capability set", () => {
    const decision = decideOperatorAccess(facts);
    expect(decision.allowed).toBe(true);
  });

  it("recognizes a provisioned tenant-member owner from the exact owner capability", () => {
    const decision = decideOperatorAccess({
      ...facts,
      actorType: "tenant_member",
      capabilities: ["operator.owner", ...IMPORT_CONTROL_ROOM_CAPABILITIES]
    });
    expect(decision.allowed && decision.role).toBe("owner");
  });

  it("keeps owner-only actions out of the operator workspace entry contract", () => {
    expect(OPERATOR_IMPORT_WORKSPACE_CAPABILITIES).not.toContain("upload.cancel");
    expect(OPERATOR_IMPORT_WORKSPACE_CAPABILITIES).not.toContain("mapping.profile.activate");
    expect(OPERATOR_IMPORT_WORKSPACE_CAPABILITIES).not.toContain("mapping.profile.revoke");
    expect(decideOperatorAccess(
      { ...facts, actorType: "tenant_member", capabilities: OPERATOR_IMPORT_WORKSPACE_CAPABILITIES },
      OPERATOR_IMPORT_WORKSPACE_CAPABILITIES
    )).toMatchObject({ allowed: true, role: "operator" });
  });

  it("fails closed for an actor without import capabilities", () => {
    const decision = decideOperatorAccess({ ...facts, capabilities: [] });
    expect(decision).toEqual({ allowed: false, code: "missing_capability" });
  });

  it("does not accept picker actor claims", () => {
    const decision = decideOperatorAccess({ ...facts, actorType: "picker" });
    expect(decision).toEqual({ allowed: false, code: "unsupported_actor" });
  });
});
