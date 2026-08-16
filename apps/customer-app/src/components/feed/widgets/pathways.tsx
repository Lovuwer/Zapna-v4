import * as ReactNative from 'react-native';
import { FlashList } from '@shopify/flash-list';
import {
  TYPE_URLS,
  isPathway,
  isPathwaysInfoCard,
  isPathwaysWidget,
  type Pathway,
} from '../../../api/donor-envelope';
import { hapticTap } from '../../../lib/haptics';
import { tokens } from '../../../theme/tokens';
import type { CardRendererProps } from '../registry';
import { ServerImageArtwork } from '../ServerImageArtwork';

const { Pressable, Text, View } = ReactNative;

export const PATHWAY_TYPE_URL = TYPE_URLS.pathway;
export const PATHWAYS_WIDGET_TYPE_URL = TYPE_URLS.pathwaysWidget;
export const PATHWAYS_INFO_CARD_TYPE_URL = TYPE_URLS.pathwaysInfoCard;

function renderPathwayItem({
  item,
  onStateCtaPress,
}: {
  item: Pathway;
  onStateCtaPress: CardRendererProps['onStateCtaPress'];
}) {
  const { asset_attributes: asset, cta } = item.value;
  const imageId =
    asset.unselected_asset.asset_id || asset.unselected_asset_id;

  const content = (
    <>
      <View
        style={{
          width: tokens.size.homePathwayItemWidth,
          height: tokens.size.homePathwayImageRow,
          alignItems: 'center',
          justifyContent: 'center',
        }}
      >
        <ServerImageArtwork
          source={imageId}
          name={asset.title}
          borderRadius={tokens.radius.pill}
          contentFit="contain"
          style={{
            width: tokens.size.homePathwayImage,
            height: tokens.size.homePathwayImage,
          }}
        />
      </View>
      <Text
        numberOfLines={1}
        className="font-figMed text-ink"
        style={{
          width: tokens.size.homePathwayItemWidth,
          height: tokens.size.homePathwayLabel,
          fontSize: tokens.type.body3.size,
          lineHeight: tokens.type.body3.lh,
          textAlign: 'center',
        }}
      >
        {asset.title}
      </Text>
    </>
  );

  if (cta.link.length === 0 || !onStateCtaPress) {
    return <View style={{ width: tokens.size.homePathwayItemWidth }}>{content}</View>;
  }

  return (
    <Pressable
      accessibilityRole="tab"
      accessibilityLabel={asset.title}
      // [needs-state] Pathway has selected visuals but no recovered selected-state boolean.
      onPress={() => {
        hapticTap();
        onStateCtaPress(cta);
      }}
      android_ripple={tokens.ripple.onLight}
      style={{ width: tokens.size.homePathwayItemWidth }}
    >
      {content}
    </Pressable>
  );
}

export function PathwayRenderer({
  card,
  onStateCtaPress,
}: CardRendererProps) {
  if (!isPathway(card)) return null;
  return renderPathwayItem({ item: card, onStateCtaPress });
}

export function PathwaysInfoCardRenderer({
  card,
  onStateCtaPress,
}: CardRendererProps) {
  if (!isPathwaysInfoCard(card)) return null;

  return (
    <FlashList
      data={card.value.info}
      keyExtractor={(item) =>
        `${item.value.analytics.context}:${item.value.analytics.object_value}:${item.value.analytics.position}`
      }
      getItemType={() => PATHWAY_TYPE_URL}
      renderItem={({ item }) =>
        renderPathwayItem({ item, onStateCtaPress })
      }
      horizontal
      showsHorizontalScrollIndicator={false}
      contentContainerStyle={{ paddingHorizontal: tokens.space.feedEdge }}
      ItemSeparatorComponent={() => (
        <View style={{ width: tokens.space.gridColumnGap }} />
      )}
    />
  );
}

export function PathwaysWidgetRenderer(props: CardRendererProps) {
  if (!isPathwaysWidget(props.card)) return null;

  return (
    <PathwaysInfoCardRenderer
      {...props}
      card={props.card.value.grid_elements.info_with_style}
    />
  );
}

export const PATHWAY_RENDERERS = {
  [PATHWAY_TYPE_URL]: PathwayRenderer,
  [PATHWAYS_WIDGET_TYPE_URL]: PathwaysWidgetRenderer,
  [PATHWAYS_INFO_CARD_TYPE_URL]: PathwaysInfoCardRenderer,
} as const;
