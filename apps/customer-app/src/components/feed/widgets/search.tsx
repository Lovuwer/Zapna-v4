import * as ReactNative from 'react-native';
import Svg, { Path } from 'react-native-svg';
import {
  TYPE_URLS,
  isGlobalAutoSuggestion,
  isNavigation,
  isSearchBar,
  isSearchBarSuggestions,
  isSearchQueryList,
  type CategorySelectionValue,
  type GlobalAutoSuggestionValue,
  type NavigationValue,
  type SearchItemValue,
  type SearchQueryListValue,
  type SuggestionBadgeValue,
  type TabValue,
} from '../../../api/donor-envelope';
import {
  resolveServerColorRole,
  resolveServerFontRole,
  semanticFonts,
  tokens,
} from '../../../theme/tokens';
import { resolveIllustration } from '../../illustrations';
import { resolveTileVariant } from '../tileVariants';
import type { CardRenderer, CardRendererProps } from '../registry';

const { FlatList, Text, View } = ReactNative;
const Pressable = ReactNative.Pressable ?? ReactNative.View;

export const SEARCH_BAR_TYPE_URL = TYPE_URLS.searchBar;
export const NAVIGATION_TYPE_URL = TYPE_URLS.navigation;
export const SEARCH_BAR_SUGGESTIONS_TYPE_URL = TYPE_URLS.searchBarSuggestions;
export const SEARCH_QUERY_LIST_TYPE_URL = TYPE_URLS.searchQueryList;
export const GLOBAL_AUTO_SUGGESTION_TYPE_URL = TYPE_URLS.globalAutoSuggestion;

/**
 * The five search-surface widgets F-015 measured as observed-but-undispatched. Two of them are
 * controls — the Categories
 * search entry (`categories.md` §B.3 occurrence 1, §B.4, §H.7) and the Search-results refinement
 * strip (`search-results.md` §B.3 occurrence 1, §B.4).
 *
 * `[zapna-authored]` presentation. Both wire shapes are fully known, but neither captured surface
 * may be reproduced — constraint 5 keeps captured labels, palettes and assets out of the build — so
 * what the server sends is rendered verbatim and how it looks is ours. The specs are the contract:
 * the search bar must not be replaced by a route-owned "Categories" content constant and its CTA
 * owns Search navigation (`categories.md:285-287`); the strip renders the ordered server
 * tabs/categories and their selection state and never imports a query-keyed refinement list
 * (`search-results.md:398-400`).
 *
 * The other three are the presearch and typed-search content: `SearchBarSuggestions` and
 * `SearchQueryList` (`search.md` §B.3 occurrences 1 and 2, §B.4) and `GlobalAutoSuggestion`
 * (`search-suggest.md` §B.3, six occurrences). Those three **are** decoded field by field from the
 * captured bytes — see `server/envelope.ts` for the per-field provenance — so their wire model is
 * observation, not schema inference. The presentation is still ours.
 *
 * `Navigation` is **not** PLP's `im.v1.NavigationCard` (`widgets/navigation.tsx`). It is a separate
 * message in a separate namespace and `search-results.md:405` requires its own exact registry entry;
 * the two must never be conflated. Both of these arrive in `SuccessResponse.cards`, so they dispatch
 * through `CARD_RENDERERS` — P-10's config-renderer path applies to `Header`, not to these.
 */

function hasDisplayString(value: string | undefined): value is string {
  return typeof value === 'string' && value.length > 0;
}

function accessibilityLabel(parts: (string | undefined)[]) {
  return parts.filter(hasDisplayString).join('\n');
}

// --- Navigation -------------------------------------------------------------------------------

type NavigationAxis = 'horizontal' | 'vertical';

/**
 * The one place presentation is selected, and it is selected by the server's own enum
 * (`00-FORMAT.md` §6 — nothing here branches on a campaign, tab, product, store or cart id).
 * Numeric keys are the same enum after a decoder that kept ordinals instead of JSON names, which is
 * why `NavigationCardRenderer` also accepts both forms.
 */
export const NAVIGATION_AXES: Record<string, NavigationAxis> = {
  NAVIGATION_VIEW_TYPE_HORIZONTAL_TABS: 'horizontal',
  1: 'horizontal',
  NAVIGATION_VIEW_TYPE_VERTICAL_TABS: 'vertical',
  2: 'vertical',
};

/**
 * `NAVIGATION_VIEW_TYPE_INVALID`, an unset field and an unrecognised ordinal all land here. A
 * column is the layout that asks nothing of the server: children in wire order, no scroller. It is
 * deliberately not "horizontal because the capture was horizontal" — that would make one observed
 * response the default for every future one.
 */
export const FALLBACK_NAVIGATION_AXIS: NavigationAxis = 'vertical';

export function resolveNavigationAxis(
  viewType: NavigationValue['navigation_view_type']
): NavigationAxis {
  return resolveTileVariant(String(viewType ?? ''), NAVIGATION_AXES, FALLBACK_NAVIGATION_AXIS);
}

function RefinementRail<T>({
  axis,
  data,
  keyExtractor,
  renderEntry,
}: {
  axis: NavigationAxis;
  data: T[];
  keyExtractor: (entry: T, index: number) => string;
  renderEntry: (entry: T) => React.ReactElement;
}) {
  const horizontal = axis === 'horizontal';

  return (
    // FlatList is the installed virtualized rail; FlashList is the upgrade path. Scrolling is tied
    // to the axis so a vertical strip stays a plain block inside the parent feed list rather than a
    // second vertical scroller nested in the first.
    <FlatList
      data={data}
      keyExtractor={keyExtractor}
      renderItem={({ item }) => renderEntry(item)}
      horizontal={horizontal}
      scrollEnabled={horizontal}
      showsHorizontalScrollIndicator={false}
      showsVerticalScrollIndicator={false}
      initialNumToRender={6}
      maxToRenderPerBatch={8}
      updateCellsBatchingPeriod={50}
      windowSize={5}
      removeClippedSubviews
      contentContainerStyle={styles.railContent}
      ItemSeparatorComponent={() => <View style={styles.railSeparator} />}
    />
  );
}

function RefinementChip({
  selected,
  label,
  imageId,
  children,
}: {
  selected: boolean;
  label: string;
  imageId: string | undefined;
  children: React.ReactNode;
}) {
  // A media identity the registry does not own — including any captured vendor URL —
  // resolves to nothing, and the chip renders text-only rather than reserving space for art
  // that will not arrive. Same judgement as `markerIconId` in `widgets/detail.tsx`.
  const Artwork = resolveIllustration(imageId);

  return (
    // [needs-state] Inert on purpose. `Tab.cta` (field 16) is a bare string with no observed value
    // and no type field, and `search-results.md` §B.2 defers the applied-filter request entirely
    // ("do not author a sample body"), so there is no destination to press towards yet. The tab
    // semantics and the server's selection state are still exposed.
    <View
      accessibilityRole="tab"
      accessibilityState={{ selected }}
      accessibilityLabel={label}
      style={[styles.chip, selected ? styles.chipSelected : undefined]}
    >
      {Artwork && (
        <View accessible={false} style={styles.chipArtwork}>
          <Artwork />
        </View>
      )}
      <View style={styles.chipText}>{children}</View>
    </View>
  );
}

function TabEntry({ tab }: { tab: TabValue }) {
  const selected = tab.selected === true;
  // Server colour and font identities reach the component only through the role resolvers, so a
  // captured vendor hex or typeface degrades to our token instead of becoming styling.
  const color = resolveServerColorRole(
    selected ? tab.selected_text_color : tab.unselected_text_color,
    selected ? tokens.color.ink : tokens.color.ink2
  );
  const fontFamily = resolveServerFontRole(
    selected ? tab.select_title_font : tab.unselect_title_font
  );

  return (
    <RefinementChip
      selected={selected}
      label={accessibilityLabel([tab.title, tab.sub_title])}
      imageId={tab.image_id}
    >
      {hasDisplayString(tab.title) && (
        <Text style={[styles.chipTitle, { color, fontFamily }]}>{tab.title}</Text>
      )}
      {hasDisplayString(tab.sub_title) && (
        <Text style={styles.chipSubtitle}>{tab.sub_title}</Text>
      )}
    </RefinementChip>
  );
}

function CategoryEntry({ category }: { category: CategorySelectionValue }) {
  const selected = category.selected === true;

  return (
    <RefinementChip
      selected={selected}
      label={accessibilityLabel([category.title, category.subtitle, category.item_count])}
      imageId={category.image_id}
    >
      {hasDisplayString(category.title) && (
        <Text style={[styles.chipTitle, selected ? styles.chipTitleSelected : undefined]}>
          {category.title}
        </Text>
      )}
      {hasDisplayString(category.subtitle) && (
        <Text style={styles.chipSubtitle}>{category.subtitle}</Text>
      )}
      {/* SYS-20: `item_count` is a server-authored display string (`messages.proto:2225` is a
          `string`, not a number). Rendered verbatim, never counted on device. */}
      {hasDisplayString(category.item_count) && (
        <Text style={styles.chipSubtitle}>{category.item_count}</Text>
      )}
    </RefinementChip>
  );
}

export function NavigationRenderer({ card }: CardRendererProps) {
  if (!isNavigation(card)) return null;
  const value = card.value;

  // `hide_tab` is the server's own visibility switch for field 1; the categories row is unaffected.
  const tabs = value.hide_tab === true ? [] : value.tab ?? [];
  const categories = value.categories ?? [];
  if (tabs.length === 0 && categories.length === 0) return null;

  const axis = resolveNavigationAxis(value.navigation_view_type);

  // [needs-state] `meta` (field 4) is an opaque `map<string,string>` with no observed key, and
  // `inactive_tab_text_color_on_badge_selection` (field 5) only applies while a `Tab.Badge` is
  // selected — a state no capture shows. Neither is consumed rather than guessed at.
  return (
    <View style={styles.navigation}>
      {tabs.length > 0 ? (
        <RefinementRail
          axis={axis}
          data={tabs}
          keyExtractor={(tab, index) => `${tab.id ?? tab.title ?? 'tab'}:${index}`}
          renderEntry={(tab) => <TabEntry tab={tab} />}
        />
      ) : null}
      {categories.length > 0 ? (
        <RefinementRail
          axis={axis}
          data={categories}
          keyExtractor={(category, index) =>
            `${category.id ?? category.title ?? 'category'}:${index}`
          }
          renderEntry={(category) => <CategoryEntry category={category} />}
        />
      ) : null}
    </View>
  );
}

// --- SearchBar --------------------------------------------------------------------------------

export const SEARCH_BAR_MASTHEAD_RENDER_TYPE = 'SEARCH_BAR_RENDER_TYPE_MASTHEAD';

function SearchGlyph() {
  return (
    <Svg
      width={tokens.size.categoriesSearchGlyph}
      height={tokens.size.categoriesSearchGlyph}
      viewBox="0 0 24 24"
      fill="none"
      accessibilityElementsHidden
    >
      <Path
        d="M11 4a7 7 0 1 0 0 14 7 7 0 0 0 0-14Zm5 12 4 4"
        stroke={tokens.color.ink}
        strokeWidth={tokens.size.hairline + tokens.size.hairline}
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </Svg>
  );
}

export function SearchBarRenderer({ card, onStateCtaPress }: CardRendererProps) {
  if (!isSearchBar(card)) return null;
  const { placeholder, category, cta, height, render_type } = card.value;

  // The one press channel every server `Cta` already uses (`registry.tsx` `onStateCtaPress`), so
  // "CTA decoding owns Search navigation" (`categories.md:287`) stays true without this widget
  // knowing a route. No handler means an inert field, not a tappable-but-dead one.
  const onPress = cta && onStateCtaPress ? () => onStateCtaPress(cta) : undefined;

  if (render_type === SEARCH_BAR_MASTHEAD_RENDER_TYPE) {
    return (
      <View style={styles.searchMasthead}>
        {hasDisplayString(category) ? (
          <Text accessibilityRole="header" numberOfLines={1} style={styles.searchMastheadTitle}>
            {category}
          </Text>
        ) : (
          <View style={{ flex: 1 }} />
        )}
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={hasDisplayString(cta?.text) ? cta.text : placeholder}
          accessibilityState={{ disabled: onPress === undefined }}
          disabled={onPress === undefined}
          onPress={onPress}
          android_ripple={tokens.ripple.iconOnLight}
          style={[
            styles.searchMastheadAction,
            {
              width: height ?? tokens.size.categoriesToolbarAction,
              height: height ?? tokens.size.categoriesToolbarAction,
            },
          ]}
        >
          <SearchGlyph />
        </Pressable>
      </View>
    );
  }

  return (
    <View style={styles.searchBar}>
      <Pressable
        accessibilityRole="search"
        accessibilityLabel={placeholder}
        accessibilityState={{ disabled: onPress === undefined }}
        disabled={onPress === undefined}
        onPress={onPress}
        // `height` (field 5) is wire geometry in dp, applied as a minimum so the field still grows
        // at large font scales. [needs-state] `has_custom_style` (field 4) is not branched on: no
        // capture pairs it with a height, so honouring the height whenever the server sends one is
        // the reading that discards no server data. `render_type` (field 6) has no observed value
        // either — a variant map over it would be a map of guesses.
        style={[styles.searchBarField, { minHeight: height ?? tokens.size.field }]}
      >
        {hasDisplayString(placeholder) && (
          <Text numberOfLines={1} style={styles.searchBarPlaceholder}>
            {placeholder}
          </Text>
        )}
      </Pressable>
      {/* [needs-state] `category` (field 2) is not rendered. Nothing decodes it, and it is as
          plausibly a search *scope* key as it is display copy; putting an unattributed string on
          screen is the guess, not omitting it. */}
    </View>
  );
}

// --- Server-marked highlight spans ---------------------------------------------------------------

export type HighlightEmphasis = 'plain' | 'highlight' | 'special';

export interface HighlightSpan {
  text: string;
  emphasis: HighlightEmphasis;
}

export interface HighlightMarkers {
  pre?: string;
  post?: string;
  specialPre?: string;
  specialPost?: string;
}

/**
 * Splits a server string on the server's **own** delimiters.
 *
 * `search-suggest.md:311` requires styled text to be built "from decoded semantic spans, not client
 * substring matching" — the client must never re-find the query inside the copy. It does not have
 * to: the server ships the copy pre-marked and ships the markers with it. Capture `0151` sends
 * `highlighted_text` alongside `highlight_pre_string`/`highlight_post_string`, and on one occurrence
 * `special_highlight_pre_string`/`special_highlight_post_string` as well — a second, differently
 * delimited span inside the same string. So both pairs can be live at once, and the earliest opener
 * wins.
 *
 * Nothing is dropped: concatenating the spans reproduces the input minus the markers. An opener with
 * no closer is left in place verbatim rather than stripped — stripping it would be editing server
 * copy on a guess. A marker pair with an empty or unset delimiter is inert, which also keeps the
 * scan from standing still on a zero-length match.
 */
export function splitHighlightSpans(
  text: string | undefined,
  markers: HighlightMarkers
): HighlightSpan[] {
  const source = text ?? '';
  const pairs = [
    { pre: markers.pre, post: markers.post, emphasis: 'highlight' as const },
    { pre: markers.specialPre, post: markers.specialPost, emphasis: 'special' as const },
  ].filter((pair) => hasDisplayString(pair.pre) && hasDisplayString(pair.post));

  const spans: HighlightSpan[] = [];
  const push = (value: string, emphasis: HighlightEmphasis) => {
    if (value.length > 0) spans.push({ text: value, emphasis });
  };

  let cursor = 0;
  for (;;) {
    let match: { open: number; from: number; to: number; next: number; emphasis: HighlightEmphasis } | null = null;
    for (const pair of pairs) {
      const open = source.indexOf(pair.pre as string, cursor);
      if (open === -1) continue;
      const from = open + (pair.pre as string).length;
      const close = source.indexOf(pair.post as string, from);
      if (close === -1) continue;
      if (match === null || open < match.open) {
        match = {
          open,
          from,
          to: close,
          next: close + (pair.post as string).length,
          emphasis: pair.emphasis,
        };
      }
    }
    if (match === null) break;
    push(source.slice(cursor, match.open), 'plain');
    push(source.slice(match.from, match.to), match.emphasis);
    cursor = match.next;
  }
  push(source.slice(cursor), 'plain');
  return spans;
}

function MarkedText({
  spans,
  style,
  highlightColor,
  specialColor,
  numberOfLines,
}: {
  spans: HighlightSpan[];
  style: object;
  highlightColor: string;
  specialColor: string;
  numberOfLines?: number;
}) {
  if (spans.length === 0) return null;

  return (
    <Text numberOfLines={numberOfLines} style={style}>
      {spans.map((span, index) =>
        span.emphasis === 'plain' ? (
          span.text
        ) : (
          <Text
            key={`${span.emphasis}:${index}`}
            style={{ color: span.emphasis === 'special' ? specialColor : highlightColor }}
          >
            {span.text}
          </Text>
        )
      )}
    </Text>
  );
}

// --- SearchBarSuggestions -------------------------------------------------------------------------

/**
 * The presearch search field's hint copy: `search_bar_pre_text` plus the ordered `Suggestion` list —
 * capture `0023` @999 sends both fields, with eight single-word hints.
 *
 * On the captured surface the hints rotate one at a time inside the input. This renderer does not
 * rotate them, and that is deliberate: `search.md:1024-1027` measures a `350 ms` rotator track but
 * records that its relationship to the view tracks "is not resolved, so do not turn it into an
 * invented dwell interval", and `search.md:1029` puts the rotation under the route's typing state,
 * which a feed card cannot see. So the card renders the whole ordered set the server sent, and the
 * route's `RotatingHintInput` (`search.md:642`, not yet built — there is no `/search-suggest` route)
 * reads the same decoded data when it lands. `[needs-state]` on the dwell interval only.
 *
 * `Suggestion` has exactly one field, `text`, so a hint has nothing to press towards: inertness here
 * is the schema's, not a deferral.
 */
export function SearchBarSuggestionsRenderer({ card }: CardRendererProps) {
  if (!isSearchBarSuggestions(card)) return null;
  const { search_bar_pre_text: preText, suggestions } = card.value;

  const hints = (suggestions ?? []).map((suggestion) => suggestion.text).filter(hasDisplayString);
  if (!hasDisplayString(preText) && hints.length === 0) return null;

  return (
    // One accessible node with one label: `search.md:200` requires the hints not to be separately
    // focusable and not to interrupt TalkBack repeatedly.
    <View accessible accessibilityLabel={accessibilityLabel([preText, ...hints])} style={styles.hintGroup}>
      {hasDisplayString(preText) && <Text style={styles.hintPreText}>{preText}</Text>}
      <View style={styles.hintRow}>
        {hints.map((hint, index) => (
          <View key={`${hint}:${index}`} style={styles.hint}>
            <Text numberOfLines={1} style={styles.hintText}>
              {hint}
            </Text>
          </View>
        ))}
      </View>
    </View>
  );
}

// --- SearchQueryList ------------------------------------------------------------------------------

type QueryFlow = 'scroll' | 'wrap';

/**
 * `WidgetType` (`messages.proto:8902`) selects the flow, and nothing else does. The captured value is
 * `5` = `WIDGET_TYPE_SCROLLABLE_RECENT_SEARCHES` — the one arm whose name states a layout.
 *
 * The other declared arms (`RECENT`, `TRENDING`, `PREDICTED`, `FREQUENT`, `GRADIENT_SEARCHES`,
 * `_V2`) name what the queries *are*, not how they sit, so they deliberately share one presentation:
 * branching a look on "trending vs frequent" would be branching on content identity, which `00-FORMAT.md`
 * §6 forbids, and a "gradient" arm would be inventing a gradient no capture shows.
 */
export const SEARCH_QUERY_FLOWS: Record<string, QueryFlow> = {
  WIDGET_TYPE_SCROLLABLE_RECENT_SEARCHES: 'scroll',
  5: 'scroll',
};

/** `WIDGET_TYPE_INVALID`, an unset field and an unrecognised ordinal all wrap in place. */
export const FALLBACK_QUERY_FLOW: QueryFlow = 'wrap';

export function resolveQueryFlow(widgetType: SearchQueryListValue['widget_type']): QueryFlow {
  return resolveTileVariant(String(widgetType ?? ''), SEARCH_QUERY_FLOWS, FALLBACK_QUERY_FLOW);
}

type TextAlignment = 'left' | 'right' | 'center';

/** `Alignment` (`messages.proto:1270`). Every arm names its own alignment; none is inferred. */
export const SERVER_ALIGNMENTS: Record<string, TextAlignment> = {
  ALIGNMENT_LEFT: 'left',
  1: 'left',
  ALIGNMENT_RIGHT: 'right',
  2: 'right',
  ALIGNMENT_CENTER: 'center',
  3: 'center',
};

/** `ALIGNMENT_INVALID`, unset and unrecognised read start-aligned. */
export const FALLBACK_ALIGNMENT: TextAlignment = 'left';

export function resolveServerAlignment(alignment: SearchQueryListValue['alignment']): TextAlignment {
  return resolveTileVariant(String(alignment ?? ''), SERVER_ALIGNMENTS, FALLBACK_ALIGNMENT);
}

function QueryChip({
  item,
  onStateCtaPress,
}: {
  item: SearchItemValue;
  onStateCtaPress: CardRendererProps['onStateCtaPress'];
}) {
  const { cta, query } = item;
  const onPress = cta && onStateCtaPress ? () => onStateCtaPress(cta) : undefined;
  const Artwork = resolveIllustration(item.icon);

  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={query}
      accessibilityState={{ disabled: onPress === undefined }}
      disabled={onPress === undefined}
      onPress={onPress}
      style={styles.chip}
    >
      {Artwork && (
        <View accessible={false} style={styles.chipArtwork}>
          <Artwork />
        </View>
      )}
      {/* [needs-state] `SearchItem.type` (field 2) is a free string with no observed value, and
          `promoted` (field 3) has none either. `search-suggest.md:318` forbids inferring promotion,
          so neither gets a variant map of guesses and neither is rendered. */}
      {hasDisplayString(query) && (
        <Text numberOfLines={1} style={styles.chipTitle}>
          {query}
        </Text>
      )}
    </Pressable>
  );
}

/**
 * The presearch recent-query container — capture `0023` @1178 sends `id`, `title`, `widget_type` `5`,
 * `min_items_to_display` `1`, `max_items_to_display` `10`, `analytics`, and **no `search_items` at
 * all**. The server declares the container and the client's persisted history fills it
 * (`search.md:326-329`); it may never invent one.
 */
export function SearchQueryListRenderer({ card, onStateCtaPress }: CardRendererProps) {
  if (!isSearchQueryList(card)) return null;
  const value = card.value;

  const items = value.search_items ?? [];
  // `max_items_to_display` caps what the server itself sent, which discards nothing it did not.
  // [needs-state] `min_items_to_display` is deliberately not branched on: the only two readings are
  // "hide the container below the minimum" and "pad to the minimum", the second fabricates rows, and
  // `search.md:810-816` both defers the post-Clear composition and says "do not assume the title row
  // disappears" — so a `min` branch would be a guess that contradicts the spec half the time.
  const capped =
    typeof value.max_items_to_display === 'number' && value.max_items_to_display >= 0
      ? items.slice(0, value.max_items_to_display)
      : items;

  const spans = splitHighlightSpans(value.title, {
    pre: value.highlight_pre_string,
    post: value.highlight_post_string,
  });
  const subtitleSpans = splitHighlightSpans(value.subtitle, {
    pre: value.highlight_pre_string,
    post: value.highlight_post_string,
  });
  if (spans.length === 0 && subtitleSpans.length === 0 && capped.length === 0) return null;

  const textAlign = resolveServerAlignment(value.alignment);
  const LeadingArt = resolveIllustration(value.leading_icon);
  const chips = capped.map((item, index) => (
    <QueryChip key={`${item.query ?? 'query'}:${index}`} item={item} onStateCtaPress={onStateCtaPress} />
  ));

  // [needs-state] `background_image` (field 12) is not consumed. Like `RefinementChip`'s artwork it
  // would resolve to nothing under `resolveIllustration`, and reserving a background layer for art
  // that never arrives is worse than leaving the block flat.
  return (
    <View style={styles.queryList}>
      <View style={styles.queryHeader}>
        {LeadingArt && (
          <View accessible={false} style={styles.chipArtwork}>
            <LeadingArt />
          </View>
        )}
        <View style={styles.chipText}>
          <MarkedText
            spans={spans}
            style={[styles.queryTitle, { textAlign }]}
            highlightColor={tokens.color.inkMax}
            specialColor={tokens.color.accentInk}
          />
          <MarkedText
            spans={subtitleSpans}
            style={[styles.chipSubtitle, { textAlign }]}
            highlightColor={tokens.color.ink}
            specialColor={tokens.color.accentInk}
          />
        </View>
      </View>
      {chips.length > 0 &&
        (resolveQueryFlow(value.widget_type) === 'scroll' ? (
          <RefinementRail
            axis="horizontal"
            data={capped}
            keyExtractor={(item, index) => `${item.query ?? 'query'}:${index}`}
            renderEntry={(item) => <QueryChip item={item} onStateCtaPress={onStateCtaPress} />}
          />
        ) : (
          <View style={styles.queryWrap}>{chips}</View>
        ))}
    </View>
  );
}

// --- GlobalAutoSuggestion -------------------------------------------------------------------------

type BadgePlacement = 'inline' | 'overlay';

/**
 * `GlobalAutoSuggestion.Badge.BadgeType` (`messages.proto:3975`) selects where a badge sits, and it
 * is the only thing that does — no badge is placed by reading its `text`.
 */
export const SUGGESTION_BADGE_PLACEMENTS: Record<string, BadgePlacement> = {
  BADGE_TYPE_AD: 'inline',
  1: 'inline',
  BADGE_TYPE_OVERLAY: 'overlay',
  2: 'overlay',
};

/** `BADGE_TYPE_INVALID`, unset and unrecognised sit inline, beside the copy they qualify. */
export const FALLBACK_BADGE_PLACEMENT: BadgePlacement = 'inline';

export function resolveBadgePlacement(type: SuggestionBadgeValue['type']): BadgePlacement {
  return resolveTileVariant(String(type ?? ''), SUGGESTION_BADGE_PLACEMENTS, FALLBACK_BADGE_PLACEMENT);
}

function SuggestionBadge({ badge }: { badge: SuggestionBadgeValue }) {
  if (!hasDisplayString(badge.text)) return null;

  return (
    <View
      style={[
        styles.badge,
        { backgroundColor: resolveServerColorRole(badge.background_color, tokens.color.grouped) },
      ]}
    >
      <Text
        numberOfLines={1}
        style={[styles.badgeText, { color: resolveServerColorRole(badge.text_color, tokens.color.inkMuted) }]}
      >
        {badge.text}
      </Text>
    </View>
  );
}

/** Nesting stops indenting here; the wire tree may be deeper, and the copy still has to fit. */
const MAX_SUGGESTION_INDENT = 2;

function SuggestionRow({
  value,
  depth,
  onStateCtaPress,
}: {
  value: GlobalAutoSuggestionValue;
  depth: number;
  onStateCtaPress: CardRendererProps['onStateCtaPress'];
}) {
  const spans = splitHighlightSpans(value.highlighted_text ?? value.text, {
    pre: value.highlight_pre_string,
    post: value.highlight_post_string,
    specialPre: value.special_highlight_pre_string,
    specialPost: value.special_highlight_post_string,
  });

  const disabled = value.is_disabled === true;
  const { cta } = value;
  const onPress = cta && onStateCtaPress && !disabled ? () => onStateCtaPress(cta) : undefined;
  const Artwork = resolveIllustration(value.cloudinary_id) ?? resolveIllustration(value.leading_image_id);
  const badges = value.badges ?? [];
  // An overlay badge needs something to overlay. With no resolvable artwork it falls back inline
  // rather than vanishing — the placement is the server's, but dropping its copy would not be.
  const overlayBadges = Artwork ? badges.filter((badge) => resolveBadgePlacement(badge.type) === 'overlay') : [];
  const inlineBadges = badges.filter((badge) => !overlayBadges.includes(badge));
  const communication = value.orderxability_communication?.text;

  return (
    <View style={{ paddingLeft: Math.min(depth, MAX_SUGGESTION_INDENT) * tokens.space.feedEdge }}>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={accessibilityLabel([
          value.text,
          value.sub_category,
          value.category,
          value.price,
          value.discount,
          communication,
        ])}
        accessibilityState={{ disabled: onPress === undefined }}
        disabled={onPress === undefined}
        onPress={onPress}
        style={[
          styles.suggestion,
          {
            // Capture `0151` sends `background_color` as a literal hex on every row. A literal is
            // not a role, so it lands on the fallback and never becomes styling — which is why the
            // captured values are cited by field here and not copied into this file.
            // `corner_radius` is dp geometry, not colour, and is honoured as sent.
            backgroundColor: resolveServerColorRole(value.background_color, tokens.color.surface),
            borderRadius: value.corner_radius ?? tokens.radius.card,
            opacity: disabled ? tokens.opacity.disabled : undefined,
          },
        ]}
      >
        {Artwork && (
          <View accessible={false} style={styles.chipArtwork}>
            <Artwork />
            {overlayBadges.map((badge, index) => (
              <SuggestionBadge key={`overlay:${index}`} badge={badge} />
            ))}
          </View>
        )}
        <View style={styles.chipText}>
          <View style={styles.suggestionTitleRow}>
            <MarkedText
              spans={spans}
              numberOfLines={1}
              style={styles.suggestionTitle}
              highlightColor={tokens.color.inkMax}
              specialColor={resolveServerColorRole(value.special_highlight_color, tokens.color.accentInk)}
            />
            {inlineBadges.map((badge, index) => (
              <SuggestionBadge key={`inline:${index}`} badge={badge} />
            ))}
          </View>
          {hasDisplayString(value.sub_category) && (
            <Text
              numberOfLines={1}
              style={[
                styles.chipSubtitle,
                {
                  color: resolveServerColorRole(value.sub_category_color, tokens.color.ink2),
                  fontFamily: resolveServerFontRole(value.sub_category_font),
                },
              ]}
            >
              {value.sub_category}
            </Text>
          )}
          {/* SYS-20: `price` and `discount` (fields 7/8) are server-authored display strings,
              rendered verbatim and never parsed, compared or recomputed. Absent means no row at all
              — `search-suggest.md:366` refuses an empty reserved price slot. */}
          {hasDisplayString(value.price) && <Text style={styles.suggestionPrice}>{value.price}</Text>}
          {hasDisplayString(value.discount) && (
            <Text style={styles.suggestionDiscount}>{value.discount}</Text>
          )}
          {/* Decoded state, not a local heuristic: the copy is the server's whenever it sends it. */}
          {hasDisplayString(communication) && (
            <Text style={styles.suggestionCommunication}>{communication}</Text>
          )}
        </View>
        {hasDisplayString(value.category) && (
          <Text
            numberOfLines={1}
            style={[
              styles.suggestionCategory,
              {
                color: resolveServerColorRole(value.category_color, tokens.color.inkMuted),
                fontFamily: resolveServerFontRole(value.category_font),
              },
            ]}
          >
            {value.category}
          </Text>
        )}
      </Pressable>
      {(value.nested_suggestions ?? []).map((nested, index) => (
        <SuggestionRow
          key={`${nested.text ?? 'nested'}:${index}`}
          value={nested}
          depth={depth + 1}
          onStateCtaPress={onStateCtaPress}
        />
      ))}
    </View>
  );
}

/**
 * One typed-search suggestion and its children — capture `0151` sends six, the first with four
 * `nested_suggestions`. Response and nested order are preserved exactly (`search-suggest.md:310`);
 * nothing is sorted, ranked or re-grouped on device, and a row is never promoted by its position.
 *
 * [needs-state] `variant_type` (field 33) gets **no** variant map. Its one observed value is a free
 * string rather than a declared enum, and one sample does not define a codomain — the same call
 * `SearchBar.render_type` got. Indentation comes from the tree instead:
 * a row is indented because it *is* a `nested_suggestions` child. `suggestion_type` (field 1) is a
 * declared enum but its arms name verticals and entity kinds, not layouts, so branching presentation
 * on it would be branching on product identity.
 */
export function GlobalAutoSuggestionRenderer({ card, onStateCtaPress }: CardRendererProps) {
  if (!isGlobalAutoSuggestion(card)) return null;
  return <SuggestionRow value={card.value} depth={0} onStateCtaPress={onStateCtaPress} />;
}

export const SEARCH_CARD_RENDERERS = {
  [SEARCH_BAR_TYPE_URL]: SearchBarRenderer,
  [NAVIGATION_TYPE_URL]: NavigationRenderer,
  [SEARCH_BAR_SUGGESTIONS_TYPE_URL]: SearchBarSuggestionsRenderer,
  [SEARCH_QUERY_LIST_TYPE_URL]: SearchQueryListRenderer,
  [GLOBAL_AUTO_SUGGESTION_TYPE_URL]: GlobalAutoSuggestionRenderer,
} satisfies Record<string, CardRenderer>;

const styles = {
  navigation: {
    gap: tokens.space.stateGap,
    paddingVertical: tokens.space.stateGap,
  },
  railContent: {
    paddingHorizontal: tokens.space.feedEdge,
  },
  railSeparator: {
    height: tokens.space.stateGap,
    width: tokens.space.gridColumnGap,
  },
  chip: {
    alignItems: 'center',
    borderColor: tokens.color.border,
    borderRadius: tokens.radius.chip,
    borderWidth: tokens.size.hairline,
    flexDirection: 'row',
    gap: tokens.space.stateGap,
    minHeight: tokens.size.control,
    paddingHorizontal: tokens.space.stateGap,
  },
  chipSelected: {
    backgroundColor: tokens.color.tileSelected,
    borderColor: tokens.color.accentInk,
  },
  chipArtwork: {
    alignItems: 'center',
    justifyContent: 'center',
  },
  chipText: {
    flexShrink: 1,
  },
  chipTitle: {
    color: tokens.color.ink2,
    fontSize: tokens.type.body3.size,
    lineHeight: tokens.type.body3.lh,
    letterSpacing: tokens.type.body3.ls,
  },
  chipTitleSelected: {
    color: tokens.color.ink,
  },
  chipSubtitle: {
    color: tokens.color.inkMuted,
    fontSize: tokens.type.caption.size,
    lineHeight: tokens.type.caption.lh,
    letterSpacing: tokens.type.caption.ls,
  },
  searchBar: {
    paddingHorizontal: tokens.space.feedEdge,
    paddingVertical: tokens.space.stateGap,
  },
  searchMasthead: {
    backgroundColor: tokens.color.surface,
    minHeight: tokens.size.categoriesToolbarContent,
    paddingTop: tokens.space.categoriesToolbarTop,
    paddingBottom: tokens.space.categoriesToolbarBottom,
    paddingHorizontal: tokens.space.feedEdge,
    flexDirection: 'row',
    alignItems: 'center',
  },
  searchMastheadTitle: {
    flex: 1,
    color: tokens.color.ink,
    fontFamily: semanticFonts.bold,
    fontSize: tokens.type.headline.size,
    lineHeight: tokens.type.headline.lh,
    letterSpacing: tokens.type.headline.ls,
    includeFontPadding: false,
  },
  searchMastheadAction: {
    alignItems: 'center',
    justifyContent: 'center',
    borderRadius: tokens.radius.pill,
    overflow: 'hidden',
  },
  searchBarField: {
    backgroundColor: tokens.color.grouped,
    borderColor: tokens.color.hairline,
    borderRadius: tokens.radius.btn,
    borderWidth: tokens.size.hairline,
    justifyContent: 'center',
    paddingHorizontal: tokens.space.feedEdge,
  },
  searchBarPlaceholder: {
    color: tokens.color.inkFaint,
    fontSize: tokens.type.body2.size,
    lineHeight: tokens.type.body2.lh,
    letterSpacing: tokens.type.body2.ls,
  },
  hintGroup: {
    gap: tokens.space.stateGap,
    paddingHorizontal: tokens.space.feedEdge,
    paddingVertical: tokens.space.stateGap,
  },
  hintPreText: {
    color: tokens.color.inkFaint,
    fontSize: tokens.type.body2.size,
    lineHeight: tokens.type.body2.lh,
    letterSpacing: tokens.type.body2.ls,
  },
  hintRow: {
    flexDirection: 'row',
    flexWrap: 'wrap',
    gap: tokens.space.stateGap,
  },
  hint: {
    backgroundColor: tokens.color.grouped,
    borderRadius: tokens.radius.chip,
    paddingHorizontal: tokens.space.stateGap,
    paddingVertical: tokens.space.paymentSubGap,
  },
  hintText: {
    color: tokens.color.inkMuted,
    fontSize: tokens.type.body3.size,
    lineHeight: tokens.type.body3.lh,
    letterSpacing: tokens.type.body3.ls,
  },
  queryList: {
    gap: tokens.space.stateGap,
    paddingVertical: tokens.space.stateGap,
  },
  queryHeader: {
    alignItems: 'center',
    flexDirection: 'row',
    gap: tokens.space.stateGap,
    paddingHorizontal: tokens.space.feedEdge,
  },
  queryTitle: {
    color: tokens.color.ink,
    fontSize: tokens.type.body1.size,
    lineHeight: tokens.type.body1.lh,
    letterSpacing: tokens.type.body1.ls,
  },
  queryWrap: {
    flexDirection: 'row',
    flexWrap: 'wrap',
    gap: tokens.space.stateGap,
    paddingHorizontal: tokens.space.feedEdge,
  },
  badge: {
    backgroundColor: tokens.color.grouped,
    borderRadius: tokens.radius.thumbFrame,
    paddingHorizontal: tokens.space.paymentSubGap,
  },
  badgeText: {
    color: tokens.color.inkMuted,
    fontSize: tokens.type.caption.size,
    lineHeight: tokens.type.caption.lh,
    letterSpacing: tokens.type.caption.ls,
  },
  suggestion: {
    alignItems: 'center',
    flexDirection: 'row',
    gap: tokens.space.stateGap,
    minHeight: tokens.size.control,
    paddingHorizontal: tokens.space.feedEdge,
  },
  suggestionTitleRow: {
    alignItems: 'center',
    flexDirection: 'row',
    gap: tokens.space.stateGap,
  },
  suggestionTitle: {
    color: tokens.color.ink2,
    fontSize: tokens.type.body2.size,
    lineHeight: tokens.type.body2.lh,
    letterSpacing: tokens.type.body2.ls,
  },
  suggestionPrice: {
    color: tokens.color.ink,
    fontSize: tokens.type.body3.size,
    lineHeight: tokens.type.body3.lh,
    letterSpacing: tokens.type.body3.ls,
  },
  suggestionDiscount: {
    color: tokens.color.savings,
    fontSize: tokens.type.caption.size,
    lineHeight: tokens.type.caption.lh,
    letterSpacing: tokens.type.caption.ls,
  },
  suggestionCommunication: {
    color: tokens.color.alert,
    fontSize: tokens.type.caption.size,
    lineHeight: tokens.type.caption.lh,
    letterSpacing: tokens.type.caption.ls,
  },
  suggestionCategory: {
    color: tokens.color.inkMuted,
    fontSize: tokens.type.caption.size,
    lineHeight: tokens.type.caption.lh,
    letterSpacing: tokens.type.caption.ls,
  },
} as const;
