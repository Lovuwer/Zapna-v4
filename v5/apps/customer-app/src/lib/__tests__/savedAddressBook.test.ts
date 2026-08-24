import { describe, expect, test } from 'bun:test';
import { filterSavedAddresses, savedAddressLabel } from '../savedAddressBook';
import type { AddressRecord } from '../../../server/address';

/** Synthetic throughout — §B.4.8 keeps captured records out of tests as well as fixtures. */
const home: AddressRecord = {
  id: 'opaque-a',
  actual_address: {
    category: 'HOME',
    formatted_address: 'Synthetic line one, synthetic locality',
    contact_name: 'Synthetic Contact',
    phone: '0000000000',
  },
};

const work: AddressRecord = {
  id: 'opaque-b',
  actual_address: { category: 'WORK', formatted_address: 'Synthetic line two', phone: '1111111111' },
};

const book = [work, home];

describe('savedAddressLabel', () => {
  test('reads the non-personal category and nothing else', () => {
    expect(savedAddressLabel(home)).toBe('HOME');
  });

  test('returns null rather than inventing copy for an absent label', () => {
    expect(savedAddressLabel({ id: 'opaque-c' })).toBeNull();
    expect(savedAddressLabel({ id: 'opaque-d', actual_address: { category: '   ' } })).toBeNull();
  });
});

describe('filterSavedAddresses', () => {
  test('an empty query restores the unmodified server order', () => {
    expect(filterSavedAddresses(book, '').map((r) => r.id)).toEqual(['opaque-b', 'opaque-a']);
    expect(filterSavedAddresses(book, '   ').map((r) => r.id)).toEqual(['opaque-b', 'opaque-a']);
  });

  test('preserves server order among matches instead of ranking them', () => {
    // Both records match; the result must stay in wire order, not sort by id or label.
    expect(filterSavedAddresses(book, 'synthetic line').map((r) => r.id)).toEqual([
      'opaque-b',
      'opaque-a',
    ]);
  });

  test('matches label and formatted address, case-insensitively', () => {
    expect(filterSavedAddresses(book, 'home').map((r) => r.id)).toEqual(['opaque-a']);
    expect(filterSavedAddresses(book, 'LOCALITY').map((r) => r.id)).toEqual(['opaque-a']);
  });

  test('never matches a field the row does not render', () => {
    // `contact_name` is fetched but never displayed (§B.3). Matching it would surface a record by
    // data the user cannot see, which is the search equivalent of leaking it.
    expect(filterSavedAddresses(book, 'Synthetic Contact')).toEqual([]);
    // `phone` joined it under F-095: every demo record carried the same placeholder number, so the
    // line distinguished nothing and the row dropped it. The filter follows the row, always.
    expect(filterSavedAddresses(book, '1111')).toEqual([]);
  });

  test('no matches is an empty array, never a fallback to the whole book', () => {
    expect(filterSavedAddresses(book, 'zzzz')).toEqual([]);
  });

  test('does not mutate the caller’s array', () => {
    const source = [...book];
    filterSavedAddresses(source, 'home');
    expect(source.map((r) => r.id)).toEqual(['opaque-b', 'opaque-a']);
  });
});
