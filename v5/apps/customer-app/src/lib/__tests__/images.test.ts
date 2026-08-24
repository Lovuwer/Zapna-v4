import { describe, expect, test } from 'bun:test';
import { Glob } from 'bun';
import { join } from 'node:path';
import * as images from '../images';
import { resolveTile } from '../images';
import { tileMap } from '../../api/fixtures/tileMap';

const repoRoot = join(import.meta.dir, '../../..');
const artworkSource = join(repoRoot, 'src/components/product/ProductArtwork.tsx');

/** Every first-party source file, minus the retired fixture that still sits on disk. */
async function appSources(): Promise<{ path: string; text: string }[]> {
  const files: { path: string; text: string }[] = [];
  for (const dir of ['src', 'app']) {
    for (const rel of new Glob('**/*.{ts,tsx}').scanSync({ cwd: join(repoRoot, dir) })) {
      const path = `${dir}/${rel.replaceAll('\\', '/')}`;
      if (path === 'src/api/fixtures/imageMap.ts') continue;
      files.push({ path, text: await Bun.file(join(repoRoot, path)).text() });
    }
  }
  return files;
}

describe('product artwork (F-007: no product photography ships)', () => {
  test('the image resolver exposes no product path at all', () => {
    // Retiring `resolveImage` is the enforcement: there is no API left that can hand a
    // caller a bundled photograph, so no screen can re-make the decision locally.
    expect(Object.keys(images)).toEqual(['resolveTile']);
  });

  test('no source file wires up the bundled product photography', async () => {
    // Code references only — prose may still name `assets/products/` to explain why it is
    // avoided (see onboarding/login/FoodBleed.tsx, which draws originals instead).
    const wiresPhotography =
      /from\s+['"][^'"]*imageMap['"]|require\(\s*['"][^'"]*assets\/products\//;
    const offenders = (await appSources())
      .filter(({ text }) => wiresPhotography.test(text))
      .map(({ path }) => path);

    expect(offenders).toEqual([]);
  });

  test('ProductArtwork is a token-coloured mark tile, never an image and never copy', async () => {
    const source = await Bun.file(artworkSource).text();

    expect(source).toContain('tokens.color.tileBg');
    // The tile imports no `Text` and renders no text node, so it cannot print the product name
    // a second time beside the copy every caller already renders below the tile.
    expect(source).not.toMatch(/^import .*\bText\b.*'react-native'/m);
    expect(source).not.toContain('<Text');
    expect(source).toContain('accessibilityLabel={name}');
    // F-063: and it is not a screen-reader stop either, for the same reason — the label would be
    // the caller's own copy, read a second time off a mark that is identical for every product.
    expect(source).toContain('importantForAccessibility="no"');
    // No photography, and no colour literal — every value comes from theme tokens.
    expect(source).not.toContain('expo-image');
    expect(source).not.toContain('require(');
    expect(source).not.toMatch(/#[0-9a-fA-F]{3,8}/);
  });

  test('the tile is uniform — never selected from a product id', async () => {
    const source = await Bun.file(artworkSource).text();

    // The one rule (docs/live-blueprint/00-FORMAT.md §6): no styling keyed by an id.
    expect(source).not.toContain('productId');
    expect(source).not.toMatch(/hash|charCodeAt|%\s*(COLORS|PALETTE)|\[\s*id\s*\]/);
  });
});

describe('resolveTile', () => {
  test('returns the tileMap entry for a known subcategory id', () => {
    expect(tileMap['fresh-vegetables']).toBeDefined();
    expect(
      resolveTile('https://assets.zapna.app/tiles/fresh-vegetables.jpg', 'fresh-vegetables')
    ).toBe(tileMap['fresh-vegetables']);
  });

  test('returns the tileMap entry for another subcategory id', () => {
    expect(tileMap['dairy-bread-eggs']).toBeDefined();
    expect(
      resolveTile('https://assets.zapna.app/tiles/dairy-bread-eggs.jpg', 'dairy-bread-eggs')
    ).toBe(tileMap['dairy-bread-eggs']);
  });

  test('resolves an offline server URL through its local asset basename', () => {
    // The semantic ID is deliberately unmapped: no DNS or captured host is needed because the
    // bundled generic asset is selected from the URL identity alone.
    const src = 'https://assets.zapna.app/tiles/fresh-vegetables.jpg?width=256';
    expect(tileMap['fresh-items']).toBeUndefined();
    expect(resolveTile(src, 'captured-placeholder-id')).toBe(tileMap['fresh-vegetables']);
  });

  test('unknown identities use the token-coloured no-art fallback, never a remote URI', () => {
    const src = 'https://assets.zapna.app/tiles/mystery.jpg';
    expect(resolveTile(src, 'totally-unknown-id-xyz')).toBeNull();
  });
});
