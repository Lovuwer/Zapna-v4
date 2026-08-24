import { Children, Fragment, isValidElement, type ReactNode } from 'react';
import { View } from 'react-native';
import { tokens } from '../../../theme/tokens';

interface AddressCardProps {
  children: ReactNode;
}

/**
 * Paint + clip only — no border, no shadow. `overflow: hidden` on a single 16 dp radius
 * gives the multi-row behaviour for free: the outer corners round, the interior ones do
 * not. Dividers go BETWEEN rows only — never above the first, never below the last.
 */
export function AddressCard({ children }: AddressCardProps) {
  const rows = Children.toArray(children);
  if (rows.length === 0) return null;

  return (
    <View
      style={{
        backgroundColor: tokens.color.surface,
        borderRadius: tokens.radius.card,
        overflow: 'hidden',
      }}
    >
      {rows.map((row, i) => (
        <Fragment key={isValidElement(row) ? row.key : i}>
          {i > 0 ? (
            <View
              style={{
                height: 1,
                marginHorizontal: 12,
                backgroundColor: tokens.color.divider,
              }}
            />
          ) : null}
          {row}
        </Fragment>
      ))}
    </View>
  );
}
