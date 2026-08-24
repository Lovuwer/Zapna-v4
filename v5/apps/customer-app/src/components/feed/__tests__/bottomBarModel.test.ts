import { describe, expect, test } from 'bun:test';

import type { BottomBarOptionValue } from '../../../api/envelope';
import {
  bottomBarOptionAsset,
  bottomBarOptionDestination,
  bottomBarOptionIdentity,
  bottomBarOptionLabel,
  destinationTabRoute,
  identifiedBottomBarOptions,
} from '../bottomBarModel';

const option: BottomBarOptionValue = {
  id: 'server-option',
  bl_identifier: 'opaque-option',
  title: 'Daily picks',
  selected_asset_id: '/media/motion/daily-picks.json',
  unselected_asset_id: '/media/tiles/dry-fruits-seeds-mix.webp',
  selected_placeholder_image_id: '/media/tiles/fresh-fruits.webp',
  transition_asset_id: '/media/tiles/fresh-vegetables.webp',
  accessibility: { alt_text: 'Picks', alt_text_cta: 'Open daily picks' },
  analytics: {
    screen_name: 'home',
    context: 'bottom',
    object_value: 'analytics-option',
    impression_object_name: 'option',
    click_object_name: 'option-click',
    attribution_context: 'control-plane',
    position: 3,
    extra_fields: {},
  },
  cta: { link: '/category/dry-fruits-seeds-mix', text: 'Picks', type: 'deeplink' },
};

describe('BottomBar server model', () => {
  test('uses injected identity without an array-index fallback', () => {
    expect(bottomBarOptionIdentity(option)).toBe('server-option');
    expect(bottomBarOptionIdentity({ ...option, id: undefined })).toBe('opaque-option');
    expect(
      bottomBarOptionIdentity({
        title: 'No identity',
        selected_asset_id: 'same-asset-as-another-option',
      })
    ).toBeNull();
    expect(identifiedBottomBarOptions([
      option,
      { ...option, title: 'Duplicate identity' },
      { ...option, id: 'second-option' },
      { title: 'No identity' },
    ]).map(({ identity }) => identity)).toEqual([
      'server-option',
      'second-option',
    ]);
  });

  test('selects media and fallback only from selected/unselected server fields', () => {
    expect(bottomBarOptionAsset(option, true)).toEqual({
      source: '/media/motion/daily-picks.json',
      placeholder: '/media/tiles/fresh-fruits.webp',
    });
    expect(bottomBarOptionAsset(option, false)).toEqual({
      source: '/media/tiles/dry-fruits-seeds-mix.webp',
      placeholder: '/media/tiles/fresh-vegetables.webp',
    });
  });

  test('routes known tabs and leaves injected content as a typed push destination', () => {
    expect(destinationTabRoute(bottomBarOptionDestination({
      cta: { link: '/', text: 'Home', type: 'deeplink' },
    }))).toBe('index');
    expect(destinationTabRoute(bottomBarOptionDestination({
      cta: { link: '/categories', text: 'Categories', type: 'deeplink' },
    }))).toBe('categories');
    expect(destinationTabRoute(bottomBarOptionDestination({
      cta: { link: '/reorder', text: 'Reorder', type: 'deeplink' },
    }))).toBe('reorder');
    // F-036: the bar's third option. A destination that does not map to a tab route is pushed
    // onto the stack, which unmounts the navigator drawing the bar — so the shipped option's
    // link must land here, and the category deep link it used to carry must not.
    expect(destinationTabRoute(bottomBarOptionDestination({
      cta: { link: '/daily-picks', text: 'Daily picks', type: 'deeplink' },
    }))).toBe('daily-picks');
    expect(bottomBarOptionDestination(option)).toBe('/category/dry-fruits-seeds-mix');
    expect(destinationTabRoute(bottomBarOptionDestination(option))).toBeNull();
  });

  test('prefers the server accessibility CTA label over visible copy', () => {
    expect(bottomBarOptionLabel(option)).toBe('Open daily picks');
    expect(bottomBarOptionLabel({ title: 'Fallback title' })).toBe('Fallback title');
  });
});
