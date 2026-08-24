import { useCallback, useRef } from 'react';
import { Pressable, ScrollView, Text, View } from 'react-native';
import { Ionicons } from '@expo/vector-icons';
import { BottomSheetModal } from '@gorhom/bottom-sheet';
import {
  SheetModal,
  SortSheet,
  SORT_ROWS,
  useSortSheetTiming,
  type SortRowValue,
} from '../filters/FilterSheet';
import { hapticSelect, hapticTap } from '../../lib/haptics';
import { tokens } from '../../theme/tokens';
import type { SearchFacetOption } from '../../api/search';

/** The sorts `/page` accepts. `Relevance` is not one — it is the absence of a sort. */
export type SortOption = Exclude<SortRowValue, 'relevance'>;

interface FilterPillsProps {
  sort: SortOption | null;
  onSortChange: (sort: SortOption | null) => void;
  priceDrop: boolean;
  onPriceDropChange: (priceDrop: boolean) => void;
  facets?: SearchFacetOption[];
}

/**
 * PLP filter row (blueprint plp.md §3C). Sort remains client-owned; the remaining chips are
 * supplied by SYS-01 in the page envelope and omitted when the server omits them.
 */
export function FilterPills({
  sort,
  onSortChange,
  priceDrop,
  onPriceDropChange,
  facets = [],
}: FilterPillsProps) {
  const sheetRef = useRef<BottomSheetModal>(null);
  const sortTiming = useSortSheetTiming();

  // Unsorted IS `Relevance`, so the sheet always has exactly one row marked and the pill can say
  // which. Before, picking a sort was one-way: nothing in the sheet returned the grid to default.
  const selectedRow: SortRowValue = sort ?? 'relevance';
  const activeSortLabel = SORT_ROWS.find(({ value }) => value === selectedRow)?.label;

  const openSort = useCallback(() => sheetRef.current?.present(), []);
  const pickSort = useCallback(
    (value: SortRowValue) => {
      hapticSelect();
      onSortChange(value === 'relevance' ? null : value);
      sheetRef.current?.dismiss();
    },
    [onSortChange]
  );

  return (
    <>
      <View style={{ position: 'relative', zIndex: 10 }}>
        <ScrollView
          horizontal
          showsHorizontalScrollIndicator={false}
          contentContainerStyle={{ paddingHorizontal: 12, paddingVertical: 10, gap: 8 }}
        >
          {/* "Filters unavailable" described the app's plumbing, not the control. The disabled
              state now says so — visibly, and through `accessibilityState`. */}
          <FilterIconPill accessibilityLabel="Filters" disabled />

          <FilterPill
            label="Sort By"
            accessibilityLabel={`Sort By, ${activeSortLabel ?? 'not selected'}`}
            active={!!sort}
            onPress={openSort}
          />
          {facets.map((facet) =>
            facet.value === 'price_drop' ? (
              // A toggle, and the only facet with anything behind it. Zero matches disables it
              // rather than letting a tap empty the grid with no way to read why (F-056).
              <FilterPill
                key={facet.value}
                label={facet.label}
                accessibilityLabel={`${facet.label} filter`}
                selected={priceDrop}
                active={priceDrop}
                chevron={false}
                disabled={facet.count === 0}
                onPress={() => onPriceDropChange(!priceDrop)}
              />
            ) : (
              // Every other facet is a picker, and `SearchFacetOption` carries a count, not rows:
              // nothing on the wire says what `Type`/`Brand` could be narrowed to, and the
              // catalogue holds one brand per subcategory. Disabled until a facet ships options —
              // faking a sheet from client-side guesses is what made these chips inert-but-live.
              <FilterPill
                key={facet.value}
                label={facet.label}
                accessibilityLabel={`${facet.label} filter`}
                disabled
              />
            )
          )}
        </ScrollView>

      </View>

      <SheetModal
        ref={sheetRef}
        snapPoints={['38%']}
        enableDynamicSizing={false}
        enablePanDownToClose
        animationConfigs={sortTiming}
      >
        <SortSheet
          rows={SORT_ROWS}
          value={selectedRow}
          onPick={pickSort}
          contentStyle={{ paddingBottom: 32 }}
        />
      </SheetModal>
    </>
  );
}
export function FilterPill({
  label,
  accessibilityLabel,
  active = false,
  selected,
  disabled = false,
  chevron = true,
  onPress,
}: {
  label: string;
  accessibilityLabel: string;
  active?: boolean;
  /** Toggle pills only: on/off belongs in the a11y state, never appended to the label. */
  selected?: boolean;
  disabled?: boolean;
  chevron?: boolean;
  onPress?: () => void;
}) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={accessibilityLabel}
      accessibilityState={selected === undefined ? { disabled } : { disabled, selected }}
      disabled={disabled}
      hitSlop={tokens.hitSlop.filterPill}
      // No handler, no haptic. A pill with nothing wired to it used to buzz on tap, which reads
      // as "that worked" for a control that did nothing at all.
      onPress={onPress && (() => {
        hapticTap();
        onPress();
      })}
      className={`h-9 flex-row items-center rounded-btn border bg-surface px-3.5 ${
        active ? 'border-accentInk' : 'border-border'
      }`}
      style={{ gap: 4, opacity: disabled ? tokens.opacity.disabled : 1 }}
    >
      {active && <View className="w-1.5 h-1.5 rounded-full bg-primary" />}
      <Text className={`text-sm ${active ? 'font-figSemi text-ink' : 'font-figMed text-ink2'}`}>
        {label}
      </Text>
      {chevron && (
        <Ionicons name="chevron-down" size={14} color={active ? tokens.color.accentInk : tokens.color.ink2} />
      )}
    </Pressable>
  );
}

/** Shared icon-only entry point used by both legacy PLP chrome and decoded SDUI filter rows. */
export function FilterIconPill({
  accessibilityLabel,
  disabled = false,
  onPress,
}: {
  accessibilityLabel: string;
  disabled?: boolean;
  onPress?: () => void;
}) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={accessibilityLabel}
      accessibilityState={{ disabled }}
      disabled={disabled}
      hitSlop={tokens.hitSlop.filterPill}
      onPress={onPress && (() => {
        hapticTap();
        onPress();
      })}
      className="h-9 w-10 rounded-btn border border-border bg-surface items-center justify-center"
      style={{ opacity: disabled ? tokens.opacity.disabled : 1 }}
    >
      <Ionicons name="options-outline" size={18} color={tokens.color.ink} />
    </Pressable>
  );
}
