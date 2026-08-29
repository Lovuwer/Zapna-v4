import postgres from "postgres";
import { PHASE1_TAXONOMY } from "./phase1-taxonomy.js";

export type StoreListingSourceFacts = Readonly<{
  sourceProductIdentity: string;
  itemCode: string | null;
  barcode: string | null;
  rawName: string;
  rawCategory: string | null;
  sellingPricePaise: number;
  mrpPaise: number | null;
  stockQuantity: number;
  onlineStockQuantity: number;
  available: boolean;
}>;

export interface CatalogVariantRecord {
  id: string;
  label: string;
  price: number;
  mrp: number;
  displayPrice: string;
  displayOriginalPrice?: string;
  displayDiscount?: string;
  unitLabel: string;
  inStock: boolean;
  packBaseQuantity?: number;
  /** Store-private source/commerce evidence; never serialized by the customer catalog. */
  source?: StoreListingSourceFacts;
}

export interface CatalogProductRecord {
  id: string;
  name: string;
  images: readonly string[];
  categoryId: string;
  subcategoryId?: string;
  etaMins: number;
  brand?: string;
  isVeg?: boolean;
  tagline?: string;
  variants: readonly CatalogVariantRecord[];
}

export type CatalogPublicationIssue = Readonly<{
  code: string;
  field: string;
  message: string;
}>;

export type CatalogPublicationRowRecord = Readonly<{
  sourceRowNumber: number;
  sourceProductIdentity: string | null;
  status: "published" | "unpublished";
  productId?: string;
  listingId?: string;
  errors: readonly CatalogPublicationIssue[];
  warnings: readonly CatalogPublicationIssue[];
}>;

export type CatalogPublicationResultRecord = Readonly<{
  summary: Readonly<{
    total: number;
    published: number;
    unpublished: number;
  }>;
  rows: readonly CatalogPublicationRowRecord[];
}>;

export type CatalogScopeRecord = Readonly<{
  publicationKey: string;
  products: readonly CatalogProductRecord[];
  result: CatalogPublicationResultRecord;
}>;

export type CatalogState = Readonly<{
  readScope(storeId: string, outletId: string): Promise<CatalogScopeRecord | null>;
  publishFirstScope(
    storeId: string,
    outletId: string,
    record: CatalogScopeRecord,
  ): Promise<Readonly<{ created: boolean; record: CatalogScopeRecord }>>;
  replaceScopeIfCurrent(
    storeId: string,
    outletId: string,
    expectedPublicationKey: string,
    record: CatalogScopeRecord,
  ): Promise<Readonly<{ replaced: boolean; record: CatalogScopeRecord }>>;
  close(): Promise<void>;
}>;

function cloneRecord(record: CatalogScopeRecord): CatalogScopeRecord {
  return structuredClone(record);
}

function scopeKey(storeId: string, outletId: string): string {
  return `${storeId.length}:${storeId}${outletId.length}:${outletId}`;
}

export function createCatalogState(): CatalogState {
  const scopes = new Map<string, CatalogScopeRecord>();
  return {
    async readScope(storeId, outletId) {
      const record = scopes.get(scopeKey(storeId, outletId));
      return record ? cloneRecord(record) : null;
    },
    async publishFirstScope(storeId, outletId, record) {
      const key = scopeKey(storeId, outletId);
      const existing = scopes.get(key);
      if (existing) return { created: false, record: cloneRecord(existing) };

      const stored = cloneRecord(record);
      scopes.set(key, stored);
      return { created: true, record: cloneRecord(stored) };
    },
    async replaceScopeIfCurrent(storeId, outletId, expectedPublicationKey, record) {
      const key = scopeKey(storeId, outletId);
      const current = scopes.get(key);
      if (!current) throw new Error("catalog scope does not exist");
      if (current.publicationKey !== expectedPublicationKey) {
        return { replaced: false, record: cloneRecord(current) };
      }
      const stored = cloneRecord(record);
      scopes.set(key, stored);
      return { replaced: true, record: cloneRecord(stored) };
    },
    async close() {},
  };
}

type SqlClient = ReturnType<typeof postgres>;

type PublicationRow = Readonly<{
  publication_key: string;
  result_json: CatalogPublicationResultRecord;
}>;

type ProductRow = Readonly<{
  product_id: string;
  presentation_json: Omit<CatalogProductRecord, "variants">;
}>;

type ListingRow = Readonly<{
  product_id: string;
  listing_json: CatalogVariantRecord;
}>;

export function createPostgresCatalogState(
  connectionString = process.env.ZAPNA_V5_DATABASE_URL ?? process.env.DATABASE_URL,
): CatalogState {
  let sql: SqlClient | null = null;
  let schemaReady: Promise<void> | null = null;

  const client = (): SqlClient => {
    if (!connectionString?.trim()) {
      throw new Error("ZAPNA_V5_DATABASE_URL or DATABASE_URL is required for durable v5 catalog persistence");
    }
    sql ??= postgres(connectionString, { max: 5 });
    return sql;
  };

  const ensureSchema = async (): Promise<SqlClient> => {
    const db = client();
    schemaReady ??= (async () => {
      await db`
        CREATE TABLE IF NOT EXISTS zapna_v5_catalog_categories (
          category_id text PRIMARY KEY,
          display_name text NOT NULL,
          parent_category_id text,
          sort_order integer NOT NULL
        )
      `;
      for (const category of PHASE1_TAXONOMY) {
        await db`
          INSERT INTO zapna_v5_catalog_categories (
            category_id,
            display_name,
            parent_category_id,
            sort_order
          ) VALUES (
            ${category.categoryId},
            ${category.displayName},
            ${category.parentCategoryId ?? null},
            ${category.sortOrder}
          )
          ON CONFLICT (category_id) DO UPDATE SET
            display_name = EXCLUDED.display_name,
            parent_category_id = EXCLUDED.parent_category_id,
            sort_order = EXCLUDED.sort_order
        `;
      }
      await db`
        CREATE TABLE IF NOT EXISTS zapna_v5_catalog_publications (
          store_id text NOT NULL,
          outlet_id text NOT NULL,
          publication_key text NOT NULL,
          result_json jsonb NOT NULL,
          created_at timestamptz NOT NULL DEFAULT now(),
          PRIMARY KEY (store_id, outlet_id)
        )
      `;
      await db`
        CREATE TABLE IF NOT EXISTS zapna_v5_catalog_products (
          store_id text NOT NULL,
          outlet_id text NOT NULL,
          product_id text NOT NULL,
          sort_index integer NOT NULL,
          presentation_json jsonb NOT NULL,
          PRIMARY KEY (store_id, outlet_id, product_id),
          FOREIGN KEY (store_id, outlet_id)
            REFERENCES zapna_v5_catalog_publications (store_id, outlet_id)
            ON DELETE RESTRICT
        )
      `;
      await db`
        CREATE TABLE IF NOT EXISTS zapna_v5_store_listings (
          store_id text NOT NULL,
          outlet_id text NOT NULL,
          listing_id text NOT NULL,
          product_id text NOT NULL,
          sort_index integer NOT NULL,
          source_product_identity text NOT NULL,
          listing_json jsonb NOT NULL,
          PRIMARY KEY (store_id, outlet_id, listing_id),
          UNIQUE (store_id, outlet_id, source_product_identity),
          FOREIGN KEY (store_id, outlet_id, product_id)
            REFERENCES zapna_v5_catalog_products (store_id, outlet_id, product_id)
            ON DELETE RESTRICT
        )
      `;
    })();
    await schemaReady;
    return db;
  };

  const readScopeWith = async (
    db: SqlClient,
    storeId: string,
    outletId: string,
  ): Promise<CatalogScopeRecord | null> => {
    const publications = await db<PublicationRow[]>`
      SELECT publication_key, result_json
      FROM zapna_v5_catalog_publications
      WHERE store_id = ${storeId} AND outlet_id = ${outletId}
      LIMIT 1
    `;
    const publication = publications[0];
    if (!publication) return null;

    const productRows = await db<ProductRow[]>`
      SELECT product_id, presentation_json
      FROM zapna_v5_catalog_products
      WHERE store_id = ${storeId} AND outlet_id = ${outletId}
      ORDER BY sort_index ASC, product_id ASC
    `;
    const listingRows = await db<ListingRow[]>`
      SELECT product_id, listing_json
      FROM zapna_v5_store_listings
      WHERE store_id = ${storeId} AND outlet_id = ${outletId}
      ORDER BY sort_index ASC, listing_id ASC
    `;

    const listingsByProduct = new Map<string, CatalogVariantRecord[]>();
    for (const row of listingRows) {
      const listings = listingsByProduct.get(row.product_id) ?? [];
      listings.push(row.listing_json);
      listingsByProduct.set(row.product_id, listings);
    }

    return {
      publicationKey: publication.publication_key,
      result: publication.result_json,
      products: productRows.map((row) => ({
        ...row.presentation_json,
        variants: listingsByProduct.get(row.product_id) ?? [],
      })),
    };
  };

  return {
    async readScope(storeId, outletId) {
      const db = await ensureSchema();
      return readScopeWith(db, storeId, outletId);
    },
    async publishFirstScope(storeId, outletId, record) {
      const db = await ensureSchema();
      const created = await db.begin(async (tx) => {
        const inserted = await tx<Readonly<{ publication_key: string }>[]>`
          INSERT INTO zapna_v5_catalog_publications (
            store_id,
            outlet_id,
            publication_key,
            result_json
          ) VALUES (
            ${storeId},
            ${outletId},
            ${record.publicationKey},
            ${tx.json(record.result)}
          )
          ON CONFLICT (store_id, outlet_id) DO NOTHING
          RETURNING publication_key
        `;

        if (inserted.length === 0) return false;

        for (const [productIndex, product] of record.products.entries()) {
          const { variants, ...presentation } = product;
          await tx`
            INSERT INTO zapna_v5_catalog_products (
              store_id,
              outlet_id,
              product_id,
              sort_index,
              presentation_json
            ) VALUES (
              ${storeId},
              ${outletId},
              ${product.id},
              ${productIndex},
              ${tx.json(presentation)}
            )
          `;

          for (const [listingIndex, listing] of variants.entries()) {
            if (!listing.source) {
              throw new Error("published Store Listing is missing private source identity facts");
            }
            await tx`
              INSERT INTO zapna_v5_store_listings (
                store_id,
                outlet_id,
                listing_id,
                product_id,
                sort_index,
                source_product_identity,
                listing_json
              ) VALUES (
                ${storeId},
                ${outletId},
                ${listing.id},
                ${product.id},
                ${listingIndex},
                ${listing.source.sourceProductIdentity},
                ${tx.json({ ...listing })}
              )
            `;
          }
        }

        return true;
      });

      if (!created) {
        const existing = await readScopeWith(db, storeId, outletId);
        if (!existing) throw new Error("catalog publication conflict resolved without a persisted scope");
        return { created: false, record: cloneRecord(existing) };
      }

      return { created: true, record: cloneRecord(record) };
    },
    async replaceScopeIfCurrent(storeId, outletId, expectedPublicationKey, record) {
      const db = await ensureSchema();
      const replaced = await db.begin(async (tx) => {
        const updated = await tx<Readonly<{ publication_key: string }>[]>`
          UPDATE zapna_v5_catalog_publications
          SET publication_key = ${record.publicationKey},
              result_json = ${tx.json(record.result)}
          WHERE store_id = ${storeId}
            AND outlet_id = ${outletId}
            AND publication_key = ${expectedPublicationKey}
          RETURNING publication_key
        `;
        if (updated.length === 0) return false;

        for (const [productIndex, product] of record.products.entries()) {
          const { variants, ...presentation } = product;
          await tx`
            INSERT INTO zapna_v5_catalog_products (
              store_id,
              outlet_id,
              product_id,
              sort_index,
              presentation_json
            ) VALUES (
              ${storeId},
              ${outletId},
              ${product.id},
              ${productIndex},
              ${tx.json(presentation)}
            )
            ON CONFLICT (store_id, outlet_id, product_id) DO UPDATE SET
              sort_index = EXCLUDED.sort_index,
              presentation_json = EXCLUDED.presentation_json
          `;

          for (const [listingIndex, listing] of variants.entries()) {
            if (!listing.source) {
              throw new Error("published Store Listing is missing private source identity facts");
            }
            await tx`
              INSERT INTO zapna_v5_store_listings (
                store_id,
                outlet_id,
                listing_id,
                product_id,
                sort_index,
                source_product_identity,
                listing_json
              ) VALUES (
                ${storeId},
                ${outletId},
                ${listing.id},
                ${product.id},
                ${listingIndex},
                ${listing.source.sourceProductIdentity},
                ${tx.json({ ...listing })}
              )
              ON CONFLICT (store_id, outlet_id, listing_id) DO UPDATE SET
                product_id = EXCLUDED.product_id,
                sort_index = EXCLUDED.sort_index,
                source_product_identity = EXCLUDED.source_product_identity,
                listing_json = EXCLUDED.listing_json
            `;
          }
        }
        return true;
      });
      if (replaced) return { replaced: true, record: cloneRecord(record) };

      const current = await readScopeWith(db, storeId, outletId);
      if (!current) throw new Error("catalog scope does not exist");
      return { replaced: false, record: cloneRecord(current) };
    },
    async close() {
      if (!sql) return;
      const current = sql;
      sql = null;
      schemaReady = null;
      await current.end({ timeout: 5 });
    },
  };
}
