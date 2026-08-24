// Preserved donor source. Push onboarding is deferred and this file is not an Expo route.
import { useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useEffect, useRef, useState } from 'react';
import { BackHandler, View } from 'react-native';
import Animated, {
  cancelAnimation,
  Easing,
  runOnJS,
  useAnimatedStyle,
  useReducedMotion,
  useSharedValue,
  withDelay,
  withRepeat,
  withSpring,
  withTiming,
} from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { NotifyArt, type NotifyArtHandle } from '../../src/components/onboarding/notifications/NotifyArt';
import { PrimaryButton } from '../../src/components/onboarding/PrimaryButton';
import { TextButton } from '../../src/components/onboarding/TextButton';
import {
  getNotificationPermission,
  openAppSettings,
  requestNotificationPermission,
} from '../../src/lib/notifications';
import { useOnboarding } from '../../src/store/onboarding';
import { tokens } from '../../src/theme/tokens';

/**
 * Notification priming (blueprint §5D) — the last step of onboarding. A poster, not a
 * form: 20 dp gutters, the courier holding a bell that rings when we ask, and ~68 dp of
 * air under "Not Now".
 *
 * The screen only exists to make the OS dialog make sense. It skips itself silently
 * whenever there is no dialog to prime for (already granted, Android < 33, unsupported,
 * or already answered) — and it must never flash while it works that out.
 */
const EASE_OUT = Easing.out(Easing.cubic);

/** F-032. `marginTop: 8` + `height: 48` — the 56 dp the primary CTA jumped when "Not Now" left. */
const NOT_NOW_GAP = 8;
const NOT_NOW_HEIGHT = 48;
/** The screen's own exit duration, reused rather than a second number invented for one collapse. */
const NOT_NOW_COLLAPSE_MS = 180;

/** `checking` renders nothing but white; the content mounts once we know we're needed. */
type Phase = 'checking' | 'ask' | 'settings' | 'declined';

export default function NotificationsScreen() {
  const insets = useSafeAreaInsets();
  const router = useRouter();
  const reduce = useReducedMotion();
  const art = useRef<NotifyArtHandle>(null);
  const leaving = useRef(false);

  const [phase, setPhase] = useState<Phase>('checking');
  const [busy, setBusy] = useState(false);
  const declined = phase === 'declined';

  const headline = useSharedValue(0);
  const subtitle = useSharedValue(0);
  const artFade = useSharedValue(0);
  const artSpring = useSharedValue(0);
  const cta = useSharedValue(0);
  const notNow = useSharedValue(0);
  const float = useSharedValue(0);
  const exit = useSharedValue(0);
  /** 0 = "Not Now" occupies its row, 1 = the row is gone. See `NOT_NOW_GAP`. */
  const notNowCollapse = useSharedValue(0);

  /** Onboarding is over. No animation — used by the mount gate, which must not flash. */
  const leave = useCallback(() => {
    if (leaving.current) return;
    leaving.current = true;
    useOnboarding.getState().complete();
    router.replace('/(tabs)');
  }, [router]);

  /** The animated exit: the whole screen lifts 8 dp and fades, then hands over. */
  const finish = useCallback(() => {
    if (leaving.current) return;
    cancelAnimation(float);
    exit.value = withTiming(
      1,
      { duration: reduce ? 120 : 180, easing: Easing.in(Easing.quad) },
      (done) => {
        if (done) runOnJS(leave)();
      }
    );
  }, [exit, float, leave, reduce]);

  // Mount gate. We are needed only when a dialog is still on the table — i.e. the
  // permission is `denied` (ask again) or `blocked` (send them to Settings instead).
  useEffect(() => {
    let alive = true;
    void (async () => {
      if (useOnboarding.getState().notifPrimingSeen) {
        leave();
        return;
      }
      const status = await getNotificationPermission();
      if (!alive) return;
      if (status === 'denied') setPhase('ask');
      else if (status === 'blocked') setPhase('settings');
      else leave(); // granted | unsupported — nothing to prime for
    })();
    return () => {
      alive = false;
    };
  }, [leave]);

  // Hardware back is "Not Now" *without* the flag: backing out is not a decision.
  useEffect(() => {
    const sub = BackHandler.addEventListener('hardwareBackPress', () => {
      finish();
      return true;
    });
    return () => sub.remove();
  }, [finish]);

  // Entrance, once the gate has let us through.
  useEffect(() => {
    if (phase === 'checking') return;

    if (reduce) {
      // Fades only: no springs, no ring, no float.
      headline.value = withTiming(1, { duration: 150 });
      subtitle.value = withTiming(1, { duration: 150 });
      artFade.value = withTiming(1, { duration: 150 });
      artSpring.value = 1;
      cta.value = withTiming(1, { duration: 150 });
      notNow.value = withTiming(1, { duration: 150 });
      return;
    }

    headline.value = withDelay(40, withTiming(1, { duration: 320, easing: EASE_OUT }));
    subtitle.value = withDelay(100, withTiming(1, { duration: 320, easing: EASE_OUT }));
    artFade.value = withDelay(140, withTiming(1, { duration: 200, easing: Easing.linear }));
    artSpring.value = withDelay(
      140,
      withSpring(1, { damping: 12, stiffness: 140, mass: 0.9 })
    );
    cta.value = withDelay(220, withTiming(1, { duration: 380, easing: EASE_OUT }));
    // "Not Now" trails the CTA by 80 ms so it lands last.
    notNow.value = withDelay(300, withTiming(1, { duration: 380, easing: EASE_OUT }));
    // Idle float — the only thing still moving after ~1.4 s.
    float.value = withDelay(
      1400,
      withRepeat(withTiming(1, { duration: 1300, easing: Easing.inOut(Easing.sin) }), -1, true)
    );

    return () => {
      cancelAnimation(float);
    };
  }, [phase, reduce, headline, subtitle, artFade, artSpring, cta, notNow, float]);

  const onTurnOn = useCallback(() => {
    if (busy) return;
    if (declined) {
      useOnboarding.getState().markNotifSeen();
      finish();
      return;
    }
    art.current?.ring(); // rings behind the system scrim, and again on the way back
    if (phase === 'settings') {
      void openAppSettings();
      useOnboarding.getState().markNotifSeen();
      finish();
      return;
    }
    setBusy(true);
    cancelAnimation(float); // nothing mid-flight when the dialog dismisses
    void (async () => {
      const outcome = await requestNotificationPermission();
      if (outcome === 'denied' || outcome === 'blocked') {
        setBusy(false);
        setPhase('declined');
        // F-032. Collapse the "Not Now" row rather than unmounting it, so the CTA above rides
        // the 56 dp down instead of jumping it in a single frame.
        notNowCollapse.value = withTiming(1, {
          duration: reduce ? 0 : NOT_NOW_COLLAPSE_MS,
          easing: EASE_OUT,
        });
        return;
      }
      useOnboarding.getState().markNotifSeen();
      finish();
    })();
  }, [busy, declined, phase, float, finish, notNowCollapse, reduce]);

  const onNotNow = useCallback(() => {
    if (busy) return;
    useOnboarding.getState().markNotifSeen();
    finish();
  }, [busy, finish]);

  const rootStyle = useAnimatedStyle(() => ({
    opacity: 1 - exit.value,
    transform: [{ translateY: reduce ? 0 : -8 * exit.value }],
  }));
  const headlineStyle = useAnimatedStyle(() => ({
    opacity: headline.value,
    transform: [{ translateY: reduce ? 0 : 12 * (1 - headline.value) }],
  }));
  const subtitleStyle = useAnimatedStyle(() => ({
    opacity: subtitle.value,
    transform: [{ translateY: reduce ? 0 : 12 * (1 - subtitle.value) }],
  }));
  const artStyle = useAnimatedStyle(() => ({
    opacity: artFade.value,
    transform: [
      { translateY: 24 * (1 - artSpring.value) - 6 * float.value },
      { scale: 0.86 + 0.14 * artSpring.value },
    ],
  }));
  const ctaStyle = useAnimatedStyle(() => ({
    opacity: cta.value,
    transform: [{ translateY: reduce ? 0 : 28 * (1 - cta.value) }],
  }));
  /**
   * F-032. Declining was the one state change on this screen with no motion at all: "Not Now"
   * was a bare `declined ? null : …`, so it vanished between frames and the primary CTA snapped
   * 56 dp down into the hole it left. Collapsing the row's own height instead carries the CTA
   * with it — an explicit shared-height animation on the UI thread, which is what Fabric wants
   * (a `LayoutAnimation` stutters, and an `exiting` prop would fight the `opacity` this same
   * style already drives). Reduced motion collapses it in one frame rather than not at all.
   */
  const notNowStyle = useAnimatedStyle(() => ({
    opacity: notNow.value * (1 - notNowCollapse.value),
    height: NOT_NOW_HEIGHT * (1 - notNowCollapse.value),
    marginTop: NOT_NOW_GAP * (1 - notNowCollapse.value),
    transform: [{ translateY: reduce ? 0 : 28 * (1 - notNow.value) }],
  }));

  return (
    <Animated.View
      className="flex-1 bg-surface"
      style={[
        {
          paddingHorizontal: 20,
          paddingTop: insets.top + 58,
          paddingBottom: insets.bottom + 50,
        },
        rootStyle,
      ]}
    >
      <StatusBar style="dark" />
      {phase === 'checking' ? null : (
        <>
          {/* Wraps naturally after "order" at 344 dp — never hard-break it. */}
          <Animated.Text
            className="font-figBold text-inkMax"
            style={[
              {
                fontSize: tokens.type.headline.size,
                lineHeight: tokens.type.headline.lh,
                letterSpacing: tokens.type.headline.ls,
                includeFontPadding: false,
              },
              headlineStyle,
            ]}
          >
            {declined ? 'Notifications are off' : 'Get updates on your order status'}
          </Animated.Text>

          <Animated.Text
            accessibilityLiveRegion="polite"
            className="font-fig text-inkMuted"
            style={[
              {
                marginTop: 8,
                fontSize: tokens.type.subtitle.size,
                lineHeight: tokens.type.subtitle.lh,
                letterSpacing: tokens.type.subtitle.ls,
                includeFontPadding: false,
              },
              subtitleStyle,
            ]}
          >
            {declined
              ? 'You may miss live order status updates. You can turn notifications on later in Settings.'
              : 'Allow push notifications to get real-time updates on your order status.'}
          </Animated.Text>

          <Animated.View
            className="flex-1 items-center justify-center"
            style={[{ paddingTop: 8 }, artStyle]}
          >
            {/* F-033. Two separate reasons the declared 288 x 372 frame never happened. `flex: 1`
                and `aspectRatio` were asking for different heights on the same axis and growth won
                (528 dp measured). Replacing it with `flexShrink` still gave 480 dp, because Yoga
                resolves the ratio against the *unclamped* `width: '100%'` — 371 dp of gutter-to-
                gutter, not the 288 `maxWidth` allows — and 371 x 372/288 is 479. Stating the width
                as the number the art was drawn at removes both: the ratio has an absolute to work
                from, `maxWidth: '100%'` still guards a screen narrower than the frame, and
                `flexShrink` is what "gracefully shrinking on short screens" actually compiles to. */}
            <View style={{ flexShrink: 1, width: 288, maxWidth: '100%', aspectRatio: 288 / 372 }}>
              <NotifyArt ref={art} />
            </View>
          </Animated.View>

          <Animated.View style={ctaStyle}>
            <PrimaryButton
              label={
                declined
                  ? 'Continue without notifications'
                  : phase === 'settings'
                    ? 'Open Settings'
                    : // F-031. Plural. The subtitle directly above says "push notifications", the
                    // declined CTA says "Continue without notifications", and the OS dialog this
                    // button summons says "notifications" — the singular was only ever a fidelity
                    // to the reference's typo, and it is the one string on the screen set in 18 dp
                    // bold. Zapna's copy is Zapna's; the blueprint line that asked for the typo has
                    // been updated rather than left to reinstate it.
                    'Turn on Notifications'
              }
              onPress={onTurnOn}
              busy={busy}
              testID="notif-cta"
            />
          </Animated.View>

          {/* 344 x 48 hit area for ~62 x 12 of ink. Stays mounted once declined so the row
              can collapse under the CTA instead of teleporting it; `overflow: hidden` keeps
              the label inside the shrinking box, and the node leaves the accessibility tree
              the moment the decision is made rather than when the animation lands. */}
          <Animated.View
            style={[{ overflow: 'hidden' }, notNowStyle]}
            pointerEvents={busy || declined ? 'none' : 'auto'}
            accessibilityElementsHidden={declined}
            importantForAccessibility={declined ? 'no-hide-descendants' : 'auto'}
          >
            <TextButton label="Not Now" onPress={onNotNow} style={{ height: NOT_NOW_HEIGHT, alignSelf: 'stretch' }} />
          </Animated.View>
        </>
      )}
    </Animated.View>
  );
}
