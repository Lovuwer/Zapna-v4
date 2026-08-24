import { describe, expect, test } from 'bun:test';
import {
  cartPillCelebrationDelay,
  cartPillHoldDuration,
  performCartPillPress,
  startCartPillHoldTimer,
  type CartPillTimerScheduler,
} from '../cartPillOrchestration';
import { CART_PILL_MOTION } from '../cartPillMotion';

class FakeTimerScheduler implements CartPillTimerScheduler {
  readonly delays: number[] = [];
  private nextHandle = 1;
  private callbacks = new Map<number, () => void>();

  set(callback: () => void, delayMs: number): unknown {
    const handle = this.nextHandle++;
    this.delays.push(delayMs);
    this.callbacks.set(handle, callback);
    return handle;
  }

  clear(handle: unknown): void {
    this.callbacks.delete(handle as number);
  }

  runAll(): void {
    const callbacks = [...this.callbacks.values()];
    this.callbacks.clear();
    callbacks.forEach((callback) => callback());
  }
}

describe('cart pill host orchestration', () => {
  test('one press triggers exactly one haptic tap and one navigation', () => {
    let haptics = 0;
    let navigations = 0;
    performCartPillPress(() => haptics++, () => navigations++);
    expect(haptics).toBe(1);
    expect(navigations).toBe(1);
  });

  test('progress hold schedules exactly one collapse at six seconds', () => {
    const scheduler = new FakeTimerScheduler();
    let expiries = 0;
    startCartPillHoldTimer('progressExpanded', () => expiries++, scheduler);
    expect(scheduler.delays).toEqual([CART_PILL_MOTION.firstAddHoldMs]);
    scheduler.runAll();
    expect(expiries).toBe(1);
  });

  test('unlock hold uses the recovered three-second fallback', () => {
    const scheduler = new FakeTimerScheduler();
    startCartPillHoldTimer('unlockHolding', () => {}, scheduler);
    expect(scheduler.delays).toEqual([3000]);
    expect(cartPillHoldDuration('unlockHolding')).toBe(3000);
  });

  test('unlock celebration starts after the recovered 350ms delay', () => {
    expect(cartPillCelebrationDelay('unlockCelebrating')).toBe(350);
    expect(cartPillCelebrationDelay('compact')).toBeNull();
  });

  test('StrictMode cleanup leaves one live timer', () => {
    const scheduler = new FakeTimerScheduler();
    let expiries = 0;
    const cleanup = startCartPillHoldTimer('progressExpanded', () => expiries++, scheduler);
    cleanup();
    startCartPillHoldTimer('progressExpanded', () => expiries++, scheduler);
    scheduler.runAll();
    expect(expiries).toBe(1);
  });

  test('route-effect cleanup cancels an unlock hold before expiry', () => {
    const scheduler = new FakeTimerScheduler();
    let expiries = 0;
    const cleanup = startCartPillHoldTimer(
      'unlockHolding',
      () => expiries++,
      scheduler
    );
    cleanup();
    scheduler.runAll();
    expect(expiries).toBe(0);
  });

  test('entry, compact, celebration, exiting, and hidden never schedule holds', () => {
    const scheduler = new FakeTimerScheduler();
    startCartPillHoldTimer('firstEntering', () => {}, scheduler);
    startCartPillHoldTimer('compact', () => {}, scheduler);
    startCartPillHoldTimer('unlockCelebrating', () => {}, scheduler);
    startCartPillHoldTimer('exiting', () => {}, scheduler);
    startCartPillHoldTimer('hidden', () => {}, scheduler);
    expect(scheduler.delays).toEqual([]);
  });

  test('duration selection exposes only semantic hold states', () => {
    expect(cartPillHoldDuration('progressExpanded')).toBe(
      CART_PILL_MOTION.firstAddHoldMs
    );
    expect(cartPillHoldDuration('compact')).toBeNull();
  });
});
