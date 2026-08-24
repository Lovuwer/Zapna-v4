import { describe, expect, test } from 'bun:test';
import {
  getProfileChangeConfirmation,
  isProfileUpdateAllowed,
  isProfileValueValid,
  normaliseMobileNumber,
} from '../profile';

describe('account profile rules', () => {
  test('requires a non-empty name', () => {
    expect(isProfileValueValid('name', '')).toBe(false);
    expect(isProfileValueValid('name', '   ')).toBe(false);
    expect(isProfileValueValid('name', 'Joel')).toBe(true);
  });

  test('does not enable updates for formatting-only changes', () => {
    expect(isProfileUpdateAllowed('name', 'Joel', ' Joel ')).toBe(false);
    expect(isProfileUpdateAllowed('email', 'joel@example.com', ' joel@example.com ')).toBe(false);
    expect(isProfileUpdateAllowed('name', 'Joel', 'Joel Thomas')).toBe(true);
  });

  test('accepts only a complete ten-digit mobile number', () => {
    expect(normaliseMobileNumber('+91 98765-43210')).toBe('9876543210');
    expect(isProfileValueValid('mobile', '9876543210')).toBe(true);
    expect(isProfileValueValid('mobile', '987654321')).toBe(false);
    expect(isProfileValueValid('mobile', '98765 43210')).toBe(false);
  });

  test('validates email addresses used by the recovered profile form', () => {
    expect(isProfileValueValid('email', 'joel@example.com')).toBe(true);
    expect(isProfileValueValid('email', 'joel@example')).toBe(false);
    expect(isProfileValueValid('email', '@example.com')).toBe(false);
  });

  test('preserves the recovered reuse warnings for contact details', () => {
    expect(getProfileChangeConfirmation('email', 'old@example.com')).toEqual({
      title: 'Are You Sure?',
      message:
        'You will not be able to reuse email old@example.com for the next 1 month. Do you want to continue?',
    });
    expect(getProfileChangeConfirmation('mobile', '9876543210')).toEqual({
      title: 'Are You Sure?',
      message:
        'You will not be able to reuse number 9876543210 for the next 6 months. Do you want to continue?',
    });
    expect(getProfileChangeConfirmation('name', 'Joel')).toBeUndefined();
  });
});
