package orderroot

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

const (
	admissionTestTenantID = "11111111-1111-4111-8111-111111111111"
	admissionTestActorID  = "22222222-2222-4222-8222-222222222222"
	admissionTestQuoteID  = "33333333-3333-4333-8333-333333333333"
	admissionTestOrderID  = "44444444-4444-4444-8444-444444444444"
	admissionTestRequest  = "55555555-5555-4555-8555-555555555555"
)

func TestAdmissionStartedPersistsAuditsAndCompletesInOneTenantTransaction(t *testing.T) {
	order := []string{}
	tx := &admissionRecordingTx{}
	idempotencyStore := &admissionRecordingIdempotency{
		order: &order,
		begin: idempotency.BeginResult{
			Outcome: idempotency.BeginStarted,
			Record:  idempotency.Record{RequestID: admissionTestRequest},
		},
	}
	repository := &admissionRecordingRepository{
		order: &order,
		result: AdmissionResult{
			OrderID:          admissionTestOrderID,
			OrderNumber:      "ZP-444444444444",
			Status:           "confirmed",
			SubtotalPaise:    15000,
			DeliveryFeePaise: 500,
			TotalPaise:       15500,
			CODDuePaise:      15500,
		},
	}
	writer := &admissionRecordingAudit{order: &order}
	service := NewAdmissionService(
		&admissionRecordingBeginner{tx: tx},
		idempotencyStore,
		writer,
		repository,
	)
	service.now = func() time.Time {
		return time.Date(2026, 8, 11, 15, 0, 0, 0, time.UTC)
	}

	result, err := service.Admit(
		context.Background(),
		admissionTestAuthorization(),
		admissionTestCommand(),
	)
	if err != nil {
		t.Fatalf("Admit: %v", err)
	}
	if !reflect.DeepEqual(order, []string{"begin", "persist", "audit", "complete"}) {
		t.Fatalf("call order = %v", order)
	}
	if result.Replayed || result.OrderID != admissionTestOrderID || result.Status != "confirmed" {
		t.Fatalf("result = %#v", result)
	}
	if tx.commitCount != 1 || tx.rollbackCount != 0 {
		t.Fatalf("commit/rollback = %d/%d", tx.commitCount, tx.rollbackCount)
	}
	if idempotencyStore.beginRecord.Scope != orderAdmissionIdempotencyScope ||
		idempotencyStore.beginRecord.Key != admissionTestCommand().IdempotencyKey ||
		idempotencyStore.beginRecord.RequestHash == "" ||
		idempotencyStore.completion.AttemptID != admissionTestRequest ||
		idempotencyStore.completion.ResponseStatus != 201 {
		t.Fatalf("idempotency begin/completion = %#v / %#v", idempotencyStore.beginRecord, idempotencyStore.completion)
	}
	if len(writer.entries) != 1 || writer.entries[0].Decision != "allow" ||
		writer.entries[0].TargetID != admissionTestOrderID {
		t.Fatalf("audit entries = %#v", writer.entries)
	}
}

func TestAdmissionIdempotencyOutcomesNeverDuplicateProductMutation(t *testing.T) {
	replayBody := []byte(`{"order_id":"44444444-4444-4444-8444-444444444444","order_number":"ZP-444444444444","status":"confirmed","subtotal_paise":15000,"delivery_fee_paise":500,"total_paise":15500,"cod_due_paise":15500}`)
	for _, testCase := range []struct {
		name       string
		outcome    string
		wantErr    error
		wantReplay bool
		wantOrder  []string
		wantCommit int
	}{
		{
			name:       "exact replay",
			outcome:    idempotency.BeginReplay,
			wantReplay: true,
			wantOrder:  []string{"begin", "load", "audit"},
			wantCommit: 1,
		},
		{
			name:       "key reuse",
			outcome:    idempotency.BeginKeyReuse,
			wantErr:    ErrAdmissionKeyReuse,
			wantOrder:  []string{"begin", "audit"},
			wantCommit: 1,
		},
		{
			name:       "in progress",
			outcome:    idempotency.BeginInProgress,
			wantErr:    ErrAdmissionInProgress,
			wantOrder:  []string{"begin", "audit"},
			wantCommit: 1,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			order := []string{}
			tx := &admissionRecordingTx{}
			idempotencyStore := &admissionRecordingIdempotency{
				order:  &order,
				begin:  idempotency.BeginResult{Outcome: testCase.outcome},
				replay: idempotency.Record{ResponseStatus: 201, ResponseBody: replayBody},
			}
			repository := &admissionRecordingRepository{order: &order}
			service := NewAdmissionService(
				&admissionRecordingBeginner{tx: tx},
				idempotencyStore,
				&admissionRecordingAudit{order: &order},
				repository,
			)
			result, err := service.Admit(context.Background(), admissionTestAuthorization(), admissionTestCommand())
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Admit error = %v, want %v", err, testCase.wantErr)
			}
			if result.Replayed != testCase.wantReplay {
				t.Fatalf("Replayed = %t", result.Replayed)
			}
			if !reflect.DeepEqual(order, testCase.wantOrder) {
				t.Fatalf("call order = %v, want %v", order, testCase.wantOrder)
			}
			if repository.calls != 0 {
				t.Fatalf("product mutation calls = %d", repository.calls)
			}
			if tx.commitCount != testCase.wantCommit {
				t.Fatalf("commits = %d, want %d", tx.commitCount, testCase.wantCommit)
			}
		})
	}
}

func TestAdmissionPersistenceFailureRollsBackIdempotencyAndProductFactsTogether(t *testing.T) {
	order := []string{}
	tx := &admissionRecordingTx{}
	repository := &admissionRecordingRepository{
		order: &order,
		err:   ErrAdmissionInsufficientStock,
	}
	service := NewAdmissionService(
		&admissionRecordingBeginner{tx: tx},
		&admissionRecordingIdempotency{
			order: &order,
			begin: idempotency.BeginResult{
				Outcome: idempotency.BeginStarted,
				Record:  idempotency.Record{RequestID: admissionTestRequest},
			},
		},
		&admissionRecordingAudit{order: &order},
		repository,
	)

	_, err := service.Admit(context.Background(), admissionTestAuthorization(), admissionTestCommand())
	if !errors.Is(err, ErrAdmissionInsufficientStock) {
		t.Fatalf("Admit error = %v", err)
	}
	if !reflect.DeepEqual(order, []string{"begin", "persist"}) {
		t.Fatalf("call order = %v", order)
	}
	if tx.commitCount != 0 || tx.rollbackCount != 1 {
		t.Fatalf("commit/rollback = %d/%d", tx.commitCount, tx.rollbackCount)
	}
}

func TestPostgresAdmissionRepositoryUsesOneAtomicFunctionAndServerIssuedIDs(t *testing.T) {
	serverIDs := []uuid.UUID{
		uuid.MustParse("66666666-6666-4666-8666-666666666666"),
		uuid.MustParse("77777777-7777-4777-8777-777777777777"),
		uuid.MustParse("88888888-8888-4888-8888-888888888888"),
	}
	index := 0
	repository := &PostgresAdmissionRepository{
		newUUID: func() (uuid.UUID, error) {
			result := serverIDs[index]
			index++
			return result, nil
		},
	}
	tx := &admissionFunctionTx{
		row: admissionFunctionRow{values: []any{
			admissionTestOrderID,
			"ZP-444444444444",
			"confirmed",
			int64(15000),
			int64(500),
			int64(15500),
			int64(15500),
		}},
	}
	admittedAt := time.Date(2026, 8, 11, 15, 0, 0, 0, time.UTC)
	result, err := repository.AdmitStarted(context.Background(), tx, AdmissionPersistenceCommand{
		Authorization: AdmissionAuthorization{
			TenantID: admissionTestTenantID,
			ActorID:  admissionTestActorID,
		},
		QuoteID:     admissionTestQuoteID,
		RequestHash: "sha256:" + strings.Repeat("a", 64),
		AdmittedAt:  admittedAt,
	})
	if err != nil {
		t.Fatalf("AdmitStarted: %v", err)
	}
	if result.OrderID != admissionTestOrderID || result.TotalPaise != 15500 {
		t.Fatalf("result = %#v", result)
	}
	for _, fragment := range []string{
		"FROM public.v2_068_admit_cod_order(",
		"$1::uuid",
		"$3::uuid",
		"$8::timestamptz",
	} {
		if !strings.Contains(tx.sql, fragment) {
			t.Fatalf("atomic function SQL missing %q", fragment)
		}
	}
	wantArgs := []any{
		admissionTestTenantID,
		admissionTestActorID,
		admissionTestQuoteID,
		serverIDs[0].String(),
		serverIDs[1].String(),
		serverIDs[2].String(),
		"sha256:" + strings.Repeat("a", 64),
		admittedAt,
	}
	if !reflect.DeepEqual(tx.args, wantArgs) {
		t.Fatalf("args = %#v, want %#v", tx.args, wantArgs)
	}
	if !strings.Contains(tx.pickingSQL, "INSERT INTO public.picking_task") ||
		!strings.Contains(tx.pickingSQL, "gen_random_uuid()") {
		t.Fatalf("atomic admission did not create a server-issued picking task: %s", tx.pickingSQL)
	}
	if !reflect.DeepEqual(tx.pickingArgs, []any{
		admissionTestTenantID, admissionTestOrderID, admittedAt,
	}) {
		t.Fatalf("picking task args = %#v", tx.pickingArgs)
	}
}

func admissionTestAuthorization() AdmissionAuthorization {
	return AdmissionAuthorization{
		TenantID:   admissionTestTenantID,
		ActorID:    admissionTestActorID,
		ActorType:  "customer",
		Capability: orderAdmissionCapability,
	}
}

func admissionTestCommand() AdmissionCommand {
	return AdmissionCommand{
		QuoteID:        admissionTestQuoteID,
		IdempotencyKey: "customer-order-admission-0001",
		RequestID:      admissionTestRequest,
	}
}

type admissionRecordingBeginner struct {
	tx *admissionRecordingTx
}

func (beginner *admissionRecordingBeginner) Begin(context.Context) (db.Tx, error) {
	return beginner.tx, nil
}

type admissionRecordingTx struct {
	commitCount   int
	rollbackCount int
}

func (*admissionRecordingTx) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.NewCommandTag("SET"), nil
}

func (*admissionRecordingTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("telemetry unavailable")
}

func (*admissionRecordingTx) QueryRow(context.Context, string, ...any) pgx.Row {
	panic("unexpected QueryRow")
}

func (tx *admissionRecordingTx) Commit(context.Context) error {
	tx.commitCount++
	return nil
}

func (tx *admissionRecordingTx) Rollback(context.Context) error {
	tx.rollbackCount++
	return nil
}

type admissionRecordingIdempotency struct {
	order       *[]string
	begin       idempotency.BeginResult
	replay      idempotency.Record
	beginRecord idempotency.Record
	completion  idempotency.StoredResponseCompletion
}

func (store *admissionRecordingIdempotency) BeginTx(
	_ context.Context,
	_ db.Tx,
	record idempotency.Record,
) (idempotency.BeginResult, error) {
	*store.order = append(*store.order, "begin")
	store.beginRecord = record
	return store.begin, nil
}

func (store *admissionRecordingIdempotency) LoadStoredReplayTx(
	context.Context,
	db.Tx,
	string,
	string,
	string,
	string,
) (idempotency.Record, error) {
	*store.order = append(*store.order, "load")
	return store.replay, nil
}

func (store *admissionRecordingIdempotency) CompleteStoredResponseTx(
	_ context.Context,
	_ db.Tx,
	completion idempotency.StoredResponseCompletion,
) error {
	*store.order = append(*store.order, "complete")
	store.completion = completion
	return nil
}

type admissionRecordingRepository struct {
	order  *[]string
	result AdmissionResult
	err    error
	calls  int
}

func (repository *admissionRecordingRepository) AdmitStarted(
	_ context.Context,
	_ db.Tx,
	_ AdmissionPersistenceCommand,
) (AdmissionResult, error) {
	*repository.order = append(*repository.order, "persist")
	repository.calls++
	return repository.result, repository.err
}

type admissionRecordingAudit struct {
	order   *[]string
	entries []audit.Entry
}

type admissionFunctionTx struct {
	admissionRecordingTx
	row         admissionFunctionRow
	sql         string
	args        []any
	pickingSQL  string
	pickingArgs []any
}

func (tx *admissionFunctionTx) QueryRow(_ context.Context, sql string, args ...any) pgx.Row {
	tx.sql = sql
	tx.args = append([]any(nil), args...)
	return tx.row
}

func (tx *admissionFunctionTx) Exec(
	_ context.Context,
	sql string,
	args ...any,
) (pgconn.CommandTag, error) {
	tx.pickingSQL = sql
	tx.pickingArgs = append([]any(nil), args...)
	return pgconn.NewCommandTag("INSERT 0 1"), nil
}

type admissionFunctionRow struct {
	values []any
	err    error
}

func (row admissionFunctionRow) Scan(destinations ...any) error {
	if row.err != nil {
		return row.err
	}
	if len(destinations) != len(row.values) {
		return errors.New("unexpected destination count")
	}
	for index, value := range row.values {
		switch destination := destinations[index].(type) {
		case *string:
			*destination = value.(string)
		case *int64:
			*destination = value.(int64)
		default:
			return errors.New("unexpected destination type")
		}
	}
	return nil
}

func (writer *admissionRecordingAudit) WriteAuditTx(
	_ context.Context,
	_ db.Tx,
	entry audit.Entry,
) error {
	*writer.order = append(*writer.order, "audit")
	writer.entries = append(writer.entries, entry)
	return nil
}
