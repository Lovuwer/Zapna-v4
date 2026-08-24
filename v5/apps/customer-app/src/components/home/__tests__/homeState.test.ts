import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, test } from 'bun:test';
import {
  NonServiceableReason,
  ServiceabilityStatus,
  ServiceabilityType,
  type ServiceabilityDetails,
} from '../../../api/serviceability';
import {
  bannerLines,
  COLLAPSE_AT,
  COMPACT_REVEAL_DISTANCE,
  compactRevealProgress,
  homeState,
  isCompactRevealed,
  SEARCH_ROUTE,
  showsClosedBanner,
  showsFeed,
  UNSERVICEABLE_FALLBACK,
  unserviceableLines,
  type HomeState,
} from '../homeState';

const verdict = (
  serviceabilityStatus: ServiceabilityStatus,
  extra: Partial<ServiceabilityDetails> = {}
): ServiceabilityDetails => ({
  serviceabilityStatus,
  serviceabilityType: ServiceabilityType.SERVICEABILITY_TYPE_INVALID,
  sla: null,
  banner: null,
  nonServiceableReason: NonServiceableReason.NON_SERVICEABLE_REASON_INVALID,
  ...extra,
});

const SERVICEABLE = verdict(ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE);
const WITH_BANNER = verdict(
  ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE_WITH_BANNER
);
const NON_SERVICEABLE = verdict(ServiceabilityStatus.SERVICEABILITY_STATUS_NON_SERVICEABLE);
const INVALID = verdict(ServiceabilityStatus.SERVICEABILITY_STATUS_INVALID);

const at = (
  serviceability: ServiceabilityDetails | null,
  feed: 'loading' | 'ready' | 'error' = 'ready',
  refreshing = false
): HomeState => homeState({ serviceability, feed, refreshing });

// home.md §6.C.15 — one test per edge of the §2 state machine.
describe('§2 state machine', () => {
  test('[*] -> Loading: no verdict has parsed yet (SYS-17 B1)', () => {
    expect(at(null, 'loading')).toBe('loading');
    // Not merely "not ready": it must not be a feed, and must not be a block either.
    expect(showsFeed(at(null, 'loading'))).toBe(false);
    expect(at(null, 'ready')).toBe('loading');
  });

  test('Loading -> Ready: feed and serviceability resolve', () => {
    expect(at(SERVICEABLE, 'loading')).toBe('loading');
    expect(at(SERVICEABLE, 'ready')).toBe('ready');
    expect(showsFeed('ready')).toBe(true);
  });

  test('Loading -> Unserviceable: SYS-17 verdict', () => {
    expect(at(NON_SERVICEABLE, 'loading')).toBe('unserviceable');
    expect(showsFeed('unserviceable')).toBe(false);
  });

  test('Ready -> StoreClosed: SYS-17 serviceable-with-banner', () => {
    expect(at(SERVICEABLE)).toBe('ready');
    expect(at(WITH_BANNER)).toBe('storeClosed');
  });

  test('StoreClosed -> Ready: SYS-17 status update', () => {
    expect(at(WITH_BANNER)).toBe('storeClosed');
    expect(at(SERVICEABLE)).toBe('ready');
  });

  test('Ready -> Ready: a SYS-01 tab response reloads the feed and returns', () => {
    expect(at(SERVICEABLE, 'ready')).toBe('ready');
    expect(at(SERVICEABLE, 'loading')).toBe('loading');
    expect(at(SERVICEABLE, 'ready')).toBe('ready');
  });

  test('Ready -> Refreshing -> Ready: pull to refresh, then resolve', () => {
    expect(at(SERVICEABLE, 'ready')).toBe('ready');
    // The refresh keeps the feed it is refreshing on screen rather than dropping to skeleton.
    expect(at(SERVICEABLE, 'loading', true)).toBe('refreshing');
    expect(showsFeed('refreshing')).toBe(true);
    expect(at(SERVICEABLE, 'ready', false)).toBe('ready');
  });
});

// SYS-17 B2: exactly one state may be active and every status must map to one.
describe('exhaustive status mapping', () => {
  test('every declared status resolves to exactly one state', () => {
    const states = Object.values(ServiceabilityStatus).map((status) => at(verdict(status)));
    expect(states).toEqual(['unserviceable', 'unserviceable', 'storeClosed', 'ready']);
  });

  test('INVALID renders the non-orderable fallback, never a feed (SYS-17 A4-absent)', () => {
    expect(at(INVALID)).toBe('unserviceable');
    expect(showsFeed(at(INVALID))).toBe(false);
  });

  test('a status the client cannot interpret is never rendered as serviceable', () => {
    const unrecognised = verdict('SERVICEABILITY_STATUS_FROM_THE_FUTURE' as ServiceabilityStatus);
    expect(at(unrecognised)).toBe('unserviceable');
    expect(showsFeed(at(unrecognised))).toBe(false);
    expect(showsClosedBanner(unrecognised)).toBe(false);
  });
});

describe('the degraded banner is a sibling of the feed, not a state that swaps it', () => {
  test('it shows for the browsable-but-not-orderable verdict only', () => {
    expect(showsClosedBanner(WITH_BANNER)).toBe(true);
    expect(showsClosedBanner(SERVICEABLE)).toBe(false);
    expect(showsClosedBanner(NON_SERVICEABLE)).toBe(false);
    expect(showsClosedBanner(null)).toBe(false);
  });

  test('a refresh in the closed state does not blink the banner out', () => {
    expect(at(WITH_BANNER, 'loading', true)).toBe('refreshing');
    expect(showsClosedBanner(WITH_BANNER)).toBe(true);
    expect(showsFeed(at(WITH_BANNER, 'loading', true))).toBe(true);
  });
});

// SYS-17 A4-empty / home.md §6.C.9.
describe('server-authored copy', () => {
  const banner = {
    imageId: '',
    title: 'Store re-opens at 7:00 AM',
    subtitle: 'You can still add items and order when the store re-opens',
    description: '',
  };

  test('a blank line is omitted, never rendered as "" or a placeholder', () => {
    expect(bannerLines(banner)).toEqual([banner.title, banner.subtitle]);
    expect(bannerLines({ imageId: '', title: '', subtitle: '', description: '' })).toEqual([]);
    expect(bannerLines(null)).toEqual([]);
  });

  test('the block prints the server copy when there is any', () => {
    expect(unserviceableLines(banner)).toEqual([banner.title, banner.subtitle]);
  });

  test('the last-resort string is reachable only when the server supplied nothing', () => {
    expect(unserviceableLines(null)).toEqual([...UNSERVICEABLE_FALLBACK]);
    expect(unserviceableLines({ imageId: '', title: '', subtitle: '', description: '' })).toEqual([
      ...UNSERVICEABLE_FALLBACK,
    ]);
    // One authored line is enough to keep the fallback off the screen.
    expect(unserviceableLines({ imageId: '', title: '', subtitle: 'x', description: '' })).toEqual([
      'x',
    ]);
  });
});

// home.md §6.C.18.
describe('compact header', () => {
  test('hidden below COLLAPSE_AT — full Home chrome is restored above the threshold', () => {
    expect(compactRevealProgress(0)).toBe(0);
    expect(compactRevealProgress(COLLAPSE_AT - 1)).toBe(0);
    expect(isCompactRevealed(COLLAPSE_AT - 1)).toBe(false);
  });

  test('reveals across COLLAPSE_AT', () => {
    expect(compactRevealProgress(COLLAPSE_AT + COMPACT_REVEAL_DISTANCE / 2)).toBeCloseTo(0.5, 5);
    expect(isCompactRevealed(COLLAPSE_AT + COMPACT_REVEAL_DISTANCE)).toBe(true);
  });

  test('stays fixed however far the feed scrolls on', () => {
    for (const y of [200, 1000, 12_000]) {
      expect(compactRevealProgress(y)).toBe(1);
      expect(isCompactRevealed(y)).toBe(true);
    }
  });

  test('the search affordance opens /search', () => {
    expect(SEARCH_ROUTE).toBe('/search');
  });
});

/**
 * home.md §6.C.10 — Home consumes SERVICEABLE_WITH_BANNER for presentation only and defines
 * no local cart-mutation or order-placement policy. `NEEDS-EVIDENCE: SYS-17-E2` is open, so a
 * status comparison written in a Home file would be Home inventing the answer.
 */
describe('§6.C.10 — no Home-local serviceability gate', () => {
  const HOME_FILES = [
    '../../../../app/(tabs)/index.tsx',
    '../HomeHeader.tsx',
    '../ClosedBanner.tsx',
    '../homeState.ts',
  ];

  test('no Home file compares a serviceability status itself', () => {
    for (const relative of HOME_FILES) {
      const source = readFileSync(join(import.meta.dir, relative), 'utf8');
      // The enum members are the gate. Home may import the predicates; it may not name a
      // status, and it may not re-declare the boundary as a local constant.
      expect({ relative, hit: /SERVICEABILITY_STATUS_/.test(source) }).toEqual({
        relative,
        hit: false,
      });
    }
  });
});

describe('Home control-plane CTA integration', () => {
  test('routes every feed CTA through the typed Home action owner', () => {
    const source = readFileSync(
      join(import.meta.dir, '../../../../app/(tabs)/index.tsx'),
      'utf8',
    );

    expect(source).toContain('const destination = resolveCtaDestination(cta);');
    expect(source).toContain("if (destination === '/search')");
    expect(source).toContain('onStateCtaPress={handleCta}');
  });

  test('publishes fixed BottomBar chrome from the successful Home envelope', () => {
    const source = readFileSync(
      join(import.meta.dir, '../../../../app/(tabs)/index.tsx'),
      'utf8',
    );

    expect(source).toContain('extractPageChrome(data.feed.success)');
    expect(source).toContain('publishBottomBar(chrome?.bottomBars[0] ?? null)');
    expect(source).not.toContain('ZapnaTabBar');
  });

  test('requests Home for the selected coordinates and consumes PageConfigs nonvisually', () => {
    const source = readFileSync(
      join(import.meta.dir, '../../../../app/(tabs)/index.tsx'),
      'utf8',
    );

    expect(source).toContain('getLanding(tabId, { lat, lng })');
    expect(source).toContain('applyPageConfigServiceability(');
    expect(source).toContain('chrome?.pageConfigs ?? []');
    expect(source).toContain('chrome?.pageConfigOccurrences ?? 0');
    expect(source).toContain('applyToolBarSla(');
    expect(source).toContain('chrome?.toolBars ?? []');
    expect(source).toContain('chrome?.toolBarOccurrences ?? 0');
    expect(source).toContain('sla={mastheadSla}');
    expect(source).toContain('setData(null)');
  });
});
