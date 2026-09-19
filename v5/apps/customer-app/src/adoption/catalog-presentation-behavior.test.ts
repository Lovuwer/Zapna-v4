import assert from 'node:assert/strict';
import { after, mock, test } from 'node:test';
import React, { useImperativeHandle } from 'react';
import TestRenderer, { act } from 'react-test-renderer';
import type { Product } from '../api/types';

const host = (name: string) => React.forwardRef<unknown, Record<string, unknown>>(
  ({ children, ...props }, ref) => React.createElement(name, { ...props, ref }, children),
);

(globalThis as typeof globalThis & { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const animationBuilder = {
  duration: () => animationBuilder,
  easing: () => animationBuilder,
  delay: () => animationBuilder,
};

const AnimatedView = host('AnimatedView');
const ExpoImage = host('ExpoImage');

mock.module('react-native', {
  namedExports: {
    BackHandler: {
      addEventListener: () => ({ remove: () => undefined }),
    },
    Dimensions: {
      get: () => ({ width: 1080, height: 2340 }),
    },
    Platform: { OS: 'web' },
    Pressable: host('Pressable'),
    Text: host('Text'),
    View: host('View'),
    StyleSheet: {
      absoluteFill: {},
      create: <T>(styles: T) => styles,
      flatten: (style: unknown) => style ?? null,
    },
  },
});

mock.module('react-native-reanimated', {
  defaultExport: {
    View: AnimatedView,
    createAnimatedComponent: <T>(component: T) => component,
  },
  namedExports: {
    cancelAnimation: () => undefined,
    Easing: {
      ease: 'ease',
      sin: 'sin',
      inOut: (value: unknown) => value,
      out: (value: unknown) => value,
    },
    FadeIn: animationBuilder,
    FadeOut: animationBuilder,
    LinearTransition: animationBuilder,
    runOnJS: <T>(fn: T) => fn,
    useAnimatedReaction: () => undefined,
    useAnimatedStyle: (factory: () => unknown) => factory(),
    useReducedMotion: () => false,
    useSharedValue: <T>(value: T) => ({ value }),
    withTiming: <T>(value: T) => value,
  },
});

mock.module('react-native-safe-area-context', {
  namedExports: {
    useSafeAreaInsets: () => ({ top: 0, bottom: 0, left: 0, right: 0 }),
  },
});

mock.module('expo-router', {
  namedExports: {
    usePathname: () => '/home',
    useRouter: () => ({ push: () => undefined }),
  },
});

mock.module('expo-linear-gradient', {
  namedExports: {
    LinearGradient: host('LinearGradient'),
  },
});

const Ionicons = Object.assign(host('Ionicons'), { glyphMap: {} });
mock.module('@expo/vector-icons', {
  namedExports: { Ionicons },
});

mock.module('expo-image', {
  namedExports: { Image: ExpoImage },
});

mock.module('react-native-gesture-handler', {
  namedExports: {
    FlatList: ({ data = [], renderItem, keyExtractor, ...props }: {
      data?: readonly unknown[];
      renderItem?: (input: { item: unknown; index: number }) => React.ReactNode;
      keyExtractor?: (item: unknown, index: number) => string;
      [key: string]: unknown;
    }) => React.createElement(
      'FlatList',
      props,
      data.map((item, index) => React.createElement(
        React.Fragment,
        { key: keyExtractor?.(item, index) ?? index },
        renderItem?.({ item, index }),
      )),
    ),
  },
});

const BottomSheetModal = React.forwardRef<Record<string, () => void>, Record<string, unknown>>(
  ({ children, ...props }, ref) => {
    useImperativeHandle(ref, () => ({
      dismiss: () => undefined,
      snapToIndex: () => undefined,
    }));
    return React.createElement('BottomSheetModal', props, children);
  },
);

mock.module('@gorhom/bottom-sheet', {
  namedExports: {
    BottomSheetBackdrop: host('BottomSheetBackdrop'),
    BottomSheetModal,
    BottomSheetScrollView: host('BottomSheetScrollView'),
    useBottomSheetTimingConfigs: (value: unknown) => value,
  },
});

mock.module('expo-haptics', {
  namedExports: {
    performAndroidHapticsAsync: async () => undefined,
    impactAsync: async () => undefined,
    selectionAsync: async () => undefined,
    notificationAsync: async () => undefined,
    AndroidHaptics: { Text_Handle_Move: 'Text_Handle_Move', Clock_Tick: 'Clock_Tick' },
    ImpactFeedbackStyle: { Light: 'Light', Medium: 'Medium' },
    NotificationFeedbackType: { Success: 'Success', Error: 'Error' },
  },
});

const [{ ProductSheet }, { useCart }] = await Promise.all([
  import('../components/product/ProductSheet.tsx'),
  import('../store/cart.ts'),
]);

const mixedMilk: Product = {
  id: 'product:milk',
  name: 'Milk',
  images: [],
  categoryId: 'dairy-breakfast',
  subcategoryId: 'milk',
  etaMins: 0,
  soldOut: false,
  variants: [
    {
      id: 'listing:milk:500ml',
      label: '500 ml',
      price: 2800,
      mrp: 3000,
      displayPrice: '₹28',
      displayOriginalPrice: '₹30',
      displayDiscount: '7% OFF',
      unitLabel: '500 ml',
      inStock: true,
    },
    {
      id: 'listing:milk:1l',
      label: '1 L',
      price: 5200,
      mrp: 5500,
      displayPrice: '₹52',
      displayOriginalPrice: '₹55',
      displayDiscount: '5% OFF',
      unitLabel: '1 L',
      inStock: false,
    },
  ],
};

test('image-less sold-out Product renders an honest PDP placeholder and no ADD action', async () => {
  const product: Product = {
    ...mixedMilk,
    soldOut: true,
    variants: [{ ...mixedMilk.variants[1]!, id: 'listing:milk:sold-out' }],
  };
  let renderer: TestRenderer.ReactTestRenderer;
  await act(async () => {
    renderer = TestRenderer.create(
      React.createElement(ProductSheet, { product, initialIndex: 1, onClose: () => undefined }),
    );
  });

  const artwork = renderer!.root.findAll(
    (node) => node.type === 'View' &&
      node.props.accessibilityLabel === 'Milk' &&
      node.props.accessibilityElementsHidden === true,
  );
  assert.equal(artwork.length, 1);
  assert.equal(artwork[0]!.findAll((node) => node.type === 'ExpoImage').length, 0);
  assert.ok(renderer!.root.findAll((node) => node.props.accessibilityLabel === 'Sold out').length > 0);
  assert.equal(
    renderer!.root.findAll(
      (node) => node.type === 'Pressable' && node.props.accessibilityLabel === 'Add Milk',
    ).length,
    0,
  );
  assert.match(JSON.stringify(renderer!.toJSON()), /₹52/);
  assert.match(JSON.stringify(renderer!.toJSON()), /₹55/);

  await act(async () => renderer!.unmount());
});

test('mixed-stock ProductSheet keeps the unavailable listing unselectable and ADD targets the exact live listing', async () => {
  useCart.getState().clear();
  let renderer: TestRenderer.ReactTestRenderer;
  await act(async () => {
    renderer = TestRenderer.create(
      React.createElement(ProductSheet, {
        product: mixedMilk,
        initialIndex: 0,
        onClose: () => undefined,
      }),
    );
  });

  const unavailable = renderer!.root.findAll(
    (node) => node.type === 'Pressable' && node.props.accessibilityLabel === 'Variant 1 L',
  );
  assert.ok(unavailable.length > 0);
  for (const node of unavailable) {
    assert.equal(node.props.disabled, true);
    assert.equal(node.props.onPress, undefined);
    assert.deepEqual(node.props.accessibilityState, { selected: false, disabled: true });
  }

  const addButtons = renderer!.root.findAll(
    (node) => node.type === 'Pressable' && node.props.accessibilityLabel === 'Add Milk',
  );
  assert.ok(addButtons.length > 0);
  await act(async () => addButtons[0]!.props.onPress());
  assert.equal(useCart.getState().lines[0]?.productId, 'product:milk');
  assert.equal(useCart.getState().lines[0]?.variantId, 'listing:milk:500ml');
  assert.equal(useCart.getState().mutation?.productId, 'product:milk');
  assert.equal(useCart.getState().mutation?.variantId, 'listing:milk:500ml');

  await act(async () => renderer!.unmount());
  useCart.getState().clear();
});

after(() => {
  useCart.getState().clear();
  mock.restoreAll();
});
