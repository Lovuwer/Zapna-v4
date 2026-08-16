import { describe, expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';

describe('BottomBar fixed-shell integration', () => {
  test('the Expo tab shell mounts the server renderer, not a decorative client slot', () => {
    const layout = readFileSync(
      join(import.meta.dir, '../../../../app/(tabs)/_layout.tsx'),
      'utf8'
    );
    const renderer = readFileSync(
      join(import.meta.dir, '../BottomBarRenderer.tsx'),
      'utf8'
    );

    expect(layout).toContain('tabBar={(props) => <BottomBarRenderer {...props} />}');
    expect(layout).not.toContain('ZapnaTabBar');
    expect(renderer).toContain('identifiedBottomBarOptions(card?.value.options ?? [])');
    expect(renderer).toContain('key={identity}');
    expect(renderer).not.toContain('key={index}');
    expect(renderer).not.toContain('Deals');
    expect(renderer).toContain('getBottomBar(controller.signal)');
    expect(renderer).toContain('<BottomBarFallback');
    expect(renderer).toContain('publish(nextCard)');
  });

  test('F-036: every tab route the bar can select is declared in the tab group', () => {
    // The bar is the tab navigator's own `tabBar`, so an option whose destination is not a tab
    // route is pushed onto the stack and the bar unmounts with the navigator. That is how the
    // third option came to hide the app's permanent chrome when tapped. `destinationTabRoute` is
    // the map, `_layout.tsx` is the declaration, and nothing else couples the two.
    const layout = readFileSync(
      join(import.meta.dir, '../../../../app/(tabs)/_layout.tsx'),
      'utf8'
    );
    const model = readFileSync(join(import.meta.dir, '../bottomBarModel.ts'), 'utf8');
    const routes = [
      ...(model.split('export function destinationTabRoute')[1] ?? '').matchAll(
        /return '([a-z-]+)'/g
      ),
    ].map((match) => match[1]);

    expect(routes).toEqual(['index', 'categories', 'reorder', 'daily-picks']);
    for (const route of routes) {
      expect(layout).toContain(`name="${route}"`);
    }
  });

  test('animation follows the media enum and honours reduced motion', () => {
    const renderer = readFileSync(
      join(import.meta.dir, '../BottomBarRenderer.tsx'),
      'utf8'
    );

    expect(renderer).toContain("option.asset_media_type === 'CREATIVE_TYPE_LOTTE'");
    expect(renderer).toContain('useReducedMotion()');
    expect(renderer).toContain('autoPlay={!reducedMotion}');
    // Permanent chrome must reach a resting state: motion in the tab bar plays once, never loops.
    expect(renderer).toContain('loop={false}');
    expect(renderer).toContain('progress={reducedMotion ? 0 : undefined}');
    expect(renderer).toContain('tokens.motionScale.homeBottomTabPressed');
    expect(renderer).toContain('tokens.motion.homeBottomTabPress');
    expect(renderer).toContain('tokens.motion.homeBottomTabRestore');
    expect(renderer).toContain('onPressIn={() => setPressed(true)}');
    expect(renderer).toContain('onPressOut={() => setPressed(false)}');
  });
});
