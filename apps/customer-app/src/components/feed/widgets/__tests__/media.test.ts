import { describe, expect, mock, test } from 'bun:test';

const HostComponent = () => null;

mock.module('react-native', () => ({
  AccessibilityInfo: {
    isReduceMotionEnabled: async () => false,
    addEventListener: () => ({ remove: () => undefined }),
  },
  Pressable: HostComponent,
  StyleSheet: { create: <T,>(styles: T) => styles },
  Text: HostComponent,
  View: HostComponent,
  useWindowDimensions: () => ({ width: 360 }),
}));
mock.module('@shopify/flash-list', () => ({ FlashList: HostComponent }));
mock.module('expo-image', () => ({ Image: HostComponent }));
mock.module('react-native-svg', () => ({
  __esModule: true,
  default: HostComponent,
  Circle: HostComponent,
  Path: HostComponent,
  Rect: HostComponent,
}));
mock.module('expo-router', () => ({ useRouter: () => ({ back: () => undefined }) }));
mock.module('react-native-safe-area-context', () => ({
  useSafeAreaInsets: () => ({ top: 0 }),
}));
mock.module('lottie-react-native', () => ({
  __esModule: true,
  default: HostComponent,
}));
mock.module('../../../ui/SectionHeader', () => ({
  SectionHeader: HostComponent,
}));

const envelope = (await import('../../../../../server/envelope')) as Record<string, unknown>;
const mediaModule = await import('../' + 'media').catch(() => null);

const malformedCards = {
  mediaInfoLayoutCard: {
    type_url: 'type.googleapis.com/swiggy.gandalf.widgets.v2.MediaInfoLayoutCard',
    value: { info: 'not-an-array' },
  },
  lotteInfoLayoutCard: {
    type_url: 'type.googleapis.com/swiggy.gandalf.widgets.v2.LotteInfoLayoutCard',
    value: { info: [{ id: 7, lotte_url: 'https://feed.test/creative.lottie' }] },
  },
  lotteCardInfo: {
    type_url:
      'type.googleapis.com/swiggy.gandalf.widgets.v2.LotteInfoLayoutCard.LotteCardInfo',
    value: { id: 'creative', lotte_url: 42 },
  },
  videoPopup: {
    type_url: 'type.googleapis.com/swiggy.gandalf.widgets.v2.VideoPopup',
    value: { thumbnail: 'https://feed.test/poster.webp', videos: [{}] },
  },
  globalPmmWidget: {
    type_url: 'type.googleapis.com/swiggy.gandalf.widgets.v2.GlobalPmmWidget',
    value: { widget_id: 99 },
  },
} as const;

describe('media widget guards', () => {
  test.each([
    ['isMediaInfoLayoutCard', malformedCards.mediaInfoLayoutCard],
    ['isLotteInfoLayoutCard', malformedCards.lotteInfoLayoutCard],
    ['isLotteCardInfo', malformedCards.lotteCardInfo],
    ['isVideoPopup', malformedCards.videoPopup],
    ['isGlobalPmmWidget', malformedCards.globalPmmWidget],
  ])('%s rejects malformed input', (guardName, card) => {
    const guard = envelope[guardName];
    expect(typeof guard).toBe('function');
    if (typeof guard !== 'function') return;
    expect(guard(card)).toBeFalse();
  });
});

describe('media widget renderers', () => {
  test('MediaInfoLayoutCard preserves nested image URL and copy', () => {
    expect(mediaModule).not.toBeNull();
    if (!mediaModule) return;

    const imageUrl = 'https://feed.test/media/banner.png?resize=None';
    const title = 'Nested creative copy, exactly as authored';
    const card = {
      type_url: 'type.googleapis.com/swiggy.gandalf.widgets.v2.MediaInfoLayoutCard',
      value: {
        info: [
          {
            type_url:
              'type.googleapis.com/swiggy.gandalf.widgets.v2.ImageInfoLayoutCard.ImageCardInfo',
            value: { image_id: imageUrl, title },
          },
        ],
        aspect_ratio: '16:9',
      },
    };

    const rendered = mediaModule.MediaInfoLayoutCardRenderer({
      card,
      layout: null,
      header: null,
      analytics: null,
    });
    const serialized = JSON.stringify(rendered);
    expect(serialized).toContain(imageUrl);
    expect(serialized).toContain(title);
  });

  test('MediaInfoLayoutCard keeps its inline Header and CTA press channel', () => {
    expect(mediaModule).not.toBeNull();
    if (!mediaModule) return;

    const action = { link: '/category/fresh-vegetables', text: 'Fresh', type: 'DEEPLINK' };
    const rendered = mediaModule.MediaInfoLayoutCardRenderer({
      card: {
        type_url: 'type.googleapis.com/swiggy.gandalf.widgets.v2.MediaInfoLayoutCard',
        value: {
          info: [
            {
              type_url:
                'type.googleapis.com/swiggy.gandalf.widgets.v2.ImageInfoLayoutCard.ImageCardInfo',
              value: {
                image_id: 'store-card',
                title: 'Fresh store',
                action,
              },
            },
          ],
          aspect_ratio: '4:3',
        },
      },
      layout: { rows: 1, columns: 1 },
      header: { title: 'Shop nearby' },
      analytics: null,
      onStateCtaPress: () => undefined,
    });
    const serialized = JSON.stringify(rendered);

    expect(serialized).toContain('Shop nearby');
    expect(serialized).toContain('/category/fresh-vegetables');
  });

  test('Lotte animation URL and display copy pass through verbatim', () => {
    expect(mediaModule).not.toBeNull();
    if (!mediaModule) return;

    const animationUrl =
      'https://feed.test/animations/creative.lottie?signature=Keep%2FExact';
    const thumbnail = 'https://feed.test/posters/creative.webp?signature=Keep%2FExact';
    const title = 'Server copy — ₹70 stays ₹70';
    const card = {
      type_url: 'type.googleapis.com/swiggy.gandalf.widgets.v2.LotteInfoLayoutCard',
      value: {
        info: [
          {
            id: 'creative',
            lotte_url: animationUrl,
            thumbnail,
            title,
          },
        ],
        style: {
          width: { type: 1, value_: 1, reference: 5 },
          height: { type: 1, value_: 0.25, reference: 3 },
        },
      },
    };

    const rendered = mediaModule.LotteInfoLayoutCardRenderer({
      card,
      layout: null,
      header: null,
      analytics: null,
    });
    const serialized = JSON.stringify(rendered);
    expect(serialized).toContain(JSON.stringify({ uri: animationUrl }));
    expect(serialized).toContain(thumbnail);
    expect(serialized).toContain(title);
  });

  test('Lotte card with no animation source renders its static thumbnail fallback', () => {
    expect(mediaModule).not.toBeNull();
    if (!mediaModule) return;

    const thumbnail =
      'https://feed.test/posters/fallback.webp?signature=Keep%2FExact';
    const card = {
      type_url: 'type.googleapis.com/swiggy.gandalf.widgets.v2.LotteInfoLayoutCard',
      value: {
        info: [
          {
            id: 'fallback-creative',
            lotte_url: '',
            thumbnail,
          },
        ],
        style: {
          width: { type: 1, value_: 1, reference: 5 },
          height: { type: 1, value_: 0.25, reference: 3 },
        },
      },
    };

    const rendered = mediaModule.LotteInfoLayoutCardRenderer({
      card,
      layout: null,
      header: null,
      analytics: null,
    });
    const serialized = JSON.stringify(rendered);
    expect(serialized).toContain(thumbnail);
    expect(serialized).not.toContain('"animationSource"');
  });

  test('VideoPopup renders only the server poster affordance and CTA copy', () => {
    expect(mediaModule).not.toBeNull();
    if (!mediaModule) return;

    const thumbnail = 'https://feed.test/video/poster.avif?token=Unchanged';
    const copy = 'Watch this exact server copy';
    const card = {
      type_url: 'type.googleapis.com/swiggy.gandalf.widgets.v2.VideoPopup',
      value: {
        thumbnail,
        aspect_ratio: 1.777,
        videos: [
          {
            id: 'video',
            url: 'https://feed.test/video/creative.mp4',
            cta: { text: copy },
          },
        ],
      },
    };

    const rendered = mediaModule.VideoPopupRenderer({
      card,
      layout: null,
      header: null,
      analytics: null,
    });
    const serialized = JSON.stringify(rendered);
    expect(serialized).toContain(thumbnail);
    expect(serialized).toContain(copy);
    expect(serialized).not.toContain('creative.mp4');
  });
});
