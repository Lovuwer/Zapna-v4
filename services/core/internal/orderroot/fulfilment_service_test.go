package orderroot

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

func TestFulfilmentServicePersistsMutationAuditAndReplayReceiptAtomically(t *testing.T) {
	t.Parallel()
	order := []string{}
	tx := &admissionRecordingTx{}
	idempotencyStore := &admissionRecordingIdempotency{
		order: &order,
		begin: idempotency.BeginResult{
			Outcome: idempotency.BeginStarted,
			Record:  idempotency.Record{RequestID: "attempt-fulfilment-1"},
		},
	}
	repository := &fulfilmentRecordingRepository{
		order: &order,
		result: FulfilmentResult{
			OrderID:     "44444444-4444-4444-8444-444444444444",
			OrderNumber: "ZP-444444444444", Status: "picking",
			CODDuePaise: 15500, TaskState: "claimed", Version: 2,
		},
	}
	auditWriter := &admissionRecordingAudit{order: &order}
	service := NewFulfilmentService(
		&admissionRecordingBeginner{tx: tx},
		idempotencyStore,
		auditWriter,
		repository,
	)
	service.now = func() time.Time {
		return time.Date(2026, 8, 11, 17, 45, 0, 0, time.UTC)
	}

	result, err := service.Apply(
		context.Background(),
		FulfilmentAuthorization{
			TenantID:  "11111111-1111-4111-8111-111111111111",
			ActorID:   "22222222-2222-4222-8222-222222222222",
			ActorType: "picker", Capability: "picker.task.claim",
		},
		FulfilmentCommand{
			OrderID: "44444444-4444-4444-8444-444444444444",
			Action:  ActionPickerClaim, IdempotencyKey: "picker-claim-order-0001",
			RequestID: "55555555-5555-4555-8555-555555555555",
		},
	)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if result.Status != "picking" || result.TaskState != "claimed" {
		t.Fatalf("result = %#v", result)
	}
	if !reflect.DeepEqual(order, []string{"begin", "persist", "audit", "complete"}) {
		t.Fatalf("call order = %v", order)
	}
	if tx.commitCount != 1 || tx.rollbackCount != 0 {
		t.Fatalf("commit/rollback = %d/%d", tx.commitCount, tx.rollbackCount)
	}
	if repository.command.RequestHash == "" ||
		repository.command.OccurredAt != service.now() {
		t.Fatalf("persistence command = %#v", repository.command)
	}
	if idempotencyStore.completion.ResponseStatus != 200 {
		t.Fatalf("completion = %#v", idempotencyStore.completion)
	}
}

func TestFulfilmentServiceRejectsWrongActorOrCapabilityBeforeDatabase(t *testing.T) {
	t.Parallel()
	service := &FulfilmentService{}
	base := FulfilmentAuthorization{
		TenantID:  "11111111-1111-4111-8111-111111111111",
		ActorID:   "22222222-2222-4222-8222-222222222222",
		ActorType: "operator", Capability: "picker.task.claim",
	}
	command := FulfilmentCommand{
		OrderID: "44444444-4444-4444-8444-444444444444",
		Action:  ActionPickerClaim, IdempotencyKey: "picker-claim-order-0001",
		RequestID: "55555555-5555-4555-8555-555555555555",
	}
	if _, err := service.Apply(context.Background(), base, command); !errors.Is(err, ErrFulfilmentUnauthorized) {
		t.Fatalf("wrong actor error = %v", err)
	}
	base.ActorType = "picker"
	base.Capability = "picker.task.read"
	if _, err := service.Apply(context.Background(), base, command); !errors.Is(err, ErrFulfilmentUnauthorized) {
		t.Fatalf("wrong capability error = %v", err)
	}
}

type fulfilmentRecordingRepository struct {
	order   *[]string
	result  FulfilmentResult
	err     error
	command FulfilmentPersistenceCommand
}

func (repository *fulfilmentRecordingRepository) Apply(
	_ context.Context,
	_ db.Tx,
	command FulfilmentPersistenceCommand,
) (FulfilmentResult, error) {
	*repository.order = append(*repository.order, "persist")
	repository.command = command
	return repository.result, repository.err
}
