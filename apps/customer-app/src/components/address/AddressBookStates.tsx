import { ActivityIndicator, Pressable, Text, View } from 'react-native';
import { hapticTap } from '../../lib/haptics';
import { tokens } from '../../theme/tokens';

/**
 * The address book's non-populated states.
 *
 * Every one of them is `[needs-state]` (§E.2, §E.3, §E.5, §E.8) — the capture covers the populated
 * default and nothing else. BUILD-GOAL decision 2 splits the evidence floor by kind: wire data is a
 * hard floor, but *presentation* for a known wire shape may be authored and marked. The shapes here
 * are known — a successful list with zero records, a rejected fetch, a filter that matches nothing —
 * so the copy below is `[zapna-authored]` and deliberately plain.
 *
 * What stays unbuilt, because §E.2/§E.3 name them specifically:
 *
 * - **No shimmer skeleton.** §E.2 forbids inventing skeleton row count, line widths, radii,
 *   vertical positions and fade targets, which is the entire skeleton. A platform
 *   `ActivityIndicator` satisfies "expose one progress semantic" and invents no geometry. The
 *   recovered 2000 ms literal is parked in `tokens.motion.addressLoaderShimmer` for the day the
 *   pixels are captured — unused, not lost.
 * - **No illustrations.** §E.3 and §E.5 block the asset and its bounds outright.
 */

interface AddressNoticeProps {
  message: string;
  actionLabel?: string;
  onAction?: () => void;
  testID?: string;
}

/** One authored text state, optionally with one action. Shared by empty, error and no-match. */
export function AddressNotice({ message, actionLabel, onAction, testID }: AddressNoticeProps) {
  return (
    <View
      testID={testID}
      style={{
        flex: 1,
        alignItems: 'center',
        justifyContent: 'center',
        padding: tokens.space.addressScreenInset,
      }}
    >
      <Text
        className="font-fig"
        style={{
          textAlign: 'center',
          fontSize: tokens.type.addressRowBody.size,
          lineHeight: tokens.type.addressRowBody.lh,
          color: tokens.color.inkMuted,
          includeFontPadding: false,
        }}
      >
        {message}
      </Text>

      {actionLabel && onAction ? (
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={actionLabel}
          onPress={() => {
            hapticTap();
            onAction();
          }}
          style={{
            marginTop: tokens.space.addressActionTop,
            minHeight: tokens.size.addressInlineActionTarget,
            justifyContent: 'center',
          }}
        >
          <Text
            className="font-figBold"
            style={{
              fontSize: tokens.type.addressRowAction.size,
              lineHeight: tokens.type.addressRowAction.lh,
              color: tokens.color.accentInk,
              includeFontPadding: false,
            }}
          >
            {actionLabel}
          </Text>
        </Pressable>
      ) : null}
    </View>
  );
}

/** §E.2 — one progress semantic, no invented skeleton geometry. */
export function AddressBookLoading() {
  return (
    <View
      accessibilityRole="progressbar"
      accessibilityLabel="Loading your saved addresses"
      testID="address_book_loading"
      style={{ flex: 1, alignItems: 'center', justifyContent: 'center' }}
    >
      <ActivityIndicator color={tokens.color.primary} />
    </View>
  );
}

/**
 * `AddressFormPlaceholder` used to live here — a screen whose entire content was "This form is not
 * built yet. Its layout, fields and submit contract have not been captured." F-092: that is
 * build-tracker language shipped into the product, and it was the destination of all four
 * affordances on the address screen. The affordances and both routes are gone (see
 * `app/account/saved-addresses/index.tsx`), so the placeholder has nothing left to catch.
 */
