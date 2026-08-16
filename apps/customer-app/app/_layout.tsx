import { useEffect, useState } from 'react';
import { Stack, useRouter, useSegments } from 'expo-router';
import * as SplashScreen from 'expo-splash-screen';
import { Pressable, Text, View } from 'react-native';
import { GestureHandlerRootView } from 'react-native-gesture-handler';
import { BottomSheetModalProvider } from '@gorhom/bottom-sheet';
import { SafeAreaProvider, initialWindowMetrics } from 'react-native-safe-area-context';
import { StatusBar } from 'expo-status-bar';
import { QueryClientProvider } from '@tanstack/react-query';
import {
  bootstrapCustomerAppRuntime,
  disposeCustomerAppLifecycleHandlers,
  registerCustomerLoginCompletionPolicyCheck,
} from '../src/api-client';
import { CartPillHost } from '../src/components/cart-pill/CartPillHost';
import { CartReconciliationHost } from '../src/features/cart/CartReconciliationHost';
import { appQueryClient } from '../src/features/categories/query';
import { useOnboarding } from '../src/store/onboarding';
import { tokens } from '../src/theme/tokens';
import {
  useFonts,
  Figtree_400Regular,
  Figtree_500Medium,
  Figtree_600SemiBold,
  Figtree_700Bold,
} from '@expo-google-fonts/figtree';

import '../global.css';

registerCustomerLoginCompletionPolicyCheck();
SplashScreen.preventAutoHideAsync();

// F-111: the expo-notifications push-token error used to be muffled here with
// `LogBox.ignoreLogs`, and it lost the race anyway — `expo-router` requires the route tree
// (and so `src/lib/notifications.ts`) before this module body runs, so the box appeared on
// 8/8 cold launches. `src/lib/notifications.ts` now deep-imports the permissions module and
// the side effect never loads, so there is nothing left to suppress. Deliberately not
// re-added: a suppression would hide the regression if that import were ever widened again.

/**
 * Dev switch: replay onboarding from the login screen on every reload, instead of
 * booting straight to the tabs once the flow has been finished. Set to false to keep
 * your progress. Has no effect in a production build.
 */
const REPLAY_ONBOARDING = false;

/** Once per JS session — a full reload gets a fresh module, and so a fresh replay. */
let replayed = false;

/**
 * Sends first-run users into the flow and finished users out of it. Runs behind the
 * splash: the layout renders nothing until the persisted flag has rehydrated, so the
 * tabs can never flash for a frame before the redirect.
 */
function OnboardingGate() {
  const hydrated = useOnboarding((s) => s._hydrated);
  const done = useOnboarding((s) => s.hasOnboarded);
  // F-016. `signedIn` and `guest` are both persisted, and one of them is true from the moment
  // the phone flow (or Skip) completes — but the gate used to read only `hasOnboarded`, which
  // `complete()` sets on the *last* screen. So killing the app anywhere between OTP and the
  // notification prompt threw away a finished authentication and reopened at "Log in with
  // Zapna". Restarting an unfinished flow is fine; discarding the sign-in that came with it is
  // not, and it is what left the location screen's dead end with no way out. Resume at the
  // first screen after auth rather than at the last screen reached: nothing persists which of
  // location / map / address-details was on screen, and the address step must not be skipped.
  const authed = useOnboarding((s) => s.signedIn);
  const [rootSegment, nestedSegment] = useSegments() as string[];
  const router = useRouter();

  useEffect(() => {
    if (!hydrated) return;

    // Wipe the persisted flow state before deciding where to send the user. Clearing
    // the address book too, or the flow would open on addresses a previous run saved.
    if (__DEV__ && REPLAY_ONBOARDING && !replayed) {
      replayed = true;
      useOnboarding.getState().reset();
      // Deliberately no early return. This used to bail here and wait for `done` to flip
      // false and re-run the effect — but `reset()` is a no-op when a previous replay
      // already cleared the flags, so nothing changed, nothing re-ran, and the switch sat
      // silently on the tabs the app booted into with the flow never replayed. Falling
      // through costs nothing: on the pass where `done` really was stale-true the state
      // change re-runs this effect anyway, and this pass has nowhere to send us from the
      // tabs but onward.
    }

    const inFlow = rootSegment === 'onboarding';
    // The address screens are dual-use: Home's "Home ▾" opens them after onboarding.
    const addressScreen =
      nestedSegment === 'location' ||
      nestedSegment === 'map' ||
      nestedSegment === 'place-search' ||
      nestedSegment === 'address-details';
    if (!done && !inFlow) router.replace(authed ? '/onboarding/location' : '/onboarding/login');
    else if (done && inFlow && !addressScreen) router.replace('/(tabs)');
  }, [hydrated, done, authed, rootSegment, nestedSegment, router]);

  return null;
}

export default function RootLayout() {
  const [runtimeAttempt, setRuntimeAttempt] = useState(0);
  const [runtimeState, setRuntimeState] = useState<
    'loading' | 'ready' | 'error'
  >('loading');
  const [fontsLoaded, fontError] = useFonts({
    Figtree_400Regular,
    Figtree_500Medium,
    Figtree_600SemiBold,
    Figtree_700Bold,
    GilroyRegular: require('../assets/fonts/gilroy-regular.otf'),
    GilroyMedium: require('../assets/fonts/gilroy-medium.otf'),
    GilroyBold: require('../assets/fonts/gilroy-bold.otf'),
    GilroyBlack: require('../assets/fonts/gilroy-black.otf'),
  });
  const hydrated = useOnboarding((s) => s._hydrated);

  useEffect(() => {
    let active = true;
    setRuntimeState('loading');
    void bootstrapCustomerAppRuntime()
      .then((runtime) => {
        if (active) setRuntimeState(runtime ? 'ready' : 'error');
      })
      .catch(() => {
        if (active) setRuntimeState('error');
      });
    return () => {
      active = false;
      disposeCustomerAppLifecycleHandlers();
    };
  }, [runtimeAttempt]);

  // On success OR font-load error, hide the splash and proceed (system-font fallback
  // on error) — never hang the splash waiting on `loaded` alone. The onboarding flag and
  // mobile API runtime must both be ready before a route may issue its first request. Previously
  // Home could render while the cold-start version-policy request was still in flight, fail before
  // `/v1/catalog/listings` was emitted, and remain on its retry card after bootstrap completed.
  const resourcesReady = (fontsLoaded || fontError) && hydrated;
  const ready = resourcesReady && runtimeState !== 'loading';
  useEffect(() => {
    if (ready) {
      SplashScreen.hideAsync();
    }
  }, [ready]);

  if (!resourcesReady || runtimeState === 'loading') return null;

  if (runtimeState === 'error') {
    return (
      <SafeAreaProvider initialMetrics={initialWindowMetrics}>
        <View
          testID="golden-customer-runtime-unavailable"
          style={{
            flex: 1,
            alignItems: 'center',
            justifyContent: 'center',
            gap: tokens.space.gridColumnGap,
            paddingHorizontal: tokens.space.feedEdge,
            backgroundColor: tokens.color.surface,
          }}
        >
          <Text
            style={{
              color: tokens.color.ink,
              fontFamily: 'Figtree_600SemiBold',
              fontSize: tokens.type.subheading.size,
              textAlign: 'center',
            }}
          >
            We couldn’t start Zapna
          </Text>
          <Text
            style={{
              color: tokens.color.ink2,
              fontFamily: 'Figtree_400Regular',
              fontSize: tokens.type.body3.size,
              textAlign: 'center',
            }}
          >
            Check your connection and try again.
          </Text>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Retry starting Zapna"
            testID="golden-customer-runtime-retry"
            onPress={() => setRuntimeAttempt((attempt) => attempt + 1)}
            style={{
              borderRadius: tokens.radius.btn,
              backgroundColor: tokens.color.primary,
              paddingHorizontal: tokens.space.feedEdge,
              paddingVertical: tokens.space.gridColumnGap,
            }}
          >
            <Text
              style={{
                color: tokens.color.onPrimary,
                fontFamily: 'Figtree_700Bold',
                fontSize: tokens.type.cta.size,
              }}
            >
              Retry
            </Text>
          </Pressable>
        </View>
      </SafeAreaProvider>
    );
  }

  return (
    <QueryClientProvider client={appQueryClient}>
      <SafeAreaProvider initialMetrics={initialWindowMetrics}>
        <GestureHandlerRootView style={{ flex: 1 }}>
          <BottomSheetModalProvider>
            <StatusBar style="dark" />
            <Stack screenOptions={{ headerShown: false }}>
              <Stack.Screen name="(tabs)" options={{ headerShown: false }} />
              <Stack.Screen name="cart" options={{ headerShown: false }} />
              <Stack.Screen name="cart-address" options={{ headerShown: false }} />
              <Stack.Screen name="search" options={{ headerShown: false, animation: 'fade' }} />
              <Stack.Screen name="account" options={{ headerShown: false }} />
              <Stack.Screen name="edit-account" options={{ headerShown: false }} />
              <Stack.Screen name="profile-otp" options={{ headerShown: false }} />
              <Stack.Screen name="settings" options={{ headerShown: false }} />
              <Stack.Screen name="logout-options" options={{ headerShown: false }} />
              <Stack.Screen name="payment" options={{ headerShown: false }} />
              <Stack.Screen name="order/[id]" options={{ headerShown: false, animation: 'fade' }} />
              {/* Measured collection route: a right-to-left push in, its reverse on back
                  (plp.md §F.2, wishlist.md §F.2, `[E-MOTION]`). Android's `card` default varies
                  with OS version and theme, so the push is named explicitly. `animationDuration`
                  is honoured on iOS only — Android runs the platform push at its own duration —
                  but the measured 200 ms travels as a token either way. */}
              <Stack.Screen
                name="category/[id]"
                options={{
                  headerShown: false,
                  animation: 'slide_from_right',
                  animationDuration: tokens.motion.routePush,
                }}
              />
              <Stack.Screen
                name="onboarding"
                options={{ headerShown: false, animation: 'fade' }}
              />
            </Stack>
            <OnboardingGate />
            <CartReconciliationHost />
            {/* One global cart-pill state machine; its view hides itself on /cart and
                through the whole onboarding flow. */}
            <CartPillHost />
          </BottomSheetModalProvider>
        </GestureHandlerRootView>
      </SafeAreaProvider>
    </QueryClientProvider>
  );
}
