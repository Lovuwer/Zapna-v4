// src/store/addresses.ts
import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import { persistStorage } from './persist';
import {
  addAddress,
  addressLine,
  removeAddress,
  updateAddress,
  type Address,
  type AddressInput,
} from '../lib/addressBook';

export interface AddressStore {
  addresses: Address[];
  selectedId: string | null;
  nextId: number;
  selected(): Address | undefined;
  add(input: AddressInput): Address;
  update(id: string, patch: Partial<AddressInput>): void;
  remove(id: string): void;
  select(id: string): void;
  /** Replaces the book with the onboarding seed and selects the first entry. Idempotent. */
  hydrateSeed(): void;
}

export const useAddresses = create<AddressStore>()(
  persist(
    (set, get) => ({
      addresses: [],
      selectedId: null,
      nextId: 1,
      selected: () => get().addresses.find((a) => a.id === get().selectedId),
      add: (input) => {
        const { addresses, nextId } = get();
        const { list, added } = addAddress(addresses, nextId, input);
        set({ addresses: list, nextId: nextId + 1, selectedId: added.id });
        return added;
      },
      update: (id, patch) => set({ addresses: updateAddress(get().addresses, id, patch) }),
      remove: (id) => {
        const list = removeAddress(get().addresses, id);
        const selectedId =
          get().selectedId === id ? (list[0]?.id ?? null) : get().selectedId;
        set({ addresses: list, selectedId });
      },
      select: (id) => set({ selectedId: id }),
      hydrateSeed: () =>
        set({
          addresses: [],
          selectedId: null,
          nextId: 1,
        }),
    }),
    {
      name: 'zapna-addresses',
      storage: persistStorage,
      version: 2,
      migrate: (persisted, version) =>
        version < 2
          ? { addresses: [], selectedId: null, nextId: 1 }
          : persisted,
    }
  )
);

export interface AddressDisplay {
  label: string;
  line: string;
}

/**
 * The selected delivery address itself, coordinates included. Surfaces that only print it
 * use `useSelectedAddressDisplay`; surfaces that resolve something *for* it (SYS-17's
 * serviceability verdict) need the pin, and must read it from here rather than from a
 * constant — a verdict resolved for coordinates the user did not select is the SYS-17 A4
 * failure the system exists to prevent.
 */
export function useSelectedAddress(): Address | undefined {
  const addresses = useAddresses((s) => s.addresses);
  const selectedId = useAddresses((s) => s.selectedId);
  return addresses.find((a) => a.id === selectedId) ?? addresses[0];
}

/**
 * What the shopping surfaces (home header, cart header) print as the delivery address —
 * i.e. whatever onboarding selected. Falls back to the demo constant only if the book is
 * somehow empty, so the header can never render blank.
 */
export function useSelectedAddressDisplay(): AddressDisplay {
  const selected = useSelectedAddress();

  return selected
    ? { label: selected.saveAs, line: addressLine(selected) }
    : { label: 'Choose location', line: 'Set your delivery address' };
}
