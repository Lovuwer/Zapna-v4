import type { AddressScope } from '../../api/address-contract';

/**
 * The opaque scope the address book is read under.
 *
 * A real session supplies this from auth. Zapna has no session identity, so the demo scope is an
 * authored opaque pair — and it is safe to keep as a module constant precisely because
 * `AddressScope` cannot carry a personal field by construction (`saved-address.md:1214`).
 *
 * It lives here rather than inside the screen because the address selector reads the same book.
 */
export const DEMO_ADDRESS_SCOPE: AddressScope = {
  entityId: 'demo-entity',
  entityType: 'CUSTOMER',
};
