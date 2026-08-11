import { describe, expect, test } from 'bun:test';
import { BRAND } from '../../brand';
import {
  ACCOUNT_MENU_ROWS,
  ACCOUNT_POPOVER_ROW_LAYOUT,
  ACCOUNT_POPOVER_ROWS,
  ORDER_STATUS_TOP_ROW_PROPS,
  membershipCardView,
  moreItemsLabel,
  orderStatusPresentation,
  orderStatusLabel,
  quantityChip,
} from '../accountView';

describe('account menu rows (account.md §6.C.6)', () => {
  test('no row is a permanently-disabled tombstone — every row routes', () => {
    expect(ACCOUNT_MENU_ROWS.length).toBeGreaterThan(0);
    for (const row of ACCOUNT_MENU_ROWS) {
      expect(row.route).toBeTruthy();
      // The removed rows (Payment Modes, My Refunds, My Wishlist, Help) are deleted,
      // not greyed: the config carries no disabled flag for anything to set.
      expect(row).not.toHaveProperty('disabled');
    }
  });

  test('holds the surviving rows, in order', () => {
    // The wishlist row came back when `app/wishlist.tsx` landed. It was deleted for having no route
    // (`docs/blueprint/account.md:52`), never for lacking evidence — `account.md:130` records the
    // destination as evidenced. A row still must not exist without a route owner, which is what
    // the routing assertion below now enforces for every row rather than for a fixed list.
    expect(ACCOUNT_MENU_ROWS.map((r) => r.label)).toEqual(['Saved Addresses', 'Wishlist']);
  });

  test('every row is named for the screen it opens (F-088, F-094)', () => {
    // The failure this pins: `Saved Address` opening `SAVED ADDRESSES`, `My Wishlist` opening
    // `Your saved items`, `Edit Profile` opening `Edit Account`. The destination titles live in
    // `AccountHeader`/`server/assemble.ts`, so what is checkable here is the label side of each
    // pair — singular/plural and the `My`/`Your` pronoun flip are what actually drifted.
    for (const label of [
      ...ACCOUNT_MENU_ROWS.map((r) => r.label),
      ...ACCOUNT_POPOVER_ROWS.map((r) => r.label),
    ]) {
      expect(label).not.toStartWith('My ');
      expect(label).not.toStartWith('Your ');
    }
    expect(ACCOUNT_POPOVER_ROWS.map((r) => r.label)).toEqual([
      'Edit Account',
      'Settings',
      'Logout Options',
    ]);
  });

  test('a row carries parameters only where its route declares them', () => {
    // `/wishlist` takes no campaign, product, user or asset parameter (`wishlist.md:119-128`).
    // The screen used to hand `from: 'home'` to every row indiscriminately.
    expect(ACCOUNT_MENU_ROWS.find((r) => r.route === '/wishlist')?.params).toBeUndefined();
  });
});

describe('membership card view (account.md §6.C.7)', () => {
  test('state comes from the store, not a literal', () => {
    // A lapse is `active: false` *plus* the date it lapsed on. Without a date there is nothing
    // to have expired — see the never-subscribed case below.
    const expired = membershipCardView({ active: false, renewsAt: '2026-01-01' });
    expect(expired.badge).toBe('EXPIRED');
    expect(expired.savings).toContain(BRAND.membership);
    expect(expired.renew).toBe('Renew now to unlock exclusive benefits');
    expect(expired.tone).toBe('negative');

    const active = membershipCardView({ active: true });
    expect(active.badge).toBe('ACTIVE');
    expect(active.renew).toBe('Your benefits are active');
    expect(active.tone).toBe('positive');
  });

  test('a never-subscribed account is an offer, not a lapse (F-086)', () => {
    // The defect: a brand-new account with zero orders was shown a red EXPIRED badge for a
    // membership it never held. `renewsAt` is the discriminator — the store keeps the lapse date
    // through `cancel()` and only drops it on `reset()` (logout), so absence means never joined.
    const fresh = membershipCardView({ active: false });
    expect(fresh.badge).not.toBe('EXPIRED');
    expect(fresh.badge).toBe('OFFER');
    expect(fresh.renew).toBe('You are not a member yet');
    // Not the alert role: nothing has gone wrong.
    expect(fresh.tone).toBe('offer');
  });

  test('an active membership with a renewal date shows it', () => {
    expect(membershipCardView({ active: true, renewsAt: '2027-01-01' }).renew).toStartWith(
      'Renews on '
    );
  });

  test('the card is display-only — the view carries no action affordance', () => {
    // SYS-37 A1: activation is server-authoritative and membership waives the delivery
    // fee, so nothing on this screen may grant the entitlement. An `actionable`/`onPress`
    // field creeping back in is the shape that defect took.
    // `tone` joined the shape with F-086: it is a presentation role the card maps to token pairs,
    // still display-only. The list stays exhaustive so the defect this guards against — an
    // `actionable`/`onPress` field — still fails here.
    for (const m of [{ active: false }, { active: false, renewsAt: '2026-01-01' }, { active: true, renewsAt: '2027-01-01' }]) {
      expect(Object.keys(membershipCardView(m)).sort()).toEqual([
        'badge',
        'renew',
        'savings',
        'tone',
      ]);
    }
  });
});

describe('account touch targets (account.md §6.C.8)', () => {
  test('every kebab popover row has a minimum 44 dp touch height', () => {
    expect(ACCOUNT_POPOVER_ROWS.length).toBe(3);
    expect(ACCOUNT_POPOVER_ROW_LAYOUT.minHeight).toBeGreaterThanOrEqual(44);
  });
});

describe('account popover row padding (account.md §6.C.10)', () => {
  test('kebab popover rows carry 16 dp horizontal padding', () => {
    expect(ACCOUNT_POPOVER_ROW_LAYOUT.paddingHorizontal).toBe(16);
  });
});

describe('delivered order status presentation (account.md §6.C.11)', () => {
  test('Delivered uses the savings role, check glyph, and top-row-right placement', () => {
    expect(orderStatusPresentation('delivered')).toEqual({
      label: 'Delivered',
      colorRole: 'savings',
      showCheckGlyph: true,
    });

    for (const status of ['placed', 'cancelled'] as const) {
      expect(orderStatusPresentation(status)).toMatchObject({
        colorRole: 'ink2',
        showCheckGlyph: false,
      });
    }

    expect(ORDER_STATUS_TOP_ROW_PROPS).toEqual({
      topRowClassName: 'flex-row items-start',
      leadingContentClassName: 'flex-1',
      statusClassName: 'flex-row items-center',
      statusStyle: { marginLeft: 8, gap: 4 },
    });
  });
});

describe('order card formatting (account.md §3.7)', () => {
  test('status text is the order status, not an elapsed-time guess', () => {
    expect(orderStatusLabel('delivered')).toBe('Delivered');
    expect(orderStatusLabel('placed')).toBe('On the way');
    expect(orderStatusLabel('cancelled')).toBe('Cancelled');
  });

  test('quantity chips use a literal X, as the reference tree does', () => {
    expect(quantityChip(1)).toBe('1 X');
    expect(quantityChip(12)).toBe('12 X');
    expect(quantityChip(2)).not.toContain('×');
  });

  test('the overflow affordance only appears when lines are hidden', () => {
    expect(moreItemsLabel(9)).toBe('& 7 more');
    expect(moreItemsLabel(3)).toBe('& 1 more');
    expect(moreItemsLabel(2)).toBeNull();
    expect(moreItemsLabel(1)).toBeNull();
    expect(moreItemsLabel(0)).toBeNull();
  });
});
