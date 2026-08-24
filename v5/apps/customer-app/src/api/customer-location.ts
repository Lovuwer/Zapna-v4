import type { ZapnaApiClient } from '@zapna/api-client-ts';
import * as ExpoCrypto from 'expo-crypto';

export interface CustomerLocationSuggestion {
  placeId: string;
  sessionToken: string;
  primaryText: string;
  secondaryText: string;
  fullText: string;
}

export interface CustomerResolvedLocation {
  providerPlaceId: string;
  addressLine1: string;
  addressLine2?: string;
  city: string;
  state: string;
  postalCode: string;
  formattedAddress: string;
  latitude: number;
  longitude: number;
}

export interface ConfirmedCustomerAddress {
  addressId: string;
  addressVersion: number;
  decisionId: string;
  serviceabilityVersion: number;
  storeId: string;
  outletId: string;
  distanceMeters: number;
  serviceable: boolean;
  reason: 'within_radius' | 'outside_radius';
}

export interface CustomerLocationRequestOptions {
  client?: ZapnaApiClient;
  signal?: AbortSignal;
  idempotencyKey?: string;
}

export class CustomerLocationApiError extends Error {
  constructor(
    readonly code: string,
    readonly retryable: boolean,
  ) {
    super(code);
    this.name = 'CustomerLocationApiError';
  }
}

export type CustomerLocationSafeFailureCode =
  | 'customer_location_client_unavailable'
  | 'customer_location_random_unavailable'
  | 'customer_location_transport_failed'
  | 'customer_location_api_rejected'
  | 'customer_location_unknown';

type ErrorEnvelope = {
  code?: unknown;
  retryable?: unknown;
};

function secureRandomUUID(): string {
  let bytes: Uint8Array;
  try {
    bytes = ExpoCrypto.getRandomValues(new Uint8Array(16));
  } catch {
    throw new CustomerLocationApiError(
      'customer_location_random_unavailable',
      false,
    );
  }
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

async function resolveClient(
  supplied?: ZapnaApiClient,
): Promise<ZapnaApiClient> {
  if (supplied) return supplied;
  try {
    const { getCustomerAppApiClient } = await import('../api-client');
    return getCustomerAppApiClient();
  } catch {
    throw new CustomerLocationApiError(
      'customer_location_client_unavailable',
      true,
    );
  }
}

function locationError(error: unknown): CustomerLocationApiError {
  const envelope = error as ErrorEnvelope | undefined;
  return new CustomerLocationApiError(
    typeof envelope?.code === 'string'
      ? envelope.code
      : 'customer_location_unavailable',
    envelope?.retryable === true,
  );
}

export function customerLocationSafeFailureCode(
  error: unknown,
): CustomerLocationSafeFailureCode {
  if (!(error instanceof CustomerLocationApiError)) {
    return 'customer_location_unknown';
  }
  switch (error.code) {
    case 'customer_location_client_unavailable':
    case 'customer_location_random_unavailable':
    case 'customer_location_transport_failed':
      return error.code;
    default:
      return 'customer_location_api_rejected';
  }
}

async function locationPost<T>(
  operation: () => Promise<T>,
): Promise<T> {
  try {
    return await operation();
  } catch (error) {
    if (error instanceof CustomerLocationApiError) throw error;
    throw new CustomerLocationApiError(
      'customer_location_transport_failed',
      true,
    );
  }
}

export function createLocationSearchSession(): string {
  return secureRandomUUID();
}

export async function autocompleteCustomerLocations(
  query: string,
  sessionToken: string,
  options: CustomerLocationRequestOptions = {},
): Promise<CustomerLocationSuggestion[]> {
  const client = await resolveClient(options.client);
  const { data, error } = await locationPost(() =>
    client.POST(
      '/v1/customer/locations/autocomplete',
      {
        params: {
          header: {
            'Idempotency-Key': options.idempotencyKey ?? secureRandomUUID(),
          },
        },
        body: {
          query: query.trim(),
          session_token: sessionToken,
        },
        signal: options.signal,
      },
    ),
  );
  if (error || !data) throw locationError(error);
  return data.data.suggestions.map((suggestion) => ({
    placeId: suggestion.place_id,
    sessionToken,
    primaryText: suggestion.primary_text,
    secondaryText: suggestion.secondary_text,
    fullText: suggestion.full_text,
  }));
}

export async function getCustomerLocationPlaceDetails(
  placeId: string,
  sessionToken: string,
  options: CustomerLocationRequestOptions = {},
): Promise<CustomerResolvedLocation> {
  const client = await resolveClient(options.client);
  const { data, error } = await locationPost(() =>
    client.POST(
      '/v1/customer/locations/place-details',
      {
        params: {
          header: {
            'Idempotency-Key': options.idempotencyKey ?? secureRandomUUID(),
          },
        },
        body: {
          place_id: placeId,
          session_token: sessionToken,
        },
        signal: options.signal,
      },
    ),
  );
  if (error || !data) throw locationError(error);
  return resolvedLocation(data.data);
}

export async function reverseGeocodeCustomerLocation(
  latitude: number,
  longitude: number,
  options: CustomerLocationRequestOptions = {},
): Promise<CustomerResolvedLocation> {
  const client = await resolveClient(options.client);
  const { data, error } = await locationPost(() =>
    client.POST(
      '/v1/customer/locations/reverse-geocode',
      {
        params: {
          header: {
            'Idempotency-Key': options.idempotencyKey ?? secureRandomUUID(),
          },
        },
        body: {
          latitude_e7: Math.round(latitude * 10_000_000),
          longitude_e7: Math.round(longitude * 10_000_000),
        },
        signal: options.signal,
      },
    ),
  );
  if (error || !data) throw locationError(error);
  return resolvedLocation(data.data);
}

export async function confirmCustomerAddress(
  input: {
    label: string;
    addressLine1: string;
    addressLine2?: string;
    city: string;
    state: string;
    postalCode: string;
    latitude: number;
    longitude: number;
  },
  options: CustomerLocationRequestOptions = {},
): Promise<ConfirmedCustomerAddress> {
  const client = await resolveClient(options.client);
  const { data, error } = await locationPost(() =>
    client.POST('/v1/customer/addresses/confirm', {
      params: {
        header: {
          'Idempotency-Key': options.idempotencyKey ?? secureRandomUUID(),
        },
      },
      body: {
        label: input.label,
        address_line_1: input.addressLine1,
        ...(input.addressLine2 ? { address_line_2: input.addressLine2 } : {}),
        city: input.city,
        state: input.state,
        postal_code: input.postalCode,
        latitude_e7: Math.round(input.latitude * 10_000_000),
        longitude_e7: Math.round(input.longitude * 10_000_000),
      },
      signal: options.signal,
    }),
  );
  if (error || !data) throw locationError(error);
  return {
    addressId: data.data.address_id,
    addressVersion: data.data.address_version,
    decisionId: data.data.decision_id,
    serviceabilityVersion: data.data.serviceability_version,
    storeId: data.data.store_id,
    outletId: data.data.outlet_id,
    distanceMeters: data.data.distance_meters,
    serviceable: data.data.serviceable,
    reason: data.data.reason,
  };
}

function resolvedLocation(input: {
  provider_place_id: string;
  address_line_1: string;
  address_line_2?: string;
  city: string;
  state: string;
  postal_code: string;
  formatted_address: string;
  latitude_e7: number;
  longitude_e7: number;
}): CustomerResolvedLocation {
  return {
    providerPlaceId: input.provider_place_id,
    addressLine1: input.address_line_1,
    ...(input.address_line_2 ? { addressLine2: input.address_line_2 } : {}),
    city: input.city,
    state: input.state,
    postalCode: input.postal_code,
    formattedAddress: input.formatted_address,
    latitude: input.latitude_e7 / 10_000_000,
    longitude: input.longitude_e7 / 10_000_000,
  };
}
