import { describe, expect, test } from 'bun:test';
import { resolveServerColorRole, tokens } from '../tokens';

describe('resolveServerColorRole', () => {
  const fallback = 'fallback';
  const wireRoles = [
    ['text_color_med_emphasis', tokens.color.ink2],
    ['colorPositive', tokens.color.positive],
    ['text_color_highest_emphasis_inverse', tokens.color.surface],
    ['color_bolt', tokens.color.primary],
    ['text_color_low_emphasis', tokens.color.hint],
    ['text_color_high_emphasis', tokens.color.ink],
    ['color_primary', tokens.color.primary],
    ['color_background_primary', tokens.color.surface],
    ['text_color_highest_emphasis', tokens.color.ink],
  ] as const;

  test.each(wireRoles)('resolves wire role %s', (role, expected) => {
    expect(resolveServerColorRole(role, fallback)).toBe(expected);
  });

  test('preserves the fallback for unknown and literal colour values', () => {
    expect(resolveServerColorRole('no_such_role', fallback)).toBe(fallback);
    expect(resolveServerColorRole(undefined, fallback)).toBe(fallback);
    expect(resolveServerColorRole('#4FA6FE', fallback)).toBe(fallback);
  });
});

describe('ripple', () => {
  // Drop `foreground` and the ripple goes to `nativeBackgroundAndroid`, where RN 0.81's
  // `setFeedbackUnderlay` builds it and discards it — inert, and Android's grey
  // `default_focus_highlight` comes back on every focusable control. Nothing else fails.
  test.each(Object.entries(tokens.ripple))('%s stays on the foreground', (_name, config) => {
    expect(config.foreground).toBe(true);
    expect(config.color).toBeTruthy();
  });

  test.each(['iconOnLight', 'iconOnDark'] as const)(
    '%s is the unbounded circle icon buttons need',
    (name) => {
      expect(tokens.ripple[name].borderless).toBe(true);
    }
  );

  // The token above is only as good as the call sites reaching it. An inline object literal is
  // exactly how 22 controls stayed inert while the token said they were fixed, and it fails
  // silently — no crash, no warning, just no press feedback and Android's grey focus rect back.
  test('no control hand-rolls its own android_ripple', async () => {
    const root = `${import.meta.dir}/../../..`;
    const glob = new Bun.Glob('{src,app}/**/*.{ts,tsx}');
    const offenders: string[] = [];
    for await (const relative of glob.scan({ cwd: root })) {
      const source = await Bun.file(`${root}/${relative}`).text();
      if (/android_ripple=\{\{/.test(source)) {
        offenders.push(relative.replaceAll('\\', '/'));
      }
    }
    expect(offenders).toEqual([]);
  });
});
