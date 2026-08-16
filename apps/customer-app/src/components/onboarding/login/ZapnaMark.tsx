import { View } from 'react-native';
import { Bolt } from '../icons';
import { tokens } from '../../../theme/tokens';

/** Authored on a 58-unit grid (so is `Bolt`), rendered at 62 dp — blueprint §5A.6. */
const GRID = 58;
const TILE = 62;

/**
 * The login lockup's icon tile: an electric-yellow squircle holding the charcoal
 * Zapna bolt. The bolt is the shared brand device (`icons.Bolt`), the same mark the
 * empty-cart illustration carries — never a re-drawn one-off.
 *
 * `size` lets smaller surfaces (the account membership card) render the same mark
 * rather than re-draw one; the r16-on-58 corner ratio scales with it.
 */
export function ZapnaMark({ size = TILE }: { size?: number }) {
  return (
    <View
      style={{
        width: size,
        height: size,
        borderRadius: (16 / GRID) * size, // r16 on the 58-unit grid → 17.1 dp at 62
        backgroundColor: tokens.color.star,
        alignItems: 'center',
        justifyContent: 'center',
      }}
    >
      <Bolt size={size} color={tokens.color.onPrimary} />
    </View>
  );
}
