import { expect, test } from 'bun:test';
import {
  canBrowseFeed,
  canPlaceOrder,
  normalizeServiceabilityType,
  normalizeStatus,
  ServiceabilityStatus,
  ServiceabilityType,
} from '../serviceability';

test('only a serviceable verdict permits order placement', () => {
  expect(canPlaceOrder(ServiceabilityStatus.SERVICEABILITY_STATUS_INVALID)).toBe(false);
  expect(canPlaceOrder(ServiceabilityStatus.SERVICEABILITY_STATUS_NON_SERVICEABLE)).toBe(false);
  expect(canPlaceOrder(ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE_WITH_BANNER)).toBe(false);
  expect(canPlaceOrder(ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE)).toBe(true);
  expect(canPlaceOrder('garbage')).toBe(false);
});

test('serviceable and serviceable-with-banner verdicts permit feed browsing', () => {
  expect(canBrowseFeed(ServiceabilityStatus.SERVICEABILITY_STATUS_INVALID)).toBe(false);
  expect(canBrowseFeed(ServiceabilityStatus.SERVICEABILITY_STATUS_NON_SERVICEABLE)).toBe(false);
  expect(canBrowseFeed(ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE_WITH_BANNER)).toBe(true);
  expect(canBrowseFeed(ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE)).toBe(true);
  expect(canBrowseFeed('garbage')).toBe(false);
});

test('unknown, absent, and malformed statuses normalize to invalid', () => {
  expect(normalizeStatus('SERVICEABILITY_STATUS_UNRECOGNIZED')).toBe(
    ServiceabilityStatus.SERVICEABILITY_STATUS_INVALID
  );
  expect(normalizeStatus(undefined)).toBe(ServiceabilityStatus.SERVICEABILITY_STATUS_INVALID);
  expect(normalizeStatus(3)).toBe(ServiceabilityStatus.SERVICEABILITY_STATUS_INVALID);
  expect(normalizeStatus(ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE)).toBe(
    ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE
  );
});

test('unknown, absent, and malformed serviceability types normalize to invalid', () => {
  expect(normalizeServiceabilityType('SERVICEABILITY_TYPE_UNRECOGNIZED')).toBe(
    ServiceabilityType.SERVICEABILITY_TYPE_INVALID
  );
  expect(normalizeServiceabilityType(undefined)).toBe(
    ServiceabilityType.SERVICEABILITY_TYPE_INVALID
  );
  expect(normalizeServiceabilityType(3)).toBe(
    ServiceabilityType.SERVICEABILITY_TYPE_INVALID
  );
  expect(
    normalizeServiceabilityType(
      ServiceabilityType.SERVICEABILITY_TYPE_FAST_SERVICEABLE
    )
  ).toBe(ServiceabilityType.SERVICEABILITY_TYPE_FAST_SERVICEABLE);
});
