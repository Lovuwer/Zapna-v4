// src/lib/__tests__/deliverySlots.test.ts
import { describe, expect, test } from 'bun:test';
import {
  deliveryPromiseLabel,
  generateSlots,
  groupSlotsByDay,
} from '../deliverySlots';

describe('deliveryPromiseLabel', () => {
  test('asks for a schedule until a window is selected', () => {
    expect(deliveryPromiseLabel(undefined)).toBe('Schedule delivery');
  });

  test('uses the selected slot label verbatim', () => {
    const slot = generateSlots(new Date(2026, 6, 8, 9, 30), 3)[0];
    expect(deliveryPromiseLabel(slot)).toBe(slot.label);
  });
});

describe('generateSlots', () => {
  // 2026-07-08 is a Wednesday. Slots are 08–10,10–12,12–14,14–16,16–18,18–20,20–22.
  const morning = new Date(2026, 6, 8, 9, 30); // 9:30 AM local

  test('today only exposes future slots with ≥1h lead (from 9:30 → first is 12–2 PM)', () => {
    const slots = generateSlots(morning, 3);
    const today = slots.filter((s) => s.dayLabel === 'Today');
    expect(today[0].startHour).toBe(12);
    expect(today.map((s) => s.startHour)).toEqual([12, 14, 16, 18, 20]);
  });

  test('spans today + 3 following days', () => {
    const slots = generateSlots(morning, 3);
    const labels = new Set(slots.map((s) => s.dayLabel));
    expect(labels.has('Today')).toBe(true);
    expect(labels.has('Tomorrow')).toBe(true);
    // 5 today + 7 * 3 = 26
    expect(slots).toHaveLength(26);
  });

  test('formats a nice collapsed time label', () => {
    const slots = generateSlots(morning, 3);
    const noon = slots.find((s) => s.dayLabel === 'Today' && s.startHour === 12)!;
    expect(noon.timeLabel).toBe('12 – 2 PM');
    expect(noon.label).toBe('Today, 12 – 2 PM');
    expect(noon.id).toBe('2026-07-08-12');
    const morningSlot = slots.find((s) => s.dayLabel === 'Tomorrow' && s.startHour === 8)!;
    expect(morningSlot.timeLabel).toBe('8 – 10 AM');
  });

  test('a late evening now yields no slots today; next day becomes Tomorrow', () => {
    const late = new Date(2026, 6, 8, 21, 15);
    const slots = generateSlots(late, 3);
    expect(slots.filter((s) => s.dayLabel === 'Today')).toHaveLength(0);
    expect(slots[0].dayLabel).toBe('Tomorrow');
    expect(slots).toHaveLength(21); // 7 * 3
  });

  test('slots are all 2 hours and within store hours', () => {
    for (const s of generateSlots(morning, 3)) {
      expect(s.endHour - s.startHour).toBe(2);
      expect(s.startHour).toBeGreaterThanOrEqual(8);
      expect(s.endHour).toBeLessThanOrEqual(22);
    }
  });
});

describe('groupSlotsByDay', () => {
  const slots = generateSlots(new Date(2026, 6, 9, 9, 0), 3);
  const groups = groupSlotsByDay(slots);

  test('produces multiple day groups', () => {
    expect(groups.length).toBeGreaterThan(1);
  });

  test('groups slots by date with matching day labels', () => {
    for (const group of groups) {
      expect(group.slots.length).toBeGreaterThan(0);
      expect(group.date).toBe(group.slots[0].date);
      expect(group.dayLabel).toBe(group.slots[0].dayLabel);
      for (const slot of group.slots) {
        expect(slot.date).toBe(group.date);
      }
    }
  });

  test('preserves flat slot order', () => {
    expect(groups.flatMap((group) => group.slots)).toEqual(slots);
  });
});
