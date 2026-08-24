import { describe, expect, test } from 'bun:test';
import {
  cardLast4,
  formatCardNumber,
  formatExpiry,
  isValidCardNumber,
  isValidCvv,
  isValidExpiry,
  luhnValid,
} from '../cards';

describe('formatCardNumber', () => {
  test('groups digits in fours and caps at 16', () => {
    expect(formatCardNumber('4111111111111111')).toBe('4111 1111 1111 1111');
    expect(formatCardNumber('4111-1111 2222')).toBe('4111 1111 2222');
    expect(formatCardNumber('41111111111111112222')).toBe('4111 1111 1111 1111');
  });
});

describe('luhn / card number', () => {
  test('accepts known-good test numbers', () => {
    expect(luhnValid('4111111111111111')).toBe(true);
    expect(isValidCardNumber('4111 1111 1111 1111')).toBe(true);
    expect(isValidCardNumber('5555 5555 5555 4444')).toBe(true);
  });

  test('rejects checksum failures and wrong lengths', () => {
    expect(isValidCardNumber('4111 1111 1111 1112')).toBe(false);
    expect(isValidCardNumber('4111 1111 1111')).toBe(false);
    expect(luhnValid('')).toBe(false);
  });
});

describe('expiry', () => {
  const now = new Date(2026, 6, 16); // 2026-07-16

  test('formats with an auto slash', () => {
    expect(formatExpiry('1')).toBe('1');
    expect(formatExpiry('12')).toBe('12');
    expect(formatExpiry('123')).toBe('12/3');
    expect(formatExpiry('1230')).toBe('12/30');
  });

  test('validates month range and past dates', () => {
    expect(isValidExpiry('12/30', now)).toBe(true);
    expect(isValidExpiry('07/26', now)).toBe(true); // valid through end of month
    expect(isValidExpiry('06/26', now)).toBe(false); // last month
    expect(isValidExpiry('13/30', now)).toBe(false);
    expect(isValidExpiry('00/30', now)).toBe(false);
    expect(isValidExpiry('7/26', now)).toBe(false); // must be MM/YY
  });
});

describe('cvv + last4', () => {
  test('cvv is 3-4 digits', () => {
    expect(isValidCvv('123')).toBe(true);
    expect(isValidCvv('1234')).toBe(true);
    expect(isValidCvv('12')).toBe(false);
    expect(isValidCvv('12a')).toBe(false);
  });

  test('last4 reads the trailing digits', () => {
    expect(cardLast4('4111 1111 1111 1111')).toBe('1111');
    expect(cardLast4('5555 5555 5555 4444')).toBe('4444');
  });
});
