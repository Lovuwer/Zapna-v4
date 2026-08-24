// src/lib/__tests__/gstin.test.ts
import { describe, expect, test } from 'bun:test';
import { isValidGstin, normalizeGstin } from '../gstin';

describe('gstin', () => {
  test('accepts valid GSTIN values', () => {
    expect(isValidGstin('27AAPFU0939F1ZV')).toBe(true);
    expect(isValidGstin('29ABCDE1234F1Z5')).toBe(true);
  });

  test('rejects invalid GSTIN values', () => {
    expect(isValidGstin('27AAPFU0939F1Z')).toBe(false);
    expect(isValidGstin('27AAPFU0939F1ZVV')).toBe(false);
    expect(isValidGstin('')).toBe(false);
    expect(isValidGstin('abc')).toBe(false);
  });

  test('normalizes before validating', () => {
    expect(isValidGstin('27aapfu0939f1zv')).toBe(true);
    expect(isValidGstin(' 29ABCDE1234F1Z5 ')).toBe(true);
  });

  test('normalizes GSTIN values', () => {
    expect(normalizeGstin(' 27aapfu0939f1zv ')).toBe('27AAPFU0939F1ZV');
  });
});
