export interface DeliverySlot {
  /** Opaque server-issued fulfilment-window slot id. */
  id: string;
  /** Optimistic-lock version paired with the server slot id for checkout. */
  version: number;
  /** Local calendar date, `YYYY-MM-DD`. */
  date: string;
  startsAt: string;
  endsAt: string;
  cutoffAt?: string;
  startHour: number;
  endHour: number;
  /** "Today" | "Tomorrow" | weekday name ("Fri"). */
  dayLabel: string;
  /** Collapsed window, e.g. "6 – 8 PM" or "8 – 10 AM". */
  timeLabel: string;
  /** "`${dayLabel}, ${timeLabel}`". */
  label: string;
}

export interface SlotGroup {
  /** Label from the first slot in the group. */
  dayLabel: string;
  /** Shared local calendar date, `YYYY-MM-DD`. */
  date: string;
  slots: DeliverySlot[];
}

export const SCHEDULE_DELIVERY_LABEL = 'Schedule delivery';

/**
 * The single delivery promise shown across shopping and checkout surfaces.
 * Slot labels are already finished display strings; never recompute their date or time here.
 */
export function deliveryPromiseLabel(
  slot: DeliverySlot | undefined,
  fallback?: string
): string {
  return slot?.label ?? fallback ?? SCHEDULE_DELIVERY_LABEL;
}

export function groupSlotsByDay(slots: DeliverySlot[]): SlotGroup[] {
  const groups: SlotGroup[] = [];
  for (const slot of slots) {
    const last = groups[groups.length - 1];
    if (last && last.date === slot.date) {
      last.slots.push(slot);
      continue;
    }
    groups.push({ dayLabel: slot.dayLabel, date: slot.date, slots: [slot] });
  }
  return groups;
}
