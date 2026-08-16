export type OfferColorRole =
  | 'active'
  | 'completed'
  | 'track'
  | 'marker'
  | 'nudgeText'
  | 'nudgeUnlocked';

export interface OfferTitle {
  text: string;
  colorRole: OfferColorRole;
}

export interface OfferProgressBar {
  colorRole: OfferColorRole;
  length: number;
}

export interface OfferProgressBarData {
  progressBarCount: number;
  activeProgressBarPosition: number;
  activeProgressBar: OfferProgressBar;
  completedProgressBar: OfferProgressBar;
}

export interface ProgressNudge {
  progressPercentage: number;
  expanded: boolean;
  timeoutMs: number | null;
  title: OfferTitle;
}

export interface PostNudge {
  title: OfferTitle;
  subtitle: OfferTitle;
  timeoutMs: number | null;
  type: string;
}

export interface ImOfferData {
  progressBarData: OfferProgressBarData;
  progressingNudges: ProgressNudge[];
  postNudges: PostNudge[];
  emptyCartTitle: OfferTitle;
  movCrossed: boolean;
}
