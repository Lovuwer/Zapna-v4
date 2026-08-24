import { useCallback } from 'react';
import { Dimensions, View, type ListRenderItem, useWindowDimensions } from 'react-native';
// Rail lives inside the PDP sheet's BottomSheetScrollView; gesture-handler's FlatList
// coordinates its horizontal pan with the sheet so vertical drags still scroll the PDP
// (gorhom troubleshooting: nested horizontal lists must come from gesture-handler).
import { FlatList } from 'react-native-gesture-handler';
import type { Product } from '../../api/types';
import { tokens } from '../../theme/tokens';
import { SectionHeader } from '../ui/SectionHeader';
import { ProductCard } from './ProductCard';

interface ProductRailProps {
  title: string;
  products: Product[];
  onCardPress?: (product: Product) => void;
  /** Overrides the default ~28%-width cards for unusually wide merchandising rails. */
  cardWidth?: number;
  /** Server-authored number of visible columns. */
  columns?: number;
  actionLabel?: string;
  onAction?: () => void;
}

/** ~28% of screen width shows ~3.3–3.5 cards peeking (W3-5). Shared with the feed placeholder. */
export const RAIL_CARD_WIDTH_RATIO = 0.28;
const CARD_WIDTH = Dimensions.get('window').width * RAIL_CARD_WIDTH_RATIO;

/** SectionHeader + a horizontal rail of ProductCards. */
export function ProductRail({
  title,
  products,
  onCardPress,
  cardWidth = CARD_WIDTH,
  columns,
  actionLabel,
  onAction,
}: ProductRailProps) {
  const { width } = useWindowDimensions();
  const resolvedCardWidth =
    columns === undefined
      ? cardWidth
      : (width - tokens.space.feedEdge * 2 - tokens.space.gridColumnGap * (columns - 1)) / columns;
  const renderItem = useCallback<ListRenderItem<Product>>(
    ({ item }) => (
      <ProductCard product={item} width={resolvedCardWidth} onPress={onCardPress} />
    ),
    [onCardPress, resolvedCardWidth]
  );

  return (
    <View>
      <SectionHeader title={title} actionLabel={actionLabel} onAction={onAction} />
      <FlatList
        data={products}
        keyExtractor={(p) => p.id}
        renderItem={renderItem}
        horizontal
        showsHorizontalScrollIndicator={false}
        contentContainerStyle={{ paddingHorizontal: tokens.space.feedEdge }}
        ItemSeparatorComponent={() => <View style={{ width: tokens.space.gridColumnGap }} />}
      />
    </View>
  );
}
