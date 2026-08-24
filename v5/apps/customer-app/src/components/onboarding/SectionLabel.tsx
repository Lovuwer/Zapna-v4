import { Text } from 'react-native';
import { tokens } from '../../theme/tokens';

interface SectionLabelProps {
  children: string;
}

/**
 * SAVED ADDRESSES / RECENTLY SEARCHED. The 12 dp left padding is load-bearing: the label
 * is inset INSIDE the card's 16 dp gutter (28 dp from the screen edge), so it aligns with
 * the icon tiles and the row divider — not with the card edge. Easiest thing to get wrong.
 * Renders nothing for an empty string; headers only exist for non-empty lists.
 */
export function SectionLabel({ children }: SectionLabelProps) {
  if (!children.trim()) return null;

  return (
    <Text
      className="font-figBold"
      style={{
        paddingLeft: 12,
        marginTop: 24,
        marginBottom: 12,
        fontSize: tokens.type.overline.size,
        lineHeight: tokens.type.overline.lh,
        letterSpacing: tokens.type.overline.ls,
        color: tokens.color.sectionLbl,
        includeFontPadding: false,
      }}
    >
      {children.toUpperCase()}
    </Text>
  );
}
