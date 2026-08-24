import { type ReactNode } from 'react';
import { Pressable, Text, View, type ViewStyle } from 'react-native';
import Animated, { FadeIn, FadeOut } from 'react-native-reanimated';
import { Ionicons } from '@expo/vector-icons';
import { BottomSheetView } from '@gorhom/bottom-sheet';
import { SheetModal } from '../ui/SheetModal';
import { useSheetTiming } from '../../lib/motion';
import { tokens } from '../../theme/tokens';

/**
 * Shared bottom-sheet plumbing for the PLP and Search filter/sort panels.
 *
 * [needs-state] These panels are still CLIENT-OWNED. The live wire capture never opened the
 * filter/sort sheet, so the server sheet-content model and the applied-filter request are unknown.
 * When that traffic is captured, replace the client sort rows / facet bodies below with the server
 * `sort_configs` / `facet_list` model (server/envelope.ts InlineViewFilterSortWidget / InlineFilterCard,
 * already rendered as pills by components/feed/widgets/layout.tsx).
 */

/** Re-exported from components/ui/SheetModal — kept here for the filter/sort callers. */
export { SheetModal };

/**
 * Measured present/dismiss timing for these two panels (drift D-3: they used to run on
 * gorhom's library default because none of the tokens existed).
 *
 * - sort: `tokens.motion.sortOpen`, 200 ms — plp.md §F.4, `[E-MOTION-RAW]`.
 * - filter: `tokens.motion.filterSheet`, 300 ms — plp.md §F.3, `[E-MOTION-RAW]`.
 */
export const useSortSheetTiming = () => useSheetTiming(tokens.motion.sortOpen);
export const useFilterSheetTiming = () => useSheetTiming(tokens.motion.filterSheet);

export type SortRowValue = 'relevance' | 'price_asc' | 'price_desc' | 'discount';

/**
 * The sort rows, once (F-117).
 *
 * Search and the PLP each declared their own copy, and the copies had already drifted: the PLP's
 * read `Price -- Low to High` with two hyphens where search had an em dash, and only search
 * carried `Relevance`, so a PLP user who picked a sort had no row that took it off again. Both
 * are symptoms of the duplication, not of either screen — hence one list here, next to the
 * `SortSheet` that renders it.
 *
 * `Relevance` is the unsorted state, not a sort the server accepts: `/page` rejects any value
 * outside `PRODUCT_SORTS` (`server/index.ts`), so callers map this row to "send no sort param".
 * The copy is `plp.md` §3E's verbatim option list, with search's dashes.
 */
export const SORT_ROWS: readonly { value: SortRowValue; label: string }[] = [
  { value: 'relevance', label: 'Relevance' },
  { value: 'price_asc', label: 'Price — Low to High' },
  { value: 'price_desc', label: 'Price — High to Low' },
  { value: 'discount', label: 'Discount' },
];

/** A single-select row (radio or checkmark marker). Shared by the sort list and the brand list. */
export function SheetChoiceRow({
  label,
  selected,
  marker,
  onPress,
}: {
  label: string;
  selected: boolean;
  marker: 'radio' | 'check';
  onPress: () => void;
}) {
  return (
    <Pressable
      onPress={onPress}
      accessibilityRole="radio"
      accessibilityState={{ selected }}
      accessibilityLabel={label}
      className="flex-row items-center justify-between"
      style={{ paddingVertical: 12 }}
    >
      <Text
        className={selected ? 'font-figSemi text-accentInk' : 'font-fig text-ink'}
        style={{ fontSize: 16 }}
      >
        {label}
      </Text>
      {marker === 'check' ? (
        selected ? <Ionicons name="checkmark" size={20} color={tokens.color.accentInk} /> : null
      ) : (
        <View
          className={`w-5 h-5 rounded-full border-2 items-center justify-center ${
            selected ? 'border-accentInk' : 'border-border'
          }`}
        >
          {selected ? <View className="w-2.5 h-2.5 rounded-full bg-primary" /> : null}
        </View>
      )}
    </Pressable>
  );
}

/** The shared "Sort By" sheet body: a titled single-select list. Sort rows are client-owned data. */
export function SortSheet<T extends string>({
  rows,
  value,
  onPick,
  title = 'Sort By',
  marker = 'check',
  contentStyle,
}: {
  rows: readonly { value: T; label: string }[];
  value: T | null;
  onPick: (value: T) => void;
  title?: string;
  marker?: 'radio' | 'check';
  contentStyle?: ViewStyle;
}) {
  return (
    <BottomSheetView style={{ paddingHorizontal: 20, paddingBottom: 24, ...contentStyle }}>
      {/* The measured sort reveal is alpha→1 over 300 ms and alpha→0 over 200 ms, riding on a
          scale track (0.5↔1) that belongs to the source's chip-anchored dropdown. Zapna's sort
          is a bottom sheet, so the scale would have no anchor to grow from — the alpha tracks
          are applied verbatim and the scale is left to whenever the dropdown geometry ships.
          Reanimated defaults layout animations to ReduceMotion.System, so this self-disables. */}
      <Animated.View
        entering={FadeIn.duration(tokens.motion.sortScaleIn)}
        exiting={FadeOut.duration(tokens.motion.sortDismiss)}
      >
        <Text className="font-figSemi text-ink text-lg mt-2 mb-2">{title}</Text>
        {rows.map((row) => (
          <SheetChoiceRow
            key={row.value}
            label={row.label}
            selected={value === row.value}
            marker={marker}
            onPress={() => onPick(row.value)}
          />
        ))}
      </Animated.View>
    </BottomSheetView>
  );
}

/** Re-exported for callers that compose their own sheet body inside a SheetModal. */
export { BottomSheetView };
export type SheetBody = ReactNode;
