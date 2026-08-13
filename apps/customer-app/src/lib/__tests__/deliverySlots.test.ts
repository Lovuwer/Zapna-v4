import { describe, expect, test } from 'bun:test';

import {
  deliveryPromiseLabel,
  groupSlotsByDay,
  type DeliverySlot,
} from '../deliverySlots';

const slots: DeliverySlot[] = [
  {
    id: '10000000-0000-4000-8000-000000000001',
    version: 1,
    date: '2026-07-08',
    startsAt: '2026-07-08T12:00:00+05:30',
    endsAt: '2026-07-08T14:00:00+05:30',
    cutoffAt: '2026-07-08T11:00:00+05:30',
    startHour: 12,
    endHour: 14,
    dayLabel: 'Today',
    timeLabel: '12 – 2 PM',
    label: 'Today, 12 – 2 PM',
  },
  {
    id: '10000000-0000-4000-8000-000000000002',
    version: 2,
    date: '2026-07-09',
    startsAt: '2026-07-09T08:00:00+05:30',
    endsAt: '2026-07-09T10:00:00+05:30',
    cutoffAt: '2026-07-09T07:00:00+05:30',
    startHour: 8,
    endHour: 10,
    dayLabel: 'Tomorrow',
    timeLabel: '8 – 10 AM',
    label: 'Tomorrow, 8 – 10 AM',
  },
];

describe('deliveryPromiseLabel', () => {
  test('asks for a schedule until a window is selected', () => {
    expect(deliveryPromiseLabel(undefined)).toBe('Schedule delivery');
  });

  test('uses the selected server slot label verbatim', () => {
    expect(deliveryPromiseLabel(slots[0])).toBe(slots[0].label);
  });
});

describe('groupSlotsByDay', () => {
  const groups = groupSlotsByDay(slots);

  test('groups server slots by local service date', () => {
    expect(groups).toHaveLength(2);
    for (const group of groups) {
      expect(group.slots.length).toBeGreaterThan(0);
      expect(group.date).toBe(group.slots[0].date);
      expect(group.dayLabel).toBe(group.slots[0].dayLabel);
    }
  });

  test('preserves server slot identity, version, and flat order', () => {
    expect(groups.flatMap((group) => group.slots)).toEqual(slots);
    expect(groups[1].slots[0]).toMatchObject({
      id: '10000000-0000-4000-8000-000000000002',
      version: 2,
    });
  });
});
