package orderroot

import (
	"context"
	"reflect"
	"testing"

	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

func TestCartReplaceCommitsProductSnapshotAndReplayRecordTogether(t *testing.T) {
	order := []string{}
	snapshot := cartTestSnapshot(2)
	tx := &admissionRecordingTx{}
	store := &admissionRecordingIdempotency{
		order: &order,
		begin: idempotency.BeginResult{
			Outcome: idempotency.BeginStarted,
			Record:  idempotency.Record{RequestID: admissionTestRequest},
		},
	}
	repository := &cartRepositoryStub{order: &order, snapshot: snapshot}
	service := NewCartService(
		&admissionRecordingBeginner{tx: tx},
		store,
		&admissionRecordingAudit{order: &order},
		repository,
	)

	result, err := service.Replace(
		context.Background(),
		CartAuthorization{
			TenantID:   admissionTestTenantID,
			ActorID:    admissionTestActorID,
			ActorType:  "customer",
			Capability: cartReplaceCapability,
			StoreID:    "66666666-6666-4666-8666-666666666666",
			OutletID:   "77777777-7777-4777-8777-777777777777",
		},
		CartReplaceCommand{
			ExpectedVersion: 0,
			Lines: []CartLineRequest{{
				ListingID: "88888888-8888-4888-8888-888888888888",
				Quantity:  2,
			}},
			IdempotencyKey: "customer-cart-replace-0001",
			RequestID:      admissionTestRequest,
		},
	)
	if err != nil {
		t.Fatalf("Replace: %v", err)
	}
	if !reflect.DeepEqual(order, []string{"begin", "replace", "audit", "complete"}) {
		t.Fatalf("call order = %v", order)
	}
	if result.CartID != snapshot.CartID || result.Version != 2 || result.SubtotalPaise != 19800 {
		t.Fatalf("snapshot = %#v", result)
	}
	if result.DisplaySubtotal != "₹198.00" ||
		result.Lines[0].DisplayUnitPrice != "₹99.00" ||
		result.Lines[0].DisplayLineTotal != "₹198.00" {
		t.Fatalf("server money presentation = %#v", result)
	}
	if tx.commitCount != 1 || tx.rollbackCount != 0 {
		t.Fatalf("commit/rollback = %d/%d", tx.commitCount, tx.rollbackCount)
	}
}

func TestCartReplaceRejectsDuplicateListingsBeforePersistence(t *testing.T) {
	repository := &cartRepositoryStub{}
	service := NewCartService(
		&admissionRecordingBeginner{tx: &admissionRecordingTx{}},
		&admissionRecordingIdempotency{},
		&admissionRecordingAudit{},
		repository,
	)
	_, err := service.Replace(
		context.Background(),
		CartAuthorization{
			TenantID: admissionTestTenantID, ActorID: admissionTestActorID,
			ActorType: "customer", Capability: cartReplaceCapability,
			StoreID: "66666666-6666-4666-8666-666666666666", OutletID: "77777777-7777-4777-8777-777777777777",
		},
		CartReplaceCommand{
			Lines: []CartLineRequest{
				{ListingID: "88888888-8888-4888-8888-888888888888", Quantity: 1},
				{ListingID: "88888888-8888-4888-8888-888888888888", Quantity: 2},
			},
			IdempotencyKey: "customer-cart-replace-0001",
			RequestID:      admissionTestRequest,
		},
	)
	if err != ErrCartInvalidRequest {
		t.Fatalf("Replace error = %v", err)
	}
	if repository.replaceCalls != 0 {
		t.Fatalf("replace calls = %d", repository.replaceCalls)
	}
}

func cartTestSnapshot(version int64) CartSnapshot {
	return CartSnapshot{
		CartID:  "99999999-9999-4999-8999-999999999999",
		Version: version,
		State:   "active",
		Lines: []CartLineSnapshot{{
			ListingID:       "88888888-8888-4888-8888-888888888888",
			ProductID:       "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
			DisplayName:     "Basmati Rice",
			PackSize:        "1 kg",
			UnitOfMeasure:   "kg",
			ImageUploadID:   "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
			Quantity:        2,
			UnitPricePaise:  9900,
			LineTotalPaise:  19800,
			AvailableToSell: 5,
			ListingVersion:  1,
			StockVersion:    1,
		}},
		SubtotalPaise: 19800,
	}
}

type cartRepositoryStub struct {
	order        *[]string
	snapshot     CartSnapshot
	err          error
	replaceCalls int
}

func (stub *cartRepositoryStub) Read(
	context.Context,
	db.Tx,
	CartAuthorization,
) (CartSnapshot, error) {
	return stub.snapshot, stub.err
}

func (stub *cartRepositoryStub) ReplaceStarted(
	_ context.Context,
	_ db.Tx,
	_ CartReplacePersistenceCommand,
) (CartSnapshot, error) {
	stub.replaceCalls++
	if stub.order != nil {
		*stub.order = append(*stub.order, "replace")
	}
	return stub.snapshot, stub.err
}
