package authstepup

import (
	"errors"
	"testing"

	"github.com/zapna/core/internal/idempotency"
)

func TestCustomerDeviceBindingFailureClassKeepsIdempotencyDiagnosticsBounded(t *testing.T) {
	tests := []struct {
		err  error
		want string
	}{
		{idempotency.ErrKeyMissing, "idempotency_key_missing"},
		{idempotency.ErrKeyInvalid, "idempotency_key_invalid"},
		{idempotency.ErrTenantIdentityInvalid, "idempotency_identity_invalid"},
		{idempotency.ErrWrongRequestHash, "idempotency_request_hash_invalid"},
		{idempotency.ErrStaleAttempt, "idempotency_attempt_invalid"},
		{idempotency.ErrRecordNotFound, "idempotency_record_missing"},
		{idempotency.ErrStoreUnavailable, "idempotency_store_unavailable"},
		{errors.New("private detail"), "unknown"},
	}
	for _, test := range tests {
		if got := customerDeviceBindingFailureClass(test.err); got != test.want {
			t.Fatalf("customerDeviceBindingFailureClass() = %q, want %q", got, test.want)
		}
	}
}
