// F-111. NOT the `expo-notifications` barrel. The barrel re-exports
// `getExpoPushTokenAsync`, which imports `DevicePushTokenAutoRegistration.fx` — a module whose
// whole job is an import-time side effect: it registers a device push-token listener, and
// Expo Go (SDK 53+) answers that with a red ERROR box. `expo-router` requires every file under
// `app/` to build its route tree, so `app/onboarding/notifications.tsx` dragged this in on
// every cold launch (8/8 in the pass) for a feature this app does not have. Importing the
// permissions module directly never loads the side effect. The type comes from its own
// `.types` module and is erased at compile time, so it costs no require.
import {
  getPermissionsAsync,
  requestPermissionsAsync,
} from 'expo-notifications/build/NotificationPermissions';
import type { NotificationPermissionsStatus } from 'expo-notifications/build/NotificationPermissions.types';
import { Linking, Platform } from 'react-native';

/**
 * Notification permission, normalised to the four states the priming screen cares about
 * (blueprint §5D.6). No push token, no projectId, no network — asking the OS for the
 * permission is a pure system call.
 *
 * `blocked` is the one Android returns without ever showing a dialog: the user has
 * denied twice, so `requestPermissionsAsync()` resolves instantly and silently. The
 * screen detects it on mount and swaps the CTA to "Open Settings".
 */
export type NotifPermission = 'granted' | 'denied' | 'blocked' | 'unsupported';

function normalise(p: NotificationPermissionsStatus): NotifPermission {
  if (p.status === 'granted') return 'granted';
  return p.canAskAgain ? 'denied' : 'blocked';
}

export async function getNotificationPermission(): Promise<NotifPermission> {
  // Android <13 grants notifications at install; there is no dialog to prime for.
  if (Platform.OS === 'android' && Number(Platform.Version) < 33) return 'granted';
  try {
    return normalise(await getPermissionsAsync());
  } catch {
    return 'unsupported';
  }
}

export async function requestNotificationPermission(): Promise<NotifPermission> {
  try {
    return normalise(await requestPermissionsAsync());
  } catch {
    return 'unsupported';
  }
}

export const openAppSettings = (): Promise<void> => Linking.openSettings();
