import { createElement } from 'react';
import { expect, mock, test } from 'bun:test';
import type * as Rntl from '@testing-library/react-native';

/**
 * F-096. `opacity: 0` prunes the OTP input and its labels from Android's accessibility tree.
 * This pins a non-zero native input that TalkBack can still reach while its autofill glyph layer
 * cannot render over the six decorative boxes.
 *
 * Bun cannot parse react-native's Flow entrypoint, so the host components are string stubs, the
 * same idiom `cart-pill/__tests__/FreeDeliveryStrip.test.ts` uses. RNTL extends the global
 * `expect` at import time; assigning bun's before the dynamic import is what `src/test/
 * rntl-preload.ts` does in the standalone runner.
 */
const flatten = (style: unknown): Record<string, unknown> =>
  Array.isArray(style)
    ? Object.assign({}, ...style.map(flatten))
    : ((style ?? {}) as Record<string, unknown>);

mock.module('react-native', () => ({
  StyleSheet: { absoluteFillObject: {}, create: <T,>(styles: T) => styles, flatten },
  TextInput: 'TextInput',
  View: 'View',
}));
mock.module('react-native-reanimated', () => ({
  default: { Text: 'Text', View: 'View' },
  cancelAnimation: () => undefined,
  useAnimatedStyle: (factory: () => unknown) => factory(),
  useReducedMotion: () => false,
  useSharedValue: (value: number) => ({ value }),
  withRepeat: (value: number) => value,
  withSpring: (value: number) => value,
  withTiming: (value: number) => value,
}));

(globalThis as typeof globalThis & { expect: typeof expect }).expect = expect;
const rntl = (await import(
  '@testing-library/react-native'
)) as unknown as typeof Rntl;
const { OtpCodeField } = await import('../OtpCodeField');

test('the OTP input stays accessible without exposing its native autofill glyph layer', async () => {
  const view = await rntl.render(
    createElement(OtpCodeField, { value: '12', onChangeText: () => undefined }),
  );

  const input = view.getByLabelText('Six digit verification code');
  expect(input.props.accessibilityValue).toEqual({ text: '2 of 6 digits entered' });
  expect(input.props.editable).not.toBe(false);

  // The defect, pinned: an invisible input must be transparent, not faded out.
  const style = flatten(input.props.style);
  // Non-zero opacity keeps Android accessibility from pruning the editable node while making
  // any platform-owned autofill glyph layer imperceptible.
  expect(style.opacity).toBe(0.001);
  expect(style.color).toBe('transparent');
  // Keep the native field full-size so Android can anchor its OTP autofill UI to the real target.
  // The native view itself is composited nearly transparent to prevent its glyph layer overlapping
  // the six visible digit boxes.
  expect(style.position).toBe('absolute');
  expect(style.top).toBe(0);
  expect(style.right).toBe(0);
  expect(style.bottom).toBe(0);
  expect(style.left).toBe(0);
  expect(style.width).toBeUndefined();
  expect(style.height).toBeUndefined();
  expect(input.props.caretHidden).toBe(true);
  expect(input.props.selectionColor).toBe('transparent');

  // …and it must not hide itself the way the six decorative boxes deliberately do.
  expect(input.props.accessibilityElementsHidden).toBeUndefined();
  expect(input.props.importantForAccessibility).toBeUndefined();
  expect(style.display).not.toBe('none');
});

test('the six digit boxes stay out of the tree so the input is announced once', async () => {
  const view = await rntl.render(
    createElement(OtpCodeField, { value: '', onChangeText: () => undefined }),
  );

  expect(view.getAllByLabelText('Six digit verification code')).toHaveLength(1);
  const [boxes] = (view.root?.children ?? []).filter(
    (child) => typeof child !== 'string'
  );
  expect(boxes?.props.accessibilityElementsHidden).toBe(true);
  expect(boxes?.props.importantForAccessibility).toBe('no-hide-descendants');
  expect(boxes?.props.pointerEvents).toBe('none');
});
