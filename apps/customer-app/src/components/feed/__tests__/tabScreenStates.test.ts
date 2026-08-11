import { describe, expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';

/**
 * Every tab surface must be able to say "this failed" out loud, and say it the same way.
 *
 * These are source contracts rather than renders for the same reason `bottomBarSource.test.ts`
 * is: what is being guarded is the wiring between a screen and the shared state components, and
 * the failure mode is somebody deleting a branch, not a component mis-rendering. Each screen's
 * own presentation is covered where it lives (`FeedErrorState`, `StaleFeedNotice`).
 */
const read = (relative: string) =>
  readFileSync(join(import.meta.dir, '../../../../', relative), 'utf8');

describe('tab surface states', () => {
  test('F-048: Reorder shows a retryable error, distinct from a pending fetch', () => {
    const screen = read('app/(tabs)/reorder.tsx');

    // The escalated half of F-048: a failed fetch used to be a bare `console.warn` with nothing
    // rendered, so it was indistinguishable from a slow one and never resolved. The pattern here
    // is the one Home, Categories and Search already use — no new visual language.
    expect(screen).toContain('FeedErrorState');
    expect(screen).toContain('onRetry={load}');
    expect(screen).toContain('getFeedErrorMessage(error)');
    // A cached page makes the fetch *succeed*, so the error branch cannot fire; the stale notice
    // is what keeps a transport failure from being served silently as fact.
    expect(screen).toContain('isStaleFeed(feed)');

    // The other half of F-048 stays open on purpose: `reorder.md:880-885` blocks the loading
    // skeleton until a skeleton response is captured, and no geometry may be invented for it.
    expect(screen).toContain('[needs-state]');
    expect(screen).not.toContain('ReorderSkeleton');
  });

  test('F-036: Daily picks ships with the same loading, error and stale states as its siblings', () => {
    const screen = read('app/(tabs)/daily-picks.tsx');

    expect(screen).toContain("getPage('daily-picks'");
    expect(screen).toContain('DailyPicksSkeleton');
    expect(screen).toContain('FeedErrorState');
    expect(screen).toContain('void picks.refetch()');
    expect(screen).toContain('isStaleFeed(picks.data)');
    // SYS-20: the page displays the control plane's money strings and computes none of its own.
    expect(screen).not.toMatch(/reduce\(|\btotal\b|\bsum\b/i);
  });
});
