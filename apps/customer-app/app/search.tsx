import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react';
import {
  ActivityIndicator,
  FlatList,
  Keyboard,
  Pressable,
  ScrollView,
  Text,
  TextInput,
  useWindowDimensions,
  View,
} from 'react-native';
import { Ionicons } from '@expo/vector-icons';
import { useRouter } from 'expo-router';
import Animated, { useAnimatedKeyboard, useAnimatedStyle } from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import type { Product } from '../src/api/types';
import { useOrders } from '../src/store/orders';
import { useSearches } from '../src/store/searches';
import {
  createSearchSurfaceOwner,
  useSearchSurface,
} from '../src/store/searchSurface';
import { useProductSheet } from '../src/components/product/useProductSheet';
import { ProductCard } from '../src/components/product/ProductCard';
import { ProductRail } from '../src/components/product/ProductRail';
import { SuggestionRow } from '../src/components/search/SuggestionRow';
import {
  CHIP_RAIL_PROPS,
  DEFAULT_FILTERS,
  SearchFilterPills,
  type ResultFilters,
} from '../src/components/search/SearchFilterPills';
import {
  SearchErrorState,
  SEARCH_ERROR_TITLES,
  SearchGridSkeleton,
  SearchLandingSkeleton,
  SuggestionSkeleton,
} from '../src/components/search/SearchStates';
import {
  VoiceSearchSheet,
  type VoiceSearchSheetHandle,
} from '../src/components/search/VoiceSearchSheet';
import {
  useSearchLanding,
  useSearchResults,
  useSearchSuggestions,
} from '../src/features/search/useSearchData';
import type { SearchSuggestion } from '../src/lib/searchSuggestions';
import { PLACEHOLDERS, nextPlaceholderIndex } from '../src/components/home/placeholders';
import { hapticSelect, hapticTap } from '../src/lib/haptics';
import { EmptySearchArt } from '../src/components/illustrations';
import { ProductArtwork } from '../src/components/product/ProductArtwork';
import { tokens } from '../src/theme/tokens';
const CONNECTOR_X = 36;
const GRID_COLUMNS = 3;
const GRID_EDGE = 16;
const GRID_GAP = 12;

function orderAgainIds(orders: { lines: { productId: string }[] }[], max = 8): string[] {
  const ids: string[] = [];
  for (const order of orders) {
    for (const line of order.lines) {
      if (!ids.includes(line.productId)) ids.push(line.productId);
      if (ids.length === max) return ids;
    }
  }
  return ids;
}

function hasActiveFilters(filters: ResultFilters): boolean {
  return (
    filters.sort !== 'relevance' ||
    filters.bestseller ||
    filters.brand !== null ||
    filters.maxPrice !== null
  );
}

export default function SearchScreen() {
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const { width } = useWindowDimensions();
  const voiceSheetRef = useRef<VoiceSearchSheetHandle>(null);
  // F-070. The app runs edge-to-edge, so on Android 15 the window does NOT resize for the IME
  // whatever the soft-input mode — every centred state on this screen was laid out against the
  // full 914 dp viewport, and the search error state's Retry button (the only control that makes
  // the state recoverable, in a state only reachable by typing) sat behind the keyboard. Mounting
  // this tracker alone does not move anything; the inset has to be read and applied, which is
  // what `imeInset` below does. It must be mounted here, on a screen that mounts with the
  // keyboard *down*: the height arrives through Android's inset-animation callback, so a tracker
  // mounted inside the error state — which appears only once the IME is already up — reads 0 for
  // its whole life. On device this reads 336 dp against an 883 px IME panel.
  const keyboard = useAnimatedKeyboard();
  // Emulates the window resize the platform withholds: the body's box ends at the IME's top
  // edge, so every state on this screen — centred, scrolled or gridded — lays out inside the
  // visible area. On the UI thread, so the IME's own animation carries it with no JS frame.
  const imeInset = useAnimatedStyle(() => ({ paddingBottom: keyboard.height.value }));

  const searches = useSearches((state) => state.searches);
  const addSearch = useSearches((state) => state.add);
  const clearSearches = useSearches((state) => state.clear);
  const orders = useOrders((state) => state.orders);
  const mountSearchSurface = useSearchSurface((state) => state.mount);
  const updateSearchSurface = useSearchSurface((state) => state.update);
  const unmountSearchSurface = useSearchSurface((state) => state.unmount);

  const [searchSurfaceOwner] = useState(createSearchSurfaceOwner);
  const [query, setQuery] = useState('');
  const [committed, setCommitted] = useState(false);
  const [filters, setFilters] = useState<ResultFilters>(DEFAULT_FILTERS);
  const [browseId, setBrowseId] = useState<string | null>(null);
  const [placeholderIdx, setPlaceholderIdx] = useState(0);

  const { openPdp, sheet } = useProductSheet();
  const trimmed = query.trim();
  const mode = !trimmed ? 'idle' : committed ? 'results' : 'suggest';
  const orderIdsKey = useMemo(() => orderAgainIds(orders).join(','), [orders]);
  const landing = useSearchLanding(orderIdsKey);
  const suggestions = useSearchSuggestions(trimmed, mode === 'suggest');
  const results = useSearchResults({
    query: trimmed,
    filters,
    browseId,
    enabled: mode === 'results',
  });
  const landingPage = landing.data;
  const popularSearches = landingPage?.popularSearches ?? [];

  useLayoutEffect(() => {
    mountSearchSurface(searchSurfaceOwner, 'idle');
    return () => unmountSearchSurface(searchSurfaceOwner);
  }, [mountSearchSurface, searchSurfaceOwner, unmountSearchSurface]);

  useLayoutEffect(() => {
    updateSearchSurface(searchSurfaceOwner, mode);
  }, [mode, searchSurfaceOwner, updateSearchSurface]);

  useEffect(() => {
    const timer = setInterval(
      () => setPlaceholderIdx((index) => nextPlaceholderIndex(index, PLACEHOLDERS.length)),
      3000
    );
    return () => clearInterval(timer);
  }, []);

  const commit = useCallback(
    (term: string, history?: { image?: string; productId?: string }) => {
      const next = term.trim();
      if (!next) return;
      Keyboard.dismiss();
      setQuery(next);
      setCommitted(true);
      setBrowseId(null);
      setFilters(DEFAULT_FILTERS);
      addSearch({ term: next, ...history });
    },
    [addSearch]
  );

  const onSuggestion = useCallback(
    (suggestion: SearchSuggestion) => {
      if (suggestion.kind === 'collection' && suggestion.collectionId) {
        Keyboard.dismiss();
        addSearch({ term: suggestion.term });
        router.push(`/category/${suggestion.collectionId}`);
        return;
      }
      commit(suggestion.term, {
        image: suggestion.image,
        productId: suggestion.productId,
      });
    },
    [addSearch, commit, router]
  );

  const openResult = useCallback(
    (product: Product, via: (selected: Product) => void) => {
      if (trimmed) {
        addSearch({ term: trimmed, image: product.images[0], productId: product.id });
      }
      via(product);
    },
    [addSearch, trimmed]
  );

  const gridCardWidth =
    (width - GRID_EDGE * 2 - GRID_GAP * (GRID_COLUMNS - 1)) / GRID_COLUMNS;

  const renderSuggestionBlock = (suggestion: SearchSuggestion) => {
    if (suggestion.children?.length) {
      return (
        <View key={suggestion.key} style={{ position: 'relative' }}>
          <SuggestionRow
            suggestion={suggestion}
            query={trimmed}
            suffix={suggestion.kind === 'brand' ? 'in brands' : 'in categories'}
            onPress={onSuggestion}
          />
          <View
            pointerEvents="none"
            style={{
              position: 'absolute',
              left: CONNECTOR_X,
              top: 52,
              bottom: 10,
              width: 1,
              backgroundColor: tokens.color.grouped,
            }}
          />
          {suggestion.children.map((child) => (
            <SuggestionRow
              key={child.key}
              suggestion={child}
              query={trimmed}
              indented
              onPress={onSuggestion}
            />
          ))}
        </View>
      );
    }
    return (
      <SuggestionRow
        key={suggestion.key}
        suggestion={suggestion}
        query={trimmed}
        onPress={onSuggestion}
      />
    );
  };

  const idleSections = (
    <ScrollView
      keyboardShouldPersistTaps="handled"
      showsVerticalScrollIndicator={false}
      contentContainerStyle={{ paddingBottom: insets.bottom + 110 }}
    >
      {searches.length > 0 ? (
        <>
          <View className="flex-row items-center justify-between px-4 mt-6">
            <Text
              className="font-figBold"
              style={{ fontSize: 13, letterSpacing: 1.4, color: tokens.color.inkMax }}
            >
              YOUR PAST SEARCHES
            </Text>
            <Pressable
              onPress={() => {
                hapticTap();
                clearSearches();
              }}
              hitSlop={8}
              accessibilityRole="button"
              accessibilityLabel="Clear past searches"
            >
              <Text className="font-figSemi text-accentInk text-base">Clear</Text>
            </Pressable>
          </View>
          <View className="flex-row flex-wrap px-4 mt-3" style={{ gap: 10 }}>
            {searches.map((search) => (
              <Pressable
                key={search.term}
                onPress={() => {
                  hapticTap();
                  commit(search.term);
                }}
                accessibilityRole="button"
                accessibilityLabel={`Search ${search.term}`}
                className="flex-row items-center bg-surface"
                style={{
                  height: 44,
                  borderRadius: tokens.radius.pill,
                  borderWidth: 1,
                  borderColor: tokens.color.hairline,
                  paddingHorizontal: 12,
                  gap: 8,
                }}
              >
                {search.image && search.productId ? (
                  <ProductArtwork
                    name={search.term}
                    size={24}
                    borderRadius={tokens.radius.thumbArt}
                  />
                ) : (
                  <View
                    className="items-center justify-center"
                    style={{
                      width: 24,
                      height: 24,
                      borderRadius: tokens.radius.thumbArt,
                      borderWidth: 1,
                      borderColor: tokens.color.hairline,
                    }}
                  >
                    <Ionicons name="search-outline" size={13} color={tokens.color.ink2} />
                  </View>
                )}
                <Text className="font-fig text-ink" style={{ fontSize: 15 }}>
                  {search.term}
                </Text>
              </Pressable>
            ))}
          </View>
        </>
      ) : null}

      {popularSearches.length > 0 ? (
        <View
          style={{
            marginTop: tokens.space.bannerTop,
            paddingHorizontal: tokens.space.feedEdge,
          }}
        >
          <Text
            className="font-figBold"
            style={{
              color: tokens.color.inkMax,
              fontSize: tokens.type.overline.size,
              letterSpacing: tokens.type.overline.ls,
            }}
          >
            POPULAR SEARCHES
          </Text>
          <View
            className="flex-row flex-wrap"
            style={{
              gap: tokens.space.stateGap,
              marginTop: tokens.space.gridColumnGap,
            }}
          >
            {popularSearches.map((term) => (
              <Pressable
                key={term}
                onPress={() => {
                  hapticTap();
                  commit(term);
                }}
                accessibilityRole="button"
                accessibilityLabel={`Search ${term}`}
                className="items-center justify-center bg-surface"
                style={{
                  height: tokens.size.control,
                  borderRadius: tokens.radius.pill,
                  borderWidth: tokens.size.hairline,
                  borderColor: tokens.color.hairline,
                  paddingHorizontal: tokens.space.gridColumnGap,
                }}
              >
                <Text
                  className="font-figMed"
                  style={{ color: tokens.color.ink, fontSize: tokens.type.body2.size }}
                >
                  {term}
                </Text>
              </Pressable>
            ))}
          </View>
        </View>
      ) : null}

      {landing.status === 'loading' ? <SearchLandingSkeleton /> : null}
      {landing.status === 'error' ? (
        <View style={{ minHeight: 320 }}>
          <SearchErrorState timeout={landing.error === 'timeout'} onRetry={landing.retry} />
        </View>
      ) : null}
      {landing.status === 'ready' && landingPage ? (
        <>
          {landingPage.orderAgain.length > 0 ? (
            <ProductRail
              title="Order again"
              products={landingPage.orderAgain}
              onCardPress={(product) => openResult(product, openPdp)}
            />
          ) : null}
          {landingPage.deals.products.length > 0 ? (
            <ProductRail
              title={landingPage.deals.title}
              products={landingPage.deals.products}
              actionLabel="See All"
              onAction={() => router.push(`/category/${landingPage.deals.id}`)}
              onCardPress={(product) => openResult(product, openPdp)}
            />
          ) : null}
        </>
      ) : null}
    </ScrollView>
  );

  const suggestList =
    suggestions.status === 'loading' ? (
      <SuggestionSkeleton />
    ) : suggestions.status === 'error' ? (
      <SearchErrorState
        timeout={suggestions.error === 'timeout'}
        onRetry={suggestions.retry}
      />
    ) : suggestions.status === 'ready' && suggestions.data ? (
      <ScrollView
        keyboardDismissMode="on-drag"
        keyboardShouldPersistTaps="handled"
        showsVerticalScrollIndicator={false}
        contentContainerStyle={{ paddingTop: 10, paddingBottom: insets.bottom + 40 }}
      >
        {suggestions.data.primary.map(renderSuggestionBlock)}

        {suggestions.data.more.length > 0 ? (
          <>
            <View
              className="flex-row items-center px-4"
              style={{ marginTop: 20, marginBottom: 8, gap: 12 }}
            >
              <Text
                className="font-figBold"
                style={{ fontSize: 13, letterSpacing: 1.4, color: tokens.color.inkMax }}
              >
                MORE SUGGESTIONS
              </Text>
              <View style={{ flex: 1, height: 1, backgroundColor: tokens.color.divider }} />
            </View>
            {suggestions.data.more.map(renderSuggestionBlock)}
          </>
        ) : null}

        <View
          style={{
            height: 1,
            backgroundColor: tokens.color.divider,
            marginTop: 14,
            marginHorizontal: 16,
          }}
        />
        <Pressable
          onPress={() => commit(trimmed)}
          accessibilityRole="button"
          accessibilityLabel={`Show all results for ${trimmed}`}
          className="flex-row items-center px-4"
          style={{ marginTop: 16 }}
        >
          <View
            className="items-center justify-center"
            style={{
              width: 40,
              height: 40,
              borderRadius: 8,
              backgroundColor: tokens.color.tileSelected,
            }}
          >
            <Ionicons name="search" size={18} color={tokens.color.accentInk} />
          </View>
          <Text className="font-figMed text-ink" style={{ fontSize: 16, marginLeft: 12 }}>
            Show all results for{' '}
            <Text className="font-figSemi text-accentInk">‘{trimmed}’</Text>
          </Text>
        </Pressable>
      </ScrollView>
    ) : null;

  const resultPage = results.data;
  const filterEmpty = !!resultPage && resultPage.total === 0 && hasActiveFilters(filters);
  const noResultsLabel = filterEmpty
    ? 'Sorry, we found no matches'
    : `No results found for “${trimmed}”`;
  const liveStatus =
    mode === 'suggest'
      ? suggestions.status === 'loading'
        ? 'Loading suggestions'
        : suggestions.status === 'error'
          ? SEARCH_ERROR_TITLES[suggestions.error ?? 'unavailable']
          : ''
      : mode === 'results'
        ? results.status === 'loading' || results.loadingMore
          ? 'Loading results'
          : results.status === 'error'
            ? SEARCH_ERROR_TITLES[results.error ?? 'unavailable']
            : resultPage
              ? resultPage.total
                ? `${resultPage.total} results`
                : noResultsLabel
              : ''
        : '';
  const resultsView = (
    <View className="flex-1">
      {resultPage && resultPage.browse.length > 2 ? (
        <ScrollView {...CHIP_RAIL_PROPS}>
          {resultPage.browse.map((option) => {
            const selected = browseId === option.value;
            return (
              <Pressable
                key={option.value ?? 'all'}
                onPress={() => {
                  hapticSelect();
                  setBrowseId(option.value);
                  setFilters((current) => ({ ...current, brand: null }));
                }}
                accessibilityRole="tab"
                accessibilityState={{ selected }}
                className="items-center justify-center"
                style={{
                  height: 34,
                  borderRadius: 18,
                  paddingHorizontal: 13,
                  borderWidth: 1,
                  borderColor: selected ? tokens.color.accentInk : tokens.color.border,
                  backgroundColor: selected ? tokens.color.tileSelected : tokens.color.surface,
                }}
              >
                <Text
                  className={selected ? 'font-figSemi' : 'font-figMed'}
                  style={{ color: selected ? tokens.color.accentInk : tokens.color.ink, fontSize: 13 }}
                >
                  {option.label} · {option.count}
                </Text>
              </Pressable>
            );
          })}
        </ScrollView>
      ) : null}

      {/* Absent server facets mean no price pills. A client-side default would be the device
          inventing a money filter the page never offered. */}
      <SearchFilterPills
        filters={filters}
        availableBrands={resultPage?.facets.brands.map((brand) => brand.value) ?? []}
        priceCaps={resultPage?.facets.priceCaps ?? []}
        onChange={setFilters}
      />

      {results.status === 'loading' ? (
        <SearchGridSkeleton cardWidth={gridCardWidth} />
      ) : results.status === 'error' ? (
        <SearchErrorState timeout={results.error === 'timeout'} onRetry={results.retry} />
      ) : resultPage ? (
        <FlatList
          data={resultPage.items}
          key="search-grid-3"
          keyExtractor={(product) => product.id}
          numColumns={GRID_COLUMNS}
          keyboardDismissMode="on-drag"
          keyboardShouldPersistTaps="handled"
          showsVerticalScrollIndicator={false}
          onEndReached={() => results.loadMore()}
          onEndReachedThreshold={0.5}
          columnWrapperStyle={{ gap: GRID_GAP, paddingHorizontal: GRID_EDGE }}
          contentContainerStyle={{ paddingTop: 8, paddingBottom: insets.bottom + 110 }}
          renderItem={({ item }) => (
            <View style={{ marginBottom: 18 }}>
              <ProductCard
                product={item}
                width={gridCardWidth}
                onPress={(product) => openResult(product, openPdp)}
              />
            </View>
          )}
          ListEmptyComponent={
            <View className="items-center px-8" style={{ paddingTop: 70 }}>
              <EmptySearchArt />
              <Text className="font-figBold text-ink text-base mt-4 text-center">
                {noResultsLabel}
              </Text>
              <Text className="font-fig text-ink2 text-sm text-center mt-1">
                {filterEmpty
                  ? // There is no category chooser on this screen; the line was lifted from the PLP.
                    'Try clearing a filter or searching for something else.'
                  : 'Try another spelling or a different product name.'}
              </Text>
              {filterEmpty ? (
                <Pressable
                  onPress={() => {
                    setFilters(DEFAULT_FILTERS);
                    setBrowseId(null);
                  }}
                  accessibilityRole="button"
                  accessibilityLabel="Clear search filters"
                  className="mt-4 px-5 py-2 rounded-btn bg-primary"
                >
                  <Text className="font-figSemi text-onPrimary">Clear filters</Text>
                </Pressable>
              ) : null}
            </View>
          }
          ListFooterComponent={
            <>
              {results.loadingMore ? (
                <ActivityIndicator color={tokens.color.accentInk} style={{ marginVertical: 20 }} />
              ) : null}
              {results.loadMoreError ? (
                <Pressable
                  onPress={results.loadMore}
                  accessibilityRole="button"
                  accessibilityLabel="Retry loading more results"
                  className="items-center py-5"
                >
                  <Text className="font-figSemi text-accentInk">Couldn’t load more · Retry</Text>
                </Pressable>
              ) : null}
              {resultPage.nextOffset === null && resultPage.related.length > 0 ? (
                <View>
                  <View style={{ height: 1, backgroundColor: tokens.color.divider, marginTop: 8 }} />
                  <ProductRail
                    title="Related products"
                    products={resultPage.related}
                    onCardPress={(product) => openResult(product, openPdp)}
                  />
                </View>
              ) : null}
              {!results.loadingMore &&
              !!resultPage.total &&
              resultPage.nextOffset === null &&
              resultPage.related.length === 0 ? (
                <View
                  className="items-center"
                  style={{ marginTop: tokens.space.stateGap }}
                >
                  <View
                    style={{
                      width: tokens.size.field,
                      height: tokens.size.hairline,
                      backgroundColor: tokens.color.divider,
                    }}
                  />
                  <Text
                    className="font-fig text-center"
                    style={{
                      color: tokens.color.ink2,
                      fontSize: tokens.type.body2.size,
                      marginTop: tokens.space.stateGap,
                    }}
                  >
                    You’ve reached the end
                  </Text>
                </View>
              ) : null}
            </>
          }
        />
      ) : null}
    </View>
  );

  return (
    <Animated.View
      className="flex-1 bg-surface"
      style={[{ paddingTop: insets.top + 8 }, imeInset]}
    >
      <View
        className="flex-row items-center bg-grouped mx-4"
        style={{ height: 50, borderRadius: 12, paddingHorizontal: 12 }}
      >
        {/* The ripple is not decoration here — see `tokens.ripple` for the mechanism. Every RN
            `Pressable` renders `focusable` unless you pass `focusable={false}`
            (`Pressable.js:251`), and committing the query blurs the field through
            `ReactEditText.clearFocus()`, which asks the root to re-home focus; it lands on the
            first focusable view in the tree — this chevron — and Android paints its own grey
            square there. All three icons in this field are focus stops, so all three carry it. */}
        <Pressable
          onPress={() => router.back()}
          hitSlop={tokens.hitSlop.icon22}
          android_ripple={tokens.ripple.iconOnLight}
          accessibilityRole="button"
          accessibilityLabel="Back"
        >
          <Ionicons name="chevron-back" size={22} color={tokens.color.ink} />
        </Pressable>
        <TextInput
          value={query}
          onChangeText={(value) => {
            setQuery(value);
            setCommitted(false);
            setBrowseId(null);
          }}
          onSubmitEditing={() => commit(query)}
          autoFocus
          returnKeyType="search"
          autoCorrect={false}
          placeholder={PLACEHOLDERS[placeholderIdx]}
          placeholderTextColor={tokens.color.strike}
          accessibilityLabel="Search products"
          className="flex-1 font-fig text-ink ml-2"
          style={{ fontSize: 16, paddingVertical: 0 }}
        />
        {query.length > 0 ? (
          <Pressable
            onPress={() => {
              setQuery('');
              setCommitted(false);
              setBrowseId(null);
              setFilters(DEFAULT_FILTERS);
            }}
            hitSlop={tokens.hitSlop.icon19}
            android_ripple={tokens.ripple.iconOnLight}
            accessibilityRole="button"
            accessibilityLabel="Clear search"
          >
            <Ionicons name="close" size={19} color={tokens.color.ink2} />
          </Pressable>
        ) : null}
        <View className="mx-3" style={{ width: 1, height: 20, backgroundColor: '#02060C26' }} />
        <Pressable
          onPress={() => {
            hapticTap();
            voiceSheetRef.current?.present();
          }}
          hitSlop={tokens.hitSlop.icon20}
          android_ripple={tokens.ripple.iconOnLight}
          accessibilityRole="button"
          accessibilityLabel="Voice search"
        >
          <Ionicons name="mic" size={20} color={tokens.color.accentInk} />
        </Pressable>
      </View>

      <Text
        accessibilityLiveRegion="polite"
        accessibilityRole="text"
        style={{
          position: 'absolute',
          width: tokens.size.hairline,
          height: tokens.size.hairline,
          overflow: 'hidden',
          opacity: tokens.opacity.hidden,
        }}
      >
        {liveStatus}
      </Text>

      {mode === 'idle' ? idleSections : mode === 'suggest' ? suggestList : resultsView}

      <VoiceSearchSheet ref={voiceSheetRef} onSubmit={commit} />
      {sheet}
    </Animated.View>
  );
}
