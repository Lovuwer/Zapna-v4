export const IMPORT_CONTROL_ROOM_CAPABILITIES = [
  "upload.request",
  "upload.finalize.request",
  "upload.metadata_read",
  "upload.cancel",
  "import.parser.parse.start",
  "import.parser.parse.read",
  "mapping.run.create",
  "mapping.run.read",
  "mapping.suggestion.review",
  "mapping.profile.create",
  "mapping.profile.activate",
  "mapping.profile.read",
  "mapping.profile.revoke",
  "catalog.import.run.create",
  "catalog.import.run.read",
  "catalog.import.validate",
  "catalog.import.decision.write",
  "catalog.import.approve",
  "catalog.import.apply",
  "catalog.import.repair",
  "commercial.configuration.read",
  "commercial.configuration.activate"
] as const;

/**
 * Capabilities shared by both V2-013 owner and operator assignments.
 *
 * The control room still exposes owner-only actions when their individual
 * capabilities are present, but those optional actions must not prevent an
 * operator from entering the workspace.
 */
export const OPERATOR_IMPORT_WORKSPACE_CAPABILITIES = [
  "upload.request",
  "upload.finalize.request",
  "upload.metadata_read",
  "import.parser.parse.start",
  "import.parser.parse.read",
  "mapping.run.create",
  "mapping.run.read",
  "mapping.suggestion.review",
  "mapping.profile.create",
  "mapping.profile.read",
  "catalog.import.run.create",
  "catalog.import.run.read",
  "catalog.import.validate",
  "catalog.import.decision.write",
  "catalog.import.approve",
  "catalog.import.apply",
  "catalog.import.repair",
  "commercial.configuration.read",
  "commercial.configuration.activate"
] as const;

export type OperatorRole = "owner" | "operator";

export type OperatorSessionFacts = Readonly<{
  actorId: string;
  actorType: string;
  tenantId: string;
  deviceBindingId: string;
  assuranceLevel: string;
  expiresAt: string;
  capabilities: readonly string[];
}>;

export type OperatorAccessDecision =
  | Readonly<{ allowed: true; role: OperatorRole; capabilities: ReadonlySet<string> }>
  | Readonly<{ allowed: false; code: "missing_capability" | "unsupported_actor" | "expired_session" | "tenant_context_missing" }>;

const ROLE_BY_ACTOR_TYPE: Readonly<Record<string, OperatorRole | undefined>> = {
  owner: "owner",
  operator: "operator",
  tenant_owner: "owner",
  tenant_operator: "operator"
};

export function decideOperatorAccess(
  facts: OperatorSessionFacts,
  requestedCapabilities: readonly string[] = IMPORT_CONTROL_ROOM_CAPABILITIES
): OperatorAccessDecision {
  const capabilities = new Set(facts.capabilities);
  const role = facts.actorType === "tenant_member"
    ? capabilities.has("operator.owner") ? "owner" : "operator"
    : ROLE_BY_ACTOR_TYPE[facts.actorType];
  if (!role) return { allowed: false, code: "unsupported_actor" };
  if (!facts.tenantId.trim()) return { allowed: false, code: "tenant_context_missing" };
  const expiresAt = Date.parse(facts.expiresAt);
  if (!facts.deviceBindingId.trim() || !Number.isFinite(expiresAt) || expiresAt <= Date.now()) {
    return { allowed: false, code: "expired_session" };
  }
  if (requestedCapabilities.some((capability) => !capabilities.has(capability))) {
    return { allowed: false, code: "missing_capability" };
  }
  return { allowed: true, role, capabilities };
}

export function canUseCapability(decision: OperatorAccessDecision, capability: string): boolean {
  return decision.allowed && decision.capabilities.has(capability);
}

export function roleLabel(role: OperatorRole): string {
  return role === "owner" ? "Owner" : "Operator";
}
