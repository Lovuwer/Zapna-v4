import { Text, View } from 'react-native';
import {
  TYPE_URLS,
  isOneTapSwiggyOneEntryPoint,
  type StateWidgetCtaValue,
} from '../../../api/donor-envelope';
import { semanticFonts, tokens } from '../../../theme/tokens';
import type { CardRendererProps } from '../registry';
import { ServerCta } from './states';

export const ONE_TAP_ENTRY_TYPE_URL =
  TYPE_URLS.oneTapSwiggyOneEntryPoint;

function hasDisplayString(value: string | undefined): value is string {
  return typeof value === 'string' && value.length > 0;
}

/**
 * The generated Cta message is entirely optional at the wire boundary. Navigation becomes
 * actionable only when the three fields used by the shared action owner are present; partial
 * proto-default messages remain decoded but inert.
 */
export function isActionableOneTapCta(
  value: unknown
): value is StateWidgetCtaValue {
  if (typeof value !== 'object' || value === null || Array.isArray(value)) {
    return false;
  }
  const cta = value as Record<string, unknown>;
  return (
    typeof cta.link === 'string' &&
    typeof cta.text === 'string' &&
    typeof cta.type === 'string'
  );
}

/**
 * Optional feed-declared membership entry.
 *
 * The wire's icon/background references and literal colour fields are deliberately not consumed:
 * the original assets are vendor identity, while Foundation 00 makes appearance ours. The server
 * still owns presence, visible copy, and the raw CTA handed to the one typed action channel.
 */
export function OneTapEntryRenderer({
  card,
  onStateCtaPress,
}: CardRendererProps) {
  if (!isOneTapSwiggyOneEntryPoint(card)) return null;

  const text = hasDisplayString(card.value.text)
    ? card.value.text
    : undefined;
  const cta = isActionableOneTapCta(card.value.cta)
    ? card.value.cta
    : null;
  if (!text && !cta) return null;

  return (
    <View style={styles.entry}>
      {text ? <Text style={styles.copy}>{text}</Text> : null}
      {cta ? (
        <ServerCta
          cta={cta}
          onPress={onStateCtaPress}
          style={styles.cta}
        />
      ) : null}
    </View>
  );
}

export const ONE_TAP_RENDERERS = {
  [ONE_TAP_ENTRY_TYPE_URL]: OneTapEntryRenderer,
} as const;

const styles = {
  entry: {
    backgroundColor: tokens.color.oneMint,
    borderColor: tokens.color.border,
    borderRadius: tokens.radius.card,
    borderWidth: tokens.size.hairline,
    marginHorizontal: tokens.space.feedEdge,
    marginTop: tokens.space.bannerTop,
    padding: tokens.space.feedEdge,
  },
  copy: {
    color: tokens.color.inkMax,
    fontFamily: semanticFonts.semibold,
    fontSize: tokens.type.body1.size,
    letterSpacing: tokens.type.body1.ls,
    lineHeight: tokens.type.body1.lh,
  },
  cta: {
    alignSelf: 'flex-start',
    marginTop: tokens.space.stateGap,
  },
} as const;
