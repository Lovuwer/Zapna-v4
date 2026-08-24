import { useCallback } from 'react';
import { ScrollView, View, useWindowDimensions } from 'react-native';
import { useQuery } from '@tanstack/react-query';
import { SafeAreaView } from 'react-native-safe-area-context';
import { useRouter } from 'expo-router';

import { hasCard, isSearchBar, type StateWidgetCtaValue } from '../../src/api/envelope';
import { getFeedErrorMessage, getPage, isStaleFeed } from '../../src/api/landing';
import { FeedCard } from '../../src/components/feed/FeedCard';
import { FeedErrorState } from '../../src/components/feed/FeedErrorState';
import { StaleFeedNotice } from '../../src/components/feed/StaleFeedNotice';
import { extractPageChrome } from '../../src/components/feed/pageConfig';
import { categoryGridLayout } from '../../src/components/home/categoryGridLayout';
import { homeFeedBottomPadding } from '../../src/components/home/homeFeedChrome';
import { useProductSheet } from '../../src/components/product/useProductSheet';
import { Skeleton } from '../../src/components/ui/Skeleton';
import { resolveCategoriesBodyState } from '../../src/features/categories/presentation';
import { resolveCtaDestination } from '../../src/lib/cta-navigation';
import { openProductSearch } from '../../src/lib/search-navigation';
import { useCartCroutonPresence } from '../../src/store/cartCroutonPresence';
import { tokens } from '../../src/theme/tokens';

/**
 * The `['page', <pageId>]` shape `categoriesQueryKey` established, with no location dimension:
 * the control plane composes this page from the catalogue, not from a pod.
 */
const DAILY_PICKS_QUERY_KEY = ['page', 'daily-picks'] as const;

/** The server sends `columns: 3` for every rail on this page (`buildCards`). */
const RAIL_COLUMNS = 3;

/**
 * Daily picks — the curated page behind the bottom bar's third option (F-036).
 *
 * It lives in `(tabs)` for one reason: the bar is the tab navigator's own `tabBar`, so a
 * destination outside the group unmounts it. The option used to point at a stack route, and
 * tapping "tab 3 of 3" took the app's permanent chrome off screen.
 *
 * Everything on it is server-composed — the masthead title, every rail heading and every price
 * string arrive as decoded fields (SYS-20: this screen sums, discounts and totals nothing). The
 * three body states are the ones its sibling tabs already have, drawn with the same components:
 * `FeedErrorState` on a failed fetch, `StaleFeedNotice` when the transport fell back to the
 * last-good envelope, and the server's own `NoItemWidget` when the control plane has no picks to
 * send. Emptiness is a card the server sends, never `cards.length === 0` drawn here.
 */
export default function DailyPicksScreen() {
  const router = useRouter();
  const { fontScale } = useWindowDimensions();
  const cartPillVisible = useCartCroutonPresence((state) => state.visible);
  const { openPdp, sheet: productSheet } = useProductSheet();
  const picks = useQuery({
    queryKey: DAILY_PICKS_QUERY_KEY,
    queryFn: ({ signal }) => getPage('daily-picks', undefined, false, undefined, signal),
  });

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

  const contentCards = picks.data
    ? extractPageChrome(picks.data.success).contentCards
    : [];
  // Same page shape as Categories — one masthead card, then either GridWidgets or a single
  // server state card — so the same resolver decides the body rather than a second copy of it.
  const bodyState = resolveCategoriesBodyState({
    isPending: picks.isPending,
    isError: picks.isError,
    cards: contentCards,
  });
  // Hoisted out of the scroll view, as on Categories: the page title is the word the user tapped
  // in the bar, and it should still be on screen after they scroll the rails.
  const masthead =
    contentCards[0]?.card !== undefined && isSearchBar(contentCards[0].card)
      ? contentCards[0]
      : undefined;
  const bodyCards = masthead ? contentCards.slice(1) : contentCards;

  return (
    <SafeAreaView className="flex-1 bg-surface" edges={['top']}>
      {bodyState === 'loading' && <DailyPicksSkeleton />}
      {bodyState === 'error' ? (
        <FeedErrorState
          message={getFeedErrorMessage(picks.error)}
          onRetry={() => {
            void picks.refetch();
          }}
        />
      ) : null}
      {bodyState === 'empty' ? <View className="flex-1" /> : null}
      {(bodyState === 'populated' || bodyState === 'server-state') && (
        <>
          {masthead ? (
            <FeedCard cardInfo={masthead} onStateCtaPress={handleCta} />
          ) : null}
          {isStaleFeed(picks.data) && <StaleFeedNotice />}
          {/* A ScrollView, not a virtualized list. The page is a handful of server-composed
              rails, and each rail is itself a horizontal gesture-handler FlatList — nesting
              those inside a vertical FlashList is the arrangement Home already avoids for the
              same reason. If the control plane ever grows this page past a screenful of rails,
              profile it first (`react-native-best-practices`: measure, then virtualize). */}
          <ScrollView
            showsVerticalScrollIndicator={false}
            contentContainerStyle={{
              paddingBottom: homeFeedBottomPadding(cartPillVisible, fontScale),
            }}
          >
            {bodyCards.map((cardInfo, index) => (
              <FeedCard
                key={`${hasCard(cardInfo) ? cardInfo.card.type_url : 'card-info-oneof'}:${index}`}
                cardInfo={cardInfo}
                onProductPress={openPdp}
                onStateCtaPress={handleCta}
              />
            ))}
          </ScrollView>
        </>
      )}
      {productSheet}
    </SafeAreaView>
  );
}

/**
 * First paint, shaped like what arrives: the masthead row, then a heading over a row of peeking
 * rail cards, twice. Sized off the same helpers the real widgets lay out with, so the page does
 * not reflow when the rails land — the F-064 lesson, applied to a fourth surface.
 */
function DailyPicksSkeleton() {
  const { width } = useWindowDimensions();
  const { tileWidth, columnGap } = categoryGridLayout(width, RAIL_COLUMNS);
  const duration = tokens.motion.categoriesShimmerLoop;

  return (
    <View
      className="flex-1"
      accessibilityElementsHidden
      importantForAccessibility="no-hide-descendants"
    >
      <View
        style={{
          minHeight: tokens.size.categoriesToolbarContent,
          paddingTop: tokens.space.categoriesToolbarTop,
          paddingBottom: tokens.space.categoriesToolbarBottom,
          paddingHorizontal: tokens.space.feedEdge,
          flexDirection: 'row',
          alignItems: 'center',
        }}
      >
        <Skeleton
          duration={duration}
          style={{
            width: tokens.media.categoriesSkeletonTitleWidth,
            height: tokens.size.categoriesSkeletonTitle,
          }}
        />
        <View style={{ flex: 1 }} />
        <Skeleton
          duration={duration}
          style={{
            width: tokens.size.categoriesToolbarAction,
            height: tokens.size.categoriesToolbarAction,
          }}
        />
      </View>

      {[0, 1].map((rail) => (
        <View key={rail}>
          <Skeleton
            duration={duration}
            style={{
              width: tokens.media.categoriesSkeletonSectionTitleWidth,
              height: tokens.size.categoriesSkeletonSectionTitle,
              marginTop: tokens.space.bannerTop,
              marginBottom: tokens.space.bannerContent,
              marginHorizontal: tokens.space.feedEdge,
            }}
          />
          <View
            style={{
              flexDirection: 'row',
              columnGap,
              paddingHorizontal: tokens.space.feedEdge,
            }}
          >
            {[0, 1, 2].map((card) => (
              <View
                key={card}
                style={{ width: tileWidth, gap: tokens.space.tileLabelGap }}
              >
                <Skeleton duration={duration} style={{ height: tileWidth }} />
                {[0, 1, 2, 3].map((row) => (
                  <Skeleton
                    key={row}
                    duration={duration}
                    style={{ height: tokens.type.body3.lh }}
                  />
                ))}
              </View>
            ))}
          </View>
        </View>
      ))}
    </View>
  );
}
