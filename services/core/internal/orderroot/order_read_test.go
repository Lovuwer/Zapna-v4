package orderroot

import (
	"context"
	"errors"
	"testing"

	"github.com/zapna/core/internal/db"
)

func TestOrderReadServiceUsesOneAudienceBoundTenantProjection(t *testing.T) {
	t.Parallel()
	tx := &admissionRecordingTx{}
	repository := &orderReadRecordingRepository{
		results: []OrderProjection{{
			OrderID:     "44444444-4444-4444-8444-444444444444",
			OrderNumber: "ZP-444444444444", Status: "confirmed",
		}},
	}
	service := NewOrderReadService(
		&admissionRecordingBeginner{tx: tx},
		repository,
	)
	authorization := OrderReadAuthorization{
		TenantID:  "11111111-1111-4111-8111-111111111111",
		ActorID:   "22222222-2222-4222-8222-222222222222",
		ActorType: "customer", Capability: "customer.order.read",
	}
	results, err := service.List(
		context.Background(), authorization,
		"55555555-5555-4555-8555-555555555555",
	)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(results) != 1 || results[0].Status != "confirmed" {
		t.Fatalf("results = %#v", results)
	}
	if repository.authorization != authorization ||
		tx.commitCount != 1 || tx.rollbackCount != 0 {
		t.Fatalf("authorization/transaction = %#v %d/%d", repository.authorization, tx.commitCount, tx.rollbackCount)
	}
}

func TestOrderReadServiceRejectsCrossAudienceCapability(t *testing.T) {
	t.Parallel()
	service := &OrderReadService{}
	_, err := service.List(context.Background(), OrderReadAuthorization{
		TenantID:  "11111111-1111-4111-8111-111111111111",
		ActorID:   "22222222-2222-4222-8222-222222222222",
		ActorType: "picker", Capability: "operator.order.read",
	}, "55555555-5555-4555-8555-555555555555")
	if !errors.Is(err, ErrOrderReadUnauthorized) {
		t.Fatalf("error = %v", err)
	}
}

func TestDisplayOrderINRSerializesPaiseOnlyAtReadBoundary(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		paise int64
		want  string
	}{
		{paise: 0, want: "₹0.00"},
		{paise: 5, want: "₹0.05"},
		{paise: 105, want: "₹1.05"},
		{paise: 20500, want: "₹205.00"},
		{paise: -1, want: ""},
	} {
		if got := DisplayOrderINR(test.paise); got != test.want {
			t.Fatalf("DisplayOrderINR(%d) = %q, want %q", test.paise, got, test.want)
		}
	}
}

type orderReadRecordingRepository struct {
	authorization OrderReadAuthorization
	results       []OrderProjection
	err           error
}

func (repository *orderReadRecordingRepository) List(
	_ context.Context,
	_ db.Tx,
	authorization OrderReadAuthorization,
) ([]OrderProjection, error) {
	repository.authorization = authorization
	return repository.results, repository.err
}
