import { type ReactNode, useState } from 'react';
import { FlatList, Pressable, Text, View, useWindowDimensions } from 'react-native';
import {
  TYPE_URLS,
  isGridWidget,
  isImageInfoLayoutCard,
  isImageCardInfo,
  isItemCollectionCard,
  hasCard,
  type Analytics,
  type Any,
  type CardInfo,
  type GridWidget,
  type ItemCollectionCard,
  type ItemStyleValue,
} from '../../api/envelope';
import { isControlScale, resolveItemSize, resolvePadding } from './dimension';
import { imageInfoCollectionMetrics } from './imageInfoCollectionLayout';
import { resolveImageCardPresentation } from './imageCardPresentation';
import {
  isStackedWidget,
  type StackedInfoValue,
  type StackedWidget,
  type StateWidgetCtaValue,
} from '../../api/donor-envelope';
import { DETAIL_CARD_RENDERERS } from './widgets/detail';
import { LAYOUT_CARD_RENDERERS } from './widgets/layout';
import { MEDIA_WIDGET_RENDERERS } from './widgets/media';
import { NAVIGATION_RENDERERS } from './widgets/navigation';
import { ONE_TAP_RENDERERS } from './widgets/oneTap';
import { PATHWAY_RENDERERS } from './widgets/pathways';
import { SEARCH_CARD_RENDERERS } from './widgets/search';
import { STATE_WIDGET_RENDERERS, ServerCta, ServerEmptySummary } from './widgets/states';
import { resolveIllustration } from '../illustrations';
import { PromoBanner } from '../home/PromoBanner';
import { ProductArtwork } from '../product/ProductArtwork';
import { ProductRail } from '../product/ProductRail';
import { SectionHeader } from '../ui/SectionHeader';
import { ServerImageArtwork } from './ServerImageArtwork';
import { resolveServerColorRole, semanticFonts, tokens } from '../../theme/tokens';
import type { Product } from '../../api/types';
import {
  FALLBACK_TILE_VARIANT as nullTileVariant,
  resolveTileVariant as resolveVariant,
} from './tileVariants';

type Layout = GridWidget['value']['layout'];
type Header = GridWidget['value']['header_'];

export interface FeedRendererProps {
  tileBg?: string;
  onProductPress?: (product: Product) => void;
  /**
   * The one press channel for every server-authored `Cta`, whichever widget carries it. Lives on
   * the feed boundary rather than on the state renderers alone because `CardInfoRenderer` is the
   * only path a screen has to reach them; without it a screen cannot hand a resolved destination
   * to `NoItemWidgetRenderer`, and the CTA renders permanently disabled. Omitting it is still
   * meaningful — an unresolvable action disables the CTA.
   *
   * The handler receives the raw `Cta` because the action can be nested arbitrarily deep
   * (`GridWidget` → `ImageInfoLayoutCard` → `ImageCardInfo.action`); resolution to a typed route
   * stays with the screen, via `resolveCtaDestination`.
   */
  onStateCtaPress?: (cta: StateWidgetCtaValue) => void;
}

export interface CardRendererProps extends FeedRendererProps {
  card: Any;
  layout: Layout | null;
  header: Header;
  analytics: Analytics | null;
  /**
   * `ImageInfoLayoutCard.style` travels with the container, not the card, so the nested
   * `ImageCardInfo` renderer can only see it if the container hands it down.
   */
  itemStyle?: ItemStyleValue;
  /** A collection parent can own spacing and hand its resolved tile width to the nested card. */
  containerWidth?: number;
  /** Server-owned collection geometry selects compact taxonomy cells from full-width banners. */
  collectionColumns?: number;
  /** Defaults to true for standalone cards; collection children keep one shared outer inset. */
  ownsPadding?: boolean;
}

export type CardRenderer = (props: CardRendererProps) => ReactNode;

interface TileVariantProps {
  card: ItemCollectionCard;
  layout: Layout;
  header: Header;
  analytics: Analytics;
  onProductPress?: (product: Product) => void;
}

export type TileVariant = (props: TileVariantProps) => ReactNode;

function ImageCardInfoRenderer({
  card,
  layout,
  itemStyle,
  onStateCtaPress,
  containerWidth: containerWidthOverride,
  collectionColumns,
  ownsPadding = true,
}: CardRendererProps) {
  const { width: viewportWidth } = useWindowDimensions();
  if (!isImageCardInfo(card)) return null;

  const {
    image_id,
    thumbnail,
    background_image,
    title,
    sub_title,
    action,
    accessibility,
    alt_text,
  } = card.value;

  // Spacing and size come off the wire, not off a screen constant: `Layout.container_padding` and
  // `ImageInfoLayoutCard.ItemStyle` are what carry Wishlist's 33/50/22/100 dp insets and its
  // 1.352751 / 0.142395 height ratios (`wishlist.md` §B.4, §C.3, §D.5). Tokens are the fallback
  // for the responses that omit them, which is every Home banner captured so far.
  const padding = resolvePadding(layout?.container_style?.container_padding ?? layout?.widget_padding, {
    horizontal: tokens.space.feedEdge,
    top: tokens.space.bannerTop,
    bottom: 0,
  });
  const containerWidth =
    containerWidthOverride ?? viewportWidth - padding.paddingLeft - padding.paddingRight;
  const { width, height } = resolveItemSize(itemStyle, containerWidth);
  const frameStyle = ownsPadding ? padding : undefined;

  if (resolveImageCardPresentation(collectionColumns) === 'compact-tile') {
    const content = (
      <View style={{ width }}>
        <ServerImageArtwork
          source={thumbnail ?? background_image ?? image_id}
          name={title ?? alt_text ?? ''}
          borderRadius={tokens.radius.card}
          style={{
            backgroundColor: tokens.color.surface,
            width: '100%',
            height: height ?? tokens.size.categoriesCategoryImage,
          }}
        />
        {title ? (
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
            {title}
          </Text>
        ) : null}
      </View>
    );
    const accessibilityLabel =
      accessibility?.alt_text_cta ?? accessibility?.alt_text ?? alt_text ?? title;

    return (
      <View style={frameStyle}>
        {action && onStateCtaPress ? (
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={accessibilityLabel}
            android_ripple={tokens.ripple.onLight}
            onPress={() => onStateCtaPress(action)}
            style={{ width }}
          >
            {content}
          </Pressable>
        ) : (
          content
        )}
      </View>
    );
  }

  // A media identity the illustration registry owns is the approved creative for this card
  // (`wishlist.md` §D.5: "resolved Zapna-owned image", routed through the project resolver). The
  // server's title/sub_title then sit beside the art in wire order rather than composited over it,
  // which is what §D.5 forbids until a widget separates those fields — and this one does.
  //
  // Unresolved identities keep the gradient banner below. `resolveIllustration` returns null for
  // anything it does not own, including any URL, so Home's promo cards are untouched. Both arms
  // select on the server's own media identity through a registry, never on a screen or campaign id.
  if (resolveIllustration(image_id)) {
    return (
      <View style={[frameStyle, { alignItems: 'center' }]}>
        {/* `minHeight`, not `height`: the wire box is the captured creative's frame, and this
            composition is native text that must still be free to grow at large font scales. */}
        <View style={{ width, minHeight: height, justifyContent: 'center' }}>
          <ServerEmptySummary imageId={image_id} title={title} description={sub_title} />
        </View>
      </View>
    );
  }

  // A wire box at control scale carrying an action is a button, not a banner — see
  // `isControlScale`. Both arms select on what the server sent, never on which screen is hosting.
  if (action && isControlScale(height, tokens.size.control)) {
    return (
      <View style={frameStyle}>
        <ServerCta
          cta={action}
          onPress={onStateCtaPress}
          style={{ width, height, alignSelf: 'center' }}
        />
      </View>
    );
  }

  return (
    <View style={frameStyle}>
      <PromoBanner
        headline={title ?? ''}
        width={width}
        height={height ?? width * tokens.media.bannerAspectRatio}
        kicker={sub_title}
        // The banner is promotional creative, so its backdrop is the PROMOTIONAL role, not the
        // PRIMARY one. `primary` is the control accent — it is what an ADD, a CTA and an active
        // tab are made of — and a full-bleed slab of it beside those controls says "control"
        // about a piece of content, which is the one thing the accent must never say. These are
        // the two roles `feeds.ts`/`stores.ts` author for every hero (`BACKDROP_PROMOTIONAL` →
        // `BACKDROP_DEEP`); they are resolved here rather than read off `card.value` because
        // `cards.ts` does not put the authored creative block on the wire yet. When it does,
        // both stops become `resolveServerColorRole` calls and this default falls away.
        colors={[tokens.color.megaSkin, tokens.color.chrome]}
        textColor={resolveServerColorRole(card.value.title_color_role, tokens.color.surface)}
        // §D.5: expose the card as one accessible button, labelled by the server's own
        // accessibility fields. Field 8 supersedes field 7; the headline is the last resort.
        accessibilityLabel={accessibility?.alt_text_cta ?? accessibility?.alt_text ?? alt_text}
        // The server already authors the destination's label; it was reaching the client as an
        // accessibility string only, so sighted users got two lines of text on a slab.
        ctaText={action?.text}
        // "native Pressable only when action exists" — and only when a screen supplied a handler,
        // so an unhosted card renders inert rather than tappable-but-dead.
        onPress={action && onStateCtaPress ? () => onStateCtaPress(action) : undefined}
      />
    </View>
  );
}

function ImageInfoLayoutCardRenderer({
  card,
  layout,
  header,
  ...props
}: CardRendererProps) {
  const { width: viewportWidth } = useWindowDimensions();
  if (!isImageInfoLayoutCard(card)) return null;
  if (card.value.info.length === 0) return null;

  const padding = resolvePadding(
    layout?.container_style?.container_padding ?? layout?.widget_padding,
    {
      horizontal: tokens.space.feedEdge,
      top: header ? 0 : tokens.space.bannerTop,
      bottom: 0,
    }
  );
  const metrics = imageInfoCollectionMetrics(
    viewportWidth,
    layout?.columns,
    padding.paddingLeft,
    padding.paddingRight,
    tokens.space.gridColumnGap
  );
  const headerTitle = typeof header?.title === 'string' ? header.title : undefined;
  const headerSubtitle = typeof header?.subtitle === 'string' ? header.subtitle : undefined;

  return (
    <View>
      {headerTitle ? (
        <SectionHeader title={headerTitle} subtitle={headerSubtitle} compact />
      ) : null}
      <View
        style={{
          ...padding,
          flexDirection: 'row',
          flexWrap: 'wrap',
          columnGap: tokens.space.gridColumnGap,
          rowGap: tokens.space.gridRowGap,
        }}
      >
        {card.value.info.map((item, index) => (
          <View key={`${item.image_id}:${index}`} style={{ width: metrics.itemWidth }}>
            <ImageCardInfoRenderer
              {...props}
              card={{ type_url: TYPE_URLS.imageCardInfo, value: item }}
              layout={layout}
              header={null}
              itemStyle={card.value.style}
              containerWidth={metrics.itemWidth}
              collectionColumns={metrics.columns}
              ownsPadding={false}
            />
          </View>
        ))}
      </View>
    </View>
  );
}

function ProductRailTile({ card, layout, header, onProductPress }: TileVariantProps) {
  return (
    <ProductRail
      title={card.value.title}
      products={card.value.items}
      columns={layout.columns}
      onCardPress={onProductPress}
    />
  );
}

function ItemCollectionCardRenderer({
  card,
  layout,
  header,
  analytics,
  onProductPress,
}: CardRendererProps) {
  if (
    !isItemCollectionCard(card) ||
    !layout ||
    !analytics
  ) {
    return null;
  }

  const TileVariant = resolveTileVariant(card.value.view_type);
  return (
    <TileVariant
      card={card}
      layout={layout}
      header={header}
      analytics={analytics}
      onProductPress={onProductPress}
    />
  );
}

type StackedTabVariant = (props: {
  widget: StackedWidget;
  selectedTabId: string | undefined;
  onSelectTab: (tabId: string) => void;
}) => ReactNode;

/** The only recovered StackedWidget presentation. Unknown enum values intentionally render nothing. */
export const STACKED_TAB_VARIANTS: Record<string, StackedTabVariant> = {
  5: StackedImageWithTextBelowCentered,
};

export const FALLBACK_STACKED_TAB_VARIANT: StackedTabVariant = () => null;

export function resolveStackedTabVariant(tabType: string | number | undefined): StackedTabVariant {
  return tabType === undefined
    ? FALLBACK_STACKED_TAB_VARIANT
    : STACKED_TAB_VARIANTS[String(tabType)] ?? FALLBACK_STACKED_TAB_VARIANT;
}

/** Server IDs are the sole association between a tab and its content; neither array order nor title participates. */
export function stackedInfoForTab(
  info: readonly StackedInfoValue[],
  tabId: string | undefined,
): StackedInfoValue | undefined {
  return tabId === undefined ? undefined : info.find((entry) => entry.tab_id === tabId);
}

function StackedImageWithTextBelowCentered({ widget, selectedTabId, onSelectTab }: Parameters<StackedTabVariant>[0]) {
  return (
    <View style={{ backgroundColor: resolveServerColorRole(widget.value.tab_style?.tab_bg_color, tokens.color.grouped) }}>
      <FlatList
        data={widget.value.tabs}
        horizontal
        showsHorizontalScrollIndicator={false}
        keyExtractor={(tab, index) => tab.id ?? `stacked-tab-${index}`}
        contentContainerStyle={{ padding: tokens.space.tileInset, columnGap: tokens.space.gridColumnGap }}
        renderItem={({ item, index }) => {
          const tabId = item.id;
          const selected = tabId !== undefined && tabId === selectedTabId;
          return (
            <Pressable
              accessibilityRole="tab"
              // F-044. Role and selected state were already here; the set position was not, so a
              // screen reader announced "Dairy and paneer, selected" with no way to tell how many
              // collections the row holds or where in it you are. Same phrasing the bottom bar uses.
              accessibilityLabel={`${item.title ?? ''}, tab ${index + 1} of ${widget.value.tabs.length}`}
              accessibilityState={{ selected }}
              disabled={tabId === undefined}
              onPress={tabId === undefined ? undefined : () => onSelectTab(tabId)}
              style={{
                alignItems: 'center',
                backgroundColor: selected ? tokens.color.primary : tokens.color.surface,
                borderColor: selected ? tokens.color.accentInk : tokens.color.border,
                borderRadius: tokens.radius.btn,
                borderWidth: tokens.size.hairline,
                padding: tokens.space.tileInset,
              }}
            >
              <ProductArtwork name={item.title ?? ''} size={tokens.size.plpHeaderIcon} />
              {item.title ? (
                <Text
                  numberOfLines={2}
                  style={{
                    color: selected ? tokens.color.onPrimary : tokens.color.ink,
                    // Selection was signalled by fill colour alone (WCAG 1.4.1). The weight change
                    // gives it a second, non-colour channel, matching the PLP rail's treatment.
                    fontFamily: selected ? semanticFonts.semibold : semanticFonts.medium,
                    fontSize: tokens.type.body3.size,
                    lineHeight: tokens.type.body3.lh,
                    letterSpacing: tokens.type.body3.ls,
                    marginTop: tokens.space.tileLabelGap,
                    textAlign: 'center',
                  }}
                >
                  {item.title}
                </Text>
              ) : null}
            </Pressable>
          );
        }}
      />
    </View>
  );
}

function StackedWidgetRenderer(props: CardRendererProps) {
  const { card } = props;
  const [selectedTabId, setSelectedTabId] = useState(() =>
    isStackedWidget(card) ? card.value.tabs.find((tab) => tab.selected === true)?.id : undefined,
  );
  if (!isStackedWidget(card)) return null;

  const TabVariant = resolveStackedTabVariant(card.value.tab_style?.tab_type);
  const hasKnownTabVariant = TabVariant !== FALLBACK_STACKED_TAB_VARIANT;
  const selectedInfo = hasKnownTabVariant
    ? stackedInfoForTab(card.value.info, selectedTabId)
    : undefined;
  const selectedCard = selectedInfo?.stacked_details?.item_collection_card;
  const selectedCta = selectedInfo?.cta_detail?.text_cta;

  return (
    <View>
      {/* One owner for the section title, and it has to be the rail. `header_.title` is authored
          equal to the *initially* selected tab, so printing it here duplicates the rail's heading
          on first paint and contradicts it after every tab switch — the switch is client-side and
          nothing rewrites the server string. Only the rail knows which collection is showing. */}
      {hasKnownTabVariant ? (
        <TabVariant widget={card} selectedTabId={selectedTabId} onSelectTab={setSelectedTabId} />
      ) : null}
      {selectedCard ? (
        <ItemCollectionCardRenderer
          {...props}
          card={{ type_url: TYPE_URLS.itemCollectionCard, value: selectedCard }}
          layout={selectedInfo?.layout as Layout}
          header={null}
          analytics={card.value.analytics ?? null}
        />
      ) : null}
      {selectedCta ? <ServerCta cta={selectedCta} onPress={props.onStateCtaPress} /> : null}
    </View>
  );
}

/**
 * Schema drift stays safe in production but cannot hide during development.
 * `type_url` is server data and is displayed verbatim for diagnosis.
 */
export function UnknownWidgetDiagnostic({ card }: Pick<CardRendererProps, 'card'>) {
  if (typeof __DEV__ === 'undefined' || !__DEV__) return null;

  return (
    <View
      accessibilityRole="summary"
      style={{
        marginHorizontal: tokens.space.feedEdge,
        marginTop: tokens.space.stateGap,
        padding: tokens.space.stateGap,
        borderWidth: 1,
        borderColor: tokens.color.alert,
        borderRadius: tokens.radius.tile,
      }}
    >
      <Text className="font-figSemi text-alert text-xs">Unknown widget</Text>
      <Text className="font-fig text-ink2 text-xs">{card.type_url}</Text>
    </View>
  );
}

function GridWidgetRenderer(props: CardRendererProps) {
  const { card } = props;
  if (!isGridWidget(card)) return <UnknownWidgetDiagnostic card={card} />;

  return (
    <>
      {card.value.grid_elements ? (() => {
        const child = card.value.grid_elements.info_with_style;
        const Renderer = resolveCardRenderer(child.type_url);
        return <Renderer {...props} card={child} layout={card.value.layout} header={card.value.header_ ?? props.header} analytics={card.value.analytics ?? props.analytics} />;
      })() : card.value.image_grid_cards ? <ImageInfoLayoutCardRenderer {...props} card={{ type_url: TYPE_URLS.imageInfoLayoutCard, value: card.value.image_grid_cards }} layout={card.value.layout} header={card.value.header_} analytics={card.value.analytics} /> : null}
    </>
  );
}

export const FALLBACK_CARD_RENDERER: CardRenderer = UnknownWidgetDiagnostic;

/** Known OIC variants select their presentation without coupling it to card content. */
export const TILE_VARIANTS: Record<string, TileVariant> = {
  VIEW_TYPE_OIC_V4_LITE: ProductRailTile,
  VIEW_TYPE_OIC_V4: ProductRailTile,
};

/** Unknown tile variants intentionally render nothing rather than an error state. */
export const FALLBACK_TILE_VARIANT: TileVariant = nullTileVariant;

export const CARD_RENDERERS: Record<string, CardRenderer> = {
  [TYPE_URLS.gridWidget]: GridWidgetRenderer,
  [TYPE_URLS.imageCardInfo]: ImageCardInfoRenderer,
  [TYPE_URLS.imageInfoLayoutCard]: ImageInfoLayoutCardRenderer,
  [TYPE_URLS.itemCollectionCard]: ItemCollectionCardRenderer,
  [TYPE_URLS.stackedWidget]: StackedWidgetRenderer,
  ...NAVIGATION_RENDERERS,
  ...ONE_TAP_RENDERERS,
  ...PATHWAY_RENDERERS,
  ...MEDIA_WIDGET_RENDERERS,
  ...STATE_WIDGET_RENDERERS,
  ...LAYOUT_CARD_RENDERERS,
  ...DETAIL_CARD_RENDERERS,
  ...SEARCH_CARD_RENDERERS,
};

export function resolveCardRenderer(typeUrl: string): CardRenderer {
  return CARD_RENDERERS[typeUrl] ?? FALLBACK_CARD_RENDERER;
}

export function resolveTileVariant(viewType: string): TileVariant {
  return resolveVariant(viewType, TILE_VARIANTS, FALLBACK_TILE_VARIANT);
}

/** Registry entry point for both top-level Any cards and GridWidget-contained nested Any cards. */
export function CardInfoRenderer({
  cardInfo,
  ...rendererProps
}: FeedRendererProps & { cardInfo: CardInfo }) {
  if (!hasCard(cardInfo)) return <UnknownWidgetDiagnostic card={{ type_url: 'card-info-oneof', value: cardInfo }} />;
  const Renderer = resolveCardRenderer(cardInfo.card.type_url);
  return (
    <Renderer
      {...rendererProps}
      card={cardInfo.card}
      layout={null}
      header={null}
      analytics={null}
    />
  );
}
