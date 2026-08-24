import { useCallback, useRef } from 'react';
import { Pressable, ScrollView, Text, View } from 'react-native';
import { Ionicons } from '@expo/vector-icons';
import { BottomSheetModal } from '@gorhom/bottom-sheet';
import {
  SheetModal,
  SortSheet,
  SheetChoiceRow,
  BottomSheetView,
  SORT_ROWS,
  useFilterSheetTiming,
  useSortSheetTiming,
} from '../filters/FilterSheet';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import type { SearchPriceCapOption } from '../../api/search';
import { hapticSelect, hapticTap } from '../../lib/haptics';
import {
  DEFAULT_FILTERS,
  type ResultFilters,
  type ResultSort,
} from '../../lib/search-filters';
import { tokens } from '../../theme/tokens';

export { DEFAULT_FILTERS };
export type { ResultFilters, ResultSort };

// F-056: `Bestseller` used to pass a `promoted` flag that drew the pill in the accent colour while
// it was *off* — amber text, amber trophy, amber border — so the only thing a tap changed was the
// fill going white → pale amber. Off looked louder than on, and turning it on empties most result
// sets, so a user reading the amber pill as "already applied" got a no-matches screen with no way
// to attribute it. Selection is now the only thing that colours a pill, exactly as every other
// control in the app behaves.
function Pill({
  label,
  active,
  chevron,
  icon,
  onPress,
}: {
  label?: string;
  active?: boolean;
  chevron?: boolean;
  icon?: keyof typeof Ionicons.glyphMap;
  onPress: () => void;
}) {
  const accent = active;
  return (
    <Pressable
      onPress={onPress}
      hitSlop={tokens.hitSlop.filterPill}
      accessibilityRole="button"
      accessibilityState={{ selected: !!active }}
      accessibilityLabel={label ?? 'Filters'}
      className="flex-row items-center justify-center"
      style={{
        height: 36,
        borderRadius: 24,
        borderWidth: 1,
        paddingHorizontal: label ? 12 : 0,
        width: label ? undefined : 40,
        gap: 5,
        borderColor: active ? tokens.color.accentInk : tokens.color.border,
        backgroundColor: active ? tokens.color.tileSelected : tokens.color.surface,
      }}
    >
      {icon ? <Ionicons name={icon} size={15} color={accent ? tokens.color.accentInk : tokens.color.ink} /> : null}
      {label ? (
        <Text
          className={accent ? 'font-figSemi' : 'font-figMed'}
          style={{ fontSize: 14, color: accent ? tokens.color.accentInk : tokens.color.ink }}
        >
          {label}
        </Text>
      ) : null}
      {chevron ? (
        <Ionicons name="chevron-down" size={14} color={accent ? tokens.color.accentInk : tokens.color.ink2} />
      ) : null}
    </Pressable>
  );
}

/**
 * Every horizontal chip rail on the results screen, as one prop bundle. Both rails are flex
 * children of the same column (`app/search.tsx`'s `resultsView`), and both were getting this
 * wrong in a way that only shows up on device:
 *
 * `style` is not decoration. `ScrollView` composes its own base style under yours, and that base
 * is `{ flexGrow: 1, flexShrink: 1 }` (`ScrollView.js:1867-1872`) — so a rail with no `style` at
 * all *grows to fill whatever the grid leaves*. On a two-result page the browse rail measured
 * 574 px around 94 px of chips and pushed the grid to y=854. `flexGrow: 0` is the whole fix; the
 * rail then hugs its content at every result count.
 *
 * `paddingVertical`, not `paddingTop`. With top-only padding the 34 dp chip's bottom border lands
 * exactly on the content box's edge and the scroll view clips it — the chips render with their
 * outlines sliced flat along the bottom. Symmetric padding is what the sort/filter rail already
 * had, which is why only the browse rail showed it.
 */
export const CHIP_RAIL_PROPS = {
  horizontal: true,
  showsHorizontalScrollIndicator: false,
  style: { flexGrow: 0 },
  contentContainerStyle: { paddingHorizontal: 16, paddingVertical: 10, gap: 8 },
} as const;

/** Result controls driven by the result page's available facets. */
export function SearchFilterPills({
  filters,
  availableBrands,
  priceCaps,
  onChange,
}: {
  filters: ResultFilters;
  availableBrands: string[];
  priceCaps: SearchPriceCapOption[];
  onChange: (next: ResultFilters) => void;
}) {
  const sortSheetRef = useRef<BottomSheetModal>(null);
  const filterSheetRef = useRef<BottomSheetModal>(null);
  const sortTiming = useSortSheetTiming();
  const filterTiming = useFilterSheetTiming();
  const insets = useSafeAreaInsets();
  const hasFacets = filters.brand !== null || filters.maxPrice !== null;

  const pickSort = useCallback(
    (sort: ResultSort) => {
      hapticSelect();
      onChange({ ...filters, sort });
      sortSheetRef.current?.dismiss();
    },
    [filters, onChange]
  );

  return (
    <>
      <ScrollView {...CHIP_RAIL_PROPS}>
        <Pill
          icon="options-outline"
          active={hasFacets}
          onPress={() => {
            hapticTap();
            filterSheetRef.current?.present();
          }}
        />
        <Pill
          label="Sort By"
          chevron
          active={filters.sort !== 'relevance'}
          onPress={() => {
            hapticTap();
            sortSheetRef.current?.present();
          }}
        />
        <Pill
          label="Bestseller"
          icon="trophy-outline"
          active={filters.bestseller}
          onPress={() => {
            hapticSelect();
            onChange({ ...filters, bestseller: !filters.bestseller });
          }}
        />
      </ScrollView>

      <SheetModal ref={sortSheetRef} enableDynamicSizing animationConfigs={sortTiming}>
        <SortSheet
          rows={SORT_ROWS}
          value={filters.sort}
          onPick={pickSort}
          contentStyle={{ paddingBottom: insets.bottom + 16 }}
        />
      </SheetModal>

      <SheetModal ref={filterSheetRef} enableDynamicSizing animationConfigs={filterTiming}>
        <BottomSheetView style={{ paddingBottom: insets.bottom + 18, paddingHorizontal: 20 }}>
          <View className="flex-row items-center justify-between mt-2">
            <Text className="font-figBold text-ink text-lg">Filters</Text>
            {hasFacets ? (
              <Pressable
                onPress={() => {
                  hapticSelect();
                  onChange({ ...DEFAULT_FILTERS, sort: filters.sort });
                }}
                accessibilityRole="button"
                accessibilityLabel="Clear filters"
              >
                <Text className="font-figSemi text-accentInk">Clear all</Text>
              </Pressable>
            ) : null}
          </View>

          <Text className="font-figSemi text-ink mt-5 mb-1" style={{ fontSize: 15 }}>Brand</Text>
          <ScrollView style={{ maxHeight: 190 }} showsVerticalScrollIndicator={false}>
            <SheetChoiceRow
              label="All brands"
              marker="check"
              selected={filters.brand === null}
              onPress={() => {
                hapticSelect();
                onChange({ ...filters, brand: null });
              }}
            />
            {availableBrands.map((brand) => (
              <SheetChoiceRow
                key={brand}
                label={brand}
                marker="check"
                selected={filters.brand === brand}
                onPress={() => {
                  hapticSelect();
                  onChange({ ...filters, brand });
                }}
              />
            ))}
          </ScrollView>

          <Text className="font-figSemi text-ink mt-5 mb-2" style={{ fontSize: 15 }}>Price</Text>
          <View className="flex-row flex-wrap" style={{ gap: 8 }}>
            <Pill
              label="Any price"
              active={filters.maxPrice === null}
              onPress={() => onChange({ ...filters, maxPrice: null })}
            />
            {priceCaps.map((cap) => (
              <Pill
                key={cap.value}
                label={cap.label}
                active={filters.maxPrice === cap.value}
                onPress={() => {
                  hapticSelect();
                  onChange({ ...filters, maxPrice: cap.value });
                }}
              />
            ))}
          </View>
        </BottomSheetView>
      </SheetModal>
    </>
  );
}
