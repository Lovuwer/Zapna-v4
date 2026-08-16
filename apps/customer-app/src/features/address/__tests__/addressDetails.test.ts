import { describe, expect, it } from 'bun:test';

import {
  addressDetailsAreValid,
  normalizeIndianPhone,
  toAddressInput,
  validateAddressDetails,
  type AddressDetailsDraft,
} from '../addressDetails';

const validDraft: AddressDetailsDraft = {
  type: 'house',
  receiverName: 'Test Customer',
  receiverPhone: '+91 90000 00000',
  building: 'Flat 4B',
  street: 'Market Road',
  area: 'Kottayam, Kerala',
  saveAs: 'Home',
  instructions: 'Call at the gate',
  landmarkPhotoUris: [],
  lat: 9.59,
  lng: 76.52,
};

describe('address details form', () => {
  it('normalizes Indian phone input to ten digits', () => {
    expect(normalizeIndianPhone('+91 90000-00000')).toBe('9000000000');
  });

  it('reports every required field without hiding later errors', () => {
    const errors = validateAddressDetails({
      ...validDraft,
      receiverName: '',
      receiverPhone: '123',
      building: '',
      area: '',
      saveAs: '',
    });

    expect(Object.keys(errors).sort()).toEqual([
      'area',
      'building',
      'receiverName',
      'receiverPhone',
      'saveAs',
    ]);
    expect(addressDetailsAreValid({ ...validDraft, building: '' })).toBe(
      false
    );
  });

  it('trims optional fields and emits the persisted address shape', () => {
    expect(
      toAddressInput({
        ...validDraft,
        receiverName: ' Test Customer ',
        building: ' Flat 4B ',
        street: ' ',
        instructions: ' ',
      })
    ).toEqual({
      type: 'house',
      receiverName: 'Test Customer',
      receiverPhone: '9000000000',
      building: 'Flat 4B',
      area: 'Kottayam, Kerala',
      saveAs: 'Home',
      lat: 9.59,
      lng: 76.52,
    });
  });

  it('persists app-owned landmark photo copies with the address', () => {
    expect(
      toAddressInput({
        ...validDraft,
        landmarkPhotoUris: [
          'file:///documents/landmark-photos/door.jpg',
          'file:///documents/landmark-photos/gate.jpg',
        ],
      }).landmarkPhotoUris
    ).toEqual([
      'file:///documents/landmark-photos/door.jpg',
      'file:///documents/landmark-photos/gate.jpg',
    ]);
  });
});
