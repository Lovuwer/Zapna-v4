import * as Haptics from 'expo-haptics';

export function hapticCartPillTap(): void {
  Haptics.selectionAsync().catch(() => {});
}

export function hapticCartPillWidthTransition(): void {
  Haptics.impactAsync(Haptics.ImpactFeedbackStyle.Medium).catch(() => {});
}
