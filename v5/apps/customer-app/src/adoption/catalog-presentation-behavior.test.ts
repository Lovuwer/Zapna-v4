import assert from 'node:assert/strict';
import { mock, test } from 'node:test';
import React from 'react';
import TestRenderer, { act, type ReactTestRenderer } from 'react-test-renderer';
import type { Product } from '../api/types.ts';

type HostProps = React.PropsWithChildren<Record<string, unknown>>;
const host = (name: string) => React.forwardRef<unknown, HostProps>(
  ({ children, ...props }, ref) => React.createElement(name, { ...props, ref }, children),
);
class TestExpoEventEmitter {
  addListener() { return { remove: () => undefined }; }
  removeAllListeners() {}
  emit() {}
}
const testGlobals = globalThis as typeof globalThis & {
  IS_REACT_ACT_ENVIRONMENT: boolean;
  __DEV__: boolean;
  expo: Record<string, unknown>;
  React: typeof React;
};
testGlobals.IS_REACT_ACT_ENVIRONMENT = true;
testGlobals.__DEV__ = false;
testGlobals.React = React;
testGlobals.expo = {
  EventEmitter: TestExpoEventEmitter,
  NativeModule: TestExpoEventEmitter,
  SharedObject: TestExpoEventEmitter,
  SharedRef: TestExpoEventEmitter,
  modules: {},
  uuidv4: () => '00000000-0000-4000-8000-000000000000',
  uuidv5: () => '00000000-0000-5000-8000-000000000000',
  getViewConfig: () => ({}),
  reloadAppAsync: async () => undefined,
  installOnUIRuntime: () => undefined,
  expoModulesCoreVersion: undefined,
  cacheDir: undefined,
  documentsDir: undefined,
};

const animationBuilder = {
  duration: () => animationBuilder,
  easing: () => animationBuilder,
  delay: () => animationBuilder,
};
const AnimatedView = host('AnimatedView');
const ExpoImage = host('ExpoImage');

mock.module('react-native', {
  namedExports: {
    BackHandler: { addEventListener: () => ({ remove: () => undefined }) },
    Dimensions: { get: () => ({ width: 1080, height: 2340 }) },
    Platform: {
      OS: 'web',
      select: <T>(values: { web?: T; default?: T }) => values.web ?? values.default,
    },
    NativeModules: {},
    TurboModuleRegistry: { get: () => null },
    NativeEventEmitter: class {
      addListener() { return { remove: () => undefined }; }
      listenerCount() { return 0; }
      listeners() { return []; }
      removeAllListeners() {}
      emit() {}
    },
    UIManager: { getViewManagerConfig: () => null },
    findNodeHandle: () => null,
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
    runOnJS: <T extends (...args: never[]) => unknown>(fn: T) => fn,
    useAnimatedReaction: () => undefined,
    useAnimatedStyle: (factory: () => unknown) => factory(),
    useReducedMotion: () => false,
    useSharedValue: <T>(value: T) => ({ value }),
    withTiming: <T>(value: T) => value,
  },
});

mock.module('react-native-safe-area-context', {
  namedExports: { useSafeAreaInsets: () => ({ top: 0, bottom: 0, left: 0, right: 0 }) },
});
mock.module('expo-router', {
  namedExports: {
    usePathname: () => '/home',
    useRouter: () => ({ push: () => undefined }),
  },
});
mock.module('expo-linear-gradient', {
  namedExports: { LinearGradient: host('LinearGradient') },
});
mock.module('@expo/vector-icons', {
  namedExports: { Ionicons: Object.assign(host('Ionicons'), { glyphMap: {} }) },
});
mock.module('expo-image', {
  namedExports: { Image: ExpoImage },
});

type FlatListMockProps = Record<string, unknown> & {
  data?: readonly unknown[];
  keyExtractor?: (item: unknown, index: number) => string;
  renderItem?: (input: { item: unknown; index: number }) => React.ReactNode;
};
mock.module('react-native-gesture-handler', {
  namedExports: {
    FlatList: ({ data = [], keyExtractor, renderItem, ...props }: FlatListMockProps) => React.createElement(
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

const BottomSheetModal = React.forwardRef<
  Readonly<{ dismiss(): void; snapToIndex(index: number): void }>,
  HostProps
>(({ children, ...props }, ref) => {
  React.useImperativeHandle(ref, () => ({
    dismiss: () => undefined,
    snapToIndex: () => undefined,
  }));
  return React.createElement('BottomSheetModal', props, children);
});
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

const { ProductCard } = await import('../components/product/ProductCard.tsx');
const { ProductSheet } = await import('../components/product/ProductSheet.tsx');
const { VariantOptionCards } = await import('../components/product/VariantOptionCards.tsx');
const { useCart } = await import('../store/cart.ts');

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

test('out-of-stock Store Listings render unavailable and cannot be selected', async () => {
  const selected: string[] = [];
  let renderer!: ReactTestRenderer;
  await act(async () => {
    renderer = TestRenderer.create(React.createElement(VariantOptionCards, {
      variants: mixedMilk.variants,
      selectedId: 'listing:milk:500ml',
      onSelect: (id: string) => selected.push(id),
    }));
  });
  const soldOut = renderer.root.find((node) => node.props.accessibilityLabel === 'Variant 1 L');
  assert.equal(soldOut.props.disabled, true);
  assert.deepEqual(soldOut.props.accessibilityState, { selected: false, disabled: true });
  assert.match(JSON.stringify(renderer.toJSON()), /Sold out/);
  assert.equal(soldOut.props.onPress, undefined);
  assert.deepEqual(selected, []);
  await act(async () => renderer.unmount());
});

test('image-less sold-out Product renders an honest PDP placeholder and no ADD action', async () => {
  const product: Product = {
    ...mixedMilk,
    soldOut: true,
    variants: [{ ...mixedMilk.variants[1]!, id: 'listing:milk:sold-out' }],
  };
  let renderer!: ReactTestRenderer;
  await act(async () => {
    renderer = TestRenderer.create(React.createElement(ProductSheet, {
      product,
      initialIndex: 1,
      onClose: () => undefined,
    }));
  });
  const artwork = renderer.root.findAll(
    (node) => node.type === 'View' &&
      node.props.accessibilityLabel === 'Milk' &&
      node.props.accessibilityElementsHidden === true,
  );
  assert.equal(artwork.length, 1);
  assert.equal(artwork[0]!.findAll((node) => node.type === 'ExpoImage').length, 0);
  assert.ok(renderer.root.findAll((node) => node.props.accessibilityLabel === 'Sold out').length > 0);
  assert.equal(
    renderer.root.findAll((node) => node.type === 'Pressable' && node.props.accessibilityLabel === 'Add Milk').length,
    0,
  );
  assert.ok(JSON.stringify(renderer.toJSON()).includes('₹52'));
  assert.ok(JSON.stringify(renderer.toJSON()).includes('₹55'));
  await act(async () => renderer.unmount());
});

test('mixed-stock ProductSheet keeps the unavailable listing unselectable and ADD targets the exact live listing', async () => {
  useCart.getState().clear();
  let renderer!: ReactTestRenderer;
  await act(async () => {
    renderer = TestRenderer.create(React.createElement(ProductSheet, {
      product: mixedMilk,
      initialIndex: 0,
      onClose: () => undefined,
    }));
  });
  const unavailable = renderer.root.findAll(
    (node) => node.type === 'Pressable' && node.props.accessibilityLabel === 'Variant 1 L',
  );
  assert.ok(unavailable.length > 0);
  for (const node of unavailable) {
    assert.equal(node.props.disabled, true);
    assert.equal(node.props.onPress, undefined);
  }
  const addButtons = renderer.root.findAll(
    (node) => node.type === 'Pressable' && node.props.accessibilityLabel === 'Add Milk',
  );
  assert.ok(addButtons.length > 0);
  await act(async () => addButtons[0]!.props.onPress());
  assert.equal(useCart.getState().lines[0]?.productId, 'product:milk');
  assert.equal(useCart.getState().lines[0]?.variantId, 'listing:milk:500ml');
  assert.equal(useCart.getState().mutation?.productId, 'product:milk');
  assert.equal(useCart.getState().mutation?.variantId, 'listing:milk:500ml');
  await act(async () => renderer.unmount());
  useCart.getState().clear();
});

const publishedPayload = process.env.ZAPNA_ISSUE98_PUBLISHED_PRODUCT
  ? JSON.parse(process.env.ZAPNA_ISSUE98_PUBLISHED_PRODUCT) as {
      listingProduct: Product;
      pdpProduct: Product;
      expectedListingId: string;
    }
  : null;

if (publishedPayload) {
  test('the published Product reaches the rendered Customer listing and PDP with exact sellable identity', async () => {
    const { listingProduct, pdpProduct, expectedListingId } = publishedPayload;
    assert.equal(listingProduct.id, pdpProduct.id);
    const expectedVariant = pdpProduct.variants.find((entry) => entry.id === expectedListingId);
    assert.ok(expectedVariant);
    assert.ok(expectedVariant.displayPrice);
    assert.equal(expectedVariant.inStock, true);

    useCart.getState().clear();
    let cardRenderer!: ReactTestRenderer;
    await act(async () => {
      cardRenderer = TestRenderer.create(React.createElement(ProductCard, { product: listingProduct }));
    });
    const cardJson = JSON.stringify(cardRenderer.toJSON());
    const listingDefaultVariant = listingProduct.variants[0];
    assert.ok(listingDefaultVariant);
    assert.ok(listingDefaultVariant.displayPrice);
    assert.ok(cardJson.includes(listingProduct.name));
    assert.ok(cardJson.includes(listingDefaultVariant.displayPrice));
    const cardAdd = cardRenderer.root.findAll(
      (node) => node.type === 'Pressable' && node.props.accessibilityLabel === `Add ${listingProduct.name}`,
    );
    assert.ok(cardAdd.length > 0);
    await act(async () => cardAdd[0]!.props.onPress());
    assert.equal(useCart.getState().lines[0]?.productId, listingProduct.id);
    assert.equal(useCart.getState().lines[0]?.variantId, listingDefaultVariant.id);
    await act(async () => cardRenderer.unmount());

    useCart.getState().clear();
    let sheetRenderer!: ReactTestRenderer;
    await act(async () => {
      sheetRenderer = TestRenderer.create(React.createElement(ProductSheet, {
        product: pdpProduct,
        initialIndex: 0,
        onClose: () => undefined,
      }));
    });
    const targetOptions = sheetRenderer.root.findAll(
      (node) => node.type === 'Pressable' && node.props.accessibilityLabel === `Variant ${expectedVariant.label}`,
    );
    assert.ok(targetOptions.length > 0);
    if (expectedVariant.id !== pdpProduct.variants[0]!.id) {
      const selectable = targetOptions.find((node) => typeof node.props.onPress === 'function');
      assert.ok(selectable);
      await act(async () => selectable.props.onPress());
    }
    const sheetJson = JSON.stringify(sheetRenderer.toJSON());
    assert.ok(sheetJson.includes(pdpProduct.name));
    assert.ok(sheetJson.includes(expectedVariant.displayPrice));
    if (expectedVariant.displayOriginalPrice) assert.ok(sheetJson.includes(expectedVariant.displayOriginalPrice));
    const artwork = sheetRenderer.root.findAll(
      (node) => node.type === 'View' &&
        node.props.accessibilityLabel === pdpProduct.name &&
        node.props.accessibilityElementsHidden === true,
    );
    assert.ok(artwork.length > 0);
    if (pdpProduct.images.length === 0) {
      assert.equal(
        artwork.flatMap((node) => node.findAll((child) => child.type === 'ExpoImage')).length,
        0,
      );
    }
    const sheetAdd = sheetRenderer.root.findAll(
      (node) => node.type === 'Pressable' && node.props.accessibilityLabel === `Add ${pdpProduct.name}`,
    );
    assert.ok(sheetAdd.length > 0);
    await act(async () => sheetAdd[0]!.props.onPress());
    assert.equal(useCart.getState().lines[0]?.productId, pdpProduct.id);
    assert.equal(useCart.getState().lines[0]?.variantId, expectedListingId);
    assert.equal(useCart.getState().mutation?.productId, pdpProduct.id);
    assert.equal(useCart.getState().mutation?.variantId, expectedListingId);
    await act(async () => sheetRenderer.unmount());
    useCart.getState().clear();
  });
}
