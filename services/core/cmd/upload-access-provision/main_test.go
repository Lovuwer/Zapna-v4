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
	cliActorID    = "11111111-1111-4111-8111-111111111111"
	cliCaseID     = "22222222-2222-4222-8222-222222222222"
	cliUploadID   = "33333333-3333-4333-8333-333333333333"
	cliApprovalID = "44444444-4444-4444-8444-444444444444"
)

func TestUploadAccessProvisionBindDryRunAndCommitUseSeparateAuthority(t *testing.T) {
	if bindOperationIdentity != "CLI upload-access-provision bind" {
		t.Fatalf("bind operation identity = %q", bindOperationIdentity)
	}
	store := &recordingUploadAccessStore{}
	factory := fixedUploadAccessStoreFactory(store)
	lookup := func(key string) string {
		if key == "ZAPNA_UPLOAD_ACCESS_OPERATOR_ACTOR_ID" {
			return cliActorID
		}
		return "customer@example.com secret=must-not-print"
	}
	for _, test := range []struct {
		name string
		args []string
	}{
		{name: "dry run", args: []string{"bind", "--case-id", cliCaseID, "--upload-id", cliUploadID, "--bind-request-id", cliApprovalID, "--dry-run"}},
		{name: "commit", args: []string{"bind", "--case-id", cliCaseID, "--upload-id", cliUploadID, "--bind-request-id", cliApprovalID}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := runCLI(context.Background(), test.args, lookup, &stdout, &stderr, factory); code != 0 {
				t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
			}
			assertSafeCLIOutput(t, stdout.String()+stderr.String())
		})
	}
	if store.validateCalls != 1 || store.bindCalls != 1 || store.revokeCalls != 0 {
		t.Fatalf("calls validate/bind/revoke = %d/%d/%d", store.validateCalls, store.bindCalls, store.revokeCalls)
	}
	if store.lastBind.ActorID != cliActorID || store.lastBind.CaseID != cliCaseID || store.lastBind.UploadID != cliUploadID || store.lastBind.TwoPersonRequestID != cliApprovalID || store.lastBind.RequestContextID == "" {
		t.Fatalf("bind request = %#v", store.lastBind)
	}
}

func TestUploadAccessProvisionRevokeCannotConsumeBindApproval(t *testing.T) {
	store := &recordingUploadAccessStore{}
	lookup := func(key string) string {
		if key == "ZAPNA_UPLOAD_ACCESS_OPERATOR_ACTOR_ID" {
			return cliActorID
		}
		return "safe"
	}
	valid := []string{"revoke", "--case-id", cliCaseID, "--upload-id", cliUploadID, "--expected-binding-version", "2"}
	var stdout, stderr bytes.Buffer
	if code := runCLI(context.Background(), valid, lookup, &stdout, &stderr, fixedUploadAccessStoreFactory(store)); code != 0 {
		t.Fatalf("valid revoke code=%d stderr=%q", code, stderr.String())
	}
	if store.revokeCalls != 1 || store.lastRevoke.ExpectedBindingVersion != 2 || store.lastRevoke.ActorID != cliActorID {
		t.Fatalf("revoke request = %#v", store.lastRevoke)
	}
	for _, invalid := range [][]string{
		{"revoke", "--case-id", cliCaseID, "--upload-id", cliUploadID, "--expected-binding-version", "2", "--bind-request-id", cliApprovalID},
		{"revoke", "--case-id", cliCaseID, "--upload-id", cliUploadID, "--expected-binding-version", "2", "--dry-run"},
		{"bind", "--case-id", cliCaseID, "--upload-id", cliUploadID, "--bind-request-id", cliApprovalID, "--tenant-id", cliActorID},
	} {
		stdout.Reset()
		stderr.Reset()
		if code := runCLI(context.Background(), invalid, lookup, &stdout, &stderr, fixedUploadAccessStoreFactory(store)); code == 0 {
			t.Fatalf("unsafe args accepted: %v", invalid)
		}
		assertSafeCLIOutput(t, stdout.String()+stderr.String())
	}
}

func TestUploadAccessProvisionPrintsOnlyBoundedFailure(t *testing.T) {
	store := &recordingUploadAccessStore{err: errors.New("database secret=leak customer@example.com")}
	lookup := func(key string) string {
		if key == "ZAPNA_UPLOAD_ACCESS_OPERATOR_ACTOR_ID" {
			return cliActorID
		}
		return "secret=environment-leak"
	}
	var stdout, stderr bytes.Buffer
	code := runCLI(context.Background(), []string{"bind", "--case-id", cliCaseID, "--upload-id", cliUploadID, "--bind-request-id", cliApprovalID}, lookup, &stdout, &stderr, fixedUploadAccessStoreFactory(store))
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("code/stdout = %d/%q", code, stdout.String())
	}
	assertSafeCLIOutput(t, stderr.String())
}

func assertSafeCLIOutput(t *testing.T, output string) {
	t.Helper()
	if !strings.Contains(output, "correlation_id=") {
		t.Fatalf("output lacks correlation ID: %q", output)
	}
	for _, forbidden := range []string{cliActorID, cliCaseID, cliUploadID, cliApprovalID, "customer@", "secret=", "database"} {
		if strings.Contains(output, forbidden) {
			t.Fatalf("output leaked %q: %q", forbidden, output)
		}
	}
}

type recordingUploadAccessStore struct {
	validateCalls int
	bindCalls     int
	revokeCalls   int
	lastBind      authstepup.V2029UploadSupportBindRequest
	lastRevoke    authstepup.V2029UploadSupportRevokeRequest
	err           error
}

func (store *recordingUploadAccessStore) ValidateBind(_ context.Context, request authstepup.V2029UploadSupportBindRequest) (authstepup.AuthorizationDecision, error) {
	store.validateCalls++
	store.lastBind = request
	return authstepup.AuthorizationDecision{Allowed: store.err == nil}, store.err
}

func (store *recordingUploadAccessStore) Bind(_ context.Context, request authstepup.V2029UploadSupportBindRequest) (authstepup.V2029UploadSupportCaseBinding, authstepup.AuthorizationDecision, error) {
	store.bindCalls++
	store.lastBind = request
	return authstepup.V2029UploadSupportCaseBinding{}, authstepup.AuthorizationDecision{Allowed: store.err == nil}, store.err
}

func (store *recordingUploadAccessStore) Revoke(_ context.Context, request authstepup.V2029UploadSupportRevokeRequest) (authstepup.V2029UploadSupportCaseBinding, authstepup.AuthorizationDecision, error) {
	store.revokeCalls++
	store.lastRevoke = request
	return authstepup.V2029UploadSupportCaseBinding{}, authstepup.AuthorizationDecision{Allowed: store.err == nil}, store.err
}

func fixedUploadAccessStoreFactory(store uploadAccessStore) uploadAccessStoreFactory {
	return func(context.Context, environmentLookup) (uploadAccessStore, func(), error) {
		return store, func() {}, nil
	}
}
