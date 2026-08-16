import { describe, expect, mock, test } from 'bun:test';
import type { ReactNode } from 'react';
import {
  TYPE_URLS,
  isInfoCard,
  isMarkerCard,
  isTabularCard,
  type Any,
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

// The real illustration registry, not a stub: what matters is that an identity it does not own —
// including any captured vendor URL — resolves to nothing.
const {
  DETAIL_CARD_RENDERERS,
  InfoCardRenderer,
  MarkerCardRenderer,
  TabularCardRenderer,
  markerIconId,
  tabularSections,
} = await import('../detail');

const OWNED_ILLUSTRATION = 'empty-wishlist';

const rendererContext = { layout: null, header: null, analytics: null };

const infoCard: Any = {
  type_url: TYPE_URLS.infoCard,
  value: {
    title: 'Storage',
    description: 'Keep  double  spaces exactly as the server wrote them.',
    expand: false,
    additional_info: [{ title: 'Shelf life', description: '  9 months  ' }],
    styling: { title_font_name: 'FONT_NAME_HEADER_H3_BOLD' },
  },
};

const markerCard: Any = {
  type_url: TYPE_URLS.markerCard,
  value: {
    item_style: {
      width: {
        type: 'TYPE_RELATIVE',
        value_: 0.5,
        reference: 'RELATIVE_DIMENSION_REFERENCE_CONTAINER_WIDTH',
      },
    },
    markers: [
      { selected_icon: OWNED_ILLUSTRATION, text: 'Marker one', subtext: 'Sub one' },
      { unselected_icon: 'https://media.example.test/vendor-marker.png', text: 'Marker two' },
    ],
  },
};

const tabularCard: Any = {
  type_url: TYPE_URLS.tabularCard,
  value: {
    title: 'Product details',
    expand: true,
    content: {
      Nutrition: { line_items: [{ title: 'Energy', description: '250 kcal' }] },
      Empty: { line_items: [] },
      Manufacturer: { line_items: [{ title: 'Packed by', description: 'Server string' }] },
    },
  },
};

describe('the three PDP detail guards', () => {
  test('each accepts its own card and rejects the other two', () => {
    expect(isInfoCard(infoCard)).toBe(true);
    expect(isMarkerCard(markerCard)).toBe(true);
    expect(isTabularCard(tabularCard)).toBe(true);

    for (const [guard, own] of [
      [isInfoCard, infoCard],
      [isMarkerCard, markerCard],
      [isTabularCard, tabularCard],
    ] as const) {
      for (const other of [infoCard, markerCard, tabularCard]) {
        if (other !== own) expect(guard(other)).toBe(false);
      }
    }
  });

  test('InfoCard validates its own recursion, so a malformed nested card fails the parent', () => {
    expect(
      isInfoCard({
        type_url: TYPE_URLS.infoCard,
        value: { title: 'Outer', additional_info: [{ title: 'ok' }, { title: 42 }] },
      })
    ).toBe(false);
  });

  test('a MarkerCard with a non-array markers field is rejected', () => {
    expect(isMarkerCard({ type_url: TYPE_URLS.markerCard, value: { markers: null } })).toBe(false);
  });

  test('TabularCard rejects a content group whose line items are not line items', () => {
    expect(
      isTabularCard({
        type_url: TYPE_URLS.tabularCard,
        value: { content: { Nutrition: { line_items: [{ title: { nested: true } }] } } },
      })
    ).toBe(false);
  });
});

test('tabularSections keeps the server key order and drops groups with no rows', () => {
  expect(tabularSections(tabularCard.value as never).map(({ key }) => key)).toEqual([
    'Nutrition',
    'Manufacturer',
  ]);
  // No content at all is not an empty table with a heading — it is no table.
  expect(tabularSections({ title: 'Details' })).toEqual([]);
});

describe('markerIconId', () => {
  test('prefers the selected identity when the registry owns it', () => {
    expect(markerIconId({ selected_icon: OWNED_ILLUSTRATION, unselected_icon: 'other' })).toBe(
      OWNED_ILLUSTRATION
    );
  });

  test('falls back to the unselected identity, and to nothing when neither is owned', () => {
    expect(markerIconId({ selected_icon: 'unowned', unselected_icon: OWNED_ILLUSTRATION })).toBe(
      OWNED_ILLUSTRATION
    );
    // A captured vendor URL is not artwork we own, so the row renders text-only.
    expect(
      markerIconId({ unselected_icon: 'https://media.example.test/vendor-marker.png' })
    ).toBeUndefined();
    expect(markerIconId({ text: 'no art' })).toBeUndefined();
  });
});

test('MarkerCardRenderer sizes rows from item_style and drops a card it cannot decode', () => {
  const rendered = MarkerCardRenderer({ ...rendererContext, card: markerCard }) as {
    props: { children: { props: { width: number | undefined } }[] };
  };
  // 0.5 × (360 − 2 × 16 feed edge) = 164. A full-width resolution passes `undefined` instead, so an
  // unsized card never gets a hard width written into its style.
  expect(rendered.props.children[0]?.props.width).toBe(164);

  expect(MarkerCardRenderer({ ...rendererContext, card: tabularCard })).toBeNull();
});

test('every detail type_url dispatches to its own renderer', () => {
  // The map itself, because nothing may import `registry.tsx` under bun — it pulls the whole
  // component tree, and the react-native mock these renderer tests need is process-global.
  expect(DETAIL_CARD_RENDERERS[TYPE_URLS.infoCard]).toBe(InfoCardRenderer);
  expect(DETAIL_CARD_RENDERERS[TYPE_URLS.markerCard]).toBe(MarkerCardRenderer);
  expect(DETAIL_CARD_RENDERERS[TYPE_URLS.tabularCard]).toBe(TabularCardRenderer);
});
