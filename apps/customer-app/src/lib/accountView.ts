// src/lib/accountView.ts
// The account screen's presentation logic, kept free of react-native so `bun:test`
// can import it (precedent: cartSnapshot.ts, categoryPage.ts).
import { BRAND } from '../brand';
import type { OrderStatus } from './orderBook';

/**
 * The account menu list (account.md §0). Every row is live and routes somewhere:
 * the "remove, do not disable" ruling means a row for a system this study will not
 * build is deleted, never greyed out — so this config has no `disabled` flag to set.
 * `Saved Address` was promoted here from the quick-tile row, which no longer exists.
 */
export interface AccountMenuRow {
  key: string;
  label: string;
  icon: 'location-outline' | 'heart-outline';
  route: '/account/saved-addresses' | '/wishlist';
  /** Only a route that declares a parameter receives one — neither of these does. */
  params?: Record<string, string>;
}

export const ACCOUNT_MENU_ROWS: readonly AccountMenuRow[] = [
  // Repointed off `/onboarding/location`. `saved-address.md` §A.3 names
  // `/account/saved-addresses` the canonical route and calls the onboarding destination a
  // misroute; §H.5.2 and readiness condition 2 both require this change before the screen counts
  // as built. The onboarding location screen is a *first-run address picker*, not the address
  // book — it writes the local selection store, where the book reads the remote list.
  // Home's address control is deliberately NOT repointed: §A.3 rates that entry "very likely,
  // not captured" and says do not wire it yet.
  // F-088: the row said `Saved Address` (singular) and opened a screen headed `Addresses` listing
  // three. One name, plural, at both ends.
  { key: 'address', label: 'Saved Addresses', icon: 'location-outline', route: '/account/saved-addresses' },
  // Restored, not re-litigated. The row was deleted because Zapna had no wishlist route
  // (`docs/blueprint/account.md:52`), and `account.md:130` records the destination itself as
  // evidenced with only the route missing. `app/wishlist.tsx` now exists, so the stated condition
  // for the removal is gone. `account.md:1088` asks for exactly this: add the typed route, or omit
  // the capability until a route owner exists.
  // F-094: `My Wishlist` opened `Your saved items` whose body said `Nothing saved yet` — three
  // names and a pronoun flip inside two taps. The server header and the empty state now say
  // `Wishlist` too (`server/assemble.ts`).
  { key: 'wishlist', label: 'Wishlist', icon: 'heart-outline', route: '/wishlist' },
];

export interface AccountPopoverRow {
  label: string;
  route: '/edit-account' | '/settings' | '/logout-options';
}

// F-088 again: every row is now named for the screen it opens. `Edit Profile` landed on
// `Edit Account`, and `Log out` landed on `Logout Options` — which is a *chooser*, not the action,
// so naming it after the action also mis-set the expectation.
export const ACCOUNT_POPOVER_ROWS: readonly AccountPopoverRow[] = [
  { label: 'Edit Account', route: '/edit-account' },
  { label: 'Settings', route: '/settings' },
  { label: 'Logout Options', route: '/logout-options' },
];

export const ACCOUNT_POPOVER_ROW_LAYOUT = {
  minHeight: 44,
  paddingVertical: 12,
  paddingHorizontal: 16,
} as const;

/** Order cards list this many lines before the `& N more` affordance ([M] 2). */
export const ORDER_LINES_SHOWN = 2;

export interface OrderStatusPresentation {
  label: string;
  colorRole: 'savings' | 'ink2';
  showCheckGlyph: boolean;
}

export const ORDER_STATUS_TOP_ROW_PROPS = {
  topRowClassName: 'flex-row items-start',
  leadingContentClassName: 'flex-1',
  statusClassName: 'flex-row items-center',
  statusStyle: { marginLeft: 8, gap: 4 },
} as const;

export function orderStatusPresentation(status: OrderStatus): OrderStatusPresentation {
  if (status === 'delivered') {
    return { label: 'Delivered', colorRole: 'savings', showCheckGlyph: true };
  }
  const labels: Record<Exclude<OrderStatus, 'delivered'>, string> = {
    confirmed: 'Confirmed',
    scheduled: 'Scheduled',
    picking: 'Being picked',
    packed: 'Packed',
    rider_claimed: 'Rider assigned',
    out_for_delivery: 'On the way',
    cancelled: 'Cancelled',
    delivery_failed: 'Delivery issue',
  };
  return {
    label: labels[status],
    colorRole: 'ink2',
    showCheckGlyph: false,
  };
}

/** §3.7 renders `order.status`, not an elapsed-time guess — that belongs to /order/[id]. */
export function orderStatusLabel(status: OrderStatus): string {
  return orderStatusPresentation(status).label;
}

/** `1 X` — the reference tree carries a literal `X`, not `×`. */
export function quantityChip(qty: number): string {
  return `${qty} X`;
}

/** `& 7 more`, or null when the card already shows every line. */
export function moreItemsLabel(lineCount: number, shown: number = ORDER_LINES_SHOWN): string | null {
  const rest = lineCount - shown;
  return rest > 0 ? `& ${rest} more` : null;
}

export interface MembershipCardView {
  badge: string;
  savings: string;
  renew: string;
  /** Semantic role for the badge chip. Presentation only — the card has no action either way. */
  tone: 'positive' | 'negative' | 'offer';
}

/**
 * §3.4 — the card's whole presentation derives from the membership store, never a literal.
 * Read-only by design: SYS-37 A1 makes activation server-authoritative (`POST
 * /api/v1/instamart/pass/activate`), and membership waives the delivery fee on the
 * server-authored bill, so a client-side grant would be the client editing its own bill.
 *
 * Three states, not two (F-086). A brand-new account was shown a red **EXPIRED** badge and told to
 * *"Renew now"* — you cannot renew something you never had, and the same screen 400 px lower
 * correctly said "No orders yet". `renewsAt` is what separates the two: `useMembership.cancel()`
 * keeps the date the pass lapsed on, so a record with no date has never been a member.
 *
 * The never-subscribed arm is framed as an offer but promises no control, because there is none:
 * the card is display-only and activation is the server's. Copy that says "Get Zapna One" with
 * nothing to tap is the same defect as F-092's four buttons into a dead end.
 */
export function membershipCardView(m: { active: boolean; renewsAt?: string }): MembershipCardView {
  if (m.active) {
    return {
      badge: 'ACTIVE',
      savings: 'Free delivery on every order, applied at checkout',
      renew: m.renewsAt
        ? `Renews on ${new Date(m.renewsAt).toLocaleDateString([], { day: 'numeric', month: 'short', year: 'numeric' })}`
        : 'Your benefits are active',
      tone: 'positive',
    };
  }

  if (!m.renewsAt) {
    return {
      badge: 'OFFER',
      savings: `Free delivery on every order with ${BRAND.membership}`,
      renew: 'You are not a member yet',
      tone: 'offer',
    };
  }

  return {
    badge: 'EXPIRED',
    savings: `Free delivery on every order with ${BRAND.membership}`,
    renew: 'Renew now to unlock exclusive benefits',
    tone: 'negative',
  };
}
