import { useState } from 'react';
import { View, type LayoutChangeEvent } from 'react-native';
import { FlashList } from '@shopify/flash-list';
import type { Product } from '../../api/types';
import { tokens } from '../../theme/tokens';
import { SectionHeader } from '../ui/SectionHeader';
import { ProductCard } from './ProductCard';
import {
  productGridCardWidth,
  productGridColumnOffset,
  productGridRows,
} from './productGridLayout';

export { productGridCardWidth, productGridColumnOffset, productGridRows } from './productGridLayout';

interface ProductGridProps {
  title?: string;
  products: Product[];
  columns: number;
  onCardPress?: (product: Product) => void;
}

export function ProductGrid({
  title,
  products,
  columns,
  onCardPress,
}: ProductGridProps) {
  const [width, setWidth] = useState(0);
  const onLayout = ({ nativeEvent }: LayoutChangeEvent) => setWidth(nativeEvent.layout.width);
  const columnCount = Math.max(1, columns);
  const cardWidth = productGridCardWidth(width, columnCount);

  return (
    <View onLayout={onLayout} style={{ alignSelf: 'stretch', flex: 1 }}>
      {width > 0 && (
        <FlashList
          key={`product-grid-${columnCount}`}
          data={products}
          numColumns={columnCount}
          keyExtractor={(product) => product.id}
          getItemType={(product) => (product.soldOut ? 'sold-out' : 'available')}
          showsVerticalScrollIndicator={false}
          ListHeaderComponent={title?.trim() ? <SectionHeader title={title} /> : null}
          renderItem={({ item: product, index }) => {
            const columnIndex = index % columnCount;
            const columnOffset = productGridColumnOffset(columnIndex, columnCount);

            return (
              <View
                style={{
                  marginLeft: columnOffset,
                  marginBottom: tokens.space.gridRowGap,
                }}
              >
                <ProductCard product={product} width={cardWidth} onPress={onCardPress} />
              </View>
            );
          }}
        />
      )}
    </View>
  );
}
