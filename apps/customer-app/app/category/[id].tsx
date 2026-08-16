import { useCallback, useEffect, useRef, useState } from 'react';
import { Pressable, Text, View, type LayoutChangeEvent } from 'react-native';
import { FlashList } from '@shopify/flash-list';
import { SafeAreaView } from 'react-native-safe-area-context';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { Ionicons } from '@expo/vector-icons';
import { hasCard, isNoItemWidget, type HomeFeedEnvelope } from '../../src/api/envelope';
import { getPage } from '../../src/api/landing';
import { resolveCtaDestination } from '../../src/lib/cta-navigation';
import { FeedCard } from '../../src/components/feed/FeedCard';
import { FilterPills, type SortOption } from '../../src/components/plp/FilterPills';
import { SubcatSidebar, SIDEBAR_WIDTH } from '../../src/components/plp/SubcatSidebar';
import { ProductCard } from '../../src/components/product/ProductCard';
import {
  productGridCardWidth,
  productGridColumnOffset,
} from '../../src/components/product/ProductGrid';
import { useProductSheet } from '../../src/components/product/useProductSheet';
import { Skeleton } from '../../src/components/ui/Skeleton';
import {
  categoryListColumnCount,
  categoryListItems,
  categoryPageId,
  isEmptyCategoryPage,
} from '../../src/lib/categoryPage';
import { hapticTap } from '../../src/lib/haptics';
import { openProductSearch } from '../../src/lib/search-navigation';
import { tokens } from '../../src/theme/tokens';

export default function CategoryScreen() {
  const { id, sub } = useLocalSearchParams<{ id: string; sub?: string }>();
  const router = useRouter();
  const { openPdp, sheet: productSheet } = useProductSheet();

  const [feed, setFeed] = useState<HomeFeedEnvelope | null>(null);
  const [selectedSubId, setSelectedSubId] = useState<string | null>(sub ? sub : null);
  const [sort, setSort] = useState<SortOption | null>(null);
  const [priceDrop, setPriceDrop] = useState(false);
  const [failed, setFailed] = useState(false);
  const [listWidth, setListWidth] = useState(0);
  const seq = useRef(0);

  // One /page fetch carries the title, rail, facets and grid (plp.md §5). Keep the previous
  // envelope on screen during sidebar/sort refetches; only the newest request may land.
  const load = useCallback(() => {
    const current = ++seq.current;
    setFailed(false);
    void getPage(categoryPageId(id, selectedSubId), sort ?? undefined, priceDrop)
      .then((nextFeed) => {
        if (current === seq.current) setFeed(nextFeed);
      })
      .catch(() => {
        if (current === seq.current) setFailed(true);
      });
  }, [id, selectedSubId, sort, priceDrop]);

  useEffect(() => {
    load();
  }, [load]);

  useEffect(
    () => () => {
      seq.current += 1;
    },
    []
  );

  const empty = feed ? isEmptyCategoryPage(feed) : false;
  const listItems = feed ? categoryListItems(feed) : [];
  const listColumns = categoryListColumnCount(listItems);
  const onListLayout = ({ nativeEvent }: LayoutChangeEvent) =>
    setListWidth(nativeEvent.layout.width);

  return (
    <SafeAreaView className="flex-1 bg-surface" edges={['top']}>
      {/* F-049: this bar and the Categories masthead are one tap apart and used to disagree on
          every measurement a header is made of — 24.8 dp title against 28 dp, a search glyph
          5 dp higher, a different bar height — for two screens with the same job. It now runs on
          the Categories toolbar's own tokens (`categoriesToolbar*`, `type.headline`); the back
          arrow is the only intended difference, because this one is a pushed route. */}
      <View
        className="flex-row items-center"
        style={{
          gap: tokens.space.plpGridColumnGap,
          minHeight: tokens.size.categoriesToolbarContent,
          paddingTop: tokens.space.categoriesToolbarTop,
          paddingBottom: tokens.space.categoriesToolbarBottom,
          paddingLeft: tokens.space.feedEdge,
          paddingRight: tokens.space.feedEdge,
        }}
      >
        <Pressable onPress={() => router.back()} hitSlop={tokens.hitSlop.icon20} accessibilityLabel="Go back">
          <Ionicons name="arrow-back" size={tokens.size.plpHeaderIcon} color={tokens.color.ink} />
        </Pressable>
        <Text
          className="flex-1 font-figBold text-ink"
          style={{
            fontSize: tokens.type.headline.size,
            lineHeight: tokens.type.headline.lh,
            letterSpacing: tokens.type.headline.ls,
            includeFontPadding: false,
          }}
          numberOfLines={1}
        >
          {feed?.success.title ?? 'Category'}
        </Text>
        <Pressable
          onPress={() => {
            hapticTap();
            openProductSearch(router);
          }}
          hitSlop={tokens.hitSlop.icon20}
          accessibilityRole="button"
          accessibilityLabel="Search"
        >
          <Ionicons name="search" size={tokens.size.plpHeaderIcon} color={tokens.color.ink} />
        </Pressable>
      </View>

      {!feed && !failed && <PlpSkeleton />}
      {!feed && failed && <ErrorState onRetry={load} />}
      {feed && (
        <View className="flex-1 flex-row">
          <SubcatSidebar
            entries={feed.success.rail ?? []}
            selectedSubId={selectedSubId}
            onSelect={setSelectedSubId}
          />
          <View className="flex-1" onLayout={onListLayout}>
            {/* No chips over an empty grid: the server drops the facets with the products. */}
            {feed.success.facets?.length ? (
              <FilterPills
                facets={feed.success.facets}
                sort={sort}
                onSortChange={setSort}
                priceDrop={priceDrop}
                onPriceDropChange={setPriceDrop}
              />
            ) : null}
            {/* A failed refetch keeps the previous grid — unless there is nothing to keep. */}
            {failed && empty ? (
              <ErrorState onRetry={load} />
            ) : listWidth > 0 ? (
              <FlashList
                key={`category-grid-${listColumns}`}
                data={listItems}
                numColumns={listColumns}
                keyExtractor={(item) => item.key}
                getItemType={(item) => item.kind}
                overrideItemLayout={(layout, item) => {
                  layout.span =
                    item.kind === 'card' ? listColumns : listColumns / item.columns;
                }}
                showsVerticalScrollIndicator={false}
                contentContainerStyle={{
                  paddingTop: tokens.space.plpBodyTop,
                  paddingBottom: tokens.space.plpBodyBottom,
                }}
                renderItem={({ item }) => {
                  if (item.kind === 'card') {
                    // The server's empty state ships a real CTA. An unresolvable action passes no
                    // handler, which is what disables it in `ServerCta` — the Reorder contract.
                    const destination =
                      hasCard(item.cardInfo) && isNoItemWidget(item.cardInfo.card)
                        ? resolveCtaDestination(item.cardInfo.card.value.cta)
                        : null;
                    return (
                      <FeedCard
                        cardInfo={item.cardInfo}
                        onProductPress={openPdp}
                        onStateCtaPress={destination ? () => router.push(destination) : undefined}
                      />
                    );
                  }

                  const columnOffset = productGridColumnOffset(
                    item.columnIndex,
                    item.columns
                  );

                  return (
                    <View
                      style={{
                        marginLeft: columnOffset,
                        marginBottom: tokens.space.gridRowGap,
                      }}
                    >
                      <ProductCard
                        product={item.product}
                        width={productGridCardWidth(listWidth, item.columns)}
                        onPress={openPdp}
                      />
                    </View>
                  );
                }}
                /* No local empty state. plp.md §E.3 forbade one until a category returned a
                   native one, and now it does: `NoItemWidget` with the `empty-category` art,
                   the same template Reorder and Wishlist use. A second local voice would be
                   a third empty state on a screen that needs one. */
              />
            ) : null}
          </View>
        </View>
      )}

      {productSheet}
    </SafeAreaView>
  );
}

function GridSkeleton() {
  return (
    <View
      style={{
        paddingTop: tokens.space.plpBodyTop,
        paddingLeft: tokens.space.plpRailGap,
        paddingRight: tokens.space.feedEdge,
      }}
    >
      {[0, 1].map((row) => (
        <View
          key={row}
          className="flex-row"
          style={{
            gap: tokens.space.plpGridColumnGap,
            marginTop: row === 0 ? 0 : tokens.space.gridRowGap,
          }}
        >
          {[0, 1].map((index) => (
            <Skeleton key={index} className="flex-1 h-[200px] rounded-card" />
          ))}
        </View>
      ))}
    </View>
  );
}

function PlpSkeleton() {
  return (
    <View className="flex-1 flex-row" style={{ paddingTop: tokens.space.stateGap }}>
      <View
        className="items-center"
        style={{ width: SIDEBAR_WIDTH, gap: tokens.space.feedEdge }}
      >
        {[0, 1, 2, 3, 4].map((index) => (
          <Skeleton key={index} className="w-[58px] h-[58px] rounded-card" />
        ))}
      </View>
      <View className="flex-1">
        <View className="flex-row px-3" style={{ gap: tokens.space.stateGap }}>
          {[0, 1, 2].map((index) => (
            <Skeleton key={index} className="h-9 w-20 rounded-btn" />
          ))}
        </View>
        <View className="mt-4">
          <GridSkeleton />
        </View>
      </View>
    </View>
  );
}

function ErrorState({ onRetry }: { onRetry: () => void }) {
  return (
    <View className="flex-1 items-center justify-center px-8">
      <Text className="font-figSemi text-ink text-lg text-center">Something went wrong</Text>
      <Text className="font-fig text-ink2 text-sm text-center mt-2">
        We couldn’t load this category. Please try again.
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
