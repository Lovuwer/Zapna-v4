/**
 * Address-book adapter (`docs/live-blueprint/saved-address.md` §B, H.7 condition 1).
 *
 * This closes the first of the four items `saved-address.md:1187-1190` lists as missing — "server
 * adapter: no". It is deliberately *not* a feed surface: `:1186` records "no feed — Compose", so
 * nothing here touches `type_url`, `Any`, or the widget registry (contract test `:1212`).
 *
 * The wire contract is recovered, not guessed. `GetAddressesResponse` is `messages.proto:11774-11777`
 * and `EnrichedAddress` is `:11667-11684`; every field name below is copied from those messages.
 * The upstream shape is evidence — the *route the device calls* is ours (`ADDRESS_LIST_ROUTE`), which
 * is what contract test `:1210` means by "only the Zapna address adapter".
 */

/**
 * The device-facing route. Intentionally not the captured vendor path, which stays in `saved-address.md:241`
 * as evidence — constraint 5 keeps captured endpoints out of shipping source.
 */
export const ADDRESS_LIST_ROUTE = '/addresses';

/**
 * A documented subset of `messages.proto:11469-11507` (37 fields). Only what the address book can
 * display or must redact is modelled; the rest stays unmodelled rather than speculatively typed.
 * Every name here is exact — `saved-address.md:262` calls this whole message personal data.
 */
export interface CentralAddress {
  formatted_address?: string;
  address_line?: string;
  address_line_2?: string;
  landmark?: string;
  instructions?: string;
  contact_name?: string;
  phone?: string;
  alternate_phone?: string;
  /** `int64` on the wire; JSON transports it as a string. Never rendered, never logged. */
  phone_number?: string | number;
  alternative_number?: string | number;
  /** Non-personal classification the row may use for its label. */
  category?: string;
  tags?: string[];
}

/** `messages.proto:11667-11684`. `id` is the opaque list key; `version` is concurrency metadata. */
export interface EnrichedAddress {
  id?: string;
  version?: number;
  actual_address?: CentralAddress;
  created_at?: string | number;
  updated_at?: string | number;
}

/** `messages.proto:11774-11777`. */
export interface GetAddressesResponse {
  pagination_key?: string;
  addresses?: EnrichedAddress[];
}

/** A record that survived validation: the opaque key is present, so the row can be keyed by it. */
export interface AddressRecord extends EnrichedAddress {
  id: string;
}

export interface AddressList {
  /** Server order, preserved exactly. `saved-address.md:260` — never sort by captured labels. */
  records: AddressRecord[];
  /** Absent when the server sent no continuation. Never synthesised. */
  paginationKey?: string;
  /** True only when the server returned zero records — selects the empty state, never a fixture (`:1215`). */
  isEmpty: boolean;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

/**
 * A record is usable only if it carries a non-empty opaque id. Without one there is no stable list
 * key, and inventing an index-based key would make row identity positional — which recycled-row
 * identity (`saved-address.md:1229`) and delete-by-id both depend on not being.
 */
export function isAddressRecord(value: unknown): value is AddressRecord {
  if (!isRecord(value)) return false;
  return typeof value.id === 'string' && value.id.length > 0;
}

/**
 * Validates an upstream list response. Drops unusable records rather than repairing them, keeps the
 * server's order, and never falls back to a fixture when the list is empty.
 */
export function normalizeAddressList(response: unknown): AddressList {
  if (!isRecord(response)) return { records: [], isEmpty: true };

  const raw = Array.isArray(response.addresses) ? response.addresses : [];
  const records = raw.filter(isAddressRecord);
  const paginationKey =
    typeof response.pagination_key === 'string' && response.pagination_key.length > 0
      ? response.pagination_key
      : undefined;

  return {
    records,
    ...(paginationKey ? { paginationKey } : {}),
    isEmpty: records.length === 0,
  };
}

/**
 * Scope identifiers for a list request. Opaque by construction — contract test `:1210` requires
 * opaque scope IDs and privacy test `:1214` requires query keys to carry no personal data, so this
 * type has nowhere to put any.
 */
export interface AddressScope {
  entityId: string;
  entityType: string;
  marketPlaceId?: string;
}

/**
 * React Query key. Contains only opaque scope values; there is no address, name, phone or coordinate
 * anywhere in it (`saved-address.md:1214`).
 */
export function addressQueryKey(scope: AddressScope): readonly string[] {
  return scope.marketPlaceId
    ? ['addresses', scope.entityType, scope.entityId, scope.marketPlaceId]
    : ['addresses', scope.entityType, scope.entityId];
}

/**
 * Log/analytics projection, built as an allow-list rather than a deny-list.
 *
 * `saved-address.md:1222` requires logs, errors and analytics to redact every address and contact
 * field. A deny-list silently leaks any field added later; an allow-list fails closed, which is the
 * same reasoning the de-brand guard uses. Nothing personal can pass through here because nothing
 * personal is named.
 */
export function redactAddressForLog(record: AddressRecord): Record<string, unknown> {
  return {
    id: record.id,
    ...(record.version === undefined ? {} : { version: record.version }),
    ...(record.actual_address?.category === undefined
      ? {}
      : { category: record.actual_address.category }),
    fieldCount: record.actual_address ? Object.keys(record.actual_address).length : 0,
  };
}

/** The upstream the adapter reads through. Implemented by the mock below and, later, by a real transport. */
export interface AddressListSource {
  listAddresses(scope: AddressScope): Promise<unknown>;
}

/**
 * Reads and validates one page. Mutations are deliberately absent: `saved-address.md:242-244` marks
 * create/update as "schema/static only, live missing", and `:248` says do not call nearby-eligible
 * until its contract is recovered. Adding them now would be inventing a contract.
 */
export async function fetchAddressList(
  source: AddressListSource,
  scope: AddressScope
): Promise<AddressList> {
  return normalizeAddressList(await source.listAddresses(scope));
}

/**
 * Test double. Holds synthetic records only — no captured name, address or phone reaches source
 * (constraint 5, and privacy test `saved-address.md:1223`).
 */
export class MockAddressSource implements AddressListSource {
  constructor(private response: unknown = { addresses: [] }) {}

  setResponse(response: unknown): void {
    this.response = response;
  }

  listAddresses(): Promise<unknown> {
    return Promise.resolve(this.response);
  }
}
