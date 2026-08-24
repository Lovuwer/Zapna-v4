import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { isValidElement, type ReactNode } from 'react';
import { expect, mock, test } from 'bun:test';
import { resolveCartOffer } from '../../../../server/offer';

const stripSource = readFileSync(join(import.meta.dir, '../FreeDeliveryStrip.tsx'), 'utf8');

// Union stubs — bun's mock.module registry is global and the first registration fixes the
// module's exports for the whole run, so these carry what
// `onboarding/__tests__/OtpCodeField.test.tsx` needs too. Same note as
// `feed/__tests__/ServerHeader.test.ts`.
mock.module('react-native', () => ({
  FlatList: 'FlatList',
  Pressable: 'Pressable',
  StyleSheet: {
    absoluteFillObject: {},
    create: <T,>(styles: T) => styles,
    flatten: (style: unknown) => style ?? null,
  },
  Text: 'Text',
  TextInput: 'TextInput',
  View: 'View',
  useWindowDimensions: () => ({ width: 360 }),
}));
mock.module('expo-linear-gradient', () => ({ LinearGradient: 'LinearGradient' }));
mock.module('react-native-reanimated', () => ({
  default: { Text: 'AnimatedText', View: 'AnimatedView' },
  FadeIn: { duration: () => undefined },
  cancelAnimation: () => undefined,
  useAnimatedStyle: (factory: () => unknown) => factory(),
  useReducedMotion: () => false,
  useSharedValue: (value: number) => ({ value }),
  withRepeat: (value: number) => value,
  withSpring: (value: number) => value,
  withTiming: (value: number) => value,
}));

function renderedText(node: ReactNode): string {
  if (typeof node === 'string') return node;
  if (Array.isArray(node)) return node.map(renderedText).join('');
  if (isValidElement<{ children?: ReactNode }>(node)) return renderedText(node.props.children);
  return '';
}

test('the empty-cart strip renders its server title verbatim without client money work', async () => {
  const { FreeDeliveryStrip } = await import('../FreeDeliveryStrip');
  const title = resolveCartOffer(0, 0).emptyCartTitle;

  expect(title).toEqual({
    text: 'FREE DELIVERY on orders above ₹99',
    colorRole: 'nudgeText',
  });
  expect(
    renderedText(FreeDeliveryStrip({ bottom: 0, reducedMotion: true, title }))
  ).toBe(title.text);
  expect(stripSource).toContain('accessibilityLabel={title.text}');
  expect(stripSource).toContain('>{title.text}</Text>');
  expect(stripSource).not.toContain('APP_CONFIG');
  expect(stripSource).not.toMatch(
    /Math\.(?:ceil|floor|round)|Intl\.NumberFormat|toFixed|toLocaleString|formatCurrency/
  );
});
