import type { ZapnaApiClient } from '@zapna/api-client-ts';
import * as ExpoCrypto from 'expo-crypto';

export interface CustomerCODCheckoutScope {
  addressId: string;
  addressVersion: number;
  storeId: string;
  outletId: string;
  windowSlotId: string;
  windowSlotVersion: number;
  paymentMethod: 'cod';
}

export interface CustomerCheckoutAttempt {
  fingerprint: string;
  previewIdempotencyKey: string;
  admissionIdempotencyKey: string;
}

export interface CustomerOrderAdmission {
  orderId: string;
  orderNumber: string;
  status: 'confirmed';
  totalPaise: number;
  codDuePaise: number;
}

export interface SubmitCustomerCODOrderOptions {
  client?: ZapnaApiClient;
  signal?: AbortSignal;
  previewIdempotencyKey: string;
  admissionIdempotencyKey: string;
}

export class CustomerCheckoutError extends Error {
  constructor(readonly code: string) {
    super(code);
    this.name = 'CustomerCheckoutError';
  }
}

const checkoutAttemptRotationCodes = new Set([
  'checkout.preview_scope_mismatch',
  'order.quote_stale',
  'order.insufficient_stock',
  'order.window_unavailable',
  'order.cart_changed',
  'order.catalog_changed',
  'cart.version_conflict',
  'cart.catalog_changed',
  'cart.stock_changed',
  'request.invalid_json',
  'request.body_too_large',
  'request.validation_failed',
]);

/**
 * Reuse keys across ambiguous failures so a lost response cannot create a second order.
 * Rotate only after a domain/validation conflict proves the transaction admitted no order.
 */
export function shouldRotateCustomerCheckoutAttempt(error: unknown): boolean {
  return (
    error instanceof CustomerCheckoutError &&
    checkoutAttemptRotationCodes.has(error.code)
  );
}

export function checkoutAttemptFingerprint(scope: CustomerCODCheckoutScope): string {
  validateScope(scope);
  return [
    scope.addressId,
    scope.addressVersion,
    scope.storeId,
    scope.outletId,
    scope.windowSlotId,
    scope.windowSlotVersion,
    scope.paymentMethod,
  ].join(':');
}

export function createCustomerCheckoutAttempt(
  scope: CustomerCODCheckoutScope,
  randomUUID: () => string = secureRandomUUID,
): CustomerCheckoutAttempt {
  return {
    fingerprint: checkoutAttemptFingerprint(scope),
    previewIdempotencyKey: randomUUID(),
    admissionIdempotencyKey: randomUUID(),
  };
}

export async function submitCustomerCODOrder(
  scope: CustomerCODCheckoutScope,
  options: SubmitCustomerCODOrderOptions,
): Promise<CustomerOrderAdmission> {
  validateScope(scope);
  validateIdempotencyKey(options.previewIdempotencyKey);
  validateIdempotencyKey(options.admissionIdempotencyKey);
  const client = options.client ?? await resolveClient();

  const preview = await client.POST('/v1/customer/checkout/preview', {
    params: {
      header: {
        'X-Zapna-Store-ID': scope.storeId,
        'X-Zapna-Outlet-ID': scope.outletId,
        'Idempotency-Key': options.previewIdempotencyKey,
      },
    },
    body: {
      address_id: scope.addressId,
      address_version: scope.addressVersion,
      window_slot_id: scope.windowSlotId,
      window_slot_version: scope.windowSlotVersion,
      payment_method: 'cod',
    },
    signal: options.signal,
  });
  if (preview.error !== undefined || preview.data === undefined) {
    throw new CustomerCheckoutError(
      problemCode(preview.error, 'checkout.preview_unavailable'),
    );
  }
  const quote = preview.data.data;
  if (
    !nonEmpty(quote.quote_id) ||
    quote.address_id !== scope.addressId ||
    quote.address_version !== scope.addressVersion ||
    quote.window.slot_id !== scope.windowSlotId ||
    quote.window.version !== scope.windowSlotVersion ||
    quote.payment_method !== 'cod' ||
    !positiveInteger(quote.cart_version) ||
    !positiveInteger(quote.serviceability_version) ||
    !positiveInteger(quote.commercial_configuration_version) ||
    !nonNegativeInteger(quote.subtotal_paise) ||
    !nonNegativeInteger(quote.delivery_fee_paise) ||
    !nonNegativeInteger(quote.total_paise) ||
    quote.total_paise !== quote.subtotal_paise + quote.delivery_fee_paise ||
    !Number.isFinite(Date.parse(quote.expires_at))
  ) {
    throw new CustomerCheckoutError('checkout.preview_scope_mismatch');
  }

  const admission = await client.POST('/v1/customer/orders', {
    params: {
      header: {
        'Idempotency-Key': options.admissionIdempotencyKey,
      },
    },
    body: {
      quote_id: quote.quote_id,
    },
    signal: options.signal,
  });
  if (admission.error !== undefined || admission.data === undefined) {
    throw new CustomerCheckoutError(
      problemCode(admission.error, 'checkout.admission_unavailable'),
    );
  }
  const order = admission.data.data;
  if (
    !nonEmpty(order.order_id) ||
    !nonEmpty(order.order_number) ||
    order.status !== 'confirmed' ||
    !nonNegativeInteger(order.subtotal_paise) ||
    !nonNegativeInteger(order.delivery_fee_paise) ||
    !nonNegativeInteger(order.total_paise) ||
    !nonNegativeInteger(order.cod_due_paise) ||
    order.subtotal_paise !== quote.subtotal_paise ||
    order.delivery_fee_paise !== quote.delivery_fee_paise ||
    order.total_paise !== quote.total_paise ||
    order.cod_due_paise !== quote.total_paise
  ) {
    throw new CustomerCheckoutError('checkout.admission_projection_mismatch');
  }
  return {
    orderId: order.order_id,
    orderNumber: order.order_number,
    status: 'confirmed',
    totalPaise: order.total_paise,
    codDuePaise: order.cod_due_paise,
  };
}

async function resolveClient(): Promise<ZapnaApiClient> {
  const { getCustomerAppApiClient } = await import('../api-client');
  return getCustomerAppApiClient();
}

function validateScope(scope: CustomerCODCheckoutScope): void {
  if (
    !nonEmpty(scope.addressId) ||
    !positiveInteger(scope.addressVersion) ||
    !nonEmpty(scope.storeId) ||
    !nonEmpty(scope.outletId) ||
    !nonEmpty(scope.windowSlotId) ||
    !positiveInteger(scope.windowSlotVersion) ||
    scope.paymentMethod !== 'cod'
  ) {
    throw new CustomerCheckoutError('checkout.confirmed_scope_required');
  }
}

function validateIdempotencyKey(value: string): void {
  const length = value.trim().length;
  if (length < 8 || length > 128) {
    throw new CustomerCheckoutError('checkout.idempotency_key_invalid');
  }
}

function problemCode(error: unknown, fallback: string): string {
  if (
    typeof error === 'object' &&
    error !== null &&
    'code' in error &&
    typeof error.code === 'string'
  ) {
    return error.code;
  }
  return fallback;
}

function nonEmpty(value: string): boolean {
  return value.trim().length > 0;
}

function positiveInteger(value: number): boolean {
  return Number.isSafeInteger(value) && value > 0;
}

function nonNegativeInteger(value: number): boolean {
  return Number.isSafeInteger(value) && value >= 0;
}

function secureRandomUUID(): string {
  const bytes = ExpoCrypto.getRandomValues(new Uint8Array(16));
  bytes[6] = (bytes[6] & 0x0f) | 0x40;
  bytes[8] = (bytes[8] & 0x3f) | 0x80;
  const hex = Array.from(bytes, (value) => value.toString(16).padStart(2, '0'));
  return [
    hex.slice(0, 4).join(''),
    hex.slice(4, 6).join(''),
    hex.slice(6, 8).join(''),
    hex.slice(8, 10).join(''),
    hex.slice(10, 16).join(''),
  ].join('-');
}
