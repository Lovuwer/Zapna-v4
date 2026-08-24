import { describe, expect, test } from 'bun:test';

import {
  consumePendingPlaceSelection,
  setPendingPlaceSelection,
  toPlaceSearchResult,
} from '../placeSearch';

describe('address place search', () => {
  test('preserves the server-issued place and session identifiers', () => {
    expect(
      toPlaceSearchResult({
        placeId: 'google-place-1',
        sessionToken: '00000000-0000-4000-8000-000000000001',
        primaryText: 'Kanjikuzhy Junction',
        secondaryText: 'Kottayam, Kerala',
        fullText: 'Kanjikuzhy Junction, Kottayam, Kerala',
      }),
    ).toEqual({
      id: 'google-place-1',
      placeId: 'google-place-1',
      sessionToken: '00000000-0000-4000-8000-000000000001',
      name: 'Kanjikuzhy Junction',
      sub: 'Kottayam, Kerala',
      fullText: 'Kanjikuzhy Junction, Kottayam, Kerala',
    });
  });

  test('hands a resolved Google place back to the map exactly once', () => {
    const place = {
      providerPlaceId: 'google-place-1',
      addressLine1: 'Kanjikuzhy Junction',
      city: 'Kottayam',
      state: 'Kerala',
      postalCode: '686004',
      formattedAddress: 'Kanjikuzhy Junction, Kottayam, Kerala 686004',
      latitude: 9.5916,
      longitude: 76.5222,
    };
    setPendingPlaceSelection(place);
    expect(consumePendingPlaceSelection()).toEqual(place);
    expect(consumePendingPlaceSelection()).toBeNull();
  });
});
