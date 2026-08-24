import type { ReactNode } from 'react';
import {
  FlatList,
  Text,
  View,
  type ListRenderItemInfo,
  type TextStyle,
} from 'react-native';
import {
  TYPE_URLS,
  isBackgroundLayoutWidget,
  isInlineFilterCard,
  isInlineViewFilterSortWidget,
  isLabel,
  type FacetInfoValue,
  type FilterFacetValue,
  type InlineFilterCardValue,
  type InlineViewFilterSortWidgetValue,
  type RecoveredEnumValue,
  type SortConfigValue,
} from '../../../api/donor-envelope';
import { FilterIconPill, FilterPill } from '../../plp/FilterPills';
import { SectionHeader } from '../../ui/SectionHeader';
import {
  resolveServerColorRole,
  resolveServerFontRole,
  tokens,
} from '../../../theme/tokens';
import type { CardRenderer, CardRendererProps } from '../registry';

export const LABEL_TYPE_URL = TYPE_URLS.label;
export const BACKGROUND_LAYOUT_WIDGET_TYPE_URL = TYPE_URLS.backgroundLayoutWidget;
export const INLINE_VIEW_FILTER_SORT_WIDGET_TYPE_URL =
  TYPE_URLS.inlineViewFilterSortWidget;
export const INLINE_FILTER_CARD_TYPE_URL = TYPE_URLS.inlineFilterCard;

export type ServerFilterActionKind = 'more-filter' | 'sort' | 'facet';

export interface ServerFilterAction {
  kind: ServerFilterActionKind;
  /** Opaque identity from widget_id, SortConfig.key, or Facet.id. */
  id?: string;
  /** Full opaque facet tuple; the client never parses or substitutes these values. */
  facetId?: string;
  optionId?: string;
  operator?: string;
  selection?: RecoveredEnumValue;
  selected: boolean;
  opensSheet: boolean;
  sourceTypeUrl:
    | typeof TYPE_URLS.inlineViewFilterSortWidget
    | typeof TYPE_URLS.inlineFilterCard;
}

export interface ServerFilterPillItem extends ServerFilterAction {
  label: string;
  iconOnly?: boolean;
}

export interface LayoutRendererProps extends CardRendererProps {
  onFilterAction?: (action: ServerFilterAction) => void;
  /** Background grouping is owned by the page adapter because the proto links by widget_ids. */
  children?: ReactNode;
  backgroundWidgetId?: string;
}

function facetSelected(facet: FilterFacetValue): boolean {
  return facet.facet_info.some(({ selected }) => selected === true);
}

function sortEntryItem(
  sorts: SortConfigValue[],
  sourceTypeUrl: ServerFilterPillItem['sourceTypeUrl']
): ServerFilterPillItem | null {
  if (sorts.length === 0) return null;
  const selectedSort =
    sorts.find(({ selected }) => selected === true) ??
    sorts.find(({ default_selection }) => default_selection === true);
  const openLabel = sorts.find(({ open_sort_label }) => open_sort_label)?.open_sort_label;
  return {
    kind: 'sort',
    id: selectedSort?.key,
    label: openLabel || selectedSort?.title || sorts[0]!.title,
    selected:
      selectedSort?.selected === true && selectedSort.default_selection !== true,
    opensSheet: true,
    sourceTypeUrl,
  };
}

function topLevelFacetItem(
  facet: FilterFacetValue,
  sourceTypeUrl: ServerFilterPillItem['sourceTypeUrl']
): ServerFilterPillItem {
  return {
    kind: 'facet',
    id: facet.id,
    facetId: facet.id,
    selection: facet.selection,
    label: facet.label,
    selected: facetSelected(facet),
    opensSheet:
      facet.open_filter === true ||
      facet.all_filters === true ||
      facet.facet_info.length > 0,
    sourceTypeUrl,
  };
}

function nestedFacetItem(
  parent: FilterFacetValue,
  option: FacetInfoValue,
  sourceTypeUrl: ServerFilterPillItem['sourceTypeUrl']
): ServerFilterPillItem {
  return {
    kind: 'facet',
    id: option.id,
    facetId: parent.id,
    optionId: option.id,
    operator: option.operator_,
    selection: parent.selection,
    label: option.label,
    selected: option.selected === true,
    // A nested FacetInfo is a concrete server option; applying it is delegated to the host.
    opensSheet: false,
    sourceTypeUrl,
  };
}

function rankedFacetItems(
  facets: FilterFacetValue[],
  sourceTypeUrl: ServerFilterPillItem['sourceTypeUrl']
): ServerFilterPillItem[] {
  const ranked: {
    item: ServerFilterPillItem;
    ranking: number | undefined;
    sourceIndex: number;
  }[] = [];
  let sourceIndex = 0;

  for (const facet of facets) {
    if (facet.hidden === true) continue;
    ranked.push({
      item: topLevelFacetItem(facet, sourceTypeUrl),
      ranking: facet.ranking,
      sourceIndex: sourceIndex++,
    });
    for (const info of facet.facet_info) {
      const promotedByServerRanking =
        info.ranking !== undefined &&
        facet.ranking !== undefined &&
        info.ranking < facet.ranking;
      if (info.quick_selectable !== true && !promotedByServerRanking) continue;
      ranked.push({
        item: nestedFacetItem(facet, info, sourceTypeUrl),
        ranking: info.ranking,
        sourceIndex: sourceIndex++,
      });
    }
  }

  // `ranking` is server-authored presentation order. Repeated-field order is the stable fallback.
  ranked.sort(
    (left, right) =>
      (left.ranking ?? Number.MAX_SAFE_INTEGER) -
        (right.ranking ?? Number.MAX_SAFE_INTEGER) ||
      left.sourceIndex - right.sourceIndex
  );
  return ranked.map(({ item }) => item);
}

/** Uses the live schema's single entry points plus globally ranked server facet identities. */
export function inlineViewFilterPillItems(
  value: InlineViewFilterSortWidgetValue
): ServerFilterPillItem[] {
  const items: ServerFilterPillItem[] = [];
  const filterEntryLabel = value.more_filter?.label || value.quick_facet_config?.title;
  if (filterEntryLabel) {
    items.push({
      kind: 'more-filter',
      id: value.widget_id,
      label: filterEntryLabel,
      selected: false,
      opensSheet: true,
      iconOnly: true,
      sourceTypeUrl: TYPE_URLS.inlineViewFilterSortWidget,
    });
  }
  const sortEntry = sortEntryItem(
    value.sort_configs,
    TYPE_URLS.inlineViewFilterSortWidget
  );
  if (sortEntry) items.push(sortEntry);
  items.push(
    ...rankedFacetItems(
      value.facet_list,
      TYPE_URLS.inlineViewFilterSortWidget
    )
  );
  return items;
}

/** InlineFilterCard has the same server identity model but no standalone more_filter field. */
export function inlineFilterCardPillItems(
  value: InlineFilterCardValue
): ServerFilterPillItem[] {
  const sortEntry = sortEntryItem(value.sort_configs, TYPE_URLS.inlineFilterCard);
  return [
    ...(sortEntry ? [sortEntry] : []),
    ...rankedFacetItems(value.facet_list, TYPE_URLS.inlineFilterCard),
  ];
}

export function ServerFilterPillRow({
  items,
  onFilterAction,
}: {
  items: ServerFilterPillItem[];
  onFilterAction?: (action: ServerFilterAction) => void;
}) {
  if (items.length === 0) return null;

  const renderItem = ({ item }: ListRenderItemInfo<ServerFilterPillItem>) => {
    const reportAction = () => {
      // [needs-state] The captured traffic never opened the filter/sort sheet. The host receives
      // only the opaque server identity until the sheet contents and applied request are captured.
      onFilterAction?.({
        kind: item.kind,
        id: item.id,
        facetId: item.facetId,
        optionId: item.optionId,
        operator: item.operator,
        selection: item.selection,
        selected: item.selected,
        opensSheet: item.opensSheet,
        sourceTypeUrl: item.sourceTypeUrl,
      });
    };

    if (item.iconOnly) {
      return (
        <FilterIconPill
          accessibilityLabel={item.label}
          disabled={!onFilterAction}
          onPress={reportAction}
        />
      );
    }

    return (
      <FilterPill
        label={item.label}
        accessibilityLabel={item.label}
        active={item.selected}
        disabled={!onFilterAction}
        chevron={item.opensSheet}
        onPress={reportAction}
      />
    );
  };

  return (
    <FlatList
      horizontal
      data={items}
      renderItem={renderItem}
      keyExtractor={(item, index) => `${item.kind}:${item.id}:${index}`}
      showsHorizontalScrollIndicator={false}
      contentContainerStyle={{
        paddingHorizontal: tokens.space.feedEdge,
        paddingVertical: tokens.space.stateGap,
        gap: tokens.space.stateGap,
      }}
    />
  );
}

type LabelTypeRole =
  | 'headline'
  | 'title'
  | 'subheading'
  | 'body1'
  | 'body2'
  | 'body3'
  | 'caption';

function numericLabelTypeRole(fontName: number): LabelTypeRole {
  if (fontName === 12 || fontName === 34) return 'headline';
  if (fontName === 13 || fontName === 36) return 'title';
  if ([14, 15, 16, 37].includes(fontName)) return 'subheading';
  if ([10, 17, 18, 19, 35, 38, 39].includes(fontName)) return 'body1';
  if ([20, 21, 22].includes(fontName)) return 'body1';
  if ([23, 24, 25].includes(fontName)) return 'body2';
  if ([11, 26, 27, 29, 30, 31, 32, 49].includes(fontName)) return 'body3';
  if ([28, 33, 48].includes(fontName)) return 'caption';
  return 'body2';
}

function fontNameTypeRole(fontName: RecoveredEnumValue | undefined): LabelTypeRole {
  if (typeof fontName === 'number') return numericLabelTypeRole(fontName);
  const role = fontName?.toUpperCase() ?? '';
  if (role.includes('HEADER_H1')) return 'headline';
  if (role.includes('HEADER_H2')) return 'title';
  if (role.includes('HEADER_H3')) return 'subheading';
  if (role.includes('HEADER') || role.includes('SUB_HEADER')) return 'body1';
  if (
    role.includes('CAPTION') ||
    role.includes('TAG') ||
    role.includes('ALL_CAPS')
  ) {
    return 'caption';
  }
  if (role.includes('BODY_B1')) return 'body1';
  if (role.includes('BODY_B2')) return 'body2';
  if (role.includes('BUTTON') || role.includes('BODY_B3')) return 'body3';
  return 'body2';
}

const LABEL_TYPE_ROLES: LabelTypeRole[] = [
  'headline',
  'title',
  'subheading',
  'body1',
  'body2',
  'body3',
  'caption',
];

function labelTypeRole(
  fontName: RecoveredEnumValue | undefined,
  fontSize: number | undefined
): LabelTypeRole {
  const namedRole = fontNameTypeRole(fontName);
  if (!fontSize || fontSize <= 0) return namedRole;

  return LABEL_TYPE_ROLES.reduce((closest, candidate) => {
    const closestDistance = Math.abs(tokens.type[closest].size - fontSize);
    const candidateDistance = Math.abs(tokens.type[candidate].size - fontSize);
    return candidateDistance < closestDistance ? candidate : closest;
  }, namedRole);
}

function labelAlignment(alignment: RecoveredEnumValue | undefined): TextStyle['textAlign'] {
  if (alignment === 2 || alignment === 'ALIGNMENT_RIGHT') return 'right';
  if (alignment === 3 || alignment === 'ALIGNMENT_CENTER') return 'center';
  return 'left';
}

function labelTextStyle(
  fontName: RecoveredEnumValue | undefined,
  alignment: RecoveredEnumValue | undefined,
  textColor: string | undefined,
  fontSize: number | undefined,
  lineSpacing: number | undefined
): TextStyle {
  const role = labelTypeRole(fontName, fontSize);
  const typeToken = tokens.type[role];
  const lineHeight =
    lineSpacing && lineSpacing > 0
      ? tokens.type[
          LABEL_TYPE_ROLES.reduce((closest, candidate) => {
            const target = typeToken.size + lineSpacing;
            const closestDistance = Math.abs(tokens.type[closest].lh - target);
            const candidateDistance = Math.abs(tokens.type[candidate].lh - target);
            return candidateDistance < closestDistance ? candidate : closest;
          }, role)
        ].lh
      : typeToken.lh;
  return {
    color: resolveServerColorRole(textColor, tokens.color.ink),
    fontFamily: resolveServerFontRole(fontName),
    fontSize: typeToken.size,
    lineHeight,
    letterSpacing: typeToken.ls,
    textAlign: labelAlignment(alignment),
  };
}

export function LabelRenderer({ card }: LayoutRendererProps) {
  if (!isLabel(card)) return null;
  const {
    text,
    text_color,
    font_size,
    font_name,
    alignment,
    line_spacing,
    max_lines,
    container_background_color,
    background_color,
    border_color,
    border_width,
    border_radius,
    show_divider,
    highlight_pre_string,
    highlight_post_string,
    highlighted_font_name,
    highlighted_text_underlined,
    highlighted_color,
  } = card.value;

  const typeRole = labelTypeRole(font_name, font_size);
  const isHeading =
    typeRole === 'headline' || typeRole === 'title' || typeRole === 'subheading';
  const hasHighlightedFrame =
    highlight_pre_string !== undefined || highlight_post_string !== undefined;

  return (
    <View
      style={{
        backgroundColor: resolveServerColorRole(
          container_background_color || background_color,
          tokens.color.surface
        ),
        borderColor: resolveServerColorRole(border_color, tokens.color.border),
        borderWidth: border_width ? tokens.size.hairline : 0,
        borderRadius: border_radius ? tokens.radius.tile : 0,
        paddingHorizontal: tokens.space.feedEdge,
        paddingVertical: tokens.space.stateGap,
      }}
    >
      {/* Server copy is deliberately not trimmed, split, highlighted, or otherwise rewritten. */}
      <Text
        accessibilityRole={isHeading ? 'header' : 'text'}
        numberOfLines={max_lines && max_lines > 0 ? max_lines : undefined}
        style={labelTextStyle(
          font_name,
          alignment,
          text_color,
          font_size,
          line_spacing
        )}
      >
        {hasHighlightedFrame ? (
          <>
            {highlight_pre_string}
            <Text
              style={[
                labelTextStyle(
                  highlighted_font_name ?? font_name,
                  alignment,
                  highlighted_color ?? text_color,
                  font_size,
                  line_spacing
                ),
                highlighted_text_underlined
                  ? { textDecorationLine: 'underline' }
                  : undefined,
              ]}
            >
              {text}
            </Text>
            {highlight_post_string}
          </>
        ) : (
          text
        )}
      </Text>
      {show_divider && (
        <View
          style={{
            height: tokens.size.hairline,
            marginTop: tokens.space.stateGap,
            backgroundColor: tokens.color.divider,
          }}
        />
      )}
      {/* [needs-state] Label.cta routing is deferred until its action envelope is captured. */}
    </View>
  );
}

export function BackgroundLayoutWidgetRenderer({
  card,
  children,
  backgroundWidgetId,
}: LayoutRendererProps) {
  if (!isBackgroundLayoutWidget(card)) return null;

  const backgroundItem = backgroundWidgetId
    ? card.value.items.find(({ widget_ids }) =>
        widget_ids.includes(backgroundWidgetId)
      )
    : card.value.items.length === 1
      ? card.value.items[0]
      : undefined;
  const background = backgroundItem?.background;
  const backgroundRole =
    background?.color ||
    background?.background_color ||
    card.value.layout.background_color;

  return (
    <View
      style={{
        backgroundColor: resolveServerColorRole(backgroundRole, tokens.color.surface),
        borderBottomLeftRadius: backgroundItem?.show_bottom_rounded_corners
          ? tokens.radius.card
          : 0,
        borderBottomRightRadius: backgroundItem?.show_bottom_rounded_corners
          ? tokens.radius.card
          : 0,
        overflow: backgroundItem?.show_bottom_rounded_corners ? 'hidden' : 'visible',
      }}
    >
      {children}
      {/* [needs-state] BackgroundLayoutWidget has no nested Any. The page adapter must pass the
          grouped child's opaque widget id; image/Lottie/Rive/gradient backgrounds also need a
          verified de-branded asset role before they can render here. */}
    </View>
  );
}

export function InlineViewFilterSortWidgetRenderer({
  card,
  onFilterAction,
}: LayoutRendererProps) {
  if (!isInlineViewFilterSortWidget(card)) return null;
  return (
    <ServerFilterPillRow
      items={inlineViewFilterPillItems(card.value)}
      onFilterAction={onFilterAction}
    />
  );
}

export function InlineFilterCardRenderer({
  card,
  onFilterAction,
}: LayoutRendererProps) {
  if (!isInlineFilterCard(card)) return null;
  const headerVisible =
    card.value.header_?.visibility !== false && card.value.header_?.hide_header !== true;
  const title = headerVisible ? card.value.header_?.title : undefined;

  return (
    <View>
      {title ? <SectionHeader title={title} /> : null}
      <ServerFilterPillRow
        items={inlineFilterCardPillItems(card.value)}
        onFilterAction={onFilterAction}
      />
    </View>
  );
}

export const LAYOUT_CARD_RENDERERS = {
  [LABEL_TYPE_URL]: LabelRenderer,
  [BACKGROUND_LAYOUT_WIDGET_TYPE_URL]: BackgroundLayoutWidgetRenderer,
  [INLINE_VIEW_FILTER_SORT_WIDGET_TYPE_URL]: InlineViewFilterSortWidgetRenderer,
  [INLINE_FILTER_CARD_TYPE_URL]: InlineFilterCardRenderer,
} satisfies Record<string, CardRenderer>;
