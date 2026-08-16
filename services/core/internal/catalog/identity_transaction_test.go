package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	coredb "github.com/zapna/core/internal/db"
)

const (
	identityTestTenant = "11111111-1111-4111-8111-111111111111"
	identityTestStore  = "22222222-2222-4222-8222-222222222222"
	identityTestOutlet = "33333333-3333-4333-8333-333333333333"
	identityTestCat    = "44444444-4444-4444-8444-444444444444"
	identityTestProd   = "55555555-5555-4555-8555-555555555555"
	identityTestList   = "66666666-6666-4666-8666-666666666666"
	identityTestStock  = "77777777-7777-4777-8777-777777777777"
)

type identityQueryFake struct {
	tenant     string
	coordinate string
	categories []coredb.CatalogCategory
	products   []coredb.CatalogProduct
	listings   []coredb.CatalogListing
	stocks     []coredb.StockSnapshot
	trace      []string
	failAt     string
	cancelAt   string
	cancel     context.CancelFunc
}

func (f *identityQueryFake) TransactionTenantID(context.Context) (string, error) {
	return f.tenant, f.failure("tenant")
}
func (f *identityQueryFake) LockCatalogPublishScopeCoordinate(ctx context.Context, _ CatalogScope) (string, error) {
	f.trace = append(f.trace, "scope")
	if f.cancelAt == "scope" && f.cancel != nil {
		f.cancel()
	}
	return f.coordinate, f.failure("scope")
}
func (f *identityQueryFake) LockCatalogCategories(ctx context.Context, _ coredb.LockCatalogCategoriesParams) ([]coredb.CatalogCategory, error) {
	f.trace = append(f.trace, "categories")
	if f.cancelAt == "categories" && f.cancel != nil {
		f.cancel()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return append([]coredb.CatalogCategory(nil), f.categories...), f.failure("categories")
}
func (f *identityQueryFake) LockCatalogProducts(ctx context.Context, _ coredb.LockCatalogProductsParams) ([]coredb.CatalogProduct, error) {
	f.trace = append(f.trace, "products")
	if f.cancelAt == "products" && f.cancel != nil {
		f.cancel()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return append([]coredb.CatalogProduct(nil), f.products...), f.failure("products")
}
func (f *identityQueryFake) LockCatalogListings(ctx context.Context, _ coredb.LockCatalogListingsParams) ([]coredb.CatalogListing, error) {
	f.trace = append(f.trace, "listings")
	if f.cancelAt == "listings" && f.cancel != nil {
		f.cancel()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return append([]coredb.CatalogListing(nil), f.listings...), f.failure("listings")
}
func (f *identityQueryFake) LockCatalogStockSnapshots(ctx context.Context, _ coredb.LockCatalogStockSnapshotsParams) ([]coredb.StockSnapshot, error) {
	f.trace = append(f.trace, "stock")
	if f.cancelAt == "stock" && f.cancel != nil {
		f.cancel()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return append([]coredb.StockSnapshot(nil), f.stocks...), f.failure("stock")
}
func (f *identityQueryFake) failure(stage string) error {
	if f.failAt == stage {
		return errors.New("identity fake failure: " + stage)
	}
	return nil
}

type identityTxFake struct {
	rows       []pgx.Row
	queryCount int
	commits    int
	rollbacks  int
}

func (f *identityTxFake) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}
func (f *identityTxFake) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("unexpected Query")
}
func (f *identityTxFake) QueryRow(context.Context, string, ...any) pgx.Row {
	index := f.queryCount
	f.queryCount++
	if index >= len(f.rows) {
		return identityScanRow{err: errors.New("unexpected QueryRow")}
	}
	return f.rows[index]
}
func (f *identityTxFake) Commit(context.Context) error   { f.commits++; return nil }
func (f *identityTxFake) Rollback(context.Context) error { f.rollbacks++; return nil }

type identityScanRow struct {
	err  error
	scan func(...any) error
}

func (r identityScanRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	if r.scan != nil {
		return r.scan(dest...)
	}
	return nil
}

func identityTenantRow(value string) identityScanRow {
	return identityScanRow{scan: func(dest ...any) error {
		if len(dest) != 1 {
			return errors.New("tenant row destination count")
		}
		switch valueDest := dest[0].(type) {
		case *sql.NullString:
			*valueDest = sql.NullString{String: value, Valid: value != ""}
		case *string:
			*valueDest = value
		default:
			return errors.New("tenant row destination type")
		}
		return nil
	}}
}

func identityCoordinateRow(value string) identityScanRow {
	return identityScanRow{scan: func(dest ...any) error {
		if len(dest) != 1 {
			return errors.New("scope row destination count")
		}
		valueDest, ok := dest[0].(*string)
		if !ok {
			return errors.New("scope row destination type")
		}
		*valueDest = value
		return nil
	}}
}

func identityTenantCancelRow(value string, cancel context.CancelFunc) identityScanRow {
	return identityScanRow{scan: func(dest ...any) error {
		if err := identityTenantRow(value).Scan(dest...); err != nil {
			return err
		}
		cancel()
		return nil
	}}
}

func identityCoordinateCancelRow(value string, cancel context.CancelFunc) identityScanRow {
	return identityScanRow{scan: func(dest ...any) error {
		if err := identityCoordinateRow(value).Scan(dest...); err != nil {
			return err
		}
		cancel()
		return nil
	}}
}

func identityScope() CatalogScope {
	return CatalogScope{TenantID: identityTestTenant, StoreID: identityTestStore, OutletID: identityTestOutlet}
}

func identityExistingRow() CatalogRowIdentityRequest {
	return CatalogRowIdentityRequest{
		BindingRowID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		Category:     CatalogEntityIdentityRequest{Disposition: CatalogIdentityExisting, SelectedID: identityTestCat, RenameIntent: CatalogRenamePreserve},
		Product:      CatalogEntityIdentityRequest{Disposition: CatalogIdentityExisting, SelectedID: identityTestProd, RenameIntent: CatalogRenamePreserve},
		Listing:      CatalogEntityIdentityRequest{Disposition: CatalogIdentityExisting, SelectedID: identityTestList, ExpectedVersion: 4, RenameIntent: CatalogRenameNotApplicable},
		Stock:        CatalogEntityIdentityRequest{Disposition: CatalogIdentityExisting, SelectedID: identityTestStock, ExpectedVersion: 2, RenameIntent: CatalogRenameNotApplicable},
	}
}

func identityExistingStore() *identityQueryFake {
	scope := identityScope()
	return &identityQueryFake{
		tenant: identityTestTenant, coordinate: identityTestOutlet,
		categories: []coredb.CatalogCategory{{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID, CategoryID: identityTestCat, DisplayName: "Staples", Status: "active"}},
		products:   []coredb.CatalogProduct{{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID, ProductID: identityTestProd, DisplayName: "Rice", CatalogKind: "ordinary", Status: "published"}},
		listings:   []coredb.CatalogListing{{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID, ListingID: identityTestList, ProductID: identityTestProd, CategoryID: identityTestCat, Version: 4, Status: "published"}},
		stocks:     []coredb.StockSnapshot{{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID, StockSnapshotID: identityTestStock, ListingID: identityTestList, Version: 2, StockState: "in_stock"}},
	}
}

func TestCatalogIdentityTransactionBinderRejectsPreCanceledContextBeforeTransactionQueries(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	transaction := &identityTxFake{rows: []pgx.Row{identityTenantRow(identityTestTenant), identityCoordinateRow(identityTestOutlet)}}
	bound, err := BindCatalogIdentity(ctx, transaction, identityScope())
	if !errors.Is(err, context.Canceled) || bound != nil {
		t.Fatalf("pre-cancel bind = %#v, %v", bound, err)
	}
	if transaction.queryCount != 0 || transaction.commits != 0 || transaction.rollbacks != 0 {
		t.Fatalf("pre-cancel touched transaction: %#v", transaction)
	}
}

func TestCatalogIdentityTransactionBinderBindsTenantAndScopeWithoutNestedTransaction(t *testing.T) {
	transaction := &identityTxFake{rows: []pgx.Row{identityTenantRow(identityTestTenant), identityCoordinateRow(identityTestOutlet)}}
	bound, err := BindCatalogIdentity(context.Background(), transaction, identityScope())
	if err != nil || bound == nil {
		t.Fatalf("bind = %#v, %v", bound, err)
	}
	if transaction.queryCount != 2 || transaction.commits != 0 || transaction.rollbacks != 0 {
		t.Fatalf("unexpected transaction trace: %#v", transaction)
	}
}

func TestCatalogIdentityTransactionBinderConcealsTenantMismatchAndForgedScope(t *testing.T) {
	transaction := &identityTxFake{rows: []pgx.Row{identityTenantRow("99999999-9999-4999-8999-999999999999")}}
	bound, err := BindCatalogIdentity(context.Background(), transaction, identityScope())
	if bound != nil || !errors.Is(err, ErrCatalogIdentityScopeNotFound) {
		t.Fatalf("tenant mismatch = %#v, %v", bound, err)
	}
	if transaction.queryCount != 1 {
		t.Fatalf("tenant mismatch query count = %d", transaction.queryCount)
	}
	if _, err := BindCatalogIdentity(context.Background(), transaction, CatalogScope{TenantID: "not-a-uuid", StoreID: identityTestStore, OutletID: identityTestOutlet}); !errors.Is(err, ErrCatalogIdentityInvalidScope) {
		t.Fatalf("invalid scope = %v", err)
	}
}

func TestCatalogIdentityTransactionBinderCancellationAfterTenantOrScopeQueryReturnsNoCapability(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	transaction := &identityTxFake{rows: []pgx.Row{identityTenantCancelRow(identityTestTenant, cancel), identityCoordinateRow(identityTestOutlet)}}
	bound, err := BindCatalogIdentity(ctx, transaction, identityScope())
	if bound != nil || !errors.Is(err, context.Canceled) || transaction.queryCount != 1 {
		t.Fatalf("tenant-read cancellation = %#v, %v, queries=%d", bound, err, transaction.queryCount)
	}
	ctx, cancel = context.WithCancel(context.Background())
	transaction = &identityTxFake{rows: []pgx.Row{identityTenantRow(identityTestTenant), identityCoordinateCancelRow(identityTestOutlet, cancel)}}
	bound, err = BindCatalogIdentity(ctx, transaction, identityScope())
	if bound != nil || !errors.Is(err, context.Canceled) || transaction.queryCount != 2 {
		t.Fatalf("scope-lock cancellation = %#v, %v, queries=%d", bound, err, transaction.queryCount)
	}
}

func TestCatalogIdentityTransactionResolveLocksInOrderAndReturnsDefensiveFacts(t *testing.T) {
	fake := identityExistingStore()
	tx := newCatalogIdentityTransaction(fake, identityScope(), nil)
	resolutions, err := tx.Resolve(context.Background(), []CatalogRowIdentityRequest{identityExistingRow()}, LockedAllocationProof{})
	if err != nil {
		t.Fatalf("resolve = %v", err)
	}
	if got, want := strings.Join(fake.trace, ","), "categories,products,listings,stock"; got != want {
		t.Fatalf("lock trace = %q, want %q", got, want)
	}
	if len(resolutions) != 1 || resolutions[0].Listing.ProductID != identityTestProd || resolutions[0].Stock.ListingID != identityTestList {
		t.Fatalf("relationships = %#v", resolutions)
	}
	if resolutions[0].Category.ExpectedStateHash == "" || resolutions[0].Product.ExpectedStateHash == "" || resolutions[0].Listing.ExpectedStateHash == "" || resolutions[0].Stock.ExpectedStateHash == "" {
		t.Fatal("missing expected state hash")
	}
	resolutions[0].Category.EntityID = "mutated"
	replayed, err := tx.Resolve(context.Background(), []CatalogRowIdentityRequest{identityExistingRow()}, LockedAllocationProof{})
	if err != nil || replayed[0].Category.EntityID != identityTestCat {
		t.Fatalf("defensive replay = %#v, %v", replayed, err)
	}
}

func TestCatalogIdentityAllocationRelationshipsAndRejectsBadAllocator(t *testing.T) {
	ids := []string{"88888888-8888-4888-8888-888888888888", "99999999-9999-4999-8999-999999999999", "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"}
	index := 0
	fake := &identityQueryFake{tenant: identityTestTenant, coordinate: identityTestOutlet}
	tx := newCatalogIdentityTransaction(fake, identityScope(), func() (string, error) { value := ids[index]; index++; return value, nil })
	row := CatalogRowIdentityRequest{BindingRowID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", Category: CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable}, Product: CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable}, Listing: CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable}, Stock: CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable}}
	resolutions, err := tx.Resolve(context.Background(), []CatalogRowIdentityRequest{row}, LockedAllocationProof{})
	if err != nil {
		t.Fatalf("create resolve = %v", err)
	}
	resolved := resolutions[0]
	if len(map[string]struct{}{resolved.CategoryID: {}, resolved.ProductID: {}, resolved.ListingID: {}, resolved.StockID: {}}) != 4 {
		t.Fatalf("allocated IDs not distinct: %#v", resolved)
	}
	if resolved.Listing.ProductID != resolved.ProductID || resolved.Listing.CategoryID != resolved.CategoryID || resolved.Stock.ListingID != resolved.ListingID {
		t.Fatalf("allocated relationships = %#v", resolved)
	}
	bad := newCatalogIdentityTransaction(fake, identityScope(), func() (string, error) { return "66666666-6666-5666-8666-666666666666", nil })
	if _, err := bad.Resolve(context.Background(), []CatalogRowIdentityRequest{row}, LockedAllocationProof{}); !errors.Is(err, ErrCatalogIdentityAllocationInvalid) {
		t.Fatalf("invalid allocation = %v", err)
	}
}

func TestCatalogIdentityAllocationRejectsDuplicateUUIDAcrossCreateNewKinds(t *testing.T) {
	fake := &identityQueryFake{tenant: identityTestTenant, coordinate: identityTestOutlet}
	duplicate := "99999999-9999-4999-8999-999999999999"
	tx := newCatalogIdentityTransaction(fake, identityScope(), func() (string, error) { return duplicate, nil })
	row := CatalogRowIdentityRequest{
		BindingRowID: "cccccccc-cccc-4ccc-8ccc-cccccccccccc",
		Category:     CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable},
		Product:      CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable},
		Listing:      CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable},
		Stock:        CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable},
	}
	if _, err := tx.Resolve(context.Background(), []CatalogRowIdentityRequest{row}, LockedAllocationProof{}); !errors.Is(err, ErrCatalogIdentityAllocationInvalid) {
		t.Fatalf("duplicate create-new allocation = %v, want %v", err, ErrCatalogIdentityAllocationInvalid)
	}
}

func TestCatalogIdentityPriorAllocationRejectsCrossKindExistingID(t *testing.T) {
	const priorCategoryID = "88888888-8888-4888-8888-888888888888"
	fake := identityExistingStore()
	fake.products[0].ProductID = priorCategoryID
	fake.listings[0].ProductID = priorCategoryID
	fake.listings[0].CategoryID = priorCategoryID
	tx := newCatalogIdentityTransaction(fake, identityScope(), nil)
	row := CatalogRowIdentityRequest{
		BindingRowID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
		Category:     CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable},
		Product:      CatalogEntityIdentityRequest{Disposition: CatalogIdentityExisting, SelectedID: priorCategoryID, RenameIntent: CatalogRenamePreserve},
		Listing:      CatalogEntityIdentityRequest{Disposition: CatalogIdentityExisting, SelectedID: identityTestList, ExpectedVersion: 4, RenameIntent: CatalogRenameNotApplicable},
		Stock:        CatalogEntityIdentityRequest{Disposition: CatalogIdentityExisting, SelectedID: identityTestStock, ExpectedVersion: 2, RenameIntent: CatalogRenameNotApplicable},
	}
	facts := []LockedAllocationFact{{
		BindingID: row.BindingRowID, BindingHash: "sha256:" + strings.Repeat("a", 64), BindingVersion: 1,
		EntityKind: CatalogEntityCategory, EntityID: priorCategoryID,
	}}
	proof, err := tx.SealLockedAllocations(facts)
	if err != nil {
		t.Fatalf("seal prior allocation = %v", err)
	}
	if _, err := tx.Resolve(context.Background(), []CatalogRowIdentityRequest{row}, proof); !errors.Is(err, ErrCatalogIdentityAllocationInvalid) {
		t.Fatalf("prior category and existing product reused ID = %v, want %v", err, ErrCatalogIdentityAllocationInvalid)
	}
}

func TestCatalogIdentityAllocationRejectsDuplicateUUIDAcrossCreateNewRows(t *testing.T) {
	const duplicateCategoryID = "88888888-8888-4888-8888-888888888888"
	ids := []string{duplicateCategoryID, "99999999-9999-4999-8999-999999999999", "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", duplicateCategoryID, "11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222", "33333333-3333-4333-8333-333333333333"}
	index := 0
	fake := &identityQueryFake{tenant: identityTestTenant, coordinate: identityTestOutlet}
	tx := newCatalogIdentityTransaction(fake, identityScope(), func() (string, error) {
		value := ids[index]
		index++
		return value, nil
	})
	createNewRow := func(bindingID string) CatalogRowIdentityRequest {
		return CatalogRowIdentityRequest{
			BindingRowID: bindingID,
			Category:     CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable},
			Product:      CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable},
			Listing:      CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable},
			Stock:        CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable},
		}
	}
	rows := []CatalogRowIdentityRequest{
		createNewRow("cccccccc-cccc-4ccc-8ccc-cccccccccccc"),
		createNewRow("dddddddd-dddd-4ddd-8ddd-dddddddddddd"),
	}
	if _, err := tx.Resolve(context.Background(), rows, LockedAllocationProof{}); !errors.Is(err, ErrCatalogIdentityAllocationInvalid) {
		t.Fatalf("duplicate same-kind create-new allocation = %v, want %v", err, ErrCatalogIdentityAllocationInvalid)
	}
}

func TestCatalogIdentityPriorProofRejectsDuplicateSameKindIDsAcrossBindings(t *testing.T) {
	const duplicateCategoryID = "88888888-8888-4888-8888-888888888888"
	fake := identityExistingStore()
	fake.listings[0].CategoryID = duplicateCategoryID
	tx := newCatalogIdentityTransaction(fake, identityScope(), nil)
	first := identityExistingRow()
	first.BindingRowID = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	first.Category = CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable}
	second := identityExistingRow()
	second.BindingRowID = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
	second.Category = CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable}
	facts := []LockedAllocationFact{
		{BindingID: first.BindingRowID, BindingHash: "sha256:" + strings.Repeat("a", 64), BindingVersion: 1, EntityKind: CatalogEntityCategory, EntityID: duplicateCategoryID},
		{BindingID: second.BindingRowID, BindingHash: "sha256:" + strings.Repeat("b", 64), BindingVersion: 1, EntityKind: CatalogEntityCategory, EntityID: duplicateCategoryID},
	}
	proof, err := tx.SealLockedAllocations(facts)
	if err != nil {
		t.Fatalf("seal duplicate prior proof = %v", err)
	}
	if _, err := tx.Resolve(context.Background(), []CatalogRowIdentityRequest{first, second}, proof); !errors.Is(err, ErrCatalogIdentityAllocationInvalid) {
		t.Fatalf("duplicate same-kind prior IDs = %v, want %v", err, ErrCatalogIdentityAllocationInvalid)
	}
}

func TestCatalogIdentityPriorProofAllowsExactOwnerReplayWithoutAllocation(t *testing.T) {
	const priorCategoryID = "88888888-8888-4888-8888-888888888888"
	fake := identityExistingStore()
	fake.listings[0].CategoryID = priorCategoryID
	allocations := 0
	tx := newCatalogIdentityTransaction(fake, identityScope(), func() (string, error) {
		allocations++
		return "99999999-9999-4999-8999-999999999999", nil
	})
	row := identityExistingRow()
	row.BindingRowID = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	row.Category = CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable}
	facts := []LockedAllocationFact{{
		BindingID: row.BindingRowID, BindingHash: "sha256:" + strings.Repeat("a", 64), BindingVersion: 1,
		EntityKind: CatalogEntityCategory, EntityID: priorCategoryID,
	}}
	proof, err := tx.SealLockedAllocations(facts)
	if err != nil {
		t.Fatalf("seal prior replay proof = %v", err)
	}
	resolutions, err := tx.Resolve(context.Background(), []CatalogRowIdentityRequest{row}, proof)
	if err != nil {
		t.Fatalf("exact prior owner replay = %v", err)
	}
	if allocations != 0 || resolutions[0].Category.EntityID != priorCategoryID {
		t.Fatalf("prior replay allocation=%d resolution=%#v", allocations, resolutions)
	}
}

func TestCatalogIdentityPriorProofAllowsMixedRestoredAndNewRows(t *testing.T) {
	allocated := []string{
		"99999999-9999-4999-8999-999999999999",
		"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
		"cccccccc-cccc-4ccc-8ccc-cccccccccccc",
		"dddddddd-dddd-4ddd-8ddd-dddddddddddd",
		"eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee",
		"ffffffff-ffff-4fff-8fff-ffffffffffff",
	}
	index := 0
	tx := newCatalogIdentityTransaction(
		&identityQueryFake{tenant: identityTestTenant, coordinate: identityTestOutlet},
		identityScope(),
		func() (string, error) {
			value := allocated[index]
			index++
			return value, nil
		},
	)
	createRow := func(bindingRowID string) CatalogRowIdentityRequest {
		return CatalogRowIdentityRequest{
			BindingRowID: bindingRowID,
			Category:     CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable},
			Product:      CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable},
			Listing:      CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable},
			Stock:        CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable},
		}
	}
	first := createRow("11111111-1111-4111-8111-111111111111")
	second := createRow("22222222-2222-4222-8222-222222222222")
	const restoredCategoryID = "88888888-8888-4888-8888-888888888888"
	proof, err := tx.SealLockedAllocations([]LockedAllocationFact{{
		BindingID: first.BindingRowID, BindingHash: "sha256:" + strings.Repeat("a", 64), BindingVersion: 2,
		EntityKind: CatalogEntityCategory, EntityID: restoredCategoryID,
	}})
	if err != nil {
		t.Fatalf("seal mixed prior proof = %v", err)
	}
	resolutions, err := tx.Resolve(context.Background(), []CatalogRowIdentityRequest{first, second}, proof)
	if err != nil {
		t.Fatalf("resolve mixed prior proof = %v", err)
	}
	if len(resolutions) != 2 || resolutions[0].CategoryID != restoredCategoryID || index != 7 {
		t.Fatalf("mixed prior resolutions=%#v allocations=%d", resolutions, index)
	}
}

func TestCatalogIdentityExistingPreserveFreezesNames(t *testing.T) {
	fake := identityExistingStore()
	tx := newCatalogIdentityTransaction(fake, identityScope(), nil)
	resolutions, err := tx.Resolve(context.Background(), []CatalogRowIdentityRequest{identityExistingRow()}, LockedAllocationProof{})
	if err != nil {
		t.Fatalf("resolve existing identity: %v", err)
	}
	if got := resolutions[0].Category.ApprovedName; got != "Staples" {
		t.Fatalf("preserved category name = %q, want Staples", got)
	}
	if got := resolutions[0].Product.ApprovedName; got != "Rice" {
		t.Fatalf("preserved product name = %q, want Rice", got)
	}
}

func TestCatalogIdentityExistingPreserveRejectsChangedApprovedName(t *testing.T) {
	row := identityExistingRow()
	row.Category.ApprovedName = "Hostile category rename"
	if _, err := newCatalogIdentityTransaction(identityExistingStore(), identityScope(), nil).Resolve(context.Background(), []CatalogRowIdentityRequest{row}, LockedAllocationProof{}); !errors.Is(err, ErrCatalogIdentityInvalidRequest) {
		t.Fatalf("preserve category rename = %v, want %v", err, ErrCatalogIdentityInvalidRequest)
	}
	row = identityExistingRow()
	row.Product.ApprovedName = "Hostile product rename"
	if _, err := newCatalogIdentityTransaction(identityExistingStore(), identityScope(), nil).Resolve(context.Background(), []CatalogRowIdentityRequest{row}, LockedAllocationProof{}); !errors.Is(err, ErrCatalogIdentityInvalidRequest) {
		t.Fatalf("preserve product rename = %v, want %v", err, ErrCatalogIdentityInvalidRequest)
	}
}

func TestCatalogIdentityExistingAllowsCanonicalNonV4ID(t *testing.T) {
	const canonicalV7CategoryID = "018f2f3d-7c3b-7b8e-8a9f-3c9c0c3b7f01"
	fake := identityExistingStore()
	fake.categories[0].CategoryID = canonicalV7CategoryID
	fake.listings[0].CategoryID = canonicalV7CategoryID
	row := identityExistingRow()
	row.Category.SelectedID = canonicalV7CategoryID
	resolution, err := newCatalogIdentityTransaction(fake, identityScope(), nil).Resolve(context.Background(), []CatalogRowIdentityRequest{row}, LockedAllocationProof{})
	if err != nil {
		t.Fatalf("canonical non-v4 existing identity = %v", err)
	}
	if got := resolution[0].Category.EntityID; got != canonicalV7CategoryID {
		t.Fatalf("resolved canonical non-v4 category = %q, want %q", got, canonicalV7CategoryID)
	}
}

func TestCatalogIdentityTransactionProofIsStrictlyBoundAndCanonical(t *testing.T) {
	fake := &identityQueryFake{tenant: identityTestTenant, coordinate: identityTestOutlet}
	tx := newCatalogIdentityTransaction(fake, identityScope(), func() (string, error) { return identityTestStock, nil })
	facts := []LockedAllocationFact{{BindingID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", BindingHash: "sha256:" + strings.Repeat("a", 64), BindingVersion: 1, EntityKind: CatalogEntityStock, EntityID: identityTestStock}}
	proof, err := tx.SealLockedAllocations(facts)
	if err != nil {
		t.Fatalf("seal = %v", err)
	}
	other := newCatalogIdentityTransaction(fake, identityScope(), nil)
	row := CatalogRowIdentityRequest{BindingRowID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", Category: CatalogEntityIdentityRequest{Disposition: CatalogIdentityExisting, SelectedID: identityTestCat, RenameIntent: CatalogRenamePreserve}, Product: CatalogEntityIdentityRequest{Disposition: CatalogIdentityExisting, SelectedID: identityTestProd, RenameIntent: CatalogRenamePreserve}, Listing: CatalogEntityIdentityRequest{Disposition: CatalogIdentityExisting, SelectedID: identityTestList, ExpectedVersion: 4, RenameIntent: CatalogRenameNotApplicable}, Stock: CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable}}
	if _, err := other.Resolve(context.Background(), []CatalogRowIdentityRequest{row}, proof); !errors.Is(err, ErrCatalogIdentityProofInvalid) {
		t.Fatalf("cross-transaction proof = %v", err)
	}
	if _, err := tx.SealLockedAllocations([]LockedAllocationFact{{BindingID: "binding", BindingHash: "sha256:bad", BindingVersion: 1, EntityKind: CatalogEntityStock, EntityID: identityTestStock}}); !errors.Is(err, ErrCatalogIdentityProofInvalid) {
		t.Fatalf("malformed proof hash = %v", err)
	}
}

func TestCatalogIdentityConcurrentCancellationAndStaleFactsDoNoAllocation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	fake := &identityQueryFake{tenant: identityTestTenant, coordinate: identityTestOutlet, cancelAt: "categories", cancel: cancel}
	allocations := 0
	tx := newCatalogIdentityTransaction(fake, identityScope(), func() (string, error) { allocations++; return identityTestCat, nil })
	row := CatalogRowIdentityRequest{BindingRowID: "dddddddd-dddd-4ddd-8ddd-dddddddddddd", Category: CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable}, Product: CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable}, Listing: CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable}, Stock: CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable}}
	if _, err := tx.Resolve(ctx, []CatalogRowIdentityRequest{row}, LockedAllocationProof{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("mid-lock cancellation = %v", err)
	}
	if allocations != 0 {
		t.Fatalf("cancellation allocated %d IDs", allocations)
	}
	fake = identityExistingStore()
	fake.listings[0].Version = 5
	index := 0
	tx = newCatalogIdentityTransaction(fake, identityScope(), func() (string, error) { index++; return identityTestCat, nil })
	if _, err := tx.Resolve(context.Background(), []CatalogRowIdentityRequest{identityExistingRow()}, LockedAllocationProof{}); !errors.Is(err, ErrCatalogIdentityConcurrentChange) {
		t.Fatalf("stale listing = %v", err)
	}
	if index != 0 {
		t.Fatalf("stale request allocated %d IDs", index)
	}
}

func TestCatalogIdentityPublicRequestDoesNotExposeAuthorityFields(t *testing.T) {
	typ := reflect.TypeOf(CatalogEntityIdentityRequest{})
	if typ.NumField() != 5 {
		t.Fatalf("identity request fields = %d, want 5", typ.NumField())
	}
	for _, forbidden := range []string{"TenantID", "StoreID", "OutletID", "Proof", "AllocationUUID", "BindingHash", "BindingVersion"} {
		if _, ok := typ.FieldByName(forbidden); ok {
			t.Fatalf("public request exposes %s", forbidden)
		}
	}
	encoded, err := json.Marshal(CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable})
	if err != nil || strings.Contains(string(encoded), "tenant") || strings.Contains(string(encoded), "proof") {
		t.Fatalf("hostile JSON surface = %s, %v", encoded, err)
	}
}

func TestCatalogIdentityHasOnePackageBinderAndNoAlias(t *testing.T) {
	source, err := os.ReadFile("identity_transaction.go")
	if err != nil {
		t.Fatalf("read identity binder source: %v", err)
	}
	file, err := parser.ParseFile(token.NewFileSet(), "identity_transaction.go", source, 0)
	if err != nil {
		t.Fatalf("parse identity binder source: %v", err)
	}
	binders := 0
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if ok && function.Name.Name == "BindCatalogIdentity" {
			binders++
		}
	}
	if binders != 1 || strings.Contains(string(source), "BindCatalogIdentityTransaction") {
		t.Fatalf("binder surface has %d binders or compatibility alias", binders)
	}
}
