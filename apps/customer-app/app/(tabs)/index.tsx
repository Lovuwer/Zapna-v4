import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  AccessibilityInfo,
  Pressable,
  RefreshControl,
  Text,
  View,
  useWindowDimensions,
} from 'react-native';
import Animated, {
  Extrapolation,
  interpolate,
  runOnJS,
  useAnimatedScrollHandler,
  useAnimatedStyle,
  useSharedValue,
} from 'react-native-reanimated';
import { SafeAreaView, useSafeAreaInsets } from 'react-native-safe-area-context';
import { useRouter } from 'expo-router';
import { useIsFocused } from '@react-navigation/native';
import { StatusBar } from 'expo-status-bar';
import {
  hasCard,
  type HomeFeedEnvelope,
  type StateWidgetCtaValue,
} from '../../src/api/envelope';
import { getLanding, isStaleFeed } from '../../src/api/landing';
import { StaleFeedNotice } from '../../src/components/feed/StaleFeedNotice';
import { getSession, type Session } from '../../src/api/session';
import { canBrowseFeed, type UnserviceableBanner } from '../../src/api/serviceability';
import { FeedCard } from '../../src/components/feed/FeedCard';
import { extractPageChrome } from '../../src/components/feed/pageConfig';
import { applyPageConfigServiceability } from '../../src/components/feed/pageConfigController';
import { ClosedBanner } from '../../src/components/home/ClosedBanner';
import { HomeHeader, HomeHeaderCompact } from '../../src/components/home/HomeHeader';
import { categoryGridLayout } from '../../src/components/home/categoryGridLayout';
import {
  homeBackToTopBottom,
  homeFeedBottomPadding,
  homeSkeletonLayout,
} from '../../src/components/home/homeFeedChrome';
import { applyToolBarSla } from '../../src/components/home/homeMastheadController';
import {
  COLLAPSE_AT,
  COMPACT_REVEAL_DISTANCE,
  homeState,
  showsClosedBanner,
  showsFeed,
  unserviceableLines,
  type FeedStatus,
} from '../../src/components/home/homeState';
import {
  nextPlaceholderIndex,
  PLACEHOLDERS,
  SEARCH_PLACEHOLDER_CADENCE_MS,
} from '../../src/components/home/placeholders';
import { getHomeSkin } from '../../src/components/home/skins';
import { RAIL_CARD_WIDTH_RATIO } from '../../src/components/product/ProductRail';
import { useProductSheet } from '../../src/components/product/useProductSheet';
import { Skeleton } from '../../src/components/ui/Skeleton';
import { resolveCtaDestination } from '../../src/lib/cta-navigation';
import { openProductSearch } from '../../src/lib/search-navigation';
import { useSelectedAddress } from '../../src/store/addresses';
import { useBottomBar } from '../../src/store/bottomBar';
import { useCartCroutonPresence } from '../../src/store/cartCroutonPresence';
import { tokens } from '../../src/theme/tokens';

const BACK_TO_TOP_AT = COLLAPSE_AT * tokens.motion.backToTopThresholdMultiplier;

interface FeedData {
  feed: HomeFeedEnvelope;
}

export default function HomeScreen() {
  const router = useRouter();
  const { fontScale } = useWindowDimensions();
  const cartPillVisible = useCartCroutonPresence((state) => state.visible);
  const handleCta = useCallback(
    (cta: StateWidgetCtaValue) => {
      const destination = resolveCtaDestination(cta);
      if (destination === '/search') {
        openProductSearch(router);
      } else if (destination) {
        router.push(destination);
      }
    },
    [router],
  );
  const [status, setStatus] = useState<FeedStatus>('loading');
  const [session, setSession] = useState<Session | null>(null);
  const [sessionError, setSessionError] = useState(false);
  const [data, setData] = useState<FeedData | null>(null);
  const [refreshing, setRefreshing] = useState(false);
  // Quick-tab skin (W3-1): tapping a tab reskins the header/tiles and remounts content.
  const [activeIndex, setActiveIndex] = useState(0);
  // Memoised so the `?? []` fallback doesn't mint a new array each render and invalidate
  // every useCallback that depends on it.
  const tabs = useMemo(() => session?.tabs ?? [], [session]);
  const activeTab = tabs[activeIndex] ?? tabs[0];
  const skin = getHomeSkin(activeTab?.id ?? 'neutral');
  const scrollRef = useRef<Animated.ScrollView>(null);
  const scrollY = useSharedValue(0);
  // Sticky compact-header reveal (W3-9). `collapsedFlag` dedupes the JS state update
  // so the worklet only re-renders React when the bar actually toggles.
  const collapsedFlag = useSharedValue(0);
  const [collapsed, setCollapsed] = useState(false);
  const backToTopFlag = useSharedValue(0);
  const [backToTopVisible, setBackToTopVisible] = useState(false);
  const [searchPlaceholderIndex, setSearchPlaceholderIndex] = useState(0);
  const selectedAddress = useSelectedAddress();
  const lat = selectedAddress?.lat;
  const lng = selectedAddress?.lng;

  const { openPdp, sheet: productSheet } = useProductSheet();
  const chrome = useMemo(
    () => data ? extractPageChrome(data.feed.success) : null,
    [data]
  );
  const contentCards = chrome?.contentCards ?? [];
  const publishBottomBar = useBottomBar((value) => value.publish);

  useEffect(() => {
    if (!data) return;
    publishBottomBar(chrome?.bottomBars[0] ?? null);
  }, [chrome, data, publishBottomBar]);

  useEffect(() => {
    const id = setInterval(
      () =>
        setSearchPlaceholderIndex((index) =>
          nextPlaceholderIndex(index, PLACEHOLDERS.length)
        ),
      SEARCH_PLACEHOLDER_CADENCE_MS
    );
    return () => clearInterval(id);
  }, []);

  // Only the newest load may write state. Tabs now return DIFFERENT feeds, so a slow
  // response for the tab you just left can no longer be allowed to land on top of the tab
  // you switched to — previously every tab served the same feed, which hid this entirely.
  const loadSeq = useRef(0);
  const sessionSeq = useRef(0);

  // Takes the tab id explicitly rather than reading `activeIndex`: onTabPress calls
  // setActiveIndex then load(), and setActiveIndex is async, so reading state here would
  // fetch the PREVIOUS tab's feed on every switch — a bug that looks correct on tab 0.
  const load = useCallback((tabId: string, onComplete?: () => void) => {
    if (lat === undefined || lng === undefined) {
      setStatus('error');
      onComplete?.();
      return () => {
        loadSeq.current += 1;
      };
    }
    setStatus('loading');
    const seq = ++loadSeq.current;
    const current = () => seq === loadSeq.current;
    (async () => {
      try {
        const feed = await getLanding(tabId, { lat, lng });
        if (!current()) return;
        setData({ feed });
        setStatus('ready');
      } catch {
        // The transport may use only this location's exact last-good cache. With neither a
        // response nor that cache, fail closed into the retry card.
        if (!current()) return;
        setStatus('error');
      } finally {
        if (current()) onComplete?.();
      }
    })();
    // Unmount invalidates every in-flight load.
    return () => {
      loadSeq.current += 1;
    };
  }, [lat, lng]);

  // Serviceability is a function of coordinates, so it is resolved for the pin the user
  // actually selected — never a constant. Changing the address changes `lat`/`lng`, which
  // re-creates `loadSession` and re-runs the effect below; `sessionSeq` keeps the slower of
  // the two answers from landing on top of the newer one.
  const loadSession = useCallback(() => {
    // Invalidate the previous coordinate's feed immediately. Waiting until the new session
    // resolves would leave a window where the old request could republish stale chrome/data.
    loadSeq.current += 1;
    // No pin, no verdict. Pending is the safe direction: SYS-17 A4 forbids painting a
    // serviceable feed from a location we have not resolved.
    if (lat === undefined || lng === undefined) {
      setSession(null);
      setData(null);
      setStatus('loading');
      return;
    }
    setSessionError(false);
    // SYS-17 A4-stale: the previous verdict was resolved for the previous coordinates, so
    // it is dropped here rather than carried across the change.
    setSession(null);
    setData(null);
    setStatus('loading');
    const seq = ++sessionSeq.current;
    void getSession(lat, lng)
      .then((nextSession) => {
        if (seq !== sessionSeq.current) return;
        setSession(nextSession);
        const firstTab = nextSession.tabs[0];
        // A non-browsable verdict has no feed to fetch; the block renders instead. The
        // browse boundary is SYS-17's own predicate, never a comparison written here.
        if (canBrowseFeed(nextSession.serviceability.serviceabilityStatus) && firstTab) {
          setActiveIndex(0);
          load(firstTab.id);
        }
      })
      .catch(() => {
        if (seq !== sessionSeq.current) return;
        setSessionError(true);
      });
  }, [lat, lng, load]);

  useEffect(() => {
    loadSession();
    return () => {
      sessionSeq.current += 1;
      loadSeq.current += 1;
    };
  }, [loadSession]);

  // Skin-switch (motion.md Â§8): recolor is the plain re-render; content hard-cuts to a
  // loading state and remounts (scroll snaps back to 0), then network-fills.
  const onTabPress = useCallback(
    (index: number) => {
      const tab = tabs[index];
      if (!tab || index === activeIndex) return;
      setActiveIndex(index);
      scrollRef.current?.scrollTo({ y: 0, animated: false });
      scrollY.value = 0;
      collapsedFlag.value = 0;
      backToTopFlag.value = 0;
      setCollapsed(false);
      setBackToTopVisible(false);
      setRefreshing(false);
      // Pass the NEW id directly — setActiveIndex above has not applied yet.
      load(tab.id);
    },
    [activeIndex, tabs, load, scrollY, collapsedFlag, backToTopFlag]
  );

  const onRefresh = useCallback(() => {
    if (!activeTab) return;
    setRefreshing(true);
    load(activeTab.id, () => setRefreshing(false));
  }, [activeTab, load]);

  const scrollHandler = useAnimatedScrollHandler({
    onScroll: (e) => {
      scrollY.value = e.contentOffset.y;
      const next = e.contentOffset.y > COLLAPSE_AT + COMPACT_REVEAL_DISTANCE ? 1 : 0;
      if (next !== collapsedFlag.value) {
        collapsedFlag.value = next;
        runOnJS(setCollapsed)(next === 1);
      }
      const nextBackToTop = e.contentOffset.y > BACK_TO_TOP_AT ? 1 : 0;
      if (nextBackToTop !== backToTopFlag.value) {
        backToTopFlag.value = nextBackToTop;
        runOnJS(setBackToTopVisible)(nextBackToTop === 1);
      }
    },
  });

  const compactStyle = useAnimatedStyle(() => ({
    opacity: interpolate(scrollY.value, [COLLAPSE_AT, COLLAPSE_AT + COMPACT_REVEAL_DISTANCE], [0, 1], Extrapolation.CLAMP),
    transform: [
      {
        translateY: interpolate(
          scrollY.value,
          [COLLAPSE_AT, COLLAPSE_AT + COMPACT_REVEAL_DISTANCE],
          [-8, 0],
          Extrapolation.CLAMP
        ),
      },
    ],
  }));
  const backToTopStyle = useAnimatedStyle(() => ({
    opacity: interpolate(
      scrollY.value,
      [BACK_TO_TOP_AT - tokens.motion.backToTopFadeDistance, BACK_TO_TOP_AT],
      [0, 1],
      Extrapolation.CLAMP
    ),
  }));

  const insets = useSafeAreaInsets();

  const serviceability = useMemo(
    () =>
      applyPageConfigServiceability(
        session?.serviceability ?? null,
        chrome?.pageConfigs ?? [],
        chrome?.pageConfigOccurrences ?? 0
      ),
    [chrome, session]
  );
  const mastheadSla = useMemo(
    () =>
      applyToolBarSla(
        serviceability?.sla ?? null,
        chrome?.toolBars ?? [],
        chrome?.toolBarOccurrences ?? 0
      ),
    [chrome, serviceability]
  );
  // Exactly one state, and every status maps to one — including INVALID and anything the
  // client cannot interpret (SYS-17 B2). The mapping itself lives in `homeState`, which
  // asks SYS-17's own predicates rather than comparing statuses here (home.md §6.C.10).
  const state = homeState({ serviceability, feed: status, refreshing });

  // Only the expanded header puts the chrome field under the status bar; the white compact
  // bar and the white error/unserviceable states take it back. Rendered rather than called:
  // an imperative `setStatusBarStyle` inside `useFocusEffect` is a one-shot that the root
  // layout's own `<StatusBar>` wins on a cold start, and dark glyphs on `chrome` are 1.4:1.
  // `expo-status-bar` resolves by last-mounted, and gating on focus stops light glyphs
  // leaking onto the white sibling tabs.
  const focused = useIsFocused();
  const lightStatusBar = focused && !collapsed && !sessionError && state !== 'unserviceable';
  const statusBar = <StatusBar style={lightStatusBar ? 'light' : 'dark'} />;

  if (sessionError) {
    return (
      <SafeAreaView className="flex-1 bg-surface" edges={['top']}>
        {statusBar}
        <ErrorState onRetry={loadSession} />
      </SafeAreaView>
    );
  }

  if (state === 'unserviceable') {
    return (
      <>
        {statusBar}
        <UnserviceableState
          banner={serviceability?.banner ?? null}
          onChangeAddress={() => router.push('/onboarding/location')}
        />
      </>
    );
  }

  return (
    // The header's colour field runs under the status bar, so the safe-area band carries it
    // too; the scroll view stays white so the feed reads as a sheet laid on top of it.
    <SafeAreaView className="flex-1" style={{ backgroundColor: skin.headerBg }} edges={['top']}>
      {statusBar}
      <Animated.ScrollView
        ref={scrollRef}
        showsVerticalScrollIndicator={false}
        style={{ backgroundColor: tokens.color.surface }}
        contentContainerStyle={{
          paddingBottom: homeFeedBottomPadding(cartPillVisible, fontScale),
        }}
        scrollEventThrottle={16}
        onScroll={scrollHandler}
        refreshControl={
          <RefreshControl
            refreshing={refreshing}
            onRefresh={onRefresh}
            tintColor={tokens.color.primary}
            colors={[tokens.color.primary]}
          />
        }
      >
        <HomeHeader
          skin={skin}
          sla={mastheadSla}
          tabs={tabs}
          activeIndex={activeIndex}
          onTabPress={onTabPress}
          searchPlaceholderIndex={searchPlaceholderIndex}
        />

        {/* SYS-17 B2: a SIBLING of the feed, not a wrapper. It occupies a fixed child slot
            here, so entering or leaving the degraded state adds or removes this node and
            leaves the scroll view and the cards after it mounted. */}
        {showsClosedBanner(serviceability) && <ClosedBanner banner={serviceability?.banner ?? null} />}

        {/* F-072. The transport serves the last-good envelope when the control plane is
            unreachable, which is the right call — but a failed pull-to-refresh then looked
            exactly like a successful one. Same slot discipline as the banner above. */}
        {showsFeed(state) && isStaleFeed(data?.feed) && <StaleFeedNotice />}

        {state === 'loading' && <HomeBodySkeleton />}
        {state === 'error' && <ErrorState onRetry={() => activeTab && load(activeTab.id)} />}
        {showsFeed(state) &&
          data &&
          contentCards.map((cardInfo, index) => (
            <FeedCard
              key={`${hasCard(cardInfo) ? cardInfo.card.type_url : 'card-info-oneof'}-${index}`}
              cardInfo={cardInfo}
              tileBg={skin.tileBg}
              onProductPress={openPdp}
              onStateCtaPress={handleCta}
            />
          ))}
      </Animated.ScrollView>

      {/* Sticky compact header (home.md §3.3): the full Home chrome is replaced above
          COLLAPSE_AT by a light bar carrying the Zapna wordmark and a search glyph, held
          fixed while the feed scrolls underneath. */}
      <Animated.View
        pointerEvents={showsFeed(state) && collapsed ? 'auto' : 'none'}
        accessibilityElementsHidden={!collapsed}
        importantForAccessibility={collapsed ? 'auto' : 'no-hide-descendants'}
        style={[
          {
            position: 'absolute',
            top: 0,
            left: 0,
            right: 0,
            // Absolute overlay sits at the very top, so it must clear the status bar
            // itself (unlike the in-flow full header) — pad by the top inset and fill
            // that band with the same surface so it reads as one bar.
            paddingTop: insets.top,
            backgroundColor: tokens.color.surface,
          },
          compactStyle,
        ]}
      >
        <HomeHeaderCompact />
      </Animated.View>

      <Animated.View
        pointerEvents={showsFeed(state) && backToTopVisible ? 'auto' : 'none'}
        accessibilityElementsHidden={!backToTopVisible}
        importantForAccessibility={backToTopVisible ? 'auto' : 'no-hide-descendants'}
        style={[
          {
            position: 'absolute',
            right: tokens.space.feedEdge,
            bottom: homeBackToTopBottom(
              insets.bottom,
              cartPillVisible,
              fontScale
            ),
          },
          backToTopStyle,
        ]}
      >
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Back to top"
          onPress={() => scrollRef.current?.scrollTo({ y: 0, animated: true })}
          className="items-center justify-center"
          style={{
            minHeight: tokens.size.control,
            paddingHorizontal: tokens.space.feedEdge,
            borderRadius: tokens.radius.pill,
            backgroundColor: tokens.color.chrome,
            // F-039 — flat, it read as a dark chip belonging to whatever card it happened to be
            // over. It is the only control that floats above the feed, so it is the only one that
            // needs a shadow to say so. Same shadow the bottom bar casts, pointing the other way.
            shadowColor: tokens.color.chrome,
            shadowOpacity: tokens.opacity.bottomBarShadow,
            shadowRadius: tokens.size.homeBottomBarShadowRadius,
            shadowOffset: { width: 0, height: tokens.space.homeBackToTopShadowOffset },
            elevation: tokens.elevation.floatingPill,
          }}
        >
          <Text
            className="font-figSemi"
            style={{
              fontSize: tokens.type.body2.size,
              lineHeight: tokens.type.body2.lh,
              color: tokens.color.surface,
            }}
          >
            Back to top
          </Text>
        </Pressable>
      </Animated.View>

      {productSheet}
    </SafeAreaView>
  );
}

/**
 * The non-orderable block: SYS-17's NON_SERVICEABLE verdict, plus INVALID and anything the
 * client cannot interpret (SYS-17 A3/A4).
 *
 * Every word is server-authored (home.md §6.C.9). The INVALID verdict may carry no banner at
 * all, and a blocking screen with no copy is not acceptable, so `unserviceableLines` keeps a
 * last-resort string — reachable only when the server supplied nothing.
 */
function UnserviceableState({
  banner,
  onChangeAddress,
}: {
  banner: UnserviceableBanner | null;
  onChangeAddress: () => void;
}) {
  const [headline, ...rest] = unserviceableLines(banner);
  const announcement = [headline, ...rest].join('. ');

  // The alert role alone is not reliably announced when a view mounts after an async load,
  // so announce the transition explicitly as well — with the server's copy, not a constant.
  useEffect(() => {
    AccessibilityInfo.announceForAccessibility(announcement);
  }, [announcement]);

  return (
    <SafeAreaView className="flex-1 bg-surface" edges={['top']}>
      <View
        accessible
        accessibilityRole="alert"
        accessibilityLiveRegion="polite"
        accessibilityLabel={announcement}
        style={{
          flex: 1,
          alignItems: 'center',
          justifyContent: 'center',
          paddingHorizontal: tokens.space.screenHorizontal,
        }}
      >
        <Text
          className="font-figSemi text-center"
          numberOfLines={3}
          style={{
            color: tokens.color.inkMax,
            fontSize: tokens.type.title.size,
            lineHeight: tokens.type.title.lh,
            letterSpacing: tokens.type.title.ls,
          }}
        >
          {headline}
        </Text>
        {rest.map((line) => (
          <Text
            key={line}
            className="font-fig text-center"
            // Operator strings are unbounded on the wire (SYS-17 B2); bound them here.
            numberOfLines={3}
            style={{
              marginTop: tokens.space.stateGap,
              color: tokens.color.inkMuted,
              fontSize: tokens.type.body2.size,
              lineHeight: tokens.type.body2.lh,
              letterSpacing: tokens.type.body2.ls,
            }}
          >
            {line}
          </Text>
        ))}
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Change delivery address"
          onPress={onChangeAddress}
          className="bg-primary rounded-btn px-8"
          style={{ marginTop: tokens.size.control / 2, height: tokens.size.cta, justifyContent: 'center' }}
        >
          <Text
            className="font-figBold text-onPrimary text-center"
            style={{ fontSize: tokens.type.cta.size, letterSpacing: tokens.type.cta.ls }}
          >
            Change delivery address
          </Text>
        </Pressable>
      </View>
    </SafeAreaView>
  );
}

/**
 * First-paint placeholder for the server feed (F-064, geometry half).
 *
 * It used to draw a heading, a row of four 72 dp squares, then twice a heading and three
 * 160 dp cards — none of which Home renders. What actually arrives is the tabbed product rail
 * (heading, a tinted band of picker chips, heading, a row of peeking rail cards each carrying
 * four text rows beneath) followed by the store-tile row, so the page visibly reflowed the
 * instant content landed: the exact jolt a skeleton exists to prevent. The blocks below trace
 * that, sized by `homeSkeletonLayout` off the same constants the widgets lay out with.
 *
 * It cannot be pixel-exact against a server-driven feed and does not try to be — it matches the
 * *shape* that arrives, so nothing jumps a row when it does.
 */
function HomeBodySkeleton() {
  const { width } = useWindowDimensions();
  const { cardWidth, chipWidth } = homeSkeletonLayout(width, RAIL_CARD_WIDTH_RATIO);
  const { tileWidth, columnGap } = categoryGridLayout(width, 4);
  const heading = tokens.type.subheading.lh;
  const textRow = tokens.type.body3.lh;

  return (
    <View style={{ paddingTop: tokens.space.stateGap }}>
      {/* Tabbed rail: heading, the tinted picker-chip band, then the inner heading. */}
      <Skeleton
        style={{
          height: heading,
          width: chipWidth,
          marginTop: tokens.space.bannerTop,
          marginHorizontal: tokens.space.feedEdge,
        }}
      />
      <View
        style={{
          flexDirection: 'row',
          gap: tokens.space.gridColumnGap,
          marginTop: tokens.space.gridColumnGap,
          paddingVertical: tokens.space.gridColumnGap,
          paddingHorizontal: tokens.space.feedEdge,
          backgroundColor: tokens.color.grouped,
        }}
      >
        {[0, 1, 2].map((chip) => (
          <Skeleton key={chip} style={{ width: chipWidth, height: tokens.size.control }} />
        ))}
      </View>
      <Skeleton
        style={{
          height: heading,
          width: chipWidth,
          marginTop: tokens.space.gridRowGap,
          marginHorizontal: tokens.space.feedEdge,
        }}
      />

      {/* Rail cards: a square packshot with the four text rows the real card grows. */}
      <View
        style={{
          flexDirection: 'row',
          gap: tokens.space.gridColumnGap,
          marginTop: tokens.space.gridColumnGap,
          paddingHorizontal: tokens.space.feedEdge,
        }}
      >
        {[0, 1, 2, 3].map((card) => (
          <View key={card} style={{ width: cardWidth, gap: tokens.space.cartTextGap * 2 }}>
            <Skeleton style={{ width: cardWidth, height: cardWidth }} />
            {[0, 1, 2, 3].map((row) => (
              <Skeleton key={row} style={{ height: textRow }} />
            ))}
          </View>
        ))}
      </View>

      {/* Store tiles. */}
      <Skeleton
        style={{
          height: heading,
          width: chipWidth,
          marginTop: tokens.space.bannerTop,
          marginHorizontal: tokens.space.feedEdge,
        }}
      />
      <View
        style={{
          flexDirection: 'row',
          columnGap,
          marginTop: tokens.space.gridColumnGap,
          paddingHorizontal: tokens.space.feedEdge,
        }}
      >
        {[0, 1, 2, 3].map((tile) => (
          <View key={tile} style={{ width: tileWidth, gap: tokens.space.tileLabelGap }}>
            <Skeleton style={{ width: tileWidth, height: tileWidth }} />
            <Skeleton style={{ height: textRow }} />
          </View>
        ))}
      </View>
    </View>
  );
}

function ErrorState({ onRetry }: { onRetry: () => void }) {
  return (
    <View className="items-center justify-center px-8" style={{ paddingVertical: 80 }}>
      <Text className="font-figSemi text-ink text-lg text-center">Something went wrong</Text>
      <Text className="font-fig text-ink2 text-sm text-center mt-2">
        We couldn’t load your feed. Please try again.
      </Text>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel="Retry"
        onPress={onRetry}
        className="bg-primary rounded-btn px-8 py-3 mt-5"
      >
        <Text className="font-figBold text-onPrimary text-base">Retry</Text>
      </Pressable>
    </View>
  );
}
