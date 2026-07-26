package commercialconfig

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/zapna/core/internal/tenantscope"
)

func TestReadCurrentQueryValidation(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*ReadCurrentQuery)
		want   error
	}{
		{name: "valid", mutate: func(*ReadCurrentQuery) {}},
		{
			name: "invalid_scope",
			mutate: func(query *ReadCurrentQuery) {
				query.Scope.OutletID = "not-a-uuid"
			},
			want: ErrInvalidScope,
		},
		{
			name: "missing_request",
			mutate: func(query *ReadCurrentQuery) {
				query.RequestID = ""
			},
			want: ErrInvalidReadQuery,
		},
		{
			name: "noncanonical_actor",
			mutate: func(query *ReadCurrentQuery) {
				query.ActorID = " operator "
			},
			want: ErrInvalidReadQuery,
		},
		{
			name: "overlong_request",
			mutate: func(query *ReadCurrentQuery) {
				query.RequestID = strings.Repeat("r", 257)
			},
			want: ErrInvalidReadQuery,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			query := validReadCurrentQuery()
			testCase.mutate(&query)

			if err := validateReadCurrentQuery(query); !errors.Is(err, testCase.want) {
				t.Fatalf("validateReadCurrentQuery() error = %v, want %v", err, testCase.want)
			}
		})
	}
}

func TestReaderContractAndStableErrors(t *testing.T) {
	var _ Reader = readerFunc(func(context.Context, ReadCurrentQuery) (Facts, error) {
		return Facts{}, nil
	})

	for err, want := range map[error]string{
		ErrInvalidReadQuery: "commercial_configuration_read_invalid",
		ErrCurrentNotFound:  "commercial_configuration_not_found",
		ErrCurrentCorrupt:   "commercial_configuration_corrupt",
		ErrCurrentRead:      "commercial_configuration_read_failed",
	} {
		if err.Error() != want {
			t.Errorf("error = %q, want %q", err, want)
		}
	}
}

type readerFunc func(context.Context, ReadCurrentQuery) (Facts, error)

func (read readerFunc) ReadCurrent(ctx context.Context, query ReadCurrentQuery) (Facts, error) {
	return read(ctx, query)
}

func validReadCurrentQuery() ReadCurrentQuery {
	return ReadCurrentQuery{
		Scope: tenantscope.Scope{
			TenantID: "11111111-1111-4111-8111-111111111111",
			StoreID:  "22222222-2222-4222-8222-222222222222",
			OutletID: "33333333-3333-4333-8333-333333333333",
		},
		RequestID: "request-1",
		ActorID:   "operator-1",
	}
}
