package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

type PublishApplyDataSource interface {
	WithTenant(context.Context, coredb.TenantContext, func(context.Context, PublishApplyQueries) error) error
}

type PublishApplyQueries interface {
	LockCatalogPublishScope(context.Context, CatalogScope) error
	LockCatalogProducts(context.Context, coredb.LockCatalogProductsParams) ([]coredb.CatalogProduct, error)
	ListCatalogProductSiblingListingIDs(context.Context, coredb.ListCatalogProductSiblingListingIDsParams) ([]coredb.CatalogProductSiblingListingID, error)
	LockCatalogListings(context.Context, coredb.LockCatalogListingsParams) ([]coredb.CatalogListing, error)
	ReadApprovedPublish(context.Context, PublishApprovalLookup) (PublishApprovedApplyRecord, error)
	ReadCatalogPublishStateHash(context.Context, CatalogScope) (string, error)
	CatalogPublishEntityExists(context.Context, CatalogScope, PublishEntityKind, string) (bool, error)
	UpsertCatalogCategory(context.Context, coredb.UpsertCatalogCategoryParams) (coredb.CatalogCategory, error)
	UpsertCatalogProduct(context.Context, coredb.UpsertCatalogProductParams) (coredb.CatalogProduct, error)
	UpsertCatalogListing(context.Context, coredb.UpsertCatalogListingParams) (coredb.CatalogListing, error)
	UpdateCatalogSiblingListingsForProductCompatibility(context.Context, coredb.UpdateCatalogSiblingListingsForProductCompatibilityParams) ([]coredb.CatalogListing, error)
	UpsertStockSnapshot(context.Context, coredb.UpsertStockSnapshotParams) (coredb.StockSnapshot, error)
	ReplaceCatalogBootstrapStockSnapshot(context.Context, coredb.UpsertStockSnapshotParams) (coredb.StockSnapshot, error)
	ReadCatalogStockProjection(context.Context, CatalogScope, string) (coredb.StockSnapshot, error)
	InsertCatalogPublishLedger(context.Context, coredb.InsertCatalogPublishLedgerParams) (coredb.CatalogPublishLedger, error)
	GetCatalogPublishLedgerForRecovery(context.Context, coredb.GetCatalogPublishLedgerForRecoveryParams) (coredb.CatalogPublishLedger, error)
	ReclassifyCatalogPublishLedgerRepairRequired(context.Context, coredb.ReclassifyCatalogPublishLedgerRepairRequiredParams) (coredb.CatalogPublishLedger, error)
	RecoverCatalogPublishLedgerApplied(context.Context, coredb.RecoverCatalogPublishLedgerAppliedParams) (coredb.CatalogPublishLedger, error)
	LoadStoredReplay(context.Context, string, string, string, string) (idempotency.Record, error)
	AppendAudit(context.Context, audit.Entry) error
	ResolveProductImageReadiness(context.Context, CatalogScope, string, ImageReadinessPurpose) (ImageReadiness, error)
	CompleteStoredResponse(context.Context, idempotency.StoredResponseCompletion) error
}

type PublishStoredResponseCompleter interface {
	CompleteStoredResponseTx(context.Context, coredb.Tx, idempotency.StoredResponseCompletion) error
}

type PublishStoredResponseVerifier interface {
	LoadStoredReplayTx(context.Context, coredb.Tx, string, string, string, string) (idempotency.Record, error)
}

type PublishApplyPostgresRuntime struct {
	ImageReadinessResolver  TransactionalImageReadinessResolver
	StoredResponseCompleter PublishStoredResponseCompleter
	StoredResponseVerifier  PublishStoredResponseVerifier
}

func NewPublishApplyPostgresDataSource(beginner any, runtime ...PublishApplyPostgresRuntime) PublishApplyDataSource {
	var dependencies PublishApplyPostgresRuntime
	if len(runtime) == 1 {
		dependencies = runtime[0]
	}
	return publishApplyPostgresDataSource{beginner: beginner, runtime: dependencies}
}

// BindCatalogPublishTransaction binds V2-024 to an existing caller-owned
// tenant transaction. It does not begin, commit, or roll back that transaction.
func BindCatalogPublishTransaction(
	tx coredb.Tx,
	runtime ...PublishApplyPostgresRuntime,
) (*CatalogPublishTransaction, error) {
	if tx == nil {
		return nil, errors.New("catalog publish transaction is nil")
	}
	return newCatalogPublishTransaction(newPublishApplyPostgresQueries(tx, runtime...), time.Now, newPublishLedgerID), nil
}

type publishApplyPostgresDataSource struct {
	beginner any
	runtime  PublishApplyPostgresRuntime
}

func (s publishApplyPostgresDataSource) WithTenant(ctx context.Context, tenant coredb.TenantContext, fn func(context.Context, PublishApplyQueries) error) error {
	workCompleted := false
	err := coredb.WithTenant(ctx, s.beginner, tenant, func(ctx context.Context, tx coredb.Tx) error {
		if err := fn(ctx, newPublishApplyPostgresQueries(tx, s.runtime)); err != nil {
			return err
		}
		workCompleted = true
		return nil
	})
	if workCompleted && publishCommitOutcomeAmbiguous(err) {
		return newPublishCommitAcknowledgementError(err)
	}
	return err
}

func publishCommitOutcomeAmbiguous(err error) bool {
	if err == nil ||
		errors.Is(err, pgx.ErrTxCommitRollback) ||
		errors.Is(err, pgx.ErrTxClosed) ||
		errors.Is(err, context.Canceled) ||
		errors.Is(err, context.DeadlineExceeded) ||
		pgconn.SafeToRetry(err) {
		return false
	}
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) {
		return postgresError.Code == "08007" || postgresError.Code == "40003"
	}
	return true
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

type publishApplyPostgresQueries struct {
	tx      coredb.Tx
	catalog *coredb.V2024Queries
	shared  *coredb.Queries
	runtime PublishApplyPostgresRuntime
}

func newPublishApplyPostgresQueries(tx coredb.Tx, runtime ...PublishApplyPostgresRuntime) publishApplyPostgresQueries {
	var dependencies PublishApplyPostgresRuntime
	if len(runtime) == 1 {
		dependencies = runtime[0]
	}
	return publishApplyPostgresQueries{
		tx:      tx,
		catalog: coredb.NewV2024Queries(tx),
		shared:  coredb.New(tx),
		runtime: dependencies,
	}
}

func (q publishApplyPostgresQueries) LockCatalogPublishScope(ctx context.Context, scope CatalogScope) error {
	_, err := q.catalog.LockCatalogPublishScope(ctx, coredb.LockCatalogPublishScopeParams{
		TenantID: scope.TenantID,
		StoreID:  scope.StoreID,
		OutletID: scope.OutletID,
	})
	return err
}

func (q publishApplyPostgresQueries) LockCatalogProducts(
	ctx context.Context,
	arg coredb.LockCatalogProductsParams,
) ([]coredb.CatalogProduct, error) {
	return q.catalog.LockCatalogProducts(ctx, arg)
}

func (q publishApplyPostgresQueries) ListCatalogProductSiblingListingIDs(
	ctx context.Context,
	arg coredb.ListCatalogProductSiblingListingIDsParams,
) ([]coredb.CatalogProductSiblingListingID, error) {
	return q.catalog.ListCatalogProductSiblingListingIDs(ctx, arg)
}

func (q publishApplyPostgresQueries) LockCatalogListings(
	ctx context.Context,
	arg coredb.LockCatalogListingsParams,
) ([]coredb.CatalogListing, error) {
	return q.catalog.LockCatalogListings(ctx, arg)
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
	rows, err := q.catalog.ReadCatalogPublishStateItems(ctx, coredb.LockCatalogPublishScopeParams{
		TenantID: scope.TenantID,
		StoreID:  scope.StoreID,
		OutletID: scope.OutletID,
	})
	if err != nil {
		return "", err
	}
	items := make([]publishStateItem, len(rows))
	for index, row := range rows {
		items[index] = publishStateItem{Kind: row.Kind, ID: row.ID, Payload: row.Payload}
	}
	return publishStateHash(items), nil
}

func (q publishApplyPostgresQueries) CatalogPublishEntityExists(ctx context.Context, scope CatalogScope, kind PublishEntityKind, id string) (bool, error) {
	arg := coredb.CatalogPublishEntityExistsParams{
		TenantID: scope.TenantID,
		StoreID:  scope.StoreID,
		OutletID: scope.OutletID,
		EntityID: id,
	}
	switch kind {
	case PublishEntityCategory:
		return q.catalog.CatalogCategoryExists(ctx, arg)
	case PublishEntityProduct:
		return q.catalog.CatalogProductExists(ctx, arg)
	case PublishEntityListing:
		return q.catalog.CatalogListingExists(ctx, arg)
	case PublishEntityStock:
		return q.catalog.CatalogStockSnapshotExists(ctx, arg)
	default:
		return false, errors.New("catalog publish entity kind unsupported")
	}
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

func (q publishApplyPostgresQueries) UpdateCatalogSiblingListingsForProductCompatibility(
	ctx context.Context,
	arg coredb.UpdateCatalogSiblingListingsForProductCompatibilityParams,
) ([]coredb.CatalogListing, error) {
	return q.catalog.UpdateCatalogSiblingListingsForProductCompatibility(ctx, arg)
}

func (q publishApplyPostgresQueries) UpsertStockSnapshot(ctx context.Context, arg coredb.UpsertStockSnapshotParams) (coredb.StockSnapshot, error) {
	return q.catalog.UpsertStockSnapshot(ctx, arg)
}

func (q publishApplyPostgresQueries) ReplaceCatalogBootstrapStockSnapshot(
	ctx context.Context,
	arg coredb.UpsertStockSnapshotParams,
) (coredb.StockSnapshot, error) {
	var row coredb.StockSnapshot
	err := q.tx.QueryRow(ctx, `
		UPDATE stock_snapshot
		SET quantity_available = $6,
		    stock_state = $7,
		    source_import_run_id = $8::uuid,
		    freshness_at = $9
		WHERE tenant_id = $1::uuid
		  AND store_id = $2::uuid
		  AND outlet_id = $3::uuid
		  AND stock_snapshot_id = $4::uuid
		  AND listing_id = $5::uuid
		  AND quantity_available = '0.000'
		  AND stock_state = 'unknown'
		  AND source_import_run_id = $10::uuid
		  AND freshness_at = $11
		  AND version = 1
		RETURNING tenant_id::text, store_id::text, outlet_id::text,
		          stock_snapshot_id::text, listing_id::text,
		          quantity_available::text, stock_state,
		          source_import_run_id::text, freshness_at, version,
		          created_at, updated_at
	`,
		arg.TenantID,
		arg.StoreID,
		arg.OutletID,
		arg.StockSnapshotID,
		arg.ListingID,
		arg.QuantityAvailable,
		arg.StockState,
		arg.SourceImportRunID,
		arg.FreshnessAt,
		catalogStockBootstrapSourceImportRunID,
		catalogStockBootstrapFreshness,
	).Scan(
		&row.TenantID,
		&row.StoreID,
		&row.OutletID,
		&row.StockSnapshotID,
		&row.ListingID,
		&row.QuantityAvailable,
		&row.StockState,
		&row.SourceImportRunID,
		&row.FreshnessAt,
		&row.Version,
		&row.CreatedAt,
		&row.UpdatedAt,
	)
	return row, err
}

func (q publishApplyPostgresQueries) ReadCatalogStockProjection(
	ctx context.Context,
	scope CatalogScope,
	listingID string,
) (coredb.StockSnapshot, error) {
	var row coredb.StockSnapshot
	err := q.tx.QueryRow(ctx, `
		SELECT tenant_id::text, store_id::text, outlet_id::text,
		       stock_snapshot_id::text, listing_id::text,
		       quantity_available::text, stock_state,
		       source_import_run_id::text, freshness_at, version,
		       created_at, updated_at
		FROM stock_snapshot
		WHERE tenant_id = $1::uuid
		  AND store_id = $2::uuid
		  AND outlet_id = $3::uuid
		  AND listing_id = $4::uuid
	`,
		scope.TenantID,
		scope.StoreID,
		scope.OutletID,
		listingID,
	).Scan(
		&row.TenantID,
		&row.StoreID,
		&row.OutletID,
		&row.StockSnapshotID,
		&row.ListingID,
		&row.QuantityAvailable,
		&row.StockState,
		&row.SourceImportRunID,
		&row.FreshnessAt,
		&row.Version,
		&row.CreatedAt,
		&row.UpdatedAt,
	)
	return row, err
}

func (q publishApplyPostgresQueries) InsertCatalogPublishLedger(ctx context.Context, arg coredb.InsertCatalogPublishLedgerParams) (coredb.CatalogPublishLedger, error) {
	return q.catalog.InsertCatalogPublishLedger(ctx, arg)
}

func (q publishApplyPostgresQueries) GetCatalogPublishLedgerForRecovery(
	ctx context.Context,
	arg coredb.GetCatalogPublishLedgerForRecoveryParams,
) (coredb.CatalogPublishLedger, error) {
	return q.catalog.GetCatalogPublishLedgerForRecovery(ctx, arg)
}

func (q publishApplyPostgresQueries) ReclassifyCatalogPublishLedgerRepairRequired(
	ctx context.Context,
	arg coredb.ReclassifyCatalogPublishLedgerRepairRequiredParams,
) (coredb.CatalogPublishLedger, error) {
	return q.catalog.ReclassifyCatalogPublishLedgerRepairRequired(ctx, arg)
}

func (q publishApplyPostgresQueries) RecoverCatalogPublishLedgerApplied(
	ctx context.Context,
	arg coredb.RecoverCatalogPublishLedgerAppliedParams,
) (coredb.CatalogPublishLedger, error) {
	return q.catalog.RecoverCatalogPublishLedgerApplied(ctx, arg)
}

func (q publishApplyPostgresQueries) LoadStoredReplay(
	ctx context.Context,
	tenantID string,
	scope string,
	key string,
	requestHash string,
) (idempotency.Record, error) {
	if q.runtime.StoredResponseVerifier == nil {
		return idempotency.Record{}, idempotency.ErrStoreUnavailable
	}
	return q.runtime.StoredResponseVerifier.LoadStoredReplayTx(ctx, q.tx, tenantID, scope, key, requestHash)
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

func (q publishApplyPostgresQueries) ResolveProductImageReadiness(
	ctx context.Context,
	scope CatalogScope,
	uploadID string,
	purpose ImageReadinessPurpose,
) (ImageReadiness, error) {
	if q.runtime.ImageReadinessResolver == nil {
		return ImageReadiness{}, ErrImageReadinessUnavailable
	}
	return q.runtime.ImageReadinessResolver.Resolve(ctx, q.tx, scope, uploadID, purpose)
}

func (q publishApplyPostgresQueries) CompleteStoredResponse(
	ctx context.Context,
	completion idempotency.StoredResponseCompletion,
) error {
	if q.runtime.StoredResponseCompleter == nil {
		return idempotency.ErrStoreUnavailable
	}
	return q.runtime.StoredResponseCompleter.CompleteStoredResponseTx(ctx, q.tx, completion)
}

func jsonOrNilBytes(value map[string]any) ([]byte, error) {
	if value == nil {
		return nil, nil
	}
	return json.Marshal(value)
}
