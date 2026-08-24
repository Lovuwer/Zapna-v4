import { Stack } from 'expo-router';

/**
 * The onboarding flow. Swipe-back is off for the whole group: every step is either the
 * root of the flow or has its own explicit back affordance (blueprint §2.5).
 */
export default function OnboardingLayout() {
  return <Stack screenOptions={{ headerShown: false, gestureEnabled: false }} />;
}
