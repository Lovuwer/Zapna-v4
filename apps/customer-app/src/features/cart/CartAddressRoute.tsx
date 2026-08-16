import { useCallback } from 'react';
import { Pressable, Text, View } from 'react-native';
import { FlashList, type ListRenderItem } from '@shopify/flash-list';
import { useRouter, type Href } from 'expo-router';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import type { Address } from '../../lib/addressBook';
import { addressLine } from '../../lib/addressBook';
import { useAddresses } from '../../store/addresses';
import { tokens } from '../../theme/tokens';
import { CartBackIcon } from '../../components/cart/CartIcons';

const CART_ROUTE = '/cart' as Href;

/** Cart-owned selector over the app's delivery pins; choosing one re-prices the Cart globally. */
export function CartAddressRoute() {
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const addresses = useAddresses((state) => state.addresses);
  const selectedId = useAddresses((state) => state.selectedId);
  const select = useAddresses((state) => state.select);
  const returnToCart = useCallback(() => {
    if (router.canGoBack()) router.back();
    else router.replace(CART_ROUTE);
  }, [router]);

  const renderItem = useCallback<ListRenderItem<Address>>(
    ({ item }) => {
      const selected = item.id === selectedId;
      return (
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={`${item.saveAs}, ${addressLine(item)}`}
          accessibilityState={{ selected }}
          onPress={() => {
            select(item.id);
            returnToCart();
          }}
          style={{
            minHeight: tokens.size.cartAddressRow,
            paddingHorizontal: tokens.space.cartEdge,
            paddingVertical: tokens.space.cartStoreHeaderBottom,
            flexDirection: 'row',
            alignItems: 'center',
            gap: tokens.space.cartStoreHeaderBottom,
            borderBottomWidth: tokens.size.hairline,
            borderBottomColor: tokens.color.divider,
            backgroundColor: tokens.color.surface,
          }}
        >
          <View
            accessibilityElementsHidden
            style={{
              width: tokens.size.iconMd,
              height: tokens.size.iconMd,
              borderRadius: tokens.radius.pill,
              borderWidth: tokens.size.hairline,
              borderColor: selected
                ? tokens.color.accentInk
                : tokens.color.border,
              alignItems: 'center',
              justifyContent: 'center',
            }}
          >
            {selected && (
              <View
                style={{
                  width: tokens.space.cartRowGap,
                  height: tokens.space.cartRowGap,
                  borderRadius: tokens.radius.pill,
                  backgroundColor: tokens.color.accentInk,
                }}
              />
            )}
          </View>
          <View style={{ flex: 1, gap: tokens.space.cartTextGap }}>
            <Text
              className="font-figBold"
              style={{
                color: tokens.color.ink,
                fontSize: tokens.type.body1.size,
                lineHeight: tokens.type.body1.lh,
              }}
            >
              {item.saveAs}
            </Text>
            <Text
              className="font-fig"
              style={{
                color: tokens.color.ink2,
                fontSize: tokens.type.body2.size,
                lineHeight: tokens.type.body2.lh,
              }}
            >
              {addressLine(item)}
            </Text>
          </View>
        </Pressable>
      );
    },
    [returnToCart, select, selectedId]
  );

  return (
    <View style={{ flex: 1, backgroundColor: tokens.color.grouped }}>
      <View
        style={{
          paddingTop: insets.top,
          backgroundColor: tokens.color.surface,
          borderBottomWidth: tokens.size.hairline,
          borderBottomColor: tokens.color.divider,
        }}
      >
        <View
          style={{
            height: tokens.size.cartHeader,
            paddingHorizontal: tokens.space.cartRowGap,
            flexDirection: 'row',
            alignItems: 'center',
          }}
        >
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Back to cart"
            onPress={returnToCart}
            style={{
              width: tokens.size.cartStepperTarget,
              height: tokens.size.cartStepperTarget,
              alignItems: 'center',
              justifyContent: 'center',
            }}
          >
            <CartBackIcon
              color={tokens.color.ink}
              size={tokens.size.iconLg}
            />
          </Pressable>
          <Text
            accessibilityRole="header"
            className="font-figBold"
            style={{
              color: tokens.color.ink,
              fontSize: tokens.type.body1.size,
              lineHeight: tokens.type.body1.lh,
            }}
          >
            Choose delivery address
          </Text>
        </View>
      </View>
      <FlashList
        style={{ flex: 1 }}
        data={addresses}
        keyExtractor={(address) => address.id}
        renderItem={renderItem}
        getItemType={() => 'address'}
        contentInsetAdjustmentBehavior="never"
        ListEmptyComponent={
          <Text
            accessibilityRole="alert"
            className="font-fig"
            style={{
              margin: tokens.space.cartEdge,
              color: tokens.color.ink2,
              fontSize: tokens.type.body2.size,
              lineHeight: tokens.type.body2.lh,
            }}
          >
            No delivery addresses are available.
          </Text>
        }
      />
    </View>
  );
}
