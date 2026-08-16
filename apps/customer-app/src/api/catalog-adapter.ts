import type { components } from '@zapna/api-client-ts';

import type { Category, Product } from './types';

export type CatalogCategoryWire =
  components['schemas']['CatalogCategoryResponse'];
export type CatalogListingWire =
  components['schemas']['CatalogListingSummary'];
export type CatalogListingDetailWire =
  components['schemas']['CatalogListingDetail'];

export class CatalogSchemaError extends Error {
  override name = 'CatalogSchemaError';
}

export function adaptCatalogCategories(rows: readonly CatalogCategoryWire[]): Category[] {
  const children = new Map<string, CatalogCategoryWire[]>();
  const roots: CatalogCategoryWire[] = [];
  for (const row of rows) {
    if (row.parent_category_id) {
      children.set(row.parent_category_id, [
        ...(children.get(row.parent_category_id) ?? []),
        row,
      ]);
    } else {
      roots.push(row);
    }
  }

  const sorted = (values: CatalogCategoryWire[]) =>
    [...values].sort(
      (left, right) =>
        left.sort_order - right.sort_order ||
        left.display_name.localeCompare(right.display_name) ||
        left.category_id.localeCompare(right.category_id),
    );

  return sorted(roots).map((root) => ({
    id: root.category_id,
    name: root.display_name,
    image: '',
    subcategories: sorted(children.get(root.category_id) ?? []).map((child) => ({
      id: child.category_id,
      name: child.display_name,
      image: '',
    })),
  }));
}

export function adaptCatalogListing(row: CatalogListingWire | CatalogListingDetailWire): Product {
  const { product, category, price, stock } = row;
  const sellingPricePaise = price.selling_price_paise;
  const mrpPaise = price.mrp_paise;
  if (
    !row.listing_id.trim() ||
    !product.display_name.trim() ||
    !category.category_id.trim() ||
    !product.primary_image_ref.trim() ||
    sellingPricePaise === null ||
    !Number.isSafeInteger(sellingPricePaise) ||
    (mrpPaise !== null && !Number.isSafeInteger(mrpPaise)) ||
    !price.display_selling_price.trim() ||
    (mrpPaise !== null &&
      mrpPaise > sellingPricePaise &&
      !price.display_mrp.trim())
  ) {
    throw new CatalogSchemaError('malformed catalog listing');
  }
  const effectiveMRPPaise = mrpPaise ?? sellingPricePaise;

  return {
    id: row.listing_id,
    name: product.display_name,
    images: [product.primary_image_ref],
    categoryId: category.category_id,
    subcategoryId: category.category_id,
    etaMins: 0,
    ...(product.brand ? { brand: product.brand } : {}),
    soldOut: !row.is_orderable,
    variants: [
      {
        id: row.listing_id,
        label: product.pack_size,
        price: sellingPricePaise,
        mrp: effectiveMRPPaise,
        displayPrice: price.display_selling_price,
        ...(mrpPaise !== null &&
        mrpPaise > sellingPricePaise
          ? { displayOriginalPrice: price.display_mrp }
          : {}),
        unitLabel: product.pack_size,
        inStock: row.is_orderable && stock.state === 'in_stock',
      },
    ],
  };
}
