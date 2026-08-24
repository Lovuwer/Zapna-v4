/**
 * A deliberately local OTP contract for reviewing the authentication screens. It never
 * talks to a phone, SMS provider, or backend; the delivery object simply models the
 * moments the UI needs to react to.
 */

export const ACCEPTED_FAKE_OTP = '246810';
export const FAKE_OTP_SEND_LATENCY_MS = 180;
/** An SMS lands in seconds, not in one beat: at 900 ms nobody could ever out-type the
 *  auto-fill, which made the rejected-code state unreachable by hand. */
export const FAKE_OTP_AUTO_FILL_DELAY_MS = 3200;
export const FAKE_OTP_VERIFY_LATENCY_MS = 450;

export interface FakeOtpDelivery {
  id: string;
  code: typeof ACCEPTED_FAKE_OTP;
  autoFillDelayMs: number;
}

export type FakeOtpVerification =
  | { status: 'success' }
  | { status: 'error'; message: 'That verification code is not valid. Try again.' };

export type FakeOtpAutoFillStatus = 'pending' | 'applied';

/** User editing permanently wins over a pending simulated SMS for that screen instance. */
export function shouldApplyFakeOtpAutoFill(
  status: FakeOtpAutoFillStatus,
  userHasEdited: boolean
): boolean {
  return status === 'pending' && !userHasEdited;
}

let deliverySequence = 0;
let latestDelivery: FakeOtpDelivery | null = null;

function wait(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

/** Creates a local delivery after the same brief acknowledgement a real send has. */
export async function sendFakeOtp(): Promise<FakeOtpDelivery> {
  await wait(FAKE_OTP_SEND_LATENCY_MS);

  deliverySequence += 1;
  latestDelivery = {
    id: `fake-otp-${deliverySequence}`,
    code: ACCEPTED_FAKE_OTP,
    autoFillDelayMs: FAKE_OTP_AUTO_FILL_DELAY_MS,
  };
  return latestDelivery;
}

/** The phone screen hands its local delivery to OTP without placing entered data in a URL. */
export function latestFakeOtpDelivery(): FakeOtpDelivery | null {
  return latestDelivery;
}

/**
 * F-011. The autofill is a review convenience: it types the code for you so the flow can be
 * walked without an SMS. Shipped, it would mean sign-in has no second factor at all — the six
 * boxes would fill themselves and let anyone holding the handset in. It is therefore switched
 * off in a release bundle, which is the only place `__DEV__` is `false`; a test runner (where
 * the symbol is not defined at all) keeps it, because the contract under test is the harness.
 */
export function fakeOtpAutoFillEnabled(): boolean {
  return typeof __DEV__ === 'undefined' || __DEV__;
}

/**
 * Mirrors an SMS Retriever callback. The caller owns applying its returned code to the
 * segmented fields, which keeps this utility framework-free and makes cancellation on
 * unmount explicit. Every autofill path routes through here, so this is the one place the
 * release-build gate has to hold.
 */
export function scheduleFakeSmsAutoFill(
  delivery: FakeOtpDelivery,
  onCode: (code: string) => void,
  delayMs = delivery.autoFillDelayMs
): () => void {
  if (!fakeOtpAutoFillEnabled()) return () => {};
  const timer = setTimeout(() => onCode(delivery.code), delayMs);
  return () => clearTimeout(timer);
}

/** Validates a completed code after a visible local verification beat. */
export async function verifyFakeOtp(code: string): Promise<FakeOtpVerification> {
  await wait(FAKE_OTP_VERIFY_LATENCY_MS);
  return code === ACCEPTED_FAKE_OTP
    ? { status: 'success' }
    : { status: 'error', message: 'That verification code is not valid. Try again.' };
}
