-- +goose Up
CREATE TABLE IF NOT EXISTS store (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  name TEXT NOT NULL,
  status TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id),
  CONSTRAINT store_status_check CHECK (status IN ('setup', 'active', 'paused', 'closed'))
);

CREATE TABLE IF NOT EXISTS outlet (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  name TEXT NOT NULL,
  status TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, outlet_id),
  CONSTRAINT outlet_status_check CHECK (status IN ('setup', 'active', 'paused', 'closed')),
  CONSTRAINT outlet_store_fkey FOREIGN KEY (tenant_id, store_id) REFERENCES store (tenant_id, store_id)
);

CREATE TABLE IF NOT EXISTS category (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  category_id UUID NOT NULL,
  parent_category_id UUID,
  display_name TEXT NOT NULL,
  sort_order INTEGER NOT NULL DEFAULT 0,
  status TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, category_id),
  CONSTRAINT category_outlet_fkey FOREIGN KEY (tenant_id, store_id, outlet_id) REFERENCES outlet (tenant_id, store_id, outlet_id),
  CONSTRAINT category_parent_fkey FOREIGN KEY (tenant_id, store_id, outlet_id, parent_category_id) REFERENCES category (tenant_id, store_id, outlet_id, category_id),
  CONSTRAINT category_status_check CHECK (status IN ('active', 'hidden'))
);

CREATE TABLE IF NOT EXISTS product (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  product_id UUID NOT NULL,
  display_name TEXT NOT NULL,
  brand TEXT,
  pack_size TEXT NOT NULL,
  unit_of_measure TEXT NOT NULL,
  barcode TEXT,
  local_sku TEXT,
  image_upload_id UUID,
  status TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, product_id),
  CONSTRAINT product_outlet_fkey FOREIGN KEY (tenant_id, store_id, outlet_id) REFERENCES outlet (tenant_id, store_id, outlet_id),
  CONSTRAINT product_status_check CHECK (status IN ('draft', 'published', 'hidden', 'archived'))
);

CREATE TABLE IF NOT EXISTS listing (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  listing_id UUID NOT NULL,
  product_id UUID NOT NULL,
  category_id UUID NOT NULL,
  mrp_paise INTEGER,
  selling_price_paise INTEGER,
  is_orderable BOOLEAN NOT NULL DEFAULT false,
  status TEXT NOT NULL,
  source_import_run_id UUID NOT NULL,
  version BIGINT NOT NULL DEFAULT 1,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, listing_id),
  CONSTRAINT listing_product_fkey FOREIGN KEY (tenant_id, store_id, outlet_id, product_id) REFERENCES product (tenant_id, store_id, outlet_id, product_id),
  CONSTRAINT listing_category_fkey FOREIGN KEY (tenant_id, store_id, outlet_id, category_id) REFERENCES category (tenant_id, store_id, outlet_id, category_id),
  CONSTRAINT listing_status_check CHECK (status IN ('draft', 'published', 'hidden', 'out_of_stock', 'archived')),
  CONSTRAINT listing_mrp_paise_non_negative_check CHECK (mrp_paise IS NULL OR mrp_paise >= 0),
  CONSTRAINT listing_selling_price_paise_non_negative_check CHECK (selling_price_paise IS NULL OR selling_price_paise >= 0),
  CONSTRAINT listing_published_selling_price_required_check CHECK (
    status <> 'published' OR selling_price_paise IS NOT NULL
  ),
  CONSTRAINT listing_selling_price_not_above_mrp_check CHECK (
    mrp_paise IS NULL OR selling_price_paise IS NULL OR selling_price_paise <= mrp_paise
  ),
  CONSTRAINT listing_version_positive_check CHECK (version >= 1)
);

CREATE TABLE IF NOT EXISTS stock_snapshot (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  stock_snapshot_id UUID NOT NULL,
  listing_id UUID NOT NULL,
  quantity_available TEXT NOT NULL,
  stock_state TEXT NOT NULL,
  source_import_run_id UUID NOT NULL,
  freshness_at TIMESTAMPTZ NOT NULL,
  version BIGINT NOT NULL DEFAULT 1,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, stock_snapshot_id),
  CONSTRAINT stock_snapshot_listing_fkey FOREIGN KEY (tenant_id, store_id, outlet_id, listing_id) REFERENCES listing (tenant_id, store_id, outlet_id, listing_id),
  CONSTRAINT stock_snapshot_listing_unique UNIQUE (tenant_id, store_id, outlet_id, listing_id),
  CONSTRAINT stock_snapshot_quantity_available_fixed_scale_check CHECK (quantity_available ~ '^(0|[1-9][0-9]*)\.[0-9]{3}$'),
  CONSTRAINT stock_snapshot_stock_state_check CHECK (stock_state IN ('in_stock', 'low_stock', 'out_of_stock', 'unknown', 'paused')),
  CONSTRAINT stock_snapshot_version_positive_check CHECK (version >= 1)
);

CREATE TABLE IF NOT EXISTS catalog_publish_ledger (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  publish_ledger_id UUID NOT NULL,
  source_import_run_id UUID NOT NULL,
  actor_id TEXT NOT NULL,
  approved_by_actor_id TEXT NOT NULL,
  approved_at TIMESTAMPTZ NOT NULL,
  classification TEXT NOT NULL,
  before_hash TEXT NOT NULL,
  after_hash TEXT NOT NULL,
  category_row_count INTEGER NOT NULL DEFAULT 0,
  product_row_count INTEGER NOT NULL DEFAULT 0,
  listing_row_count INTEGER NOT NULL DEFAULT 0,
  stock_row_count INTEGER NOT NULL DEFAULT 0,
  category_created_count INTEGER NOT NULL DEFAULT 0,
  category_updated_count INTEGER NOT NULL DEFAULT 0,
  product_created_count INTEGER NOT NULL DEFAULT 0,
  product_updated_count INTEGER NOT NULL DEFAULT 0,
  listing_created_count INTEGER NOT NULL DEFAULT 0,
  listing_updated_count INTEGER NOT NULL DEFAULT 0,
  stock_created_count INTEGER NOT NULL DEFAULT 0,
  stock_updated_count INTEGER NOT NULL DEFAULT 0,
  idempotency_key_hash TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, publish_ledger_id),
  CONSTRAINT catalog_publish_ledger_outlet_fkey FOREIGN KEY (tenant_id, store_id, outlet_id) REFERENCES outlet (tenant_id, store_id, outlet_id),
  CONSTRAINT catalog_publish_ledger_classification_check CHECK (classification IN ('applied', 'failed', 'repair_required', 'rolled_forward', 'rolled_back')),
  CONSTRAINT catalog_publish_ledger_hash_shape_check CHECK (
    before_hash ~ '^sha256:[0-9a-f]{64}$' AND after_hash ~ '^sha256:[0-9a-f]{64}$'
    AND idempotency_key_hash ~ '^sha256:[0-9a-f]{64}$'
  ),
  CONSTRAINT catalog_publish_ledger_counts_non_negative_check CHECK (
    category_row_count >= 0 AND product_row_count >= 0 AND listing_row_count >= 0 AND stock_row_count >= 0
    AND category_created_count >= 0 AND category_updated_count >= 0
    AND product_created_count >= 0 AND product_updated_count >= 0
    AND listing_created_count >= 0 AND listing_updated_count >= 0
    AND stock_created_count >= 0 AND stock_updated_count >= 0
  ),
  CONSTRAINT catalog_publish_ledger_mutation_counts_match_check CHECK (
    classification <> 'applied'
    OR (
      category_created_count + category_updated_count = category_row_count
      AND product_created_count + product_updated_count = product_row_count
      AND listing_created_count + listing_updated_count = listing_row_count
      AND stock_created_count + stock_updated_count = stock_row_count
    )
  ),
  CONSTRAINT catalog_publish_ledger_actor_separation_check CHECK (btrim(actor_id) <> btrim(approved_by_actor_id)),
  CONSTRAINT catalog_publish_ledger_approval_actor_check CHECK (
    approved_by_actor_id ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    OR approved_by_actor_id ~ '^(owner|manager|operator|tenant_member|platform_member|human):[A-Za-z0-9][A-Za-z0-9_-]{0,127}$'
  )
);

CREATE TABLE IF NOT EXISTS catalog_publish_approval_evidence (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  source_import_run_id UUID NOT NULL,
  approved_evidence_ref TEXT NOT NULL,
  approved_evidence_hash TEXT NOT NULL,
  approved_rows_hash TEXT NOT NULL,
  approved_by_actor_id TEXT NOT NULL,
  approved_at TIMESTAMPTZ NOT NULL,
  approved_row_count INTEGER NOT NULL,
  state TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, source_import_run_id, approved_evidence_ref),
  CONSTRAINT catalog_publish_approval_evidence_outlet_fkey FOREIGN KEY (tenant_id, store_id, outlet_id) REFERENCES outlet (tenant_id, store_id, outlet_id),
  CONSTRAINT catalog_publish_approval_evidence_ref_check CHECK (approved_evidence_ref ~ '^approval:[A-Za-z0-9][A-Za-z0-9_-]{0,127}$'),
  CONSTRAINT catalog_publish_approval_evidence_hash_check CHECK (
    approved_evidence_hash ~ '^sha256:[0-9a-f]{64}$'
    AND approved_rows_hash ~ '^sha256:[0-9a-f]{64}$'
  ),
  CONSTRAINT catalog_publish_approval_evidence_state_check CHECK (state IN ('approved', 'revoked', 'superseded')),
  CONSTRAINT catalog_publish_approval_evidence_count_check CHECK (approved_row_count >= 0),
  CONSTRAINT catalog_publish_approval_evidence_actor_check CHECK (
    approved_by_actor_id ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    OR approved_by_actor_id ~ '^(owner|manager|operator|tenant_member|platform_member|human):[A-Za-z0-9][A-Za-z0-9_-]{0,127}$'
  )
);

CREATE INDEX IF NOT EXISTS category_scope_sort_idx ON category (tenant_id, store_id, outlet_id, status, sort_order, display_name);
CREATE INDEX IF NOT EXISTS product_barcode_lookup_idx ON product (tenant_id, store_id, outlet_id, barcode) WHERE barcode IS NOT NULL;
CREATE INDEX IF NOT EXISTS product_local_sku_lookup_idx ON product (tenant_id, store_id, outlet_id, local_sku) WHERE local_sku IS NOT NULL;
CREATE INDEX IF NOT EXISTS product_barcode_duplicate_review_idx ON product (tenant_id, store_id, outlet_id, barcode, product_id) WHERE barcode IS NOT NULL;
CREATE INDEX IF NOT EXISTS product_local_sku_duplicate_review_idx ON product (tenant_id, store_id, outlet_id, local_sku, product_id) WHERE local_sku IS NOT NULL;
CREATE INDEX IF NOT EXISTS listing_published_category_idx ON listing (tenant_id, store_id, outlet_id, category_id, version) WHERE status = 'published';
CREATE INDEX IF NOT EXISTS listing_source_import_run_idx ON listing (tenant_id, store_id, outlet_id, source_import_run_id) WHERE source_import_run_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS stock_snapshot_listing_idx ON stock_snapshot (tenant_id, store_id, outlet_id, listing_id);
CREATE INDEX IF NOT EXISTS stock_snapshot_source_import_run_idx ON stock_snapshot (tenant_id, store_id, outlet_id, source_import_run_id) WHERE source_import_run_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS catalog_publish_ledger_source_import_run_idx ON catalog_publish_ledger (tenant_id, store_id, outlet_id, source_import_run_id, created_at DESC);
CREATE INDEX IF NOT EXISTS catalog_publish_approval_evidence_source_import_run_idx ON catalog_publish_approval_evidence (tenant_id, store_id, outlet_id, source_import_run_id, state, created_at DESC);

ALTER TABLE store ENABLE ROW LEVEL SECURITY;
ALTER TABLE store FORCE ROW LEVEL SECURITY;
ALTER TABLE outlet ENABLE ROW LEVEL SECURITY;
ALTER TABLE outlet FORCE ROW LEVEL SECURITY;
ALTER TABLE category ENABLE ROW LEVEL SECURITY;
ALTER TABLE category FORCE ROW LEVEL SECURITY;
ALTER TABLE product ENABLE ROW LEVEL SECURITY;
ALTER TABLE product FORCE ROW LEVEL SECURITY;
ALTER TABLE listing ENABLE ROW LEVEL SECURITY;
ALTER TABLE listing FORCE ROW LEVEL SECURITY;
ALTER TABLE stock_snapshot ENABLE ROW LEVEL SECURITY;
ALTER TABLE stock_snapshot FORCE ROW LEVEL SECURITY;
ALTER TABLE catalog_publish_ledger ENABLE ROW LEVEL SECURITY;
ALTER TABLE catalog_publish_ledger FORCE ROW LEVEL SECURITY;
ALTER TABLE catalog_publish_approval_evidence ENABLE ROW LEVEL SECURITY;
ALTER TABLE catalog_publish_approval_evidence FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS store_tenant_isolation ON store;
CREATE POLICY store_tenant_isolation ON store
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

DROP POLICY IF EXISTS outlet_tenant_isolation ON outlet;
CREATE POLICY outlet_tenant_isolation ON outlet
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

DROP POLICY IF EXISTS category_tenant_isolation ON category;
CREATE POLICY category_tenant_isolation ON category
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

DROP POLICY IF EXISTS product_tenant_isolation ON product;
CREATE POLICY product_tenant_isolation ON product
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

DROP POLICY IF EXISTS listing_tenant_isolation ON listing;
CREATE POLICY listing_tenant_isolation ON listing
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

DROP POLICY IF EXISTS stock_snapshot_tenant_isolation ON stock_snapshot;
CREATE POLICY stock_snapshot_tenant_isolation ON stock_snapshot
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

DROP POLICY IF EXISTS catalog_publish_ledger_tenant_isolation ON catalog_publish_ledger;
CREATE POLICY catalog_publish_ledger_tenant_isolation ON catalog_publish_ledger
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

DROP POLICY IF EXISTS catalog_publish_approval_evidence_tenant_isolation ON catalog_publish_approval_evidence;
CREATE POLICY catalog_publish_approval_evidence_tenant_isolation ON catalog_publish_approval_evidence
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

-- +goose Down
-- Expand-only catalog foundation migration. Catalog rows and ledgers are preserved.
