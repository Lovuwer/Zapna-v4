package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/zapna/core/internal/staffprovisioning"
)

func TestRunCLIProvisionsOneStaffIdentityAndWritesOnlySafeReceipt(t *testing.T) {
	t.Parallel()

	const phone = "+919876543210"
	service := &fakeStaffProvisioningService{
		result: staffprovisioning.Result{
			ActorID:  "44444444-4444-4444-8444-444444444444",
			TenantID: "11111111-1111-4111-8111-111111111111",
			StoreID:  "22222222-2222-4222-8222-222222222222",
			OutletID: "33333333-3333-4333-8333-333333333333",
			Role:     staffprovisioning.RolePicker,
			State:    staffprovisioning.StateActive,
		},
	}
	input := strings.NewReader(`{
		"tenant_id":"11111111-1111-4111-8111-111111111111",
		"store_id":"22222222-2222-4222-8222-222222222222",
		"outlet_id":"33333333-3333-4333-8333-333333333333",
		"name":"Pilot Picker",
		"phone_e164":"` + phone + `",
		"role":"picker",
		"operation_id":"55555555-5555-4555-8555-555555555555"
	}`)
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := runCLI(
		context.Background(),
		input,
		&stdout,
		&stderr,
		func(context.Context, environmentLookup, fileReader) (staffProvisioningService, func(), error) {
			return service, func() {}, nil
		},
		nil,
		nil,
	)

	if exitCode != 0 {
		t.Fatalf("exit = %d, stderr = %q", exitCode, stderr.String())
	}
	if service.calls != 1 {
		t.Fatalf("provision calls = %d, want 1", service.calls)
	}
	if service.request.Phone != phone ||
		service.request.IdempotencyKey != "55555555-5555-4555-8555-555555555555" ||
		service.request.RequestID != "55555555-5555-4555-8555-555555555555" {
		t.Fatalf("request binding = %#v", service.request)
	}
	if strings.Contains(stdout.String(), phone) ||
		strings.Contains(stdout.String(), "Pilot Picker") ||
		!strings.Contains(stdout.String(), `"actor_id":"44444444-4444-4444-8444-444444444444"`) ||
		!strings.Contains(stdout.String(), `"state":"active"`) {
		t.Fatalf("unsafe or incomplete stdout = %q", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestRunCLIFailsClosedWithoutLeakingPrivateInputOrProviderDetail(t *testing.T) {
	t.Parallel()

	const phone = "+919876543210"
	service := &fakeStaffProvisioningService{
		err: errors.New("provider rejected token private-token-value for " + phone),
	}
	input := strings.NewReader(`{
		"tenant_id":"11111111-1111-4111-8111-111111111111",
		"store_id":"22222222-2222-4222-8222-222222222222",
		"outlet_id":"33333333-3333-4333-8333-333333333333",
		"name":"Pilot Rider",
		"phone_e164":"` + phone + `",
		"role":"rider",
		"operation_id":"55555555-5555-4555-8555-555555555555"
	}`)
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := runCLI(
		context.Background(),
		input,
		&stdout,
		&stderr,
		func(context.Context, environmentLookup, fileReader) (staffProvisioningService, func(), error) {
			return service, func() {}, nil
		},
		nil,
		nil,
	)

	if exitCode != 1 || stdout.Len() != 0 {
		t.Fatalf("exit = %d, stdout = %q", exitCode, stdout.String())
	}
	if strings.Contains(stderr.String(), phone) ||
		strings.Contains(stderr.String(), "private-token-value") ||
		!strings.Contains(stderr.String(), "staff provisioning failed reason=operation_unavailable correlation_id=") {
		t.Fatalf("unsafe stderr = %q", stderr.String())
	}
}

func TestProvisionFailureReasonIsAllowlisted(t *testing.T) {
	t.Parallel()

	tests := []struct {
		err  error
		want string
	}{
		{staffprovisioning.ErrInvalidRequest, "request_invalid"},
		{staffprovisioning.ErrIdentityUnavailable, "identity_unavailable"},
		{staffprovisioning.ErrConflict, "conflict"},
		{staffprovisioning.ErrStoreUnavailable, "store_unavailable"},
		{errors.New("private provider detail"), "operation_unavailable"},
	}
	for _, test := range tests {
		if got := provisionFailureReason(test.err); got != test.want {
			t.Fatalf("provisionFailureReason(%v) = %q, want %q", test.err, got, test.want)
		}
	}
}

func TestRunCLIRejectsUnknownOrTrailingInputBeforeProvisioning(t *testing.T) {
	t.Parallel()

	for _, input := range []string{
		`{"tenant_id":"11111111-1111-4111-8111-111111111111","unknown":"value"}`,
		`{"tenant_id":"11111111-1111-4111-8111-111111111111"} {}`,
	} {
		service := &fakeStaffProvisioningService{}
		var stderr bytes.Buffer
		exitCode := runCLI(
			context.Background(),
			strings.NewReader(input),
			&bytes.Buffer{},
			&stderr,
			func(context.Context, environmentLookup, fileReader) (staffProvisioningService, func(), error) {
				return service, func() {}, nil
			},
			nil,
			nil,
		)
		if exitCode != 1 || service.calls != 0 {
			t.Fatalf("input %q: exit=%d calls=%d", input, exitCode, service.calls)
		}
	}
}

type fakeStaffProvisioningService struct {
	request staffprovisioning.Request
	result  staffprovisioning.Result
	err     error
	calls   int
}

func (f *fakeStaffProvisioningService) Provision(
	_ context.Context,
	request staffprovisioning.Request,
) (staffprovisioning.Result, error) {
	f.calls++
	f.request = request
	return f.result, f.err
}
