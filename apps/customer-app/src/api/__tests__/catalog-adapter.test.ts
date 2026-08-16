import { describe, expect, test } from 'bun:test';

import {
  CatalogSchemaError,
  adaptCatalogCategories,
  adaptCatalogListing,
  type CatalogListingWire,
} from '../catalog-adapter';

const listing = (overrides: Partial<CatalogListingWire> = {}): CatalogListingWire => ({
  listing_id: '88888888-8888-4888-8888-888888888888',
  listing_version: 7,
  is_orderable: true,
  product: {
    product_id: '77777777-7777-4777-8777-777777777777',
    display_name: 'Basmati Rice',
    brand: 'Pilot Farm',
    pack_size: '1 kg',
    unit_of_measure: 'kg',
    image_upload_id: '99999999-9999-4999-8999-999999999999',
    primary_image_ref:
      '/variants/staging/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',
  },
  category: {
    category_id: '66666666-6666-4666-8666-666666666666',
    display_name: 'Rice',
  },
  price: {
    mrp_paise: 12000,
    selling_price_paise: 9900,
    display_mrp: '₹120.00',
    display_selling_price: '₹99.00',
  },
  stock: {
    freshness_at: '2026-08-12T00:00:00Z',
    quantity_available: '4.000',
    state: 'in_stock',
    version: 3,
  },
  ...overrides,
});

describe('catalog generated-client adapter', () => {
  test('preserves listing identity and server-authored image and money facts', () => {
    const product = adaptCatalogListing(listing());

    expect(product.id).toBe('88888888-8888-4888-8888-888888888888');
    expect(product.images).toEqual([
      '/variants/staging/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',
    ]);
    expect(product.variants[0]).toMatchObject({
      id: '88888888-8888-4888-8888-888888888888',
      price: 9900,
      mrp: 12000,
      displayPrice: '₹99.00',
      displayOriginalPrice: '₹120.00',
      inStock: true,
    });
  });

  test('fails closed instead of inventing product art or price copy', () => {
    expect(() =>
      adaptCatalogListing(
        listing({
          product: { ...listing().product, primary_image_ref: '' },
        }),
      ),
    ).toThrow(CatalogSchemaError);
    expect(() =>
      adaptCatalogListing(
        listing({
          price: { ...listing().price, display_selling_price: '' },
        }),
      ),
    ).toThrow(CatalogSchemaError);
  });

  test('renders a non-discounted server price when MRP is absent', () => {
    const withoutMRP = listing({
      price: {
        mrp_paise: null,
        selling_price_paise: 9900,
        display_mrp: '',
        display_selling_price: '₹99.00',
      },
    });

    expect(adaptCatalogListing(withoutMRP).variants[0]).toEqual(
      expect.objectContaining({
        price: 9900,
        mrp: 9900,
        displayPrice: '₹99.00',
      }),
    );
    expect(adaptCatalogListing(withoutMRP).variants[0]).not.toHaveProperty(
      'displayOriginalPrice',
    );
  });

  test('builds the donor category hierarchy from current server IDs', () => {
    const categories = adaptCatalogCategories([
      {
        category_id: '22222222-2222-4222-8222-222222222222',
        parent_category_id: '11111111-1111-4111-8111-111111111111',
        display_name: 'Rice',
        sort_order: 20,
      },
      {
        category_id: '11111111-1111-4111-8111-111111111111',
        display_name: 'Groceries',
        sort_order: 10,
      },
    ]);

    expect(categories).toEqual([
      {
        id: '11111111-1111-4111-8111-111111111111',
        name: 'Groceries',
        image: '',
        subcategories: [
          {
            id: '22222222-2222-4222-8222-222222222222',
            name: 'Rice',
            image: '',
          },
        ],
      },
    ]);
  });
});
