package catalog

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
)

type PublishApplyDataSource interface {
	WithTenant(context.Context, coredb.TenantContext, func(context.Context, PublishApplyQueries) error) error
	RecordRepairRequired(context.Context, coredb.TenantContext, CatalogScope, coredb.InsertCatalogPublishLedgerParams, func(coredb.CatalogPublishLedger) audit.Entry) error
}

type PublishApplyQueries interface {
	LockCatalogPublishScope(context.Context, CatalogScope) error
	ReadApprovedPublish(context.Context, PublishApprovalLookup) (PublishApprovedApplyRecord, error)
	ReadCatalogPublishStateHash(context.Context, CatalogScope) (string, error)
	CatalogPublishEntityExists(context.Context, CatalogScope, PublishEntityKind, string) (bool, error)
	UpsertCatalogCategory(context.Context, coredb.UpsertCatalogCategoryParams) (coredb.CatalogCategory, error)
	UpsertCatalogProduct(context.Context, coredb.UpsertCatalogProductParams) (coredb.CatalogProduct, error)
	UpsertCatalogListing(context.Context, coredb.UpsertCatalogListingParams) (coredb.CatalogListing, error)
	UpsertStockSnapshot(context.Context, coredb.UpsertStockSnapshotParams) (coredb.StockSnapshot, error)
	InsertCatalogPublishLedger(context.Context, coredb.InsertCatalogPublishLedgerParams) (coredb.CatalogPublishLedger, error)
	AppendAudit(context.Context, audit.Entry) error
}

func NewPublishApplyPostgresDataSource(beginner any) PublishApplyDataSource {
	return publishApplyPostgresDataSource{beginner: beginner}
}

type publishApplyPostgresDataSource struct {
	beginner any
}

func (s publishApplyPostgresDataSource) WithTenant(ctx context.Context, tenant coredb.TenantContext, fn func(context.Context, PublishApplyQueries) error) error {
	return coredb.WithTenant(ctx, s.beginner, tenant, func(ctx context.Context, tx coredb.Tx) error {
		return fn(ctx, newPublishApplyPostgresQueries(tx))
	})
}

func (s publishApplyPostgresDataSource) ReadApprovedPublish(ctx context.Context, lookup PublishApprovalLookup) (PublishApprovedApplyRecord, error) {
	tenant := coredb.TenantContext{
		TenantID:  lookup.TenantID,
		RequestID: lookup.RequestID,
		ActorID:   lookup.ActorID,
	}
	var record PublishApprovedApplyRecord
	err := coredb.WithTenant(ctx, s.beginner, tenant, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT tenant_id::text, store_id::text, outlet_id::text,
			       source_import_run_id::text, approved_evidence_ref,
			       approved_evidence_hash, approved_rows_hash, approved_by_actor_id,
			       approved_at, approved_row_count, state
			FROM catalog_publish_approval_evidence
			WHERE tenant_id = $1::uuid
			  AND store_id = $2::uuid
			  AND outlet_id = $3::uuid
			  AND source_import_run_id = $4::uuid
			  AND approved_evidence_ref = $5
			  AND state = 'approved'
		`, lookup.TenantID, lookup.StoreID, lookup.OutletID, lookup.SourceImportRunID, lookup.ApprovedEvidenceRef).Scan(
			&record.TenantID,
			&record.StoreID,
			&record.OutletID,
			&record.SourceImportRunID,
			&record.ApprovedEvidenceRef,
			&record.ApprovedEvidenceHash,
			&record.ApprovedRowsHash,
			&record.ApprovedByActorID,
			&record.ApprovedAt,
			&record.ApprovedRowCount,
			&record.State,
		)
	})
	return record, err
}

func (s publishApplyPostgresDataSource) RecordRepairRequired(ctx context.Context, tenant coredb.TenantContext, scope CatalogScope, arg coredb.InsertCatalogPublishLedgerParams, auditEntry func(coredb.CatalogPublishLedger) audit.Entry) error {
	if auditEntry == nil {
		return errors.New("catalog publish repair audit entry builder unavailable")
	}
	var ledger coredb.CatalogPublishLedger
	if err := coredb.WithTenant(ctx, s.beginner, tenant, func(ctx context.Context, tx coredb.Tx) error {
		queries := newPublishApplyPostgresQueries(tx)
		if err := queries.LockCatalogPublishScope(ctx, scope); err != nil {
			return err
		}
		stateHash, err := queries.ReadCatalogPublishStateHash(ctx, scope)
		if err != nil {
			return err
		}
		arg.BeforeHash = stateHash
		arg.AfterHash = stateHash
		arg.Classification = PublishClassificationRepairRequired
		insertedLedger, insertErr := queries.InsertCatalogPublishLedger(ctx, arg)
		if insertErr != nil {
			return insertErr
		}
		ledger = insertedLedger
		return nil
	}); err != nil {
		return err
	}
	return coredb.WithTenant(ctx, s.beginner, tenant, func(ctx context.Context, tx coredb.Tx) error {
		queries := newPublishApplyPostgresQueries(tx)
		return queries.AppendAudit(ctx, auditEntry(ledger))
	})
}

type publishApplyPostgresQueries struct {
	tx      coredb.Tx
	catalog *coredb.V2024Queries
	shared  *coredb.Queries
}

func newPublishApplyPostgresQueries(tx coredb.Tx) publishApplyPostgresQueries {
	return publishApplyPostgresQueries{
		tx:      tx,
		catalog: coredb.NewV2024Queries(tx),
		shared:  coredb.New(tx),
	}
}

func (q publishApplyPostgresQueries) LockCatalogPublishScope(ctx context.Context, scope CatalogScope) error {
	var locked int
	return q.tx.QueryRow(ctx, `
		SELECT 1
		FROM outlet
		WHERE tenant_id = $1::uuid
		  AND store_id = $2::uuid
		  AND outlet_id = $3::uuid
		FOR UPDATE
	`, scope.TenantID, scope.StoreID, scope.OutletID).Scan(&locked)
}

func (q publishApplyPostgresQueries) ReadApprovedPublish(ctx context.Context, lookup PublishApprovalLookup) (PublishApprovedApplyRecord, error) {
	var record PublishApprovedApplyRecord
	err := q.tx.QueryRow(ctx, `
		SELECT tenant_id::text, store_id::text, outlet_id::text,
		       source_import_run_id::text, approved_evidence_ref,
		       approved_evidence_hash, approved_rows_hash, approved_by_actor_id,
		       approved_at, approved_row_count, state
		FROM catalog_publish_approval_evidence
		WHERE tenant_id = $1::uuid
		  AND store_id = $2::uuid
		  AND outlet_id = $3::uuid
		  AND source_import_run_id = $4::uuid
		  AND approved_evidence_ref = $5
		  AND state = 'approved'
		FOR UPDATE
	`, lookup.TenantID, lookup.StoreID, lookup.OutletID, lookup.SourceImportRunID, lookup.ApprovedEvidenceRef).Scan(
		&record.TenantID,
		&record.StoreID,
		&record.OutletID,
		&record.SourceImportRunID,
		&record.ApprovedEvidenceRef,
		&record.ApprovedEvidenceHash,
		&record.ApprovedRowsHash,
		&record.ApprovedByActorID,
		&record.ApprovedAt,
		&record.ApprovedRowCount,
		&record.State,
	)
	return record, err
}

func (q publishApplyPostgresQueries) ReadCatalogPublishStateHash(ctx context.Context, scope CatalogScope) (string, error) {
	rows, err := q.tx.Query(ctx, `
		SELECT kind, id, payload
		FROM (
		  SELECT 'category' AS kind, category_id::text AS id,
		    jsonb_build_object(
		      'category_id', category_id::text,
		      'parent_category_id', parent_category_id::text,
		      'display_name', display_name,
		      'sort_order', sort_order,
		      'status', status
		    )::text AS payload
		  FROM category
		  WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid
		  UNION ALL
		  SELECT 'product' AS kind, product_id::text AS id,
		    jsonb_build_object(
		      'product_id', product_id::text,
		      'display_name', display_name,
		      'brand', brand,
		      'pack_size', pack_size,
		      'unit_of_measure', unit_of_measure,
		      'barcode', barcode,
		      'local_sku', local_sku,
		      'image_upload_id', image_upload_id::text,
		      'status', status
		    )::text AS payload
		  FROM product
		  WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid
		  UNION ALL
		  SELECT 'listing' AS kind, listing_id::text AS id,
		    jsonb_build_object(
		      'listing_id', listing_id::text,
		      'product_id', product_id::text,
		      'category_id', category_id::text,
		      'mrp_paise', mrp_paise,
		      'selling_price_paise', selling_price_paise,
		      'is_orderable', is_orderable,
		      'status', status,
		      'source_import_run_id', source_import_run_id::text,
		      'version', version
		    )::text AS payload
		  FROM listing
		  WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid
		  UNION ALL
		  SELECT 'stock' AS kind, listing_id::text AS id,
		    jsonb_build_object(
		      'stock_snapshot_id', stock_snapshot_id::text,
		      'listing_id', listing_id::text,
		      'quantity_available', quantity_available,
		      'stock_state', stock_state,
		      'source_import_run_id', source_import_run_id::text,
		      'freshness_at', to_char(freshness_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),
		      'version', version
		    )::text AS payload
		  FROM stock_snapshot
		  WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid
		) state
		ORDER BY kind, id, payload
	`, scope.TenantID, scope.StoreID, scope.OutletID)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	items := []publishStateItem{}
	for rows.Next() {
		var item publishStateItem
		if err := rows.Scan(&item.Kind, &item.ID, &item.Payload); err != nil {
			return "", err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	return publishStateHash(items), nil
}

func (q publishApplyPostgresQueries) CatalogPublishEntityExists(ctx context.Context, scope CatalogScope, kind PublishEntityKind, id string) (bool, error) {
	var query string
	switch kind {
	case PublishEntityCategory:
		query = `
			SELECT EXISTS (
				SELECT 1
				FROM category
				WHERE tenant_id = $1::uuid
				  AND store_id = $2::uuid
				  AND outlet_id = $3::uuid
				  AND category_id = $4::uuid
			)
		`
	case PublishEntityProduct:
		query = `
			SELECT EXISTS (
				SELECT 1
				FROM product
				WHERE tenant_id = $1::uuid
				  AND store_id = $2::uuid
				  AND outlet_id = $3::uuid
				  AND product_id = $4::uuid
			)
		`
	case PublishEntityListing:
		query = `
			SELECT EXISTS (
				SELECT 1
				FROM listing
				WHERE tenant_id = $1::uuid
				  AND store_id = $2::uuid
				  AND outlet_id = $3::uuid
				  AND listing_id = $4::uuid
			)
		`
	case PublishEntityStock:
		query = `
			SELECT EXISTS (
				SELECT 1
				FROM stock_snapshot
				WHERE tenant_id = $1::uuid
				  AND store_id = $2::uuid
				  AND outlet_id = $3::uuid
				  AND listing_id = $4::uuid
			)
		`
	default:
		return false, errors.New("catalog publish entity kind unsupported")
	}
	var exists bool
	err := q.tx.QueryRow(ctx, query, scope.TenantID, scope.StoreID, scope.OutletID, id).Scan(&exists)
	return exists, err
}

func (q publishApplyPostgresQueries) UpsertCatalogCategory(ctx context.Context, arg coredb.UpsertCatalogCategoryParams) (coredb.CatalogCategory, error) {
	return q.catalog.UpsertCatalogCategory(ctx, arg)
}

func (q publishApplyPostgresQueries) UpsertCatalogProduct(ctx context.Context, arg coredb.UpsertCatalogProductParams) (coredb.CatalogProduct, error) {
	return q.catalog.UpsertCatalogProduct(ctx, arg)
}

func (q publishApplyPostgresQueries) UpsertCatalogListing(ctx context.Context, arg coredb.UpsertCatalogListingParams) (coredb.CatalogListing, error) {
	return q.catalog.UpsertCatalogListing(ctx, arg)
}

func (q publishApplyPostgresQueries) UpsertStockSnapshot(ctx context.Context, arg coredb.UpsertStockSnapshotParams) (coredb.StockSnapshot, error) {
	return q.catalog.UpsertStockSnapshot(ctx, arg)
}

func (q publishApplyPostgresQueries) InsertCatalogPublishLedger(ctx context.Context, arg coredb.InsertCatalogPublishLedgerParams) (coredb.CatalogPublishLedger, error) {
	return q.catalog.InsertCatalogPublishLedger(ctx, arg)
}

func (q publishApplyPostgresQueries) AppendAudit(ctx context.Context, entry audit.Entry) error {
	if err := audit.ValidateEntry(entry); err != nil {
		return err
	}
	safeOld, err := jsonOrNilBytes(entry.SafeOld)
	if err != nil {
		return err
	}
	safeNew, err := jsonOrNilBytes(entry.SafeNew)
	if err != nil {
		return err
	}
	safeDiff, err := jsonOrNilBytes(entry.SafeDiff)
	if err != nil {
		return err
	}
	return q.shared.AppendAPIAuditLog(ctx, coredb.AppendAPIAuditLogParams{
		ID:               newPublishLedgerID(),
		TenantID:         entry.TenantID,
		RequestID:        entry.RequestID,
		TraceID:          nullableStringParam(entry.TraceID),
		ActorType:        entry.ActorType,
		ActorID:          entry.ActorID,
		Capability:       nullableStringParam(entry.Capability),
		Action:           entry.Action,
		TargetType:       nullableStringParam(entry.TargetType),
		TargetID:         nullableStringParam(entry.TargetID),
		Decision:         entry.Decision,
		Reason:           nullableStringParam(entry.Reason),
		IdempotencyScope: nullableStringParam(entry.IdempotencyScope),
		IdempotencyKey:   nullableStringParam(entry.IdempotencyKey),
		SafeOld:          safeOld,
		SafeNew:          safeNew,
		SafeDiff:         safeDiff,
		IPHash:           nullableStringParam(entry.IPHash),
		UserAgentHash:    nullableStringParam(entry.UserAgentHash),
		DeviceHash:       nullableStringParam(entry.DeviceHash),
		RetentionClass:   entry.RetentionClass,
		CreatedAt:        entry.CreatedAt,
	})
}

func jsonOrNilBytes(value map[string]any) ([]byte, error) {
	if value == nil {
		return nil, nil
	}
	return json.Marshal(value)
}
