import { describe, expect, test } from 'bun:test';
import { resolveCtaDestination, type CtaDestination, type CtaNavigator } from '../cta-navigation';
import { resolvePage } from '../../../server/assemble';
import {
  hasCard,
  isNoItemWidget,
  isOneTapSwiggyOneEntryPoint,
} from '../../../server/envelope';

describe('resolveCtaDestination', () => {
  test('resolves the allow-listed Categories destination', () => {
    expect(resolveCtaDestination({ link: '/categories' })).toBe('/categories');
    expect(resolveCtaDestination({ link: '/reorder' })).toBe('/reorder');
    // F-036: the BottomBar's third option. Unresolvable means a disabled control, so an option
    // the bar ships must be here or the tab is inert.
    expect(resolveCtaDestination({ link: '/daily-picks' })).toBe('/daily-picks');
  });

  test('resolves Search and normalized category destinations', () => {
  expect(resolveCtaDestination({ link: '/search' })).toBe('/search');
    expect(resolveCtaDestination({ link: '/onboarding/location' })).toBe(
      '/onboarding/location'
    );
    expect(resolveCtaDestination({ link: '/account' })).toBe('/account');
    expect(resolveCtaDestination({ link: '/category/fresh-vegetables' })).toBe(
      '/category/fresh-vegetables'
    );
  });

  test('a resolved destination is pushable through the shared navigator contract', () => {
    const pushed: CtaDestination[] = [];
    const navigator: CtaNavigator = { push: (href) => pushed.push(href) };

    const destination = resolveCtaDestination({ link: '/categories' });
    if (destination) navigator.push(destination);

    expect(pushed).toEqual(['/categories']);
  });

  test('an unrecognised action resolves to null rather than a guess', () => {
    expect(resolveCtaDestination({ link: '/wishlist' })).toBeNull();
    expect(resolveCtaDestination({ link: '' })).toBeNull();
    expect(resolveCtaDestination({})).toBeNull();
    expect(resolveCtaDestination(undefined)).toBeNull();
  });

  test('a foreign deep link never resolves', () => {
    // The source CTA's scheme and layout ids are evidence, not a destination. Matching is exact
    // against the allow-list; the link is never parsed to select local content
    // (reorder.md:336-337). The shapes below stand in for a vendor link without reproducing one.
    expect(resolveCtaDestination({ link: 'vendor://collection?id=1234' })).toBeNull();
    expect(resolveCtaDestination({ link: '/categories?layoutId=9987' })).toBeNull();
    expect(resolveCtaDestination({ link: '/categories/' })).toBeNull();
    expect(resolveCtaDestination({ link: '/category/../account' })).toBeNull();
    expect(resolveCtaDestination({ link: '/category/Fresh' })).toBeNull();
  });

  test('the Reorder assembler emits a link this resolver accepts', () => {
    // The drift guard. The server authors the link and the client decides whether it is
    // navigable; nothing else couples the two. If either side changes alone the Reorder CTA
    // silently renders disabled, which is exactly the failure this catches.
    const page = resolvePage('reorder', 'test-request-id');
    const cardInfo = page?.success.cards[0];

    expect(cardInfo && hasCard(cardInfo) && isNoItemWidget(cardInfo.card)).toBe(true);
    if (!cardInfo || !hasCard(cardInfo) || !isNoItemWidget(cardInfo.card)) return;

    expect(resolveCtaDestination(cardInfo.card.value.cta)).toBe('/categories');
  });

  test('the OneTap proposal resolves only to the app-owned Account boundary', () => {
    const page = resolvePage('home:all', 'test-request-id');
    const entry = page?.success.cards.find(
      (info) => hasCard(info) && isOneTapSwiggyOneEntryPoint(info.card)
    );

    expect(entry && hasCard(entry) && isOneTapSwiggyOneEntryPoint(entry.card)).toBe(true);
    if (!entry || !hasCard(entry) || !isOneTapSwiggyOneEntryPoint(entry.card)) return;

    expect(resolveCtaDestination(entry.card.value.cta)).toBe('/account');
  });
});
