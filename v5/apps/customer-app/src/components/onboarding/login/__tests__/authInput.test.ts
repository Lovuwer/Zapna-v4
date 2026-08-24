import { describe, expect, test } from 'bun:test';
import {
  formatOtpCountdown,
  isValidIndianMobileNumber,
  normaliseOtpDigits,
  normalisePhoneDigits,
  otpSubmissionDecision,
} from '../authInput';

describe('authentication input helpers', () => {
  test('phone input keeps at most ten digits', () => {
    expect(normalisePhoneDigits('90000-00000')).toBe('9000000000');
  });

  test('Indian mobile numbers accept each valid leading digit', () => {
    for (const leadingDigit of ['6', '7', '8', '9']) {
      expect(isValidIndianMobileNumber(`${leadingDigit}000000000`)).toBe(true);
    }
  });

  test('Indian mobile numbers reject invalid shape and prefixes', () => {
    expect(isValidIndianMobileNumber('5000000000')).toBe(false);
    expect(isValidIndianMobileNumber('900000000')).toBe(false);
    expect(isValidIndianMobileNumber('90000000000')).toBe(false);
    expect(isValidIndianMobileNumber('90000a0000')).toBe(false);
  });

  test('OTP input keeps at most six digits', () => {
    expect(normaliseOtpDigits('24 68-10123')).toBe('246810');
  });

  test('OTP input submits each completed code once until the field changes', () => {
    const first = otpSubmissionDecision(null, '246810');
    expect(first).toEqual({ submittedCode: '246810', shouldVerify: true });
    expect(otpSubmissionDecision(first.submittedCode, '246810')).toEqual({
      submittedCode: '246810',
      shouldVerify: false,
    });
    expect(otpSubmissionDecision(first.submittedCode, '')).toEqual({
      submittedCode: null,
      shouldVerify: false,
    });
    expect(otpSubmissionDecision(null, '246810')).toEqual({
      submittedCode: '246810',
      shouldVerify: true,
    });
  });

  test('resend countdown stays zero-padded in minutes and seconds', () => {
    expect(formatOtpCountdown(25)).toBe('00:25');
    expect(formatOtpCountdown(0)).toBe('00:00');
    expect(formatOtpCountdown(61)).toBe('01:01');
  });
});
