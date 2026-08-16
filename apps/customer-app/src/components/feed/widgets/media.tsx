import { Image } from 'expo-image';
import LottieView from 'lottie-react-native';
import * as React from 'react';
import * as ReactNative from 'react-native';
import { FlashList } from '@shopify/flash-list';
import {
  TYPE_URLS,
  isGlobalPmmWidget,
  isImageCardInfo,
  isLotteCardInfo,
  isLotteInfoLayoutCard,
  isMediaInfoLayoutCard,
  isVideoPopup,
  type Any,
  type LotteCardInfoValue,
  type LotteInfoLayoutCardItemStyleValue,
  type MediaInfoLayoutCardItemStyleValue,
  type StateWidgetCtaValue,
} from '../../../api/donor-envelope';
import { semanticFonts, tokens } from '../../../theme/tokens';
import { resolveServerMediaUri } from '../../../api/media';
import { ServerImageArtwork } from '../ServerImageArtwork';
import { SectionHeader } from '../../ui/SectionHeader';
import type { CardRenderer, CardRendererProps } from '../registry';

const { AccessibilityInfo, Pressable, Text, View } = ReactNative;

export const MEDIA_INFO_LAYOUT_CARD_TYPE_URL = TYPE_URLS.mediaInfoLayoutCard;
export const LOTTE_INFO_LAYOUT_CARD_TYPE_URL = TYPE_URLS.lotteInfoLayoutCard;
export const LOTTE_CARD_INFO_TYPE_URL = TYPE_URLS.lotteCardInfo;
export const VIDEO_POPUP_TYPE_URL = TYPE_URLS.videoPopup;
export const GLOBAL_PMM_WIDGET_TYPE_URL = TYPE_URLS.globalPmmWidget;

interface StaticMediaItem {
  url: string;
  title?: string;
  subtitle?: string;
  accessibilityLabel?: string;
  action?: StateWidgetCtaValue;
}

interface StaticMediaCardProps {
  item: StaticMediaItem;
  width: number | `${number}%`;
  aspectRatio: number;
  textBelow: boolean;
  onCtaPress?: (cta: StateWidgetCtaValue) => void;
}

interface LottieMediaItem {
  animationSource?: { uri: string };
  fallback: StaticMediaItem | null;
  title?: string;
  subtitle?: string;
  accessibilityLabel?: string;
  loop: boolean;
}

type MediaItem =
  | { kind: 'static'; media: StaticMediaItem }
  | { kind: 'lottie'; media: LottieMediaItem };

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null;
}

function nonEmptyString(value: unknown): string | undefined {
  return typeof value === 'string' && value.length > 0 ? value : undefined;
}

function aspectRatioFromString(value: string | undefined): number | null {
  if (!value) return null;
  const normalized = value.trim();
  const separator = normalized.includes(':')
    ? ':'
    : normalized.includes('/')
      ? '/'
      : null;
  if (separator) {
    const [width, height] = normalized.split(separator).map(Number);
    return width > 0 && height > 0 ? width / height : null;
  }
  const ratio = Number(normalized);
  return Number.isFinite(ratio) && ratio > 0 ? ratio : null;
}

function aspectRatioFromStyle(
  style:
    | MediaInfoLayoutCardItemStyleValue
    | LotteInfoLayoutCardItemStyleValue
    | null
    | undefined
): number | null {
  const height = style?.height;
  if (!height || typeof height.value_ !== 'number' || height.value_ <= 0) {
    return null;
  }
  const isRelativeToWidth =
    height.reference === 3 ||
    height.reference === 'RELATIVE_DIMENSION_REFERENCE_WIDTH';
  return isRelativeToWidth ? 1 / height.value_ : null;
}

function itemWidthFromStyle(
  style:
    | MediaInfoLayoutCardItemStyleValue
    | LotteInfoLayoutCardItemStyleValue
    | null
    | undefined,
  containerWidth: number
): number {
  const width = style?.width?.value_;
  if (typeof width !== 'number' || !Number.isFinite(width) || width <= 0) {
    return containerWidth;
  }
  const isAbsolute =
    style?.width?.type === 2 || style?.width?.type === 'TYPE_ABSOLUTE';
  return isAbsolute ? width : containerWidth * width;
}

function lotteStaticItem(value: LotteCardInfoValue): StaticMediaItem | null {
  const url =
    nonEmptyString(value.thumbnail) ?? nonEmptyString(value.lotte_fallback);
  if (!url) return null;
  return {
    url,
    title: nonEmptyString(value.title),
    subtitle: nonEmptyString(value.sub_title),
    accessibilityLabel:
      nonEmptyString(value.accessibility?.alt_text) ??
      nonEmptyString(value.title),
  };
}

function lotteMediaItem(value: LotteCardInfoValue): LottieMediaItem | null {
  const animationUrl = nonEmptyString(value.lotte_url);
  const fallback = lotteStaticItem(value);
  if (!animationUrl && !fallback) return null;

  const repeatCount = value.lotte_style?.repeat_count;
  return {
    animationSource: animationUrl ? { uri: animationUrl } : undefined,
    fallback,
    title: nonEmptyString(value.title),
    subtitle: nonEmptyString(value.sub_title),
    accessibilityLabel:
      nonEmptyString(value.accessibility?.alt_text) ??
      nonEmptyString(value.title),
    loop:
      typeof repeatCount === 'number' &&
      Number.isFinite(repeatCount) &&
      repeatCount !== 0,
  };
}

function nestedMediaItem(card: Any): MediaItem | null {
  if (isLotteCardInfo(card)) {
    const media = lotteMediaItem(card.value);
    return media ? { kind: 'lottie', media } : null;
  }
  if (!isImageCardInfo(card)) return null;

  const url =
    nonEmptyString(card.value.thumbnail) ??
    nonEmptyString(card.value.background_image) ??
    nonEmptyString(card.value.image_id);
  if (!url) return null;
  const accessibility = isRecord(card.value.accessibility)
    ? nonEmptyString(card.value.accessibility.alt_text)
    : undefined;
  return {
    kind: 'static',
    media: {
      url,
      title: nonEmptyString(card.value.title),
      subtitle:
        nonEmptyString(card.value.sub_title) ??
        nonEmptyString(card.value.description),
      accessibilityLabel:
        accessibility ??
        nonEmptyString(card.value.alt_text) ??
        nonEmptyString(card.value.title),
      action: card.value.action,
    },
  };
}

function MediaCopyOverlay({
  title,
  subtitle,
}: {
  title?: string;
  subtitle?: string;
}) {
  if (!title && !subtitle) return null;

  return (
    <View
      style={{
        position: 'absolute',
        right: 0,
        bottom: 0,
        left: 0,
        gap: tokens.space.paymentSubGap,
        padding: tokens.space.stateGap,
        backgroundColor: tokens.color.darkPopover,
      }}
    >
      {title ? (
        <Text
          className="font-figSemi"
          style={{
            color: tokens.color.surface,
            fontSize: tokens.type.body3.size,
            lineHeight: tokens.type.body3.lh,
          }}
          numberOfLines={2}
        >
          {title}
        </Text>
      ) : null}
      {subtitle ? (
        <Text
          className="font-fig"
          style={{
            color: tokens.color.surface,
            fontSize: tokens.type.caption.size,
            lineHeight: tokens.type.caption.lh,
          }}
          numberOfLines={2}
        >
          {subtitle}
        </Text>
      ) : null}
    </View>
  );
}

function StaticMediaCard({
  item,
  width,
  aspectRatio,
  textBelow,
  onCtaPress,
}: StaticMediaCardProps) {
  const onPress =
    item.action && onCtaPress ? () => onCtaPress(item.action!) : undefined;

  if (textBelow) {
    const content = (
      <View style={{ width }}>
        <ServerImageArtwork
          source={item.url}
          name={item.title ?? item.accessibilityLabel ?? ''}
          borderRadius={tokens.radius.card}
          style={{ width: '100%', aspectRatio: 1 }}
        />
        {item.title ? (
          <Text
            numberOfLines={2}
            style={{
              color: tokens.color.ink,
              fontFamily: semanticFonts.semibold,
              fontSize: tokens.type.body3.size,
              lineHeight: tokens.type.body3.lh,
              letterSpacing: tokens.type.body3.ls,
              marginTop: tokens.space.tileLabelGap,
              textAlign: 'center',
              includeFontPadding: false,
            }}
          >
            {item.title}
          </Text>
        ) : null}
      </View>
    );

    return onPress ? (
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={item.accessibilityLabel ?? item.title}
        android_ripple={tokens.ripple.onLight}
        onPress={onPress}
        style={{ width }}
      >
        {content}
      </Pressable>
    ) : (
      content
    );
  }

  const uri = resolveServerMediaUri(item.url);
  const card = uri ? (
    <View
      style={{
        aspectRatio,
        backgroundColor: tokens.color.grouped,
        borderRadius: tokens.radius.card,
        overflow: 'hidden',
      }}
    >
      <Image
        accessibilityLabel={item.accessibilityLabel}
        accessibilityRole="image"
        source={{ uri }}
        placeholder={{ blurhash: tokens.media.remotePlaceholderBlurhash }}
        contentFit="cover"
        transition={tokens.motion.imageTransition}
        style={{ flex: 1 }}
      />
      <MediaCopyOverlay title={item.title} subtitle={item.subtitle} />
    </View>
  ) : (
    <ServerImageArtwork
      source={item.url}
      name={item.title ?? item.accessibilityLabel ?? ''}
      borderRadius={tokens.radius.card}
      style={{ width: '100%', aspectRatio }}
      contentFit="cover"
    />
  );

  if (onPress) {
    return (
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={item.accessibilityLabel ?? item.title}
        onPress={onPress}
        style={{ width }}
      >
        {card}
      </Pressable>
    );
  }

  return (
    <View style={{ width }}>
      {card}
    </View>
  );
}

function LottieMediaCard({
  item,
  width,
  aspectRatio,
}: {
  item: LottieMediaItem;
  width: number | `${number}%`;
  aspectRatio: number;
}) {
  const [animationFailed, setAnimationFailed] = React.useState(false);
  const [reduceMotionEnabled, setReduceMotionEnabled] = React.useState<
    boolean | null
  >(null);

  React.useEffect(() => {
    let isMounted = true;
    void AccessibilityInfo.isReduceMotionEnabled()
      .then((enabled) => {
        if (isMounted) setReduceMotionEnabled(enabled);
      })
      .catch(() => {
        if (isMounted) setReduceMotionEnabled(false);
      });
    const subscription = AccessibilityInfo.addEventListener(
      'reduceMotionChanged',
      setReduceMotionEnabled
    );
    return () => {
      isMounted = false;
      subscription.remove();
    };
  }, []);

  if (
    !item.animationSource ||
    animationFailed ||
    reduceMotionEnabled === null ||
    (reduceMotionEnabled && item.fallback)
  ) {
    return item.fallback ? (
      <StaticMediaCard
        item={item.fallback}
        width={width}
        aspectRatio={aspectRatio}
        textBelow={false}
      />
    ) : null;
  }

  return (
    <View style={{ width }}>
      <View
        accessibilityLabel={item.accessibilityLabel}
        accessibilityRole="image"
        style={{
          aspectRatio,
          backgroundColor: tokens.color.grouped,
          borderRadius: tokens.radius.card,
          overflow: 'hidden',
        }}
      >
        <LottieView
          source={item.animationSource}
          autoPlay={!reduceMotionEnabled}
          loop={!reduceMotionEnabled && item.loop}
          onAnimationFailure={() => setAnimationFailed(true)}
          resizeMode="cover"
          style={{ flex: 1 }}
        />
        <MediaCopyOverlay title={item.title} subtitle={item.subtitle} />
      </View>
    </View>
  );
}

function MediaRail({
  items,
  itemWidth,
  aspectRatio,
  textBelow,
  onCtaPress,
}: {
  items: MediaItem[];
  itemWidth: number | `${number}%`;
  aspectRatio: number;
  textBelow: boolean;
  onCtaPress?: (cta: StateWidgetCtaValue) => void;
}) {
  return (
    <FlashList
      horizontal
      data={items}
      keyExtractor={(item, index) =>
        item.kind === 'static'
          ? `${item.media.url}-${index}`
          : `${item.media.animationSource?.uri ?? item.media.fallback?.url}-${index}`
      }
      renderItem={({ item }) => (
        item.kind === 'static' ? (
          <StaticMediaCard
            item={item.media}
            width={itemWidth}
            aspectRatio={aspectRatio}
            textBelow={textBelow}
            onCtaPress={onCtaPress}
          />
        ) : (
          <LottieMediaCard
            item={item.media}
            width={itemWidth}
            aspectRatio={aspectRatio}
          />
        )
      )}
      showsHorizontalScrollIndicator={false}
      contentContainerStyle={{
        gap: tokens.space.gridColumnGap,
        paddingHorizontal: tokens.space.feedEdge,
      }}
    />
  );
}

export function MediaInfoLayoutCardRenderer({
  card,
  header,
  onStateCtaPress,
}: CardRendererProps) {
  const { width: viewportWidth } = ReactNative.useWindowDimensions();
  if (!isMediaInfoLayoutCard(card)) return null;

  const aspectRatio =
    aspectRatioFromString(card.value.aspect_ratio) ??
    aspectRatioFromStyle(card.value.style);
  if (!aspectRatio) return null;
  const items = card.value.info
    .map(nestedMediaItem)
    .filter((item): item is MediaItem => item !== null);
  if (items.length === 0) return null;
  const headerTitle = typeof header?.title === 'string' ? header.title : undefined;
  const headerSubtitle = typeof header?.subtitle === 'string' ? header.subtitle : undefined;

  return (
    <View>
      {headerTitle ? (
        <SectionHeader title={headerTitle} subtitle={headerSubtitle} compact />
      ) : null}
      <MediaRail
        items={items}
        itemWidth={itemWidthFromStyle(
          card.value.style,
          Math.max(0, viewportWidth - tokens.space.feedEdge * 2)
        )}
        aspectRatio={aspectRatio}
        textBelow={
          card.value.media_grid_layout_type === 'MEDIA_INFO_WIDGET_TYPE_DEFAULT'
        }
        onCtaPress={onStateCtaPress}
      />
    </View>
  );
}

export function LotteInfoLayoutCardRenderer({ card }: CardRendererProps) {
  const { width: viewportWidth } = ReactNative.useWindowDimensions();
  if (!isLotteInfoLayoutCard(card)) return null;

  const aspectRatio = aspectRatioFromStyle(card.value.style);
  if (!aspectRatio) return null;
  const items = card.value.info
    .map(lotteMediaItem)
    .filter((item): item is LottieMediaItem => item !== null)
    .map((media): MediaItem => ({ kind: 'lottie', media }));
  if (items.length === 0) return null;

  return (
    <MediaRail
      items={items}
      itemWidth={itemWidthFromStyle(
        card.value.style,
        Math.max(0, viewportWidth - tokens.space.feedEdge * 2)
      )}
      aspectRatio={aspectRatio}
      textBelow={false}
    />
  );
}

export function LotteCardInfoRenderer({ card }: CardRendererProps) {
  if (!isLotteCardInfo(card)) return null;

  // [needs-state] This nested card's display aspect belongs to its enclosing
  // MediaInfoLayoutCard/LotteInfoLayoutCard style, so rendering it standalone
  // would require inventing geometry. The enclosing renderers own its fallback.
  return null;
}

export function VideoPopupRenderer({ card }: CardRendererProps) {
  if (!isVideoPopup(card)) return null;

  // [needs-state] Video playback, popup visibility, dismissal, looping, mute,
  // autoplay, position, and frequency-capping await a video dependency and an
  // explicit popup state owner. This renderer never opens or plays on render.
  const thumbnail = nonEmptyString(card.value.thumbnail);
  const aspectRatio = card.value.aspect_ratio;
  if (
    !thumbnail ||
    typeof aspectRatio !== 'number' ||
    !Number.isFinite(aspectRatio) ||
    aspectRatio <= 0
  ) {
    return null;
  }
  const ctaCopy = nonEmptyString(card.value.videos[0]?.cta?.text);

  return (
    <View style={{ paddingHorizontal: tokens.space.feedEdge }}>
      <View
        accessibilityLabel={ctaCopy}
        accessibilityRole="image"
        style={{
          aspectRatio,
          backgroundColor: tokens.color.grouped,
          borderRadius: tokens.radius.card,
          overflow: 'hidden',
        }}
      >
        <Image
          source={{ uri: thumbnail }}
          placeholder={{ blurhash: tokens.media.remotePlaceholderBlurhash }}
          contentFit="cover"
          transition={tokens.motion.imageTransition}
          style={{ flex: 1 }}
        />
        <View
          pointerEvents="none"
          style={{
            position: 'absolute',
            alignSelf: 'center',
            top: '50%',
            width: tokens.size.control,
            height: tokens.size.control,
            marginTop: -tokens.size.control / 2,
            borderRadius: tokens.radius.pill,
            alignItems: 'center',
            justifyContent: 'center',
            backgroundColor: tokens.color.darkPopover,
          }}
        >
          <Text
            style={{
              color: tokens.color.surface,
              fontSize: tokens.type.body1.size,
              lineHeight: tokens.type.body1.lh,
            }}
          >
            {'\u25B6'}
          </Text>
        </View>
        {ctaCopy ? (
          <View
            style={{
              position: 'absolute',
              right: 0,
              bottom: 0,
              left: 0,
              padding: tokens.space.stateGap,
              backgroundColor: tokens.color.darkPopover,
            }}
          >
            <Text
              className="font-figSemi"
              style={{
                color: tokens.color.surface,
                fontSize: tokens.type.body3.size,
                lineHeight: tokens.type.body3.lh,
              }}
              numberOfLines={2}
            >
              {ctaCopy}
            </Text>
          </View>
        ) : null}
      </View>
    </View>
  );
}

export function GlobalPmmWidgetRenderer({ card }: CardRendererProps) {
  if (!isGlobalPmmWidget(card)) return null;

  // [needs-state] Proto + wire identify a global frequency-capped sequence of a
  // story Lottie/background and an elongated logo, but do not establish its
  // feed geometry, visibility lifecycle, or composition. Rendering a guessed
  // inline card would be incorrect.
  return null;
}

export const MEDIA_WIDGET_RENDERERS: Record<string, CardRenderer> = {
  [MEDIA_INFO_LAYOUT_CARD_TYPE_URL]: MediaInfoLayoutCardRenderer,
  [LOTTE_INFO_LAYOUT_CARD_TYPE_URL]: LotteInfoLayoutCardRenderer,
  [LOTTE_CARD_INFO_TYPE_URL]: LotteCardInfoRenderer,
  [VIDEO_POPUP_TYPE_URL]: VideoPopupRenderer,
  [GLOBAL_PMM_WIDGET_TYPE_URL]: GlobalPmmWidgetRenderer,
};
