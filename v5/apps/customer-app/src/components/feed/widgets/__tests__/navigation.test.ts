import { describe, expect, mock, test } from 'bun:test';
import type { ReactElement, ReactNode } from 'react';
import {
  TYPE_URLS,
  isMultiCollectionOfferCard,
  isNavCollectionWidget,
  isNavigationCard,
  isPathwaysInfoCard,
  isPathwaysWidget,
  type Analytics,
  type Any,
  type MultiCollectionOfferCard,
  type NavCollectionWidget,
  type NavigationCard,
  type Pathway,
  type PathwaysInfoCard,
  type PathwaysWidget,
} from '../../../../../server/envelope';

const Component = () => null;

mock.module('react-native', () => ({
  FlatList: Component,
  Pressable: Component,
  Text: Component,
  View: Component,
}));
mock.module('@shopify/flash-list', () => ({ FlashList: Component }));
mock.module('expo-image', () => ({ Image: Component }));
// bun's mock.module registry is global, so every expo-router stub in the suite must export the same
// union — the last file to register wins, and a narrower stub breaks the other file's named imports.
mock.module('expo-router', () => ({ Link: Component, useRouter: () => ({ back: () => undefined }) }));
mock.module('../../../../lib/haptics', () => ({ hapticTap: () => undefined }));
mock.module('../../../ui/SectionHeader', () => ({ SectionHeader: Component }));
mock.module('../../ServerImageArtwork', () => ({ ServerImageArtwork: Component }));

const {
  MultiCollectionOfferCardRenderer,
  NavCollectionWidgetRenderer,
  NavigationCardRenderer,
} = await import('../navigation');
const {
  PATHWAY_RENDERERS,
  PathwayRenderer,
  PathwaysInfoCardRenderer,
  PathwaysWidgetRenderer,
} = await import('../pathways');

const analytics: Analytics = {
  screen_name: 'screen',
  context: 'context',
  object_value: 'value',
  impression_object_name: 'impression',
  click_object_name: 'click',
  attribution_context: 'attribution',
  extra_fields: {},
  position: 0,
};

const dimension = {
  type: 'TYPE_ABSOLUTE',
  value_: 64,
  reference: 'RELATIVE_DIMENSION_REFERENCE_INVALID',
};

const cta = (link: string) => ({
  link,
  text: '',
  type: '',
  meta_info: null,
  subtext: '',
  disabled_text: '',
  additional_info: null,
  strikethrough_text: '',
  tooltip: null,
  dls_type: '',
  analytics,
  creative_id: '',
  variant: '',
  show_text: false,
});

const pathway = (title = 'Server pathway label'): Pathway => ({
  type_url: TYPE_URLS.pathway,
  value: {
    asset_attributes: {
      title,
      unselected_asset_id: 'https://assets.zapna.app/pathway.png',
      selected_asset_id: 'https://assets.zapna.app/pathway-selected.png',
      asset_media_type: 'CREATIVE_TYPE_IMAGE',
      selected_asset_placeholder_id: '',
      unselected_asset_placeholder_id: '',
      asset_color_attributes: {
        selected_asset_title_color: 'ink',
        unselected_asset_title_color: 'ink',
        unselected_bar_color: 'border',
        selected_asset_background_color: 'surface',
      },
      selected_asset: {
        asset_id: 'https://assets.zapna.app/pathway-selected.png',
        asset_media_type: 'CREATIVE_TYPE_IMAGE',
        lotte_style: null,
      },
      unselected_asset: {
        asset_id: 'https://assets.zapna.app/pathway.png',
        asset_media_type: 'CREATIVE_TYPE_IMAGE',
        lotte_style: null,
      },
      selected_pathway_color: 'surface',
      theme_drop: null,
    },
    selected_asset_background: { background_color: 'surface' },
    analytics,
    cta: cta('/landing/from-server'),
    scroll_masthead_background: { background_color: 'surface' },
    masthead_background: { id: 'masthead' },
  },
});

const pathwaysInfoCard = (label?: string): PathwaysInfoCard => ({
  type_url: TYPE_URLS.pathwaysInfoCard,
  value: {
    info: [pathway(label)],
    style: { width: dimension, height: dimension },
  },
});

const pathwaysWidget: PathwaysWidget = {
  type_url: TYPE_URLS.pathwaysWidget,
  value: {
    id: 'server-widget-id',
    grid_elements: { info_with_style: pathwaysInfoCard() },
    analytics,
  },
};

const navCollectionWidget: NavCollectionWidget = {
  type_url: 'type.googleapis.com/swiggy.gandalf.widgets.v2.NavCollectionWidget',
  value: {
    widget_id: 'server-nav-id',
    title: { text: 'Server title', text_color: 'ink' },
    sub_title: { text: 'Server subtitle', text_color: 'ink2' },
    background_color: 'surface',
    action: cta('/landing/from-server'),
    sla_pill: {
      text: '15 mins',
      text_color: 'ink',
      suffix_text: 'delivery',
      suffix_text_color: 'ink2',
      border_color: 'border',
    },
    accessibility: { alt_text: 'Navigation collection', alt_text_cta: 'Open collection' },
    carousel: {
      scroll_config: {
        is_scroll_enabled: true,
        auto_scroll_duration: 0,
        num_of_auto_scrolls: 0,
      },
      text_color: 'ink',
      items: [
        {
          banner_id: 'banner-id',
          id: 'item-id',
          image_id: 'https://assets.zapna.app/banner.png',
          text: 'Server carousel label',
          action: cta('/landing/carousel-item'),
          accessibility: { alt_text: 'Carousel item', alt_text_cta: 'Open item' },
        },
      ],
    },
  },
};

const navigationCard: NavigationCard = {
  type_url: TYPE_URLS.navigationCard,
  value: {
    navigation_tabs: [
      {
        name: 'Server tab label',
        image_id: 'https://assets.zapna.app/tab.png',
        color_gradient: {
          bg_gradient_color_start: 'surface',
          bg_gradient_color_end: 'grouped',
        },
        deep_link: '/landing/tab',
        cards: [],
        entity_count: 4,
        style: {
          selected_image: '',
          unselected_image: '',
          selected_bg_color: 'surface',
          unselected_bg_color: 'grouped',
          selected_title_color: 'ink',
          unselected_title_color: 'ink2',
          selected_border_color: 'primary',
          unselected_border_color: 'border',
          selected_title_font: 'FONT_NAME_BOLD',
          unselected_title_font: 'FONT_NAME_MEDIUM',
        },
        selected: true,
        is_fbt_disabled: false,
      },
    ],
    analytics,
    header_: { title: 'Server navigation title', subtitle: 'Server navigation subtitle' },
    view_type: 'VIEW_TYPE_HORIZONTAL',
    tab_type: 'TAB_TYPE_IMAGE_WITH_TEXT_ADJACENT_TRAPEZIUM',
  },
};

const multiCollectionOfferCard: MultiCollectionOfferCard = {
  type_url: 'type.googleapis.com/swiggy.im.v1.MultiCollectionOfferCard',
  value: {
    surge_icon_id: '',
    background_image_id: '',
    items: [
      {
        display_name: 'Server store label',
        variations: [
          {
            display_name: '',
            image_ids: ['https://assets.zapna.app/store.png'],
          },
        ],
        product_id: 'server-product-id',
      },
    ],
    item_style: { width: dimension, height: dimension },
  },
};

const rendererProps = (card: Any) => ({
  card,
  layout: null,
  header: null,
  analytics: null,
});

function childrenOf(node: ReactNode): ReactNode[] {
  if (!node || typeof node !== 'object' || !('props' in node)) return [];
  const children = (node as ReactElement<{ children?: ReactNode }>).props.children;
  return Array.isArray(children) ? children : [children];
}

function listFrom(node: ReactNode): ReactElement<{
  data: unknown[];
  renderItem: (info: { item: unknown; index: number }) => ReactNode;
}> {
  if (
    node !== null &&
    typeof node === 'object' &&
    'props' in node &&
    typeof (node as ReactElement<{ renderItem?: unknown }>).props.renderItem ===
      'function'
  ) {
    return node as ReactElement<{
      data: unknown[];
      renderItem: (info: { item: unknown; index: number }) => ReactNode;
    }>;
  }
  const list = childrenOf(node).find(
    (child) =>
      child !== null &&
      typeof child === 'object' &&
      'props' in child &&
      typeof (child as ReactElement<{ renderItem?: unknown }>).props.renderItem === 'function'
  );
  if (!list) throw new Error('renderer did not return a virtualized list');
  return list as ReactElement<{
    data: unknown[];
    renderItem: (info: { item: unknown; index: number }) => ReactNode;
  }>;
}

describe('navigation feed card guards', () => {
  test('MultiCollectionOfferCard rejects missing/malformed fields and accepts its proto shape', () => {
    expect(isMultiCollectionOfferCard(multiCollectionOfferCard)).toBe(true);
    expect(
      isMultiCollectionOfferCard({
        ...multiCollectionOfferCard,
        value: { ...multiCollectionOfferCard.value, items: undefined },
      })
    ).toBe(false);
    expect(
      isMultiCollectionOfferCard({
        ...multiCollectionOfferCard,
        value: { ...multiCollectionOfferCard.value, items: [{ display_name: 12 }] },
      })
    ).toBe(false);
  });

  test('NavCollectionWidget rejects missing/malformed fields and accepts its proto shape', () => {
    expect(isNavCollectionWidget(navCollectionWidget)).toBe(true);
    expect(
      isNavCollectionWidget({
        ...navCollectionWidget,
        value: { ...navCollectionWidget.value, carousel: undefined },
      })
    ).toBe(false);
    expect(
      isNavCollectionWidget({
        ...navCollectionWidget,
        value: { ...navCollectionWidget.value, title: { text: 1 } },
      })
    ).toBe(false);
  });

  test('NavigationCard rejects missing/malformed fields and accepts its proto shape', () => {
    expect(isNavigationCard(navigationCard)).toBe(true);
    expect(
      isNavigationCard({
        ...navigationCard,
        value: { ...navigationCard.value, navigation_tabs: undefined },
      })
    ).toBe(false);
    expect(
      isNavigationCard({
        ...navigationCard,
        value: { ...navigationCard.value, navigation_tabs: [{ name: 'Only a name' }] },
      })
    ).toBe(false);
  });

  test('PathwaysInfoCard rejects missing/malformed nested Pathways and accepts its proto shape', () => {
    expect(isPathwaysInfoCard(pathwaysInfoCard())).toBe(true);
    expect(
      isPathwaysInfoCard({
        ...pathwaysInfoCard(),
        value: { info: [], style: undefined },
      })
    ).toBe(false);
    expect(
      isPathwaysInfoCard({
        ...pathwaysInfoCard(),
        value: {
          ...pathwaysInfoCard().value,
          info: [
            {
              ...pathway(),
              value: { ...pathway().value, cta: undefined },
            },
          ],
        },
      })
    ).toBe(false);
  });

  test('PathwaysWidget rejects a missing/malformed nested card and accepts its proto shape', () => {
    expect(isPathwaysWidget(pathwaysWidget)).toBe(true);
    expect(
      isPathwaysWidget({
        ...pathwaysWidget,
        value: { ...pathwaysWidget.value, grid_elements: undefined },
      })
    ).toBe(false);
    expect(
      isPathwaysWidget({
        ...pathwaysWidget,
        value: {
          ...pathwaysWidget.value,
          grid_elements: { info_with_style: { type_url: TYPE_URLS.pathwaysInfoCard } },
        },
      })
    ).toBe(false);
  });
});

describe('navigation feed card display copy', () => {
  test('passes the NavCollectionWidget subtitle through verbatim', () => {
    const subtitle = 'Delivered in 8–12 mins / no local formatting';
    const rendered = NavCollectionWidgetRenderer({
      ...rendererProps({
        ...navCollectionWidget,
        value: {
          ...navCollectionWidget.value,
          sub_title: { text: subtitle, text_color: 'ink2' },
        },
      }),
    });
    expect(JSON.stringify(rendered)).toContain(subtitle);
  });

  test('passes MultiCollectionOfferCard and NavigationCard labels through verbatim', () => {
    const storeLabel = 'Health & Beauty — server label';
    const storeCard = {
      ...multiCollectionOfferCard,
      value: {
        ...multiCollectionOfferCard.value,
        items: [{ ...multiCollectionOfferCard.value.items[0], display_name: storeLabel }],
      },
    };
    const storeRendered = MultiCollectionOfferCardRenderer(rendererProps(storeCard));
    const storeList = listFrom(storeRendered);
    expect(
      JSON.stringify(storeList.props.renderItem({ item: storeList.props.data[0], index: 0 }))
    ).toContain(storeLabel);

    const tabLabel = 'Leafy / Seasonings — server label';
    const tabCard = {
      ...navigationCard,
      value: {
        ...navigationCard.value,
        navigation_tabs: [{ ...navigationCard.value.navigation_tabs[0], name: tabLabel }],
      },
    };
    const tabRendered = NavigationCardRenderer(rendererProps(tabCard));
    const tabList = listFrom(tabRendered);
    expect(
      JSON.stringify(tabList.props.renderItem({ item: tabList.props.data[0], index: 0 }))
    ).toContain(tabLabel);
  });

  test('passes nested Pathway labels through verbatim', () => {
    const label = 'Fresh / seasonal — server label';
    const infoCard = pathwaysInfoCard(label);
    const rendered = PathwaysInfoCardRenderer(rendererProps(infoCard));
    const list = listFrom(rendered);
    expect(JSON.stringify(list.props.renderItem({ item: list.props.data[0], index: 0 }))).toContain(
      label
    );

    expect(PathwaysWidgetRenderer(rendererProps(pathwaysWidget))).not.toBeNull();
  });

  test('dispatches Pathway directly and sends its raw CTA through the shared action channel', () => {
    const onStateCtaPress = mock(() => undefined);
    const item = pathway();
    const rendered = PathwayRenderer({
      ...rendererProps(item),
      onStateCtaPress,
    }) as ReactElement<{ onPress: () => void }>;

    expect(PATHWAY_RENDERERS[TYPE_URLS.pathway]).toBe(PathwayRenderer);
    expect(JSON.stringify(rendered)).toContain(item.value.asset_attributes.title);
    rendered.props.onPress();
    expect(onStateCtaPress).toHaveBeenCalledWith(item.value.cta);
  });

  test('uses server identity for recycling and does not key a Pathway by array position', () => {
    const infoCard = pathwaysInfoCard();
    const rendered = PathwaysInfoCardRenderer(rendererProps(infoCard));
    const list = listFrom(rendered);
    const item = list.props.data[0] as Pathway;
    const listProps = list.props as typeof list.props & {
      keyExtractor: (value: Pathway, index: number) => string;
      getItemType: (value: Pathway) => string;
    };

    expect(listProps.keyExtractor(item, 99)).toBe(
      `${item.value.analytics.context}:${item.value.analytics.object_value}:${item.value.analytics.position}`,
    );
    expect(listProps.getItemType(item)).toBe(TYPE_URLS.pathway);
  });
});
