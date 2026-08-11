import { describe, expect, test } from 'bun:test';
import {
  STAGE_DURATIONS_MS,
  stageIndexAt,
  stageProgressAt,
  TRACKING_STEPS,
} from '../orderTracking';

describe('stageIndexAt', () => {
  test('starts at Ordered, including negative clock skew', () => {
    expect(stageIndexAt(0)).toBe(0);
    expect(stageIndexAt(-5_000)).toBe(0);
  });

  test('advances exactly on stage boundaries', () => {
    const [a, b, c] = STAGE_DURATIONS_MS;
    expect(stageIndexAt(a - 1)).toBe(0);
    expect(stageIndexAt(a)).toBe(1);
    expect(stageIndexAt(a + b - 1)).toBe(1);
    expect(stageIndexAt(a + b)).toBe(2);
    expect(stageIndexAt(a + b + c - 1)).toBe(2);
    expect(stageIndexAt(a + b + c)).toBe(3);
  });

  test('pins to Delivered forever after', () => {
    expect(stageIndexAt(Number.MAX_SAFE_INTEGER)).toBe(3);
  });
});

describe('stageProgressAt', () => {
  test('is 0 at placement and clamps negative elapsed', () => {
    expect(stageProgressAt(0)).toBe(0);
    expect(stageProgressAt(-1_000)).toBe(0);
  });

  test('reports fraction within the current stage', () => {
    expect(stageProgressAt(STAGE_DURATIONS_MS[0] / 2)).toBeCloseTo(0.5);
    expect(stageProgressAt(STAGE_DURATIONS_MS[0])).toBeCloseTo(1);
  });

  test('pins to the final stage once delivered', () => {
    const total = STAGE_DURATIONS_MS.reduce((s, d) => s + d, 0);
    expect(stageProgressAt(total)).toBe(3);
    expect(stageProgressAt(total * 10)).toBe(3);
  });

  test('never regresses as time advances', () => {
    let prev = -Infinity;
    for (let t = 0; t <= 70_000; t += 500) {
      const p = stageProgressAt(t);
      expect(p).toBeGreaterThanOrEqual(prev);
      prev = p;
    }
  });

  test('whole part always agrees with stageIndexAt while in transit', () => {
    for (let t = 0; t < 55_000; t += 250) {
      expect(Math.min(Math.floor(stageProgressAt(t)), 3)).toBe(stageIndexAt(t));
    }
  });
});

describe('TRACKING_STEPS', () => {
  test('matches the four-step journey', () => {
    expect(TRACKING_STEPS.map((s) => s.label)).toEqual([
      'Ordered',
      'Packing',
      'Out for Delivery',
      'Delivered',
    ]);
  });
});
