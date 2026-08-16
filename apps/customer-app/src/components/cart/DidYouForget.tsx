import { useCallback, useEffect, useState } from 'react';
import { Dimensions, FlatList, Pressable, Text, View, type ListRenderItem } from 'react-native';
import type { Product } from '../../api/types';
import { getCategoryProducts } from '../../api/catalog';
import { tokens } from '../../theme/tokens';
import { ProductCard } from '../product/ProductCard';

interface DidYouForgetProps {
  /** Product ids already in the cart — filtered out of the cross-sell rail. */
  excludeIds: string[];
}

const CARD_WIDTH = Dimensions.get('window').width * 0.4;
/**
 * Cross-sell rail. Pulls the first category's products, drops anything already in
 * the cart, and shows the first six. Personal care stays disabled until that catalog
 * destination exists.
 */
export function DidYouForget({ excludeIds }: DidYouForgetProps) {
  const [products, setProducts] = useState<Product[]>([]);
  const excludeKey = excludeIds.join(',');

  useEffect(() => {
    let alive = true;
    getCategoryProducts('fresh-vegetables')
      .then((all) => {
        if (!alive) return;
        const exclude = new Set(excludeKey ? excludeKey.split(',') : []);
        setProducts(all.filter((p) => !exclude.has(p.id)).slice(0, 6));
      })
      .catch(() => {
        if (alive) setProducts([]);
      });
    return () => {
      alive = false;
    };
  }, [excludeKey]);

  const renderItem = useCallback<ListRenderItem<Product>>(
    ({ item }) => <ProductCard product={item} width={CARD_WIDTH} />,
    []
  );

  if (products.length === 0) return null;

  return (
    <View className="bg-surface rounded-card py-4">
      <View className="flex-row px-4" style={{ gap: tokens.space.checkoutTabGap }}>
        <View
          accessibilityRole="tab"
          accessibilityLabel="Did you forget?"
          accessibilityState={{ selected: true }}
          className="justify-center"
          style={{ minHeight: tokens.size.control }}
        >
          <Text className="font-figSemi text-base text-ink">Did you forget?</Text>
          <View
            className="bg-accentInk"
            style={{
              marginTop: tokens.space.checkoutTabUnderlineGap,
              height: tokens.size.hairline,
              borderRadius: tokens.radius.pill,
            }}
          />
        </View>
        <Pressable
          accessibilityRole="tab"
          accessibilityLabel="Personal care unavailable"
          accessibilityState={{ disabled: true, selected: false }}
          disabled
          className="justify-center"
          style={{ minHeight: tokens.size.control, opacity: tokens.opacity.disabled }}
        >
          <Text className="font-figSemi text-base text-ink2">Personal care</Text>
        </Pressable>
      </View>

      <FlatList
        data={products}
        keyExtractor={(p) => p.id}
        renderItem={renderItem}
        horizontal
        showsHorizontalScrollIndicator={false}
        contentContainerStyle={{ paddingHorizontal: 16, paddingTop: 16 }}
        ItemSeparatorComponent={() => <View style={{ width: 12 }} />}
      />
    </View>
  );
}
