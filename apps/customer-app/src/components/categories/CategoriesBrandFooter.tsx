import { Text, View } from 'react-native';
import Svg, { Path } from 'react-native-svg';

import { semanticFonts, tokens } from '../../theme/tokens';

/** Client-owned Zapna branding that follows the final server-authored directory row. */
export function CategoriesBrandFooter() {
  return (
    <View
      style={{
        backgroundColor: tokens.color.surface,
        paddingHorizontal: tokens.space.feedEdge,
        paddingTop: tokens.space.categoriesFooterTop,
        paddingBottom: tokens.space.categoriesFooterBottom,
      }}
    >
      <Text
        style={{
          color: tokens.color.strike,
          fontFamily: semanticFonts.bold,
          fontSize: tokens.type.brandFooter.size,
          lineHeight: tokens.type.brandFooter.lh,
          letterSpacing: tokens.type.brandFooter.ls,
          includeFontPadding: false,
        }}
      >
        zapna
      </Text>
      <View
        accessible
        accessibilityLabel="Crafted with love in Kerala, India"
        style={{
          alignItems: 'center',
          flexDirection: 'row',
          gap: tokens.space.categoriesFooterHeartGap,
          marginTop: tokens.space.categoriesFooterCopyTop,
        }}
      >
        <Text
          accessibilityElementsHidden
          style={{
            color: tokens.color.strike,
            fontFamily: semanticFonts.regular,
            fontSize: tokens.type.body2.size,
            lineHeight: tokens.type.body2.lh,
            letterSpacing: tokens.type.body2.ls,
          }}
        >
          Crafted with
        </Text>
        <Svg
          accessibilityElementsHidden
          width={tokens.size.categoriesFooterHeart}
          height={tokens.size.categoriesFooterHeart}
          viewBox="0 0 24 24"
        >
          <Path
            d="M12 21s-8-4.7-8-11a4.5 4.5 0 0 1 8-2.8A4.5 4.5 0 0 1 20 10c0 6.3-8 11-8 11Z"
            fill={tokens.color.accentInk}
          />
        </Svg>
        <Text
          accessibilityElementsHidden
          style={{
            color: tokens.color.strike,
            fontFamily: semanticFonts.regular,
            fontSize: tokens.type.body2.size,
            lineHeight: tokens.type.body2.lh,
            letterSpacing: tokens.type.body2.ls,
          }}
        >
          in Kerala, India
        </Text>
      </View>
    </View>
  );
}
