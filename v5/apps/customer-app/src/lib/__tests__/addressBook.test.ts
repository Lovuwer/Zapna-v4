// src/lib/__tests__/addressBook.test.ts
import { describe, expect, test } from 'bun:test';
import {
  addAddress,
  addressLine,
  updateAddress,
  removeAddress,
  type AddressInput,
} from '../addressBook';

const input = (over: Partial<AddressInput> = {}): AddressInput => ({
  type: 'house',
  receiverName: 'Test',
  receiverPhone: '9000000000',
  building: '12A',
  area: 'Chungam',
  saveAs: 'Home',
  lat: 9.6,
  lng: 76.52,
  ...over,
});

describe('addressBook reducers', () => {
  test('addAddress assigns the id and appends', () => {
    const { list, added } = addAddress([], 1, input());
    expect(added.id).toBe('addr-1');
    expect(list).toHaveLength(1);
    expect(list[0]).toEqual(added);
  });
  test('updateAddress patches by id without touching others', () => {
    const { list } = addAddress([], 1, input({ saveAs: 'Home' }));
    const next = updateAddress(list, 'addr-1', { saveAs: 'Work', type: 'office' });
    expect(next[0].saveAs).toBe('Work');
    expect(next[0].type).toBe('office');
    expect(next[0].id).toBe('addr-1');
  });
  test('updateAddress on an unknown id is a no-op', () => {
    const { list } = addAddress([], 1, input());
    expect(updateAddress(list, 'nope', { saveAs: 'X' })).toEqual(list);
  });
  test('removeAddress drops by id', () => {
    const a = addAddress([], 1, input());
    const b = addAddress(a.list, 2, input({ saveAs: 'Work' }));
    const next = removeAddress(b.list, 'addr-1');
    expect(next.map((x) => x.id)).toEqual(['addr-2']);
  });

  test('addressLine joins the present parts and skips the absent street', () => {
    const { added } = addAddress([], 1, input({ street: 'Junction Road' }));
    expect(addressLine(added)).toBe('12A, Junction Road, Chungam');

    const { added: noStreet } = addAddress([], 2, input());
    expect(addressLine(noStreet)).toBe('12A, Chungam');
  });
});
