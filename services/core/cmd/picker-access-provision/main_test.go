package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/zapna/core/internal/authstepup"
)

const (
	cliTargetActorID = "11111111-1111-4111-8111-111111111111"
	cliTenantID      = "22222222-2222-4222-8222-222222222222"
	cliStoreID       = "33333333-3333-4333-8333-333333333333"
	cliOutletID      = "44444444-4444-4444-8444-444444444444"
	cliRequestID     = "55555555-5555-4555-8555-555555555555"
	cliDatabaseURL   = "postgres://must-not-print"
	cliRawKey        = "raw-picker-idempotency-key"
)

func TestPickerAccessProvisionBindUsesFixedRequesterAndBoundedSuccess(t *testing.T) {
	actions := pickerAccessActions{}
	var captured authstepup.PickerOutletMembershipBindRequest
	actions.bind = func(_ context.Context, request authstepup.PickerOutletMembershipBindRequest) (authstepup.PickerOutletMembershipResult, error) {
		captured = request
		return authstepup.PickerOutletMembershipResult{Status: "active", Version: 3}, nil
	}
	factoryCalls := 0
	factory := func(_ context.Context, dsn string) (pickerAccessActions, func(), error) {
		factoryCalls++
		if dsn != cliDatabaseURL {
			t.Fatalf("factory DSN=%q", dsn)
		}
		return actions, func() {}, nil
	}
	lookup := func(key string) string {
		if key != pickerAccessDatabaseURLEnv {
			t.Fatalf("unexpected environment lookup %q", key)
		}
		return cliDatabaseURL
	}
	var stdout, stderr bytes.Buffer
	code := runCLI(context.Background(), pickerCLIArgs("bind"), lookup, &stdout, &stderr, factory)
	if code != 0 || stderr.Len() != 0 || factoryCalls != 1 {
		t.Fatalf("code=%d stdout=%q stderr=%q factoryCalls=%d", code, stdout.String(), stderr.String(), factoryCalls)
	}
	if captured.RequesterActorID != authstepup.PickerOutletMembershipRequesterID || captured.TargetActorID != cliTargetActorID || captured.TenantID != cliTenantID || captured.StoreID != cliStoreID || captured.OutletID != cliOutletID || captured.IdempotencyKey != cliRawKey || captured.RequestID != cliRequestID {
		t.Fatalf("bind request=%+v", captured)
	}
	if got := stdout.String(); got != "success correlation_id="+cliRequestID+" status=active version=3\n" {
		t.Fatalf("success output=%q", got)
	}
	assertBoundedPickerCLIOutput(t, stdout.String()+stderr.String())
}

func TestPickerAccessProvisionRevokeVersionConflictIsBounded(t *testing.T) {
	actions := pickerAccessActions{}
	actions.revoke = func(_ context.Context, request authstepup.PickerOutletMembershipRevokeRequest) (authstepup.PickerOutletMembershipResult, error) {
		if request.RequesterActorID != authstepup.PickerOutletMembershipRequesterID || request.ExpectedVersion != 2 {
			t.Fatalf("revoke request=%+v", request)
		}
		return authstepup.PickerOutletMembershipResult{}, &authstepup.PickerOutletMembershipProblem{
			Code:    authstepup.PickerOutletMembershipProblemVersionConflict,
			Current: &authstepup.PickerOutletMembershipResult{TargetActorID: cliTargetActorID, TenantID: cliTenantID, StoreID: cliStoreID, OutletID: cliOutletID, Status: "active", Version: 7},
		}
	}
	var stdout, stderr bytes.Buffer
	code := runCLI(context.Background(), pickerCLIArgs("revoke"), func(string) string { return cliDatabaseURL }, &stdout, &stderr, fixedPickerAccessFactory(actions))
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("code=%d stdout=%q", code, stdout.String())
	}
	want := "failure correlation_id=" + cliRequestID + " problem=" + authstepup.PickerOutletMembershipProblemVersionConflict + " current_version=7\n"
	if stderr.String() != want {
		t.Fatalf("version conflict output=%q, want %q", stderr.String(), want)
	}
	assertBoundedPickerCLIOutput(t, stderr.String())
}

func TestPickerAccessProvisionInvalidInputFailsBeforeFactory(t *testing.T) {
	invalid := [][]string{
		nil,
		{"unknown"},
		{"bind", "--target-actor-id", cliTargetActorID},
		append(pickerCLIArgs("bind"), "--requester-actor-id", cliTargetActorID),
		append(pickerCLIArgs("bind"), "--expected-version", "2"),
		append(pickerCLIArgs("revoke")[:len(pickerCLIArgs("revoke"))-2], "--expected-version", "0"),
		append(pickerCLIArgs("bind"), "--idempotency-key", "customer@example.com"),
		append(pickerCLIArgs("bind"), "--idempotency-key", strings.Repeat("a", 129)),
		append(pickerCLIArgs("bind"), "--target-actor-id", strings.ReplaceAll(cliTargetActorID, "-", "")),
	}
	for index, args := range invalid {
		t.Run(string(rune('a'+index)), func(t *testing.T) {
			factoryCalls := 0
			factory := func(context.Context, string) (pickerAccessActions, func(), error) {
				factoryCalls++
				return pickerAccessActions{}, func() {}, nil
			}
			var stdout, stderr bytes.Buffer
			if code := runCLI(context.Background(), args, func(string) string { return cliDatabaseURL }, &stdout, &stderr, factory); code == 0 || factoryCalls != 0 || stdout.Len() != 0 {
				t.Fatalf("args=%v code=%d factoryCalls=%d stdout=%q stderr=%q", args, code, factoryCalls, stdout.String(), stderr.String())
			}
			assertBoundedPickerCLIOutput(t, stderr.String())
		})
	}
}

func TestPickerAccessProvisionErrorsAndConfigurationStayBounded(t *testing.T) {
	actions := pickerAccessActions{bind: func(context.Context, authstepup.PickerOutletMembershipBindRequest) (authstepup.PickerOutletMembershipResult, error) {
		return authstepup.PickerOutletMembershipResult{}, errors.New("database secret=leak customer@example.com")
	}}
	for name, test := range map[string]struct {
		lookup  environmentLookup
		factory pickerAccessStoreFactory
	}{
		"missing dedicated database": {lookup: func(string) string { return "" }, factory: fixedPickerAccessFactory(actions)},
		"store failure":              {lookup: func(string) string { return cliDatabaseURL }, factory: fixedPickerAccessFactory(actions)},
	} {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := runCLI(context.Background(), pickerCLIArgs("bind"), test.lookup, &stdout, &stderr, test.factory); code == 0 || stdout.Len() != 0 {
				t.Fatalf("code=%d stdout=%q", code, stdout.String())
			}
			assertBoundedPickerCLIOutput(t, stderr.String())
		})
	}
}

func pickerCLIArgs(operation string) []string {
	args := []string{operation,
		"--target-actor-id", cliTargetActorID, "--tenant-id", cliTenantID,
		"--store-id", cliStoreID, "--outlet-id", cliOutletID,
		"--idempotency-key", cliRawKey, "--request-id", cliRequestID,
	}
	if operation == "revoke" {
		args = append(args, "--expected-version", "2")
	}
	return args
}

func fixedPickerAccessFactory(actions pickerAccessActions) pickerAccessStoreFactory {
	return func(context.Context, string) (pickerAccessActions, func(), error) {
		return actions, func() {}, nil
	}
}

func assertBoundedPickerCLIOutput(t *testing.T, output string) {
	t.Helper()
	if !strings.Contains(output, "correlation_id=") {
		t.Fatalf("output lacks correlation ID: %q", output)
	}
	for _, forbidden := range []string{cliTargetActorID, cliTenantID, cliStoreID, cliOutletID, cliRawKey, cliDatabaseURL, "customer@", "secret=", "database"} {
		if strings.Contains(output, forbidden) {
			t.Fatalf("output leaked %q: %q", forbidden, output)
		}
	}
}
