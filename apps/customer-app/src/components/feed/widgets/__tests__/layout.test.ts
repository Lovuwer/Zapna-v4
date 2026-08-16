import { describe, expect, mock, test } from 'bun:test';
import {
  TYPE_URLS,
  isBackgroundLayoutWidget,
  isBottomBar,
  isHeader,
  isInlineFilterCard,
  isInlineViewFilterSortWidget,
  isLabel,
  isPageConfigs,
  isPdpPageConfigs,
  isToolBar,
  type Any,
  type BackgroundLayoutWidget,
  type BottomBar,
  type Header,
  type InlineViewFilterSortWidgetValue,
  type Label,
  type PageConfigs,
  type PdpPageConfigs,
  type ToolBar,
} from '../../../../../server/envelope';
import { tokens } from '../../../../theme/tokens';
import type { LayoutRendererProps } from '../layout';

mock.module('react-native', () => ({
  FlatList: 'FlatList',
  Text: 'Text',
  View: 'View',
}));
mock.module('../../../plp/FilterPills', () => ({
  FilterIconPill: 'FilterIconPill',
  FilterPill: 'FilterPill',
}));
mock.module('../../../ui/SectionHeader', () => ({ SectionHeader: 'SectionHeader' }));

const {
  BackgroundLayoutWidgetRenderer,
  LabelRenderer,
  inlineViewFilterPillItems,
} = await import('../layout');
const { extractPageChrome, resolveServerIndex } = await import('../../pageConfig');

function rendererProps(card: Any): LayoutRendererProps {
  return {
    card,
    layout: null,
    header: null,
    analytics: null,
  };
}

const validLabel: Label = {
  type_url: TYPE_URLS.label,
  value: {
    text: 'Server label',
    text_color: 'TEXT_PRIMARY',
    font_name: 'FONT_NAME_HEADER_H3',
  },
};

const validBackground: BackgroundLayoutWidget = {
  type_url: TYPE_URLS.backgroundLayoutWidget,
  value: {
    items: [
      {
        background: { color: 'GROUPED' },
        widget_ids: ['opaque-widget-id'],
        show_bottom_rounded_corners: true,
      },
    ],
    layout: {},
  },
};

const validToolBar: ToolBar = {
  type_url: TYPE_URLS.toolBar,
  value: {
    sla: {
      value_: '10',
      unit: 'minutes',
      background_color: 'BACKGROUND_PRIMARY',
      text_color: 'TEXT_PRIMARY',
    },
  },
};

const validPageConfigs: PageConfigs = {
  type_url: TYPE_URLS.pageConfigs,
  value: {
    pod_details_list: [{}],
    meta_info: 'opaque-server-metadata',
  },
};

describe('layout widget wire guards', () => {
  test('each guard rejects its own malformed payload', () => {
    expect(
      isLabel({ type_url: TYPE_URLS.label, value: { text: 7 } } as Any)
    ).toBe(false);
    expect(
      isBackgroundLayoutWidget({
        type_url: TYPE_URLS.backgroundLayoutWidget,
        value: {
          items: [{ background: {}, widget_ids: [9] }],
          layout: {},
        },
      } as Any)
    ).toBe(false);
    expect(
      isInlineViewFilterSortWidget({
        type_url: TYPE_URLS.inlineViewFilterSortWidget,
        value: { sort_configs: {}, facet_list: [], layout: {} },
      } as Any)
    ).toBe(false);
    expect(
      isInlineFilterCard({
        type_url: TYPE_URLS.inlineFilterCard,
        value: {
          header_: { title: 7 },
          layout: {},
          facet_list: [],
          sort_configs: [],
        },
      } as Any)
    ).toBe(false);
    expect(
      isToolBar({
        type_url: TYPE_URLS.toolBar,
        value: { sla: { value_: 10, unit: 'minutes' } },
      } as Any)
    ).toBe(false);
    expect(
      isPageConfigs({
        type_url: TYPE_URLS.pageConfigs,
        value: {
          serviceability_status: 'AVAILABLE',
          serviceability_type: 'DEFAULT',
          layout_id: -1,
        },
      } as Any)
    ).toBe(false);
  });

  test('accepts the evidence-backed minimal valid shapes', () => {
    expect(isLabel(validLabel)).toBe(true);
    expect(isBackgroundLayoutWidget(validBackground)).toBe(true);
    expect(
      isInlineViewFilterSortWidget({
        type_url: TYPE_URLS.inlineViewFilterSortWidget,
        value: { sort_configs: [], facet_list: [] },
      })
    ).toBe(true);
    expect(
      isInlineFilterCard({
        type_url: TYPE_URLS.inlineFilterCard,
        value: { header_: null, layout: {}, facet_list: [], sort_configs: [] },
      })
    ).toBe(true);
    expect(isToolBar(validToolBar)).toBe(true);
    expect(isPageConfigs(validPageConfigs)).toBe(true);
  });

  test('ToolBar accepts proto-default omission and rejects array/message confusion', () => {
    const accepts = (value: unknown) =>
      isToolBar({ type_url: TYPE_URLS.toolBar, value } as Any);

    expect(accepts({})).toBe(true);
    expect(accepts({ sla: null })).toBe(true);
    expect(accepts({ sla: {} })).toBe(true);
    expect(accepts([])).toBe(false);
    expect(accepts({ sla: [] })).toBe(false);
    expect(accepts({ sla: { value_: 10 } })).toBe(false);
    expect(accepts({ sla: { unit: false } })).toBe(false);
  });

  test('PageConfigs validates nested controller fields and rejects arrays as records', () => {
    expect(
      isPageConfigs({
        type_url: TYPE_URLS.pageConfigs,
        value: {
          pod_details: {
            pod_id: 'pod-1',
            cart_constraints: {
              max_allowed_item_count: 40,
              bulk_cart_constraints: {
                min_item_count: 20,
                min_weight_in_grams: 5000,
              },
            },
            serviceability_details: {
              serviceability_status: 'SERVICEABLE',
              sla: { display: '10 mins' },
            },
          },
          discount_info: { coupon_less_discount: [{ id: 'discount-1' }] },
          feature_flags: { assortment_3_enabled: true },
          print_details: { upload_cta: { link: '/print', text: 'Upload' } },
          theme_config: { background_color: 'surface-primary' },
        },
      })
    ).toBe(true);

    for (const value of [
      [],
      { pod_details: [] },
      { pod_details_list: [{}], cart_constraints: [] },
      { discount_info: { coupon_less_discount: [null] } },
      { feature_flags: { assortment_3_enabled: 'yes' } },
      { print_details: { upload_cta: [] } },
      { theme_config: [] },
    ]) {
      expect(
        isPageConfigs({ type_url: TYPE_URLS.pageConfigs, value } as Any)
      ).toBe(false);
    }
  });
});

describe('layout renderers', () => {
  test('passes server label copy through verbatim', () => {
    const copy = '  Exact server copy\nwith punctuation — unchanged.  ';
    const rendered = LabelRenderer({
      ...rendererProps(validLabel),
      card: { ...validLabel, value: { ...validLabel.value, text: copy } },
    });

    expect(rendered).not.toBeNull();
    const children = rendered!.props.children;
    const textNode = Array.isArray(children) ? children[0] : children;
    expect(textNode.props.children).toBe(copy);
  });

  test('keeps adapter-provided children inside the semantic background wrapper', () => {
    const rendered = BackgroundLayoutWidgetRenderer({
      ...rendererProps(validBackground),
      card: validBackground,
      children: 'nested renderer output',
    });

    expect(rendered).not.toBeNull();
    expect(rendered!.props.children).toBe('nested renderer output');
    expect(rendered!.props.style.backgroundColor).toBe(tokens.color.grouped);
  });

  test('selects a repeated background group by the child widget identity', () => {
    const rendered = BackgroundLayoutWidgetRenderer({
      ...rendererProps(validBackground),
      card: {
        ...validBackground,
        value: {
          ...validBackground.value,
          items: [
            { background: { color: 'SURFACE' }, widget_ids: ['first'] },
            { background: { color: 'GROUPED' }, widget_ids: ['target'] },
          ],
        },
      },
      backgroundWidgetId: 'target',
      children: 'target child',
    });

    expect(rendered!.props.style.backgroundColor).toBe(tokens.color.grouped);
    expect(rendered!.props.children).toBe('target child');
  });

  test('keeps server order and reports only opaque server identities', () => {
    const value: InlineViewFilterSortWidgetValue = {
      quick_facet_config: { title: 'Quick filters' },
      sort_configs: [
        {
          key: 'default',
          title: 'Relevance',
          default_selection: true,
        },
        { key: 'price-low-high', title: 'Price low to high' },
        { key: 'price-high-low', title: 'Price high to low' },
        { key: 'discount-high-low', title: 'Discount high to low' },
      ],
      facet_list: [
        {
          id: 'opaque-tags',
          label: 'Tags',
          ranking: 5,
          facet_info: [
            {
              id: 'opaque-price-drop',
              label: 'Price Drop',
              ranking: 1,
            },
          ],
        },
        {
          id: 'opaque-brand',
          label: 'Brand',
          ranking: 2,
          open_filter: true,
          facet_info: [],
        },
      ],
    };

    expect(inlineViewFilterPillItems(value)).toEqual([
      {
        kind: 'more-filter',
        id: undefined,
        label: 'Quick filters',
        selected: false,
        opensSheet: true,
        iconOnly: true,
        sourceTypeUrl: TYPE_URLS.inlineViewFilterSortWidget,
      },
      {
        kind: 'sort',
        id: 'default',
        label: 'Relevance',
        selected: false,
        opensSheet: true,
        sourceTypeUrl: TYPE_URLS.inlineViewFilterSortWidget,
      },
      {
        kind: 'facet',
        id: 'opaque-price-drop',
        facetId: 'opaque-tags',
        optionId: 'opaque-price-drop',
        operator: undefined,
        selection: undefined,
        label: 'Price Drop',
        selected: false,
        opensSheet: false,
        sourceTypeUrl: TYPE_URLS.inlineViewFilterSortWidget,
      },
      {
        kind: 'facet',
        id: 'opaque-brand',
        facetId: 'opaque-brand',
        selection: undefined,
        label: 'Brand',
        selected: false,
        opensSheet: true,
        sourceTypeUrl: TYPE_URLS.inlineViewFilterSortWidget,
      },
      {
        kind: 'facet',
        id: 'opaque-tags',
        facetId: 'opaque-tags',
        selection: undefined,
        label: 'Tags',
        selected: false,
        opensSheet: true,
        sourceTypeUrl: TYPE_URLS.inlineViewFilterSortWidget,
      },
    ]);
  });
});

describe('page chrome extraction', () => {
  test('extracts ToolBar and PageConfigs without treating them as feed renderers', () => {
    const extracted = extractPageChrome({
      cards: [
        { card: validToolBar },
        { card: { type_url: TYPE_URLS.label, value: { text: 'visual' } } },
      ],
      configs: { PAGE: { config_info: [{ card: validPageConfigs }] } },
    });

    expect(extracted.toolBars).toEqual([validToolBar]);
    expect(extracted.pageConfigs).toEqual([validPageConfigs]);
    expect(extracted.pageConfigOccurrences).toBe(1);
    expect(extracted.contentCards).toEqual([
      { card: { type_url: TYPE_URLS.label, value: { text: 'visual' } } },
    ]);
  });

  test('does not treat the old shallow config shape as a page config', () => {
    const extracted = extractPageChrome({
      cards: [],
      configs: { PAGE: validPageConfigs },
    } as never);

    expect(extracted.pageConfigs).toEqual([]);
  });

  test('drops a malformed top-level PageConfigs controller instead of rendering it as a row', () => {
    const malformed = {
      type_url: TYPE_URLS.pageConfigs,
      value: { feature_flags: [] },
    } as Any;
    const visual = {
      card: { type_url: TYPE_URLS.label, value: { text: 'still visible' } },
    };

    const extracted = extractPageChrome({
      cards: [{ card: malformed }, visual],
    });

    expect(extracted.pageConfigs).toEqual([]);
    expect(extracted.pageConfigOccurrences).toBe(1);
    expect(extracted.contentCards).toEqual([visual]);
  });

  test('drops a malformed top-level ToolBar controller and retains its occurrence', () => {
    const malformed = {
      type_url: TYPE_URLS.toolBar,
      value: { sla: [] },
    } as Any;
    const visual = {
      card: { type_url: TYPE_URLS.label, value: { text: 'still visible' } },
    };

    const extracted = extractPageChrome({
      cards: [{ card: malformed }, visual],
    });

    expect(extracted.toolBars).toEqual([]);
    expect(extracted.toolBarOccurrences).toBe(1);
    expect(extracted.contentCards).toEqual([visual]);
  });

  test('PdpPageConfigs is a separate type_url from PageConfigs and neither absorbs the other', () => {
    const validPdpPageConfigs: PdpPageConfigs = {
      type_url: TYPE_URLS.pdpPageConfigs,
      value: { pdp_landing_page_image_index: 2, pdp_view_similar_index: 0 },
    };

    expect(TYPE_URLS.pdpPageConfigs).not.toBe(TYPE_URLS.pageConfigs);
    expect(isPdpPageConfigs(validPdpPageConfigs)).toBe(true);
    // The PDP capture carries both (pdp.md:319-320); each guard must reject the other's card.
    expect(isPageConfigs(validPdpPageConfigs as never)).toBe(false);
    expect(isPdpPageConfigs(validPageConfigs as never)).toBe(false);

    const extracted = extractPageChrome({
      cards: [],
      configs: {
        PAGE: { config_info: [{ card: validPageConfigs }, { card: validPdpPageConfigs }] },
      },
    });

    expect(extracted.pageConfigs).toEqual([validPageConfigs]);
    expect(extracted.pdpPageConfigs).toEqual([validPdpPageConfigs]);
  });

  test('PdpPageConfigs rejects non-index values rather than coercing them', () => {
    const accepts = (value: unknown) =>
      isPdpPageConfigs({ type_url: TYPE_URLS.pdpPageConfigs, value } as never);

    expect(accepts({ pdp_landing_page_image_index: -1 })).toBe(false);
    expect(accepts({ pdp_view_similar_index: 1.5 })).toBe(false);
    expect(accepts({ pdp_landing_page_image_index: '2' })).toBe(false);
    // Both fields are optional on the wire; absent is valid, and must stay distinguishable from 0.
    expect(accepts({})).toBe(true);
    expect(accepts({ pdp_landing_page_image_index: 0 })).toBe(true);
  });

  test('resolveServerIndex degrades to null out of range instead of substituting a constant', () => {
    expect(resolveServerIndex(2, 5)).toBe(2);
    expect(resolveServerIndex(0, 1)).toBe(0);
    // Out of bounds, absent, and empty-collection all degrade — never to 0, which would be a
    // client-side default standing in for a server decision.
    expect(resolveServerIndex(5, 5)).toBeNull();
    expect(resolveServerIndex(9, 3)).toBeNull();
    expect(resolveServerIndex(undefined, 5)).toBeNull();
    expect(resolveServerIndex(0, 0)).toBeNull();
  });

  // Header (`swiggy.gandalf.widgets.v2.Header`) is nav-shell chrome, not a feed card. It arrives on
  // the evidenced `configs["HEADER"]` path (`renderers/header.md` §H) and is pulled out of the render
  // concern by the same walk as ToolBar/PageConfigs — dispatch keyed by server `type_url`, never a
  // screen id (`renderers/header.md` §I).
  test('extracts Header from the configs bucket and the card list, keyed only by type_url', () => {
    const header: Header = {
      type_url: TYPE_URLS.header,
      value: { title: 'Wishlist', subtitle: '3 items', is_back_navigation: true },
    };
    const extracted = extractPageChrome({
      cards: [{ card: { type_url: TYPE_URLS.label, value: { text: 'visual' } } }],
      configs: { HEADER: { config_info: [{ card: header }] } },
    });
    expect(extracted.headers).toEqual([header]);

    const fromCards = extractPageChrome({ cards: [{ card: header }], configs: {} });
    expect(fromCards.headers).toEqual([header]);
  });

  test('partitions every top-level chrome type out of renderable cards without reordering body cards', () => {
    const header: Header = { type_url: TYPE_URLS.header, value: { title: 'Server header' } };
    const pdpConfigs: PdpPageConfigs = {
      type_url: TYPE_URLS.pdpPageConfigs,
      value: { pdp_landing_page_image_index: 0 },
    };
    const firstBody = { card: { type_url: TYPE_URLS.label, value: { text: 'First body card' } } };
    const secondBody = { card: { type_url: TYPE_URLS.label, value: { text: 'Second body card' } } };
    const bottomBar: BottomBar = {
      type_url: TYPE_URLS.bottomBar,
      value: {
        options: [
          {
            id: 'home',
            title: 'Home',
            cta: { link: '/', text: 'Home', type: 'deeplink' },
          },
        ],
      },
    };

    const extracted = extractPageChrome({
      cards: [
        firstBody,
        { card: header },
        { card: validToolBar },
        { card: validPageConfigs },
        { card: pdpConfigs },
        { card: bottomBar },
        secondBody,
      ],
      configs: { HEADER: { config_info: [{ card: header }] } },
    });

    expect(extracted.contentCards).toEqual([firstBody, secondBody]);
    expect(extracted.headers).toEqual([header, header]);
    expect(extracted.toolBars).toEqual([validToolBar]);
    expect(extracted.pageConfigs).toEqual([validPageConfigs]);
    expect(extracted.pdpPageConfigs).toEqual([pdpConfigs]);
    expect(extracted.bottomBars).toEqual([bottomBar]);
  });

  test('BottomBar validates its exact option boundary and degrades malformed cards', () => {
    const valid: BottomBar = {
      type_url: TYPE_URLS.bottomBar,
      value: {
        options: [
          {
            type: 'TYPE_FLICKER',
            id: 'daily-picks',
            title: 'Daily picks',
            cta: {
              link: '/category/dry-fruits-seeds-mix',
              text: 'Daily picks',
              type: 'deeplink',
            },
            accessibility: {
              alt_text: 'Daily picks',
              alt_text_cta: 'Open Daily picks',
            },
            selected_asset_id: '/media/motion/daily-picks.json',
            asset_media_type: 'CREATIVE_TYPE_LOTTE',
          },
        ],
        orientation: 'LAYOUT_ORIENTATION_HORIZONTAL',
      },
    };

    expect(isBottomBar(valid)).toBe(true);
    expect(isBottomBar({
      ...valid,
      value: {
        ...valid.value,
        options: [{ ...valid.value.options![0], cta: { link: 7 } }],
      },
    } as never)).toBe(false);
    expect(isBottomBar({
      ...valid,
      value: {
        ...valid.value,
        options: [{ ...valid.value.options![0], selected_lotte_style: 'repeat' }],
      },
    } as never)).toBe(false);
    expect(isBottomBar({
      type_url: TYPE_URLS.pathway,
      value: valid.value,
    } as never)).toBe(false);
    expect(isBottomBar({
      type_url: TYPE_URLS.bottomBar,
      value: [],
    } as never)).toBe(false);
    expect(isBottomBar({
      ...valid,
      value: {
        ...valid.value,
        options: [{
          ...valid.value.options![0],
          items: [{ title: 7 }],
        }],
      },
    } as never)).toBe(false);
    expect(isBottomBar({
      ...valid,
      value: { ...valid.value, options: [[]] },
    } as never)).toBe(false);
    expect(isBottomBar({
      ...valid,
      value: {
        ...valid.value,
        options: [{
          ...valid.value.options![0],
          items: [[]],
        }],
      },
    } as never)).toBe(false);
    expect(isBottomBar({
      ...valid,
      value: {
        ...valid.value,
        options: [{
          ...valid.value.options![0],
          cta: [],
        }],
      },
    } as never)).toBe(false);
    expect(isBottomBar({
      ...valid,
      value: {
        ...valid.value,
        options: [{
          ...valid.value.options![0],
          analytics: [],
        }],
      },
    } as never)).toBe(false);
    expect(isBottomBar({
      ...valid,
      value: {
        ...valid.value,
        options: [{
          ...valid.value.options![0],
          layout: [],
        }],
      },
    } as never)).toBe(false);
    expect(isBottomBar({
      ...valid,
      value: {
        ...valid.value,
        container_style: [],
      },
    } as never)).toBe(false);
  });

  test('isHeader accepts the narrow nav fields and rejects the swiggy.im.v1 namesake / bad shapes', () => {
    expect(isHeader({ type_url: TYPE_URLS.header, value: {} })).toBe(true);
    expect(
      isHeader({ type_url: TYPE_URLS.header, value: { title: 'X', visibility: true, hide_header: false } }),
    ).toBe(true);
    // Wrong type_url (the seven-way `Header` collision) and wrong field types must not pass.
    expect(isHeader({ type_url: 'type.googleapis.com/swiggy.im.v1.Header', value: {} } as never)).toBe(false);
    expect(isHeader({ type_url: TYPE_URLS.header, value: { title: 7 } } as never)).toBe(false);
    expect(isHeader({ type_url: TYPE_URLS.header, value: { is_back_navigation: 'yes' } } as never)).toBe(false);
  });
});
