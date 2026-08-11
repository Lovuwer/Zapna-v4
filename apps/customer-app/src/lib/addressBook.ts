// src/lib/addressBook.ts
export type AddressType = 'house' | 'office' | 'other';

export interface Address {
  id: string;
  type: AddressType;
  receiverName: string;
  receiverPhone: string;
  /** House / Flat / Floor (required in the form). */
  building: string;
  street?: string;
  /** Area / Locality (prefilled from the pin). */
  area: string;
  /** User-facing label, e.g. "Home". */
  saveAs: string;
  instructions?: string;
  /** App-owned copies of landmark photos selected from the native camera boundary. */
  landmarkPhotoUris?: string[];
  lat: number;
  lng: number;
  providerPlaceId?: string;
  serverAddressId?: string;
  addressVersion?: number;
  serviceabilityDecisionId?: string;
  serviceabilityVersion?: number;
  storeId?: string;
  outletId?: string;
  serviceable?: boolean;
}

export type AddressInput = Omit<Address, 'id'>;

export function addAddress(
  list: Address[],
  nextId: number,
  input: AddressInput
): { list: Address[]; added: Address } {
  // `id` is written LAST on purpose: a caller spreading an existing Address into the
  // input (`{ ...addr, saveAs: 'New' }` — TypeScript's excess-property check does not
  // catch it through a spread) would otherwise smuggle the old id in and overwrite the
  // generated one, silently producing two rows the book cannot tell apart.
  const added: Address = { ...input, id: `addr-${nextId}` };
  return { list: [...list, added], added };
}

export function updateAddress(
  list: Address[],
  id: string,
  patch: Partial<AddressInput>
): Address[] {
  return list.map((a) => (a.id === id ? { ...a, ...patch } : a));
}

export function removeAddress(list: Address[], id: string): Address[] {
  return list.filter((a) => a.id !== id);
}

/**
 * The one-line display form: "Flat 4B, Marian Residency, Chungam Junction Road, Chungam".
 * Every surface that shows an address (onboarding rows, home header, cart header) reads
 * it from here, so the same address can never render two different ways.
 */
export function addressLine(a: Address): string {
  return [a.building, a.street, a.area].filter(Boolean).join(', ');
}
