import { describe, expect, mock, test } from 'bun:test';
import type { ReactNode } from 'react';
import type { Any } from '../../../../../server/envelope';
import {
  TYPE_URLS,
  isNoItemWidget,
  isOOSItemCollectionCard,
  isOffersCard,
  isStressComms,
} from '../../../../../server/envelope';

const NativeComponent = ({ children }: { children?: ReactNode }) => children ?? null;

mock.module('react-native', () => ({
  FlatList: NativeComponent,
  Pressable: NativeComponent,
  StyleSheet: { create: <T,>(styles: T) => styles },
  Text: NativeComponent,
  View: NativeComponent,
  useWindowDimensions: () => ({ width: 360 }),
}));
mock.module('expo-image', () => ({ Image: NativeComponent }));
mock.module('react-native-svg', () => ({
  default: NativeComponent,
  Circle: NativeComponent,
  Path: NativeComponent,
  Rect: NativeComponent,
}));
mock.module('../../../product/ProductRail', () => ({ ProductRail: NativeComponent }));

const {
  NoItemWidgetRenderer,
  OOSItemCollectionCardRenderer,
  OffersCardRenderer,
  StressCommsRenderer,
} = await import('../states');

const rendererContext = {
  layout: null,
  header: null,
  analytics: null,
};

const noItemCard: Any = {
  type_url: TYPE_URLS.noItemWidget,
  value: {
    title: '  Server empty title  ',
    description: 'Keep ₹199.00 exactly; do not normalize spacing.',
    cta: {
      link: 'zapna://server-authored-target',
      text: '  Server CTA  ',
      type: 'DEEPLINK',
    },
    image_id: 'https://media.example.test/server-empty-state.png',
  },
};

const oosCard: Any = {
  type_url: TYPE_URLS.oosItemCollectionCard,
  value: {
    title: '  Similar server items  ',
    action_text: '  View server action  ',
    background_image: '',
    items: {
      view_type: 'VIEW_TYPE_OIC_V4',
      items: [],
    },
    scrollable_item_count: 0,
    analytics: {},
    view_type: 'VIEW_TYPE_OIC_V4',
  },
};

const offerPanel = {
  type: 'OFFER_TYPE_COUPON',
  text: 'Save ₹17.35 — server display only',
  sub_text: '  Threshold ₹201.05  ',
  text_color: '',
  sub_text_color: '',
  offer_value: '  ₹17.35 server display field  ',
  icons: [],
  cta: {
    link: '',
    text: '  Apply server offer  ',
    type: 'DEEPLINK',
  },
};

const offersCard: Any = {
  type_url: TYPE_URLS.offersCard,
  value: {
    offer_panels: [offerPanel],
  },
};

const offerWithoutDisplayValueCard: Any = {
  type_url: TYPE_URLS.offersCard,
  value: {
    offer_panels: [
      {
        ...offerPanel,
        offer_value: undefined,
        additional_info: {
          text: 'Additional server terms',
          text_color: '',
          background_color: '',
        },
      },
    ],
  },
};

const stressCard: Any = {
  type_url: TYPE_URLS.stressComms,
  value: {
    text: '  Delivery may take 17–23 min; server authored.  ',
    text_color: '',
    icon_id: '',
    auto_close_time_in_seconds: 12,
    background_gradient_style: {
      colours: [],
      gradient_angle: 0,
      type: 'GRADIENT_TYPE_OVERALL',
      height: 0,
      width: 0,
    },
  },
};

describe('state widget type guards', () => {
  test('accept valid contracts and reject malformed values defensively', () => {
    expect(isNoItemWidget(noItemCard)).toBeTrue();
    expect(isOOSItemCollectionCard(oosCard)).toBeTrue();
    expect(isOffersCard(offersCard)).toBeTrue();
    expect(isStressComms(stressCard)).toBeTrue();

    expect(
      isNoItemWidget({
        ...noItemCard,
        value: { ...noItemCard.value as object, cta: 'not-an-object' },
      })
    ).toBeFalse();
    expect(
      isOOSItemCollectionCard({
        ...oosCard,
        value: {
          ...oosCard.value as object,
          items: { view_type: 'VIEW_TYPE_OIC_V4', items: 'not-an-array' },
        },
      })
    ).toBeFalse();
    expect(
      isOffersCard({
        ...offersCard,
        value: { offer_panels: [{ type: 3 }] },
      })
    ).toBeFalse();
    expect(
      isStressComms({
        ...stressCard,
        value: {
          ...stressCard.value as object,
          auto_close_time_in_seconds: '12',
        },
      })
    ).toBeFalse();
  });
});

describe('state widget renderers', () => {
  test('preserve all visible server copy verbatim', () => {
    const output = JSON.stringify([
      NoItemWidgetRenderer({ card: noItemCard, ...rendererContext }),
      OOSItemCollectionCardRenderer({ card: oosCard, ...rendererContext }),
      OffersCardRenderer({ card: offersCard, ...rendererContext }),
      StressCommsRenderer({ card: stressCard, ...rendererContext }),
    ]);

    expect(output).toContain('  Server empty title  ');
    expect(output).toContain('Keep ₹199.00 exactly; do not normalize spacing.');
    expect(output).toContain('  Server CTA  ');
    expect(output).toContain('  Similar server items  ');
    expect(output).toContain('  View server action  ');
    expect(output).toContain('Save ₹17.35 — server display only');
    expect(output).toContain('  Threshold ₹201.05  ');
    expect(output).toContain('  ₹17.35 server display field  ');
    expect(output).toContain('  Apply server offer  ');
    expect(output).toContain('  Delivery may take 17–23 min; server authored.  ');
  });

  test('omits a missing offer display value instead of computing or zero-filling it', () => {
    expect(isOffersCard(offerWithoutDisplayValueCard)).toBeTrue();

    const output = JSON.stringify(
      OffersCardRenderer({
        card: offerWithoutDisplayValueCard,
        ...rendererContext,
      })
    );

    expect(output).not.toContain('offer-value');
    expect(output).not.toContain('offer-additional-value');
    expect(output).not.toContain('₹0');
    expect(output).not.toContain('0%');
  });
});
