import type { ZapnaApiClient, components } from '@zapna/api-client-ts';

import type { DeliverySlot } from '../lib/deliverySlots';

export interface ConfirmedAddressWindowScope {
  addressId: string;
  addressVersion: number;
  storeId: string;
  outletId: string;
}

export interface CustomerFulfilmentWindowOptions {
  client?: ZapnaApiClient;
  signal?: AbortSignal;
  now?: Date;
}

export class CustomerFulfilmentWindowError extends Error {
  constructor(readonly code: string) {
    super(code);
    this.name = 'CustomerFulfilmentWindowError';
  }
}

export async function listCustomerFulfilmentWindows(
  scope: ConfirmedAddressWindowScope,
  options: CustomerFulfilmentWindowOptions = {},
): Promise<DeliverySlot[]> {
  if (
    !scope.addressId.trim() ||
    !Number.isSafeInteger(scope.addressVersion) ||
    scope.addressVersion < 1 ||
    !scope.storeId.trim() ||
    !scope.outletId.trim()
  ) {
    throw new CustomerFulfilmentWindowError(
      'fulfilment_window.confirmed_address_required',
    );
  }
  const client = options.client ?? await resolveClient();
  const { data, error } = await client.GET(
    '/v1/customer/fulfilment-windows',
    {
      params: {
        header: {
          'X-Zapna-Store-ID': scope.storeId,
          'X-Zapna-Outlet-ID': scope.outletId,
        },
        query: {
          address_id: scope.addressId,
          address_version: scope.addressVersion,
        },
      },
      signal: options.signal,
    },
  );
  if (error || !data) {
    throw new CustomerFulfilmentWindowError(
      typeof error?.code === 'string'
        ? error.code
        : 'fulfilment_window.unavailable',
    );
  }
  if (
    data.data.address_id !== scope.addressId ||
    data.data.address_version !== scope.addressVersion
  ) {
    throw new CustomerFulfilmentWindowError(
      'fulfilment_window.address_mismatch',
    );
  }
  const now = options.now ?? new Date();
  return data.data.windows.map((window) => adaptWindow(window, now));
}

async function resolveClient(): Promise<ZapnaApiClient> {
  const { getCustomerAppApiClient } = await import('../api-client');
  return getCustomerAppApiClient();
}

function adaptWindow(
  window: components['schemas']['CustomerFulfilmentWindowResponse'],
  now: Date,
): DeliverySlot {
  const start = indiaTime(window.starts_at);
  const end = indiaTime(window.ends_at);
  const timeLabel = formatWindow(start.hour, start.minute, end.hour, end.minute);
  const dayLabel = serviceDayLabel(window.local_service_date, now);
  return {
    id: window.slot_id,
    version: window.version,
    date: window.local_service_date,
    startsAt: window.starts_at,
    endsAt: window.ends_at,
    cutoffAt: window.cutoff_at,
    startHour: start.hour,
    endHour: end.hour,
    dayLabel,
    timeLabel,
    label: `${dayLabel}, ${timeLabel}`,
  };
}

function serviceDayLabel(date: string, now: Date): string {
  const today = indiaDate(now);
  const difference = calendarDay(date) - calendarDay(today);
  if (difference === 0) return 'Today';
  if (difference === 1) return 'Tomorrow';
  return new Intl.DateTimeFormat('en-IN', {
    weekday: 'short',
    timeZone: 'UTC',
  }).format(new Date(`${date}T00:00:00Z`));
}

function indiaDate(value: Date): string {
  const parts = new Intl.DateTimeFormat('en-CA', {
    timeZone: 'Asia/Kolkata',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).formatToParts(value);
  const values = Object.fromEntries(parts.map((part) => [part.type, part.value]));
  return `${values.year}-${values.month}-${values.day}`;
}

function calendarDay(value: string): number {
  const [year, month, day] = value.split('-').map(Number);
  return Date.UTC(year, month - 1, day) / 86_400_000;
}

function indiaTime(value: string): { hour: number; minute: number } {
  const parts = new Intl.DateTimeFormat('en-IN', {
    timeZone: 'Asia/Kolkata',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  }).formatToParts(new Date(value));
  const values = Object.fromEntries(parts.map((part) => [part.type, part.value]));
  return { hour: Number(values.hour), minute: Number(values.minute) };
}

function formatWindow(
  startHour: number,
  startMinute: number,
  endHour: number,
  endMinute: number,
): string {
  const start = clockLabel(startHour, startMinute);
  const end = clockLabel(endHour, endMinute);
  if (start.meridiem === end.meridiem) {
    return `${start.value} – ${end.value} ${end.meridiem}`;
  }
  return `${start.value} ${start.meridiem} – ${end.value} ${end.meridiem}`;
}

function clockLabel(
  hour: number,
  minute: number,
): { value: string; meridiem: 'AM' | 'PM' } {
  const meridiem = hour < 12 ? 'AM' : 'PM';
  const hour12 = hour % 12 || 12;
  return {
    value: minute === 0
      ? String(hour12)
      : `${hour12}:${String(minute).padStart(2, '0')}`,
    meridiem,
  };
}
