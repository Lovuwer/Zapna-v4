import { describe, expect, test } from 'bun:test';
import type { ZapnaApiClient } from '@zapna/api-client-ts';

import {
  autocompleteCustomerLocations,
  confirmCustomerAddress,
  customerLocationSafeFailureCode,
  getCustomerLocationPlaceDetails,
  reverseGeocodeCustomerLocation,
} from '../customer-location';

function clientReturning(data: unknown, calls: unknown[]): ZapnaApiClient {
  return {
    POST: async (path: string, request: unknown) => {
      calls.push({ path, request });
      return { data };
    },
  } as unknown as ZapnaApiClient;
}

describe('customer Google location transport', () => {
  test('keeps the Google autocomplete session token bound to every suggestion', async () => {
    const calls: unknown[] = [];
    const suggestions = await autocompleteCustomerLocations(
      'Kanjikuzhy',
      '00000000-0000-4000-8000-000000000001',
      {
        client: clientReturning(
          {
            data: {
              suggestions: [
                {
                  place_id: 'place-1',
                  primary_text: 'Kanjikuzhy Junction',
                  secondary_text: 'Kottayam, Kerala',
                  full_text: 'Kanjikuzhy Junction, Kottayam, Kerala',
                },
              ],
            },
          },
          calls,
        ),
        idempotencyKey: '00000000-0000-4000-8000-000000000002',
      },
    );

    expect(suggestions[0]).toEqual({
      placeId: 'place-1',
      sessionToken: '00000000-0000-4000-8000-000000000001',
      primaryText: 'Kanjikuzhy Junction',
      secondaryText: 'Kottayam, Kerala',
      fullText: 'Kanjikuzhy Junction, Kottayam, Kerala',
    });
    expect(calls[0]).toMatchObject({
      path: '/v1/customer/locations/autocomplete',
      request: {
        body: {
          query: 'Kanjikuzhy',
          session_token: '00000000-0000-4000-8000-000000000001',
        },
      },
    });
  });

  test('converts exact E7 place details and reverse-geocode coordinates', async () => {
    const calls: unknown[] = [];
    const client = clientReturning(
      {
        data: {
          provider_place_id: 'place-1',
          address_line_1: 'Kanjikuzhy Junction',
          city: 'Kottayam',
          state: 'Kerala',
          postal_code: '686004',
          formatted_address: 'Kanjikuzhy Junction, Kottayam, Kerala 686004',
          latitude_e7: 95916000,
          longitude_e7: 765222000,
        },
      },
      calls,
    );

    const details = await getCustomerLocationPlaceDetails(
      'place-1',
      '00000000-0000-4000-8000-000000000001',
      {
        client,
        idempotencyKey: '00000000-0000-4000-8000-000000000002',
      },
    );
    const reverse = await reverseGeocodeCustomerLocation(9.5916, 76.5222, {
      client,
      idempotencyKey: '00000000-0000-4000-8000-000000000003',
    });

    expect(details.latitude).toBe(9.5916);
    expect(details.longitude).toBe(76.5222);
    expect(reverse).toEqual(details);
    expect(calls[1]).toMatchObject({
      path: '/v1/customer/locations/reverse-geocode',
      request: {
        body: {
          latitude_e7: 95916000,
          longitude_e7: 765222000,
        },
      },
    });
  });

  test('confirms an address through the serviceability authority', async () => {
    const calls: unknown[] = [];
    const confirmed = await confirmCustomerAddress(
      {
        label: 'Home',
        addressLine1: '12 Market Road',
        city: 'Kottayam',
        state: 'Kerala',
        postalCode: '686001',
        latitude: 9.5916,
        longitude: 76.5222,
      },
      {
        client: clientReturning(
          {
            data: {
              address_id: '00000000-0000-4000-8000-000000000010',
              address_version: 1,
              decision_id: '00000000-0000-4000-8000-000000000011',
              serviceability_version: 2,
              store_id: '00000000-0000-4000-8000-000000000012',
              outlet_id: '00000000-0000-4000-8000-000000000013',
              distance_meters: 312,
              serviceable: true,
              reason: 'within_radius',
            },
          },
          calls,
        ),
        idempotencyKey: '00000000-0000-4000-8000-000000000014',
      },
    );

    expect(confirmed.serviceable).toBe(true);
    expect(confirmed.outletId).toBe(
      '00000000-0000-4000-8000-000000000013',
    );
    expect(calls[0]).toMatchObject({
      path: '/v1/customer/addresses/confirm',
      request: {
        body: {
          latitude_e7: 95916000,
          longitude_e7: 765222000,
        },
      },
    });
  });

  test('collapses transport exceptions to a fixed non-PII diagnostic', async () => {
    const client = {
      POST: async () => {
        throw new Error('private transport detail');
      },
    } as unknown as ZapnaApiClient;

    try {
      await confirmCustomerAddress(
        {
          label: 'Home',
          addressLine1: '12 Market Road',
          city: 'Kottayam',
          state: 'Kerala',
          postalCode: '686001',
          latitude: 9.5916,
          longitude: 76.5222,
        },
        {
          client,
          idempotencyKey: '00000000-0000-4000-8000-000000000014',
        },
      );
      throw new Error('expected request to fail');
    } catch (error) {
      expect(customerLocationSafeFailureCode(error)).toBe(
        'customer_location_transport_failed',
      );
      expect(String(error)).not.toContain('private transport detail');
    }
  });
});
