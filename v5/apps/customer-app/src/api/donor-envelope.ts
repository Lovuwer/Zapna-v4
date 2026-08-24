import type { Product } from './types';
import type { SearchFacetOption } from './search';

export type { SearchFacetOption } from './search';

const GANDALF = 'type.googleapis.com/swiggy.gandalf.widgets.v2.';
const INSTAMART = 'type.googleapis.com/swiggy.im.v1.';
/** A configuration-carried namespace, not a food-surface exclusion (`renderers/stacked-widget.md` §A). */
const FOOD_V2 = 'type.googleapis.com/swiggy.presentation.food.v2.';

/**
 * Recovered protobuf Any vocabulary. A constant does not imply renderer support: the
 * registry intentionally diagnoses unknown/unimplemented widgets in development.
 */
export const TYPE_URLS = {
  backgroundLayoutWidget: `${GANDALF}BackgroundLayoutWidget`,
  bottomBar: `${GANDALF}BottomBar`,
  globalAutoSuggestion: `${GANDALF}GlobalAutoSuggestion`,
  globalPmmWidget: `${GANDALF}GlobalPmmWidget`,
  gridWidget: `${GANDALF}GridWidget`,
  header: `${GANDALF}Header`,
  imageInfoLayoutCard: `${GANDALF}ImageInfoLayoutCard`,
  imageCardInfo: `${GANDALF}ImageInfoLayoutCard.ImageCardInfo`,
  inlineViewFilterSortWidget: `${GANDALF}InlineViewFilterSortWidget`,
  label: `${GANDALF}Label`,
  lotteCardInfo: `${GANDALF}LotteInfoLayoutCard.LotteCardInfo`,
  lotteInfoLayoutCard: `${GANDALF}LotteInfoLayoutCard`,
  mediaInfoLayoutCard: `${GANDALF}MediaInfoLayoutCard`,
  navCollectionWidget: `${GANDALF}NavCollectionWidget`,
  /**
   * Distinct from `im.v1.NavigationCard` below — never conflate them
   * (`search-results.md:405`). The generated schema carries no `type_url` literal for this
   * message, so the namespace is not inferred from the sibling classes: it is the string the
   * server actually sent, recovered in the captured Search response
   * (`search-results.md:330`, occurrence 1) and in the APK's own registry
   * (`_evidence/protobuf/type-urls.md:139`, `:336`).
   */
  navigation: `${GANDALF}Navigation`,
  oneTapSwiggyOneEntryPoint: `${GANDALF}OneTapSwiggyOneEntryPoint`,
  pathway: `${GANDALF}Pathway`,
  pathwaysInfoCard: `${GANDALF}PathwaysInfoCard`,
  pathwaysWidget: `${GANDALF}PathwaysWidget`,
  searchBar: `${GANDALF}SearchBar`,
  searchBarSuggestions: `${GANDALF}SearchBarSuggestions`,
  searchQueryList: `${GANDALF}SearchQueryList`,
  videoPopup: `${GANDALF}VideoPopup`,
  infoCard: `${INSTAMART}InfoCard`,
  inlineFilterCard: `${INSTAMART}InlineFilterCard`,
  itemCollectionCard: `${INSTAMART}ItemCollectionCard`,
  markerCard: `${INSTAMART}MarkerCard`,
  multiCategoryCard: `${INSTAMART}MultiCategoryCard`,
  multiCollectionOfferCard: `${INSTAMART}MultiCollectionOfferCard`,
  navigationCard: `${INSTAMART}NavigationCard`,
  noItemWidget: `${INSTAMART}NoItemWidget`,
  offersCard: `${INSTAMART}OffersCard`,
  oosItemCollectionCard: `${INSTAMART}OOSItemCollectionCard`,
  pageConfigs: `${INSTAMART}PageConfigs`,
  pdpPageConfigs: `${INSTAMART}PdpPageConfigs`,
  stressComms: `${INSTAMART}StressComms`,
  tabularCard: `${INSTAMART}TabularCard`,
  toolBar: `${INSTAMART}ToolBar`,
  stackedWidget: `${FOOD_V2}StackedWidget`,
} as const;

export type CardTypeUrl = (typeof TYPE_URLS)[keyof typeof TYPE_URLS];

/** The protobuf Any boundary: type_url selects a decoder; value is opaque until then. */
export interface Any<TValue = unknown, TTypeUrl extends string = string> {
  type_url: TTypeUrl;
  value: TValue;
}

export type ItemCollectionViewType =
  | 'VIEW_TYPE_OIC_V4_LITE'
  | 'VIEW_TYPE_OIC_V4';

export interface Analytics {
  screen_name: string;
  context: string;
  object_value: string;
  impression_object_name: string;
  click_object_name: string;
  attribution_context: string;
  position: number;
  extra_fields: Record<string, string | number | boolean | null>;
}

/** swiggy.gandalf.widgets.v2.Padding — dp on each edge, every edge optional. */
export interface PaddingValue {
  left?: number;
  top?: number;
  right?: number;
  bottom?: number;
}

/**
 * swiggy.gandalf.widgets.v2.Dimension. `value_` keeps the generated field name so the wire
 * projection stays greppable against `messages.proto:3032-3034`.
 */
export interface DimensionValue {
  type?: 'TYPE_INVALID' | 'TYPE_RELATIVE' | 'TYPE_ABSOLUTE';
  value_?: number;
  reference?:
    | 'RELATIVE_DIMENSION_REFERENCE_INVALID'
    | 'RELATIVE_DIMENSION_REFERENCE_DEVICE_WIDTH'
    | 'RELATIVE_DIMENSION_REFERENCE_DEVICE_HEIGHT'
    | 'RELATIVE_DIMENSION_REFERENCE_WIDTH'
    | 'RELATIVE_DIMENSION_REFERENCE_HEIGHT'
    | 'RELATIVE_DIMENSION_REFERENCE_CONTAINER_WIDTH'
    | 'RELATIVE_DIMENSION_REFERENCE_DEVICE_FULL_HEIGHT';
}

/** swiggy.gandalf.widgets.v2.ImageInfoLayoutCard.ItemStyle. */
export interface ItemStyleValue {
  width?: DimensionValue;
  height?: DimensionValue;
}

/** The three-field ImageInfoLayoutCard container (not ImageCardInfo). */
export interface ImageInfoLayoutCardValue {
  info: ImageCardInfoValue[];
  style?: ItemStyleValue;
  widget_type?: string | number;
}

/** swiggy.gandalf.widgets.v2.ImageInfoLayoutCard.Accessibility. */
export interface ImageCardAccessibilityValue {
  alt_text?: string;
  alt_text_cta?: string;
}

/** Narrow, renderer-safe projection of ImageInfoLayoutCard.ImageCardInfo. */
export interface ImageCardInfoValue {
  image_id: string;
  title?: string;
  sub_title?: string;
  description?: string;
  thumbnail?: string;
  background_image?: string;
  title_color_role?: string;
  sub_title_color_role?: string;
  /** Field 3, the same gandalf `Cta` message the state widgets carry. */
  action?: StateWidgetCtaValue;
  /** Field 7. Field 8 (`accessibility`) supersedes it when both are sent. */
  alt_text?: string;
  accessibility?: ImageCardAccessibilityValue;
}

export type ImageInfoLayoutCard = Any<ImageInfoLayoutCardValue, typeof TYPE_URLS.imageInfoLayoutCard>;
export type ImageCardInfo = Any<ImageCardInfoValue, typeof TYPE_URLS.imageCardInfo>;

export interface ItemCollectionCardValue {
  title: string;
  view_type: ItemCollectionViewType;
  items: Product[];
}

export type ItemCollectionCard = Any<
  ItemCollectionCardValue,
  typeof TYPE_URLS.itemCollectionCard
>;

/** [needs-state] MultiCategoryCard is declared but no captured instance establishes a render model. */
export type InlineCard = ImageInfoLayoutCard | ImageCardInfo | ItemCollectionCard;

export interface GridElement {
  /** A nested protobuf Any. Unknown values remain opaque and fall through safely. */
  info_with_style: Any;
}

/**
 * swiggy.gandalf.widgets.v2.Layout, projected to the fields a renderer reads. `rows`/`columns`
 * are required because `isGridWidget` refuses a card without them; everything else is optional
 * because the wire omits unset scalars.
 */
export interface LayoutValue {
  rows: number;
  columns: number;
  horizontal_scroll_enabled?: boolean;
  item_spacing?: number;
  line_spacing?: number;
  widget_padding?: PaddingValue;
  container_style?: { container_padding?: PaddingValue };
}

export interface GridWidgetValue {
  layout: LayoutValue;
  /** swiggy.gandalf.widgets.v2.Header; retained as opaque wire structure. */
  header_: Record<string, unknown> | null;
  footer: Record<string, unknown> | null;
  analytics: Analytics;
  frequency_capping: Record<string, unknown> | null;
  /** Singular GridElements message, never a client-side child list. */
  grid_elements: GridElement | null;
  /** The sole GridWidget grid_cards oneof arm. */
  image_grid_cards?: ImageInfoLayoutCardValue;
}

export type GridWidget = Any<GridWidgetValue, typeof TYPE_URLS.gridWidget>;

export type CardInfo =
  | { card: Any; grouped_card?: never; card_list?: never }
  | { grouped_card: Record<string, unknown>; card?: never; card_list?: never }
  | { card_list: Record<string, unknown>; card?: never; grouped_card?: never };

export interface Card {
  card?: Any;
  relevance?: unknown;
}

export interface PageConfigBucket {
  config_info?: Card[];
}

/** One left-rail tile of a PLP. `id: null` marks the page's own default grid entry. */
export interface RailEntry {
  id: string | null;
  name: string;
  image: string;
  /**
   * F-110 — this tile is an in-category STORE, not a category. Six title-case category names and
   * one lowercase brand read as a data bug on the device; the tile has to say what it is. The flag
   * is server-authored for the same reason the rail itself is: the client must never infer a kind
   * from an opaque id.
   */
  store?: boolean;
}

export interface SuccessResponse {
  /** Protobuf order is presentation order and must be preserved verbatim. */
  cards: CardInfo[];
  configs?: Record<string, PageConfigBucket>;
  /** Temporary server-authored PLP composition retained until its recovered widgets fan out. */
  title?: string;
  rail?: RailEntry[];
  facets?: SearchFacetOption[];
}

/** Failure fields are intentionally opaque until their recovered protobuf schema is in scope. */
export interface FailureResponse {
  [field: string]: unknown;
}

interface EvaluatePageBase {
  request_id: string;
  page_id: string;
}

export type EvaluatePageSuccessResponse = EvaluatePageBase & {
  success: SuccessResponse;
  failure?: never;
};

export type EvaluatePageFailureResponse = EvaluatePageBase & {
  success?: never;
  failure: FailureResponse;
};

/** The real EvaluatePageResponse success/failure protobuf oneof. */
export type EvaluatePageResponse =
  | EvaluatePageSuccessResponse
  | EvaluatePageFailureResponse;

/** Compatibility name for existing screens, which only receive the decoded success arm. */
export type HomeFeedEnvelope = EvaluatePageSuccessResponse;

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null;
}

export function isAny(value: unknown): value is Any {
  return isRecord(value) && typeof value.type_url === 'string' && 'value' in value;
}

export function isCardInfo(value: unknown): value is CardInfo {
  return isRecord(value) && (
    isAny(value.card) ||
    (isRecord(value.grouped_card) && !('card' in value) && !('card_list' in value)) ||
    (isRecord(value.card_list) && !('card' in value) && !('grouped_card' in value))
  );
}

export function hasCard(value: CardInfo): value is Extract<CardInfo, { card: Any }> {
  return 'card' in value && isAny(value.card);
}

export function isGridWidget(card: Any): card is GridWidget {
  if (card.type_url !== TYPE_URLS.gridWidget || !isRecord(card.value)) return false;
  const { layout, grid_elements } = card.value;
  if (!isRecord(layout) || (grid_elements !== null && !isRecord(grid_elements))) return false;
  const { rows, columns } = layout;
  return (
    typeof rows === 'number' && Number.isFinite(rows) && rows >= 1 &&
    typeof columns === 'number' && Number.isFinite(columns) && columns >= 1 &&
    (grid_elements === null || isAny(grid_elements.info_with_style))
  );
}

export function isImageInfoLayoutCard(card: Any): card is ImageInfoLayoutCard {
  if (
    card.type_url !== TYPE_URLS.imageInfoLayoutCard
  ) {
    return false;
  }
  if (!isRecord(card.value)) return false;
  const value = card.value;
  return (
    Array.isArray(value.info)
  );
}

export function isImageCardInfo(card: Any): card is ImageCardInfo {
  return card.type_url === TYPE_URLS.imageCardInfo && isRecord(card.value) && typeof card.value.image_id === 'string';
}

export function isItemCollectionCard(card: Any): card is ItemCollectionCard {
  if (card.type_url !== TYPE_URLS.itemCollectionCard || !isRecord(card.value)) return false;
  return (
    typeof card.value.title === 'string' &&
    typeof card.value.view_type === 'string' &&
    Array.isArray(card.value.items)
  );
}


export type MediaProtoEnum = string | number;

export interface MediaDimensionValue {
  type?: MediaProtoEnum;
  value_?: number;
  reference?: MediaProtoEnum;
}

export interface MediaCtaValue {
  link?: string;
  text?: string;
  type?: string;
  meta_info?: Record<string, unknown> | null;
  subtext?: string;
  disabled_text?: string;
  additional_info?: Any | null;
  strikethrough_text?: string;
  tooltip?: Record<string, unknown> | null;
  dls_type?: string;
  analytics?: Analytics | null;
  creative_id?: string;
  variant?: string;
  show_text?: boolean;
}

export interface MediaAccessibilityValue {
  alt_text?: string;
  alt_text_cta?: string;
}

export interface MediaFrequencyCappingValue {
  capping_enabled?: boolean;
  capping_mode?: string;
}

export interface MediaExternalMarketingValue {
  pixel_seen_url?: string;
  pixel_click_url?: string;
}

export interface MediaDynamicInfoValue {
  id?: string;
  value_?: string;
  type?: string;
  associated_params?: Record<string, unknown>[];
}

export interface MediaDynamicInfoV2Value {
  key?: string;
  dynamic_value?: Record<string, unknown> | null;
}

export interface MediaGradientStyleValue {
  colours?: string[];
  gradient_angle?: number;
  type?: MediaProtoEnum;
  height?: number;
  width?: number;
}

export interface MediaBorderStyleValue {
  color?: string;
  height?: number;
  opacity?: number;
  blur_value?: number;
  gap?: number;
  radius?: number;
  unselected_color?: string;
}

export interface MediaCornerRadiusValue {
  top_left?: number;
  top_right?: number;
  bottom_left?: number;
  bottom_right?: number;
}

export interface MediaInfoLayoutCardItemStyleValue {
  width?: MediaDimensionValue | null;
  height?: MediaDimensionValue | null;
  border_style?: MediaBorderStyleValue | null;
  corner_radius?: MediaCornerRadiusValue | null;
  widget_border_style?: Record<string, unknown> | null;
  gyro_config?: Record<string, unknown> | null;
}

export interface MediaInfoLayoutCardValue {
  info: Any[];
  style?: MediaInfoLayoutCardItemStyleValue | null;
  aspect_ratio?: string;
  media_grid_layout_type?: MediaProtoEnum;
  fab_timer?: number;
  theme?: Record<string, unknown> | null;
  initial_banner_position?: number;
}

export type MediaInfoLayoutCard = Any<
  MediaInfoLayoutCardValue,
  typeof TYPE_URLS.mediaInfoLayoutCard
>;

export interface LotteInfoLayoutCardItemStyleValue {
  width?: MediaDimensionValue | null;
  height?: MediaDimensionValue | null;
}

export interface LotteStyleValue {
  repeat_count?: number;
  repeat_mode?: MediaProtoEnum;
}

export interface LotteSlaDetailsValue {
  sla_text?: string;
}

export interface LotteDarkModeValue {
  lotte_url?: string;
}

export interface LotteCardInfoValue {
  id: string;
  lotte_url: string;
  action?: MediaCtaValue | null;
  entity_type?: string;
  is_frequency_capping_enabled?: boolean;
  analytics?: Analytics | null;
  lotte_style?: LotteStyleValue | null;
  thumbnail?: string;
  accessibility?: MediaAccessibilityValue | null;
  entity_id?: string;
  frequency_capping?: MediaFrequencyCappingValue | null;
  is_manual_ads?: boolean;
  lotte_fallback?: string;
  sla_details?: LotteSlaDetailsValue | null;
  external_marketing?: MediaExternalMarketingValue | null;
  lotte_behaviour?: MediaProtoEnum;
  theme_type?: MediaProtoEnum;
  ad_provider_type?: MediaProtoEnum;
  dynamic_info?: MediaDynamicInfoValue[];
  dynamic_info_v2?: MediaDynamicInfoV2Value[];
  title?: string;
  sub_title?: string;
  title_icon?: string;
  auto_scroll_timer?: number;
  overlay?: Record<string, unknown> | null;
  dark_mode?: LotteDarkModeValue | null;
  meta_info?: Record<string, string>;
  gradient_config?: MediaGradientStyleValue[];
  footer_overlay?: Record<string, unknown> | null;
  banner_cta?: MediaCtaValue | null;
  rive_event_actions?: Record<string, unknown>[];
}

export interface LotteInfoLayoutCardValue {
  info: LotteCardInfoValue[];
  style?: LotteInfoLayoutCardItemStyleValue | null;
}

export type LotteInfoLayoutCard = Any<
  LotteInfoLayoutCardValue,
  typeof TYPE_URLS.lotteInfoLayoutCard
>;

export type LotteCardInfo = Any<
  LotteCardInfoValue,
  typeof TYPE_URLS.lotteCardInfo
>;

export interface VideoPopupVideoValue {
  id: string;
  url: string;
  max_count?: number;
  cta?: MediaCtaValue | null;
  meta_info?: Record<string, string>;
  frequency_capping?: MediaFrequencyCappingValue | null;
  entity_type?: string;
  analytics?: Analytics | null;
}

export interface VideoPopupValue {
  thumbnail: string;
  can_expand?: boolean;
  aspect_ratio?: number;
  position?: MediaProtoEnum;
  horizontal_margin?: number;
  vertical_margin?: number;
  auto_play?: boolean;
  mute?: boolean;
  videos: VideoPopupVideoValue[];
  auto_dismiss?: boolean;
  should_loop?: boolean;
  max_count_per_day?: number;
  max_allowed_videos?: number;
  widget_id?: string;
  video_popup_type?: MediaProtoEnum;
}

export type VideoPopup = Any<VideoPopupValue, typeof TYPE_URLS.videoPopup>;

export interface GlobalPmmStoryWidgetValue {
  lottie_url?: string;
  background_image?: string;
  dynamic_info_v2?: MediaDynamicInfoV2Value[];
}

export interface GlobalPmmElongatedLogoValue {
  logo_url?: string;
  text?: string[];
}

export interface GlobalPmmWidgetValue {
  action?: MediaCtaValue | null;
  story_widget?: GlobalPmmStoryWidgetValue | null;
  elongated_logo_widget?: GlobalPmmElongatedLogoValue | null;
  periodic_frequency_capping?: Record<string, unknown> | null;
  animation_sequence?: MediaProtoEnum;
  widget_id: string;
}

export type GlobalPmmWidget = Any<
  GlobalPmmWidgetValue,
  typeof TYPE_URLS.globalPmmWidget
>;

function isOptionalString(value: Record<string, unknown>, key: string): boolean {
  return !(key in value) || typeof value[key] === 'string';
}

function isOptionalNumber(value: Record<string, unknown>, key: string): boolean {
  return (
    !(key in value) ||
    (typeof value[key] === 'number' && Number.isFinite(value[key]))
  );
}

function isOptionalBoolean(value: Record<string, unknown>, key: string): boolean {
  return !(key in value) || typeof value[key] === 'boolean';
}

function isOptionalEnum(value: Record<string, unknown>, key: string): boolean {
  return (
    !(key in value) ||
    typeof value[key] === 'string' ||
    (typeof value[key] === 'number' && Number.isFinite(value[key]))
  );
}

function isOptionalRecord(value: Record<string, unknown>, key: string): boolean {
  return !(key in value) || value[key] === null || isRecord(value[key]);
}

function isOptionalStringArray(value: Record<string, unknown>, key: string): boolean {
  return (
    !(key in value) ||
    (Array.isArray(value[key]) &&
      value[key].every((entry) => typeof entry === 'string'))
  );
}

function isMediaDimensionValue(value: unknown): value is MediaDimensionValue {
  if (!isRecord(value)) return false;
  return (
    isOptionalEnum(value, 'type') &&
    isOptionalNumber(value, 'value_') &&
    isOptionalEnum(value, 'reference')
  );
}

function isMediaItemStyleValue(value: unknown): value is MediaInfoLayoutCardItemStyleValue {
  if (!isRecord(value)) return false;
  return (
    (!('width' in value) ||
      value.width === null ||
      isMediaDimensionValue(value.width)) &&
    (!('height' in value) ||
      value.height === null ||
      isMediaDimensionValue(value.height)) &&
    isOptionalRecord(value, 'border_style') &&
    isOptionalRecord(value, 'corner_radius') &&
    isOptionalRecord(value, 'widget_border_style') &&
    isOptionalRecord(value, 'gyro_config')
  );
}

function isMediaCtaValue(value: unknown): value is MediaCtaValue {
  if (!isPlainRecord(value)) return false;
  return (
    isOptionalString(value, 'link') &&
    isOptionalString(value, 'text') &&
    isOptionalString(value, 'type') &&
    (!('meta_info' in value) ||
      value.meta_info === null ||
      isPlainRecord(value.meta_info)) &&
    isOptionalString(value, 'subtext') &&
    isOptionalString(value, 'disabled_text') &&
    (!('additional_info' in value) ||
      value.additional_info === null ||
      isAny(value.additional_info)) &&
    isOptionalString(value, 'strikethrough_text') &&
    (!('tooltip' in value) ||
      value.tooltip === null ||
      isPlainRecord(value.tooltip)) &&
    isOptionalString(value, 'dls_type') &&
    (!('analytics' in value) ||
      value.analytics === null ||
      isPlainRecord(value.analytics)) &&
    isOptionalString(value, 'creative_id') &&
    isOptionalString(value, 'variant') &&
    isOptionalBoolean(value, 'show_text')
  );
}

function isLotteCardInfoValue(value: unknown): value is LotteCardInfoValue {
  if (
    !isRecord(value) ||
    typeof value.id !== 'string' ||
    typeof value.lotte_url !== 'string'
  ) {
    return false;
  }
  return (
    (!('action' in value) ||
      value.action === null ||
      isMediaCtaValue(value.action)) &&
    isOptionalString(value, 'entity_type') &&
    isOptionalBoolean(value, 'is_frequency_capping_enabled') &&
    isOptionalRecord(value, 'analytics') &&
    isOptionalRecord(value, 'lotte_style') &&
    isOptionalString(value, 'thumbnail') &&
    isOptionalRecord(value, 'accessibility') &&
    isOptionalString(value, 'entity_id') &&
    isOptionalRecord(value, 'frequency_capping') &&
    isOptionalBoolean(value, 'is_manual_ads') &&
    isOptionalString(value, 'lotte_fallback') &&
    isOptionalRecord(value, 'sla_details') &&
    isOptionalRecord(value, 'external_marketing') &&
    isOptionalEnum(value, 'lotte_behaviour') &&
    isOptionalEnum(value, 'theme_type') &&
    isOptionalEnum(value, 'ad_provider_type') &&
    (!('dynamic_info' in value) || Array.isArray(value.dynamic_info)) &&
    (!('dynamic_info_v2' in value) || Array.isArray(value.dynamic_info_v2)) &&
    isOptionalString(value, 'title') &&
    isOptionalString(value, 'sub_title') &&
    isOptionalString(value, 'title_icon') &&
    isOptionalNumber(value, 'auto_scroll_timer') &&
    isOptionalRecord(value, 'overlay') &&
    isOptionalRecord(value, 'dark_mode') &&
    isOptionalRecord(value, 'meta_info') &&
    (!('gradient_config' in value) || Array.isArray(value.gradient_config)) &&
    isOptionalRecord(value, 'footer_overlay') &&
    (!('banner_cta' in value) ||
      value.banner_cta === null ||
      isMediaCtaValue(value.banner_cta)) &&
    (!('rive_event_actions' in value) || Array.isArray(value.rive_event_actions))
  );
}

function isVideoPopupVideoValue(value: unknown): value is VideoPopupVideoValue {
  if (
    !isRecord(value) ||
    typeof value.id !== 'string' ||
    typeof value.url !== 'string'
  ) {
    return false;
  }
  return (
    isOptionalNumber(value, 'max_count') &&
    (!('cta' in value) || value.cta === null || isMediaCtaValue(value.cta)) &&
    isOptionalRecord(value, 'meta_info') &&
    isOptionalRecord(value, 'frequency_capping') &&
    isOptionalString(value, 'entity_type') &&
    isOptionalRecord(value, 'analytics')
  );
}

export function isMediaInfoLayoutCard(card: Any): card is MediaInfoLayoutCard {
  if (
    card.type_url !== TYPE_URLS.mediaInfoLayoutCard ||
    !isRecord(card.value) ||
    !Array.isArray(card.value.info)
  ) {
    return false;
  }
  return (
    card.value.info.every(isAny) &&
    (!('style' in card.value) ||
      card.value.style === null ||
      isMediaItemStyleValue(card.value.style)) &&
    isOptionalString(card.value, 'aspect_ratio') &&
    isOptionalEnum(card.value, 'media_grid_layout_type') &&
    isOptionalNumber(card.value, 'fab_timer') &&
    isOptionalRecord(card.value, 'theme') &&
    isOptionalNumber(card.value, 'initial_banner_position')
  );
}

export function isLotteInfoLayoutCard(card: Any): card is LotteInfoLayoutCard {
  if (
    card.type_url !== TYPE_URLS.lotteInfoLayoutCard ||
    !isRecord(card.value) ||
    !Array.isArray(card.value.info)
  ) {
    return false;
  }
  return (
    card.value.info.every(isLotteCardInfoValue) &&
    (!('style' in card.value) ||
      card.value.style === null ||
      isMediaItemStyleValue(card.value.style))
  );
}

export function isLotteCardInfo(card: Any): card is LotteCardInfo {
  return (
    card.type_url === TYPE_URLS.lotteCardInfo &&
    isLotteCardInfoValue(card.value)
  );
}

export function isVideoPopup(card: Any): card is VideoPopup {
  if (
    card.type_url !== TYPE_URLS.videoPopup ||
    !isRecord(card.value) ||
    typeof card.value.thumbnail !== 'string' ||
    !Array.isArray(card.value.videos)
  ) {
    return false;
  }
  return (
    card.value.videos.every(isVideoPopupVideoValue) &&
    isOptionalBoolean(card.value, 'can_expand') &&
    isOptionalNumber(card.value, 'aspect_ratio') &&
    isOptionalEnum(card.value, 'position') &&
    isOptionalNumber(card.value, 'horizontal_margin') &&
    isOptionalNumber(card.value, 'vertical_margin') &&
    isOptionalBoolean(card.value, 'auto_play') &&
    isOptionalBoolean(card.value, 'mute') &&
    isOptionalBoolean(card.value, 'auto_dismiss') &&
    isOptionalBoolean(card.value, 'should_loop') &&
    isOptionalNumber(card.value, 'max_count_per_day') &&
    isOptionalNumber(card.value, 'max_allowed_videos') &&
    isOptionalString(card.value, 'widget_id') &&
    isOptionalEnum(card.value, 'video_popup_type')
  );
}

export function isGlobalPmmWidget(card: Any): card is GlobalPmmWidget {
  if (
    card.type_url !== TYPE_URLS.globalPmmWidget ||
    !isRecord(card.value) ||
    typeof card.value.widget_id !== 'string'
  ) {
    return false;
  }
  const story = card.value.story_widget;
  const elongatedLogo = card.value.elongated_logo_widget;
  return (
    (!('action' in card.value) ||
      card.value.action === null ||
      isMediaCtaValue(card.value.action)) &&
    (story === undefined ||
      story === null ||
      (isRecord(story) &&
        isOptionalString(story, 'lottie_url') &&
        isOptionalString(story, 'background_image') &&
        (!('dynamic_info_v2' in story) ||
          Array.isArray(story.dynamic_info_v2)))) &&
    (elongatedLogo === undefined ||
      elongatedLogo === null ||
      (isRecord(elongatedLogo) &&
        isOptionalString(elongatedLogo, 'logo_url') &&
        isOptionalStringArray(elongatedLogo, 'text'))) &&
    isOptionalRecord(card.value, 'periodic_frequency_capping') &&
    isOptionalEnum(card.value, 'animation_sequence')
  );
}

// --- Wave 2: label, background, filter, and page-chrome contracts -----------------
// These declarations intentionally remain additive. Protobuf message-valued fields outside this
// renderer wave stay opaque records until their own recovered contracts are implemented.

export type RecoveredEnumValue = string | number;

export interface RecoveredPaddingValue {
  left?: number;
  top?: number;
  right?: number;
  bottom?: number;
}

export interface RecoveredWidgetLayoutValue {
  rows?: number;
  columns?: number;
  horizontal_scroll_enabled?: boolean;
  should_snap?: boolean;
  item_spacing?: number;
  line_spacing?: number;
  widget_padding?: RecoveredPaddingValue | null;
  container_style?: Record<string, unknown> | null;
  view_port?: number;
  background_color?: string;
  widget_theme?: Record<string, unknown> | null;
  ordering?: RecoveredEnumValue;
  display_style?: string;
  background_asset_id?: string;
  is_infinite_scroll?: boolean;
}

export interface LabelValue {
  text: string;
  text_color?: string;
  font_size?: number;
  font_name?: RecoveredEnumValue;
  alignment?: RecoveredEnumValue;
  line_spacing?: number;
  border_color?: string;
  border_radius?: number;
  border_width?: number;
  margin?: RecoveredPaddingValue | null;
  padding?: RecoveredPaddingValue | null;
  container_background_color?: string;
  background_color?: string;
  cta?: Record<string, unknown> | null;
  max_lines?: number;
  analytics?: Analytics | null;
  highlight_pre_string?: string;
  highlight_post_string?: string;
  highlighted_font_name?: RecoveredEnumValue;
  show_divider?: boolean;
  widget_id?: string;
  icon_url?: string;
  highlighted_text_underlined?: boolean;
  highlighted_color?: string;
}

export type Label = Any<LabelValue, typeof TYPE_URLS.label>;

export interface BackgroundLinearGradientValue {
  colours: string[];
  gradient_direction?: RecoveredEnumValue;
  opacities?: number[];
}

export interface BackgroundDetailsValue {
  image?: string;
  color?: string;
  lottie?: string;
  linear_gradient?: BackgroundLinearGradientValue | null;
  background_color?: string;
  text_color?: string;
  is_full_screen?: boolean;
  scrolled_selected_pathway_color?: string;
  icon_color?: string;
  unselected_background_color?: string;
  rive?: string;
}

export interface BackgroundElementValue {
  background: BackgroundDetailsValue;
  show_bottom_rounded_corners?: boolean;
  account_icon?: string;
  id?: string;
  aspect_ratio?: number;
  widget_ids: string[];
  child_widget_direction?: string;
  theme?: RecoveredEnumValue;
  entity_id?: string;
  entity_type?: string;
  frequency_capping?: Record<string, unknown> | null;
  item_id?: string;
  theme_config?: Record<string, unknown> | null;
  action?: Record<string, unknown> | null;
  analytics?: Analytics | null;
  rive_event_actions?: Record<string, unknown>[];
}

export interface BackgroundLayoutWidgetValue {
  items: BackgroundElementValue[];
  layout: RecoveredWidgetLayoutValue;
  show_scale_animation?: boolean;
  stop_scale_animation?: boolean;
  show_shimmer_as_loader?: boolean;
}

export type BackgroundLayoutWidget = Any<
  BackgroundLayoutWidgetValue,
  typeof TYPE_URLS.backgroundLayoutWidget
>;

export interface FacetInfoValue {
  label: string;
  id: string;
  selected?: boolean;
  description?: string;
  operator_?: string;
  analytics?: Analytics | null;
  quick_selectable?: boolean;
  open_filter?: boolean;
  type?: RecoveredEnumValue;
  icon?: string;
  corner_radius?: Record<string, unknown> | null;
  selected_icon?: string;
  unselected_background_color?: string;
  ranking?: number;
}

export interface FilterFacetValue {
  label: string;
  id: string;
  selection?: RecoveredEnumValue;
  facet_info: FacetInfoValue[];
  hidden?: boolean;
  view_type?: RecoveredEnumValue;
  can_search?: boolean;
  first_view_length?: number;
  sub_label?: string;
  all_filters?: boolean;
  open_filter?: boolean;
  icon?: string;
  selected_icon?: string;
  tool_tip_text?: string;
  default_selection?: string;
  lottie?: string;
  selected_lottie?: string;
  shadow_color?: string;
  selected_shadow_color?: string;
  highlight_color?: string;
  selected_highlight_color?: string;
  filter_animate?: boolean;
  type?: RecoveredEnumValue;
  selected_text_color?: string;
  unselected_text_color?: string;
  selected_background_color?: string;
  unselected_background_color?: string;
  range?: Record<string, unknown> | null;
  tool_tip?: Record<string, unknown> | null;
  ranking?: number;
}

export interface SortConfigValue {
  key: string;
  title: string;
  selected?: boolean;
  default_selection?: boolean;
  analytics?: Analytics | null;
  icon?: string;
  open_sort_label?: string;
  open_sort?: boolean;
}

export interface MoreFilterValue {
  label: string;
  placeholder?: string;
  icon?: string;
  threshold?: number;
}

export interface InlineViewFilterSortWidgetValue {
  sort_configs: SortConfigValue[];
  restaurant_count?: number;
  facet_list: FilterFacetValue[];
  fixed_facet_config?: Record<string, unknown> | null;
  quick_facet_config?: { title?: string } | null;
  result_count?: number;
  layout?: RecoveredWidgetLayoutValue | null;
  widget_id?: string;
  scroll_anchor?: Record<string, unknown> | null;
  analytics?: Analytics | null;
  type?: RecoveredEnumValue;
  sort_view_config?: Record<string, unknown> | null;
  ui_type?: RecoveredEnumValue;
  more_filter?: MoreFilterValue | null;
  ftue_loader?: GridElement | null;
  pmm_lottie?: GridElement | null;
  pmm_config?: Record<string, unknown> | null;
}

export type InlineViewFilterSortWidget = Any<
  InlineViewFilterSortWidgetValue,
  typeof TYPE_URLS.inlineViewFilterSortWidget
>;

export interface RecoveredHeaderValue {
  title?: string;
  subtitle?: string;
  visibility?: boolean;
  hide_header?: boolean;
  [field: string]: unknown;
}

export interface InlineFilterCardValue {
  header_: RecoveredHeaderValue | null;
  layout: RecoveredWidgetLayoutValue;
  facet_list: FilterFacetValue[];
  sort_configs: SortConfigValue[];
  analytics?: Analytics | null;
}

export type InlineFilterCard = Any<
  InlineFilterCardValue,
  typeof TYPE_URLS.inlineFilterCard
>;

/**
 * Top-level / config-bucket `swiggy.gandalf.widgets.v2.Header` (`messages.proto:4250`; fields
 * `messages.proto:4288-4308`). Narrow client model — only the fields the hybrid nav shell consumes
 * (owner ruling #56: client owns the shell, server owns its content): `title` (tag 1),
 * `subtitle` (tag 2), `is_back_navigation` (tag 13), and the two visibility gates `visibility`
 * (tag 7) and `hide_header` (tag 16). The index signature retains every other declared field
 * without inventing a consumer, per `renderers/header.md` §B ("Model more fields only when something
 * consumes them"). Distinct from `swiggy.im.v1.Header` (`messages.proto:9319`) — never conflate.
 */
export interface HeaderValue {
  title?: string;
  subtitle?: string;
  is_back_navigation?: boolean;
  visibility?: boolean;
  hide_header?: boolean;
  [field: string]: unknown;
}

export type Header = Any<HeaderValue, typeof TYPE_URLS.header>;

/**
 * Generated `messages.proto:5965` shape. The type stays wire-named: this is an optional
 * server-authored membership entry, not a client-owned Zapna membership constant.
 */
export interface OneTapSwiggyOneEntryPointValue {
  icon_image?: string;
  bg_image?: string;
  text?: string;
  text_color?: string;
  cta?: StateWidgetCtaValue;
  dark_mode?: {
    icon_image?: string;
    bg_image?: string;
    text_color?: string;
  };
}

export type OneTapSwiggyOneEntryPoint = Any<
  OneTapSwiggyOneEntryPointValue,
  typeof TYPE_URLS.oneTapSwiggyOneEntryPoint
>;

export interface ToolBarSlaValue {
  value_?: string;
  unit?: string;
  background_color?: string;
  text_color?: string;
  value_font_style?: RecoveredEnumValue;
  unit_font_style?: RecoveredEnumValue;
  value_font_name?: RecoveredEnumValue;
  unit_font_name?: RecoveredEnumValue;
}

export interface ToolBarValue {
  sla?: ToolBarSlaValue | null;
}

/** Evidence and the recovered proto place ToolBar in swiggy.im.v1. */
export type ToolBar = Any<ToolBarValue, typeof TYPE_URLS.toolBar>;

export interface PageConfigBulkCartConstraintsValue {
  min_item_count?: number;
  min_weight_in_grams?: number;
}

export interface PageConfigCartConstraintsValue {
  max_allowed_item_count?: number;
  max_allowed_weight_in_grams?: number;
  max_allowed_volume_in_cc?: number;
  bulk_cart_constraints?: PageConfigBulkCartConstraintsValue | null;
}

export interface PageConfigServiceabilityDetailsValue {
  serviceability_status?: RecoveredEnumValue;
  serviceability_type?: RecoveredEnumValue;
  /** The SLA message is opaque here; ToolBar owns its display strings. */
  sla?: Record<string, unknown> | null;
}

export interface PageConfigPodDetailsValue {
  pod_id?: string;
  cart_constraints?: PageConfigCartConstraintsValue | null;
  priority?: RecoveredEnumValue;
  serviceability_details?: PageConfigServiceabilityDetailsValue | null;
  bucket_id?: string;
  item_fulfilment_priority?: number;
}

export interface PageConfigDiscountInfoValue {
  coupon_less_discount?: Record<string, unknown>[];
}

export interface PageConfigFeatureFlagsValue {
  assortment_3_enabled?: boolean;
}

export interface PageConfigPrintDetailsValue {
  upload_cta?: MediaCtaValue | null;
}

export interface PageConfigThemeValue {
  background_color?: string;
}

export interface PageConfigsValue {
  serviceability_status?: string;
  serviceability_type?: string;
  layout_id?: number;
  pod_details?: PageConfigPodDetailsValue | null;
  pod_details_list?: PageConfigPodDetailsValue[];
  discount_info?: PageConfigDiscountInfoValue | null;
  show_im_launcher_dialog?: boolean;
  meta_info?: string;
  show_ai_search_results?: boolean;
  contextual_discovery_widget_shown_on_srp?: boolean;
  cart_constraints?: PageConfigCartConstraintsValue | null;
  feature_flags?: PageConfigFeatureFlagsValue | null;
  print_details?: PageConfigPrintDetailsValue | null;
  encoded_loyalty_ctx?: string;
  theme_config?: PageConfigThemeValue | null;
  widget_pagination_state?: string;
}

export type PageConfigs = Any<PageConfigsValue, typeof TYPE_URLS.pageConfigs>;

/**
 * `messages.proto:9898-9901`, type_url declared at `:9896`. Two server-authored indices and nothing
 * else — this config is nonvisual, so it carries no styling or copy.
 */
export interface PdpPageConfigsValue {
  pdp_landing_page_image_index?: number;
  pdp_view_similar_index?: number;
}

export type PdpPageConfigs = Any<PdpPageConfigsValue, typeof TYPE_URLS.pdpPageConfigs>;

function isLayoutOptionalIndex(value: unknown): boolean {
  return (
    value === undefined ||
    (typeof value === 'number' && Number.isInteger(value) && value >= 0)
  );
}

function isLayoutOptionalString(value: unknown): boolean {
  return value === undefined || typeof value === 'string';
}

function isLayoutOptionalBoolean(value: unknown): boolean {
  return value === undefined || typeof value === 'boolean';
}

function isLayoutOptionalFiniteNumber(value: unknown): boolean {
  return value === undefined || (typeof value === 'number' && Number.isFinite(value));
}

function isLayoutOptionalEnum(value: unknown): boolean {
  return (
    value === undefined ||
    typeof value === 'string' ||
    (typeof value === 'number' && Number.isFinite(value))
  );
}

function isLayoutOptionalRecord(value: unknown): boolean {
  return value === undefined || value === null || isRecord(value);
}

function isLayoutOptionalRecordArray(value: unknown): boolean {
  return (
    value === undefined ||
    (Array.isArray(value) && value.every((entry) => isRecord(entry)))
  );
}

function isPlainRecord(value: unknown): value is Record<string, unknown> {
  return isRecord(value) && !Array.isArray(value);
}

const isPageConfigRecord = isPlainRecord;

function isPageConfigOptionalInteger(value: unknown): boolean {
  return value === undefined || (typeof value === 'number' && Number.isInteger(value));
}

function isPageConfigOptionalNumber(value: unknown): boolean {
  return value === undefined || (typeof value === 'number' && Number.isFinite(value));
}

function isPageConfigBulkCartConstraints(
  value: unknown
): value is PageConfigBulkCartConstraintsValue {
  return (
    isPageConfigRecord(value) &&
    isPageConfigOptionalInteger(value.min_item_count) &&
    isPageConfigOptionalNumber(value.min_weight_in_grams)
  );
}

function isPageConfigCartConstraints(
  value: unknown
): value is PageConfigCartConstraintsValue {
  return (
    isPageConfigRecord(value) &&
    isPageConfigOptionalInteger(value.max_allowed_item_count) &&
    isPageConfigOptionalNumber(value.max_allowed_weight_in_grams) &&
    isPageConfigOptionalNumber(value.max_allowed_volume_in_cc) &&
    (value.bulk_cart_constraints === undefined ||
      value.bulk_cart_constraints === null ||
      isPageConfigBulkCartConstraints(value.bulk_cart_constraints))
  );
}

function isPageConfigServiceabilityDetails(
  value: unknown
): value is PageConfigServiceabilityDetailsValue {
  return (
    isPageConfigRecord(value) &&
    isLayoutOptionalEnum(value.serviceability_status) &&
    isLayoutOptionalEnum(value.serviceability_type) &&
    (value.sla === undefined ||
      value.sla === null ||
      isPageConfigRecord(value.sla))
  );
}

function isPageConfigPodDetails(
  value: unknown
): value is PageConfigPodDetailsValue {
  return (
    isPageConfigRecord(value) &&
    isLayoutOptionalString(value.pod_id) &&
    (value.cart_constraints === undefined ||
      value.cart_constraints === null ||
      isPageConfigCartConstraints(value.cart_constraints)) &&
    isLayoutOptionalEnum(value.priority) &&
    (value.serviceability_details === undefined ||
      value.serviceability_details === null ||
      isPageConfigServiceabilityDetails(value.serviceability_details)) &&
    isLayoutOptionalString(value.bucket_id) &&
    isPageConfigOptionalInteger(value.item_fulfilment_priority)
  );
}

function isPageConfigDiscountInfo(
  value: unknown
): value is PageConfigDiscountInfoValue {
  return (
    isPageConfigRecord(value) &&
    (value.coupon_less_discount === undefined ||
      (Array.isArray(value.coupon_less_discount) &&
        value.coupon_less_discount.every(isPageConfigRecord)))
  );
}

function isPageConfigFeatureFlags(
  value: unknown
): value is PageConfigFeatureFlagsValue {
  return (
    isPageConfigRecord(value) &&
    isLayoutOptionalBoolean(value.assortment_3_enabled)
  );
}

function isPageConfigPrintDetails(
  value: unknown
): value is PageConfigPrintDetailsValue {
  return (
    isPageConfigRecord(value) &&
    (value.upload_cta === undefined ||
      value.upload_cta === null ||
      (isPageConfigRecord(value.upload_cta) &&
        isMediaCtaValue(value.upload_cta)))
  );
}

function isPageConfigTheme(value: unknown): value is PageConfigThemeValue {
  return (
    isPageConfigRecord(value) &&
    isLayoutOptionalString(value.background_color)
  );
}

function isLayoutOptionalGridElement(value: unknown): boolean {
  return (
    value === undefined ||
    value === null ||
    (isRecord(value) && isAny(value.info_with_style))
  );
}

function isRecoveredPadding(value: unknown): value is RecoveredPaddingValue {
  if (!isRecord(value)) return false;
  return (
    isLayoutOptionalFiniteNumber(value.left) &&
    isLayoutOptionalFiniteNumber(value.top) &&
    isLayoutOptionalFiniteNumber(value.right) &&
    isLayoutOptionalFiniteNumber(value.bottom)
  );
}

function isRecoveredWidgetLayout(value: unknown): value is RecoveredWidgetLayoutValue {
  if (!isRecord(value)) return false;
  return (
    isLayoutOptionalFiniteNumber(value.rows) &&
    isLayoutOptionalFiniteNumber(value.columns) &&
    isLayoutOptionalBoolean(value.horizontal_scroll_enabled) &&
    isLayoutOptionalBoolean(value.should_snap) &&
    isLayoutOptionalFiniteNumber(value.item_spacing) &&
    isLayoutOptionalFiniteNumber(value.line_spacing) &&
    (value.widget_padding === undefined ||
      value.widget_padding === null ||
      isRecoveredPadding(value.widget_padding)) &&
    isLayoutOptionalRecord(value.container_style) &&
    isLayoutOptionalFiniteNumber(value.view_port) &&
    isLayoutOptionalString(value.background_color) &&
    isLayoutOptionalRecord(value.widget_theme) &&
    isLayoutOptionalEnum(value.ordering) &&
    isLayoutOptionalString(value.display_style) &&
    isLayoutOptionalString(value.background_asset_id) &&
    isLayoutOptionalBoolean(value.is_infinite_scroll)
  );
}

function isFacetInfo(value: unknown): value is FacetInfoValue {
  if (!isRecord(value)) return false;
  return (
    typeof value.label === 'string' &&
    typeof value.id === 'string' &&
    isLayoutOptionalBoolean(value.selected) &&
    isLayoutOptionalString(value.description) &&
    isLayoutOptionalString(value.operator_) &&
    isLayoutOptionalRecord(value.analytics) &&
    isLayoutOptionalBoolean(value.quick_selectable) &&
    isLayoutOptionalBoolean(value.open_filter) &&
    isLayoutOptionalEnum(value.type) &&
    isLayoutOptionalString(value.icon) &&
    isLayoutOptionalRecord(value.corner_radius) &&
    isLayoutOptionalString(value.selected_icon) &&
    isLayoutOptionalString(value.unselected_background_color) &&
    isLayoutOptionalFiniteNumber(value.ranking)
  );
}

function isFilterFacet(value: unknown): value is FilterFacetValue {
  if (!isRecord(value) || !Array.isArray(value.facet_info)) return false;
  return (
    typeof value.label === 'string' &&
    typeof value.id === 'string' &&
    value.facet_info.every(isFacetInfo) &&
    isLayoutOptionalEnum(value.selection) &&
    isLayoutOptionalBoolean(value.hidden) &&
    isLayoutOptionalEnum(value.view_type) &&
    isLayoutOptionalBoolean(value.can_search) &&
    isLayoutOptionalFiniteNumber(value.first_view_length) &&
    isLayoutOptionalString(value.sub_label) &&
    isLayoutOptionalBoolean(value.all_filters) &&
    isLayoutOptionalBoolean(value.open_filter) &&
    isLayoutOptionalString(value.icon) &&
    isLayoutOptionalString(value.selected_icon) &&
    isLayoutOptionalString(value.tool_tip_text) &&
    isLayoutOptionalString(value.default_selection) &&
    isLayoutOptionalString(value.lottie) &&
    isLayoutOptionalString(value.selected_lottie) &&
    isLayoutOptionalString(value.shadow_color) &&
    isLayoutOptionalString(value.selected_shadow_color) &&
    isLayoutOptionalString(value.highlight_color) &&
    isLayoutOptionalString(value.selected_highlight_color) &&
    isLayoutOptionalBoolean(value.filter_animate) &&
    isLayoutOptionalEnum(value.type) &&
    isLayoutOptionalString(value.selected_text_color) &&
    isLayoutOptionalString(value.unselected_text_color) &&
    isLayoutOptionalString(value.selected_background_color) &&
    isLayoutOptionalString(value.unselected_background_color) &&
    isLayoutOptionalRecord(value.range) &&
    isLayoutOptionalRecord(value.tool_tip) &&
    isLayoutOptionalFiniteNumber(value.ranking)
  );
}

function isSortConfig(value: unknown): value is SortConfigValue {
  if (!isRecord(value)) return false;
  return (
    typeof value.key === 'string' &&
    typeof value.title === 'string' &&
    isLayoutOptionalBoolean(value.selected) &&
    isLayoutOptionalBoolean(value.default_selection) &&
    isLayoutOptionalRecord(value.analytics) &&
    isLayoutOptionalString(value.icon) &&
    isLayoutOptionalString(value.open_sort_label) &&
    isLayoutOptionalBoolean(value.open_sort)
  );
}

export function isLabel(card: Any): card is Label {
  if (card.type_url !== TYPE_URLS.label || !isRecord(card.value)) return false;
  const value = card.value;
  return (
    typeof value.text === 'string' &&
    isLayoutOptionalString(value.text_color) &&
    isLayoutOptionalFiniteNumber(value.font_size) &&
    isLayoutOptionalEnum(value.font_name) &&
    isLayoutOptionalEnum(value.alignment) &&
    isLayoutOptionalFiniteNumber(value.line_spacing) &&
    isLayoutOptionalString(value.border_color) &&
    isLayoutOptionalFiniteNumber(value.border_radius) &&
    isLayoutOptionalFiniteNumber(value.border_width) &&
    (value.margin === undefined || value.margin === null || isRecoveredPadding(value.margin)) &&
    (value.padding === undefined || value.padding === null || isRecoveredPadding(value.padding)) &&
    isLayoutOptionalString(value.container_background_color) &&
    isLayoutOptionalString(value.background_color) &&
    isLayoutOptionalRecord(value.cta) &&
    isLayoutOptionalFiniteNumber(value.max_lines) &&
    isLayoutOptionalRecord(value.analytics) &&
    isLayoutOptionalString(value.highlight_pre_string) &&
    isLayoutOptionalString(value.highlight_post_string) &&
    isLayoutOptionalEnum(value.highlighted_font_name) &&
    isLayoutOptionalBoolean(value.show_divider) &&
    isLayoutOptionalString(value.widget_id) &&
    isLayoutOptionalString(value.icon_url) &&
    isLayoutOptionalBoolean(value.highlighted_text_underlined) &&
    isLayoutOptionalString(value.highlighted_color)
  );
}

export function isBackgroundLayoutWidget(card: Any): card is BackgroundLayoutWidget {
  if (
    card.type_url !== TYPE_URLS.backgroundLayoutWidget ||
    !isRecord(card.value) ||
    !Array.isArray(card.value.items) ||
    !isRecoveredWidgetLayout(card.value.layout)
  ) {
    return false;
  }

  return (
    card.value.items.every((item) => {
      if (
        !isRecord(item) ||
        !isRecord(item.background) ||
        !Array.isArray(item.widget_ids) ||
        !item.widget_ids.every((widgetId) => typeof widgetId === 'string')
      ) {
        return false;
      }
      const background = item.background;
      const gradient = background.linear_gradient;
      return (
        isLayoutOptionalString(background.image) &&
        isLayoutOptionalString(background.color) &&
        isLayoutOptionalString(background.lottie) &&
        (gradient === undefined ||
          gradient === null ||
          (isRecord(gradient) &&
            Array.isArray(gradient.colours) &&
            gradient.colours.every((colour) => typeof colour === 'string') &&
            isLayoutOptionalEnum(gradient.gradient_direction) &&
            (gradient.opacities === undefined ||
              (Array.isArray(gradient.opacities) &&
                gradient.opacities.every(
                  (opacity) => typeof opacity === 'number' && Number.isFinite(opacity)
                ))))) &&
        isLayoutOptionalString(background.background_color) &&
        isLayoutOptionalString(background.text_color) &&
        isLayoutOptionalBoolean(background.is_full_screen) &&
        isLayoutOptionalString(background.scrolled_selected_pathway_color) &&
        isLayoutOptionalString(background.icon_color) &&
        isLayoutOptionalString(background.unselected_background_color) &&
        isLayoutOptionalString(background.rive) &&
        isLayoutOptionalBoolean(item.show_bottom_rounded_corners) &&
        isLayoutOptionalString(item.account_icon) &&
        isLayoutOptionalString(item.id) &&
        isLayoutOptionalFiniteNumber(item.aspect_ratio) &&
        isLayoutOptionalString(item.child_widget_direction) &&
        isLayoutOptionalEnum(item.theme) &&
        isLayoutOptionalString(item.entity_id) &&
        isLayoutOptionalString(item.entity_type) &&
        isLayoutOptionalRecord(item.frequency_capping) &&
        isLayoutOptionalString(item.item_id) &&
        isLayoutOptionalRecord(item.theme_config) &&
        isLayoutOptionalRecord(item.action) &&
        isLayoutOptionalRecord(item.analytics) &&
        isLayoutOptionalRecordArray(item.rive_event_actions)
      );
    }) &&
    isLayoutOptionalBoolean(card.value.show_scale_animation) &&
    isLayoutOptionalBoolean(card.value.stop_scale_animation) &&
    isLayoutOptionalBoolean(card.value.show_shimmer_as_loader)
  );
}

export function isInlineViewFilterSortWidget(
  card: Any
): card is InlineViewFilterSortWidget {
  if (
    card.type_url !== TYPE_URLS.inlineViewFilterSortWidget ||
    !isRecord(card.value) ||
    !Array.isArray(card.value.sort_configs) ||
    !Array.isArray(card.value.facet_list) ||
    (card.value.layout !== undefined &&
      card.value.layout !== null &&
      !isRecoveredWidgetLayout(card.value.layout))
  ) {
    return false;
  }
  const moreFilter = card.value.more_filter;
  return (
    card.value.sort_configs.every(isSortConfig) &&
    card.value.facet_list.every(isFilterFacet) &&
    isLayoutOptionalFiniteNumber(card.value.restaurant_count) &&
    isLayoutOptionalRecord(card.value.fixed_facet_config) &&
    (card.value.quick_facet_config === undefined ||
      card.value.quick_facet_config === null ||
      (isRecord(card.value.quick_facet_config) &&
        isLayoutOptionalString(card.value.quick_facet_config.title))) &&
    isLayoutOptionalFiniteNumber(card.value.result_count) &&
    isLayoutOptionalString(card.value.widget_id) &&
    isLayoutOptionalRecord(card.value.scroll_anchor) &&
    isLayoutOptionalRecord(card.value.analytics) &&
    isLayoutOptionalEnum(card.value.type) &&
    isLayoutOptionalRecord(card.value.sort_view_config) &&
    isLayoutOptionalEnum(card.value.ui_type) &&
    (moreFilter === undefined ||
      moreFilter === null ||
      (isRecord(moreFilter) &&
        typeof moreFilter.label === 'string' &&
        isLayoutOptionalString(moreFilter.placeholder) &&
        isLayoutOptionalString(moreFilter.icon) &&
        isLayoutOptionalFiniteNumber(moreFilter.threshold))) &&
    isLayoutOptionalGridElement(card.value.ftue_loader) &&
    isLayoutOptionalGridElement(card.value.pmm_lottie) &&
    isLayoutOptionalRecord(card.value.pmm_config)
  );
}

export function isInlineFilterCard(card: Any): card is InlineFilterCard {
  if (
    card.type_url !== TYPE_URLS.inlineFilterCard ||
    !isRecord(card.value) ||
    (card.value.header_ !== null && !isRecord(card.value.header_)) ||
    !isRecoveredWidgetLayout(card.value.layout) ||
    !Array.isArray(card.value.facet_list) ||
    !Array.isArray(card.value.sort_configs)
  ) {
    return false;
  }
  return (
    card.value.facet_list.every(isFilterFacet) &&
    card.value.sort_configs.every(isSortConfig) &&
    (card.value.header_ === null ||
      (isLayoutOptionalString(card.value.header_.title) &&
        isLayoutOptionalString(card.value.header_.subtitle) &&
        isLayoutOptionalBoolean(card.value.header_.visibility) &&
        isLayoutOptionalBoolean(card.value.header_.hide_header))) &&
    isLayoutOptionalRecord(card.value.analytics)
  );
}

export function isToolBar(card: Any): card is ToolBar {
  if (card.type_url !== TYPE_URLS.toolBar || !isPlainRecord(card.value)) {
    return false;
  }
  const sla = card.value.sla;
  if (sla === undefined || sla === null) return true;
  if (!isPlainRecord(sla)) return false;
  return (
    isLayoutOptionalString(sla.value_) &&
    isLayoutOptionalString(sla.unit) &&
    isLayoutOptionalString(sla.background_color) &&
    isLayoutOptionalString(sla.text_color) &&
    isLayoutOptionalEnum(sla.value_font_style) &&
    isLayoutOptionalEnum(sla.unit_font_style) &&
    isLayoutOptionalEnum(sla.value_font_name) &&
    isLayoutOptionalEnum(sla.unit_font_name)
  );
}

export function isOneTapSwiggyOneEntryPoint(
  card: Any
): card is OneTapSwiggyOneEntryPoint {
  if (
    card.type_url !== TYPE_URLS.oneTapSwiggyOneEntryPoint ||
    !isPlainRecord(card.value)
  ) {
    return false;
  }

  const value = card.value;
  const darkMode = value.dark_mode;
  return (
    isLayoutOptionalString(value.icon_image) &&
    isLayoutOptionalString(value.bg_image) &&
    isLayoutOptionalString(value.text) &&
    isLayoutOptionalString(value.text_color) &&
    (value.cta === undefined || isMediaCtaValue(value.cta)) &&
    (darkMode === undefined ||
      (isPlainRecord(darkMode) &&
        isLayoutOptionalString(darkMode.icon_image) &&
        isLayoutOptionalString(darkMode.bg_image) &&
        isLayoutOptionalString(darkMode.text_color)))
  );
}

export function isHeader(card: Any): card is Header {
  if (card.type_url !== TYPE_URLS.header || !isRecord(card.value)) return false;
  const value = card.value;
  return (
    isLayoutOptionalString(value.title) &&
    isLayoutOptionalString(value.subtitle) &&
    isLayoutOptionalBoolean(value.is_back_navigation) &&
    isLayoutOptionalBoolean(value.visibility) &&
    isLayoutOptionalBoolean(value.hide_header)
  );
}

export function isPageConfigs(card: Any): card is PageConfigs {
  if (
    card.type_url !== TYPE_URLS.pageConfigs ||
    !isPageConfigRecord(card.value)
  ) {
    return false;
  }
  const value = card.value;
  return (
    isLayoutOptionalString(value.serviceability_status) &&
    isLayoutOptionalString(value.serviceability_type) &&
    isLayoutOptionalIndex(value.layout_id) &&
    (value.pod_details === undefined ||
      value.pod_details === null ||
      isPageConfigPodDetails(value.pod_details)) &&
    (value.pod_details_list === undefined ||
      (Array.isArray(value.pod_details_list) &&
        value.pod_details_list.every(isPageConfigPodDetails))) &&
    (value.discount_info === undefined ||
      value.discount_info === null ||
      isPageConfigDiscountInfo(value.discount_info)) &&
    isLayoutOptionalBoolean(value.show_im_launcher_dialog) &&
    isLayoutOptionalString(value.meta_info) &&
    isLayoutOptionalBoolean(value.show_ai_search_results) &&
    isLayoutOptionalBoolean(value.contextual_discovery_widget_shown_on_srp) &&
    (value.cart_constraints === undefined ||
      value.cart_constraints === null ||
      isPageConfigCartConstraints(value.cart_constraints)) &&
    (value.feature_flags === undefined ||
      value.feature_flags === null ||
      isPageConfigFeatureFlags(value.feature_flags)) &&
    (value.print_details === undefined ||
      value.print_details === null ||
      isPageConfigPrintDetails(value.print_details)) &&
    isLayoutOptionalString(value.encoded_loyalty_ctx) &&
    (value.theme_config === undefined ||
      value.theme_config === null ||
      isPageConfigTheme(value.theme_config)) &&
    isLayoutOptionalString(value.widget_pagination_state)
  );
}

export function isPdpPageConfigs(card: Any): card is PdpPageConfigs {
  if (card.type_url !== TYPE_URLS.pdpPageConfigs || !isRecord(card.value)) return false;
  const value = card.value;
  return (
    isLayoutOptionalIndex(value.pdp_landing_page_image_index) &&
    isLayoutOptionalIndex(value.pdp_view_similar_index)
  );
}

export function isPageConfigBucket(value: unknown): value is PageConfigBucket {
  return isRecord(value) && (value.config_info === undefined || Array.isArray(value.config_info));
}

/** The top-level fields of swiggy.gandalf.widgets.v2.Cta used by state widgets. */
export interface StateWidgetCtaValue {
  link: string;
  text: string;
  type: string;
  meta_info?: Record<string, unknown> | null;
  subtext?: string;
  disabled_text?: string;
  additional_info?: unknown;
  strikethrough_text?: string;
  tooltip?: Record<string, unknown> | null;
}

export interface NoItemWidgetValue {
  title: string;
  description: string;
  cta?: StateWidgetCtaValue;
  image_id: string;
}

export type NoItemWidget = Any<
  NoItemWidgetValue,
  typeof TYPE_URLS.noItemWidget
>;

/**
 * The ItemCollectionCard message nested inside OOSItemCollectionCard, after the
 * wire Item records have crossed the existing shared Product adapter boundary.
 */
export interface OOSItemCollectionValue {
  view_type: string;
  items: Product[];
  item_style?: Record<string, unknown>;
  themed_item_style?: Record<string, unknown>;
  theme_type?: string;
  variant_attributes?: Record<string, unknown>;
  macro?: Record<string, unknown>[];
  anchor_tag?: Record<string, unknown>;
  item_placeholder?: Record<string, unknown>;
  cta?: StateWidgetCtaValue;
}

export interface OOSItemCollectionCardValue {
  title: string;
  action_text: string;
  background_image: string;
  items: OOSItemCollectionValue;
  scrollable_item_count: number;
  analytics?: Analytics;
  view_type: string;
}

export type OOSItemCollectionCard = Any<
  OOSItemCollectionCardValue,
  typeof TYPE_URLS.oosItemCollectionCard
>;

export type OfferPanelType =
  | 'OFFER_TYPE_INVALID'
  | 'OFFER_TYPE_EMI'
  | 'OFFER_TYPE_PAYMENT_OFFER'
  | 'OFFER_TYPE_COUPON'
  | 'OFFER_TYPE_CARD_CASHBACK';

export interface OfferPanelAdditionalInfoValue {
  text: string;
  text_color: string;
  background_color: string;
  /** SYS-20 display string. Absence means the element is omitted. */
  offer_value?: string;
}

export interface OfferPanelValue {
  type: OfferPanelType;
  text: string;
  sub_text: string;
  text_color: string;
  sub_text_color: string;
  /** SYS-20 display string. Absence means the element is omitted. */
  offer_value?: string;
  icons: string[];
  cta?: StateWidgetCtaValue;
  additional_info?: OfferPanelAdditionalInfoValue;
}

export interface OffersCardValue {
  offer_panels: OfferPanelValue[];
}

export type OffersCard = Any<
  OffersCardValue,
  typeof TYPE_URLS.offersCard
>;

export type StateGradientType =
  | 'GRADIENT_TYPE_INVALID'
  | 'GRADIENT_TYPE_TOP'
  | 'GRADIENT_TYPE_BOTTOM'
  | 'GRADIENT_TYPE_OVERALL';

export interface StateGradientStyleValue {
  colours: string[];
  gradient_angle: number;
  type: StateGradientType;
  height: number;
  width: number;
}

export interface StressCommsValue {
  text: string;
  text_color: string;
  icon_id: string;
  auto_close_time_in_seconds: number;
  background_gradient_style?: StateGradientStyleValue;
}

export type StressComms = Any<
  StressCommsValue,
  typeof TYPE_URLS.stressComms
>;

function isOptionalStateString(value: unknown): value is string | undefined {
  return value === undefined || typeof value === 'string';
}

function isStateWidgetCta(value: unknown): value is StateWidgetCtaValue {
  if (!isRecord(value)) return false;
  return (
    typeof value.link === 'string' &&
    typeof value.text === 'string' &&
    typeof value.type === 'string' &&
    (value.meta_info === undefined || isRecord(value.meta_info)) &&
    isOptionalStateString(value.subtext) &&
    isOptionalStateString(value.disabled_text) &&
    isOptionalStateString(value.strikethrough_text) &&
    (value.tooltip === undefined || isRecord(value.tooltip))
  );
}

export function isNoItemWidget(card: Any): card is NoItemWidget {
  if (
    !isAny(card) ||
    card.type_url !== TYPE_URLS.noItemWidget ||
    !isRecord(card.value)
  ) {
    return false;
  }
  const { title, description, cta, image_id } = card.value;
  return (
    typeof title === 'string' &&
    typeof description === 'string' &&
    (cta === undefined || isStateWidgetCta(cta)) &&
    typeof image_id === 'string'
  );
}

function isOOSItemCollectionValue(value: unknown): value is OOSItemCollectionValue {
  if (!isRecord(value)) return false;
  return (
    typeof value.view_type === 'string' &&
    Array.isArray(value.items) &&
    value.items.every(isRecord) &&
    (value.item_style === undefined || isRecord(value.item_style)) &&
    (value.themed_item_style === undefined || isRecord(value.themed_item_style)) &&
    isOptionalStateString(value.theme_type) &&
    (value.variant_attributes === undefined || isRecord(value.variant_attributes)) &&
    (value.macro === undefined ||
      (Array.isArray(value.macro) && value.macro.every(isRecord))) &&
    (value.anchor_tag === undefined || isRecord(value.anchor_tag)) &&
    (value.item_placeholder === undefined || isRecord(value.item_placeholder)) &&
    (value.cta === undefined || isStateWidgetCta(value.cta))
  );
}

export function isOOSItemCollectionCard(card: Any): card is OOSItemCollectionCard {
  if (
    !isAny(card) ||
    card.type_url !== TYPE_URLS.oosItemCollectionCard ||
    !isRecord(card.value)
  ) {
    return false;
  }
  const {
    title,
    action_text,
    background_image,
    items,
    scrollable_item_count,
    analytics,
    view_type,
  } = card.value;
  return (
    typeof title === 'string' &&
    typeof action_text === 'string' &&
    typeof background_image === 'string' &&
    isOOSItemCollectionValue(items) &&
    typeof scrollable_item_count === 'number' &&
    Number.isInteger(scrollable_item_count) &&
    scrollable_item_count >= 0 &&
    (analytics === undefined || isRecord(analytics)) &&
    typeof view_type === 'string'
  );
}

const OFFER_PANEL_TYPES: readonly OfferPanelType[] = [
  'OFFER_TYPE_INVALID',
  'OFFER_TYPE_EMI',
  'OFFER_TYPE_PAYMENT_OFFER',
  'OFFER_TYPE_COUPON',
  'OFFER_TYPE_CARD_CASHBACK',
];

function isOfferPanelType(value: unknown): value is OfferPanelType {
  return (
    typeof value === 'string' &&
    (OFFER_PANEL_TYPES as readonly string[]).includes(value)
  );
}

function isOfferPanelAdditionalInfo(
  value: unknown
): value is OfferPanelAdditionalInfoValue {
  if (!isRecord(value)) return false;
  return (
    typeof value.text === 'string' &&
    typeof value.text_color === 'string' &&
    typeof value.background_color === 'string' &&
    isOptionalStateString(value.offer_value)
  );
}

function isOfferPanel(value: unknown): value is OfferPanelValue {
  if (!isRecord(value)) return false;
  return (
    isOfferPanelType(value.type) &&
    typeof value.text === 'string' &&
    typeof value.sub_text === 'string' &&
    typeof value.text_color === 'string' &&
    typeof value.sub_text_color === 'string' &&
    isOptionalStateString(value.offer_value) &&
    Array.isArray(value.icons) &&
    value.icons.every((icon) => typeof icon === 'string') &&
    (value.cta === undefined || isStateWidgetCta(value.cta)) &&
    (value.additional_info === undefined ||
      isOfferPanelAdditionalInfo(value.additional_info))
  );
}

export function isOffersCard(card: Any): card is OffersCard {
  if (
    !isAny(card) ||
    card.type_url !== TYPE_URLS.offersCard ||
    !isRecord(card.value)
  ) {
    return false;
  }
  return (
    Array.isArray(card.value.offer_panels) &&
    card.value.offer_panels.every(isOfferPanel)
  );
}

const STATE_GRADIENT_TYPES: readonly StateGradientType[] = [
  'GRADIENT_TYPE_INVALID',
  'GRADIENT_TYPE_TOP',
  'GRADIENT_TYPE_BOTTOM',
  'GRADIENT_TYPE_OVERALL',
];

function isStateGradientStyle(value: unknown): value is StateGradientStyleValue {
  if (!isRecord(value)) return false;
  return (
    Array.isArray(value.colours) &&
    value.colours.every((colour) => typeof colour === 'string') &&
    typeof value.gradient_angle === 'number' &&
    Number.isInteger(value.gradient_angle) &&
    typeof value.type === 'string' &&
    (STATE_GRADIENT_TYPES as readonly string[]).includes(value.type) &&
    typeof value.height === 'number' &&
    Number.isInteger(value.height) &&
    typeof value.width === 'number' &&
    Number.isInteger(value.width)
  );
}

export function isStressComms(card: Any): card is StressComms {
  if (
    !isAny(card) ||
    card.type_url !== TYPE_URLS.stressComms ||
    !isRecord(card.value)
  ) {
    return false;
  }
  const {
    text,
    text_color,
    icon_id,
    auto_close_time_in_seconds,
    background_gradient_style,
  } = card.value;
  return (
    typeof text === 'string' &&
    typeof text_color === 'string' &&
    typeof icon_id === 'string' &&
    typeof auto_close_time_in_seconds === 'number' &&
    Number.isInteger(auto_close_time_in_seconds) &&
    auto_close_time_in_seconds >= 0 &&
    (background_gradient_style === undefined ||
      isStateGradientStyle(background_gradient_style))
  );
}

/** Schema-backed display/media subset of swiggy.im.v1.Variation. */
export interface MultiCollectionOfferVariationValue {
  sku_id?: string;
  spin_id?: string;
  quantity_description?: string;
  display_name: string;
  brand_name?: string;
  image_ids: string[];
  short_description?: string;
}

/** Schema-backed identity/display subset of swiggy.im.v1.Item. */
export interface MultiCollectionOfferItemValue {
  display_name: string;
  brand?: string;
  in_stock?: boolean;
  is_avail?: boolean;
  product_id: string;
  variations: MultiCollectionOfferVariationValue[];
  badges?: Record<string, unknown>[];
  source?: string;
  analytics?: Analytics;
  show_quantity?: boolean;
  ad_tracking_context?: string;
  parent_product_id?: string;
  listing_variant_info?: Record<string, unknown> | null;
  image_background?: Record<string, unknown> | null;
}

export interface MultiCollectionOfferDimensionValue {
  type?: string | number;
  value_?: number;
  reference?: string | number;
}

export interface MultiCollectionOfferItemStyleValue {
  width?: MultiCollectionOfferDimensionValue;
  height?: MultiCollectionOfferDimensionValue;
}

export interface MultiCollectionOfferCardValue {
  surge_icon_id?: string;
  background_image_id?: string;
  items: MultiCollectionOfferItemValue[];
  item_style?: MultiCollectionOfferItemStyleValue;
}

export type MultiCollectionOfferCard = Any<
  MultiCollectionOfferCardValue,
  typeof TYPE_URLS.multiCollectionOfferCard
>;

function isMultiCollectionOfferVariation(
  value: unknown
): value is MultiCollectionOfferVariationValue {
  if (!isRecord(value)) return false;
  return (
    (value.sku_id === undefined || typeof value.sku_id === 'string') &&
    (value.spin_id === undefined || typeof value.spin_id === 'string') &&
    (value.quantity_description === undefined ||
      typeof value.quantity_description === 'string') &&
    typeof value.display_name === 'string' &&
    (value.brand_name === undefined || typeof value.brand_name === 'string') &&
    Array.isArray(value.image_ids) &&
    value.image_ids.every((imageId) => typeof imageId === 'string') &&
    (value.short_description === undefined ||
      typeof value.short_description === 'string')
  );
}

function isMultiCollectionOfferAnalytics(value: unknown): value is Analytics {
  if (!isRecord(value) || !isRecord(value.extra_fields)) return false;
  return (
    typeof value.screen_name === 'string' &&
    typeof value.context === 'string' &&
    typeof value.object_value === 'string' &&
    typeof value.impression_object_name === 'string' &&
    typeof value.click_object_name === 'string' &&
    typeof value.attribution_context === 'string' &&
    typeof value.position === 'number' &&
    Number.isFinite(value.position)
  );
}

function isMultiCollectionOfferItem(
  value: unknown
): value is MultiCollectionOfferItemValue {
  if (!isRecord(value)) return false;
  return (
    typeof value.display_name === 'string' &&
    (value.brand === undefined || typeof value.brand === 'string') &&
    (value.in_stock === undefined || typeof value.in_stock === 'boolean') &&
    (value.is_avail === undefined || typeof value.is_avail === 'boolean') &&
    typeof value.product_id === 'string' &&
    Array.isArray(value.variations) &&
    value.variations.every(isMultiCollectionOfferVariation) &&
    (value.badges === undefined ||
      (Array.isArray(value.badges) && value.badges.every(isRecord))) &&
    (value.source === undefined || typeof value.source === 'string') &&
    (value.analytics === undefined ||
      isMultiCollectionOfferAnalytics(value.analytics)) &&
    (value.show_quantity === undefined ||
      typeof value.show_quantity === 'boolean') &&
    (value.ad_tracking_context === undefined ||
      typeof value.ad_tracking_context === 'string') &&
    (value.parent_product_id === undefined ||
      typeof value.parent_product_id === 'string') &&
    (value.listing_variant_info === undefined ||
      value.listing_variant_info === null ||
      isRecord(value.listing_variant_info)) &&
    (value.image_background === undefined ||
      value.image_background === null ||
      isRecord(value.image_background))
  );
}

function isMultiCollectionOfferEnum(value: unknown): boolean {
  return (
    value === undefined ||
    typeof value === 'string' ||
    (typeof value === 'number' && Number.isFinite(value))
  );
}

function isMultiCollectionOfferDimension(
  value: unknown
): value is MultiCollectionOfferDimensionValue {
  if (!isRecord(value)) return false;
  const keys = Object.keys(value);
  return (
    keys.every((key) => key === 'type' || key === 'value_' || key === 'reference') &&
    isMultiCollectionOfferEnum(value.type) &&
    (value.value_ === undefined ||
      (typeof value.value_ === 'number' && Number.isFinite(value.value_))) &&
    isMultiCollectionOfferEnum(value.reference)
  );
}

function isMultiCollectionOfferItemStyle(
  value: unknown
): value is MultiCollectionOfferItemStyleValue {
  if (!isRecord(value)) return false;
  const keys = Object.keys(value);
  return (
    keys.every((key) => key === 'width' || key === 'height') &&
    (value.width === undefined ||
      isMultiCollectionOfferDimension(value.width)) &&
    (value.height === undefined ||
      isMultiCollectionOfferDimension(value.height))
  );
}

export function isMultiCollectionOfferCard(
  card: Any
): card is MultiCollectionOfferCard {
  if (
    card.type_url !== TYPE_URLS.multiCollectionOfferCard ||
    !isRecord(card.value)
  ) {
    return false;
  }
  const { surge_icon_id, background_image_id, items, item_style } = card.value;
  return (
    (surge_icon_id === undefined || typeof surge_icon_id === 'string') &&
    (background_image_id === undefined ||
      typeof background_image_id === 'string') &&
    Array.isArray(items) &&
    items.every(isMultiCollectionOfferItem) &&
    (item_style === undefined || isMultiCollectionOfferItemStyle(item_style))
  );
}

/** Shared protobuf enum representation after either JSON-name or numeric decoding. */
export type NavigationProtoEnum = string | number;

export interface NavigationDimensionValue {
  type: NavigationProtoEnum;
  value_: number;
  reference: NavigationProtoEnum;
}

export interface NavigationCtaValue {
  link: string;
  text: string;
  type: string;
  meta_info: Record<string, unknown> | null;
  subtext: string;
  disabled_text: string;
  additional_info: Any | null;
  strikethrough_text: string;
  tooltip: Record<string, unknown> | null;
  dls_type: string;
  analytics: Analytics;
  creative_id: string;
  variant: string;
  show_text: boolean;
}

export interface NavigationAccessibilityValue {
  alt_text: string;
  alt_text_cta: string;
}

export interface NavigationTextStyleValue {
  text: string;
  text_color: string;
}

export interface NavigationItemStyleValue {
  width: NavigationDimensionValue;
  height: NavigationDimensionValue;
}

export interface NavCollectionSlaPillValue {
  text: string;
  text_color: string;
  suffix_text: string;
  suffix_text_color: string;
  border_color: string;
}

export interface NavCollectionScrollConfigValue {
  is_scroll_enabled: boolean;
  auto_scroll_duration: number;
  num_of_auto_scrolls: number;
}

export interface NavCollectionItemValue {
  banner_id: string;
  id: string;
  image_id: string;
  text: string;
  action: NavigationCtaValue;
  accessibility: NavigationAccessibilityValue;
}

export interface NavCollectionCarouselValue {
  scroll_config: NavCollectionScrollConfigValue;
  text_color: string;
  items: NavCollectionItemValue[];
}

/** `swiggy.gandalf.widgets.v2.NavCollectionWidget` from nav_collection_widget.proto. */
export interface NavCollectionWidgetValue {
  widget_id: string;
  title: NavigationTextStyleValue;
  sub_title: NavigationTextStyleValue;
  background_color: string;
  action: NavigationCtaValue;
  sla_pill: NavCollectionSlaPillValue;
  accessibility: NavigationAccessibilityValue;
  carousel: NavCollectionCarouselValue;
}

export type NavCollectionWidget = Any<
  NavCollectionWidgetValue,
  typeof TYPE_URLS.navCollectionWidget
>;

export interface NavigationColorGradientValue {
  bg_gradient_color_start: string;
  bg_gradient_color_end: string;
}

export interface NavigationTabStyleValue {
  selected_image: string;
  unselected_image: string;
  selected_bg_color: string;
  unselected_bg_color: string;
  selected_title_color: string;
  unselected_title_color: string;
  selected_border_color: string;
  unselected_border_color: string;
  selected_title_font: NavigationProtoEnum;
  unselected_title_font: NavigationProtoEnum;
}

export interface NavigationTabValue {
  name: string;
  image_id: string;
  color_gradient: NavigationColorGradientValue | null;
  deep_link: string;
  cards: Any[];
  entity_count: number;
  style: NavigationTabStyleValue | null;
  selected: boolean;
  is_fbt_disabled: boolean;
}

export interface NavigationHeaderValue {
  title: string;
  subtitle: string;
}

/** `swiggy.im.v1.NavigationCard` from navigation_card.proto. */
export interface NavigationCardValue {
  navigation_tabs: NavigationTabValue[];
  analytics: Analytics;
  header_: NavigationHeaderValue | null;
  view_type: NavigationProtoEnum;
  tab_type: NavigationProtoEnum;
}

export type NavigationCard = Any<
  NavigationCardValue,
  typeof TYPE_URLS.navigationCard
>;

export interface PathwayAssetColorAttributesValue {
  selected_asset_title_color: string;
  unselected_asset_title_color: string;
  unselected_bar_color: string;
  selected_asset_background_color: string;
}

export interface PathwayAssetConfigValue {
  asset_id: string;
  asset_media_type: NavigationProtoEnum;
  lotte_style: Record<string, unknown> | null;
}

export interface PathwayAssetAttributesValue {
  title: string;
  unselected_asset_id: string;
  selected_asset_id: string;
  asset_media_type: NavigationProtoEnum;
  selected_asset_placeholder_id: string;
  unselected_asset_placeholder_id: string;
  asset_color_attributes: PathwayAssetColorAttributesValue;
  selected_asset: PathwayAssetConfigValue;
  unselected_asset: PathwayAssetConfigValue;
  selected_pathway_color: string;
  theme_drop: Record<string, unknown> | null;
}

export interface PathwayBackgroundDetailsValue {
  image?: string;
  color?: string;
  lottie?: string;
  linear_gradient?: Record<string, unknown>;
  background_color?: string;
  text_color?: string;
  is_full_screen?: boolean;
  scrolled_selected_pathway_color?: string;
  icon_color?: string;
  unselected_background_color?: string;
  rive?: string;
}

export interface PathwayBackgroundElementValue {
  background?: PathwayBackgroundDetailsValue;
  show_bottom_rounded_corners?: boolean;
  account_icon?: string;
  id?: string;
  aspect_ratio?: number;
  widget_ids?: string[];
  child_widget_direction?: string;
  theme?: NavigationProtoEnum;
  entity_id?: string;
  entity_type?: string;
  frequency_capping?: Record<string, unknown> | null;
  item_id?: string;
  theme_config?: Record<string, unknown> | null;
  action?: NavigationCtaValue | null;
  analytics?: Analytics | null;
  rive_event_actions?: Record<string, unknown>[];
}

/** Nested element carried by `PathwaysInfoCard.info`; not a top-level feed renderer. */
export interface PathwayValue {
  asset_attributes: PathwayAssetAttributesValue;
  selected_asset_background: PathwayBackgroundDetailsValue;
  analytics: Analytics;
  cta: NavigationCtaValue;
  scroll_masthead_background: PathwayBackgroundDetailsValue;
  masthead_background: PathwayBackgroundElementValue;
}

export type Pathway = Any<PathwayValue, typeof TYPE_URLS.pathway>;

/** `swiggy.gandalf.widgets.v2.PathwaysInfoCard` from pathways_info_card.proto. */
export interface PathwaysInfoCardValue {
  info: Pathway[];
  style: NavigationItemStyleValue;
}

export type PathwaysInfoCard = Any<
  PathwaysInfoCardValue,
  typeof TYPE_URLS.pathwaysInfoCard
>;

export interface PathwaysGridElementsValue {
  info_with_style: PathwaysInfoCard;
}

/** `swiggy.gandalf.widgets.v2.PathwaysWidget` from card.proto. */
export interface PathwaysWidgetValue {
  id: string;
  grid_elements: PathwaysGridElementsValue;
  analytics: Analytics;
}

export type PathwaysWidget = Any<
  PathwaysWidgetValue,
  typeof TYPE_URLS.pathwaysWidget
>;

function isNavigationProtoEnum(value: unknown): value is NavigationProtoEnum {
  return (
    typeof value === 'string' ||
    (typeof value === 'number' && Number.isInteger(value) && value >= 0)
  );
}

function isNavigationAnalytics(value: unknown): value is Analytics {
  if (!isRecord(value) || !isRecord(value.extra_fields)) return false;
  return (
    typeof value.screen_name === 'string' &&
    typeof value.context === 'string' &&
    typeof value.object_value === 'string' &&
    typeof value.impression_object_name === 'string' &&
    typeof value.click_object_name === 'string' &&
    typeof value.attribution_context === 'string' &&
    typeof value.position === 'number' &&
    Number.isInteger(value.position)
  );
}

function isNavigationDimension(
  value: unknown
): value is NavigationDimensionValue {
  return (
    isRecord(value) &&
    isNavigationProtoEnum(value.type) &&
    typeof value.value_ === 'number' &&
    Number.isFinite(value.value_) &&
    isNavigationProtoEnum(value.reference)
  );
}

function isNavigationItemStyle(
  value: unknown
): value is NavigationItemStyleValue {
  return (
    isRecord(value) &&
    isNavigationDimension(value.width) &&
    isNavigationDimension(value.height)
  );
}

function isNavigationCta(value: unknown): value is NavigationCtaValue {
  return (
    isRecord(value) &&
    typeof value.link === 'string' &&
    typeof value.text === 'string' &&
    typeof value.type === 'string'
  );
}

function isNavigationAccessibility(
  value: unknown
): value is NavigationAccessibilityValue {
  return (
    isRecord(value) &&
    typeof value.alt_text === 'string' &&
    typeof value.alt_text_cta === 'string'
  );
}

function isNavigationTextStyle(
  value: unknown
): value is NavigationTextStyleValue {
  return (
    isRecord(value) &&
    typeof value.text === 'string' &&
    typeof value.text_color === 'string'
  );
}

function isNavCollectionItem(value: unknown): value is NavCollectionItemValue {
  return (
    isRecord(value) &&
    typeof value.banner_id === 'string' &&
    typeof value.id === 'string' &&
    typeof value.image_id === 'string' &&
    typeof value.text === 'string' &&
    isNavigationCta(value.action) &&
    isNavigationAccessibility(value.accessibility)
  );
}

export function isNavCollectionWidget(card: Any): card is NavCollectionWidget {
  if (
    card.type_url !== TYPE_URLS.navCollectionWidget ||
    !isRecord(card.value) ||
    !isRecord(card.value.sla_pill) ||
    !isRecord(card.value.carousel) ||
    !isRecord(card.value.carousel.scroll_config) ||
    !Array.isArray(card.value.carousel.items)
  ) {
    return false;
  }
  const { carousel, sla_pill: slaPill } = card.value;
  const scrollConfig = carousel.scroll_config;
  const items = carousel.items;
  return (
    typeof card.value.widget_id === 'string' &&
    isNavigationTextStyle(card.value.title) &&
    isNavigationTextStyle(card.value.sub_title) &&
    typeof card.value.background_color === 'string' &&
    isNavigationCta(card.value.action) &&
    typeof slaPill.text === 'string' &&
    typeof slaPill.text_color === 'string' &&
    typeof slaPill.suffix_text === 'string' &&
    typeof slaPill.suffix_text_color === 'string' &&
    typeof slaPill.border_color === 'string' &&
    isNavigationAccessibility(card.value.accessibility) &&
    isRecord(scrollConfig) &&
    typeof scrollConfig.is_scroll_enabled === 'boolean' &&
    typeof scrollConfig.auto_scroll_duration === 'number' &&
    Number.isFinite(scrollConfig.auto_scroll_duration) &&
    typeof scrollConfig.num_of_auto_scrolls === 'number' &&
    Number.isInteger(scrollConfig.num_of_auto_scrolls) &&
    typeof carousel.text_color === 'string' &&
    Array.isArray(items) &&
    items.every(isNavCollectionItem)
  );
}

function isNavigationTabStyle(
  value: unknown
): value is NavigationTabStyleValue {
  return (
    isRecord(value) &&
    typeof value.selected_image === 'string' &&
    typeof value.unselected_image === 'string' &&
    typeof value.selected_bg_color === 'string' &&
    typeof value.unselected_bg_color === 'string' &&
    typeof value.selected_title_color === 'string' &&
    typeof value.unselected_title_color === 'string' &&
    typeof value.selected_border_color === 'string' &&
    typeof value.unselected_border_color === 'string' &&
    isNavigationProtoEnum(value.selected_title_font) &&
    isNavigationProtoEnum(value.unselected_title_font)
  );
}

function isNavigationTab(value: unknown): value is NavigationTabValue {
  if (!isRecord(value) || !Array.isArray(value.cards)) return false;
  const gradient = value.color_gradient;
  return (
    typeof value.name === 'string' &&
    typeof value.image_id === 'string' &&
    (gradient === null ||
      (isRecord(gradient) &&
        typeof gradient.bg_gradient_color_start === 'string' &&
        typeof gradient.bg_gradient_color_end === 'string')) &&
    typeof value.deep_link === 'string' &&
    value.cards.every(isAny) &&
    typeof value.entity_count === 'number' &&
    Number.isInteger(value.entity_count) &&
    (value.style === null || isNavigationTabStyle(value.style)) &&
    typeof value.selected === 'boolean' &&
    typeof value.is_fbt_disabled === 'boolean'
  );
}

export function isNavigationCard(card: Any): card is NavigationCard {
  if (
    card.type_url !== TYPE_URLS.navigationCard ||
    !isRecord(card.value) ||
    !Array.isArray(card.value.navigation_tabs)
  ) {
    return false;
  }
  const header = card.value.header_;
  return (
    card.value.navigation_tabs.every(isNavigationTab) &&
    isNavigationAnalytics(card.value.analytics) &&
    (header === null ||
      (isRecord(header) &&
        typeof header.title === 'string' &&
        typeof header.subtitle === 'string')) &&
    isNavigationProtoEnum(card.value.view_type) &&
    isNavigationProtoEnum(card.value.tab_type)
  );
}

function isPathwayAssetConfig(
  value: unknown
): value is PathwayAssetConfigValue {
  return (
    isRecord(value) &&
    typeof value.asset_id === 'string' &&
    isNavigationProtoEnum(value.asset_media_type) &&
    (value.lotte_style === null || isRecord(value.lotte_style))
  );
}

function isPathwayAssetAttributes(
  value: unknown
): value is PathwayAssetAttributesValue {
  if (!isRecord(value) || !isRecord(value.asset_color_attributes)) return false;
  const colors = value.asset_color_attributes;
  return (
    typeof value.title === 'string' &&
    typeof value.unselected_asset_id === 'string' &&
    typeof value.selected_asset_id === 'string' &&
    isNavigationProtoEnum(value.asset_media_type) &&
    typeof value.selected_asset_placeholder_id === 'string' &&
    typeof value.unselected_asset_placeholder_id === 'string' &&
    typeof colors.selected_asset_title_color === 'string' &&
    typeof colors.unselected_asset_title_color === 'string' &&
    typeof colors.unselected_bar_color === 'string' &&
    typeof colors.selected_asset_background_color === 'string' &&
    isPathwayAssetConfig(value.selected_asset) &&
    isPathwayAssetConfig(value.unselected_asset) &&
    typeof value.selected_pathway_color === 'string' &&
    (value.theme_drop === null || isRecord(value.theme_drop))
  );
}

export function isPathway(card: Any): card is Pathway {
  if (card.type_url !== TYPE_URLS.pathway || !isRecord(card.value)) return false;
  return (
    isPathwayAssetAttributes(card.value.asset_attributes) &&
    isRecord(card.value.selected_asset_background) &&
    isNavigationAnalytics(card.value.analytics) &&
    isNavigationCta(card.value.cta) &&
    isRecord(card.value.scroll_masthead_background) &&
    isRecord(card.value.masthead_background)
  );
}

export function isPathwaysInfoCard(card: Any): card is PathwaysInfoCard {
  if (
    card.type_url !== TYPE_URLS.pathwaysInfoCard ||
    !isRecord(card.value) ||
    !Array.isArray(card.value.info)
  ) {
    return false;
  }
  return (
    card.value.info.every((item) => isAny(item) && isPathway(item)) &&
    isNavigationItemStyle(card.value.style)
  );
}

/*
 * PDP detail sections — `swiggy.im.v1.InfoCard`, `MarkerCard`, `TabularCard`.
 *
 * Occurrences 5–8 of the captured product response (`pdp.md` §B.3). Every field below is a field of
 * the generated schema (`messages.proto:9333-9355`, `:9640-9657`, `:9569-9575`, `:9111-9116`,
 * `:10278-10283`); nothing is added and nothing is renamed. They are modelled optional throughout
 * because the response *bytes* for these four occurrences have not been decoded field by field —
 * only their type boundaries are documented (§B.4) — and asserting a field is always present is a
 * claim about a payload I have not read.
 */

/** `InfoCard.ViewType`. Never observed with a value, so no presentation branches on it yet. */
export type InfoCardViewType =
  | 'VIEW_TYPE_INVALID'
  | 'VIEW_TYPE_INNER'
  | 'VIEW_TYPE_OUTER'
  | 'VIEW_TYPE_ITEM_PASS';

/** `InfoCard.Styling` — two font *names*, and no size, weight or colour. */
export interface InfoCardStylingValue {
  title_font_name?: string;
  description_font_name?: string;
}

export interface InfoCardValue {
  title?: string;
  description?: string;
  expand?: boolean;
  view_type?: InfoCardViewType;
  analytics?: Analytics | null;
  /** Field 6 is `repeated InfoCard`: the message nests into itself to any depth. */
  additional_info?: InfoCardValue[];
  styling?: InfoCardStylingValue;
}

export type InfoCard = Any<InfoCardValue, typeof TYPE_URLS.infoCard>;

/** `swiggy.im.v1.Marker`. The two icons are media identities, resolved like any other. */
export interface MarkerValue {
  selected_icon?: string;
  unselected_icon?: string;
  text?: string;
  subtext?: string;
  description?: string;
}

export interface MarkerCardValue {
  /** The same `ImageInfoLayoutCard.ItemStyle` the image cards carry (`messages.proto:9655`). */
  item_style?: ItemStyleValue;
  markers: MarkerValue[];
}

export type MarkerCard = Any<MarkerCardValue, typeof TYPE_URLS.markerCard>;

/** `swiggy.im.v1.LineItem` — one table row. */
export interface LineItemValue {
  title?: string;
  description?: string;
}

/** `swiggy.im.v1.Content` — the value half of `TabularCard.content`. */
export interface TabularContentValue {
  line_items: LineItemValue[];
}

export interface TabularCardValue {
  title?: string;
  /**
   * `map<string, Content>`. proto3 guarantees no map ordering, so the key order here is whatever
   * the server serialised — which JSON preserves and the renderer therefore renders in. There is no
   * separate order field to prefer, and sorting the keys client-side would impose an order the
   * server did not choose.
   */
  content?: Record<string, TabularContentValue>;
  expand?: boolean;
  analytics?: Analytics | null;
}

export type TabularCard = Any<TabularCardValue, typeof TYPE_URLS.tabularCard>;

function isInfoCardValue(value: unknown): value is InfoCardValue {
  if (!isRecord(value)) return false;
  return (
    isLayoutOptionalString(value.title) &&
    isLayoutOptionalString(value.description) &&
    isLayoutOptionalBoolean(value.expand) &&
    isLayoutOptionalString(value.view_type) &&
    isLayoutOptionalRecord(value.analytics) &&
    isLayoutOptionalRecord(value.styling) &&
    (value.additional_info === undefined ||
      (Array.isArray(value.additional_info) && value.additional_info.every(isInfoCardValue)))
  );
}

export function isInfoCard(card: Any): card is InfoCard {
  return card.type_url === TYPE_URLS.infoCard && isInfoCardValue(card.value);
}

export function isMarkerCard(card: Any): card is MarkerCard {
  if (card.type_url !== TYPE_URLS.markerCard || !isRecord(card.value)) return false;
  const { item_style, markers } = card.value;
  return (
    isLayoutOptionalRecord(item_style) &&
    Array.isArray(markers) &&
    markers.every(
      (marker) =>
        isRecord(marker) &&
        isLayoutOptionalString(marker.selected_icon) &&
        isLayoutOptionalString(marker.unselected_icon) &&
        isLayoutOptionalString(marker.text) &&
        isLayoutOptionalString(marker.subtext) &&
        isLayoutOptionalString(marker.description)
    )
  );
}

export function isTabularCard(card: Any): card is TabularCard {
  if (card.type_url !== TYPE_URLS.tabularCard || !isRecord(card.value)) return false;
  const { title, content, expand, analytics } = card.value;
  if (
    !isLayoutOptionalString(title) ||
    !isLayoutOptionalBoolean(expand) ||
    !isLayoutOptionalRecord(analytics)
  ) {
    return false;
  }
  if (content === undefined) return true;
  return (
    isRecord(content) &&
    Object.values(content).every(
      (entry) =>
        isRecord(entry) &&
        Array.isArray(entry.line_items) &&
        entry.line_items.every(
          (item) =>
            isRecord(item) &&
            isLayoutOptionalString(item.title) &&
            isLayoutOptionalString(item.description)
        )
    )
  );
}

export function isPathwaysWidget(card: Any): card is PathwaysWidget {
  if (
    card.type_url !== TYPE_URLS.pathwaysWidget ||
    !isRecord(card.value) ||
    !isRecord(card.value.grid_elements) ||
    !isAny(card.value.grid_elements.info_with_style)
  ) {
    return false;
  }
  return (
    typeof card.value.id === 'string' &&
    isPathwaysInfoCard(card.value.grid_elements.info_with_style) &&
    isNavigationAnalytics(card.value.analytics)
  );
}

/*
 * Search chrome — `swiggy.gandalf.widgets.v2.SearchBar` and `swiggy.gandalf.widgets.v2.Navigation`.
 *
 * Both are F-015 "observed on the wire with no dispatch entry": `SearchBar` is occurrence 1 of the
 * captured Categories response (`categories.md:251`) and `Navigation` is occurrence 1 of the
 * captured Search response (`search-results.md:330`). Both arrive in `SuccessResponse.cards`, not in
 * a config bucket, so they dispatch through `CARD_RENDERERS` rather than `extractPageChrome`.
 *
 * Every field below is a field of the generated schema (`messages.proto:7190`, `:5848`, `:7990`,
 * `:2221`); nothing is added and nothing is renamed. Fields are modelled optional throughout because
 * neither response body has been decoded field by field — only its `type_url` occurrence order is
 * documented — and asserting a field is always present is a claim about bytes nobody has read.
 */

/** `swiggy.gandalf.widgets.v2.SearchBar` — `messages.proto:7190`, six fields, all of them here. */
export interface SearchBarValue {
  placeholder?: string;
  /** Field 2. Never rendered: see `widgets/search.tsx`, which records why. */
  category?: string;
  /**
   * Field 3 is the shared `swiggy.gandalf.widgets.v2.Cta` (`messages.proto:2652`), narrowed to the
   * same projection `ImageCardInfoValue.action` already uses so both reach one press channel.
   */
  cta?: StateWidgetCtaValue | null;
  has_custom_style?: boolean;
  /** Field 5 is a `float` in dp — wire geometry, not a client constant. */
  height?: number;
  render_type?: string;
}

export type SearchBar = Any<SearchBarValue, typeof TYPE_URLS.searchBar>;

/**
 * `swiggy.gandalf.widgets.v2.Tab` — `messages.proto:7990`, **42 fields**. Narrow client model: the
 * fields the refinement strip consumes, with an index signature retaining every other declared
 * field without inventing a consumer for it. Same shape, and the same reason, as `HeaderValue`
 * above (`renderers/header.md` §B: "Model more fields only when something consumes them").
 */
export interface TabValue {
  id?: string;
  title?: string;
  image_id?: string;
  selected?: boolean;
  sub_title?: string;
  selected_text_color?: string;
  unselected_text_color?: string;
  /** Fields 24/25 — the `FontName` enum, the same identity `Label.font_name` sends. */
  select_title_font?: RecoveredEnumValue;
  unselect_title_font?: RecoveredEnumValue;
  [field: string]: unknown;
}

/** `swiggy.gandalf.widgets.v2.CategorySelection` — `messages.proto:2221`, nine fields, all here. */
export interface CategorySelectionValue {
  id?: string;
  title?: string;
  subtitle?: string;
  /** Field 4 is a `string`, not a number. SYS-20: a server-authored display value, rendered verbatim. */
  item_count?: string;
  image_id?: string;
  selected?: boolean;
  analytics?: Analytics | null;
  /** Fields 8/9 are `swiggy.platform.shared.marketplace` messages; opaque until something reads them. */
  marketplace?: Record<string, unknown> | null;
  marketplace_context?: Record<string, unknown> | null;
}

/** `swiggy.gandalf.widgets.v2.NavigationViewType` — `messages.proto:5860`. */
export type NavigationViewType =
  | 'NAVIGATION_VIEW_TYPE_INVALID'
  | 'NAVIGATION_VIEW_TYPE_HORIZONTAL_TABS'
  | 'NAVIGATION_VIEW_TYPE_VERTICAL_TABS';

/** `swiggy.gandalf.widgets.v2.Navigation` — `messages.proto:5848`, six fields, all of them here. */
export interface NavigationValue {
  /** Field 1 is singular-named and repeated; the schema's own name is kept so it stays greppable. */
  tab?: TabValue[];
  categories?: CategorySelectionValue[];
  hide_tab?: boolean;
  meta?: Record<string, string>;
  inactive_tab_text_color_on_badge_selection?: string;
  navigation_view_type?: NavigationViewType | number;
}

export type Navigation = Any<NavigationValue, typeof TYPE_URLS.navigation>;

export function isSearchBar(card: Any): card is SearchBar {
  if (card.type_url !== TYPE_URLS.searchBar || !isRecord(card.value)) return false;
  const value = card.value;
  return (
    isLayoutOptionalString(value.placeholder) &&
    isLayoutOptionalString(value.category) &&
    // Deliberately only "is it a message?": `Cta` sends every scalar optional, so demanding
    // link/text/type here would drop a whole search bar over an unset CTA field.
    isLayoutOptionalRecord(value.cta) &&
    isLayoutOptionalBoolean(value.has_custom_style) &&
    isLayoutOptionalFiniteNumber(value.height) &&
    isLayoutOptionalString(value.render_type)
  );
}

function isTabValue(value: unknown): value is TabValue {
  if (!isRecord(value)) return false;
  return (
    isLayoutOptionalString(value.id) &&
    isLayoutOptionalString(value.title) &&
    isLayoutOptionalString(value.image_id) &&
    isLayoutOptionalBoolean(value.selected) &&
    isLayoutOptionalString(value.sub_title) &&
    isLayoutOptionalString(value.selected_text_color) &&
    isLayoutOptionalString(value.unselected_text_color) &&
    isLayoutOptionalEnum(value.select_title_font) &&
    isLayoutOptionalEnum(value.unselect_title_font)
  );
}

function isCategorySelectionValue(value: unknown): value is CategorySelectionValue {
  if (!isRecord(value)) return false;
  return (
    isLayoutOptionalString(value.id) &&
    isLayoutOptionalString(value.title) &&
    isLayoutOptionalString(value.subtitle) &&
    isLayoutOptionalString(value.item_count) &&
    isLayoutOptionalString(value.image_id) &&
    isLayoutOptionalBoolean(value.selected) &&
    isLayoutOptionalRecord(value.analytics) &&
    isLayoutOptionalRecord(value.marketplace) &&
    isLayoutOptionalRecord(value.marketplace_context)
  );
}

export function isNavigation(card: Any): card is Navigation {
  if (card.type_url !== TYPE_URLS.navigation || !isRecord(card.value)) return false;
  const value = card.value;
  return (
    (value.tab === undefined ||
      (Array.isArray(value.tab) && value.tab.every(isTabValue))) &&
    (value.categories === undefined ||
      (Array.isArray(value.categories) && value.categories.every(isCategorySelectionValue))) &&
    isLayoutOptionalBoolean(value.hide_tab) &&
    isLayoutOptionalRecord(value.meta) &&
    isLayoutOptionalString(value.inactive_tab_text_color_on_badge_selection) &&
    isLayoutOptionalEnum(value.navigation_view_type)
  );
}

/*
 * Search suggestion surfaces — `SearchBarSuggestions`, `SearchQueryList`, `GlobalAutoSuggestion`.
 *
 * The remaining three F-015 "observed on the wire with no dispatch entry" gandalf widgets. Unlike
 * `SearchBar`/`Navigation` above, these three have been decoded field by field from the captured
 * bytes, so the field notes below cite observed values rather than schema alone:
 *
 *   - `_wire/0023…presearch.res.bin` @999  `SearchBarSuggestions`  (also 0039, 0256, 0272)
 *   - `_wire/0023…presearch.res.bin` @1178 `SearchQueryList`
 *   - `_wire/0151…auto_suggest.res.bin`    `GlobalAutoSuggestion` ×6, one with 4 nested children
 *
 * All three arrive in `SuccessResponse.cards` (`search.md:277-279`, `search-suggest.md:269-275`),
 * so they dispatch through `CARD_RENDERERS`, not `extractPageChrome`. Every field below is a field
 * of the generated schema (`messages.proto:7202`, `:7231`, `:7219`, `:7753`, `:3969`, `:3973`);
 * nothing is added and nothing is renamed. Everything stays optional: proto3 scalars are
 * indistinguishable from unset, and four of the six captured suggestions omit fields a fifth sends.
 */

/** `swiggy.gandalf.widgets.v2.Suggestion` — `messages.proto:7753`. One field, and it is here. */
export interface SuggestionValue {
  text?: string;
}

/**
 * `swiggy.gandalf.widgets.v2.SearchBarSuggestions` — `messages.proto:7202`, both fields.
 * Captured: eight single-word `suggestions` plus `search_bar_pre_text`.
 */
export interface SearchBarSuggestionsValue {
  suggestions?: SuggestionValue[];
  search_bar_pre_text?: string;
}

export type SearchBarSuggestions = Any<
  SearchBarSuggestionsValue,
  typeof TYPE_URLS.searchBarSuggestions
>;

/** `swiggy.gandalf.widgets.v2.SearchItem` — `messages.proto:7219`, all six fields. */
export interface SearchItemValue {
  query?: string;
  /** Field 2. A free string with no observed value — see `widgets/search.tsx`. */
  type?: string;
  promoted?: boolean;
  cta?: StateWidgetCtaValue | null;
  analytics?: Analytics | null;
  icon?: string;
}

/** `swiggy.gandalf.widgets.v2.WidgetType` — `messages.proto:8902`. Captured value: `5`. */
export type SearchQueryWidgetType =
  | 'WIDGET_TYPE_INVALID'
  | 'WIDGET_TYPE_RECENT_SEARCHES'
  | 'WIDGET_TYPE_TRENDING_SEARCHES'
  | 'WIDGET_TYPE_PREDICTED_SEARCHES'
  | 'WIDGET_TYPE_FREQUENT_SEARCHES'
  | 'WIDGET_TYPE_SCROLLABLE_RECENT_SEARCHES'
  | 'WIDGET_TYPE_GRADIENT_SEARCHES'
  | 'WIDGET_TYPE_GRADIENT_SEARCHES_V2';

/** `swiggy.gandalf.widgets.v2.Alignment` — `messages.proto:1270`. */
export type ServerAlignment =
  | 'ALIGNMENT_INVALID'
  | 'ALIGNMENT_LEFT'
  | 'ALIGNMENT_RIGHT'
  | 'ALIGNMENT_CENTER';

/**
 * `swiggy.gandalf.widgets.v2.SearchQueryList` — `messages.proto:7231`, all thirteen fields.
 *
 * The captured occurrence sends `id`, `title`, `widget_type`, `min_items_to_display`,
 * `max_items_to_display` and `analytics` — and **no `search_items`**. The server declares the
 * container; the client's persisted history fills it and may not invent one when the widget is
 * absent (`search.md:326-329`).
 */
export interface SearchQueryListValue {
  id?: string;
  title?: string;
  widget_type?: SearchQueryWidgetType | number;
  min_items_to_display?: number;
  max_items_to_display?: number;
  search_items?: SearchItemValue[];
  subtitle?: string;
  highlight_pre_string?: string;
  highlight_post_string?: string;
  analytics?: Analytics | null;
  leading_icon?: string;
  background_image?: string;
  alignment?: ServerAlignment | number;
}

export type SearchQueryList = Any<SearchQueryListValue, typeof TYPE_URLS.searchQueryList>;

/** `swiggy.gandalf.widgets.v2.GlobalAutoSuggestion.Badge.BadgeType` — `messages.proto:3975`. */
export type SuggestionBadgeType = 'BADGE_TYPE_INVALID' | 'BADGE_TYPE_AD' | 'BADGE_TYPE_OVERLAY';

/** `swiggy.gandalf.widgets.v2.GlobalAutoSuggestion.Badge` — `messages.proto:3973`, all five. */
export interface SuggestionBadgeValue {
  type?: SuggestionBadgeType | number;
  text?: string;
  background_color?: string;
  text_color?: string;
  icon?: string;
}

/** `swiggy.gandalf.widgets.v2.OrderabilityCommunication` — `messages.proto:6154`, all three. */
export interface OrderabilityCommunicationValue {
  text?: string;
  text_colour?: string;
  icon_id?: string;
}

/**
 * `swiggy.gandalf.widgets.v2.GlobalAutoSuggestion` — `messages.proto:3969`, **48 fields**. Narrow
 * client model: the fields the suggestion row consumes, with an index signature retaining every
 * other declared field without inventing a consumer for it — the same shape, and the same reason,
 * as `TabValue` and `HeaderValue` above.
 *
 * `orderxability_communication` is spelled exactly as the schema spells it (field 17). The typo is
 * the server's; renaming it here would silently drop the field.
 */
export interface GlobalAutoSuggestionValue {
  /** Field 1, `SuggestionType`. Captured: 7, 9, 10, 11 — all Instamart/other arms. */
  suggestion_type?: RecoveredEnumValue;
  sub_category?: string;
  text?: string;
  /** Field 4 carries the same copy as `text` with the server's own span markers embedded. */
  highlighted_text?: string;
  highlight_pre_string?: string;
  highlight_post_string?: string;
  /** Fields 7/8 are SYS-20 display strings. Never parsed, never compared, never recomputed. */
  price?: string;
  discount?: string;
  cloudinary_id?: string;
  cta?: StateWidgetCtaValue | null;
  is_disabled?: boolean;
  orderxability_communication?: OrderabilityCommunicationValue | null;
  /** Field 19. Captured as semantic role names, not literals — exactly what the resolver wants. */
  sub_category_color?: string;
  category?: string;
  category_color?: string;
  category_font?: RecoveredEnumValue;
  sub_category_font?: RecoveredEnumValue;
  leading_image_id?: string;
  /** Field 29, a `float` in dp — wire geometry, like `SearchBar.height`. */
  corner_radius?: number;
  analytics?: Analytics | null;
  nested_suggestions?: GlobalAutoSuggestionValue[];
  /** Field 33. One observed value, a free string; not branched on — see `widgets/search.tsx`. */
  variant_type?: string;
  /** Field 34. Captured as a literal hex on every row, which the role resolver rejects. */
  background_color?: string;
  is_promoted?: boolean;
  badges?: SuggestionBadgeValue[];
  special_highlight_pre_string?: string;
  special_highlight_post_string?: string;
  special_highlight_color?: string;
  [field: string]: unknown;
}

export type GlobalAutoSuggestion = Any<
  GlobalAutoSuggestionValue,
  typeof TYPE_URLS.globalAutoSuggestion
>;

function isSuggestionValue(value: unknown): value is SuggestionValue {
  return isRecord(value) && isLayoutOptionalString(value.text);
}

export function isSearchBarSuggestions(card: Any): card is SearchBarSuggestions {
  if (card.type_url !== TYPE_URLS.searchBarSuggestions || !isRecord(card.value)) return false;
  const value = card.value;
  return (
    (value.suggestions === undefined ||
      (Array.isArray(value.suggestions) && value.suggestions.every(isSuggestionValue))) &&
    isLayoutOptionalString(value.search_bar_pre_text)
  );
}

function isSearchItemValue(value: unknown): value is SearchItemValue {
  if (!isRecord(value)) return false;
  return (
    isLayoutOptionalString(value.query) &&
    isLayoutOptionalString(value.type) &&
    isLayoutOptionalBoolean(value.promoted) &&
    // Message-ness only, for the reason `isSearchBar` gives: `Cta` sends every scalar optional.
    isLayoutOptionalRecord(value.cta) &&
    isLayoutOptionalRecord(value.analytics) &&
    isLayoutOptionalString(value.icon)
  );
}

export function isSearchQueryList(card: Any): card is SearchQueryList {
  if (card.type_url !== TYPE_URLS.searchQueryList || !isRecord(card.value)) return false;
  const value = card.value;
  return (
    isLayoutOptionalString(value.id) &&
    isLayoutOptionalString(value.title) &&
    isLayoutOptionalEnum(value.widget_type) &&
    isLayoutOptionalFiniteNumber(value.min_items_to_display) &&
    isLayoutOptionalFiniteNumber(value.max_items_to_display) &&
    (value.search_items === undefined ||
      (Array.isArray(value.search_items) && value.search_items.every(isSearchItemValue))) &&
    isLayoutOptionalString(value.subtitle) &&
    isLayoutOptionalString(value.highlight_pre_string) &&
    isLayoutOptionalString(value.highlight_post_string) &&
    isLayoutOptionalRecord(value.analytics) &&
    isLayoutOptionalString(value.leading_icon) &&
    isLayoutOptionalString(value.background_image) &&
    isLayoutOptionalEnum(value.alignment)
  );
}

function isSuggestionBadgeValue(value: unknown): value is SuggestionBadgeValue {
  if (!isRecord(value)) return false;
  return (
    isLayoutOptionalEnum(value.type) &&
    isLayoutOptionalString(value.text) &&
    isLayoutOptionalString(value.background_color) &&
    isLayoutOptionalString(value.text_color) &&
    isLayoutOptionalString(value.icon)
  );
}

/**
 * Recursive by necessity: `nested_suggestions` (field 32) is the same message, and the captured
 * parent carries four children. Validating only the array would let a malformed child through the
 * guard and into the renderer, where the whole rail would be lost rather than one row.
 */
function isGlobalAutoSuggestionValue(value: unknown): value is GlobalAutoSuggestionValue {
  if (!isRecord(value)) return false;
  return (
    isLayoutOptionalEnum(value.suggestion_type) &&
    isLayoutOptionalString(value.sub_category) &&
    isLayoutOptionalString(value.text) &&
    isLayoutOptionalString(value.highlighted_text) &&
    isLayoutOptionalString(value.highlight_pre_string) &&
    isLayoutOptionalString(value.highlight_post_string) &&
    isLayoutOptionalString(value.price) &&
    isLayoutOptionalString(value.discount) &&
    isLayoutOptionalString(value.cloudinary_id) &&
    isLayoutOptionalRecord(value.cta) &&
    isLayoutOptionalBoolean(value.is_disabled) &&
    isLayoutOptionalRecord(value.orderxability_communication) &&
    isLayoutOptionalString(value.sub_category_color) &&
    isLayoutOptionalString(value.category) &&
    isLayoutOptionalString(value.category_color) &&
    isLayoutOptionalEnum(value.category_font) &&
    isLayoutOptionalEnum(value.sub_category_font) &&
    isLayoutOptionalString(value.leading_image_id) &&
    isLayoutOptionalFiniteNumber(value.corner_radius) &&
    isLayoutOptionalRecord(value.analytics) &&
    (value.nested_suggestions === undefined ||
      (Array.isArray(value.nested_suggestions) &&
        value.nested_suggestions.every(isGlobalAutoSuggestionValue))) &&
    isLayoutOptionalString(value.variant_type) &&
    isLayoutOptionalString(value.background_color) &&
    isLayoutOptionalBoolean(value.is_promoted) &&
    (value.badges === undefined ||
      (Array.isArray(value.badges) && value.badges.every(isSuggestionBadgeValue))) &&
    isLayoutOptionalString(value.special_highlight_pre_string) &&
    isLayoutOptionalString(value.special_highlight_post_string) &&
    isLayoutOptionalString(value.special_highlight_color)
  );
}

export function isGlobalAutoSuggestion(card: Any): card is GlobalAutoSuggestion {
  return (
    card.type_url === TYPE_URLS.globalAutoSuggestion && isGlobalAutoSuggestionValue(card.value)
  );
}

/*
 * StackedWidget — `swiggy.presentation.food.v2.StackedWidget` (`messages.proto:15914`), the
 * server-composed tabbed collection Home serves. Every field below is one §B of
 * `docs/live-blueprint/renderers/stacked-widget.md` records as *observed* in captures 0071 and
 * 0099; the six fields that decode absent in both — `widget_separator_config`,
 * `background_asset_id`, `view_type`, `frequency_capping`, `progress_bar_config` and
 * `auto_scroll_config` — are deliberately NOT modelled. The last two are load-bearing absences:
 * this widget has no timer, progress bar, auto-advance or rotating tabs, so nothing may advance
 * its selection on its own.
 */

/**
 * `StackedWidget.TabStyle` — `messages.proto:15961`. `tab_type` is the invariant presentation
 * selector (§I); `tab_bg_color` arrives as the role string `background_secondary`, never a literal.
 */
export interface StackedTabStyleValue {
  tab_type?: RecoveredEnumValue;
  tab_bg_color?: string;
}

/** `StackedWidget.StackedDetails` — `messages.proto:15939`. Field 6 is the only observed arm. */
export interface StackedDetailsValue {
  item_collection_card?: ItemCollectionCardValue | null;
}

/** `StackedWidget.CtaDetail` — `messages.proto:15918`. Field 2 is the only observed arm. */
export interface StackedCtaDetailValue {
  /** The shared gandalf `Cta`, narrowed to the projection every other server button already uses. */
  text_cta?: StateWidgetCtaValue | null;
}

/**
 * `StackedWidget.InfoWithStyle` — `messages.proto:15928`. `relevance` (field 5) and the nested
 * `header_` (field 6) decode absent in both captures and are not modelled. `layout` is retained as
 * recovered wire structure (§D) rather than consumed as presentation.
 */
export interface StackedInfoValue {
  tab_id?: string;
  layout?: RecoveredWidgetLayoutValue | null;
  stacked_details?: StackedDetailsValue | null;
  cta_detail?: StackedCtaDetailValue | null;
}

export interface StackedWidgetValue {
  /** Field 1, `swiggy.gandalf.widgets.v2.Header`: present in 0071, absent in 0099 (§E). */
  header_?: HeaderValue | null;
  /** Field 2, the shared gandalf `Tab` — the same message the Navigation strip already models. */
  tabs: TabValue[];
  /**
   * Field 3, `Layout.Theme`. Retained opaque: the decode fixes its two populated members by field
   * number only, so naming them here would be inventing a contract. The tab strip's own backdrop
   * comes from the named `tab_style.tab_bg_color` role instead.
   */
  widget_theme?: Record<string, unknown> | null;
  /** Field 6. Joined to `tabs` by the opaque server `tab.id`/`info.tab_id`, never by position. */
  info: StackedInfoValue[];
  analytics?: Analytics | null;
  tab_style?: StackedTabStyleValue | null;
  id?: string;
  entity_id?: string;
  /** `IM_WIDGET` in both captures. Retained as server data; never a presentation input. */
  entity_type?: string;
}

export type StackedWidget = Any<StackedWidgetValue, typeof TYPE_URLS.stackedWidget>;

function isStackedInfoValue(value: unknown): value is StackedInfoValue {
  if (!isRecord(value)) return false;
  return (
    isLayoutOptionalString(value.tab_id) &&
    (value.layout === undefined ||
      value.layout === null ||
      isRecoveredWidgetLayout(value.layout)) &&
    isLayoutOptionalRecord(value.stacked_details) &&
    isLayoutOptionalRecord(value.cta_detail)
  );
}

function isStackedTabStyleValue(value: unknown): value is StackedTabStyleValue {
  if (!isRecord(value)) return false;
  return isLayoutOptionalEnum(value.tab_type) && isLayoutOptionalString(value.tab_bg_color);
}

export function isStackedWidget(card: Any): card is StackedWidget {
  if (card.type_url !== TYPE_URLS.stackedWidget || !isRecord(card.value)) return false;
  const value = card.value;
  return (
    Array.isArray(value.tabs) &&
    value.tabs.every(isTabValue) &&
    Array.isArray(value.info) &&
    value.info.every(isStackedInfoValue) &&
    isLayoutOptionalRecord(value.header_) &&
    isLayoutOptionalRecord(value.widget_theme) &&
    isLayoutOptionalRecord(value.analytics) &&
    (value.tab_style === undefined ||
      value.tab_style === null ||
      isStackedTabStyleValue(value.tab_style)) &&
    isLayoutOptionalString(value.id) &&
    isLayoutOptionalString(value.entity_id) &&
    isLayoutOptionalString(value.entity_type)
  );
}

/**
 * `swiggy.gandalf.widgets.v2.BottomBar` — `messages.proto:1689`.
 *
 * BottomBar is carried in `SuccessResponse.cards` even though it renders in the fixed app shell.
 * The client therefore validates it at the Any boundary, extracts it from the scrolling feed, and
 * retains the server's repeated option order. Unconsumed schema messages stay opaque records until
 * a renderer earns a field-level projection; every scalar below keeps its generated field name.
 */
export type BottomBarVariant =
  | 'BOTTOM_BAR_VARIANT_INVALID'
  | 'BOTTOM_BAR_VARIANT_TOP_NAVIGATION_BAR'
  | 'BOTTOM_BAR_VARIANT_TOP_NAVIGATION_BAR_FTUE'
  | 'BOTTOM_BAR_VARIANT_OVERLAY'
  | 'BOTTOM_BAR_VARIANT_TOP_NAVIGATION_BAR_V2'
  | (string & {})
  | number;

export type BottomBarOrientation =
  | 'LAYOUT_ORIENTATION_INVALID'
  | 'LAYOUT_ORIENTATION_VERTICAL'
  | 'LAYOUT_ORIENTATION_HORIZONTAL'
  | (string & {})
  | number;

export type BottomBarOptionType =
  | 'TYPE_INVALID'
  | 'TYPE_INLINE'
  | 'TYPE_EXPANDABLE'
  | 'TYPE_EXPANDABLE_HORIZONTAL'
  | 'TYPE_EXPANDABLE_VERTICAL'
  | 'TYPE_FULL_IMAGE'
  | 'TYPE_FLICKER'
  | (string & {})
  | number;

export type BottomBarAssetMediaType =
  | 'CREATIVE_TYPE_INVALID'
  | 'CREATIVE_TYPE_IMAGE'
  | 'CREATIVE_TYPE_LOTTE'
  | 'CREATIVE_TYPE_VIDEO'
  | 'CREATIVE_TYPE_ICON'
  | (string & {})
  | number;

export interface BottomBarAccessibilityValue {
  alt_text?: string;
  alt_text_cta?: string;
}

export interface BottomBarAnalyticsValue {
  screen_name?: string;
  context?: string;
  object_value?: string;
  impression_object_name?: string;
  click_object_name?: string;
  attribution_context?: string;
  position?: number;
  extra_fields?: Record<string, string | number | boolean | null>;
}

export interface BottomBarOptionValue {
  type?: BottomBarOptionType;
  title?: string;
  subtitle?: string;
  selected_text_color?: string;
  unselected_text_color?: string;
  selected_image_id?: string;
  unselected_image_id?: string;
  cta?: MediaCtaValue | null;
  items?: BottomBarOptionValue[];
  layout?: Record<string, unknown> | null;
  selected_background_color?: string;
  unselected_background_color?: string;
  selected_image_tint?: string;
  accessibility?: BottomBarAccessibilityValue | null;
  analytics?: BottomBarAnalyticsValue | null;
  selected_asset_id?: string;
  unselected_asset_id?: string;
  asset_media_type?: BottomBarAssetMediaType;
  selected_placeholder_image_id?: string;
  unselected_placeholder_image_id?: string;
  default_bl_option?: boolean;
  pre_selected_option?: boolean;
  selected_lotte_style?: Record<string, unknown> | null;
  unselected_lotte_style?: Record<string, unknown> | null;
  dark_theme?: Record<string, unknown> | null;
  light_theme?: Record<string, unknown> | null;
  item_style?: Record<string, unknown> | null;
  dynamic_info_v2?: Record<string, unknown>[];
  selected_text_style?: string;
  unselected_text_style?: string;
  bl_identifier?: string;
  id?: string;
  transition_asset_id?: string;
  bottom_bar_theme?: Record<string, unknown> | null;
  overlay?: Record<string, unknown> | null;
  tooltip_v2?: Record<string, unknown> | null;
}

export interface BottomBarValue {
  options?: BottomBarOptionValue[];
  variant?: BottomBarVariant;
  orientation?: BottomBarOrientation;
  widget_id?: string;
  container_style?: Record<string, unknown> | null;
}

export type BottomBar = Any<BottomBarValue, typeof TYPE_URLS.bottomBar>;

function isBottomBarRecord(value: unknown): value is Record<string, unknown> {
  return isRecord(value) && !Array.isArray(value);
}

function isBottomBarOptionalRecord(value: unknown): boolean {
  return value === undefined || value === null || isBottomBarRecord(value);
}

function isBottomBarOptionalRecordArray(value: unknown): boolean {
  return (
    value === undefined ||
    (Array.isArray(value) && value.every(isBottomBarRecord))
  );
}

function isBottomBarAccessibility(value: unknown): value is BottomBarAccessibilityValue {
  return (
    isBottomBarRecord(value) &&
    isLayoutOptionalString(value.alt_text) &&
    isLayoutOptionalString(value.alt_text_cta)
  );
}

function isBottomBarAnalytics(value: unknown): value is BottomBarAnalyticsValue {
  return (
    isBottomBarRecord(value) &&
    isLayoutOptionalString(value.screen_name) &&
    isLayoutOptionalString(value.context) &&
    isLayoutOptionalString(value.object_value) &&
    isLayoutOptionalString(value.impression_object_name) &&
    isLayoutOptionalString(value.click_object_name) &&
    isLayoutOptionalString(value.attribution_context) &&
    isLayoutOptionalFiniteNumber(value.position) &&
    isBottomBarOptionalRecord(value.extra_fields)
  );
}

function isBottomBarOption(value: unknown): value is BottomBarOptionValue {
  if (!isBottomBarRecord(value)) return false;
  return (
    isLayoutOptionalEnum(value.type) &&
    isLayoutOptionalString(value.title) &&
    isLayoutOptionalString(value.subtitle) &&
    isLayoutOptionalString(value.selected_text_color) &&
    isLayoutOptionalString(value.unselected_text_color) &&
    isLayoutOptionalString(value.selected_image_id) &&
    isLayoutOptionalString(value.unselected_image_id) &&
    (value.cta === undefined ||
      value.cta === null ||
      (isBottomBarRecord(value.cta) && isMediaCtaValue(value.cta))) &&
    (value.items === undefined ||
      (Array.isArray(value.items) && value.items.every(isBottomBarOption))) &&
    isBottomBarOptionalRecord(value.layout) &&
    isLayoutOptionalString(value.selected_background_color) &&
    isLayoutOptionalString(value.unselected_background_color) &&
    isLayoutOptionalString(value.selected_image_tint) &&
    (value.accessibility === undefined ||
      value.accessibility === null ||
      isBottomBarAccessibility(value.accessibility)) &&
    (value.analytics === undefined ||
      value.analytics === null ||
      isBottomBarAnalytics(value.analytics)) &&
    isLayoutOptionalString(value.selected_asset_id) &&
    isLayoutOptionalString(value.unselected_asset_id) &&
    isLayoutOptionalEnum(value.asset_media_type) &&
    isLayoutOptionalString(value.selected_placeholder_image_id) &&
    isLayoutOptionalString(value.unselected_placeholder_image_id) &&
    isLayoutOptionalBoolean(value.default_bl_option) &&
    isLayoutOptionalBoolean(value.pre_selected_option) &&
    isBottomBarOptionalRecord(value.selected_lotte_style) &&
    isBottomBarOptionalRecord(value.unselected_lotte_style) &&
    isBottomBarOptionalRecord(value.dark_theme) &&
    isBottomBarOptionalRecord(value.light_theme) &&
    isBottomBarOptionalRecord(value.item_style) &&
    isBottomBarOptionalRecordArray(value.dynamic_info_v2) &&
    isLayoutOptionalString(value.selected_text_style) &&
    isLayoutOptionalString(value.unselected_text_style) &&
    isLayoutOptionalString(value.bl_identifier) &&
    isLayoutOptionalString(value.id) &&
    isLayoutOptionalString(value.transition_asset_id) &&
    isBottomBarOptionalRecord(value.bottom_bar_theme) &&
    isBottomBarOptionalRecord(value.overlay) &&
    isBottomBarOptionalRecord(value.tooltip_v2)
  );
}

export function isBottomBar(card: Any): card is BottomBar {
  if (
    card.type_url !== TYPE_URLS.bottomBar ||
    !isRecord(card.value) ||
    Array.isArray(card.value)
  ) {
    return false;
  }
  return (
    (card.value.options === undefined ||
      (Array.isArray(card.value.options) &&
        card.value.options.every(isBottomBarOption))) &&
    isLayoutOptionalEnum(card.value.variant) &&
    isLayoutOptionalEnum(card.value.orientation) &&
    isLayoutOptionalString(card.value.widget_id) &&
    isBottomBarOptionalRecord(card.value.container_style)
  );
}
