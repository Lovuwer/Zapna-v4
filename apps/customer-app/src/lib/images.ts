import type { ImageSource } from 'expo-image';
import { tileMap } from '../api/fixtures/tileMap';

/**
 * Product artwork is NOT resolved here. No product photography ships (F-007), so there is
 * deliberately no product image resolver to call: products render through
 * `components/product/ProductArtwork`, the single place that decision lives.
 *
 * Resolves a category/subcategory tile image to bundled art only.
 * Semantic IDs and server URL basenames may select tileMap; URLs are never returned.
 * Tiles are generic, owner-verified de-branded packaging art. Unknown identities use the
 * caller's token-coloured tile background instead of product photography or a network request.
 */
export function resolveTile(src: string, id: string): ImageSource | number | null {
  return tileMap[normalizeTileId(id)] ?? tileMap[normalizeTileId(src)] ?? null;
}

/**
 * Wire image fields are semantic IDs or server-authored URLs. URLs are never returned to an Image;
 * their final asset-name segment may select matching bundled de-branded tile art instead.
 */
function normalizeTileId(value: string): string {
  const filename = value.trim().split(/[?#]/, 1)[0].split('/').at(-1) ?? '';
  return filename.replace(/\.[a-z0-9]+$/i, '').trim().toLowerCase();
}
