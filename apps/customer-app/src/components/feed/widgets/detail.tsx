import { useState } from 'react';
import * as ReactNative from 'react-native';
import {
  TYPE_URLS,
  isInfoCard,
  isMarkerCard,
  isTabularCard,
  type InfoCardValue,
  type LineItemValue,
  type MarkerValue,
  type TabularCardValue,
} from '../../../api/donor-envelope';
import { resolveServerFontRole, tokens } from '../../../theme/tokens';
import { resolveIllustration } from '../../illustrations';
import { resolveItemSize } from '../dimension';
import type { CardRenderer, CardRendererProps } from '../registry';

const { Text, View, useWindowDimensions } = ReactNative;
const Pressable = ReactNative.Pressable ?? ReactNative.View;

export const INFO_CARD_TYPE_URL = TYPE_URLS.infoCard;
export const MARKER_CARD_TYPE_URL = TYPE_URLS.markerCard;
export const TABULAR_CARD_TYPE_URL = TYPE_URLS.tabularCard;

/**
 * The PDP detail region — `pdp.md` §B.3 occurrences 5–8, §B.4 and §D.8.
 *
 * `[zapna-authored]` presentation. The wire shapes are fully known, but the region sits below the
 * captured fold (`pdp.md:392-398`) so nothing here reproduces a captured look — and it must not:
 * constraint 5 keeps captured labels and assets out of the build. What the server sends is rendered
 * verbatim; how it looks is ours. §D.8 is the whole contract these satisfy, and it asks for native
 * primitives, preserved server order, structured line items in a non-scrolling block, and no
 * replacement copy chosen from a product id.
 */

function hasDisplayString(value: string | undefined): value is string {
  return typeof value === 'string' && value.length > 0;
}

function accessibilityLabel(parts: (string | undefined)[]) {
  return parts.filter(hasDisplayString).join('\n');
}

/** `TabularCard.content` in the server's own key order; groups with no rows are not sections. */
export function tabularSections(
  value: TabularCardValue
): { key: string; lineItems: LineItemValue[] }[] {
  return Object.entries(value.content ?? {})
    .map(([key, content]) => ({ key, lineItems: content?.line_items ?? [] }))
    .filter(({ lineItems }) => lineItems.length > 0);
}

/**
 * A marker's media identity.
 *
 * [needs-state] `Marker` carries two icons but no selection field, and no capture shows this region
 * in either state, so there is nothing to switch on. `selected_icon` is preferred because it is the
 * field the schema lists first; when the registry owns neither identity the row renders text-only
 * rather than reserving space for art that will not arrive.
 */
export function markerIconId(marker: MarkerValue): string | undefined {
  if (resolveIllustration(marker.selected_icon)) return marker.selected_icon;
  if (resolveIllustration(marker.unselected_icon)) return marker.unselected_icon;
  return undefined;
}

function DetailDisclosure({
  title,
  titleFontFamily,
  initiallyExpanded,
  children,
}: {
  title: string | undefined;
  titleFontFamily: string;
  initiallyExpanded: boolean;
  children: React.ReactNode;
}) {
  const [expanded, setExpanded] = useState(initiallyExpanded);

  // A section with no title has nothing to press, so it stays open — otherwise the server's body
  // would be unreachable. `expand` is the server's opening state, never the client's.
  if (!hasDisplayString(title)) return <View style={styles.section}>{children}</View>;

  return (
    <View style={styles.section}>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={title}
        accessibilityState={{ expanded }}
        onPress={() => setExpanded((open) => !open)}
        style={styles.disclosureRow}
      >
        <Text style={[styles.sectionTitle, { fontFamily: titleFontFamily }]}>{title}</Text>
        <Text accessible={false} style={styles.disclosureMarker}>
          {expanded ? '−' : '+'}
        </Text>
      </Pressable>
      {expanded ? children : null}
      {/* [needs-motion] §D.8: the expand/collapse transition has no measured PDP curve, so this
          discloses without one rather than inventing a duration. */}
    </View>
  );
}

function InfoCardSection({ value }: { value: InfoCardValue }) {
  const { title, description, expand, styling, additional_info } = value;

  return (
    <DetailDisclosure
      title={title}
      titleFontFamily={resolveServerFontRole(styling?.title_font_name)}
      initiallyExpanded={expand === true}
    >
      {hasDisplayString(description) && (
        <Text
          style={[styles.body, { fontFamily: resolveServerFontRole(styling?.description_font_name) }]}
        >
          {description}
        </Text>
      )}
      {/* Wire order is presentation order; nesting is the schema's own recursion, not a depth
          constant the client chose. */}
      {additional_info?.map((nested, index) => (
        <View key={`${nested.title ?? 'info'}:${index}`} style={styles.nested}>
          <InfoCardSection value={nested} />
        </View>
      ))}
    </DetailDisclosure>
  );
}

export function InfoCardRenderer({ card }: CardRendererProps) {
  if (!isInfoCard(card)) return null;
  // [needs-state] `view_type` (INNER/OUTER/ITEM_PASS) has never been observed with a value, so no
  // presentation branches on it. Adding a variant map now would be a map of guesses.
  return <InfoCardSection value={card.value} />;
}

function MarkerRow({ marker, width }: { marker: MarkerValue; width: number | undefined }) {
  const { text, subtext, description } = marker;
  const Icon = resolveIllustration(markerIconId(marker));

  return (
    <View
      accessibilityRole="summary"
      accessibilityLabel={accessibilityLabel([text, subtext, description])}
      style={[styles.markerRow, width === undefined ? undefined : { width }]}
    >
      {Icon && (
        <View accessible={false} style={styles.markerIcon}>
          <Icon />
        </View>
      )}
      <View style={styles.markerText}>
        {hasDisplayString(text) && <Text style={styles.markerTitle}>{text}</Text>}
        {hasDisplayString(subtext) && <Text style={styles.body}>{subtext}</Text>}
        {hasDisplayString(description) && <Text style={styles.caption}>{description}</Text>}
      </View>
    </View>
  );
}

export function MarkerCardRenderer({ card }: CardRendererProps) {
  const { width: viewportWidth } = useWindowDimensions();
  if (!isMarkerCard(card)) return null;

  // `item_style` is the same `ItemStyle` the image cards carry, so it resolves through the same
  // wire-dimension reader. Unsized markers keep intrinsic layout.
  const containerWidth = viewportWidth - tokens.space.feedEdge * 2;
  const { width } = resolveItemSize(card.value.item_style, containerWidth);

  return (
    <View style={styles.markerCard}>
      {card.value.markers.map((marker, index) => (
        <MarkerRow
          key={`${marker.text ?? 'marker'}:${index}`}
          marker={marker}
          width={width === containerWidth ? undefined : width}
        />
      ))}
    </View>
  );
}

export function TabularCardRenderer({ card }: CardRendererProps) {
  if (!isTabularCard(card)) return null;
  const sections = tabularSections(card.value);
  if (sections.length === 0) return null;

  return (
    <DetailDisclosure
      title={card.value.title}
      titleFontFamily={resolveServerFontRole(undefined)}
      initiallyExpanded={card.value.expand === true}
    >
      {/* §D.8: a plain block inside the parent FlashList cell. Never a nested vertical scroller. */}
      {sections.map(({ key, lineItems }) => (
        <View key={key} style={styles.tableGroup}>
          <Text style={styles.tableGroupTitle}>{key}</Text>
          {lineItems.map((item, index) => (
            <View
              key={`${item.title ?? 'row'}:${index}`}
              accessibilityRole="summary"
              accessibilityLabel={accessibilityLabel([item.title, item.description])}
              style={styles.tableRow}
            >
              {hasDisplayString(item.title) && (
                <Text style={styles.tableRowTitle}>{item.title}</Text>
              )}
              {hasDisplayString(item.description) && (
                <Text style={styles.tableRowValue}>{item.description}</Text>
              )}
            </View>
          ))}
        </View>
      ))}
    </DetailDisclosure>
  );
}

export const DETAIL_CARD_RENDERERS = {
  [INFO_CARD_TYPE_URL]: InfoCardRenderer,
  [MARKER_CARD_TYPE_URL]: MarkerCardRenderer,
  [TABULAR_CARD_TYPE_URL]: TabularCardRenderer,
} satisfies Record<string, CardRenderer>;

const styles = {
  section: {
    borderTopColor: tokens.color.divider,
    borderTopWidth: tokens.size.hairline,
    paddingHorizontal: tokens.space.feedEdge,
    paddingVertical: tokens.space.stateGap,
  },
  disclosureRow: {
    alignItems: 'center',
    flexDirection: 'row',
    justifyContent: 'space-between',
    minHeight: tokens.size.control,
  },
  sectionTitle: {
    color: tokens.color.inkMax,
    flex: 1,
    fontSize: tokens.type.subheading.size,
    lineHeight: tokens.type.subheading.lh,
    letterSpacing: tokens.type.subheading.ls,
  },
  disclosureMarker: {
    color: tokens.color.ink2,
    fontSize: tokens.type.subheading.size,
    lineHeight: tokens.type.subheading.lh,
    letterSpacing: tokens.type.subheading.ls,
    paddingLeft: tokens.space.stateGap,
  },
  body: {
    color: tokens.color.ink2,
    fontSize: tokens.type.body2.size,
    lineHeight: tokens.type.body2.lh,
    letterSpacing: tokens.type.body2.ls,
  },
  caption: {
    color: tokens.color.inkMuted,
    fontSize: tokens.type.caption.size,
    lineHeight: tokens.type.caption.lh,
    letterSpacing: tokens.type.caption.ls,
  },
  nested: {
    marginTop: tokens.space.stateGap,
  },
  markerCard: {
    gap: tokens.space.stateGap,
    paddingHorizontal: tokens.space.feedEdge,
    paddingVertical: tokens.space.stateGap,
  },
  markerRow: {
    alignItems: 'center',
    flexDirection: 'row',
    gap: tokens.space.stateGap,
  },
  markerIcon: {
    alignItems: 'center',
    justifyContent: 'center',
  },
  markerText: {
    flex: 1,
  },
  markerTitle: {
    color: tokens.color.ink,
    fontSize: tokens.type.body1.size,
    lineHeight: tokens.type.body1.lh,
    letterSpacing: tokens.type.body1.ls,
  },
  tableGroup: {
    marginTop: tokens.space.stateGap,
  },
  tableGroupTitle: {
    color: tokens.color.ink,
    fontSize: tokens.type.body1.size,
    lineHeight: tokens.type.body1.lh,
    letterSpacing: tokens.type.body1.ls,
  },
  tableRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    gap: tokens.space.stateGap,
    paddingVertical: tokens.space.stateGap,
  },
  tableRowTitle: {
    color: tokens.color.ink2,
    flex: 1,
    fontSize: tokens.type.body2.size,
    lineHeight: tokens.type.body2.lh,
    letterSpacing: tokens.type.body2.ls,
  },
  tableRowValue: {
    color: tokens.color.ink,
    flex: 1,
    fontSize: tokens.type.body2.size,
    lineHeight: tokens.type.body2.lh,
    letterSpacing: tokens.type.body2.ls,
    textAlign: 'right',
  },
} as const;
