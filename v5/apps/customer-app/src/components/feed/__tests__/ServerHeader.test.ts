import { describe, expect, mock, test } from 'bun:test';

// The module under test is a .tsx renderer, so the native imports have to be stubbed before it
// loads — bun cannot parse react-native's Flow source. Same idiom as `widgets/__tests__/media.test.ts`.
const HostComponent = () => null;

mock.module('react-native', () => ({ Pressable: HostComponent, Text: HostComponent, View: HostComponent }));
mock.module('react-native-svg', () => ({ __esModule: true, default: HostComponent, Path: HostComponent }));
// Union stub — bun's mock.module registry is global; see the same note in widgets/__tests__/navigation.test.ts.
mock.module('expo-router', () => ({ Link: HostComponent, useRouter: () => ({ back: () => undefined }) }));
mock.module('react-native-safe-area-context', () => ({ useSafeAreaInsets: () => ({ top: 0 }) }));

const { resolveHeaderFrame, resolveHeaderView } = await import('../ServerHeader');

describe('resolveHeaderView', () => {
  test('is present-by-default with empty display strings', () => {
    expect(resolveHeaderView({})).toEqual({
      visible: true,
      showBack: false,
      title: '',
      subtitle: undefined,
    });
  });

  test('hides only on an explicit suppression', () => {
    expect(resolveHeaderView({ hide_header: true }).visible).toBe(false);
    expect(resolveHeaderView({ visibility: false }).visible).toBe(false);
  });

  test('carries server strings and back navigation verbatim', () => {
    expect(
      resolveHeaderView({
        visibility: true,
        is_back_navigation: true,
        title: 'Wishlist',
        subtitle: '3 items',
      }),
    ).toEqual({ visible: true, showBack: true, title: 'Wishlist', subtitle: '3 items' });
  });

  test('showBack requires the flag to be true', () => {
    expect(resolveHeaderView({ is_back_navigation: false }).showBack).toBe(false);
  });
});

describe('resolveHeaderFrame', () => {
  test('config-bucket page chrome retains the safe-area inset', () => {
    expect(resolveHeaderFrame('page', 24)).toEqual({ height: 80, paddingTop: 24 });
  });

  test('an inline Header stays in document flow without a second top inset', () => {
    const page = resolveHeaderFrame('page', 24);
    expect(resolveHeaderFrame('inline', 24)).toEqual({ height: 56, paddingTop: 0 });
    expect(page.height - resolveHeaderFrame('inline', 24).height).toBe(24);
  });
});
