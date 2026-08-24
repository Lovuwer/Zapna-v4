import { describe, expect, mock, test } from 'bun:test';
import type { ReactNode } from 'react';
import {
  TYPE_URLS,
  isOneTapSwiggyOneEntryPoint,
  type OneTapSwiggyOneEntryPoint,
  type StateWidgetCtaValue,
} from '../../../../../server/envelope';

const NativeComponent = ({ children }: { children?: ReactNode }) =>
  children ?? null;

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
mock.module('../../../product/ProductRail', () => ({
  ProductRail: NativeComponent,
}));

const {
  ONE_TAP_RENDERERS,
  OneTapEntryRenderer,
  isActionableOneTapCta,
} = await import('../oneTap');

const rendererContext = {
  layout: null,
  header: null,
  analytics: null,
};

const actionableCta = {
  link: '/account',
  text: '  View membership  ',
  type: 'deeplink',
  show_text: true,
};

const entry: OneTapSwiggyOneEntryPoint = {
  type_url: TYPE_URLS.oneTapSwiggyOneEntryPoint,
  value: {
    icon_image: 'https://vendor.example/icon.png',
    bg_image: 'https://vendor.example/background.png',
    text: '  Server membership copy  ',
    text_color: '#123456',
    cta: actionableCta,
    dark_mode: {
      icon_image: 'https://vendor.example/dark-icon.png',
      bg_image: 'https://vendor.example/dark-background.png',
      text_color: '#abcdef',
    },
  },
};

describe('OneTap wire guard', () => {
  test('accepts proto defaults and the complete generated six-field shape', () => {
    expect(
      isOneTapSwiggyOneEntryPoint({
        type_url: TYPE_URLS.oneTapSwiggyOneEntryPoint,
        value: {},
      })
    ).toBeTrue();
    expect(isOneTapSwiggyOneEntryPoint(entry)).toBeTrue();
  });

  test('rejects arrays and mistyped nested message fields', () => {
    expect(
      isOneTapSwiggyOneEntryPoint({
        type_url: TYPE_URLS.oneTapSwiggyOneEntryPoint,
        value: [],
      })
    ).toBeFalse();
    expect(
      isOneTapSwiggyOneEntryPoint({
        type_url: TYPE_URLS.oneTapSwiggyOneEntryPoint,
        value: { cta: [] },
      })
    ).toBeFalse();
    expect(
      isOneTapSwiggyOneEntryPoint({
        type_url: TYPE_URLS.oneTapSwiggyOneEntryPoint,
        value: { dark_mode: { text_color: 123 } },
      })
    ).toBeFalse();
    expect(
      isOneTapSwiggyOneEntryPoint({
        type_url: TYPE_URLS.oneTapSwiggyOneEntryPoint,
        value: { text: false },
      })
    ).toBeFalse();
  });
});

describe('OneTap renderer', () => {
  test('is registered under only the exact recovered type_url', () => {
    expect(ONE_TAP_RENDERERS[TYPE_URLS.oneTapSwiggyOneEntryPoint]).toBe(
      OneTapEntryRenderer
    );
    expect(Object.keys(ONE_TAP_RENDERERS)).toEqual([
      TYPE_URLS.oneTapSwiggyOneEntryPoint,
    ]);
  });

  test('renders server copy verbatim but never consumes vendor media or raw colours', () => {
    const output = JSON.stringify(
      OneTapEntryRenderer({ card: entry, ...rendererContext })
    );

    expect(output).toContain('  Server membership copy  ');
    expect(output).toContain('  View membership  ');
    expect(output).not.toContain('vendor.example');
    expect(output).not.toContain('#123456');
    expect(output).not.toContain('#abcdef');
  });

  test('keeps proto-default and partial CTAs inert without inventing copy', () => {
    expect(
      OneTapEntryRenderer({
        card: {
          type_url: TYPE_URLS.oneTapSwiggyOneEntryPoint,
          value: {},
        },
        ...rendererContext,
      })
    ).toBeNull();
    expect(isActionableOneTapCta({ link: '/account' })).toBeFalse();

    const partial = JSON.stringify(
      OneTapEntryRenderer({
        card: {
          type_url: TYPE_URLS.oneTapSwiggyOneEntryPoint,
          value: {
            text: 'Information only',
            cta: { link: '/account' },
          },
        },
        ...rendererContext,
      })
    );
    expect(partial).toContain('Information only');
    expect(partial).not.toContain('/account');
  });

  test('hands the original complete CTA to the shared press channel', () => {
    const pressed: StateWidgetCtaValue[] = [];
    const rendered = OneTapEntryRenderer({
      card: entry,
      ...rendererContext,
      onStateCtaPress: (cta) => pressed.push(cta),
    }) as {
      props: {
        children: ({
          type?: (props: Record<string, unknown>) => {
            props?: { onPress?: () => void };
          };
          props?: Record<string, unknown>;
        } | null)[];
      };
    };
    const ctaElement = rendered.props.children.find(
      (child) =>
        typeof child?.type === 'function' &&
        typeof child.props?.cta === 'object'
    );
    const pressable = ctaElement?.type?.(ctaElement.props ?? {});
    pressable?.props?.onPress?.();

    expect(pressed).toEqual([actionableCta]);
  });
});
