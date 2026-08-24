import { expect, test } from 'bun:test';
import type { ImOfferData } from '../../../api/offer';
import { offerSegments } from '../offerSegments';

const offer = (over: Partial<ImOfferData['progressBarData']>, extra: Partial<ImOfferData>): ImOfferData =>
  ({
    progressBarData: {
      progressBarCount: 1,
      activeProgressBarPosition: 0,
      activeProgressBar: { colorRole: 'active', length: 1.6 },
      completedProgressBar: { colorRole: 'completed', length: 1 },
      ...over,
    },
    progressingNudges: [],
    postNudges: [],
    movCrossed: false,
    ...extra,
  } as ImOfferData);

test('below the threshold the bar fills to the free-delivery percentage', () => {
  const segments = offerSegments(
    offer({}, { progressingNudges: [{ progressPercentage: 0.4 } as never] })
  );
  expect(segments).toHaveLength(1);
  expect(segments[0].fill).toBeCloseTo(0.4, 5);
});

test('once free delivery is unlocked the bar stays full while the copy chases the next goal', () => {
  const segments = offerSegments(
    offer({}, {
      movCrossed: true,
      // The nudge has moved on to extra savings and reports ITS progress, not free delivery's.
      progressingNudges: [{ progressPercentage: 0.05 } as never],
    })
  );
  expect(segments[0].fill).toBe(1);
});

test('an unlocked cart with no goal left is still full', () => {
  const segments = offerSegments(offer({}, { movCrossed: true, progressingNudges: [] }));
  expect(segments[0].fill).toBe(1);
});

test('the renderer honours progressBarCount, not a hardcoded count', () => {
  const segments = offerSegments(
    offer({ progressBarCount: 2, activeProgressBarPosition: 1 }, { movCrossed: true })
  );
  expect(segments).toHaveLength(2);
  expect(segments[0].fill).toBe(1); // before the active position
  expect(segments[1].weight).toBe(1.6);
});

test('every resolved color is pill-local — never a wire value', () => {
  const segments = offerSegments(offer({}, {}));
  for (const s of segments) {
    expect([s.fillColor, s.trackColor].join()).toMatch(/#|rgba/);
  }
});
