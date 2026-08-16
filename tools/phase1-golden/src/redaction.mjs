import { createHash } from "node:crypto";

const secretKeyPattern =
  /(otp|code|phone|cookie|token|secret|password|credential|authorization|device.?proof|invite|transfer|provider.?body|workbook.?bytes)/i;
const safeReferenceKeyPattern = /(?:_id|_ids|_ref|_refs|_hash|_hashes|_digest|_digests|_count|_counts)$/i;
const unsafeValuePatterns = [
  /\b(?:\+?91[-\s]?)?[6-9]\d{9}\b/,
  /\b\d{6}\b/,
  /(?:bearer|session|cookie)\s+[A-Za-z0-9._~+/=-]{12,}/i,
  /(?:postgres|postgresql):\/\/[^/\s]+:[^@\s]+@/i,
];

export function sha256(value) {
  return createHash("sha256").update(value).digest("hex");
}

export function assertSafeRecord(value, path = "record") {
  if (value === null || value === undefined) return;
  if (Array.isArray(value)) {
    value.forEach((entry, index) => assertSafeRecord(entry, `${path}[${index}]`));
    return;
  }
  if (typeof value === "object") {
    for (const [key, entry] of Object.entries(value)) {
      const safeFailureCode =
        path.endsWith(".error")
        && key === "code"
        && typeof entry === "string"
        && /^[a-z0-9_.-]{1,80}$/i.test(entry);
      const safeValidationReason =
        path.endsWith(".error.meta")
        && key === "reason_code"
        && safeMetaAtom(entry);
      if (
        secretKeyPattern.test(key)
        && !safeReferenceKeyPattern.test(key)
        && !safeFailureCode
        && !safeValidationReason
      ) {
        throw new Error(`${path}.${key} is not safe persistent state`);
      }
      assertSafeRecord(entry, `${path}.${key}`);
    }
    return;
  }
  if (typeof value !== "string") return;
  for (const pattern of unsafeValuePatterns) {
    if (pattern.test(value)) throw new Error(`${path} contains secret or PII-shaped data`);
  }
}

export function safeError(error) {
  const result = {
    name: "GoldenStageError",
    code: safeCode(error?.code),
    message: typeof error?.safeMessage === "string"
      ? safeMessage(error.safeMessage)
      : "The golden stage failed; inspect the private diagnostic.",
  };
  if (
    safeMetaAtom(error?.safeMeta?.field)
    && safeMetaAtom(error?.safeMeta?.reason_code)
  ) {
    result.meta = {
      field: error.safeMeta.field,
      reason_code: error.safeMeta.reason_code,
    };
  }
  return result;
}

export function sanitizeIdentifierRecord(record) {
  const result = structuredClone(record ?? {});
  assertSafeRecord(result);
  return result;
}

function safeCode(value) {
  const normalized = String(value ?? "phase1.golden.failed").trim();
  return /^[a-z0-9_.-]{1,80}$/i.test(normalized) ? normalized : "phase1.golden.failed";
}

function safeMessage(value) {
  const normalized = String(value ?? "The golden stage failed.").trim();
  if (normalized.length === 0 || normalized.length > 240) return "The golden stage failed.";
  for (const pattern of unsafeValuePatterns) {
    if (pattern.test(normalized)) return "The golden stage failed; inspect the private diagnostic.";
  }
  return normalized;
}

function safeMetaAtom(value) {
  return typeof value === "string" && /^[a-z][a-z0-9_]{0,63}$/.test(value);
}
