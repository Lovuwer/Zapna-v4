import {
  TYPE_URLS,
  isBottomBar,
  isHeader,
  isPageConfigs,
  isPdpPageConfigs,
  isToolBar,
  hasCard,
  type Any,
  type BottomBar,
  type CardInfo,
  type Header,
  type PageConfigs,
  type PdpPageConfigs,
  type SuccessResponse,
  type ToolBar,
} from '../../api/envelope';

export const TOOL_BAR_TYPE_URL = TYPE_URLS.toolBar;
export const PAGE_CONFIGS_TYPE_URL = TYPE_URLS.pageConfigs;
export const PDP_PAGE_CONFIGS_TYPE_URL = TYPE_URLS.pdpPageConfigs;
export const BOTTOM_BAR_TYPE_URL = TYPE_URLS.bottomBar;

export interface ExtractedPageChrome {
  /** Top-level cards safe to send to `CardInfoRenderer`, in their original server order. */
  contentCards: CardInfo[];
  /** Kept as arrays because the wire can repeat page-level cards and order is server-owned. */
  toolBars: ToolBar[];
  /** Includes malformed values so masthead state can fail closed instead of treating them as absent. */
  toolBarOccurrences: number;
  pageConfigs: PageConfigs[];
  /** Includes malformed values so a controller consumer can fail closed instead of treating them as absent. */
  pageConfigOccurrences: number;
  /** PDP sends its own config alongside PageConfigs; they are separate type_urls (`pdp.md:319-320`). */
  pdpPageConfigs: PdpPageConfigs[];
  /**
   * Top-level `swiggy.gandalf.widgets.v2.Header` — the nav-shell content (owner ruling #56: client
   * owns the shell, server owns `title`/`subtitle`/`is_back_navigation`). Arrives either in the card
   * list or a config bucket; both are walked below (`renderers/header.md` §I).
   */
  headers: Header[];
  /** Fixed server-authored navigation/action chrome, retained in repeated wire order. */
  bottomBars: BottomBar[];
}

/**
 * Validates a server-authored index against the bounds of the collection it points into
 * (`pdp.md:441-449`). Returns `null` when the server omitted it or sent it out of range — the caller
 * must degrade, never substitute a constant. A campaign/product/store-keyed default here would be the
 * exact shape `00-FORMAT.md` §6 forbids, so the absence is deliberately not fillable.
 */
export function resolveServerIndex(index: number | undefined, itemCount: number): number | null {
  if (index === undefined || itemCount <= 0) return null;
  return index < itemCount ? index : null;
}

/**
 * Removes page-level chrome/config values from the rendering concern without changing the envelope.
 * Top-level card order is inspected first, followed by the insertion order of named config buckets.
 */
export function extractPageChrome(success: SuccessResponse): ExtractedPageChrome {
  const isPageChrome = (card: Any): boolean =>
    isToolBar(card) ||
    isPageConfigs(card) ||
    isPdpPageConfigs(card) ||
    isHeader(card) ||
    isBottomBar(card);
  // PageConfigs is a controller value, never content. A known PageConfigs type_url with a
  // malformed value must be discarded rather than falling through to the row registry.
  const isNonvisualPageChrome = (card: Any): boolean =>
    card.type_url === TOOL_BAR_TYPE_URL ||
    card.type_url === PAGE_CONFIGS_TYPE_URL ||
    isPageChrome(card);
  const contentCards = success.cards.filter(
    (cardInfo) => !hasCard(cardInfo) || !isNonvisualPageChrome(cardInfo.card)
  );
  const values: Any[] = [
    ...success.cards.flatMap((cardInfo) =>
      hasCard(cardInfo) && isNonvisualPageChrome(cardInfo.card) ? [cardInfo.card] : []),
    ...Object.values(success.configs ?? {}).flatMap((bucket) =>
      bucket.config_info?.flatMap((config) => config.card ? [config.card] : []) ?? []),
  ];

  return {
    contentCards,
    toolBars: values.filter(isToolBar),
    toolBarOccurrences: values.filter(
      (card) => card.type_url === TOOL_BAR_TYPE_URL
    ).length,
    pageConfigs: values.filter(isPageConfigs),
    pageConfigOccurrences: values.filter(
      (card) => card.type_url === PAGE_CONFIGS_TYPE_URL
    ).length,
    pdpPageConfigs: values.filter(isPdpPageConfigs),
    headers: values.filter(isHeader),
    bottomBars: values.filter(isBottomBar),
  };
}
