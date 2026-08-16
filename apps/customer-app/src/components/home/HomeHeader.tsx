import { useEffect, type ComponentProps } from 'react';
import { Pressable, ScrollView, Text, View } from 'react-native';
import Animated, {
  Easing,
  useAnimatedStyle,
  useReducedMotion,
  useSharedValue,
  withSequence,
  withTiming,
} from 'react-native-reanimated';
import { Ionicons } from '@expo/vector-icons';
import { useRouter, type Href } from 'expo-router';
import { semanticFonts, tokens } from '../../theme/tokens';
import { BRAND } from '../../brand';
import { hapticTap } from '../../lib/haptics';
import { deliveryPromiseLabel } from '../../lib/deliverySlots';
import { useSelectedAddressDisplay } from '../../store/addresses';
import { useCart } from '../../store/cart';
import type { Sla } from '../../api/serviceability';
import type { Tab } from '../../api/session';
import { SEARCH_ROUTE } from './homeState';
import type { HomeSkin } from './skins';
import { SearchBar } from './SearchBar';

type IoniconName = ComponentProps<typeof Ionicons>['name'];

const TAB_PITCH = 70; // center-to-center spacing
const INDICATOR_W = 64;
const TAB_GLYPH = 26;
// home.md H1: we keep OUR 72 dp icon+label strip rather than the reference's [M] 129.9048.
const ROW_H = tokens.size.homeTabStrip;
const STRIP_PAD = tokens.space.feedEdge;
const SLIDE = { duration: 133, easing: Easing.out(Easing.ease) } as const; // motion.md §8

interface QuickTabsProps {
  tabs: Tab[];
  activeIndex: number;
  accent: string;
  onTabPress: (index: number) => void;
}

/**
 * Icon tab-strip with a white "folder-tab" active indicator (W3-1). Each tab is a
 * ~26 dp Ionicons glyph over a 12 sp label at ~70 dp pitch; the active tab shows a
 * filled glyph + bold label. The folder indicator slides ~133 ms ease-out and
 * briefly stretches while travelling (motion.md §8); the theme recolor itself is a
 * plain re-render (a near-instant cut), not a tween.
 *
 * The indicator is an OUTLINE, not a fill: it leaves the colour field showing through and
 * draws a hairline up its left/top/right, open at the bottom. Its bottom edge is the
 * header's bottom edge, so the notch opens straight into the white feed sheet below and
 * the tab reads as cut out of the strip rather than as a chip floating on it.
 */
function QuickTabs({ tabs, activeIndex, accent, onTabPress }: QuickTabsProps) {
  const pos = useSharedValue(activeIndex);
  const stretch = useSharedValue(1);
  // §6.C.12: reduced motion bypasses §4 row 3 — the indicator cuts to the new tab.
  const reduceMotion = useReducedMotion();

  useEffect(() => {
    if (reduceMotion) {
      pos.value = activeIndex;
      return;
    }
    pos.value = withTiming(activeIndex, SLIDE);
    stretch.value = withSequence(
      withTiming(1.18, { duration: 66, easing: Easing.out(Easing.ease) }),
      withTiming(1, { duration: 67, easing: Easing.out(Easing.ease) })
    );
  }, [activeIndex, pos, reduceMotion, stretch]);

  const indicatorStyle = useAnimatedStyle(() => ({
    transform: [
      { translateX: pos.value * TAB_PITCH + (TAB_PITCH - INDICATOR_W) / 2 },
      { scaleX: stretch.value },
    ],
  }));

  return (
    <ScrollView
      horizontal
      showsHorizontalScrollIndicator={false}
      contentContainerStyle={{ paddingHorizontal: STRIP_PAD }}
    >
      <View style={{ flexDirection: 'row', position: 'relative' }}>
        <Animated.View
          pointerEvents="none"
          style={[
            {
              position: 'absolute',
              top: 0,
              left: 0,
              width: INDICATOR_W,
              // Exactly the row: the ScrollView clips its content box, so anything taller is
              // cut and the notch stops short of the sheet instead of opening into it.
              height: ROW_H,
              borderTopLeftRadius: tokens.radius.btn,
              borderTopRightRadius: tokens.radius.btn,
              // The accent, not the on-colour white: this is the active-state marker, and
              // it is the one place on the chrome field where the brand colour lands.
              borderColor: tokens.color.primary,
              borderWidth: tokens.size.hairline,
              borderBottomWidth: 0,
            },
            indicatorStyle,
          ]}
        />
        {tabs.map((tab, i) => {
          const active = i === activeIndex;
          return (
            <Pressable
              key={tab.id}
              accessibilityRole="tab"
              accessibilityState={{ selected: active }}
              accessibilityLabel={tab.label}
              onPress={() => {
                hapticTap();
                onTabPress(i);
              }}
              style={{ width: TAB_PITCH, height: ROW_H, alignItems: 'center', justifyContent: 'center' }}
            >
              <Ionicons
                name={(active ? tab.icon : `${tab.icon}-outline`) as IoniconName}
                size={TAB_GLYPH}
                color={accent}
              />
              <Text
                numberOfLines={1}
                style={{
                  marginTop: 4,
                  // Every tab is the one on-colour foreground: the state cue is the filled
                  // vs outline glyph and the label weight, exactly as in the reference —
                  // a dimmed second tint would only muddy the field.
                  fontSize: tokens.type.overline.size,
                  fontFamily: active ? semanticFonts.bold : semanticFonts.regular,
                  color: accent,
                }}
              >
                {tab.label}
              </Text>
            </Pressable>
          );
        })}
      </View>
    </ScrollView>
  );
}

interface HomeHeaderProps {
  skin: HomeSkin;
  tabs: Tab[];
  activeIndex: number;
  onTabPress: (index: number) => void;
  searchPlaceholderIndex: number;
}

/**
 * Home header: the SYS-17 delivery estimate over the selected address, an avatar on the
 * right, a SearchBar, and the icon quick-tab strip below — all on ONE colour field, so the
 * ETA reads as a headline and the search + tabs read as a group sitting on it. Every skin
 * carries the identical field (skins.ts), so this is not a per-tab reskin.
 *
 * `sla` is passed down rather than fetched here: Home owns the session, and giving the
 * header its own serviceability dependency would let the two disagree about the location.
 */
export function HomeHeader({
  skin,
  sla,
  tabs,
  activeIndex,
  onTabPress,
  searchPlaceholderIndex,
}: HomeHeaderProps & { sla: Sla | null }) {
  const address = useSelectedAddressDisplay();
  const slot = useCart((state) => state.slot);
  const router = useRouter();

  // Scheduled delivery reuses the existing headline exactly as-is. The selected slot is already
  // a finished display string; before selection, the server prompt remains the fallback.
  const primary = deliveryPromiseLabel(slot, sla?.text);

  return (
    // No bottom padding: the tab strip's own bottom edge has to BE the header's bottom
    // edge, or the folder indicator cannot meet the feed sheet.
    <View style={{ backgroundColor: skin.headerBg }}>
      <View
        testID="home-address-bar"
        className="flex-row items-center justify-between"
        style={{
          height: tokens.size.homeAddressBar,
          paddingHorizontal: tokens.space.feedEdge,
        }}
      >
        <Pressable
          className="flex-1 pr-3"
          accessibilityRole="button"
          accessibilityLabel="Change delivery address"
          onPress={() => {
            hapticTap();
            router.push({ pathname: '/onboarding/location', params: { from: 'home' } });
          }}
        >
          {/* No glyph and no chevron on this line: the ETA is a statement, not a control,
              and anything beside it turns the headline into a row of widgets. */}
          <Text
            className="font-figBold text-2xl"
            numberOfLines={1}
            style={{ color: skin.accent }}
          >
            {primary}
          </Text>
          {/* The chevron belongs here — the address is the thing this Pressable changes. */}
          <View className="flex-row items-center">
            <Text
              className="font-fig text-sm"
              numberOfLines={1}
              style={{ flexShrink: 1, color: skin.accent }}
            >
              {address.line}
            </Text>
            <Ionicons
              name="chevron-down"
              size={18}
              color={skin.accent}
              style={{ marginLeft: 2 }}
            />
          </View>
        </Pressable>

        <Pressable
          testID="golden-customer-open-account"
          onPress={() => {
            hapticTap();
            router.push('/account' as Href);
          }}
          accessibilityRole="button"
          accessibilityLabel="My account"
          className="items-center justify-center rounded-full"
          // Inverted against the chrome field: a dark disc on near-black is invisible, so
          // the disc takes the on-colour foreground and the glyph takes the field.
          style={{ width: 40, height: 40, backgroundColor: skin.accent }}
        >
          <Ionicons name="person" size={20} color={skin.headerBg} />
        </Pressable>
      </View>

      <SearchAndTabs
        skin={skin}
        tabs={tabs}
        activeIndex={activeIndex}
        onTabPress={onTabPress}
        searchPlaceholderIndex={searchPlaceholderIndex}
      />
    </View>
  );
}

/** The pinned portion of the header: search row + quick-tab strip on the skin bg. */
function SearchAndTabs({
  skin,
  tabs,
  activeIndex,
  onTabPress,
  searchPlaceholderIndex,
}: HomeHeaderProps) {
  return (
    <>
      <View className="px-4 mt-3">
        <SearchBar placeholderIndex={searchPlaceholderIndex} />
      </View>

      <View className="mt-3">
        <QuickTabs tabs={tabs} activeIndex={activeIndex} accent={skin.accent} onTabPress={onTabPress} />
      </View>
    </>
  );
}

/**
 * Sticky compact header revealed at `COLLAPSE_AT` (home.md §3.3 / H5 / §6.B): a light
 * surface carrying the dark Zapna wordmark left, a search glyph right, and a bottom
 * divider, inside a `[P]` 56 dp bar. Rendered as a fixed absolute overlay by the Home
 * screen, so it holds still while the feed scrolls underneath.
 *
 * It replaces the full Home chrome rather than mirroring it: the search field and the
 * quick-tab strip belong to the expanded header, and the reveal is the whole point of the
 * variant. The reveal mechanism and its animation are unchanged (§4 row 1).
 */
export function HomeHeaderCompact() {
  const router = useRouter();

  return (
    <View
      testID="home-compact-header"
      className="flex-row items-center justify-between"
      style={{
        height: tokens.size.homeCompactHeader,
        paddingHorizontal: tokens.space.feedEdge,
        backgroundColor: tokens.color.surface,
        borderBottomWidth: tokens.size.hairline,
        borderBottomColor: tokens.color.divider,
      }}
    >
      <Text
        accessibilityRole="header"
        style={{
          fontFamily: 'GilroyBold', // the Zapna wordmark, as everywhere else in the app
          color: tokens.color.inkMax,
          fontSize: tokens.type.title.size,
          lineHeight: tokens.type.title.lh,
          letterSpacing: tokens.type.title.ls,
        }}
      >
        {BRAND.appName}
      </Text>

      <Pressable
        accessibilityRole="button"
        accessibilityLabel="Search products"
        onPress={() => {
          hapticTap();
          router.push(SEARCH_ROUTE as Href);
        }}
        className="items-center justify-center"
        // §6.C.11: the glyph is 22 dp, the target is the full 44 dp control.
        style={{ width: tokens.size.control, height: tokens.size.control, marginRight: -tokens.space.touchTargetInset }}
      >
        <Ionicons name="search" size={22} color={tokens.color.inkMax} />
      </Pressable>
    </View>
  );
}
