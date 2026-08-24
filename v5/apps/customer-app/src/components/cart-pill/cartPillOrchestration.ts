import type { CartPillMode } from './cartPillMachine';
import { CART_PILL_MOTION } from './cartPillMotion';

export interface CartPillTimerScheduler {
  set(callback: () => void, delayMs: number): unknown;
  clear(handle: unknown): void;
}

const systemTimerScheduler: CartPillTimerScheduler = {
  set: (callback, delayMs) => setTimeout(callback, delayMs),
  clear: (handle) => clearTimeout(handle as ReturnType<typeof setTimeout>),
};

export function performCartPillPress(
  hapticTap: () => void,
  navigateToCart: () => void
): void {
  hapticTap();
  navigateToCart();
}

export function cartPillHoldDuration(mode: CartPillMode): number | null {
  if (mode === 'progressExpanded') return CART_PILL_MOTION.firstAddHoldMs;
  if (mode === 'unlockHolding') return CART_PILL_MOTION.postNudgeHoldMs;
  return null;
}

export function cartPillCelebrationDelay(mode: CartPillMode): number | null {
  return mode === 'unlockCelebrating'
    ? CART_PILL_MOTION.postNudgeDelayMs
    : null;
}

export function startCartPillHoldTimer(
  mode: CartPillMode,
  onExpired: () => void,
  scheduler: CartPillTimerScheduler = systemTimerScheduler
): () => void {
  const duration = cartPillHoldDuration(mode);
  if (duration === null) return () => {};
  const handle = scheduler.set(onExpired, duration);
  return () => scheduler.clear(handle);
}
