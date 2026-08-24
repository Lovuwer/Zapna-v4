import type { ImOfferData, OfferColorRole } from '../../api/offer';

// Roles → pill-local Zapna colors. The wire never carries hex; this map is the only place
// colors are chosen, and every value here is Zapna's own (white / lime on the pill's amber fill). Kept in
// a plain `.ts` module (no react-native import) so the layout is unit-testable under bun:test.
export const ROLE_COLOR: Record<OfferColorRole, string> = {
  active: '#FFFFFF',
  completed: '#B9F56A',
  track: 'rgba(255, 255, 255, 0.28)',
  marker: 'rgba(255, 255, 255, 0.55)',
  nudgeText: '#FFFFFF',
  nudgeUnlocked: '#EAFBD3',
};

export interface Segment {
  weight: number;
  fill: number; // 0..1
  fillColor: string;
  trackColor: string;
}

const clamp01 = (n: number) => Math.max(0, Math.min(1, Number.isFinite(n) ? n : 0));

export function offerSegments(offer: ImOfferData): Segment[] {
  const { progressBarCount, activeProgressBarPosition, activeProgressBar, completedProgressBar } =
    offer.progressBarData;
  // The bar measures ONE thing: progress to free delivery. Once movCrossed it stays full, even
  // though the nudge copy moves on to the next goal and reports that goal's percentage — the
  // bar must not restart under a reward the user has already earned. Below the threshold the
  // first progressing nudge is the free-delivery one, so its percentage is the fill.
  const activeFill = offer.movCrossed
    ? 1
    : clamp01(offer.progressingNudges[0]?.progressPercentage ?? 0);
  const completedColor = ROLE_COLOR[completedProgressBar.colorRole];
  const activeColor = ROLE_COLOR[activeProgressBar.colorRole];
  const trackColor = ROLE_COLOR.track;

  return Array.from({ length: Math.max(0, progressBarCount) }, (_, i) => {
    const isActive = i === activeProgressBarPosition;
    return {
      weight: isActive ? activeProgressBar.length : completedProgressBar.length,
      fill: i < activeProgressBarPosition ? 1 : isActive ? activeFill : 0,
      fillColor: i < activeProgressBarPosition ? completedColor : isActive ? activeColor : completedColor,
      trackColor,
    };
  });
}
