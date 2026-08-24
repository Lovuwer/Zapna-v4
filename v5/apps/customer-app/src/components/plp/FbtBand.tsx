import { useCallback, useState } from 'react';
import {
  FlatList,
  Pressable,
  Text,
  View,
  useWindowDimensions,
  type ListRenderItem,
} from 'react-native';
import { Ionicons } from '@expo/vector-icons';
import type { Product } from '../../api/types';
import { tokens } from '../../theme/tokens';
import { ProductCard } from '../product/ProductCard';

interface FbtBandProps {
  title: string;
  products: Product[];
  onCardPress?: (product: Product) => void;
}

export function FbtBand({ title, products, onCardPress }: FbtBandProps) {
  const { width } = useWindowDimensions();
  const [collapsed, setCollapsed] = useState(false);
  const renderCard = useCallback<ListRenderItem<Product>>(
    ({ item }) => (
      <ProductCard
        product={item}
        width={width * tokens.media.fbtCardWidthRatio}
        onPress={onCardPress}
      />
    ),
    [onCardPress, width]
  );

  return (
    <View style={{ marginVertical: tokens.space.stateGap }}>
      <FbtNotch />
      <View className="bg-fbtBand" style={{ padding: tokens.space.gridColumnGap }}>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={
            collapsed
              ? 'Expand frequently bought together'
              : 'Collapse frequently bought together'
          }
          onPress={() => setCollapsed((current) => !current)}
          className="flex-row items-center justify-between"
          style={{ marginBottom: tokens.space.gridColumnGap }}
        >
          <Text
            className="font-figSemi text-ink"
            style={{ fontSize: tokens.type.body1.size }}
          >
            {title}
          </Text>
          <Ionicons
            name={collapsed ? 'chevron-down' : 'chevron-up'}
            size={tokens.type.subheading.size}
            color={tokens.color.ink}
          />
        </Pressable>
        {!collapsed && (
          <FlatList
            data={products}
            keyExtractor={(product) => product.id}
            horizontal
            showsHorizontalScrollIndicator={false}
            ItemSeparatorComponent={BandSeparator}
            renderItem={renderCard}
          />
        )}
      </View>
    </View>
  );
}

function BandSeparator() {
  return <View style={{ width: tokens.space.plpGridColumnGap }} />;
}

function FbtNotch() {
  const halfWidth = tokens.space.fbtNotchHalfWidth;
  const height = tokens.space.gridColumnGap;
  const lineWidth = tokens.space.fbtLineWidth;
  const length = Math.hypot(halfWidth, height);
  const angle = (Math.atan2(height, halfWidth) * 180) / Math.PI;
  const sideLine = { flex: 1, height: lineWidth, backgroundColor: tokens.color.fbtLine };
  const diagonal = {
    position: 'absolute' as const,
    top: height,
    width: length,
    height: lineWidth,
    backgroundColor: tokens.color.fbtLine,
  };

  return (
    <View style={{ flexDirection: 'row', alignItems: 'flex-end', height: height + lineWidth }}>
      <View style={sideLine} />
      <View style={{ width: halfWidth * 2, height: height + lineWidth }}>
        <View
          style={{
            ...diagonal,
            left: 0,
            transformOrigin: 'left center',
            transform: [{ rotate: `-${angle}deg` }],
          }}
        />
        <View
          style={{
            ...diagonal,
            right: 0,
            transformOrigin: 'right center',
            transform: [{ rotate: `${angle}deg` }],
          }}
        />
      </View>
      <View style={sideLine} />
    </View>
  );
}
