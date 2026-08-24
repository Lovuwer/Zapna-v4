import { describe, expect, test } from 'bun:test';
import { TYPE_URLS, type HomeFeedEnvelope, type LayoutValue } from '../../api/envelope';
import { resolvePage } from '../../../server/assemble';
import { selectCategoryProducts } from '../../api/catalog';
import productFixtures from '../../api/fixtures/products.json';
import type { Product } from '../../api/types';
import {
  categoryListColumnCount,
  categoryListItems,
  categoryPageId,
  isEmptyCategoryPage,
  shouldFlattenItemCollectionForCategoryPage,
} from '../categoryPage';

const collectionPage = (layout: LayoutValue, items: Product[] = []): HomeFeedEnvelope => ({
  request_id: 'request',
  page_id: 'category:fresh-items',
  success: {
    cards: [
      {
        card: {
          type_url: TYPE_URLS.gridWidget,
          value: {
            layout,
            header_: null,
            footer: null,
            analytics: {
              screen_name: '',
              context: '',
              object_value: '',
              impression_object_name: '',
              click_object_name: '',
              attribution_context: '',
              position: 0,
              extra_fields: {},
            },
            frequency_capping: null,
            grid_elements: {
              info_with_style: {
                type_url: TYPE_URLS.itemCollectionCard,
                value: { title: '', view_type: 'VIEW_TYPE_OIC_V4', items },
              },
            },
          },
        },
      },
    ],
  },
});

const gridPage = collectionPage({ rows: 1, columns: 2 });
const railPage = collectionPage({ rows: 1, columns: 3, horizontal_scroll_enabled: true });

describe('category page helpers', () => {
  test('builds page IDs', () => {
    expect(categoryPageId('fresh-items')).toBe('category:fresh-items');
    expect(categoryPageId('fresh-items', 'fresh-vegetables')).toBe('category:fresh-items:fresh-vegetables');
  });

  test('only an envelope with an empty grid is empty', () => {
    expect(isEmptyCategoryPage(gridPage)).toBe(true);
    expect(isEmptyCategoryPage(collectionPage({ rows: 1, columns: 2 }, [{ id: 'p' } as Product]))).toBe(false);
    // A rail is never flattened, so it never contributes an emptiness verdict either.
    expect(isEmptyCategoryPage(railPage)).toBe(false);
  });

  // F-107. The trigger is the layout's own axis, not a `view_type` nobody recovered: an
  // ItemCollectionCard whose Layout does not declare horizontal scroll is laid out down the page.
  test('the layout axis, not the view_type, decides grid versus rail', () => {
    expect(shouldFlattenItemCollectionForCategoryPage({ rows: 5, columns: 2 })).toBe(true);
    expect(
      shouldFlattenItemCollectionForCategoryPage({ rows: 1, columns: 3, horizontal_scroll_enabled: true })
    ).toBe(false);
    // Both pages carry the same `view_type`, and they still resolve to different layouts.
    expect(categoryListItems(railPage)[0]?.kind).toBe('card');
  });
});

describe('F-107 — a category page lists every product', () => {
  const page = resolvePage('category:fresh-vegetables', 'test-request')!;
  const stocked = selectCategoryProducts(productFixtures as Product[], 'fresh-vegetables');
  const items = categoryListItems(page);

  test('the served grid declares vertical rows, not one sideways row', () => {
    const card = page.success.cards[0]!;
    if (!('card' in card) || !card.card) throw new Error('category page served no card');
    const layout = (card.card.value as { layout: LayoutValue }).layout;
    expect(layout.horizontal_scroll_enabled).toBeUndefined();
    expect(layout.columns).toBe(2);
    expect(layout.rows).toBe(Math.ceil(stocked.length / 2));
  });

  test('flattens the whole collection into vertically-scrolling product cells', () => {
    expect(stocked.length).toBeGreaterThan(2);
    expect(items).toHaveLength(stocked.length);
    expect(items.every((item) => item.kind === 'product')).toBe(true);
    expect(items.map((item) => (item.kind === 'product' ? item.product.id : ''))).toEqual(
      stocked.map((product) => product.id)
    );
    expect(categoryListColumnCount(items)).toBe(2);
    expect(items.map((item) => (item.kind === 'product' ? item.columnIndex : -1)).slice(0, 4)).toEqual([0, 1, 0, 1]);
  });

  test('a home rail stays one opaque rail card', () => {
    const home = resolvePage('home:all', 'test-request')!;
    const railCards = home.success.cards.filter((info) => {
      if (!('card' in info) || !info.card) return false;
      if (info.card.type_url !== TYPE_URLS.gridWidget) return false;
      const value = info.card.value as { layout: LayoutValue; grid_elements: { info_with_style: { type_url: string } } | null };
      return value.grid_elements?.info_with_style.type_url === TYPE_URLS.itemCollectionCard;
    });
    expect(railCards.length).toBeGreaterThan(0);
    for (const info of railCards) {
      const value = (info as { card: { value: { layout: LayoutValue } } }).card.value;
      expect(value.layout.horizontal_scroll_enabled).toBe(true);
      expect(shouldFlattenItemCollectionForCategoryPage(value.layout)).toBe(false);
    }
  });
});
