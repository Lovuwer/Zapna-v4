import { useCallback, useEffect, useRef, useState } from 'react';
import {
  BackHandler,
  Linking,
  ScrollView,
  Share,
  StyleSheet,
  Text,
  View,
} from 'react-native';
import { LinearGradient } from 'expo-linear-gradient';
import { useFocusEffect, useLocalSearchParams, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import Animated, {
  cancelAnimation,
  Easing,
  FadeIn,
  FadeInDown,
  useAnimatedStyle,
  useReducedMotion,
  useSharedValue,
  withRepeat,
  withTiming,
} from 'react-native-reanimated';
import {
  AddressActionSheet,
  type AddressActionSheetHandle,
} from '../../src/components/onboarding/location/AddressActionSheet';
import { AddressCard } from '../../src/components/onboarding/location/AddressCard';
import { AddressRow } from '../../src/components/onboarding/location/AddressRow';
import { LocationHeader } from '../../src/components/onboarding/location/LocationHeader';
import { Crosshair, PlusSquare } from '../../src/components/onboarding/icons';
import { PickLocationArt } from '../../src/components/illustrations';
import { OutlinedChip } from '../../src/components/onboarding/OutlinedChip';
import { SearchField } from '../../src/components/onboarding/SearchField';
import { SectionLabel } from '../../src/components/onboarding/SectionLabel';
import { TextButton } from '../../src/components/onboarding/TextButton';
import { ToggleRow, type ToggleRowHandle } from '../../src/components/onboarding/ToggleRow';
import { BRAND } from '../../src/brand';
import { consumePendingPlaceSelection } from '../../src/features/address/placeSearch';
import { addressLine } from '../../src/lib/addressBook';
import { hapticSelect, hapticTick } from '../../src/lib/haptics';
import { currentFix, useLocationPermission } from '../../src/lib/locationPermission';
import { useAddresses } from '../../src/store/addresses';
import { useOnboarding } from '../../src/store/onboarding';
import { tokens } from '../../src/theme/tokens';

/** Long enough for the badge to land on the tapped row before the route changes. */
const SELECT_SETTLE_MS = 260;

/** Entrance: 220 ms rise, 40 ms apart, in reading order. */
const STAGGER_MS = 40;

/**
 * F-009/F-014/F-015. STATE A used to explain nothing: no reason for the toggle when
 * untouched, a bare shake when declined, and — when blocked — copy ("to see nearby
 * addresses") that framed the app's only exit as a convenience. It is no longer the only
 * exit (F-012), so the copy now names the alternative instead of overstating the gate,
 * and "Location is off for Zapna" — ambiguous between the device service and this app's
 * permission — is replaced with the one it actually means.
 */
const NOTICE_COPY = {
  idle: `Location lets ${BRAND.appName} put addresses near you first.`,
  denied: 'No problem — search for your area above, or add an address by hand.',
  blocked: `${BRAND.appName} doesn’t have permission to use your location. Turn it on in Settings for nearby suggestions, or add an address by hand.`,
} as const;

/**
 * The crosshair while the fake fix is in flight (§5B.6). The shared glyph is composed, not
 * redrawn — it pulses inside a fixed 20 dp box so the chip's layout never breathes with it.
 */
function LocatingCrosshair({ active }: { active: boolean }) {
  const pulse = useSharedValue(0);

  useEffect(() => {
    if (active) {
      pulse.value = withRepeat(
        withTiming(1, { duration: 450, easing: Easing.inOut(Easing.quad) }),
        -1,
        true
      );
    } else {
      cancelAnimation(pulse);
      pulse.value = withTiming(0, { duration: 200 });
    }
    return () => cancelAnimation(pulse);
  }, [active, pulse]);

  const style = useAnimatedStyle(() => ({
    transform: [{ scale: 1 + pulse.value * 0.18 }],
    opacity: 1 - pulse.value * 0.65,
  }));

  return (
    <View style={{ width: 20, height: 20, alignItems: 'center', justifyContent: 'center' }}>
      <Animated.View style={style}>
        <Crosshair size={20} />
      </Animated.View>
    </View>
  );
}

export default function LocationScreen() {
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const reduceMotion = useReducedMotion();
  // Dual-use: pushed from Home ("Home ▾") to change address after onboarding. In that
  // mode the screen is backable and picking an address returns instead of advancing.
  const { from } = useLocalSearchParams<{ from?: string }>();
  const manage = from === 'home' || from === 'cart';

  const granted = useOnboarding((s) => s.locationGranted);
  const grantLocation = useOnboarding((s) => s.grantLocation);
  const addresses = useAddresses((s) => s.addresses);
  const selectedId = useAddresses((s) => s.selectedId);
  const select = useAddresses((s) => s.select);
  const remove = useAddresses((s) => s.remove);
  const requestPermission = useLocationPermission();

  const [pending, setPending] = useState(false);
  /**
   * F-014/F-015: `denied` used to produce a ±3 dp shake and nothing else — on a control
   * the user's own thumb is covering — so a declined permission read as a broken button.
   * Both refusals now say what happened and what the user can do instead.
   */
  const [notice, setNotice] = useState<'denied' | 'blocked' | null>(null);
  const [locating, setLocating] = useState(false);
  const [toggleOn, setToggleOn] = useState(granted);
  // STATE B is gated on the collapse finishing, not on the store flag, so the turn-on row
  // gets its 200 ms exit before the chips and cards arrive.
  const [populated] = useState(
    granted && addresses.length > 0,
  );

  const toggleRef = useRef<ToggleRowHandle>(null);
  const sheetRef = useRef<AddressActionSheetHandle>(null);
  const settleTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const collapse = useSharedValue(granted ? 0 : 1);

  // F-010: this screen used to be a hard dead end — no arrow, and an unconditional blocker
  // that swallowed back, so a mistyped phone number could only be fixed by force-quitting.
  // Back now returns to whatever pushed us (OTP, whose "Edit mobile number" reaches phone),
  // and the arrow says so. The blocker survives only for a cold entry straight onto this
  // route, where there is genuinely nothing to pop.
  // Scoped to focus: the old effect stayed registered under map and place-search and ate
  // their back presses too (F-025a).
  const canLeave = router.canGoBack();
  useFocusEffect(
    useCallback(() => {
      if (canLeave) return;
      const sub = BackHandler.addEventListener('hardwareBackPress', () => true);
      return () => sub.remove();
    }, [canLeave])
  );

  useEffect(
    () => () => {
      if (settleTimer.current) clearTimeout(settleTimer.current);
      cancelAnimation(collapse);
    },
    [collapse]
  );

  const rise = (order: number) =>
    reduceMotion
      ? FadeIn.duration(220).delay(order * STAGGER_MS)
      : FadeInDown.duration(220)
          .delay(order * STAGGER_MS)
          .easing(Easing.out(Easing.cubic))
          .withInitialValues({ transform: [{ translateY: 8 }] });

  const collapseStyle = useAnimatedStyle(() => ({
    height: collapse.value * tokens.size.control,
    marginBottom: collapse.value * 12,
    opacity: collapse.value,
  }));

  /**
   * The STATE A artwork leaves on the same 200 ms track the turn-on row folds on. Without it the
   * art simply absorbs the 56 dp the row gives up — drifting 28 dp down over the collapse and then
   * vanishing when the branch swaps. Fading it out instead makes the grant read as one exit.
   */
  const promptArtStyle = useAnimatedStyle(() => ({ opacity: collapse.value }));

  /**
   * The clipping box the turn-on row folds into. It bleeds 4 dp either side (and pads the
   * row back to 16 → 368) so `overflow: hidden` clips the collapse without also clipping
   * the row's ±3 dp deny shake.
   */
  const collapseBox = {
    marginTop: 12,
    marginHorizontal: -4,
    paddingHorizontal: 4,
    overflow: 'hidden',
  } as const;

  const onTurnOnLocation = async () => {
    if (pending) return;
    hapticTick();
    setPending(true); // blocks a double-fire; the row does NOT go indeterminate
    const outcome = await requestPermission();

    // Both refusals hand the screen straight back, so the row has to be tappable again.
    if (outcome === 'blocked') {
      setPending(false);
      setNotice('blocked');
      return;
    }
    if (outcome === 'denied') {
      setPending(false);
      setNotice('denied');
      toggleRef.current?.shake();
      return;
    }

    // Permission is already ON here — the fix below only proves it. Saying so now, rather than
    // after the fix, is what keeps the ≤3 s wait from reading as a dead screen: the OS dim is
    // gone by this point (§5B.5's "no indicator" only covers the window it is up), so a row
    // still claiming OFF is both untrue and inert. `pending` rides through the fix for the
    // same reason — the row is on its way out, not offering a second tap that would re-run
    // the whole grant.
    setToggleOn(true);
    // The device fix only proves the grant is real — the address book is the fixture.
    try {
      const fix = await currentFix();
      grantLocation();
      setPending(false);
      router.push({
        pathname: '/onboarding/map',
        params: {
          mode: 'confirm',
          lat: String(fix.lat),
          lng: String(fix.lng),
          ...(from ? { from } : {}),
        },
      });
    } catch {
      setToggleOn(false);
      setPending(false);
      setNotice('denied');
    }
  };

  // Onboarding advances to notifications; shopping entries return to their caller.
  const leaveAfterPick = useCallback(() => {
    hapticSelect();
    settleTimer.current = setTimeout(
      () => {
        if (from === 'cart') {
          router.dismissTo('/cart?addressReady=1');
        } else if (manage) {
          router.back();
        } else {
          router.push('/onboarding/notifications');
        }
      },
      SELECT_SETTLE_MS
    );
  }, [from, manage, router]);

  const onPickAddress = (id: string) => {
    select(id);
    leaveAfterPick();
  };

  /** The map picker, optionally opened *on* a place instead of at the world centre. */
  const mapHref = useCallback(
    (mode: 'new' | 'confirm', point?: { lat: number; lng: number }) => ({
      pathname: '/onboarding/map' as const,
      params: {
        mode,
        ...(from ? { from } : {}),
        ...(point
          ? { lat: String(point.lat), lng: String(point.lng) }
          : {}),
      },
    }),
    [from]
  );

  // F-013: `query` was declared and read nowhere — the field accepted text, grew a working
  // clear button and produced nothing. The `place-search` route was already built and had
  // exactly one caller (the map's own bar); this is the caller a user actually tries. The
  // field is now the same read-only trigger the map uses, and the pick it hands back opens
  // the map on that place. That is also the permission-free way past this screen (F-012).
  useFocusEffect(
    useCallback(() => {
      const picked = consumePendingPlaceSelection();
      if (picked) {
        router.push(
          mapHref('new', { lat: picked.latitude, lng: picked.longitude }),
        );
      }
    }, [mapHref, router])
  );

  const onUseCurrentLocation = async () => {
    if (locating) return;
    setLocating(true);
    let fix;
    try {
      fix = await currentFix();
    } catch {
      setLocating(false);
      setNotice('denied');
      return;
    }
    setLocating(false);
    // F-020: the fix used to be awaited and then dropped on the floor, so the map booted
    // at the world centre, zoomed out, showing the pink "zoom in" warning with no confirm
    // button — the one thing this chip is named for was the one thing that did not happen.
    router.push(mapHref('confirm', fix));
  };

  return (
    <View className="flex-1" testID="golden-customer-location-screen">
      <StatusBar style="dark" />
      {/* Fixed behind the scroll content — a scrolling gradient would drift the white
          band off the header and instantly read as wrong. */}
      <LinearGradient
        colors={[tokens.color.surface, tokens.color.surface, tokens.color.grouped]}
        locations={[0, 0.09, 0.28]}
        style={StyleSheet.absoluteFill}
      />

      <LocationHeader title="Select Your Location" backable={canLeave} onBack={() => router.back()} />

      <ScrollView
        className="flex-1"
        contentContainerStyle={{
          paddingHorizontal: 16,
          paddingBottom: insets.bottom + 24,
          // F-009: only STATE A stretches to the viewport, so the art below has a void to be
          // centred in. STATE B already overflows and is left exactly as it was.
          flexGrow: populated ? undefined : 1,
        }}
        keyboardShouldPersistTaps="handled"
        showsVerticalScrollIndicator={false}
      >
        <Animated.View entering={rise(0)}>
          <SearchField
            readOnly
            placeholder="Search an area or address"
            onPress={() =>
              router.push({
                pathname: '/onboarding/place-search',
                params: { mode: 'new', ...(from ? { from } : {}) },
              })
            }
          />
        </Animated.View>

        {!populated ? (
          <Animated.View entering={rise(1)} style={{ flexGrow: 1 }}>
            <Animated.View style={[collapseBox, collapseStyle]}>
              <ToggleRow
                ref={toggleRef}
                testID="golden-customer-location-permission"
                label="Turn on Location"
                value={toggleOn}
                disabled={pending}
                onPress={onTurnOnLocation}
              />
            </Animated.View>

            <View className="flex-row items-start" style={{ marginTop: 4 }}>
              <Text
                className="font-fig flex-1"
                style={{
                  fontSize: tokens.type.body2.size,
                  lineHeight: tokens.type.body2.lh,
                  color: tokens.color.inkMuted,
                  includeFontPadding: false,
                }}
              >
                {NOTICE_COPY[notice ?? 'idle']}
              </Text>
              {notice === 'blocked' ? (
                <TextButton label="Settings" onPress={() => Linking.openSettings()} />
              ) : null}
            </View>

            {/* F-012: the only affordance on this screen used to be the permission toggle,
                so "Don't allow" left a user with no route forward, backward or sideways.
                The address book is a fixture — location is not load-bearing — so entering
                one by hand is a first-class path, not a fallback. */}
            <OutlinedChip
              icon={<PlusSquare size={20} />}
              label="Add New Address"
              testID="golden-customer-add-new-address"
              onPress={() => router.push(mapHref('new'))}
              style={{ marginTop: 12 }}
            />

            {/* F-009. What is left of this screen once the controls are placed was ~63% of the
                viewport of nothing — the one screen in an otherwise fully art-directed flow with
                no illustration and no brand on it. The pin carries the same bolt the login
                lockup does. It is decorative: the notice above is what says why the toggle is
                there, so nothing here is announced, and the block is inert to touch. */}
            <Animated.View
              style={[
                {
                  flexGrow: 1,
                  alignItems: 'center',
                  justifyContent: 'center',
                  paddingVertical: 24,
                },
                promptArtStyle,
              ]}
              pointerEvents="none"
            >
              <PickLocationArt width={tokens.size.locationPromptArt} />
            </Animated.View>
          </Animated.View>
        ) : (
          <>
            <Animated.View
              className="flex-row"
              entering={rise(1)}
              style={{ marginTop: 12, gap: 8 }}
            >
              <OutlinedChip
                flex={0.53}
                icon={<LocatingCrosshair active={locating} />}
                label="Use Current Location"
                onPress={onUseCurrentLocation}
              />
              <OutlinedChip
                flex={0.47}
                icon={<PlusSquare size={20} />}
                label="Add New Address"
                onPress={() => router.push(mapHref('new'))}
              />
            </Animated.View>

            {addresses.length > 0 ? (
              <Animated.View entering={rise(2)}>
                <SectionLabel>SAVED ADDRESSES</SectionLabel>
                <AddressCard>
                  {addresses.map((a, i) => (
                    <AddressRow
                      key={a.id}
                      kind={a.type}
                      distance="Saved"
                      label={a.saveAs}
                      address={addressLine(a)}
                      selected={a.id === selectedId}
                      first={i === 0}
                      last={i === addresses.length - 1}
                      onPress={() => onPickAddress(a.id)}
                      onKebab={() => sheetRef.current?.present(a)}
                    />
                  ))}
                </AddressCard>
              </Animated.View>
            ) : null}
          </>
        )}
      </ScrollView>

      <AddressActionSheet
        ref={sheetRef}
        onEdit={(a) => {
          select(a.id);
          // Editing a saved address opens the map on that address's own pin, not on the
          // world centre — same F-020 cascade, same fix.
          router.push(mapHref('confirm', a));
        }}
        onShare={(a) => {
          void Share.share({ message: `${a.saveAs}: ${addressLine(a)}` });
        }}
        onDelete={(a) => remove(a.id)}
      />
    </View>
  );
}
