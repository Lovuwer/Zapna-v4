import {
  getAllProducts,
  getCategories,
  getCategory,
  getCategoryPriceDropCount,
  getCategoryProducts,
  type ProductSort,
} from './catalog';
import {
  TYPE_URLS,
  type Analytics,
  type CardInfo,
  type HomeFeedEnvelope,
} from './envelope';
import type { Category, Product } from './types';

export type FeedRequestFailureKind = 'transport' | 'http' | 'decode';

export class FeedRequestError extends Error {
  override name = 'FeedRequestError';

  constructor(
    public readonly kind: FeedRequestFailureKind,
    public readonly serverMessage?: string,
    cause?: unknown,
  ) {
    super(kind);
    this.cause = cause;
  }
}

export interface PageLocation {
  lat: number;
  lng: number;
}

const analytics = (context: string, position: number): Analytics => ({
  screen_name: context,
  context,
  object_value: context,
  impression_object_name: context,
  click_object_name: context,
  attribution_context: 'phase1-fixed-composition',
  position,
  extra_fields: {},
});

const searchCard = (placeholder: string): CardInfo => ({
  card: {
    type_url: TYPE_URLS.searchBar,
    value: {
      placeholder,
      cta: { link: '/search', text: 'Search' },
    },
  },
});

const productGridCard = (
  title: string,
  products: Product[],
  position: number,
  horizontal: boolean,
): CardInfo => ({
  card: {
    type_url: TYPE_URLS.gridWidget,
    value: {
      layout: {
        rows: 1,
        columns: horizontal ? 3 : 2,
        horizontal_scroll_enabled: horizontal,
      },
      header_: null,
      footer: null,
      analytics: analytics(title, position),
      frequency_capping: null,
      grid_elements: {
        info_with_style: {
          type_url: TYPE_URLS.itemCollectionCard,
          value: {
            title,
            view_type: 'VIEW_TYPE_OIC_V4',
            items: products,
          },
        },
      },
    },
  },
});

const categoryGridCard = (categories: Category[]): CardInfo => ({
  card: {
    type_url: TYPE_URLS.gridWidget,
    value: {
      layout: {
        rows: Math.max(1, Math.ceil(categories.length / 4)),
        columns: 4,
        horizontal_scroll_enabled: false,
      },
      header_: { title: 'Shop by category' },
      footer: null,
      analytics: analytics('categories', 1),
      frequency_capping: null,
      grid_elements: null,
      image_grid_cards: {
        info: categories.map((category) => ({
          image_id: category.image,
          title: category.name,
          action: {
            link: `/category/${category.id}`,
            text: `Open ${category.name}`,
          },
        })),
      },
    },
  },
});

const envelope = (
  pageId: string,
  cards: CardInfo[],
  extra: Partial<HomeFeedEnvelope['success']> = {},
): HomeFeedEnvelope => ({
  request_id: `catalog-composition:${pageId}`,
  page_id: pageId,
  success: {
    cards,
    ...extra,
  },
});

export const isStaleFeed = (_feed: HomeFeedEnvelope | null | undefined): boolean =>
  false;

export function getFeedErrorMessage(error: unknown): string | undefined {
  if (!(error instanceof FeedRequestError)) return undefined;
  const message = error.serverMessage?.trim();
  return message ? message : undefined;
}

export async function getLanding(
  tabId = 'all',
  _location?: PageLocation,
  _signal?: AbortSignal,
): Promise<HomeFeedEnvelope> {
  try {
    const products = await getAllProducts();
    return envelope(tabId, [
      productGridCard('Available from your supermarket', products, 0, true),
    ]);
  } catch (error) {
    throw new FeedRequestError('transport', undefined, error);
  }
}

export async function getPage(
  pageId: string,
  sort?: ProductSort,
  priceDrop = false,
  _location?: PageLocation,
  _signal?: AbortSignal,
): Promise<HomeFeedEnvelope> {
  try {
    if (pageId === 'categories') {
      const categories = await getCategories();
      return envelope(pageId, [
        searchCard('Search products'),
        categoryGridCard(categories),
      ]);
    }

    if (pageId === 'daily-picks') {
      const products = (await getAllProducts()).slice(0, 24);
      return envelope(pageId, [
        searchCard('Search products'),
        productGridCard('Daily picks', products, 1, true),
      ]);
    }

    if (pageId.startsWith('category:')) {
      const [, categoryId, subcategoryId] = pageId.split(':');
      if (!categoryId) throw new FeedRequestError('http');
      const selectedCategoryId = subcategoryId || categoryId;
      const [category, products, priceDropCount] = await Promise.all([
        getCategory(categoryId),
        getCategoryProducts(categoryId, {
          ...(subcategoryId ? { subcategoryId } : {}),
          sort,
          ...(priceDrop ? { priceDrop: true } : {}),
        }),
        getCategoryPriceDropCount(categoryId, subcategoryId),
      ]);
      return envelope(
        pageId,
        [productGridCard(category.name, products, 0, false)],
        {
          title: category.name,
          rail: [
            { id: null, name: category.name, image: category.image },
            ...category.subcategories.map((entry) => ({
              id: entry.id,
              name: entry.name,
              image: entry.image,
            })),
          ],
          facets: [
            {
              value: 'price_drop',
              label: 'Price Drop',
              count: priceDropCount,
            },
          ],
        },
      );
    }

    throw new FeedRequestError('http');
  } catch (error) {
    if (error instanceof FeedRequestError) throw error;
    throw new FeedRequestError('transport', undefined, error);
  }
}
