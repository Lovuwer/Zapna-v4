import type { ReactNode } from 'react';
import * as ReactNative from 'react-native';
import { Image } from 'expo-image';
import { Link, type Href } from 'expo-router';
import {
  TYPE_URLS,
  isMultiCollectionOfferCard,
  isNavCollectionWidget,
  isNavigationCard,
  type MultiCollectionOfferItemValue,
  type NavigationTabValue,
  type NavCollectionItemValue,
} from '../../../api/donor-envelope';
import { hapticTap } from '../../../lib/haptics';
import { tokens } from '../../../theme/tokens';
import { SectionHeader } from '../../ui/SectionHeader';
import type { CardRendererProps } from '../registry';

const { FlatList, Pressable, Text, View } = ReactNative;

export const MULTI_COLLECTION_OFFER_CARD_TYPE_URL =
  TYPE_URLS.multiCollectionOfferCard;
export const NAV_COLLECTION_WIDGET_TYPE_URL = TYPE_URLS.navCollectionWidget;
export const NAVIGATION_CARD_TYPE_URL = TYPE_URLS.navigationCard;

interface DestinationTileProps {
  destination: string;
  accessibilityLabel: string;
  accessibilityRole?: 'button' | 'tab';
  selected?: boolean;
  style: object;
  children: ReactNode;
}

function DestinationTile({
  destination,
  accessibilityLabel,
  accessibilityRole = 'button',
  selected,
  style,
  children,
}: DestinationTileProps) {
  if (destination.length === 0) {
    return <View style={style}>{children}</View>;
  }

  return (
    <Link href={destination as Href} asChild>
      <Pressable
        accessibilityRole={accessibilityRole}
        accessibilityLabel={accessibilityLabel}
        accessibilityState={selected === undefined ? undefined : { selected }}
        onPress={hapticTap}
        android_ripple={tokens.ripple.onLight}
        style={style}
      >
        {children}
      </Pressable>
    </Link>
  );
}

function RailImage({ imageId }: { imageId: string }) {
  if (imageId.length === 0) {
    return <View style={{ flex: 1, backgroundColor: tokens.color.grouped }} />;
  }

  return (
    <Image
      // [needs-state] The control plane currently has no shared asset-id -> CDN URL resolver.
      // Absolute server URLs render now; opaque asset ids remain server data and fail safely.
      source={{ uri: imageId }}
      contentFit="contain"
      transition={tokens.motion.imageTransition}
      style={{ flex: 1 }}
    />
  );
}

function MultiCollectionOfferItem({
  item,
}: {
  item: MultiCollectionOfferItemValue;
}) {
  const imageId = item.variations[0]?.image_ids[0] ?? '';

  return (
    // [needs-state] The schema has no store/action destination on Item or
    // MultiCollectionOfferCard. With zero wire instances, inventing a product_id route would
    // violate the server-driven navigation contract, so this remains non-interactive.
    <View
      accessibilityLabel={item.display_name}
      style={{ width: tokens.size.navigationStoreCard }}
    >
      <View
        style={{
          width: tokens.size.navigationStoreCard,
          height: tokens.size.navigationStoreCard,
          overflow: 'hidden',
          borderRadius: tokens.radius.card,
          backgroundColor: tokens.color.tileBg,
        }}
      >
        <RailImage imageId={imageId} />
      </View>
      <Text
        numberOfLines={2}
        className="font-figSemi text-ink"
        style={{
          fontSize: tokens.type.body3.size,
          lineHeight: tokens.type.body3.lh,
          marginTop: tokens.space.tileLabelGap,
          textAlign: 'center',
        }}
      >
        {item.display_name}
      </Text>
    </View>
  );
}

/**
 * Schema-only renderer for the legacy store rail contract.
 * [needs-state] No MultiCollectionOfferCard Any occurs in the live corpus, so populated Item
 * fields, item_style geometry, and a store landing destination remain unverified.
 */
export function MultiCollectionOfferCardRenderer({
  card,
  header,
}: CardRendererProps) {
  if (!isMultiCollectionOfferCard(card)) return null;

  return (
    <View>
      {/* FlatList is the installed virtualized rail; FlashList is the upgrade path. */}
      <FlatList
        data={card.value.items}
        keyExtractor={(item, index) => `${item.product_id}:${index}`}
        renderItem={({ item }) => <MultiCollectionOfferItem item={item} />}
        horizontal
        showsHorizontalScrollIndicator={false}
        initialNumToRender={4}
        maxToRenderPerBatch={6}
        updateCellsBatchingPeriod={50}
        windowSize={5}
        removeClippedSubviews
        contentContainerStyle={{ paddingHorizontal: tokens.space.feedEdge }}
        ItemSeparatorComponent={() => (
          <View style={{ width: tokens.space.gridColumnGap }} />
        )}
      />
    </View>
  );
}

function NavCollectionItem({ item }: { item: NavCollectionItemValue }) {
  const accessibilityLabel =
    item.accessibility.alt_text || item.text || item.accessibility.alt_text_cta;

  return (
    <DestinationTile
      destination={item.action.link}
      accessibilityLabel={accessibilityLabel}
      style={{ width: tokens.size.navigationStoreCard }}
    >
      <View
        style={{
          width: tokens.size.navigationStoreCard,
          height: tokens.size.navigationStoreCard,
          overflow: 'hidden',
          borderRadius: tokens.radius.card,
          backgroundColor: tokens.color.tileBg,
        }}
      >
        <RailImage imageId={item.image_id} />
      </View>
      {item.text.length > 0 ? (
        <Text
          numberOfLines={2}
          className="font-figSemi text-ink"
          style={{
            fontSize: tokens.type.body3.size,
            lineHeight: tokens.type.body3.lh,
            marginTop: tokens.space.tileLabelGap,
            textAlign: 'center',
          }}
        >
          {item.text}
        </Text>
      ) : null}
    </DestinationTile>
  );
}

/**
 * [needs-state] The current wire corpus contains no NavCollectionWidget Any despite the
 * assignment's one-instance count; this renderer therefore follows the recovered proto only.
 */
export function NavCollectionWidgetRenderer({ card }: CardRendererProps) {
  if (!isNavCollectionWidget(card)) return null;

  const title = card.value.title.text;
  const subtitle = card.value.sub_title.text;
  const hasSlaCopy =
    card.value.sla_pill.text.length > 0 ||
    card.value.sla_pill.suffix_text.length > 0;

  return (
    <View>
      {title.length > 0 || subtitle.length > 0 ? (
        <SectionHeader
          title={title}
          subtitle={subtitle.length > 0 ? subtitle : undefined}
        />
      ) : null}
      {hasSlaCopy ? (
        <View
          style={{
            alignSelf: 'flex-start',
            marginHorizontal: tokens.space.feedEdge,
            marginBottom: tokens.space.stateGap,
            paddingHorizontal: tokens.space.stateGap,
            borderWidth: tokens.size.hairline,
            borderColor: tokens.color.border,
            borderRadius: tokens.radius.pill,
          }}
        >
          <Text
            className="font-figMed text-ink2"
            style={{
              fontSize: tokens.type.caption.size,
              lineHeight: tokens.type.caption.lh,
            }}
          >
            {card.value.sla_pill.text}
            {card.value.sla_pill.suffix_text}
          </Text>
        </View>
      ) : null}
      {/* FlatList is the installed virtualized rail; FlashList is the upgrade path. */}
      <FlatList
        data={card.value.carousel.items}
        keyExtractor={(item, index) => `${item.id || item.banner_id}:${index}`}
        renderItem={({ item }) => <NavCollectionItem item={item} />}
        horizontal
        showsHorizontalScrollIndicator={false}
        initialNumToRender={4}
        maxToRenderPerBatch={6}
        updateCellsBatchingPeriod={50}
        windowSize={5}
        removeClippedSubviews
        contentContainerStyle={{ paddingHorizontal: tokens.space.feedEdge }}
        ItemSeparatorComponent={() => (
          <View style={{ width: tokens.space.gridColumnGap }} />
        )}
      />
    </View>
  );
}

function NavigationTabItem({ item }: { item: NavigationTabValue }) {
  return (
    <DestinationTile
      destination={item.deep_link}
      accessibilityLabel={item.name}
      accessibilityRole="tab"
      selected={item.selected}
      style={{ width: tokens.size.navigationTabCard, alignItems: 'center' }}
    >
      <View
        style={{
          width: tokens.size.plpRailImage,
          height: tokens.size.plpRailImage,
          padding: tokens.space.tileInset,
          overflow: 'hidden',
          borderRadius: tokens.radius.tile,
          backgroundColor: item.selected
            ? tokens.color.tileSelected
            : tokens.color.tileBg,
          borderWidth: tokens.size.hairline,
          borderColor: item.selected ? tokens.color.accentInk : tokens.color.border,
        }}
      >
        <RailImage imageId={item.image_id} />
      </View>
      <Text
        numberOfLines={2}
        className={
          item.selected
            ? 'font-figSemi text-ink'
            : 'font-figMed text-ink2'
        }
        style={{
          fontSize: tokens.type.body3.size,
          lineHeight: tokens.type.body3.lh,
          marginTop: tokens.space.stateGap,
          textAlign: 'center',
        }}
      >
        {item.name}
      </Text>
    </DestinationTile>
  );
}

export function NavigationCardRenderer({ card }: CardRendererProps) {
  if (!isNavigationCard(card)) return null;

  const header = card.value.header_;
  const horizontal =
    card.value.view_type === 'VIEW_TYPE_HORIZONTAL' ||
    card.value.view_type === 1;

  return (
    <View>
      {header && (header.title.length > 0 || header.subtitle.length > 0) ? (
        <SectionHeader
          title={header.title}
          subtitle={header.subtitle.length > 0 ? header.subtitle : undefined}
        />
      ) : null}
      {/* FlatList is the installed virtualized rail; FlashList is the upgrade path. */}
      <FlatList
        data={card.value.navigation_tabs}
        keyExtractor={(item, index) => `${item.deep_link || item.name}:${index}`}
        renderItem={({ item }) => <NavigationTabItem item={item} />}
        horizontal={horizontal}
        scrollEnabled={horizontal}
        showsHorizontalScrollIndicator={false}
        showsVerticalScrollIndicator={false}
        initialNumToRender={6}
        maxToRenderPerBatch={8}
        updateCellsBatchingPeriod={50}
        windowSize={5}
        removeClippedSubviews
        contentContainerStyle={{
          paddingHorizontal: tokens.space.feedEdge,
          rowGap: tokens.space.gridRowGap,
        }}
        ItemSeparatorComponent={() => (
          <View
            style={
              horizontal
                ? { width: tokens.space.gridColumnGap }
                : { height: tokens.space.gridRowGap }
            }
          />
        )}
      />
    </View>
  );
}

export const NAVIGATION_RENDERERS = {
  [MULTI_COLLECTION_OFFER_CARD_TYPE_URL]: MultiCollectionOfferCardRenderer,
  [NAV_COLLECTION_WIDGET_TYPE_URL]: NavCollectionWidgetRenderer,
  [NAVIGATION_CARD_TYPE_URL]: NavigationCardRenderer,
} as const;
