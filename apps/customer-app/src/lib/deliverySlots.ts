// src/lib/deliverySlots.ts
import { STORE } from '../api/store';

export interface DeliverySlot {
  /** Stable id: `${date}-${startHour}`. */
  id: string;
  /** Local calendar date, `YYYY-MM-DD`. */
  date: string;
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

const SLOT_HOURS = 2;
const LEAD_HOURS = 1; // earliest bookable start after `now`
const WEEKDAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'] as const;

const pad = (n: number): string => String(n).padStart(2, '0');
const isoDate = (d: Date): string => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;

function meridiem(hour: number): 'AM' | 'PM' {
  return hour < 12 ? 'AM' : 'PM';
}
function hour12(hour: number): number {
  const h = hour % 12;
  return h === 0 ? 12 : h;
}
/** Collapse same-meridiem windows: "6 – 8 PM"; else "10 AM – 12 PM". */
function formatWindow(startHour: number, endHour: number): string {
  const sM = meridiem(startHour);
  const eM = meridiem(endHour === 24 ? 23 : endHour);
  const endM = endHour === 24 ? 'AM' : eM;
  if (sM === endM) return `${hour12(startHour)} – ${hour12(endHour)} ${endM}`;
  return `${hour12(startHour)} ${sM} – ${hour12(endHour)} ${endM}`;
}

function dayLabelFor(offset: number, date: Date): string {
  if (offset === 0) return 'Today';
  if (offset === 1) return 'Tomorrow';
  return WEEKDAYS[date.getDay()];
}

/**
 * All bookable 2-hour delivery windows from `now` across today + the next `days`
 * days (default 3 → ~3-day horizon). Windows run on even hours within store hours
 * [openHour, closeHour]. Today only includes windows starting ≥ LEAD_HOURS after now.
 * Pure/deterministic given `now`.
 */
export function generateSlots(now: Date, days = 3): DeliverySlot[] {
  const starts: number[] = [];
  for (let h = STORE.openHour; h + SLOT_HOURS <= STORE.closeHour; h += SLOT_HOURS) {
    starts.push(h);
  }
  const nowFractional = now.getHours() + now.getMinutes() / 60;
  const earliestToday = nowFractional + LEAD_HOURS;

  const out: DeliverySlot[] = [];
  for (let offset = 0; offset <= days; offset++) {
    const date = new Date(now.getFullYear(), now.getMonth(), now.getDate() + offset);
    const dayLabel = dayLabelFor(offset, date);
    for (const startHour of starts) {
      if (offset === 0 && startHour < earliestToday) continue;
      const endHour = startHour + SLOT_HOURS;
      const timeLabel = formatWindow(startHour, endHour);
      out.push({
        id: `${isoDate(date)}-${startHour}`,
        date: isoDate(date),
        startHour,
        endHour,
        dayLabel,
        timeLabel,
        label: `${dayLabel}, ${timeLabel}`,
      });
    }
  }
  return out;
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
