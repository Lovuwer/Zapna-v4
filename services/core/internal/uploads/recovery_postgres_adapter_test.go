package uploads

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestRecoveryCheckpointRoundTripIsCanonicalAndBounded(t *testing.T) {
	report := recoveryApplyReport(strings.Repeat("b", 64))
	authorization := recoveryApplyAuthorization{
		Scope: Scope{
			TenantID: "11111111-1111-4111-8111-111111111111",
			StoreID:  "22222222-2222-4222-8222-222222222222",
			OutletID: "33333333-3333-4333-8333-333333333333",
		},
		Action:             recoveryApplyAction,
		ActorID:            "44444444-4444-4444-8444-444444444444",
		RequestID:          "55555555-5555-4555-8555-555555555555",
		ApprovalID:         "66666666-6666-4666-8666-666666666666",
		IdempotencyKey:     "recovery-test-key",
		DryRunReportSHA256: strings.Repeat("c", 64),
		InputBindingSHA256: strings.Repeat("b", 64),
		CompletedLogicalIDs: map[string]struct{}{
			strings.Repeat("2", 64): {},
			strings.Repeat("1", 64): {},
		},
	}

	encoded, err := marshalRecoveryCheckpoint(authorization, &report)
	if err != nil {
		t.Fatalf("marshal checkpoint: %v", err)
	}
	checkpoint, err := parseRecoveryCheckpoint(encoded)
	if err != nil {
		t.Fatalf("parse checkpoint: %v", err)
	}
	if checkpoint.DryRunReportSHA256 != authorization.DryRunReportSHA256 ||
		checkpoint.AuthorizationBindingSHA256 != recoveryAuthorizationBindingSHA256(authorization) ||
		checkpoint.InputBindingSHA256 != authorization.InputBindingSHA256 ||
		len(checkpoint.CompletedLogicalIDs) != 2 ||
		checkpoint.CompletedLogicalIDs[0] != strings.Repeat("1", 64) ||
		checkpoint.CompletedLogicalIDs[1] != strings.Repeat("2", 64) ||
		checkpoint.Report == nil || *checkpoint.Report != report {
		t.Fatalf("checkpoint = %#v", checkpoint)
	}
	otherActor := authorization
	otherActor.ActorID = "77777777-7777-4777-8777-777777777777"
	if recoveryAuthorizationRequestHash(otherActor) == recoveryAuthorizationRequestHash(authorization) {
		t.Fatal("recovery idempotency request hash did not bind the approved actor")
	}
	otherRequest := authorization
	otherRequest.RequestID = "77777777-7777-4777-8777-777777777778"
	if recoveryAuthorizationRequestHash(otherRequest) == recoveryAuthorizationRequestHash(authorization) {
		t.Fatal("recovery idempotency request hash did not bind the attended request")
	}
	otherStore := authorization
	otherStore.Scope.StoreID = "88888888-8888-4888-8888-888888888888"
	if recoveryAuthorizationRequestHash(otherStore) == recoveryAuthorizationRequestHash(authorization) {
		t.Fatal("recovery idempotency request hash did not bind the exact store")
	}
	otherOutlet := authorization
	otherOutlet.Scope.OutletID = "99999999-9999-4999-8999-999999999999"
	if recoveryAuthorizationRequestHash(otherOutlet) == recoveryAuthorizationRequestHash(authorization) {
		t.Fatal("recovery idempotency request hash did not bind the exact outlet")
	}

	for _, invalid := range [][]byte{
		nil,
		append(encoded, '\n', '{', '}'),
		[]byte(`{"schema":"wrong"}`),
		[]byte(`{"schema":"v2-029.upload-recovery-checkpoint.v1","dry_run_report_sha256":"` +
			strings.Repeat("c", 64) + `","input_binding_sha256":"` + strings.Repeat("b", 64) +
			`","completed_logical_ids":["` + strings.Repeat("1", 64) + `","` + strings.Repeat("1", 64) + `"]}`),
	} {
		if _, err := parseRecoveryCheckpoint(invalid); err == nil {
			t.Fatalf("invalid checkpoint accepted: %q", invalid)
		}
	}
}

func TestRecoveryPendingResealRequiresNewTargetAuthority(t *testing.T) {
	scope := Scope{
		TenantID: "11111111-1111-4111-8111-111111111111",
		StoreID:  "22222222-2222-4222-8222-222222222222",
		OutletID: "33333333-3333-4333-8333-333333333333",
	}
	authorization := recoveryApplyAuthorization{
		Scope:               scope,
		Action:              recoveryApplyAction,
		ActorID:             "44444444-4444-4444-8444-444444444444",
		RequestID:           "55555555-5555-4555-8555-555555555555",
		ApprovalID:          "66666666-6666-4666-8666-666666666666",
		IdempotencyKey:      "recovery-test-key",
		DryRunReportSHA256:  strings.Repeat("c", 64),
		InputBindingSHA256:  strings.Repeat("b", 64),
		CompletedLogicalIDs: map[string]struct{}{},
	}
	row := recoveryRestoreRow{
		Identity: recoveryObjectIdentity{
			Scope:    scope,
			UploadID: "77777777-7777-4777-8777-777777777777",
			Kind:     KindStockSheet,
		},
		Phase:                       storageReferencePending,
		OldStorageReferenceEnvelope: []byte(strings.Repeat("o", 80)),
	}
	logicalID, err := recoveryLogicalID(row.Identity)
	if err != nil {
		t.Fatalf("logical ID: %v", err)
	}
	transaction := postgresUploadTransaction{recoveryScope: scope}
	err = transaction.ResealRecoveryObject(context.Background(), authorization, row, logicalID, nil)
	if !errors.Is(err, ErrRecoveryReseal) {
		t.Fatalf("empty pending replacement error = %v, want %v", err, ErrRecoveryReseal)
	}
}

func TestRecoveryAuthorizationEnforcesCanonicalIdempotencyKey(t *testing.T) {
	authorization := recoveryApplyAuthorization{
		Scope: Scope{
			TenantID: "11111111-1111-4111-8111-111111111111",
			StoreID:  "22222222-2222-4222-8222-222222222222",
			OutletID: "33333333-3333-4333-8333-333333333333",
		},
		Action:              recoveryApplyAction,
		ActorID:             "44444444-4444-4444-8444-444444444444",
		RequestID:           "55555555-5555-4555-8555-555555555555",
		ApprovalID:          "66666666-6666-4666-8666-666666666666",
		DryRunReportSHA256:  strings.Repeat("c", 64),
		InputBindingSHA256:  strings.Repeat("b", 64),
		CompletedLogicalIDs: map[string]struct{}{},
	}
	for _, invalid := range []string{"short", "recovery key", "recovery@example"} {
		authorization.IdempotencyKey = invalid
		if err := validateRecoveryAuthorization(authorization, true); !errors.Is(err, ErrRecoveryIdempotency) {
			t.Fatalf("idempotency key %q error = %v, want %v", invalid, err, ErrRecoveryIdempotency)
		}
	}
}
