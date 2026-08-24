// src/lib/savedAddressBook.ts
// Presentation logic for the *remote* address book (`docs/live-blueprint/saved-address.md`), kept
// free of react-native so `bun:test` can import it (precedent: accountView.ts, cartSnapshot.ts).
//
// Deliberately separate from `addressBook.ts`: that module models the onboarding store's local
// `Address` (building/street/area/saveAs, client-generated ids), while this one reads the wire
// `AddressRecord` (opaque id, `actual_address`). Merging them would put a client-authored shape and
// a server-authored one behind the same name.
import type { AddressRecord } from '../api/address-contract';

/**
 * The row's one user-visible label.
 *
 * `category` is the only field the recovered record carries that is *not* personal data
 * (`server/address.ts:37-38`), and §B.3 names it the row label. Returns null rather than a
 * stand-in when the server omits it: the capture proves "one user-visible label" exists, not what
 * an absent one should read, and inventing copy here would put a fabricated string on a PII row.
 */
export function savedAddressLabel(record: AddressRecord): string | null {
  const category = record.actual_address?.category?.trim();
  return category ? category : null;
}

/**
 * Filters the already-fetched book on device (§E.7).
 *
 * Three properties this has to hold:
 *
 * 1. Local only. The query never reaches a request, a query key, or telemetry — the address book
 *    issues no autocomplete (§E.7), and §B.4.6 keeps personal strings out of cache keys.
 * 2. Server order among matches. `filter` preserves it; nothing here sorts.
 * 3. Matches the *visible* fields only. `contact_name`, coordinates and instructions are fetched
 *    but never rendered (§B.3), so matching them would let the field find a record by data the user
 *    cannot see on screen. `phone` joined them when F-095 dropped the phone line off the row.
 */
export function filterSavedAddresses(
  records: readonly AddressRecord[],
  query: string
): AddressRecord[] {
  const needle = query.trim().toLowerCase();
  if (!needle) return [...records];

  return records.filter((record) => {
    const address = record.actual_address;
    return [address?.category, address?.formatted_address].some(
      (field) => typeof field === 'string' && field.toLowerCase().includes(needle)
    );
  });
}
