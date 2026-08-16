import { Text, View } from 'react-native';
import { Image } from 'expo-image';
import type { UnserviceableBanner } from '../../api/serviceability';
import { tokens, withAlpha } from '../../theme/tokens';
import { bannerLines } from './homeState';

/**
 * The SYS-17 degraded-state banner (home.md §3.8 / H4 / §6.B).
 *
 * Every word here is server-authored except the `Sorry, we are CLOSED` sign, which is Home's
 * own `[P]` treatment. Lines the operator left blank are omitted rather than printed as `''`
 * (SYS-17 A4-empty), and every line is truncated: the wire strings are unbounded, so an
 * over-long title must not be allowed to push the feed off-screen (SYS-17 B2).
 *
 * Rendered as a *sibling* above the feed, never as a wrapper around it — entering or leaving
 * this state must not tear down the scroll view (SYS-17 B2).
 */

/** Home's own `[P]` sign copy — the only string on this surface Home authors. */
export const CLOSED_SIGN = 'Sorry, we are CLOSED';

const LINE_CLAMP = [2, 2, 3] as const;

export function ClosedBanner({ banner }: { banner: UnserviceableBanner | null }) {
  const lines = bannerLines(banner);
  // A banner with no lines at all still renders the sign: the state itself is the message.
  const imageId = banner?.imageId ?? '';

  return (
    <View
      testID="home-closed-banner"
      accessibilityRole="alert"
      accessibilityLiveRegion="polite"
      style={{
        marginHorizontal: tokens.space.feedEdge,
        marginTop: tokens.space.gridRowGap,
        borderRadius: tokens.radius.card,
        backgroundColor: tokens.color.darkPopover,
        flexDirection: 'row',
        alignItems: 'center',
        overflow: 'hidden',
      }}
    >
      <View style={{ flex: 1, padding: tokens.space.feedEdge }}>
        {lines.map((line, index) => (
          <Text
            key={line}
            numberOfLines={LINE_CLAMP[index] ?? LINE_CLAMP[LINE_CLAMP.length - 1]}
            ellipsizeMode="tail"
            className={index === 0 ? 'font-figBold' : 'font-fig'}
            style={{
              marginTop: index === 0 ? 0 : tokens.space.stateGap / 2,
              color: index === 0 ? tokens.color.surface : withAlpha(tokens.color.surface, 0.7),
              fontSize: index === 0 ? tokens.type.body1.size : tokens.type.body2.size,
              lineHeight: index === 0 ? tokens.type.body1.lh : tokens.type.body2.lh,
            }}
          >
            {line}
          </Text>
        ))}
      </View>

      {/* Right-hand block: its right edge is the card's right edge, which sits one
          `feedEdge` (16 dp) in from the screen — home.md §6.B. */}
      <View style={{ alignItems: 'flex-end', justifyContent: 'center' }}>
        {/* `imageId === ''` means the operator shipped no illustration: text-only, no slot
            (SYS-17 A5). Resolving an id to a URL is SYS-35's, not Home's. */}
        {imageId !== '' && (
          <Image
            source={{ uri: imageId }}
            contentFit="contain"
            transition={tokens.motion.imageTransition}
            style={{
              width: tokens.size.emptyStateIllustration,
              height: tokens.size.emptyStateIllustration,
            }}
          />
        )}
        <View
          testID="home-closed-sign"
          style={{
            marginTop: imageId === '' ? 0 : tokens.space.stateGap,
            marginRight: 0,
            paddingHorizontal: tokens.space.tileLabelGap,
            paddingVertical: tokens.space.stateGap / 2,
            borderTopLeftRadius: tokens.radius.btn,
            borderBottomLeftRadius: tokens.radius.btn,
            backgroundColor: tokens.color.surface,
            maxWidth: tokens.size.emptyStateIllustration + tokens.space.feedEdge,
          }}
        >
          <Text
            className="font-figBold"
            style={{
              color: tokens.color.inkMax,
              fontSize: tokens.type.overline.size,
              lineHeight: tokens.type.overline.lh,
              letterSpacing: tokens.type.overline.ls,
            }}
          >
            {CLOSED_SIGN}
          </Text>
        </View>
      </View>
    </View>
  );
}
