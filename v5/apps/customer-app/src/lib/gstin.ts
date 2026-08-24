// src/lib/gstin.ts
const GSTIN_RE = /^[0-9]{2}[A-Z]{5}[0-9]{4}[A-Z][1-9A-Z]Z[0-9A-Z]$/;

export function isValidGstin(value: string): boolean {
  return GSTIN_RE.test(normalizeGstin(value));
}

export function normalizeGstin(value: string): string {
  return value.trim().toUpperCase();
}
