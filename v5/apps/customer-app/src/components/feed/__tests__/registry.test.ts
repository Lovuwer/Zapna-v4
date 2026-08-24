import { describe, expect, test } from 'bun:test';
import { join } from 'node:path';
import type { Product } from '../../../api/types';
import { FALLBACK_TILE_VARIANT, resolveTileVariant } from '../tileVariants';
import { productGridCardWidth, productGridRows } from '../../product/productGridLayout';
import { imageInfoCollectionMetrics } from '../imageInfoCollectionLayout';
import { resolveImageCardPresentation } from '../imageCardPresentation';
const product = (id: string) => ({ id }) as Product;

describe('feed tile registry', () => {
  test('preserves the null fallback for unknown product tile variants', () => {
    expect(resolveTileVariant('UNKNOWN', {}, FALLBACK_TILE_VARIANT)).toBe(FALLBACK_TILE_VARIANT);
    expect(resolveTileVariant('UNKNOWN', {}, FALLBACK_TILE_VARIANT)()).toBeNull();
  });
});

test('StackedWidget tabs use uniform token artwork and never hand image_id to expo-image', async () => {
  const source = await Bun.file(join(import.meta.dir, '..', 'registry.tsx')).text();
  const start = source.indexOf('function StackedImageWithTextBelowCentered');
  const end = source.indexOf('function StackedWidgetRenderer');
  const tabVariant = source.slice(start, end);

  expect(tabVariant).toContain('<ProductArtwork name={item.title ?? \'\'}');
  expect(tabVariant).not.toContain('item.image_id');
  expect(tabVariant).not.toContain('source={{ uri:');
  expect(tabVariant).not.toContain('expo-image');
});

test('StackedWidget leaves the section title to the selected tab while config owners keep page placement', async () => {
  const registry = await Bun.file(join(import.meta.dir, '..', 'registry.tsx')).text();
  const stackedStart = registry.indexOf('function StackedWidgetRenderer');
  const stackedEnd = registry.indexOf('/**\n * Schema drift');
  const stackedRenderer = registry.slice(stackedStart, stackedEnd);
  const wishlist = await Bun.file(join(import.meta.dir, '../../../../app/wishlist.tsx')).text();

  expect(stackedRenderer).not.toContain('<ServerHeader');
  expect(wishlist).toContain('<ServerHeader value={header.value} placement="page" />');
});

describe('ImageInfoLayoutCard collection', () => {
  test('uses compact tiles for multi-column image collections', () => {
    expect(resolveImageCardPresentation(4)).toBe('compact-tile');
    expect(resolveImageCardPresentation(2)).toBe('compact-tile');
    expect(resolveImageCardPresentation(1)).toBe('banner');
    expect(resolveImageCardPresentation(undefined)).toBe('banner');
  });

  test('uses the server column count to fill the padded container', () => {
    expect(imageInfoCollectionMetrics(360, 4, 16, 16, 8)).toEqual({
      columns: 4,
      itemWidth: 76,
    });
  });

  test('normalizes malformed column counts without overflowing', () => {
    expect(imageInfoCollectionMetrics(100, 0, 80, 80, 8)).toEqual({
      columns: 1,
      itemWidth: 0,
    });
  });

  test('renders every info entry in wire order under one inline Header', async () => {
    const source = await Bun.file(join(import.meta.dir, '..', 'registry.tsx')).text();
    const start = source.indexOf('function ImageInfoLayoutCardRenderer');
    const end = source.indexOf('function ProductRailTile');
    const renderer = source.slice(start, end);

    expect(renderer).toContain('card.value.info.map((item, index)');
    expect(renderer).toContain('<SectionHeader title={headerTitle} subtitle={headerSubtitle} compact />');
    expect(renderer).not.toContain('card.value.info[0]');
    expect(renderer).not.toContain('FlatList');
    expect(renderer).not.toContain('FlashList');
  });

  test('propagates an outer Grid Header through a nested Grid', async () => {
    const source = await Bun.file(join(import.meta.dir, '..', 'registry.tsx')).text();
    const start = source.indexOf('function GridWidgetRenderer');
    const end = source.indexOf('export const FALLBACK_CARD_RENDERER');
    const renderer = source.slice(start, end);

    expect(renderer).toContain('header={card.value.header_ ?? props.header}');
  });
});

describe('ProductGrid layout', () => {
  test('chunks rows and derives card width from the tile width', () => {
    expect(productGridRows([product('a'), product('b'), product('c')], 2)).toEqual([[product('a'), product('b')], [product('c')]]);
    expect(productGridCardWidth(278, 2)).toBe(123);
  });
});
