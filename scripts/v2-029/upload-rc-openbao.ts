const authorityGrammar = /^[A-Za-z0-9._-]{16,4096}$/;

export type OpenBaoTokenKind = "provisioner" | "runtime";
export type OpenBaoTokenCredential = { token: string; accessor: string };
export type OpenBaoAccessorClassification = "match" | "unrelated" | "malformed-same-operation" | "unknown";

export const openBaoTokenLeaseContract = {
  provisioner: { duration: "15m", seconds: 900 },
  runtime: { duration: "720h", seconds: 2_592_000 },
} as const;

export function parseOpenBaoCredential(source: string): OpenBaoTokenCredential | undefined {
  try {
    const value: unknown = JSON.parse(source);
    if (!isObject(value)) return undefined;
    const auth = isObject(value.auth) ? value.auth : value;
    const token = typeof auth.client_token === "string" ? auth.client_token : auth.token;
    const accessor = typeof auth.accessor === "string" ? auth.accessor : value.accessor;
    if (typeof token !== "string" || typeof accessor !== "string" || !authorityGrammar.test(token) || !authorityGrammar.test(accessor)) return undefined;
    return { token, accessor };
  } catch {
    return undefined;
  }
}

export function parseOpenBaoAccessorList(source: string): string[] | undefined {
  try {
    const value: unknown = JSON.parse(source);
    const raw = Array.isArray(value) ? value : isObject(value) && Array.isArray(value.keys) ? value.keys : isObject(value) && isObject(value.data) && Array.isArray(value.data.keys) ? value.data.keys : undefined;
    if (raw === undefined || !raw.every((item): item is string => typeof item === "string" && authorityGrammar.test(item))) return undefined;
    return [...new Set(raw)].sort();
  } catch {
    return undefined;
  }
}

export function newOpenBaoAccessors(baseline: readonly string[], current: readonly string[]): string[] {
  const known = new Set(baseline);
  return current.filter((accessor) => !known.has(accessor));
}

export function classifyOpenBaoAccessor(source: string, kind: OpenBaoTokenKind, expectedAccessor: string, operationID: string): OpenBaoAccessorClassification {
  try {
    const parsed: unknown = JSON.parse(source);
    if (!isObject(parsed)) return "unknown";
    const value = isObject(parsed.data) ? parsed.data : parsed;
    if (!isObject(value.meta) || typeof value.meta.zapna_operation !== "string") return "unknown";
    if (value.meta.zapna_operation !== operationID) return "unrelated";
    const runtime = kind === "runtime";
    const expectedPolicy = runtime ? "zapna-v2-029-upload-runtime" : "zapna-v2-029-upload-provision";
    const expectedPath = runtime ? "auth/token/create/zapna-v2-029-upload-runtime" : "auth/token/create";
    const expectedTTL = openBaoTokenLeaseContract[kind].seconds;
    const matches = value.accessor === expectedAccessor && value.path === expectedPath && value.orphan === true && value.renewable === false && value.creation_ttl === expectedTTL && value.explicit_max_ttl === expectedTTL &&
      Array.isArray(value.policies) && value.policies.length === 1 && value.policies[0] === expectedPolicy &&
      value.meta.zapna_scope === (runtime ? "v2-029-runtime" : "v2-029-provisioner");
    return matches ? "match" : "malformed-same-operation";
  } catch {
    return "unknown";
  }
}

function isObject(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}
