package sourcetruth

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/db"
)

func TestStoreRecordsPassedEventWithTenantContext(t *testing.T) {
	fixedGuardrailUUIDCounter = 0
	tx := &recordingGuardrailTx{}
	store := NewPostgresGuardrailEventStore(&recordingGuardrailBeginner{tx: tx})
	store.Now = func() time.Time { return fixedGuardrailStoreNow() }
	store.NewUUID = fixedGuardrailStoreUUID

	event, err := store.RecordCheck(context.Background(), GuardrailCheckEventInput{
		RequestID: fixedGuardrailRequestID,
		ActorID:   "service:source-truth-guardrail",
		Request: CheckRequest{
			StoreID:        fixedGuardrailTenantID,
			OutletID:       fixedGuardrailOutletID,
			SourceSpec:     SourceSpecV2024,
			CurrentState:   AuthorityStateZapnaPublishedAuthority,
			ProposedAction: ProposedActionCheckoutAuthority,
			SafeRef:        "listing:listing-001",
		},
		Response: CheckResponse{
			GuardrailCode: GuardrailPublishedCatalogRequiredCheckout,
			Result:        CheckResultPassed,
			SafeRef:       "listing:listing-001",
		},
	})
	if err != nil {
		t.Fatalf("RecordCheck returned error: %v", err)
	}
	if event.EventID != fixedGuardrailEventID || event.AuditEventID != "" || event.Result != CheckResultPassed {
		t.Fatalf("event = %#v, want passed event without audit link", event)
	}
	if !tx.committed || tx.rolledBack {
		t.Fatalf("transaction committed=%v rolledBack=%v, want committed only", tx.committed, tx.rolledBack)
	}
	if !tx.setLocalContains("app.tenant_id", fixedGuardrailTenantID) {
		t.Fatalf("tenant context SET LOCAL statements missing tenant %s: %#v", fixedGuardrailTenantID, tx.execSQL)
	}
	if tx.auditInsertCount != 0 {
		t.Fatalf("passed event wrote audit rows = %d, want 0", tx.auditInsertCount)
	}
	if tx.insertedEvent.SafeRef != "listing:listing-001" || tx.insertedEvent.StoreID != fixedGuardrailTenantID {
		t.Fatalf("inserted event = %#v", tx.insertedEvent)
	}
}

func TestStoreCreatesAuditBeforeBlockedProtectedEvent(t *testing.T) {
	fixedGuardrailUUIDCounter = 0
	tx := &recordingGuardrailTx{}
	store := NewPostgresGuardrailEventStore(&recordingGuardrailBeginner{tx: tx})
	store.Now = func() time.Time { return fixedGuardrailStoreNow() }
	store.NewUUID = fixedGuardrailStoreUUID

	event, err := store.RecordCheck(context.Background(), GuardrailCheckEventInput{
		RequestID: fixedGuardrailRequestID,
		ActorID:   "service:source-truth-guardrail",
		Request: CheckRequest{
			StoreID:        fixedGuardrailTenantID,
			OutletID:       fixedGuardrailOutletID,
			SourceSpec:     SourceSpecV2029,
			CurrentState:   AuthorityStateSourceEvidenceUploaded,
			ProposedAction: ProposedActionCheckoutAuthority,
			SafeRef:        "upload:upload-001",
		},
		Response: CheckResponse{
			GuardrailCode: GuardrailSourceFileNotCheckoutAuthority,
			Result:        CheckResultBlocked,
			SafeRef:       "upload:upload-001",
		},
	})
	if err != nil {
		t.Fatalf("RecordCheck returned error: %v", err)
	}
	if event.AuditEventID != fixedGuardrailAuditID {
		t.Fatalf("audit_event_id = %q, want generated audit id %q", event.AuditEventID, fixedGuardrailAuditID)
	}
	if tx.auditInsertCount != 1 {
		t.Fatalf("audit insert count = %d, want 1", tx.auditInsertCount)
	}
	if tx.auditInsertIndex >= tx.eventInsertIndex {
		t.Fatalf("audit insert index %d must be before event insert index %d", tx.auditInsertIndex, tx.eventInsertIndex)
	}
	if tx.insertedEvent.AuditEventID != fixedGuardrailAuditID {
		t.Fatalf("inserted event audit id = %q, want %q", tx.insertedEvent.AuditEventID, fixedGuardrailAuditID)
	}
}

func TestStoreRejectsAuditEventIDForNonBlockedResultBeforeDBWrite(t *testing.T) {
	fixedGuardrailUUIDCounter = 0
	tx := &recordingGuardrailTx{}
	store := NewPostgresGuardrailEventStore(&recordingGuardrailBeginner{tx: tx})
	store.Now = func() time.Time { return fixedGuardrailStoreNow() }
	store.NewUUID = fixedGuardrailStoreUUID

	_, err := store.RecordCheck(context.Background(), GuardrailCheckEventInput{
		RequestID:    fixedGuardrailRequestID,
		ActorID:      "service:source-truth-guardrail",
		AuditEventID: fixedGuardrailAuditID,
		Request: CheckRequest{
			StoreID:        fixedGuardrailTenantID,
			OutletID:       fixedGuardrailOutletID,
			SourceSpec:     SourceSpecV2024,
			CurrentState:   AuthorityStateZapnaPublishedAuthority,
			ProposedAction: ProposedActionCheckoutAuthority,
			SafeRef:        "listing:listing-001",
		},
		Response: CheckResponse{
			GuardrailCode: GuardrailPublishedCatalogRequiredCheckout,
			Result:        CheckResultPassed,
			SafeRef:       "listing:listing-001",
		},
	})
	if err == nil {
		t.Fatal("RecordCheck accepted audit_event_id for a non-blocked event")
	}
	if tx.beginCount != 0 || tx.auditInsertCount != 0 || tx.eventInsertIndex != 0 {
		t.Fatalf("invalid audit_event_id touched DB: begins=%d audit=%d eventIndex=%d", tx.beginCount, tx.auditInsertCount, tx.eventInsertIndex)
	}
}

func TestStoreRejectsUnsafeSafeRefsBeforeDBWrite(t *testing.T) {
	for _, safeRef := range []string{
		"https://storage.example/raw.csv?X-Amz-Signature=secret",
		"order:customer-98765-43210",
		"order:customer-abc123",
		"listing:reviewpiabc",
		"listing:pos_payload_export_123",
		"listing:raw_row_001",
		"import_run:prompt_001",
	} {
		t.Run(safeRef, func(t *testing.T) {
			fixedGuardrailUUIDCounter = 0
			tx := &recordingGuardrailTx{}
			store := NewPostgresGuardrailEventStore(&recordingGuardrailBeginner{tx: tx})
			store.Now = func() time.Time { return fixedGuardrailStoreNow() }
			store.NewUUID = fixedGuardrailStoreUUID

			_, err := store.RecordCheck(context.Background(), GuardrailCheckEventInput{
				RequestID: fixedGuardrailRequestID,
				ActorID:   "service:source-truth-guardrail",
				Request: CheckRequest{
					StoreID:        fixedGuardrailTenantID,
					OutletID:       fixedGuardrailOutletID,
					SourceSpec:     SourceSpecV2024,
					CurrentState:   AuthorityStateZapnaPublishedAuthority,
					ProposedAction: ProposedActionCheckoutAuthority,
					SafeRef:        safeRef,
				},
				Response: CheckResponse{
					GuardrailCode: GuardrailPublishedCatalogRequiredCheckout,
					Result:        CheckResultPassed,
					SafeRef:       safeRef,
				},
			})
			if err == nil {
				t.Fatal("RecordCheck accepted unsafe safe_ref, want validation error")
			}
			if tx.beginCount != 0 || len(tx.execSQL) != 0 {
				t.Fatalf("unsafe safe_ref touched DB: begins=%d exec=%#v", tx.beginCount, tx.execSQL)
			}
		})
	}
}

func TestStoreRecordsCanonicalFeatureFlagPolicyMarkerSafeRef(t *testing.T) {
	fixedGuardrailUUIDCounter = 0
	tx := &recordingGuardrailTx{}
	store := NewPostgresGuardrailEventStore(&recordingGuardrailBeginner{tx: tx})
	store.Now = func() time.Time { return fixedGuardrailStoreNow() }
	store.NewUUID = fixedGuardrailStoreUUID

	event, err := store.RecordCheck(context.Background(), GuardrailCheckEventInput{
		RequestID: fixedGuardrailRequestID,
		ActorID:   "service:source-truth-guardrail",
		Request: CheckRequest{
			StoreID:        fixedGuardrailTenantID,
			OutletID:       fixedGuardrailOutletID,
			SourceSpec:     SourceSpecV2035,
			CurrentState:   AuthorityStateMappingSuggested,
			ProposedAction: ProposedActionFeatureFlagUpdate,
			SafeRef:        "flag:source_truth.pos_writeback",
			RequestContext: map[string]string{"effect": "preserve_guardrails"},
		},
		Response: CheckResponse{
			GuardrailCode: GuardrailDomainGuardCannotWeakenSecurity,
			Result:        CheckResultPassed,
			SafeRef:       "flag:source_truth.pos_writeback",
		},
		CreatedAt: fixedGuardrailStoreNow(),
	})
	if err != nil {
		t.Fatalf("RecordCheck rejected canonical policy-marker flag safe_ref: %v", err)
	}
	if event.SafeRef != "flag:source_truth.pos_writeback" || tx.insertedEvent.SafeRef != event.SafeRef {
		t.Fatalf("event safe_ref = %#v inserted=%#v", event, tx.insertedEvent)
	}
}

func TestStoreSupportReadRequiresCaseContext(t *testing.T) {
	fixedGuardrailUUIDCounter = 0
	tx := &recordingGuardrailTx{}
	store := NewPostgresGuardrailEventStore(&recordingGuardrailBeginner{tx: tx})

	_, err := store.ListSupportEvents(context.Background(), GuardrailEventListFilter{
		StoreID:   fixedGuardrailTenantID,
		OutletID:  fixedGuardrailOutletID,
		RequestID: fixedGuardrailRequestID,
		ActorID:   "support:case-worker",
	})
	if err == nil {
		t.Fatal("ListSupportEvents accepted missing support case id")
	}
	if tx.beginCount != 0 {
		t.Fatalf("missing support case touched DB: begins=%d", tx.beginCount)
	}

	_, err = store.ListSupportEvents(context.Background(), GuardrailEventListFilter{
		StoreID:             fixedGuardrailTenantID,
		OutletID:            fixedGuardrailOutletID,
		RequestID:           fixedGuardrailRequestID,
		ActorID:             fixedGuardrailSupportActorID,
		SupportCaseID:       fixedGuardrailSupportCaseID,
		SupportCaseStoreID:  fixedGuardrailTenantID,
		SupportCaseOutletID: fixedGuardrailOutletID,
		Since:               fixedGuardrailStoreNow().Add(-time.Hour),
		Before:              fixedGuardrailStoreNow().Add(time.Hour),
		Limit:               5,
	})
	if err != nil {
		t.Fatalf("ListSupportEvents with case returned error: %v", err)
	}
	if !tx.supportCaseScopeChecked {
		t.Fatalf("platform support read did not verify an authoritative support case scope row")
	}
	if !tx.setLocalContains("app.platform_action", "source_truth.guardrail_event.support_read") {
		t.Fatalf("platform support read did not set action context: %#v", tx.execSQL)
	}
	if !tx.setLocalContains("app.actor_id", fixedGuardrailSupportActorID) {
		t.Fatalf("platform support read did not preserve support actor context: %#v", tx.execSQL)
	}
	if tx.setLocalContains("app.actor_id", "service:source-truth-diagnostics") {
		t.Fatalf("platform support read used diagnostics service actor instead of support actor: %#v", tx.execSQL)
	}
	if !tx.setLocalContains("app.support_case_id", fixedGuardrailSupportCaseID) {
		t.Fatalf("platform support read did not set support case context: %#v", tx.execSQL)
	}
	if !tx.setLocalContains("app.support_case_store_id", fixedGuardrailTenantID) {
		t.Fatalf("platform support read did not bind case store context: %#v", tx.execSQL)
	}
	if !tx.setLocalContains("app.support_case_outlet_id", fixedGuardrailOutletID) {
		t.Fatalf("platform support read did not bind case outlet context: %#v", tx.execSQL)
	}
}

func TestStoreSupportReadRejectsCaseScopeMismatch(t *testing.T) {
	tx := &recordingGuardrailTx{}
	store := NewPostgresGuardrailEventStore(&recordingGuardrailBeginner{tx: tx})

	_, err := store.ListSupportEvents(context.Background(), GuardrailEventListFilter{
		StoreID:             fixedGuardrailTenantID,
		OutletID:            fixedGuardrailOutletID,
		RequestID:           fixedGuardrailRequestID,
		ActorID:             fixedGuardrailSupportActorID,
		SupportCaseID:       fixedGuardrailSupportCaseID,
		SupportCaseStoreID:  "77777777-7777-4777-8777-777777777777",
		SupportCaseOutletID: fixedGuardrailOutletID,
		Since:               fixedGuardrailStoreNow().Add(-time.Hour),
		Before:              fixedGuardrailStoreNow().Add(time.Hour),
		Limit:               5,
	})
	if err == nil {
		t.Fatal("ListSupportEvents accepted a case scope that did not match the requested store")
	}
	if tx.beginCount != 0 {
		t.Fatalf("mismatched support case scope touched DB: begins=%d exec=%#v", tx.beginCount, tx.execSQL)
	}
}

func TestStoreUsesTenantContextForTenantEventWindows(t *testing.T) {
	fixedGuardrailUUIDCounter = 0
	tx := &recordingGuardrailTx{}
	store := NewPostgresGuardrailEventStore(&recordingGuardrailBeginner{tx: tx})

	_, err := store.ListTenantEvents(context.Background(), GuardrailEventListFilter{
		TenantID:  fixedGuardrailTenantID,
		StoreID:   fixedGuardrailTenantID,
		OutletID:  fixedGuardrailOutletID,
		SafeRef:   "listing:listing-001",
		RequestID: fixedGuardrailRequestID,
		ActorID:   "service:source-truth-diagnostics",
		Since:     fixedGuardrailStoreNow().Add(-time.Hour),
		Before:    fixedGuardrailStoreNow().Add(time.Hour),
		Limit:     10,
	})
	if err != nil {
		t.Fatalf("ListTenantEvents returned error: %v", err)
	}
	if !tx.setLocalContains("app.tenant_id", fixedGuardrailTenantID) {
		t.Fatalf("tenant read did not set tenant context: %#v", tx.execSQL)
	}
}

type recordingGuardrailBeginner struct {
	tx *recordingGuardrailTx
}

func (b *recordingGuardrailBeginner) Begin(context.Context) (recordingGuardrailDBTx, error) {
	b.tx.beginCount++
	return b.tx, nil
}

type recordingGuardrailDBTx = db.Tx

type recordingGuardrailTx struct {
	beginCount              int
	execSQL                 []string
	querySQL                []string
	auditInsertCount        int
	auditInsertIndex        int
	eventInsertIndex        int
	insertedEvent           GuardrailEvent
	supportCaseScopeChecked bool
	committed               bool
	rolledBack              bool
	step                    int
}

func (tx *recordingGuardrailTx) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	tx.step++
	tx.execSQL = append(tx.execSQL, sql)
	if strings.Contains(sql, "INSERT INTO api_audit_log") {
		tx.auditInsertCount++
		tx.auditInsertIndex = tx.step
	}
	return pgconn.NewCommandTag("INSERT 0 1"), nil
}

func (tx *recordingGuardrailTx) Query(_ context.Context, sql string, _ ...any) (pgx.Rows, error) {
	tx.querySQL = append(tx.querySQL, sql)
	return recordingRows{}, nil
}

func (tx *recordingGuardrailTx) QueryRow(_ context.Context, sql string, args ...any) pgx.Row {
	tx.step++
	if strings.Contains(sql, "FROM source_truth_guardrail_support_case_scope") {
		tx.supportCaseScopeChecked = true
		return recordingRow{values: []any{true}}
	}
	if strings.Contains(sql, "INSERT INTO source_truth_guardrail_event") {
		tx.eventInsertIndex = tx.step
		tx.insertedEvent = GuardrailEvent{
			EventID:       stringArg(args, 0),
			TenantID:      stringArg(args, 1),
			StoreID:       stringArg(args, 2),
			OutletID:      stringArg(args, 3),
			SourceSpec:    SourceSpec(stringArg(args, 4)),
			GuardrailCode: GuardrailCode(stringArg(args, 5)),
			Result:        CheckResultKind(stringArg(args, 6)),
			SafeRef:       stringArg(args, 7),
			AuditEventID:  stringArg(args, 8),
			CreatedAt:     timeArg(args, 9),
		}
		return recordingRow{values: []any{
			tx.insertedEvent.EventID,
			tx.insertedEvent.TenantID,
			tx.insertedEvent.StoreID,
			tx.insertedEvent.OutletID,
			string(tx.insertedEvent.SourceSpec),
			string(tx.insertedEvent.GuardrailCode),
			string(tx.insertedEvent.Result),
			tx.insertedEvent.SafeRef,
			tx.insertedEvent.AuditEventID,
			tx.insertedEvent.CreatedAt,
		}}
	}
	return recordingRow{err: errors.New("unexpected query row")}
}

func (tx *recordingGuardrailTx) Commit(context.Context) error {
	tx.committed = true
	return nil
}

func (tx *recordingGuardrailTx) Rollback(context.Context) error {
	tx.rolledBack = true
	return nil
}

func (tx *recordingGuardrailTx) setLocalContains(setting string, value string) bool {
	needle := "SET LOCAL " + setting + " = '" + value + "'"
	for _, sql := range tx.execSQL {
		if strings.Contains(sql, needle) {
			return true
		}
	}
	return false
}

type recordingRows struct{}

func (recordingRows) Close()                                       {}
func (recordingRows) Err() error                                   { return nil }
func (recordingRows) CommandTag() pgconn.CommandTag                { return pgconn.NewCommandTag("SELECT 0") }
func (recordingRows) FieldDescriptions() []pgconn.FieldDescription { return nil }
func (recordingRows) Next() bool                                   { return false }
func (recordingRows) Scan(...any) error                            { return nil }
func (recordingRows) Values() ([]any, error)                       { return nil, nil }
func (recordingRows) RawValues() [][]byte                          { return nil }
func (recordingRows) Conn() *pgx.Conn                              { return nil }

type recordingRow struct {
	values []any
	err    error
}

func (row recordingRow) Scan(dest ...any) error {
	if row.err != nil {
		return row.err
	}
	for index := range dest {
		if index >= len(row.values) {
			return errors.New("not enough row values")
		}
		switch target := dest[index].(type) {
		case *string:
			*target = row.values[index].(string)
		case *SourceSpec:
			*target = SourceSpec(row.values[index].(string))
		case *GuardrailCode:
			*target = GuardrailCode(row.values[index].(string))
		case *CheckResultKind:
			*target = CheckResultKind(row.values[index].(string))
		case *time.Time:
			*target = row.values[index].(time.Time)
		case *sql.NullString:
			value, _ := row.values[index].(string)
			*target = sql.NullString{String: value, Valid: value != ""}
		case *bool:
			*target = row.values[index].(bool)
		default:
			return errors.New("unsupported scan target")
		}
	}
	return nil
}

func stringArg(args []any, index int) string {
	if index >= len(args) || args[index] == nil {
		return ""
	}
	if value, ok := args[index].(string); ok {
		return value
	}
	return ""
}

func timeArg(args []any, index int) time.Time {
	if index >= len(args) {
		return time.Time{}
	}
	if value, ok := args[index].(time.Time); ok {
		return value
	}
	return time.Time{}
}

func fixedGuardrailStoreNow() time.Time {
	return time.Date(2026, 7, 8, 12, 0, 0, 0, time.UTC)
}

func fixedGuardrailStoreUUID() (string, error) {
	switch fixedGuardrailUUIDCounter {
	case 0:
		fixedGuardrailUUIDCounter++
		return fixedGuardrailEventID, nil
	default:
		fixedGuardrailUUIDCounter++
		return fixedGuardrailAuditID, nil
	}
}

var fixedGuardrailUUIDCounter int

const (
	fixedGuardrailTenantID       = "11111111-1111-4111-8111-111111111111"
	fixedGuardrailOutletID       = "22222222-2222-4222-8222-222222222222"
	fixedGuardrailRequestID      = "33333333-3333-4333-8333-333333333333"
	fixedGuardrailEventID        = "44444444-4444-4444-8444-444444444444"
	fixedGuardrailAuditID        = "55555555-5555-4555-8555-555555555555"
	fixedGuardrailSupportCaseID  = "66666666-6666-4666-8666-666666666666"
	fixedGuardrailSupportActorID = "77777777-7777-4777-8777-777777777777"
)
