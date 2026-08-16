package commercialconfig

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/tenantscope"
)

func TestActivationBeginOutcomesUseExactOrderAndSkipProductSQL(t *testing.T) {
	command := activationTestCommand()
	authorization := activationTestAuthorization(t, command.Scope, command.ExpectedVersion, true)
	replayBody := []byte(`{"data":{"minimum_order_subtotal_paise":10000,"delivery_fee_paise":500,"free_delivery_subtotal_threshold_paise":20000,"version":1},"meta":{"request_id":"11111111-1111-4111-8111-111111111111","served_at":"2026-08-15T00:00:00Z","api_version":"v1","schema_version":"1.0.0"}}`)
	tests := []struct {
		name         string
		outcome      string
		beginErr     error
		replayErr    error
		wantErr      error
		wantOrder    []string
		wantReplay   bool
		wantCommit   int
		wantDecision string
	}{
		{name: "key reuse", outcome: idempotency.BeginKeyReuse, wantErr: ErrActivationKeyReuse, wantOrder: []string{"begin", "audit"}, wantCommit: 1, wantDecision: "deny"},
		{name: "in progress", outcome: idempotency.BeginInProgress, wantErr: ErrActivationInProgress, wantOrder: []string{"begin", "audit"}, wantCommit: 1, wantDecision: "deny"},
		{name: "replay", outcome: idempotency.BeginReplay, wantOrder: []string{"begin", "load", "audit"}, wantReplay: true, wantCommit: 1, wantDecision: "replay"},
		{name: "terminal replay", outcome: idempotency.BeginTerminalReplay, wantOrder: []string{"begin", "load", "audit"}, wantReplay: true, wantCommit: 1, wantDecision: "replay"},
		{name: "begin error", beginErr: errors.New("unsafe begin detail"), wantErr: ErrActivationUnavailable, wantOrder: []string{"begin"}},
		{name: "replay load error", outcome: idempotency.BeginReplay, replayErr: errors.New("unsafe replay detail"), wantErr: ErrActivationUnavailable, wantOrder: []string{"begin", "load"}},
		{name: "unknown", outcome: "future", wantErr: ErrActivationUnavailable, wantOrder: []string{"begin"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			order := []string{}
			tx := &readerRecordingTx{}
			beginner := &readerRecordingBeginner{tx: tx}
			store := &activationRecordingStore{
				order:     &order,
				begin:     idempotency.BeginResult{Outcome: test.outcome, Record: idempotency.Record{RequestID: command.RequestID}},
				beginErr:  test.beginErr,
				replay:    idempotency.Record{ResponseStatus: 200, ResponseBody: replayBody},
				replayErr: test.replayErr,
			}
			service := activationServiceForTransactionTest(beginner, store, &order)
			writer := &activationRecordingAudit{order: &order}
			service.auditWriter = writer
			result, err := service.Activate(context.Background(), authorization, command)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("Activate error = %v, want %v", err, test.wantErr)
			}
			if !reflect.DeepEqual(order, test.wantOrder) {
				t.Fatalf("call order = %v, want %v", order, test.wantOrder)
			}
			if result.Replayed != test.wantReplay {
				t.Fatalf("Replayed = %t, want %t", result.Replayed, test.wantReplay)
			}
			if tx.commitCount != test.wantCommit || tx.rollbackCount != 1-test.wantCommit {
				t.Fatalf("commit/rollback = %d/%d, want %d/%d", tx.commitCount, tx.rollbackCount, test.wantCommit, 1-test.wantCommit)
			}
			if test.wantDecision != "" {
				if len(writer.entries) != 1 || writer.entries[0].Decision != test.wantDecision {
					t.Fatalf("audit entries = %#v, want decision %q", writer.entries, test.wantDecision)
				}
			} else if len(writer.entries) != 0 {
				t.Fatalf("unexpected audit entries = %#v", writer.entries)
			}
		})
	}
}

func TestActivationStartedLocksReadsInsertsAuditsAndCompletesExactlyOnce(t *testing.T) {
	command := activationTestCommand()
	authorization := activationTestAuthorization(t, command.Scope, command.ExpectedVersion, true)
	order := []string{}
	tx := &readerRecordingTx{}
	beginner := &readerRecordingBeginner{tx: tx}
	store := &activationRecordingStore{
		order: &order,
		begin: idempotency.BeginResult{
			Outcome: idempotency.BeginStarted,
			Record:  idempotency.Record{RequestID: command.RequestID},
		},
	}
	service := activationServiceForTransactionTest(beginner, store, &order)

	result, err := service.Activate(context.Background(), authorization, command)
	if err != nil {
		t.Fatal(err)
	}
	wantOrder := []string{"begin", "lock", "read", "insert", "audit", "complete"}
	if !reflect.DeepEqual(order, wantOrder) {
		t.Fatalf("call order = %v, want %v", order, wantOrder)
	}
	if result.Facts.Version != 1 || result.Status != 200 || result.Replayed {
		t.Fatalf("result = %#v, want fresh version 1", result)
	}
	var envelope struct {
		Data commercialConfigurationActivationResponse `json:"data"`
		Meta struct {
			RequestID     string `json:"request_id"`
			ServedAt      string `json:"served_at"`
			APIVersion    string `json:"api_version"`
			SchemaVersion string `json:"schema_version"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(result.Body, &envelope); err != nil {
		t.Fatalf("response body is not JSON: %v", err)
	}
	if envelope.Data.Version != 1 ||
		envelope.Meta.RequestID != command.RequestID ||
		envelope.Meta.ServedAt == "" ||
		envelope.Meta.APIVersion != "v1" ||
		envelope.Meta.SchemaVersion != "1.0.0" {
		t.Fatalf("response envelope = %#v, want published activation envelope", envelope)
	}
	if tx.commitCount != 1 || tx.rollbackCount != 0 {
		t.Fatalf("commit/rollback = %d/%d, want 1/0", tx.commitCount, tx.rollbackCount)
	}
	if store.beginRecord.ExpiresAt.IsZero() == false {
		t.Fatal("BeginTx record supplied a caller expiration")
	}
	if store.completion.AttemptID != command.RequestID ||
		store.completion.RequestHash == "" ||
		store.completion.ResponseStatus != result.Status ||
		string(store.completion.ResponseBody) != string(result.Body) {
		t.Fatalf("completion = %#v, want exact durable response and attempt", store.completion)
	}
}

func TestActivationStartedFailureRollsBackWithoutRetry(t *testing.T) {
	command := activationTestCommand()
	authorization := activationTestAuthorization(t, command.Scope, command.ExpectedVersion, true)
	tests := []struct {
		name        string
		current     Facts
		currentErr  error
		insertErr   error
		auditErr    error
		completeErr error
		wantErr     error
		wantOrder   []string
	}{
		{name: "stale version", current: Facts{Version: 1}, wantErr: ErrActivationVersionConflict, wantOrder: []string{"begin", "lock", "read"}},
		{name: "read failure", currentErr: errors.New("unsafe read detail"), wantErr: ErrActivationUnavailable, wantOrder: []string{"begin", "lock", "read"}},
		{name: "insert failure", insertErr: errors.New("unsafe insert detail"), wantErr: ErrActivationUnavailable, wantOrder: []string{"begin", "lock", "read", "insert"}},
		{name: "audit failure", auditErr: errors.New("unsafe audit detail"), wantErr: ErrActivationUnavailable, wantOrder: []string{"begin", "lock", "read", "insert", "audit"}},
		{name: "completion failure", completeErr: errors.New("unsafe completion detail"), wantErr: ErrActivationUnavailable, wantOrder: []string{"begin", "lock", "read", "insert", "audit", "complete"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			order := []string{}
			tx := &readerRecordingTx{}
			beginner := &readerRecordingBeginner{tx: tx}
			store := &activationRecordingStore{
				order:       &order,
				begin:       idempotency.BeginResult{Outcome: idempotency.BeginStarted, Record: idempotency.Record{RequestID: command.RequestID}},
				completeErr: test.completeErr,
			}
			service := activationServiceForTransactionTest(beginner, store, &order)
			service.readCurrent = func(context.Context, db.Tx, ReadCurrentQuery) (Facts, error) {
				order = append(order, "read")
				return test.current, test.currentErr
			}
			service.insertFacts = func(context.Context, db.Tx, Facts, string) error {
				order = append(order, "insert")
				return test.insertErr
			}
			service.auditWriter = &activationRecordingAudit{order: &order, err: test.auditErr}

			_, err := service.Activate(context.Background(), authorization, command)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("Activate error = %v, want %v", err, test.wantErr)
			}
			if !reflect.DeepEqual(order, test.wantOrder) {
				t.Fatalf("call order = %v, want %v", order, test.wantOrder)
			}
			if tx.commitCount != 0 || tx.rollbackCount != 1 {
				t.Fatalf("commit/rollback = %d/%d, want 0/1", tx.commitCount, tx.rollbackCount)
			}
		})
	}
}

func TestInsertActivationFactsUsesAppendOnlyRevisionAndVerifiedActor(t *testing.T) {
	facts := validFacts()
	tx := &activationInsertTx{tag: pgconn.NewCommandTag("INSERT 0 1")}
	if err := insertActivationFacts(context.Background(), tx, facts, activationTestActorID); err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{
		"INSERT INTO public.commerce_configuration_revision",
		"created_by_actor_id",
		"$1::uuid", "$8",
	} {
		if !strings.Contains(tx.sql, fragment) {
			t.Fatalf("insert SQL does not contain %q", fragment)
		}
	}
	wantArgs := []any{
		facts.Scope.TenantID, facts.Scope.StoreID, facts.Scope.OutletID, facts.Version,
		facts.MinimumOrderSubtotalPaise, facts.DeliveryFeePaise,
		facts.FreeDeliverySubtotalThresholdPaise, activationTestActorID,
	}
	if !reflect.DeepEqual(tx.args, wantArgs) {
		t.Fatalf("insert args = %#v, want %#v", tx.args, wantArgs)
	}
	if err := insertActivationFacts(context.Background(), tx, facts, ""); !errors.Is(err, ErrActivationUnavailable) {
		t.Fatalf("blank actor error = %v, want unavailable", err)
	}
}

type activationRecordingStore struct {
	order       *[]string
	begin       idempotency.BeginResult
	beginErr    error
	replay      idempotency.Record
	replayErr   error
	completeErr error
	beginRecord idempotency.Record
	completion  idempotency.StoredResponseCompletion
}

type activationInsertTx struct {
	*readerRecordingTx
	tag  pgconn.CommandTag
	err  error
	sql  string
	args []any
}

func (tx *activationInsertTx) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	tx.sql = sql
	tx.args = append([]any(nil), args...)
	return tx.tag, tx.err
}

func (store *activationRecordingStore) BeginTx(_ context.Context, _ db.Tx, record idempotency.Record) (idempotency.BeginResult, error) {
	*store.order = append(*store.order, "begin")
	store.beginRecord = record
	return store.begin, store.beginErr
}

func (store *activationRecordingStore) LoadStoredReplayTx(context.Context, db.Tx, string, string, string, string) (idempotency.Record, error) {
	*store.order = append(*store.order, "load")
	return store.replay, store.replayErr
}

func (store *activationRecordingStore) CompleteStoredResponseTx(_ context.Context, _ db.Tx, completion idempotency.StoredResponseCompletion) error {
	*store.order = append(*store.order, "complete")
	store.completion = completion
	return store.completeErr
}

type activationRecordingAudit struct {
	order   *[]string
	err     error
	entries []audit.Entry
}

func (writer *activationRecordingAudit) WriteAuditTx(_ context.Context, _ db.Tx, entry audit.Entry) error {
	*writer.order = append(*writer.order, "audit")
	writer.entries = append(writer.entries, entry)
	return writer.err
}

func activationServiceForTransactionTest(
	beginner db.Beginner,
	store activationIdempotencyStore,
	order *[]string,
) *ActivationService {
	return &ActivationService{
		database: beginner, idempotencyStore: store,
		auditWriter: &activationRecordingAudit{order: order},
		lockScope: func(context.Context, db.Tx, tenantscope.Scope) error {
			*order = append(*order, "lock")
			return nil
		},
		readCurrent: func(context.Context, db.Tx, ReadCurrentQuery) (Facts, error) {
			*order = append(*order, "read")
			return Facts{}, ErrCurrentNotFound
		},
		insertFacts: func(context.Context, db.Tx, Facts, string) error {
			*order = append(*order, "insert")
			return nil
		},
	}
}

var _ authstepup.StepUpTokenConsumer = activationTestConsumer{}
