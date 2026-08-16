import { Text, View } from 'react-native';

import { tokens } from '../../theme/tokens';

/**
 * One line, shown when the surface is rendering the last-good cache because the control plane
 * was unreachable (`isStaleFeed`).
 *
 * F-072: a failed pull-to-refresh looked exactly like a successful one — the spinner ran, the
 * list stayed, and the only trace was a `console.warn`. On a grocery app that gesture means
 * "is this still in stock / is the ETA still right", so answering it with stale content and a
 * confident face is the wrong answer.
 *
 * F-071: the same silence is what let Reorder present a cached empty response as a statement
 * about the user's account.
 *
 * A sibling above the content, never a wrapper: entering or leaving this state must not tear
 * down the scroll view (the SYS-17 B2 rule `ClosedBanner` already follows).
 */
export const STALE_FEED_MESSAGE = "Couldn't refresh — showing your last update";

export function StaleFeedNotice() {
  return (
    <View
      testID="feed-stale-notice"
      accessibilityRole="alert"
      accessibilityLiveRegion="polite"
      style={{
        marginHorizontal: tokens.space.feedEdge,
        marginTop: tokens.space.gridRowGap,
        paddingHorizontal: tokens.space.feedEdge,
        paddingVertical: tokens.space.stateGap,
        borderRadius: tokens.radius.card,
        backgroundColor: tokens.color.grouped,
      }}
    >
      <Text
        className="font-figMed"
        style={{
          color: tokens.color.ink2,
          fontSize: tokens.type.body2.size,
          lineHeight: tokens.type.body2.lh,
        }}
      >
        {STALE_FEED_MESSAGE}
      </Text>
    </View>
  );
}
