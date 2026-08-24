import * as Haptics from 'expo-haptics';
import { Platform } from 'react-native';

/**
 * The app's haptic vocabulary — five semantic verbs instead of raw calls.
 *
 * On Android, expo-haptics' legacy `selectionAsync`/`impactAsync`/`notificationAsync`
 * are simulated with raw `Vibrator` waveforms, which feel like a dull buzz. The system
 * `performHapticFeedback` effects (via `performAndroidHapticsAsync`) are the crisp,
 * barely-there ticks native controls use — that's what all verbs route to on Android.
 * iOS falls back to the equivalent UIKit generators.
 *
 * All verbs are fire-and-forget: rejections (no motor, web, haptics disabled) are
 * swallowed.
 */

const isAndroid = Platform.OS === 'android';

function android(type: Haptics.AndroidHaptics): void {
  Haptics.performAndroidHapticsAsync(type).catch(() => {});
}

/**
 * Rapid, repeatable micro-tick — stepper +/−, quantity changes. The faintest effect
 * Android exposes (the text-cursor-drag tick, API 27+); barely-there by design.
 */
export function hapticTick(): void {
  if (isAndroid) android(Haptics.AndroidHaptics.Text_Handle_Move);
  else Haptics.selectionAsync().catch(() => {});
}

/** Standard press — cards, tabs, buttons, rows that navigate or open something. */
export function hapticTap(): void {
  if (isAndroid) android(Haptics.AndroidHaptics.Text_Handle_Move);
  else Haptics.selectionAsync().catch(() => {});
}

/** Choosing one option among visible alternatives — variants, tips, slots, filters. */
export function hapticSelect(): void {
  if (isAndroid) android(Haptics.AndroidHaptics.Text_Handle_Move);
  else Haptics.selectionAsync().catch(() => {});
}

/** Committing something meaningful — place order, save details. */
export function hapticConfirm(): void {
  if (isAndroid) android(Haptics.AndroidHaptics.Clock_Tick);
  else Haptics.impactAsync(Haptics.ImpactFeedbackStyle.Light).catch(() => {});
}

/** Celebration — order placed. Two soft ticks instead of a heavy pulse. */
export function hapticSuccess(): void {
  if (isAndroid) {
    android(Haptics.AndroidHaptics.Clock_Tick);
    setTimeout(() => android(Haptics.AndroidHaptics.Clock_Tick), 120);
  } else {
    Haptics.notificationAsync(Haptics.NotificationFeedbackType.Success).catch(() => {});
  }
}
