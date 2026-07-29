package uploads

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/testsupport/uploadfixture"
)

func TestNewProductImageReadinessResolverKeepsCallerTransactionOwnership(t *testing.T) {
	scope := Scope{
		TenantID: "11111111-1111-4111-8111-111111111111",
		StoreID:  "22222222-2222-4222-8222-222222222222",
		OutletID: "33333333-3333-4333-8333-333333333333",
	}
	uploadID := "44444444-4444-4444-8444-444444444444"
	tx := newProductImageReadinessSpyTx(t, scope, uploadID)
	resolver := NewProductImageReadinessResolver(tx)

	readiness, err := resolver.Resolve(
		context.Background(),
		scope,
		uploadID,
		ProductImageReadinessPurposeCatalogPublish,
	)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if readiness.UploadID != uploadID || len(readiness.Variants) != 3 {
		t.Fatalf("readiness = %#v", readiness)
	}
	assertProductImageReadinessTxLifecycleUncontrolled(t, tx)
	if tx.execCalls == 0 || tx.queryRowCalls == 0 || tx.queryCalls == 0 {
		t.Fatalf(
			"resolver did not exercise caller transaction: exec=%d queryRow=%d query=%d",
			tx.execCalls,
			tx.queryRowCalls,
			tx.queryCalls,
		)
	}
}

func TestNewProductImageReadinessResolverPropagatesCancellationToCallerRollback(t *testing.T) {
	scope := Scope{
		TenantID: "11111111-1111-4111-8111-111111111111",
		StoreID:  "22222222-2222-4222-8222-222222222222",
		OutletID: "33333333-3333-4333-8333-333333333333",
	}
	uploadID := "44444444-4444-4444-8444-444444444444"
	tx := newProductImageReadinessSpyTx(t, scope, uploadID)
	resolver := NewProductImageReadinessResolver(tx)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := resolver.Resolve(ctx, scope, uploadID, ProductImageReadinessPurposeCatalogPublish)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Resolve error = %v, want context.Canceled", err)
	}
	assertProductImageReadinessTxLifecycleUncontrolled(t, tx)
	if tx.execCalls != 0 || tx.queryRowCalls != 0 || tx.queryCalls != 0 {
		t.Fatalf(
			"cancelled resolver touched caller transaction: exec=%d queryRow=%d query=%d",
			tx.execCalls,
			tx.queryRowCalls,
			tx.queryCalls,
		)
	}

	if err := tx.Rollback(context.Background()); err != nil {
		t.Fatalf("caller Rollback: %v", err)
	}
	if tx.rollbackCalls != 1 {
		t.Fatalf("caller rollback calls = %d, want 1", tx.rollbackCalls)
	}
}

type productImageReadinessSpyTx struct {
	scope         Scope
	image         uploadfixture.ProductImage
	beginCalls    int
	execCalls     int
	queryCalls    int
	queryRowCalls int
	commitCalls   int
	rollbackCalls int
}

func newProductImageReadinessSpyTx(t *testing.T, scope Scope, uploadID string) *productImageReadinessSpyTx {
	t.Helper()
	image, err := uploadfixture.NewReadyProductImage(
		uploadID,
		time.Date(2026, 7, 29, 10, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatalf("NewReadyProductImage: %v", err)
	}
	return &productImageReadinessSpyTx{scope: scope, image: image}
}

func (tx *productImageReadinessSpyTx) Begin(context.Context) (coredb.Tx, error) {
	tx.beginCalls++
	return tx, nil
}

func (tx *productImageReadinessSpyTx) Exec(ctx context.Context, statement string, _ ...any) (pgconn.CommandTag, error) {
	if err := ctx.Err(); err != nil {
		return pgconn.CommandTag{}, err
	}
	tx.execCalls++
	if !strings.Contains(statement, "pg_advisory_xact_lock") {
		return pgconn.CommandTag{}, fmt.Errorf("unexpected Exec statement")
	}
	return pgconn.NewCommandTag("SELECT 1"), nil
}

func (tx *productImageReadinessSpyTx) Query(ctx context.Context, statement string, _ ...any) (pgx.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	tx.queryCalls++
	switch {
	case strings.Contains(statement, "FROM upload_guard_policy"):
		now := tx.image.ReadyAt
		return newProductImageReadinessSpyRows([][]any{{
			tx.scope.TenantID,
			tx.scope.StoreID,
			tx.scope.OutletID,
			string(GuardPublicVariantsEnabled),
			true,
			"service:v2-029-readiness-test",
			now,
			now,
		}}), nil
	case strings.Contains(statement, "FROM product_image_variant"):
		rows := make([][]any, 0, len(tx.image.Variants))
		for _, index := range []int{2, 1, 0} {
			variant := tx.image.Variants[index]
			rows = append(rows, []any{
				tx.scope.TenantID,
				tx.scope.StoreID,
				tx.scope.OutletID,
				variant.VariantID,
				tx.image.UploadID,
				string(KindProductImage),
				variant.Name,
				append([]byte(nil), variant.ContentSHA256...),
				variant.Width,
				variant.Height,
				variant.SafePublicRef,
				tx.image.ReadyAt,
			})
		}
		return newProductImageReadinessSpyRows(rows), nil
	default:
		return nil, fmt.Errorf("unexpected Query statement")
	}
}

func (tx *productImageReadinessSpyTx) QueryRow(ctx context.Context, statement string, _ ...any) pgx.Row {
	if err := ctx.Err(); err != nil {
		return productImageReadinessSpyRow{err: err}
	}
	tx.queryRowCalls++
	switch {
	case strings.Contains(statement, "FROM upload_maintenance_epoch") &&
		strings.Contains(statement, "FROM upload_restore_lease"):
		return productImageReadinessSpyRow{values: []any{false, false}}
	case strings.Contains(statement, "FROM v2029_upload_safe_metadata"):
		return productImageReadinessSpyRow{values: []any{
			tx.image.UploadID,
			tx.scope.TenantID,
			tx.scope.StoreID,
			tx.scope.OutletID,
			string(KindProductImage),
			string(StateReady),
			"product.jpg",
			MIMEImageJPEG,
			sql.NullString{String: tx.image.DetectedContentType, Valid: true},
			sql.NullInt64{Int64: tx.image.FinalSizeBytes, Valid: true},
			append([]byte(nil), tx.image.ContentSHA256...),
			string(ScanClean),
			string(ProcessingComplete),
			"service:v2-029-readiness-test",
			tx.image.ReadyAt,
			tx.image.ReadyAt,
			sql.NullTime{Time: tx.image.ReadyAt, Valid: true},
		}}
	default:
		return productImageReadinessSpyRow{err: fmt.Errorf("unexpected QueryRow statement")}
	}
}

func (tx *productImageReadinessSpyTx) Commit(context.Context) error {
	tx.commitCalls++
	return nil
}

func (tx *productImageReadinessSpyTx) Rollback(context.Context) error {
	tx.rollbackCalls++
	return nil
}

func assertProductImageReadinessTxLifecycleUncontrolled(t *testing.T, tx *productImageReadinessSpyTx) {
	t.Helper()
	if tx.beginCalls != 0 || tx.commitCalls != 0 || tx.rollbackCalls != 0 {
		t.Fatalf(
			"resolver controlled caller transaction: begin=%d commit=%d rollback=%d",
			tx.beginCalls,
			tx.commitCalls,
			tx.rollbackCalls,
		)
	}
}

type productImageReadinessSpyRow struct {
	values []any
	err    error
}

func (row productImageReadinessSpyRow) Scan(destinations ...any) error {
	if row.err != nil {
		return row.err
	}
	return assignProductImageReadinessScanValues(destinations, row.values)
}

type productImageReadinessSpyRows struct {
	rows  [][]any
	index int
}

func newProductImageReadinessSpyRows(rows [][]any) *productImageReadinessSpyRows {
	return &productImageReadinessSpyRows{rows: rows, index: -1}
}

func (rows *productImageReadinessSpyRows) Close() {}

func (rows *productImageReadinessSpyRows) Err() error { return nil }

func (rows *productImageReadinessSpyRows) CommandTag() pgconn.CommandTag {
	return pgconn.NewCommandTag("SELECT")
}

func (rows *productImageReadinessSpyRows) FieldDescriptions() []pgconn.FieldDescription {
	return nil
}

func (rows *productImageReadinessSpyRows) Next() bool {
	rows.index++
	return rows.index < len(rows.rows)
}

func (rows *productImageReadinessSpyRows) Scan(destinations ...any) error {
	if rows.index < 0 || rows.index >= len(rows.rows) {
		return errors.New("Scan called without a current row")
	}
	return assignProductImageReadinessScanValues(destinations, rows.rows[rows.index])
}

func (rows *productImageReadinessSpyRows) Values() ([]any, error) {
	if rows.index < 0 || rows.index >= len(rows.rows) {
		return nil, errors.New("Values called without a current row")
	}
	return append([]any(nil), rows.rows[rows.index]...), nil
}

func (rows *productImageReadinessSpyRows) RawValues() [][]byte { return nil }

func (rows *productImageReadinessSpyRows) Conn() *pgx.Conn { return nil }

func assignProductImageReadinessScanValues(destinations []any, values []any) error {
	if len(destinations) != len(values) {
		return fmt.Errorf("scan destination count %d does not match value count %d", len(destinations), len(values))
	}
	for index, destination := range destinations {
		target := reflect.ValueOf(destination)
		if !target.IsValid() || target.Kind() != reflect.Pointer || target.IsNil() {
			return fmt.Errorf("scan destination %d is not a non-nil pointer", index)
		}
		value := reflect.ValueOf(values[index])
		if !value.IsValid() || !value.Type().AssignableTo(target.Elem().Type()) {
			return fmt.Errorf(
				"scan value %d type %T is not assignable to %s",
				index,
				values[index],
				target.Elem().Type(),
			)
		}
		target.Elem().Set(value)
	}
	return nil
}
