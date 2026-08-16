import { useCallback } from 'react';
import { View } from 'react-native';
import { FlashList } from '@shopify/flash-list';
import { useQuery } from '@tanstack/react-query';
import { SafeAreaView } from 'react-native-safe-area-context';
import { useRouter } from 'expo-router';

import {
  isGridWidget,
  isSearchBar,
  type CardInfo,
  type StateWidgetCtaValue,
} from '../../src/api/envelope';
import { getFeedErrorMessage, getPage } from '../../src/api/landing';
import { CategoriesBrandFooter } from '../../src/components/categories/CategoriesBrandFooter';
import { FeedCard } from '../../src/components/feed/FeedCard';
import { FeedErrorState } from '../../src/components/feed/FeedErrorState';
import { extractPageChrome } from '../../src/components/feed/pageConfig';
import { Skeleton } from '../../src/components/ui/Skeleton';
import { resolveCategoriesBodyState } from '../../src/features/categories/presentation';
import { categoriesQueryKey } from '../../src/features/categories/query';
import { resolveCtaDestination } from '../../src/lib/cta-navigation';
import { openProductSearch } from '../../src/lib/search-navigation';
import { useSelectedAddress } from '../../src/store/addresses';
import { tokens } from '../../src/theme/tokens';

function categoryCardKey({ card }: CardInfo, index: number) {
  if (!card) return `card-info-oneof:${index}`;
  if (isGridWidget(card)) {
    return `${card.type_url}:${card.value.analytics.context}:${card.value.analytics.position}:${card.value.analytics.object_value}`;
  }
  return `${card.type_url}:${index}`;
}

function categoryCardType({ card }: CardInfo) {
  if (!card) return 'card-info-oneof';
  if (!isGridWidget(card)) return card.type_url;
  return card.value.grid_elements?.info_with_style.type_url ?? card.type_url;
}

export default function CategoriesScreen() {
  const router = useRouter();
  const selectedAddress = useSelectedAddress();
  const location = selectedAddress
    ? { lat: selectedAddress.lat, lng: selectedAddress.lng }
    : undefined;
  const categories = useQuery({
    queryKey: categoriesQueryKey(location),
    enabled: location !== undefined,
    queryFn: ({ signal }) => getPage('categories', undefined, false, location, signal),
  });
  const contentCards = categories.data
    ? extractPageChrome(categories.data.success).contentCards
    : [];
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
  const renderCard = useCallback(
    ({ item }: { item: CardInfo }) => (
      <FeedCard cardInfo={item} onStateCtaPress={handleCta} />
    ),
    [handleCta],
  );
  // Pinning card 0 with `stickyHeaderIndices` left the masthead in the tree twice at identical
  // coordinates — the pinned copy on top of the in-list original — so a screen reader arriving on
  // the tab read "Categories, Search, Categories, Search" with two focusable Search buttons
  // stacked on one point. An index-0 sticky header never scrolls away anyway, so hoisting it out
  // of the list is the same pixels with one node.
  const masthead =
    contentCards[0]?.card !== undefined && isSearchBar(contentCards[0].card)
      ? contentCards[0]
      : undefined;
  const listCards = masthead ? contentCards.slice(1) : contentCards;
  const bodyState = resolveCategoriesBodyState({
    isPending: categories.isPending,
    isError: categories.isError,
    cards: contentCards,
  });

  return (
    <SafeAreaView className="flex-1 bg-surface" edges={['top']}>
      {bodyState === 'loading' && <CategoriesSkeleton />}
      {bodyState === 'error' ? (
        <FeedErrorState
          message={getFeedErrorMessage(categories.error)}
          onRetry={() => {
            void categories.refetch();
          }}
        />
      ) : null}
      {bodyState === 'empty' ? <View className="flex-1" /> : null}
      {(bodyState === 'populated' || bodyState === 'server-state') && (
        <>
          {masthead ? (
            <FeedCard cardInfo={masthead} onStateCtaPress={handleCta} />
          ) : null}
          <FlashList
            data={listCards}
            keyExtractor={categoryCardKey}
            getItemType={categoryCardType}
            showsVerticalScrollIndicator={false}
            contentContainerStyle={{
              paddingBottom:
                tokens.size.categoriesDeliveryNudge +
                tokens.space.screenHorizontal,
            }}
            renderItem={renderCard}
            ListFooterComponent={
              bodyState === 'populated' ? CategoriesBrandFooter : undefined
            }
          />
        </>
      )}
    </SafeAreaView>
  );
}

function CategoriesSkeleton() {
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

      <View
        style={{
          marginTop: tokens.space.categoriesSectionTop,
          paddingHorizontal: tokens.space.feedEdge,
        }}
      >
        <Skeleton
          duration={duration}
          style={{
            width: tokens.media.categoriesSkeletonSectionTitleWidth,
            height: tokens.size.categoriesSkeletonSectionTitle,
            marginBottom: tokens.space.gridRowGap,
          }}
        />
        {[0, 1].map((row) => (
          <View
            key={row}
            style={{
              flexDirection: 'row',
              gap: tokens.space.gridColumnGap,
              marginTop: row === 0 ? 0 : tokens.space.gridRowGap,
            }}
          >
            {[0, 1, 2, 3].map((item) => (
              <View key={item} style={{ flex: 1 }}>
                <Skeleton
                  duration={duration}
                  style={{ height: tokens.size.categoriesCategoryImage }}
                />
                <Skeleton
                  duration={duration}
                  style={{
                    height: tokens.type.body3.lh,
                    marginTop: tokens.space.tileLabelGap,
                  }}
                />
              </View>
            ))}
          </View>
        ))}
      </View>
    </View>
  );
}
