import type { BottomBarOptionValue } from '../../api/envelope';
import {
  resolveCtaDestination,
  type CtaDestination,
} from '../../lib/cta-navigation';

export type BottomTabRouteName =
  | 'index'
  | 'categories'
  | 'daily-picks';
export interface IdentifiedBottomBarOption {
  identity: string;
  option: BottomBarOptionValue;
}

function nonEmpty(value: string | undefined): string | null {
  const trimmed = value?.trim();
  return trimmed ? trimmed : null;
}

/**
 * Stable server identity for React reconciliation and analytics ownership.
 *
 * Position is deliberately not a fallback: an inserted campaign option must not remount every
 * sibling after it. A malformed identity is a safe omission, not permission to invent one.
 */
export function bottomBarOptionIdentity(option: BottomBarOptionValue): string | null {
  return (
    nonEmpty(option.id) ??
    nonEmpty(option.bl_identifier) ??
    nonEmpty(option.analytics?.object_value) ??
    nonEmpty(option.cta?.link)
  );
}

/** Preserves server order while failing closed on absent or duplicate recycling identities. */
export function identifiedBottomBarOptions(
  options: readonly BottomBarOptionValue[]
): IdentifiedBottomBarOption[] {
  const seen = new Set<string>();
  return options.flatMap((option) => {
    const identity = bottomBarOptionIdentity(option);
    if (!identity || seen.has(identity)) return [];
    seen.add(identity);
    return [{ identity, option }];
  });
}

/** Selected/unselected media choice stays entirely driven by the option payload. */
export function bottomBarOptionAsset(
  option: BottomBarOptionValue,
  selected: boolean
): { source: string | null; placeholder: string | null } {
  const source = selected
    ? nonEmpty(option.selected_asset_id) ?? nonEmpty(option.selected_image_id)
    : nonEmpty(option.unselected_asset_id) ?? nonEmpty(option.unselected_image_id);
  const placeholder = selected
    ? nonEmpty(option.selected_placeholder_image_id) ?? nonEmpty(option.transition_asset_id)
    : nonEmpty(option.unselected_placeholder_image_id) ?? nonEmpty(option.transition_asset_id);
  return { source, placeholder };
}

/**
 * Which destinations are tab routes rather than stack routes — the only thing that decides
 * whether the bar survives a tap. Anything absent here is pushed onto the stack, which leaves the
 * tab group and takes the permanent chrome with it (F-036), so every entry must correspond to a
 * `Tabs.Screen` in `app/(tabs)/_layout.tsx` and the names below are that file's route names.
 */
export function destinationTabRoute(
  destination: CtaDestination | null
): BottomTabRouteName | null {
  if (destination === '/') return 'index';
  if (destination === '/categories') return 'categories';
  if (destination === '/daily-picks') return 'daily-picks';
  return null;
}

export function bottomBarOptionDestination(
  option: BottomBarOptionValue
): CtaDestination | null {
  return resolveCtaDestination(option.cta ?? undefined);
}

export function bottomBarOptionLabel(option: BottomBarOptionValue): string {
  return (
    nonEmpty(option.accessibility?.alt_text_cta) ??
    nonEmpty(option.accessibility?.alt_text) ??
    nonEmpty(option.title) ??
    nonEmpty(option.cta?.text) ??
    ''
  );
}
