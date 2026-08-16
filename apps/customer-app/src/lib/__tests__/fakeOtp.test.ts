import { describe, expect, test } from 'bun:test';
import {
  ACCEPTED_FAKE_OTP,
  scheduleFakeSmsAutoFill,
  sendFakeOtp,
  shouldApplyFakeOtpAutoFill,
  verifyFakeOtp,
} from '../fakeOtp';

describe('fake OTP service', () => {
  test('send creates a local delivery for the accepted fixed code', async () => {
    const delivery = await sendFakeOtp();

    expect(delivery.code).toBe(ACCEPTED_FAKE_OTP);
    expect(delivery.autoFillDelayMs).toBeGreaterThan(0);
    expect(delivery.id).toMatch(/^fake-otp-/);
  });

  test('verify accepts the exported fixed code', async () => {
    await expect(verifyFakeOtp(ACCEPTED_FAKE_OTP)).resolves.toEqual({ status: 'success' });
  });

  test('verify exposes an invalid six-digit code as an error', async () => {
    await expect(verifyFakeOtp('111111')).resolves.toEqual({
      status: 'error',
      message: 'That verification code is not valid. Try again.',
    });
  });

  test('the simulated SMS retriever delivers the sent code after its scheduled beat', async () => {
    const delivery = await sendFakeOtp();
    const received = new Promise<string>((resolve) => {
      scheduleFakeSmsAutoFill(delivery, resolve, 0);
    });

    await expect(received).resolves.toBe(ACCEPTED_FAKE_OTP);
  });

  test('a release bundle gets no autofill at all — the harness is dev-only (F-011)', async () => {
    const delivery = await sendFakeOtp();
    const globals = globalThis as { __DEV__?: boolean };
    const had = '__DEV__' in globals;
    const previous = globals.__DEV__;

    globals.__DEV__ = false;
    try {
      let filled = false;
      const cancel = scheduleFakeSmsAutoFill(delivery, () => {
        filled = true;
      }, 0);
      await new Promise((resolve) => setTimeout(resolve, 5));
      cancel();
      expect(filled).toBe(false);
    } finally {
      if (had) globals.__DEV__ = previous;
      else delete globals.__DEV__;
    }
  });

  test('autofill applies only while pending and untouched', () => {
    expect(shouldApplyFakeOtpAutoFill('pending', false)).toBe(true);
    expect(shouldApplyFakeOtpAutoFill('pending', true)).toBe(false);
    expect(shouldApplyFakeOtpAutoFill('applied', false)).toBe(false);
  });
});
