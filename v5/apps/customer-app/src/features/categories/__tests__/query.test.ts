import { describe, expect, test } from 'bun:test';

import { categoriesQueryKey } from '../query';

describe('Categories query identity', () => {
  test('changes with the selected address and never collapses missing coordinates into a location', () => {
    expect(categoriesQueryKey({ lat: 12.9716, lng: 77.5946 })).not.toEqual(
      categoriesQueryKey({ lat: 12.9352, lng: 77.6245 })
    );
    expect(categoriesQueryKey(undefined)).toEqual([
      'page',
      'categories',
      null,
      null,
    ]);
  });
});
