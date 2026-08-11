import type {
  AddressInput,
  AddressType,
} from '../../lib/addressBook';

export interface AddressDetailsDraft {
  type: AddressType;
  receiverName: string;
  receiverPhone: string;
  building: string;
  street: string;
  area: string;
  saveAs: string;
  instructions: string;
  landmarkPhotoUris: string[];
  lat: number;
  lng: number;
}

export type AddressDetailsField =
  | 'receiverName'
  | 'receiverPhone'
  | 'building'
  | 'area'
  | 'saveAs';

export type AddressDetailsErrors = Partial<
  Record<AddressDetailsField, string>
>;

export function normalizeIndianPhone(value: string): string {
  return value.replace(/\D/g, '').slice(-10);
}

export function validateAddressDetails(
  draft: AddressDetailsDraft
): AddressDetailsErrors {
  const errors: AddressDetailsErrors = {};

  if (draft.receiverName.trim().length < 2) {
    errors.receiverName = 'Enter the receiver’s name';
  }
  if (normalizeIndianPhone(draft.receiverPhone).length !== 10) {
    errors.receiverPhone = 'Enter a valid 10-digit mobile number';
  }
  if (!draft.building.trim()) {
    errors.building = 'Building / Floor is required';
  }
  if (!draft.area.trim()) {
    errors.area = 'Area / Locality is required';
  }
  if (!draft.saveAs.trim()) {
    errors.saveAs = 'Save address as is required';
  }

  return errors;
}

export function addressDetailsAreValid(
  draft: AddressDetailsDraft
): boolean {
  return Object.keys(validateAddressDetails(draft)).length === 0;
}

export function toAddressInput(
  draft: AddressDetailsDraft
): AddressInput {
  return {
    type: draft.type,
    receiverName: draft.receiverName.trim(),
    receiverPhone: normalizeIndianPhone(draft.receiverPhone),
    building: draft.building.trim(),
    ...(draft.street.trim()
      ? { street: draft.street.trim() }
      : {}),
    area: draft.area.trim(),
    saveAs: draft.saveAs.trim(),
    ...(draft.instructions.trim()
      ? { instructions: draft.instructions.trim() }
      : {}),
    ...(draft.landmarkPhotoUris.length
      ? { landmarkPhotoUris: [...draft.landmarkPhotoUris] }
      : {}),
    lat: draft.lat,
    lng: draft.lng,
  };
}
