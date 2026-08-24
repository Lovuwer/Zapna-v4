import * as ReactNative from 'react-native';
import {
  TYPE_URLS,
  isNoItemWidget,
  isOOSItemCollectionCard,
  isOffersCard,
  isStressComms,
  type OfferPanelValue,
  type StateWidgetCtaValue,
} from '../../../api/donor-envelope';
import { tokens } from '../../../theme/tokens';
import { resolveIllustration } from '../../illustrations';
import { ProductRail } from '../../product/ProductRail';
import type { CardRendererProps } from '../registry';

const { Text, View } = ReactNative;
const Pressable = ReactNative.Pressable ?? ReactNative.View;

export const NO_ITEM_WIDGET_TYPE_URL = TYPE_URLS.noItemWidget;
export const OOS_ITEM_COLLECTION_CARD_TYPE_URL =
  TYPE_URLS.oosItemCollectionCard;
export const OFFERS_CARD_TYPE_URL = TYPE_URLS.offersCard;
export const STRESS_COMMS_TYPE_URL = TYPE_URLS.stressComms;

export interface StateWidgetRendererProps extends CardRendererProps {
  onStateCtaPress?: (cta: StateWidgetCtaValue) => void;
  onOOSActionPress?: () => void;
  onOfferCtaPress?: (cta: StateWidgetCtaValue) => void;
}

function hasDisplayString(value: string | undefined): value is string {
  return typeof value === 'string' && value.length > 0;
}

function accessibilityLabel(parts: (string | undefined)[]) {
  return parts.filter(hasDisplayString).join('\n');
}

/**
 * The one server-authored button. Exported because `ImageCardInfo` can carry the same `Cta` under
 * a different `type_url` — Wishlist sends its "Browse the store" action as an image card whose
 * wire box is button-sized, and that must render this control rather than a second look-alike.
 */
export function ServerCta({
  cta,
  onPress,
  style,
}: {
  cta: StateWidgetCtaValue;
  onPress?: (cta: StateWidgetCtaValue) => void;
  /** Caller geometry, appended last so a wire-sized box overrides the intrinsic one. */
  style?: ReactNative.StyleProp<ReactNative.ViewStyle>;
}) {
  if (!hasDisplayString(cta.text)) return null;
  const isDisabled = !onPress;

  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={cta.text}
      accessibilityState={{ disabled: isDisabled }}
      disabled={isDisabled}
      onPress={onPress ? () => onPress(cta) : undefined}
      style={[styles.cta, isDisabled && styles.ctaDisabled, style]}
    >
      <Text className="font-figBold" style={styles.ctaText}>
        {cta.text}
      </Text>
    </Pressable>
  );
}

/**
 * Resolved artwork above server-authored title and description, read as one summary.
 *
 * Shared because `ImageCardInfo` composes the same three fields under a different `type_url`
 * (`wishlist.md` §D.5 asks for "resolved Zapna-owned image" plus decoded accessibility, not a
 * second empty-state look). The art is decorative and marked `accessible={false}` — the server
 * text beside it carries the meaning, which is also why the two live in one summary node.
 *
 * Renders nothing when the media identity does not resolve and there is no text, so a caller can
 * use the return value to decide whether this composition applies at all.
 */
export function ServerEmptySummary({
  imageId,
  title,
  description,
}: {
  imageId: string | undefined;
  title: string | undefined;
  description: string | undefined;
}) {
  const Artwork = resolveIllustration(imageId);

  return (
    <View
      accessibilityRole="summary"
      accessibilityLabel={accessibilityLabel([title, description])}
      style={styles.emptySummary}
    >
      {Artwork && (
        <View style={styles.emptyIllustration} accessible={false}>
          <Artwork />
        </View>
      )}
      {hasDisplayString(title) && (
        <Text className="font-figBold" style={styles.emptyTitle}>
          {title}
        </Text>
      )}
      {hasDisplayString(description) && (
        <Text className="font-fig" style={styles.emptyDescription}>
          {description}
        </Text>
      )}
    </View>
  );
}

export function NoItemWidgetRenderer({
  card,
  onStateCtaPress,
}: StateWidgetRendererProps) {
  if (!isNoItemWidget(card)) return null;
  const { title, description, cta, image_id } = card.value;

  return (
    <View style={styles.emptyContainer}>
      <ServerEmptySummary imageId={image_id} title={title} description={description} />
      {cta && <ServerCta cta={cta} onPress={onStateCtaPress} />}
      {/* [needs-state] State-wide vertical geometry is still unmeasured; only Reorder has
          captured bounds (reorder.md §C.5). The media identity itself now resolves through
          components/illustrations — unknown identities and URLs render nothing. */}
    </View>
  );
}

export function OOSItemCollectionCardRenderer({
  card,
  onProductPress,
  onOOSActionPress,
}: StateWidgetRendererProps) {
  if (!isOOSItemCollectionCard(card)) return null;
  const { title, action_text, items } = card.value;

  return (
    <View
      accessibilityRole="summary"
      accessibilityLabel={accessibilityLabel([title, action_text])}
    >
      <ProductRail
        title={title}
        products={items.items}
        onCardPress={onProductPress}
        actionLabel={hasDisplayString(action_text) ? action_text : undefined}
        onAction={onOOSActionPress}
      />
      {/* [needs-state] OOSItemCollectionCard background_image placement,
          view_type geometry, and action behavior lack a captured surface. */}
    </View>
  );
}

function OfferPanel({
  panel,
  onCtaPress,
}: {
  panel: OfferPanelValue;
  onCtaPress?: (cta: StateWidgetCtaValue) => void;
}) {
  const { additional_info } = panel;

  return (
    <View
      style={styles.offerPanel}
      accessibilityRole="summary"
      accessibilityLabel={accessibilityLabel([
        panel.text,
        panel.sub_text,
        panel.offer_value,
        additional_info?.text,
        additional_info?.offer_value,
      ])}
    >
      {hasDisplayString(panel.text) && (
        <Text className="font-figBold" style={styles.offerTitle}>
          {panel.text}
        </Text>
      )}
      {hasDisplayString(panel.sub_text) && (
        <Text className="font-fig" style={styles.offerBody}>
          {panel.sub_text}
        </Text>
      )}
      {hasDisplayString(panel.offer_value) && (
        <Text
          testID="offer-value"
          className="font-figSemi"
          style={styles.offerValue}
        >
          {panel.offer_value}
        </Text>
      )}
      {additional_info && hasDisplayString(additional_info.text) && (
        <Text className="font-fig" style={styles.offerBody}>
          {additional_info.text}
        </Text>
      )}
      {additional_info && hasDisplayString(additional_info.offer_value) && (
        <Text
          testID="offer-additional-value"
          className="font-figSemi"
          style={styles.offerValue}
        >
          {additional_info.offer_value}
        </Text>
      )}
      {panel.cta && <ServerCta cta={panel.cta} onPress={onCtaPress} />}
      {/* [needs-state] Offer icon media geometry and server colour-to-semantic
          role mapping are not verified. Raw server colours are intentionally ignored. */}
    </View>
  );
}

export function OffersCardRenderer({
  card,
  onOfferCtaPress,
}: StateWidgetRendererProps) {
  if (!isOffersCard(card)) return null;

  return (
    <View
      style={styles.offersContainer}
      accessibilityRole="summary"
      accessibilityLabel={accessibilityLabel(
        card.value.offer_panels.flatMap((panel) => [
          panel.text,
          panel.sub_text,
          panel.offer_value,
        ])
      )}
    >
      {card.value.offer_panels.map((panel, index) => (
        <OfferPanel
          key={`${panel.type}-${index}`}
          panel={panel}
          onCtaPress={onOfferCtaPress}
        />
      ))}
    </View>
  );
}

export function StressCommsRenderer({
  card,
}: StateWidgetRendererProps) {
  if (!isStressComms(card) || !hasDisplayString(card.value.text)) return null;

  return (
    <View
      accessibilityRole="alert"
      accessibilityLabel={card.value.text}
      style={styles.stressComms}
    >
      <Text className="font-figSemi" style={styles.stressText}>
        {card.value.text}
      </Text>
      {/* [needs-state] StressComms icon placement, gradient-role mapping, and
          auto-close lifecycle have no verified geometry/host behavior. */}
    </View>
  );
}

export const STATE_WIDGET_RENDERERS = {
  [NO_ITEM_WIDGET_TYPE_URL]: NoItemWidgetRenderer,
  [OOS_ITEM_COLLECTION_CARD_TYPE_URL]: OOSItemCollectionCardRenderer,
  [OFFERS_CARD_TYPE_URL]: OffersCardRenderer,
  [STRESS_COMMS_TYPE_URL]: StressCommsRenderer,
} as const;

const styles = {
  emptyContainer: {
    alignItems: 'center',
    paddingHorizontal: tokens.space.feedEdge,
    paddingVertical: tokens.space.bannerTop,
  },
  emptySummary: {
    alignItems: 'center',
    alignSelf: 'stretch',
  },
  emptyIllustration: {
    marginBottom: tokens.space.bannerTop,
  },
  emptyTitle: {
    color: tokens.color.inkMax,
    fontSize: tokens.type.emptyStateTitle.size,
    lineHeight: tokens.type.emptyStateTitle.lh,
    letterSpacing: tokens.type.emptyStateTitle.ls,
    textAlign: 'center',
  },
  emptyDescription: {
    color: tokens.color.inkMuted,
    fontSize: tokens.type.subtitle.size,
    lineHeight: tokens.type.subtitle.lh,
    letterSpacing: tokens.type.subtitle.ls,
    marginTop: tokens.space.stateGap,
    textAlign: 'center',
  },
  cta: {
    alignItems: 'center',
    alignSelf: 'center',
    backgroundColor: tokens.color.primary,
    borderRadius: tokens.radius.btn,
    justifyContent: 'center',
    marginTop: tokens.space.bannerTop,
    minHeight: tokens.size.control,
    paddingHorizontal: tokens.space.feedEdge,
  },
  ctaDisabled: {
    opacity: tokens.opacity.disabled,
  },
  ctaText: {
    color: tokens.color.onPrimary,
    fontSize: tokens.type.cta.size,
    lineHeight: tokens.type.cta.lh,
    letterSpacing: tokens.type.cta.ls,
  },
  offersContainer: {
    gap: tokens.space.stateGap,
    marginHorizontal: tokens.space.feedEdge,
    marginTop: tokens.space.bannerTop,
  },
  offerPanel: {
    backgroundColor: tokens.color.surface,
    borderColor: tokens.color.border,
    borderRadius: tokens.radius.card,
    borderWidth: tokens.size.hairline,
    padding: tokens.space.feedEdge,
  },
  offerTitle: {
    color: tokens.color.ink,
    fontSize: tokens.type.body1.size,
    lineHeight: tokens.type.body1.lh,
    letterSpacing: tokens.type.body1.ls,
  },
  offerBody: {
    color: tokens.color.ink2,
    fontSize: tokens.type.body2.size,
    lineHeight: tokens.type.body2.lh,
    letterSpacing: tokens.type.body2.ls,
    marginTop: tokens.space.stateGap,
  },
  offerValue: {
    color: tokens.color.savings,
    fontSize: tokens.type.body1.size,
    lineHeight: tokens.type.body1.lh,
    letterSpacing: tokens.type.body1.ls,
    marginTop: tokens.space.stateGap,
  },
  stressComms: {
    backgroundColor: tokens.color.alertSub,
    borderColor: tokens.color.alert,
    borderRadius: tokens.radius.tile,
    borderWidth: tokens.size.hairline,
    marginHorizontal: tokens.space.feedEdge,
    marginTop: tokens.space.stateGap,
    padding: tokens.space.stateGap,
  },
  stressText: {
    color: tokens.color.alert,
    fontSize: tokens.type.body2.size,
    lineHeight: tokens.type.body2.lh,
    letterSpacing: tokens.type.body2.ls,
  },
} as const;
