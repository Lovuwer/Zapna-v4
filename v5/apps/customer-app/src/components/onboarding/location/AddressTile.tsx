import { Text, View } from 'react-native';
import type { AddressType } from '../../../lib/addressBook';
import { tokens } from '../../../theme/tokens';
import { Briefcase, Clock, House, Pin } from '../icons';

/** Saved addresses key off their type; a recent search always gets the clock. */
export type TileKind = AddressType | 'recent';

interface AddressTileProps {
  kind: TileKind;
  /** Already formatted — "10 m", "4.4 km". */
  distance: string;
}

// F-018: arrow/crosshair are reserved for live-position affordances. A saved address of
// type `other` is a place — it gets the neutral pin.
const GLYPH = {
  house: House,
  office: Briefcase,
  other: Pin,
  recent: Clock,
} as const;

/**
 * The 48 x 42 grey tile — deliberately wider than tall. The distance caption lives
 * INSIDE it, under the glyph; it is not a line below the tile.
 */
export function AddressTile({ kind, distance }: AddressTileProps) {
  const Glyph = GLYPH[kind];

  return (
    <View
      style={{
        width: 48,
        height: 42,
        borderRadius: tokens.radius.tile,
        backgroundColor: tokens.color.tileGrey,
        alignItems: 'center',
        paddingTop: 6,
        paddingBottom: 4,
      }}
    >
      <Glyph size={16} />
      <Text
        className="font-figMed"
        numberOfLines={1}
        style={{
          marginTop: 2,
          fontSize: tokens.type.caption.size,
          lineHeight: tokens.type.caption.lh,
          color: tokens.color.inkMax,
          includeFontPadding: false,
        }}
      >
        {distance}
      </Text>
    </View>
  );
}
