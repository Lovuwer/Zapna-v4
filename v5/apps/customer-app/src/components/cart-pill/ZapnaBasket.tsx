import {
  StyleSheet,
  View,
  type StyleProp,
  type ViewStyle,
} from 'react-native';
import Animated, { type AnimatedStyle } from 'react-native-reanimated';
import { SvgXml } from 'react-native-svg';

import { BASKET_BACK_XML, BASKET_FRONT_XML } from './zapnaBasketLayers';
import { ProductArtwork } from '../product/ProductArtwork';
import { tokens } from '../../theme/tokens';

interface ZapnaBasketProps {
  /** The incoming product's name — no photography ships (F-007). */
  productName: string;
  backStyle?: StyleProp<AnimatedStyle<ViewStyle>>;
  productStyle?: StyleProp<AnimatedStyle<ViewStyle>>;
  frontStyle?: StyleProp<AnimatedStyle<ViewStyle>>;
}

export function ZapnaBasket({
  productName,
  backStyle,
  productStyle,
  frontStyle,
}: ZapnaBasketProps) {
  return (
    <View
      accessibilityElementsHidden
      importantForAccessibility="no-hide-descendants"
      pointerEvents="none"
      style={styles.root}
    >
      <Animated.View style={[styles.layer, backStyle]}>
        <SvgXml xml={BASKET_BACK_XML} width="100%" height="100%" />
      </Animated.View>

      <Animated.View style={[styles.product, productStyle]}>
        <ProductArtwork name={productName} style={styles.productArtwork} />
      </Animated.View>

      <Animated.View style={[styles.layer, frontStyle]}>
        <SvgXml xml={BASKET_FRONT_XML} width="100%" height="100%" />
      </Animated.View>
    </View>
  );
}

const styles = StyleSheet.create({
  root: {
    width: 66,
    height: 53,
  },
  layer: {
    ...StyleSheet.absoluteFillObject,
  },
  product: {
    position: 'absolute',
    left: 14,
    top: 9,
    width: 38,
    height: 38,
    borderRadius: tokens.radius.thumbFrame,
    borderWidth: 1,
    borderColor: tokens.color.primary,
    backgroundColor: tokens.color.surface,
    overflow: 'hidden',
  },
  productArtwork: {
    position: 'absolute',
    left: 1,
    top: 1,
    right: 1,
    bottom: 1,
    borderRadius: tokens.radius.thumbArt,
  },
});
