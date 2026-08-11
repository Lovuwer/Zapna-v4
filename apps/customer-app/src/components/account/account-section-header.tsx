import { Text, View } from 'react-native';

import { tokens } from '../../theme/tokens';

interface AccountSectionHeaderProps {
  title: string;
  /**
   * Optional explanatory paragraph. F-089 keeps the paragraph and drops only the second *header*
   * style it used to come with, so this stays at body size and never restyles the title above it.
   */
  description?: string;
  /** Measured gap above the header; account.md's [M] 32 differs from the settings screens' 24. */
  topGap?: number;
}

/**
 * The account cluster's one section-header treatment (F-089).
 *
 * Walking account -> settings -> logout-options, the header changed at every step: 13 px caps on
 * white, 18 px sentence-case with a paragraph, and 12 px caps on the grouped band — settings alone
 * used two of them. The 12 px caps version was the most common, so it is the survivor.
 *
 * One deliberate change while unifying: the colour is `inkMuted`, not the `sectionLbl` the old
 * headers used. At 12 px bold, `sectionLbl` measures 3.6:1 on white and 3.4:1 on the grouped band —
 * under WCAG 1.4.3 AA either way. `inkMuted` is 5.4:1 / 4.7:1 and is the same grey the body copy
 * beneath it already uses. `sectionLbl` stays where it was measured from a capture
 * (`SAVED ADDRESSES`, `RECENTLY SEARCHED`); this component is authored chrome, not a captured one.
 */
export function AccountSectionHeader({
  title,
  description,
  topGap = tokens.space.bannerTop,
}: AccountSectionHeaderProps) {
  return (
    <View
      style={{
        paddingHorizontal: tokens.space.feedEdge,
        paddingTop: topGap,
        paddingBottom: 12,
      }}
    >
      <Text
        accessibilityRole="header"
        style={{
          color: tokens.color.inkMuted,
          fontFamily: 'GilroyBold',
          fontSize: tokens.type.overline.size,
          lineHeight: tokens.type.overline.lh,
          letterSpacing: tokens.type.overline.ls,
          includeFontPadding: false,
        }}
      >
        {title}
      </Text>
      {description ? (
        <Text
          style={{
            marginTop: 6,
            color: tokens.color.inkMuted,
            fontFamily: 'GilroyRegular',
            fontSize: tokens.type.body2.size,
            lineHeight: tokens.type.body2.lh,
          }}
        >
          {description}
        </Text>
      ) : null}
    </View>
  );
}
