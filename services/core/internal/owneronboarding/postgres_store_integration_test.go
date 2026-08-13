//go:build integration

package owneronboarding

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

func TestInitialOwnerInvitationMigratesAndRoundTripsThroughForcedRLS(t *testing.T) {
	if os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL") == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	pool, cleanup, err := integrationdb.OpenMigratedHead(
		ctx,
		migrationDirectory,
		"owner-bootstrap",
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cleanup(context.Background()) })

	store := NewPostgresStore(pool)
	service, err := NewService(store, bytes.Repeat([]byte{0x41}, sha256.Size))
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.Provision(ctx, ProvisionRequest{
		SupermarketRef:   "pilot-supermarket",
		StoreName:        "Pilot Supermarket",
		OwnerPhoneE164:   "+919876543210",
		CreatedByActorID: ProvisionerActorID,
		RequestID:        "owner-bootstrap-integration-provision",
		ExpiresAt:        time.Now().UTC().Add(24 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	status, err := service.Status(
		ctx,
		result.InvitationID,
		ProvisionerActorID,
		"owner-bootstrap-integration-status",
	)
	if err != nil {
		t.Fatal(err)
	}
	if status.InvitationID != result.InvitationID ||
		status.PhoneBindingRef != result.PhoneBindingRef ||
		status.State != InviteStatePending ||
		status.Version != 1 ||
		!status.ExpiresAt.Equal(result.ExpiresAt) {
		t.Fatalf("durable invitation status = %#v, provision result = %#v", status, result)
	}

	var unscopedCount int
	if err := pool.QueryRow(ctx, `
		SELECT count(*)
		FROM public.initial_owner_invitation
	`).Scan(&unscopedCount); err != nil {
		t.Fatal(err)
	}
	if unscopedCount != 0 {
		t.Fatalf("unscoped runtime read exposed %d owner invitations", unscopedCount)
	}

	var storeCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.store`).Scan(&storeCount); err != nil {
		t.Fatal(err)
	}
	if storeCount != 0 {
		t.Fatalf("invite provisioning created %d store rows before OTP bootstrap", storeCount)
	}
	otp := newDurableIntegrationOTPStarter(t, pool, bytes.Repeat([]byte{0x41}, sha256.Size), authstepup.OTPSendResponse{
		ProofFlowRef:      "proof-flow-owner-bootstrap-integration",
		DeliveryHint:      "if_allowed",
		ExpiresInSeconds:  300,
		RetryAfterSeconds: 30,
	})
	signupService, err := NewSignupService(
		store,
		bytes.Repeat([]byte{0x41}, sha256.Size),
		otp,
	)
	if err != nil {
		t.Fatal(err)
	}
	signup, err := signupService.StartSignup(ctx, StartSignupRequest{
		InviteSecret:          result.InviteSecret,
		OwnerPhoneE164:        "+919876543210",
		ClientSurface:         "owner_portal",
		RequestID:             "owner-bootstrap-integration-otp-start",
		RemoteAddr:            "127.0.0.1:4321",
		UserAgent:             "owner-portal-integration",
		ClientFingerprintHash: "owner-bootstrap-integration-device",
		IdempotencyKey:        "owner-bootstrap-integration-start-v1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if signup.State != SignupStateOTPSent ||
		signup.OTPChallengeID != otp.response.ProofFlowRef ||
		signup.SignupAttemptID == "" {
		t.Fatalf("durable signup start = %#v", signup)
	}
	replayed, err := signupService.StartSignup(ctx, StartSignupRequest{
		InviteSecret:          result.InviteSecret,
		OwnerPhoneE164:        "+919876543210",
		ClientSurface:         "owner_portal",
		RequestID:             "owner-bootstrap-integration-otp-start-replay",
		RemoteAddr:            "127.0.0.1:4321",
		UserAgent:             "owner-portal-integration",
		ClientFingerprintHash: "owner-bootstrap-integration-device",
		IdempotencyKey:        "owner-bootstrap-integration-start-v1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if replayed.SignupAttemptID != signup.SignupAttemptID ||
		replayed.OTPChallengeID != signup.OTPChallengeID {
		t.Fatalf("signup replay = %#v, want identifiers from %#v", replayed, signup)
	}
	t.Logf(
		"journey_evidence invite_id=%s phone_binding_ref=%s signup_attempt_id=%s otp_challenge_id=%s state=%s",
		result.InvitationID,
		result.PhoneBindingRef,
		signup.SignupAttemptID,
		signup.OTPChallengeID,
		signup.State,
	)

	var unscopedSignupCount int
	if err := pool.QueryRow(ctx, `
		SELECT count(*)
		FROM public.initial_owner_signup_attempt
	`).Scan(&unscopedSignupCount); err != nil {
		t.Fatal(err)
	}
	if unscopedSignupCount != 0 {
		t.Fatalf("unscoped runtime read exposed %d signup attempts", unscopedSignupCount)
	}
	var persistedSignupJSON string
	if err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    SignupStartAction,
		RequestID: "owner-bootstrap-integration-attempt-read",
		ActorID:   OnboardingActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT json_build_object(
				'attempt', row_to_json(attempt),
				'otp_start', row_to_json(otp_start)
			)::text
			FROM public.initial_owner_signup_attempt AS attempt
			LEFT JOIN public.initial_owner_signup_otp_start AS otp_start
			  ON otp_start.signup_attempt_id = attempt.signup_attempt_id
			WHERE attempt.signup_attempt_id = $1::uuid
		`, signup.SignupAttemptID).Scan(&persistedSignupJSON)
	}); err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{
		result.InviteSecret,
		"+919876543210",
		otp.response.ProofFlowRef,
	} {
		if strings.Contains(persistedSignupJSON, forbidden) {
			t.Fatalf("signup persistence exposed raw sensitive value %q", forbidden)
		}
	}

	mutationErr := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    SignupStartAction,
		RequestID: "owner-bootstrap-integration-forged-attempt-update",
		ActorID:   OnboardingActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		forgedPhone := sha256.Sum256([]byte("forged-owner-phone"))
		_, err := tx.Exec(ctx, `
			UPDATE public.initial_owner_signup_attempt
			SET owner_phone_hmac = $2
			WHERE signup_attempt_id = $1::uuid
		`, signup.SignupAttemptID, forgedPhone[:])
		return err
	})
	if mutationErr == nil {
		t.Fatal("runtime could forge the signup phone binding")
	}
	callsBeforeMismatch := len(otp.requests)
	if _, err := signupService.StartSignup(ctx, StartSignupRequest{
		InviteSecret:   result.InviteSecret,
		OwnerPhoneE164: "+919876543211",
		ClientSurface:  "owner_portal",
		RequestID:      "owner-bootstrap-integration-phone-mismatch",
		IdempotencyKey: "owner-bootstrap-integration-phone-mismatch",
	}); !errors.Is(err, ErrInviteUnavailable) {
		t.Fatalf("phone-mismatched invite start = %v", err)
	}
	if len(otp.requests) != callsBeforeMismatch {
		t.Fatal("phone-mismatched invitation reached OTP dispatch")
	}
	if _, err := service.Provision(ctx, ProvisionRequest{
		SupermarketRef:   "second-supermarket",
		StoreName:        "Second Supermarket",
		OwnerPhoneE164:   "+919876543211",
		CreatedByActorID: ProvisionerActorID,
		RequestID:        "owner-bootstrap-second-provision",
		ExpiresIn:        24 * time.Hour,
	}); !errors.Is(err, ErrInviteAlreadyExists) {
		t.Fatalf("second pilot bootstrap authority = %v, want singleton rejection", err)
	}
	updateErr := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "owner.invite.consume",
		RequestID: "owner-bootstrap-forbidden-update",
		ActorID:   "service:owner-onboarding",
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE public.initial_owner_invitation
			SET state = 'consumed',
				version = version + 1,
				consumed_at = now()
			WHERE invitation_id = $1::uuid
		`, result.InvitationID)
		return err
	})
	if updateErr == nil {
		t.Fatal("runtime received table-wide invitation update authority")
	}
	t.Logf(
		"safe_invite_receipt invitation_id=%s phone_binding_ref=%s state=%s signup_attempt_id=%s otp_challenge_id=%s signup_state=%s",
		status.InvitationID,
		status.PhoneBindingRef,
		status.State,
		signup.SignupAttemptID,
		signup.OTPChallengeID,
		signup.State,
	)
}

func TestInitialOwnerInvitationUpgradeFromApplied013RepairsAuthority(t *testing.T) {
	if os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL") == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	fixture, cleanup, err := integrationdb.OpenMigratedStagedAtVersion(
		ctx,
		migrationDirectory,
		"owner-bootstrap-upgrade",
		202608100013,
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cleanup(context.Background()) })

	store := NewPostgresStore(fixture.Runtime)
	service, err := NewService(store, bytes.Repeat([]byte{0x42}, sha256.Size))
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.Provision(ctx, ProvisionRequest{
		SupermarketRef:   "approved-pilot",
		StoreName:        "Approved Pilot",
		OwnerPhoneE164:   "+919876543210",
		CreatedByActorID: ProvisionerActorID,
		RequestID:        "owner-bootstrap-upgrade-provision",
		ExpiresIn:        24 * time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := fixture.ApplyRepositoryHead(ctx); err != nil {
		t.Fatal(err)
	}
	otp := newDurableIntegrationOTPStarter(t, fixture.Runtime, bytes.Repeat([]byte{0x42}, sha256.Size), authstepup.OTPSendResponse{
		ProofFlowRef:      "proof-flow-owner-bootstrap-upgrade",
		DeliveryHint:      "if_allowed",
		ExpiresInSeconds:  300,
		RetryAfterSeconds: 30,
	})
	signupService, err := NewSignupService(
		store,
		bytes.Repeat([]byte{0x42}, sha256.Size),
		otp,
	)
	if err != nil {
		t.Fatal(err)
	}
	signup, err := signupService.StartSignup(ctx, StartSignupRequest{
		InviteSecret:   result.InviteSecret,
		OwnerPhoneE164: "+919876543210",
		ClientSurface:  "owner_portal",
		RequestID:      "owner-bootstrap-upgrade-otp-start",
		IdempotencyKey: "owner-bootstrap-upgrade-start-v1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if signup.State != SignupStateOTPSent ||
		signup.OTPChallengeID != otp.response.ProofFlowRef {
		t.Fatalf("post-upgrade signup start = %#v", signup)
	}

	var slot string
	if err := db.WithPlatformGlobal(ctx, fixture.Runtime, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    ProvisionAction,
		RequestID: "owner-bootstrap-upgrade-slot-read",
		ActorID:   ProvisionerActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT bootstrap_slot
			FROM public.initial_owner_invitation
			WHERE invitation_id = $1::uuid
		`, result.InvitationID).Scan(&slot)
	}); err != nil {
		t.Fatal(err)
	}
	if slot != "pilot-initial-owner" {
		t.Fatalf("backfilled bootstrap slot = %q", slot)
	}

	updateErr := db.WithPlatformGlobal(ctx, fixture.Runtime, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "owner.invite.consume",
		RequestID: "owner-bootstrap-upgrade-forbidden-update",
		ActorID:   "service:owner-onboarding",
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE public.initial_owner_invitation
			SET state = 'consumed',
				version = version + 1,
				consumed_at = now()
			WHERE invitation_id = $1::uuid
		`, result.InvitationID)
		return err
	})
	if updateErr == nil {
		t.Fatal("forward migration retained table-wide invitation update authority")
	}

	if _, err := service.Provision(ctx, ProvisionRequest{
		SupermarketRef:   "second-approved-pilot",
		StoreName:        "Second Approved Pilot",
		OwnerPhoneE164:   "+919876543211",
		CreatedByActorID: ProvisionerActorID,
		RequestID:        "owner-bootstrap-upgrade-second-provision",
		ExpiresIn:        24 * time.Hour,
	}); !errors.Is(err, ErrInviteAlreadyExists) {
		t.Fatalf("post-upgrade second bootstrap authority = %v, want singleton rejection", err)
	}
}

type customerDeviceEnrollmentEvidenceResolver struct {
	resolved authstepup.ResolvedSessionEvidence
}

func (r customerDeviceEnrollmentEvidenceResolver) ResolveSessionEvidence(context.Context, authstepup.SessionEvidenceRequest) (authstepup.ResolvedSessionEvidence, error) {
	return r.resolved, nil
}

func TestOwnerSignupCompleteIntegration(t *testing.T) {
	if os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL") == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	fixture, cleanup, err := integrationdb.OpenMigratedStagedAtVersion(
		ctx,
		migrationDirectory,
		"owner-signup-complete",
		202608100016,
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cleanup(context.Background()) })
	pool := fixture.Runtime

	hmacKey := bytes.Repeat([]byte{0x43}, sha256.Size)
	store := NewPostgresStore(pool)
	provisioner, err := NewService(store, hmacKey)
	if err != nil {
		t.Fatal(err)
	}
	invite, err := provisioner.Provision(ctx, ProvisionRequest{
		SupermarketRef:   "verified-owner-pilot",
		StoreName:        "Verified Owner Pilot",
		OwnerPhoneE164:   "+919876543210",
		CreatedByActorID: ProvisionerActorID,
		RequestID:        "10000000-0000-4000-8000-000000000031",
		ExpiresIn:        24 * time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf(
		"journey_stage=invite-provisioned invite_id=%s phone_binding_ref=%s state=%s",
		invite.InvitationID,
		invite.PhoneBindingRef,
		invite.State,
	)
	starter := newDurableIntegrationOTPStarter(t, pool, hmacKey, authstepup.OTPSendResponse{
		ProofFlowRef:      "proof-flow-owner-signup-complete",
		DeliveryHint:      "if_allowed",
		ExpiresInSeconds:  300,
		RetryAfterSeconds: 30,
	})
	verifier := &recordingOTPVerifier{}
	identity := &recordingIdentityProvisioner{result: InitialOwnerIdentity{
		KratosIdentityID: "10000000-0000-4000-8000-000000000099",
	}}
	completionStore := &legacyOwnerSignupCompletionStore{
		PostgresStore: store,
		t:             t,
	}
	service, err := NewSignupCompletionService(completionStore, hmacKey, starter, verifier, identity)
	if err != nil {
		t.Fatal(err)
	}
	start, err := service.StartSignup(ctx, StartSignupRequest{
		InviteSecret:   invite.InviteSecret,
		OwnerPhoneE164: "+919876543210",
		ClientSurface:  "owner_portal",
		RequestID:      "10000000-0000-4000-8000-000000000032",
		IdempotencyKey: "owner-signup-complete-start-v1",
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf(
		"journey_stage=otp-started invite_id=%s phone_binding_ref=%s signup_attempt_id=%s otp_challenge_id=%s state=%s",
		invite.InvitationID,
		invite.PhoneBindingRef,
		start.SignupAttemptID,
		start.OTPChallengeID,
		start.State,
	)
	verifyRequest := VerifySignupOTPRequest{
		InviteSecret:    invite.InviteSecret,
		OwnerPhoneE164:  "+919876543210",
		SignupAttemptID: start.SignupAttemptID,
		OTPChallengeID:  start.OTPChallengeID,
		OTPCode:         "123456",
		ClientSurface:   "owner_portal",
		RequestID:       "10000000-0000-4000-8000-000000000033",
		IdempotencyKey:  "owner-signup-complete-verify-v1",
	}
	verified, err := service.VerifySignupOTP(ctx, verifyRequest)
	if err != nil {
		t.Fatal(err)
	}
	if verified.State != SignupStateOTPVerified ||
		verified.SignupAttemptID != start.SignupAttemptID ||
		verified.OTPChallengeID != start.OTPChallengeID {
		t.Fatalf("verified result = %#v", verified)
	}
	t.Logf(
		"journey_stage=otp-verified phone_binding_ref=%s signup_attempt_id=%s otp_challenge_id=%s state=%s",
		invite.PhoneBindingRef,
		verified.SignupAttemptID,
		verified.OTPChallengeID,
		verified.State,
	)
	replayed, err := service.VerifySignupOTP(ctx, verifyRequest)
	if err != nil {
		t.Fatal(err)
	}
	if replayed != verified || len(verifier.codes) != 1 {
		t.Fatalf("verified replay=%#v provider_calls=%d", replayed, len(verifier.codes))
	}
	tamperedReplay := verifyRequest
	tamperedReplay.InviteSecret = base64.RawURLEncoding.EncodeToString(
		bytes.Repeat([]byte{0x53}, sha256.Size),
	)
	if _, err := service.VerifySignupOTP(ctx, tamperedReplay); !errors.Is(err, ErrInviteUnavailable) {
		t.Fatalf("tampered verified replay error = %v", err)
	}
	if len(verifier.codes) != 1 {
		t.Fatal("tampered verified replay reached the OTP provider")
	}
	completed, err := service.CompleteSignup(ctx, CompleteSignupRequest{
		VerifySignupOTPRequest: verifyRequest,
	})
	if err != nil {
		t.Fatal(err)
	}
	if completed.State != SignupStateBootstrapped ||
		completed.SignupAttemptID != start.SignupAttemptID ||
		completed.OwnerActorID == "" ||
		completed.TenantID == "" ||
		completed.StoreID == "" {
		t.Fatalf("completed result = %#v", completed)
	}
	t.Logf(
		"component_stage=bootstrap-store-committed invite_id=%s phone_binding_ref=%s signup_attempt_id=%s owner_actor_id=%s tenant_id=%s store_id=%s idempotency_scope=%s state=%s",
		invite.InvitationID,
		invite.PhoneBindingRef,
		completed.SignupAttemptID,
		completed.OwnerActorID,
		completed.TenantID,
		completed.StoreID,
		"owner.signup.complete.v1",
		completed.State,
	)
	completedReplay, err := service.CompleteSignup(ctx, CompleteSignupRequest{
		VerifySignupOTPRequest: verifyRequest,
	})
	if err != nil || completedReplay != completed ||
		len(identity.requests) != 2 ||
		len(identity.activationRequests) != 2 {
		t.Fatalf(
			"complete replay=%#v identity_calls=%d activation_calls=%d err=%v",
			completedReplay,
			len(identity.requests),
			len(identity.activationRequests),
			err,
		)
	}
	var preUpgradeLeafCount int
	if err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  completed.TenantID,
		RequestID: "10000000-0000-4000-8000-000000000038",
		ActorID:   completed.OwnerActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT count(*)
			FROM public.auth_actor_capability
			WHERE tenant_id = $1::uuid
			  AND actor_id = $2::uuid
			  AND capability <> 'operator.owner'
			  AND status = 'active'
		`, completed.TenantID, completed.OwnerActorID).Scan(&preUpgradeLeafCount)
	}); err != nil {
		t.Fatal(err)
	}
	if preUpgradeLeafCount != 0 {
		t.Fatalf("pre-upgrade leaf capability count = %d, want 0", preUpgradeLeafCount)
	}
	if err := fixture.ApplyRepositoryHead(ctx); err != nil {
		t.Fatal(err)
	}
	var transientWindowBackfillExists bool
	if err := pool.QueryRow(ctx, `
		SELECT to_regprocedure(
			'public.backfill_phase1_owner_fulfilment_window_capabilities()'
		) IS NOT NULL
	`).Scan(&transientWindowBackfillExists); err != nil {
		t.Fatal(err)
	}
	if transientWindowBackfillExists {
		t.Fatal("temporary fulfilment-window owner backfill remains callable")
	}
	var runtimeCanBackfill, migratorCanBackfill bool
	if err := pool.QueryRow(ctx, `
		SELECT
			has_function_privilege(
				'zapna_core_runtime',
				'public.backfill_initial_owner_outlets_v2_074()',
				'EXECUTE'
			),
			has_function_privilege(
				'zapna_core_migrator',
				'public.backfill_initial_owner_outlets_v2_074()',
				'EXECUTE'
			)
	`).Scan(&runtimeCanBackfill, &migratorCanBackfill); err != nil {
		t.Fatal(err)
	}
	if runtimeCanBackfill || migratorCanBackfill {
		t.Fatalf(
			"outlet backfill execute grants runtime=%t migrator=%t, want both false",
			runtimeCanBackfill,
			migratorCanBackfill,
		)
	}
	upgradedBootstrap, err := store.CommitInitialOwnerBootstrap(
		ctx,
		completionStore.lastCommitRequest,
	)
	if err != nil {
		t.Fatal(err)
	}
	if upgradedBootstrap.OwnerActorID != completed.OwnerActorID ||
		upgradedBootstrap.TenantID != completed.TenantID ||
		upgradedBootstrap.StoreID != completed.StoreID ||
		upgradedBootstrap.State != SignupStateBootstrapped {
		t.Fatalf("upgraded bootstrap replay = %#v, completed = %#v", upgradedBootstrap, completed)
	}
	var (
		outletID     string
		outletName   string
		outletStatus string
		outletCount  int
	)
	if err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  completed.TenantID,
		RequestID: "10000000-0000-4000-8000-000000000041",
		ActorID:   completed.OwnerActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT
				min(outlet_id::text),
				min(name),
				min(status),
				count(*)
			FROM public.outlet
			WHERE tenant_id = $1::uuid
			  AND store_id = $2::uuid
		`, completed.TenantID, completed.StoreID).Scan(
			&outletID,
			&outletName,
			&outletStatus,
			&outletCount,
		)
	}); err != nil {
		t.Fatal(err)
	}
	if uuid.Validate(outletID) != nil ||
		outletName != "Verified Owner Pilot" ||
		outletStatus != "setup" ||
		outletCount != 1 {
		t.Fatalf(
			"owner outlet shell id=%q name=%q status=%q count=%d",
			outletID,
			outletName,
			outletStatus,
			outletCount,
		)
	}
	t.Logf(
		"journey_stage=bootstrap-committed invite_id=%s phone_binding_ref=%s signup_attempt_id=%s owner_actor_id=%s tenant_id=%s store_id=%s outlet_id=%s idempotency_scope=%s state=%s",
		invite.InvitationID,
		invite.PhoneBindingRef,
		completed.SignupAttemptID,
		completed.OwnerActorID,
		completed.TenantID,
		completed.StoreID,
		outletID,
		"owner.signup.complete.v1",
		completed.State,
	)

	customerNow := time.Now().UTC().Truncate(time.Second)
	customerHasher, err := authstepup.NewReferenceHasher(
		[]byte("customer-bootstrap-test-hmac-key!"),
	)
	if err != nil {
		t.Fatal(err)
	}
	customerStore := authstepup.NewPostgresAdapterContextStore(pool)
	customerEnrollment := &authstepup.DeviceBindingEnrollmentService{
		EvidenceResolver: customerDeviceEnrollmentEvidenceResolver{
			resolved: authstepup.ResolvedSessionEvidence{
				Evidence: authstepup.KratosEvidence{
					KratosIdentityID:   "kratos-customer-integration-identity",
					RawKratosSessionID: "kratos-customer-integration-session",
					AssuranceLevel:     authstepup.AssuranceLevel1,
					AuthTime:           customerNow.Add(-time.Minute),
					AuthenticatedAt:    customerNow.Add(-time.Minute),
					ExpiresAt:          customerNow.Add(time.Hour),
					ActiveMethods:      []authstepup.ProofMethod{authstepup.ProofMethodOTP},
					IdentityState:      authstepup.IdentityStateActive,
					SessionState:       authstepup.SessionStateActive,
				},
			},
		},
		Store:               customerStore,
		ReferenceHasher:     customerHasher,
		SecurityEventWriter: audit.NewPostgresWriter(pool),
		IdempotencyStore:    idempotency.NewPostgresStore(pool),
		CustomerTenantID:    completed.TenantID,
		Now:                 func() time.Time { return customerNow },
		NewEventID: func() string {
			return "10000000-0000-4000-8000-000000000042"
		},
	}
	customerSecret := base64.RawURLEncoding.EncodeToString(
		bytes.Repeat([]byte{0x62}, sha256.Size),
	)
	customerRequest := authstepup.DeviceBindingEnrollmentRequest{
		ClientSurface:       authstepup.CustomerAppClientSurface,
		DeviceBindingID:     "10000000-0000-4000-8000-000000000043",
		DeviceBindingSecret: customerSecret,
		AppVersion:          "customer-app-integration",
		RuntimeVersion:      "expo-android",
		RawSessionEvidence:  "opaque-native-session",
		RequestID:           "10000000-0000-4000-8000-000000000044",
		Method:              "POST",
		Path:                "/v1/auth/session/device-bind",
		IdempotencyKey:      "customer-device-bootstrap-integration-1",
	}
	customerRequest.Body, err = json.Marshal(customerRequest)
	if err != nil {
		t.Fatal(err)
	}
	customerResponse, err := customerEnrollment.EnrollDevice(ctx, customerRequest)
	if err != nil {
		t.Fatal(err)
	}
	if customerResponse.ClientSurface != authstepup.CustomerAppClientSurface ||
		customerResponse.DeviceBindingID != customerRequest.DeviceBindingID {
		t.Fatalf("customer enrollment response = %#v", customerResponse)
	}
	customerIdentityDigest, err := customerHasher.KratosIdentityDigest(
		"kratos-customer-integration-identity",
	)
	if err != nil {
		t.Fatal(err)
	}
	customerActor, customerActorDecision, err := customerStore.LookupActiveActorByKratosIdentityHash(
		ctx,
		customerIdentityDigest,
	)
	if err != nil {
		t.Fatal(err)
	}
	if !customerActorDecision.Allowed ||
		customerActor.ActorType != authstepup.ActorTypeCustomer {
		t.Fatalf(
			"customer actor/decision = %#v/%#v",
			customerActor,
			customerActorDecision,
		)
	}
	customerCapabilities, err := customerStore.CurrentCapabilitySnapshot(
		ctx,
		customerActor,
		completed.TenantID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if !customerCapabilities.RequireExactCapability("auth.session.context").Allowed {
		t.Fatalf("customer capability snapshot = %#v", customerCapabilities)
	}
	customerSecretDigest, err := customerHasher.DeviceBindingSecretDigest(
		customerRequest.DeviceBindingID,
		customerSecret,
	)
	if err != nil {
		t.Fatal(err)
	}
	customerDevice, customerDeviceDecision, err := customerStore.LookupActiveDevice(
		ctx,
		customerActor,
		completed.TenantID,
		authstepup.DeviceBindingProof{
			DeviceBindingID: customerRequest.DeviceBindingID,
			SecretHash:      customerSecretDigest,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !customerDeviceDecision.Allowed ||
		customerDevice.DeviceBindingID != customerRequest.DeviceBindingID {
		t.Fatalf(
			"customer device/decision = %#v/%#v",
			customerDevice,
			customerDeviceDecision,
		)
	}
	customerReplay, err := customerEnrollment.EnrollDevice(ctx, customerRequest)
	if err != nil || !customerReplay.Replayed {
		t.Fatalf("customer enrollment replay = %#v, err=%v", customerReplay, err)
	}
	t.Logf(
		"component_stage=customer-session-bound tenant_id=%s actor_id=%s device_binding_id=%s client_surface=%s",
		completed.TenantID,
		customerActor.ActorID,
		customerDevice.DeviceBindingID,
		customerResponse.ClientSurface,
	)

	if _, err := pool.Exec(ctx, `
		SELECT *
		FROM public.owner_signup_reserve($1::uuid, $2::text)
	`, start.SignupAttemptID, "unscoped-owner-signup-reservation"); err == nil {
		t.Fatal("unscoped runtime reserved owner bootstrap identifiers")
	}
	if _, err := pool.Exec(ctx, `
		SELECT public.grant_initial_owner_operator_capabilities(
			$1::uuid,
			$2::uuid
		)
	`, completed.OwnerActorID, completed.TenantID); err == nil {
		t.Fatal("unscoped runtime granted initial owner capabilities")
	}

	var deviceBindSecurityDefiner bool
	if err := pool.QueryRow(ctx, `
		SELECT routine.prosecdef
		FROM pg_catalog.pg_proc AS routine
		WHERE routine.oid =
			'public.owner_operator_device_bind(uuid,uuid,uuid,bytea,text,text)'::regprocedure
	`).Scan(&deviceBindSecurityDefiner); err != nil {
		t.Fatal(err)
	}
	if deviceBindSecurityDefiner {
		t.Fatal("device binding function retained migration-owner execution rights")
	}

	var unscopedClaims int
	if err := pool.QueryRow(ctx, `
		SELECT count(*)
		FROM public.initial_owner_signup_otp_verification_claim
	`).Scan(&unscopedClaims); err != nil {
		t.Fatal(err)
	}
	if unscopedClaims != 0 {
		t.Fatalf("unscoped runtime read exposed %d verification claims", unscopedClaims)
	}
	var (
		claimCount       int
		verifiedCount    int
		reservationCount int
		bootstrapCount   int
		safeRows         string
	)
	if err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    SignupCompleteAction,
		RequestID: "10000000-0000-4000-8000-000000000034",
		ActorID:   OnboardingActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM public.initial_owner_signup_otp_verification_claim
			WHERE signup_attempt_id = $1::uuid
		`, start.SignupAttemptID).Scan(&claimCount); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM public.initial_owner_signup_otp_verified
			WHERE signup_attempt_id = $1::uuid
		`, start.SignupAttemptID).Scan(&verifiedCount); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM public.initial_owner_bootstrap_reservation
			WHERE signup_attempt_id = $1::uuid
		`, start.SignupAttemptID).Scan(&reservationCount); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM public.initial_owner_bootstrap
			WHERE signup_attempt_id = $1::uuid
		`, start.SignupAttemptID).Scan(&bootstrapCount); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			SELECT json_build_object(
				'claims', (
					SELECT json_agg(row_to_json(claim))
					FROM public.initial_owner_signup_otp_verification_claim AS claim
					WHERE claim.signup_attempt_id = $1::uuid
				),
				'verified', (
					SELECT json_agg(row_to_json(receipt))
					FROM public.initial_owner_signup_otp_verified AS receipt
					WHERE receipt.signup_attempt_id = $1::uuid
				),
				'bootstrap', (
					SELECT json_agg(row_to_json(bootstrap))
					FROM public.initial_owner_bootstrap AS bootstrap
					WHERE bootstrap.signup_attempt_id = $1::uuid
				)
			)::text
		`, start.SignupAttemptID).Scan(&safeRows)
	}); err != nil {
		t.Fatal(err)
	}
	if claimCount != 1 || verifiedCount != 1 || reservationCount != 1 || bootstrapCount != 1 {
		t.Fatalf(
			"claim_count=%d verified_count=%d reservation_count=%d bootstrap_count=%d",
			claimCount,
			verifiedCount,
			reservationCount,
			bootstrapCount,
		)
	}
	var tenantFacts int
	if err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  completed.TenantID,
		RequestID: "10000000-0000-4000-8000-000000000035",
		ActorID:   completed.OwnerActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT
				(SELECT count(*) FROM public.store
				 WHERE tenant_id = $1::uuid AND store_id = $2::uuid)
			  + (SELECT count(*) FROM public.auth_actor_capability
				 WHERE tenant_id = $1::uuid
				   AND actor_id = $3::uuid
				   AND capability = 'operator.owner'
				   AND status = 'active')
		`, completed.TenantID, completed.StoreID, completed.OwnerActorID).Scan(&tenantFacts)
	}); err != nil {
		t.Fatal(err)
	}
	if tenantFacts != 2 {
		t.Fatalf("tenant bootstrap facts = %d, want 2", tenantFacts)
	}
	var ownerLeafCount int
	if err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  completed.TenantID,
		RequestID: "10000000-0000-4000-8000-000000000036",
		ActorID:   completed.OwnerActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT count(*)
			FROM public.auth_actor_capability
			WHERE tenant_id = $1::uuid
			  AND actor_id = $2::uuid
			  AND status = 'active'
			  AND capability = ANY($3::text[])
		`, completed.TenantID, completed.OwnerActorID, []string{
			"import.parser.parse.start",
			"import.parser.parse.read",
			"upload.request",
			"upload.finalize.request",
			"upload.metadata_read",
			"upload.cancel",
			"mapping.run.create",
			"mapping.run.read",
			"mapping.suggestion.review",
			"mapping.profile.create",
			"mapping.profile.activate",
			"mapping.profile.read",
			"mapping.profile.revoke",
			"catalog.import.run.create",
			"catalog.import.run.read",
			"catalog.import.validate",
			"catalog.import.decision.write",
			"catalog.import.approve",
			"catalog.import.apply",
			"catalog.import.repair",
			"commercial.configuration.read",
			"commercial.configuration.activate",
			"fulfilment_windows.owner.configure",
			"fulfilment_windows.operator.read",
		}).Scan(&ownerLeafCount)
	}); err != nil {
		t.Fatal(err)
	}
	if ownerLeafCount != 24 {
		t.Fatalf("owner leaf capability count = %d, want 24", ownerLeafCount)
	}

	referenceHasher, err := authstepup.NewReferenceHasher(hmacKey)
	if err != nil {
		t.Fatal(err)
	}
	deviceID := uuid.NewString()
	deviceSecret := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{0x55}, 32))
	deviceRequest := authstepup.DeviceBindingEnrollmentRequest{
		ClientSurface:       authstepup.OperatorWebClientSurface,
		DeviceBindingID:     deviceID,
		DeviceBindingSecret: deviceSecret,
		AppVersion:          "operator-dashboard-0.0.0",
		RuntimeVersion:      "browser",
		RawSessionEvidence:  "ory_kratos_session=integration",
		RequestID:           "10000000-0000-4000-8000-000000000037",
		Method:              "POST",
		Path:                "/v1/auth/session/device-bind",
		IdempotencyKey:      "owner-device-integration-v1",
	}
	deviceRequest.Body, _ = json.Marshal(deviceRequest)
	resolvedEvidence := authstepup.ResolvedSessionEvidence{
		TenantID:        completed.TenantID,
		DeviceBindingID: deviceID,
		Evidence: authstepup.KratosEvidence{
			KratosIdentityID:   identity.result.KratosIdentityID,
			RawKratosSessionID: "kratos-owner-session-integration",
			AssuranceLevel:     authstepup.AssuranceLevel1,
			AuthTime:           time.Now().UTC().Add(-time.Minute),
			AuthenticatedAt:    time.Now().UTC().Add(-time.Minute),
			ExpiresAt:          time.Now().UTC().Add(time.Hour),
			ActiveMethods:      []authstepup.ProofMethod{authstepup.ProofMethodOTP},
			IdentityState:      authstepup.IdentityStateActive,
			SessionState:       authstepup.SessionStateActive,
		},
	}
	deviceStore := authstepup.NewPostgresAdapterContextStore(pool)
	deviceService := &authstepup.DeviceBindingEnrollmentService{
		EvidenceResolver:    staticOwnerSessionEvidence{resolved: resolvedEvidence},
		Store:               deviceStore,
		ReferenceHasher:     referenceHasher,
		SecurityEventWriter: audit.NewPostgresWriter(pool),
		IdempotencyStore:    idempotency.NewPostgresStore(pool),
	}
	enrolled, err := deviceService.EnrollDevice(ctx, deviceRequest)
	if err != nil {
		t.Fatal(err)
	}
	if enrolled.DeviceBindingID != deviceID || enrolled.Replayed {
		t.Fatalf("device enrollment = %#v", enrolled)
	}
	deviceDigest, err := referenceHasher.DeviceBindingSecretDigest(deviceID, deviceSecret)
	if err != nil {
		t.Fatal(err)
	}
	posture, decision, err := deviceStore.LookupActiveDevice(
		ctx,
		authstepup.ActorBinding{ActorID: completed.OwnerActorID, ActorType: authstepup.ActorTypeTenantMember},
		completed.TenantID,
		authstepup.DeviceBindingProof{DeviceBindingID: deviceID, SecretHash: deviceDigest},
	)
	if err != nil || !decision.Allowed || !posture.Trusted {
		t.Fatalf("enrolled device posture=%#v decision=%#v err=%v", posture, decision, err)
	}
	deviceProof := "v1:" + deviceID + ":" + deviceSecret
	sessionAdapter := &authstepup.AdapterContextService{
		Store:               deviceStore,
		IdempotencyStore:    idempotency.NewPostgresStore(pool),
		SecurityEventWriter: audit.NewPostgresWriter(pool),
		ReferenceHasher:     referenceHasher,
	}
	sessionService := &authstepup.SessionService{
		AdapterContext:   sessionAdapter,
		EvidenceResolver: staticOwnerSessionEvidence{resolved: resolvedEvidence},
	}
	sessionBody, err := json.Marshal(map[string]string{
		"client_surface":       authstepup.OperatorWebClientSurface,
		"device_binding_proof": deviceProof,
	})
	if err != nil {
		t.Fatal(err)
	}
	sessionContext, err := sessionService.SessionContext(ctx, authstepup.SessionContextRequest{
		ClientSurface:      authstepup.OperatorWebClientSurface,
		DeviceBindingProof: deviceProof,
		Method:             "POST",
		Path:               "/v1/auth/session/context",
		Body:               sessionBody,
		RequestID:          "10000000-0000-4000-8000-000000000039",
		IdempotencyKey:     "owner-session-context-integration-v1",
		RawSessionEvidence: deviceRequest.RawSessionEvidence,
	})
	if err != nil {
		t.Fatal(err)
	}
	if sessionContext.ActorID != completed.OwnerActorID ||
		sessionContext.TenantID == nil ||
		*sessionContext.TenantID != completed.TenantID ||
		sessionContext.DeviceBindingID != deviceID ||
		!containsString(sessionContext.Capabilities, "operator.owner") ||
		!containsString(sessionContext.Capabilities, "catalog.import.run.read") ||
		!containsString(sessionContext.Capabilities, "fulfilment_windows.owner.configure") ||
		!containsString(sessionContext.Capabilities, "fulfilment_windows.operator.read") {
		t.Fatalf("owner session context = %#v", sessionContext)
	}
	t.Logf(
		"journey_stage=session-context owner_actor_id=%s tenant_id=%s store_id=%s session_id=%s state=active",
		sessionContext.ActorID,
		*sessionContext.TenantID,
		completed.StoreID,
		sessionContext.SessionID,
	)
	storeShell, err := store.ReadStoreShell(ctx, StoreShellQuery{
		OwnerActorID: sessionContext.ActorID,
		TenantID:     *sessionContext.TenantID,
		RequestID:    "10000000-0000-4000-8000-000000000040",
	})
	if err != nil {
		t.Fatal(err)
	}
	if storeShell.OwnerActorID != completed.OwnerActorID ||
		storeShell.TenantID != completed.TenantID ||
		storeShell.StoreID != completed.StoreID ||
		storeShell.OutletID != outletID ||
		storeShell.Name != "Verified Owner Pilot" ||
		storeShell.Status != "setup" {
		t.Fatalf("owner store shell = %#v", storeShell)
	}
	t.Logf(
		"journey_stage=store-shell-read owner_actor_id=%s tenant_id=%s store_id=%s outlet_id=%s name=%q status=%s",
		storeShell.OwnerActorID,
		storeShell.TenantID,
		storeShell.StoreID,
		storeShell.OutletID,
		storeShell.Name,
		storeShell.Status,
	)
	enrolledReplay, err := deviceService.EnrollDevice(ctx, deviceRequest)
	if err != nil || !enrolledReplay.Replayed || enrolledReplay.DeviceBindingID != deviceID {
		t.Fatalf("device enrollment replay=%#v err=%v", enrolledReplay, err)
	}
	for _, forbidden := range []string{
		invite.InviteSecret,
		"+919876543210",
		start.OTPChallengeID,
		verifyRequest.OTPCode,
	} {
		if strings.Contains(safeRows, forbidden) {
			t.Fatalf("verification persistence exposed a raw sensitive value")
		}
	}
	t.Logf(
		"journey_evidence invite_id=%s phone_binding_ref=%s signup_attempt_id=%s otp_challenge_id=%s owner_actor_id=%s tenant_id=%s store_id=%s outlet_id=%s state=%s",
		invite.InvitationID,
		invite.PhoneBindingRef,
		start.SignupAttemptID,
		start.OTPChallengeID,
		completed.OwnerActorID,
		completed.TenantID,
		completed.StoreID,
		outletID,
		completed.State,
	)
}

type staticOwnerSessionEvidence struct {
	resolved authstepup.ResolvedSessionEvidence
}

type legacyOwnerSignupCompletionStore struct {
	*PostgresStore
	t                 *testing.T
	lastCommitRequest CommitInitialOwnerBootstrapRequest
}

func (s *legacyOwnerSignupCompletionStore) CommitInitialOwnerBootstrap(
	ctx context.Context,
	request CommitInitialOwnerBootstrapRequest,
) (InitialOwnerBootstrap, error) {
	s.lastCommitRequest = request
	var bootstrap InitialOwnerBootstrap
	err := db.WithPlatformGlobal(ctx, s.db, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    SignupCompleteAction,
		RequestID: request.RequestID,
		ActorID:   OnboardingActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT
				signup_attempt_id::text,
				owner_actor_id::text,
				tenant_id::text,
				store_id::text,
				state
			FROM public.owner_signup_commit(
				$1::uuid,
				$2::bytea,
				$3::text
			)
		`,
			request.SignupAttemptID,
			request.KratosIdentityHash[:],
			request.RequestID,
		).Scan(
			&bootstrap.SignupAttemptID,
			&bootstrap.OwnerActorID,
			&bootstrap.TenantID,
			&bootstrap.StoreID,
			&bootstrap.State,
		)
	})
	if err != nil {
		s.t.Logf("owner_signup_stage=legacy_commit error_type=%T error=%v", err, err)
		return InitialOwnerBootstrap{}, err
	}
	return bootstrap, nil
}

func (s staticOwnerSessionEvidence) ResolveSessionEvidence(context.Context, authstepup.SessionEvidenceRequest) (authstepup.ResolvedSessionEvidence, error) {
	return s.resolved, nil
}

type diagnosticOwnerSignupCompletionStore struct {
	*PostgresStore
	t *testing.T
}

func containsString(values []string, expected string) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}
	return false
}

func (s *diagnosticOwnerSignupCompletionStore) ReserveInitialOwnerBootstrap(
	ctx context.Context,
	request ReserveInitialOwnerBootstrapRequest,
) (InitialOwnerBootstrapReservation, error) {
	reservation, err := s.PostgresStore.ReserveInitialOwnerBootstrap(ctx, request)
	if err != nil {
		s.t.Logf("owner_signup_stage=reserve error_type=%T error=%v", err, err)
	}
	return reservation, err
}

func (s *diagnosticOwnerSignupCompletionStore) CommitInitialOwnerBootstrap(
	ctx context.Context,
	request CommitInitialOwnerBootstrapRequest,
) (InitialOwnerBootstrap, error) {
	bootstrap, err := s.PostgresStore.CommitInitialOwnerBootstrap(ctx, request)
	if err != nil {
		s.t.Logf("owner_signup_stage=commit error_type=%T error=%v", err, err)
	}
	return bootstrap, err
}

func TestMSG91WidgetProviderReferenceUpgradeAndRoundTrip(t *testing.T) {
	if os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL") == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	fixture, cleanup, err := integrationdb.OpenMigratedStagedAtVersion(
		ctx,
		migrationDirectory,
		"msg91-widget-provider-reference",
		202608110026,
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cleanup(context.Background()) })
	if err := fixture.ApplyRepositoryHead(ctx); err != nil {
		t.Fatal(err)
	}

	hmacKey := bytes.Repeat([]byte{0x47}, sha256.Size)
	store := authstepup.NewPostgresOTPDecisionStore(
		fixture.Runtime,
		audit.NewPostgresWriter(fixture.Runtime),
	)
	diagnosticStore := &diagnosticInitialOwnerOTPDecisionStore{
		t:     t,
		store: store,
	}
	provider := &recordingMSG91OwnerProvider{
		sendResult: authstepup.MSG91SendResult{
			ProviderRequestID: "msg91-widget-upgrade-reference",
		},
	}
	otp, err := NewInitialOwnerOTP(diagnosticStore, provider, hmacKey)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 12, 13, 0, 0, 0, time.UTC)
	otp.now = func() time.Time { return now }
	response, err := otp.SendOTP(ctx, authstepup.OTPSendRequest{
		PhoneE164:         "+919876543210",
		Purpose:           authstepup.ProofPurposeInitialOwnerSignup,
		TenantHint:        "10000000-0000-4000-8000-000000000047",
		RegisterIfMissing: true,
		ClientSurface:     "owner_portal",
		RequestID:         "10000000-0000-4000-8000-000000000048",
		RemoteAddr:        "127.0.0.1:4321",
		IdempotencyKey:    "msg91-widget-upgrade-send-v1",
	})
	if err != nil {
		t.Fatal(err)
	}
	referenceHasher, err := authstepup.NewReferenceHasher(hmacKey)
	if err != nil {
		t.Fatal(err)
	}
	proofFlowHash, err := referenceHasher.ProofFlowRefDigest(response.ProofFlowRef)
	if err != nil {
		t.Fatal(err)
	}
	record, err := store.LookupOTPSendDecision(ctx, proofFlowHash)
	if err != nil {
		t.Fatal(err)
	}
	if record.Status != authstepup.ProofSendStatusSent ||
		record.ProviderMessageRef != "msg91-widget-upgrade-reference" ||
		len(record.ProviderMessageRefHash) != sha256.Size {
		t.Fatalf(
			"widget decision status=%q provider_ref_present=%t provider_hash_bytes=%d",
			record.Status,
			record.ProviderMessageRef != "",
			len(record.ProviderMessageRefHash),
		)
	}

	concurrentProvider := &recordingMSG91OwnerProvider{
		sendResult: authstepup.MSG91SendResult{
			ProviderRequestID: "msg91-widget-concurrent-reference",
		},
	}
	concurrentOTP, err := NewInitialOwnerOTP(
		diagnosticStore,
		concurrentProvider,
		hmacKey,
	)
	if err != nil {
		t.Fatal(err)
	}
	concurrentOTP.now = func() time.Time { return now }
	concurrentRequest := authstepup.OTPSendRequest{
		PhoneE164:         "+919876543210",
		Purpose:           authstepup.ProofPurposeInitialOwnerSignup,
		TenantHint:        "10000000-0000-4000-8000-000000000049",
		RegisterIfMissing: true,
		ClientSurface:     "owner_portal",
		RequestID:         "10000000-0000-4000-8000-000000000050",
		RemoteAddr:        "127.0.0.1:4321",
		IdempotencyKey:    "msg91-widget-concurrent-send-v1",
	}
	errs := make(chan error, 2)
	var wait sync.WaitGroup
	for range 2 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			_, sendErr := concurrentOTP.SendOTP(ctx, concurrentRequest)
			errs <- sendErr
		}()
	}
	wait.Wait()
	close(errs)
	var (
		successes int
		failures  int
	)
	for sendErr := range errs {
		if sendErr == nil {
			successes++
		} else if errors.Is(sendErr, ErrSignupUnavailable) {
			failures++
		} else {
			t.Fatalf("concurrent send error = %v", sendErr)
		}
	}
	if successes < 1 || successes+failures != 2 ||
		concurrentProvider.sendCount() != 1 {
		t.Fatalf(
			"concurrent successes=%d failures=%d provider_sends=%d",
			successes,
			failures,
			concurrentProvider.sendCount(),
		)
	}
}

func TestInitialOwnerSignupRearmsExpiredAmbiguousDispatchOnce(t *testing.T) {
	if os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL") == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	pool, cleanup, err := integrationdb.OpenMigratedHead(
		ctx,
		migrationDirectory,
		"owner-otp-recovery",
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cleanup(context.Background()) })

	hmacKey := bytes.Repeat([]byte{0x48}, sha256.Size)
	store := NewPostgresStore(pool)
	invitationService, err := NewService(store, hmacKey)
	if err != nil {
		t.Fatal(err)
	}
	invitation, err := invitationService.Provision(ctx, ProvisionRequest{
		SupermarketRef:   "pilot-otp-recovery",
		StoreName:        "Pilot OTP Recovery",
		OwnerPhoneE164:   "+919876543210",
		CreatedByActorID: ProvisionerActorID,
		RequestID:        "pilot-otp-recovery-provision",
		ExpiresAt:        time.Now().UTC().Add(24 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}

	decisionStore := &ambiguousOwnerOTPDecisionStore{
		store: &diagnosticInitialOwnerOTPDecisionStore{
			t:     t,
			store: authstepup.NewPostgresOTPDecisionStore(pool, audit.NewPostgresWriter(pool)),
		},
		failAccept:  true,
		acceptError: errors.New("simulated provider accepted persistence failure"),
	}
	provider := &recordingMSG91OwnerProvider{
		sendResult: authstepup.MSG91SendResult{
			ProviderRequestID: "msg91-widget-ambiguous-recovery",
		},
	}
	otp, err := NewInitialOwnerOTP(decisionStore, provider, hmacKey)
	if err != nil {
		t.Fatal(err)
	}
	signup, err := NewSignupService(&diagnosticOwnerSignupStore{
		PostgresStore: store,
		t:             t,
	}, hmacKey, otp)
	if err != nil {
		t.Fatal(err)
	}
	expiredNow := time.Now().UTC().Add(-10 * time.Minute).Truncate(time.Microsecond)
	otp.now = func() time.Time { return expiredNow }
	signup.now = func() time.Time { return expiredNow }
	firstRequest := StartSignupRequest{
		InviteSecret:          invitation.InviteSecret,
		OwnerPhoneE164:        "+919876543210",
		ClientSurface:         "owner_portal",
		RequestID:             "3f79b589-5abc-4fc1-8d68-a0b9b6cd7751",
		RemoteAddr:            "127.0.0.1:4321",
		UserAgent:             "owner-portal-integration",
		ClientFingerprintHash: "pilot-otp-recovery-device",
		IdempotencyKey:        "pilot-owner-recovery-start-v1",
	}
	if _, err := signup.StartSignup(ctx, firstRequest); !errors.Is(err, ErrSignupUnavailable) {
		t.Fatalf("ambiguous initial start error = %v", err)
	}
	if provider.sendCount() != 1 {
		t.Fatalf("initial provider sends = %d, want 1", provider.sendCount())
	}

	currentNow := time.Now().UTC().Truncate(time.Microsecond)
	decisionStore.failAccept = false
	otp.now = func() time.Time { return currentNow }
	signup.now = func() time.Time { return currentNow }
	recoveredRequest := firstRequest
	recoveredRequest.RequestID = "a0bcbe93-ac93-48d1-8a36-f1f3f89aaecb"
	recoveredRequest.IdempotencyKey = "pilot-owner-recovery-start-v2"
	recovered, err := signup.StartSignup(ctx, recoveredRequest)
	if err != nil {
		t.Fatal(err)
	}
	if recovered.State != SignupStateOTPSent ||
		recovered.SignupAttemptID == "" ||
		recovered.OTPChallengeID == "" ||
		provider.sendCount() != 2 {
		t.Fatalf(
			"recovered=%#v provider_sends=%d",
			recovered,
			provider.sendCount(),
		)
	}

	err = db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    SignupStartAction,
		RequestID: "pilot-otp-recovery-receipt",
		ActorID:   OnboardingActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var (
			recoveryRows int
			reason       string
		)
		if err := tx.QueryRow(ctx, `
			SELECT count(*), COALESCE(max(reason), '')
			FROM public.initial_owner_signup_otp_recovery
			WHERE signup_attempt_id = $1::uuid
		`, recovered.SignupAttemptID).Scan(&recoveryRows, &reason); err != nil {
			return err
		}
		if recoveryRows != 1 || reason != "expired_unstarted_dispatch" {
			return fmt.Errorf(
				"recovery rows=%d reason=%q",
				recoveryRows,
				reason,
			)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestInitialOwnerSignupReissuesEachDistinctExpiredSentChallenge(t *testing.T) {
	if os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL") == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	pool, cleanup, err := integrationdb.OpenMigratedHead(
		ctx,
		migrationDirectory,
		"owner-otp-expired-reissue",
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cleanup(context.Background()) })

	hmacKey := bytes.Repeat([]byte{0x49}, sha256.Size)
	store := NewPostgresStore(pool)
	invitationService, err := NewService(store, hmacKey)
	if err != nil {
		t.Fatal(err)
	}
	invitation, err := invitationService.Provision(ctx, ProvisionRequest{
		SupermarketRef:   "pilot-otp-expired-reissue",
		StoreName:        "Pilot OTP Expired Reissue",
		OwnerPhoneE164:   "+919876543210",
		CreatedByActorID: ProvisionerActorID,
		RequestID:        "pilot-otp-expired-reissue-provision",
		ExpiresAt:        time.Now().UTC().Add(24 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}

	normalizer := authstepup.NewIndiaPhoneNormalizer()
	phone, err := normalizer.Normalize("+919876543210")
	if err != nil {
		t.Fatal(err)
	}
	phoneDigest, err := authstepup.NewPhoneHasher(hmacKey).HMAC(phone)
	if err != nil {
		t.Fatal(err)
	}
	var phoneHMAC [sha256.Size]byte
	copy(phoneHMAC[:], phoneDigest)
	invitationDigest := sha256.Sum256([]byte(invitation.InviteSecret))
	initialIdempotencyHash := sha256.Sum256(
		[]byte("pilot-owner-expired-start-v1"),
	)
	expiredCreatedAt := time.Now().
		UTC().
		Add(-10 * time.Minute).
		Truncate(time.Microsecond)
	expiredAt := expiredCreatedAt.Add(5 * time.Minute)
	expiredAttempt := SignupAttempt{
		ID:                 uuid.MustParse("91c0680a-7e88-48fa-b297-faa6e80cb716"),
		PhoneHMAC:          phoneHMAC,
		IdempotencyKeyHash: initialIdempotencyHash,
		State:              SignupStatePrepared,
		Version:            1,
		CreatedAt:          expiredCreatedAt,
		ExpiresAt:          expiredAt,
	}
	expiredAttempt, err = store.PrepareSignupAttempt(
		ctx,
		PrepareSignupAttemptRequest{
			Attempt:             expiredAttempt,
			InvitationDigest:    invitationDigest,
			ExpectedInviteState: InviteStatePending,
			RequestID:           "pilot-otp-expired-attempt",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	priorProofHash := bytes.Repeat([]byte{0x31}, sha256.Size)
	earlierProofHash := bytes.Repeat([]byte{0x30}, sha256.Size)
	earlierIdempotencyHash := bytes.Repeat([]byte{0x40}, sha256.Size)
	earlierExpiry := expiredCreatedAt.Add(-2 * time.Minute)
	earlierRecoveredAt := expiredCreatedAt.Add(-time.Minute)
	err = db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    SignupStartAction,
		RequestID: "pilot-otp-expired-seed",
		ActorID:   OnboardingActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, insertErr := tx.Exec(ctx, `
			INSERT INTO public.initial_owner_signup_otp_start (
				signup_attempt_id,
				proof_flow_ref_hash,
				recorded_request_id,
				recorded_at,
				otp_expires_at
			) VALUES ($1, $2, $3, $4, $5)
		`,
			expiredAttempt.ID,
			priorProofHash,
			"pilot-otp-expired-seed",
			expiredCreatedAt,
			expiredAt,
		)
		if insertErr != nil {
			return insertErr
		}
		_, insertErr = tx.Exec(ctx, `
			INSERT INTO public.initial_owner_signup_otp_recovery (
				recovery_id,
				signup_attempt_id,
				prior_idempotency_key_hash,
				new_idempotency_key_hash,
				request_id,
				reason,
				recovered_at,
				prior_proof_flow_ref_hash,
				prior_otp_expires_at
			) VALUES (
				$1, $2, $3, $4, $5,
				'expired_sent_challenge',
				$6, $7, $8
			)
		`,
			uuid.MustParse("7f1e4b3f-9d16-46d0-b59d-3c17750412fa"),
			expiredAttempt.ID,
			earlierIdempotencyHash,
			initialIdempotencyHash[:],
			"pilot-otp-earlier-expired-reissue",
			earlierRecoveredAt,
			earlierProofHash,
			earlierExpiry,
		)
		return insertErr
	})
	if err != nil {
		t.Fatal(err)
	}

	decisionStore := &diagnosticInitialOwnerOTPDecisionStore{
		t:     t,
		store: authstepup.NewPostgresOTPDecisionStore(pool, audit.NewPostgresWriter(pool)),
	}
	provider := &recordingMSG91OwnerProvider{
		sendResult: authstepup.MSG91SendResult{
			ProviderRequestID: "msg91-widget-expired-reissue",
		},
	}
	otp, err := NewInitialOwnerOTP(decisionStore, provider, hmacKey)
	if err != nil {
		t.Fatal(err)
	}
	signup, err := NewSignupService(&diagnosticOwnerSignupStore{
		PostgresStore: store,
		t:             t,
	}, hmacKey, otp)
	if err != nil {
		t.Fatal(err)
	}
	currentNow := time.Now().UTC().Truncate(time.Microsecond)
	otp.now = func() time.Time { return currentNow }
	signup.now = func() time.Time { return currentNow }
	recovered, err := signup.StartSignup(ctx, StartSignupRequest{
		InviteSecret:          invitation.InviteSecret,
		OwnerPhoneE164:        "+919876543210",
		ClientSurface:         "owner_portal",
		RequestID:             "0dd811ab-5ca4-461d-b4fc-15a7c90d0310",
		RemoteAddr:            "127.0.0.1:4321",
		UserAgent:             "owner-portal-integration",
		ClientFingerprintHash: "pilot-otp-expired-reissue-device",
		IdempotencyKey:        "pilot-owner-expired-start-v2",
	})
	if err != nil {
		t.Fatal(err)
	}
	if recovered.State != SignupStateOTPSent ||
		recovered.SignupAttemptID != expiredAttempt.ID.String() ||
		recovered.OTPChallengeID == "" ||
		provider.sendCount() != 1 {
		t.Fatalf(
			"recovered=%#v provider_sends=%d",
			recovered,
			provider.sendCount(),
		)
	}

	recoveredProofHash, err := signup.refHasher.ProofFlowRefDigest(
		recovered.OTPChallengeID,
	)
	if err != nil {
		t.Fatal(err)
	}
	err = db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    SignupStartAction,
		RequestID: "pilot-otp-expired-reissue-receipt",
		ActorID:   OnboardingActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var (
			recoveryRows      int
			reason            string
			storedPriorProof  []byte
			storedPriorExpiry time.Time
			currentProof      []byte
			currentExpiry     time.Time
		)
		if err := tx.QueryRow(ctx, `
			SELECT
				(
					SELECT count(*)
					FROM public.initial_owner_signup_otp_recovery AS all_recovery
					WHERE all_recovery.signup_attempt_id = $1
				),
				reason,
				prior_proof_flow_ref_hash,
				prior_otp_expires_at
			FROM public.initial_owner_signup_otp_recovery
			WHERE signup_attempt_id = $1
			  AND prior_proof_flow_ref_hash = $2
		`, expiredAttempt.ID, priorProofHash).Scan(
			&recoveryRows,
			&reason,
			&storedPriorProof,
			&storedPriorExpiry,
		); err != nil {
			return err
		}
		if recoveryRows != 2 ||
			reason != "expired_sent_challenge" ||
			!bytes.Equal(storedPriorProof, priorProofHash) ||
			!storedPriorExpiry.Equal(expiredAt) {
			return fmt.Errorf(
				"recovery rows=%d reason=%q prior_hash_match=%t prior_expiry=%s",
				recoveryRows,
				reason,
				bytes.Equal(storedPriorProof, priorProofHash),
				storedPriorExpiry,
			)
		}
		if err := tx.QueryRow(ctx, `
			SELECT proof_flow_ref_hash, otp_expires_at
			FROM public.initial_owner_signup_otp_start
			WHERE signup_attempt_id = $1
		`, expiredAttempt.ID).Scan(&currentProof, &currentExpiry); err != nil {
			return err
		}
		if !bytes.Equal(currentProof, recoveredProofHash) ||
			bytes.Equal(currentProof, priorProofHash) ||
			!currentExpiry.After(currentNow) {
			return fmt.Errorf(
				"current proof updated=%t changed=%t expiry=%s",
				bytes.Equal(currentProof, recoveredProofHash),
				!bytes.Equal(currentProof, priorProofHash),
				currentExpiry,
			)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestInitialOwnerSignupDoesNotReissueVerifiedExpiredChallenge(t *testing.T) {
	if os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL") == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	pool, cleanup, err := integrationdb.OpenMigratedHead(
		ctx,
		migrationDirectory,
		"owner-otp-verified-no-reissue",
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cleanup(context.Background()) })

	hmacKey := bytes.Repeat([]byte{0x4a}, sha256.Size)
	store := NewPostgresStore(pool)
	invitationService, err := NewService(store, hmacKey)
	if err != nil {
		t.Fatal(err)
	}
	invitation, err := invitationService.Provision(ctx, ProvisionRequest{
		SupermarketRef:   "pilot-otp-verified-no-reissue",
		StoreName:        "Pilot OTP Verified No Reissue",
		OwnerPhoneE164:   "+919876543210",
		CreatedByActorID: ProvisionerActorID,
		RequestID:        "pilot-otp-verified-no-reissue-provision",
		ExpiresAt:        time.Now().UTC().Add(24 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}

	normalizer := authstepup.NewIndiaPhoneNormalizer()
	phone, err := normalizer.Normalize("+919876543210")
	if err != nil {
		t.Fatal(err)
	}
	phoneDigest, err := authstepup.NewPhoneHasher(hmacKey).HMAC(phone)
	if err != nil {
		t.Fatal(err)
	}
	var phoneHMAC [sha256.Size]byte
	copy(phoneHMAC[:], phoneDigest)
	invitationDigest := sha256.Sum256([]byte(invitation.InviteSecret))
	initialIdempotencyHash := sha256.Sum256(
		[]byte("pilot-owner-verified-start-v1"),
	)
	expiredCreatedAt := time.Now().
		UTC().
		Add(-10 * time.Minute).
		Truncate(time.Microsecond)
	expiredAt := expiredCreatedAt.Add(5 * time.Minute)
	expiredAttempt := SignupAttempt{
		ID:                 uuid.MustParse("f761bf5d-4899-4773-a89e-fb6b068faef2"),
		PhoneHMAC:          phoneHMAC,
		IdempotencyKeyHash: initialIdempotencyHash,
		State:              SignupStatePrepared,
		Version:            1,
		CreatedAt:          expiredCreatedAt,
		ExpiresAt:          expiredAt,
	}
	expiredAttempt, err = store.PrepareSignupAttempt(
		ctx,
		PrepareSignupAttemptRequest{
			Attempt:             expiredAttempt,
			InvitationDigest:    invitationDigest,
			ExpectedInviteState: InviteStatePending,
			RequestID:           "pilot-otp-verified-expired-attempt",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	priorProofHash := bytes.Repeat([]byte{0x32}, sha256.Size)
	err = db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    SignupStartAction,
		RequestID: "pilot-otp-verified-expired-seed",
		ActorID:   OnboardingActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, insertErr := tx.Exec(ctx, `
			INSERT INTO public.initial_owner_signup_otp_start (
				signup_attempt_id,
				proof_flow_ref_hash,
				recorded_request_id,
				recorded_at,
				otp_expires_at
			) VALUES ($1, $2, $3, $4, $5)
		`,
			expiredAttempt.ID,
			priorProofHash,
			"pilot-otp-verified-expired-seed",
			expiredCreatedAt,
			expiredAt,
		)
		return insertErr
	})
	if err != nil {
		t.Fatal(err)
	}

	verificationClaimID := uuid.MustParse(
		"79375942-e392-44f2-bcd8-34865c7478d7",
	)
	verificationIdempotencyHash := sha256.Sum256(
		[]byte("pilot-owner-verified-complete-v1"),
	)
	err = db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    SignupCompleteAction,
		RequestID: "pilot-otp-verified-authority",
		ActorID:   OnboardingActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		if _, insertErr := tx.Exec(ctx, `
			INSERT INTO public.initial_owner_signup_otp_verification_claim (
				verification_claim_id,
				signup_attempt_id,
				idempotency_key_hash,
				proof_flow_ref_hash,
				owner_phone_hmac,
				created_request_id,
				created_at,
				expires_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`,
			verificationClaimID,
			expiredAttempt.ID,
			verificationIdempotencyHash[:],
			priorProofHash,
			phoneHMAC[:],
			"pilot-otp-verified-claim",
			expiredCreatedAt,
			expiredAt,
		); insertErr != nil {
			return insertErr
		}
		_, insertErr := tx.Exec(ctx, `
			INSERT INTO public.initial_owner_signup_otp_verified (
				signup_attempt_id,
				verification_claim_id,
				proof_flow_ref_hash,
				owner_phone_hmac,
				recorded_request_id,
				verified_at
			) VALUES ($1, $2, $3, $4, $5, $6)
		`,
			expiredAttempt.ID,
			verificationClaimID,
			priorProofHash,
			phoneHMAC[:],
			"pilot-otp-verified-record",
			expiredAt,
		)
		return insertErr
	})
	if err != nil {
		t.Fatal(err)
	}

	decisionStore := &diagnosticInitialOwnerOTPDecisionStore{
		t:     t,
		store: authstepup.NewPostgresOTPDecisionStore(pool, audit.NewPostgresWriter(pool)),
	}
	provider := &recordingMSG91OwnerProvider{
		sendResult: authstepup.MSG91SendResult{
			ProviderRequestID: "msg91-widget-verified-must-not-send",
		},
	}
	otp, err := NewInitialOwnerOTP(decisionStore, provider, hmacKey)
	if err != nil {
		t.Fatal(err)
	}
	signup, err := NewSignupService(&diagnosticOwnerSignupStore{
		PostgresStore: store,
		t:             t,
	}, hmacKey, otp)
	if err != nil {
		t.Fatal(err)
	}
	currentNow := time.Now().UTC().Truncate(time.Microsecond)
	otp.now = func() time.Time { return currentNow }
	signup.now = func() time.Time { return currentNow }
	_, err = signup.StartSignup(ctx, StartSignupRequest{
		InviteSecret:          invitation.InviteSecret,
		OwnerPhoneE164:        "+919876543210",
		ClientSurface:         "owner_portal",
		RequestID:             "2af21a72-77e5-4a82-a1e1-0130dd213151",
		RemoteAddr:            "127.0.0.1:4321",
		UserAgent:             "owner-portal-integration",
		ClientFingerprintHash: "pilot-otp-verified-no-reissue-device",
		IdempotencyKey:        "pilot-owner-verified-start-v2",
	})
	if !errors.Is(err, ErrInviteUnavailable) {
		t.Fatalf("verified expired challenge reissue error = %v", err)
	}
	if provider.sendCount() != 0 {
		t.Fatalf("provider sends = %d, want 0", provider.sendCount())
	}

	err = db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    SignupStartAction,
		RequestID: "pilot-otp-verified-no-reissue-readback",
		ActorID:   OnboardingActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var (
			recoveryRows int
			currentProof []byte
		)
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM public.initial_owner_signup_otp_recovery
			WHERE signup_attempt_id = $1
		`, expiredAttempt.ID).Scan(&recoveryRows); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT proof_flow_ref_hash
			FROM public.initial_owner_signup_otp_start
			WHERE signup_attempt_id = $1
		`, expiredAttempt.ID).Scan(&currentProof); err != nil {
			return err
		}
		if recoveryRows != 0 || !bytes.Equal(currentProof, priorProofHash) {
			return fmt.Errorf(
				"recovery rows=%d proof_unchanged=%t",
				recoveryRows,
				bytes.Equal(currentProof, priorProofHash),
			)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

type ambiguousOwnerOTPDecisionStore struct {
	store       InitialOwnerOTPDecisionStore
	failAccept  bool
	acceptError error
}

type diagnosticOwnerSignupStore struct {
	*PostgresStore
	t *testing.T
}

func (s *diagnosticOwnerSignupStore) PrepareSignupAttempt(
	ctx context.Context,
	request PrepareSignupAttemptRequest,
) (SignupAttempt, error) {
	attempt, err := s.PostgresStore.PrepareSignupAttempt(ctx, request)
	if err != nil {
		s.t.Logf("owner_signup_stage=prepare_attempt error_type=%T error=%v", err, err)
	}
	return attempt, err
}

func (s *diagnosticOwnerSignupStore) MarkSignupOTPSent(
	ctx context.Context,
	request MarkSignupOTPSentRequest,
) error {
	err := s.PostgresStore.MarkSignupOTPSent(ctx, request)
	if err != nil {
		s.t.Logf("owner_signup_stage=mark_sent error_type=%T error=%v", err, err)
	}
	return err
}

func (s *ambiguousOwnerOTPDecisionStore) LookupOTPSendDecision(
	ctx context.Context,
	flowHash []byte,
) (authstepup.ProofSendDecisionRecord, error) {
	return s.store.LookupOTPSendDecision(ctx, flowHash)
}

func (s *ambiguousOwnerOTPDecisionStore) RecordOTPSendDecision(
	ctx context.Context,
	record authstepup.ProofSendDecisionRecord,
	event audit.SecurityEvent,
) error {
	return s.store.RecordOTPSendDecision(ctx, record, event)
}

func (s *ambiguousOwnerOTPDecisionStore) ClaimOTPSendWidgetDispatch(
	ctx context.Context,
	flowHash []byte,
	dispatchClaimHash []byte,
	claimedAt time.Time,
	event audit.SecurityEvent,
) (bool, error) {
	return s.store.ClaimOTPSendWidgetDispatch(
		ctx,
		flowHash,
		dispatchClaimHash,
		claimedAt,
		event,
	)
}

func (s *ambiguousOwnerOTPDecisionStore) RecordOTPSendWidgetProviderAccepted(
	ctx context.Context,
	flowHash []byte,
	dispatchClaimHash []byte,
	providerMessageRef string,
	providerMessageRefHash []byte,
	expiresAt time.Time,
	event audit.SecurityEvent,
) error {
	if s.failAccept {
		return s.acceptError
	}
	return s.store.RecordOTPSendWidgetProviderAccepted(
		ctx,
		flowHash,
		dispatchClaimHash,
		providerMessageRef,
		providerMessageRefHash,
		expiresAt,
		event,
	)
}

type diagnosticInitialOwnerOTPDecisionStore struct {
	t     *testing.T
	store *authstepup.PostgresOTPDecisionStore
}

func (s *diagnosticInitialOwnerOTPDecisionStore) LookupOTPSendDecision(
	ctx context.Context,
	flowHash []byte,
) (authstepup.ProofSendDecisionRecord, error) {
	record, err := s.store.LookupOTPSendDecision(ctx, flowHash)
	if err != nil && !errors.Is(err, authstepup.ErrOTPSendDecisionNotFound) {
		s.t.Logf("msg91_widget_stage=decision_lookup error_type=%T error=%v", err, err)
	}
	return record, err
}

func (s *diagnosticInitialOwnerOTPDecisionStore) RecordOTPSendDecision(
	ctx context.Context,
	record authstepup.ProofSendDecisionRecord,
	event audit.SecurityEvent,
) error {
	err := s.store.RecordOTPSendDecision(ctx, record, event)
	if err != nil {
		s.t.Logf("msg91_widget_stage=decision_write error_type=%T error=%v", err, err)
	}
	return err
}

func (s *diagnosticInitialOwnerOTPDecisionStore) ClaimOTPSendWidgetDispatch(
	ctx context.Context,
	flowHash []byte,
	dispatchClaimHash []byte,
	claimedAt time.Time,
	event audit.SecurityEvent,
) (bool, error) {
	claimed, err := s.store.ClaimOTPSendWidgetDispatch(
		ctx,
		flowHash,
		dispatchClaimHash,
		claimedAt,
		event,
	)
	if err != nil {
		s.t.Logf("msg91_widget_stage=dispatch_claim error_type=%T error=%v", err, err)
	}
	return claimed, err
}

func (s *diagnosticInitialOwnerOTPDecisionStore) RecordOTPSendWidgetProviderAccepted(
	ctx context.Context,
	flowHash []byte,
	dispatchClaimHash []byte,
	providerMessageRef string,
	providerMessageRefHash []byte,
	expiresAt time.Time,
	event audit.SecurityEvent,
) error {
	err := s.store.RecordOTPSendWidgetProviderAccepted(
		ctx,
		flowHash,
		dispatchClaimHash,
		providerMessageRef,
		providerMessageRefHash,
		expiresAt,
		event,
	)
	if err != nil {
		s.t.Logf("msg91_widget_stage=provider_accept error_type=%T error=%v", err, err)
	}
	return err
}

type durableIntegrationOTPStarter struct {
	t             *testing.T
	store         *authstepup.PostgresOTPDecisionStore
	normalizer    authstepup.IndiaPhoneNormalizer
	phoneHasher   authstepup.PhoneHasher
	referenceHash authstepup.ReferenceHasher
	response      authstepup.OTPSendResponse
	requests      []authstepup.OTPSendRequest
	recorded      bool
}

func newDurableIntegrationOTPStarter(
	t *testing.T,
	database db.Beginner,
	hmacKey []byte,
	response authstepup.OTPSendResponse,
) *durableIntegrationOTPStarter {
	t.Helper()
	referenceHash, err := authstepup.NewReferenceHasher(hmacKey)
	if err != nil {
		t.Fatal(err)
	}
	return &durableIntegrationOTPStarter{
		t:             t,
		store:         authstepup.NewPostgresOTPDecisionStore(database, audit.NewPostgresWriter(database)),
		normalizer:    authstepup.NewIndiaPhoneNormalizer(),
		phoneHasher:   authstepup.NewPhoneHasher(hmacKey),
		referenceHash: referenceHash,
		response:      response,
	}
}

func (s *durableIntegrationOTPStarter) SendOTP(
	ctx context.Context,
	request authstepup.OTPSendRequest,
) (authstepup.OTPSendResponse, error) {
	s.t.Helper()
	s.requests = append(s.requests, request)
	if s.recorded {
		return s.response, nil
	}
	if request.Purpose != authstepup.ProofPurposeInitialOwnerSignup ||
		!request.RegisterIfMissing {
		return authstepup.OTPSendResponse{}, fmt.Errorf("unexpected owner signup OTP request")
	}
	phone, err := s.normalizer.Normalize(request.PhoneE164)
	if err != nil {
		return authstepup.OTPSendResponse{}, err
	}
	phoneHMAC, err := s.phoneHasher.HMAC(phone)
	if err != nil {
		return authstepup.OTPSendResponse{}, err
	}
	proofFlowHash, err := s.referenceHash.ProofFlowRefDigest(s.response.ProofFlowRef)
	if err != nil {
		return authstepup.OTPSendResponse{}, err
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	expiresAt := now.Add(time.Duration(s.response.ExpiresInSeconds) * time.Second)
	record, err := authstepup.NewProofSendDecisionRecord(authstepup.ProofSendDecisionInput{
		ID:                uuid.NewString(),
		KratosFlowRefHash: proofFlowHash,
		PhoneHMAC:         phoneHMAC,
		Purpose:           request.Purpose,
		Channel:           authstepup.ProofChannelSMS,
		Status:            authstepup.ProofSendStatusQueued,
		RiskDecisionID:    uuid.NewString(),
		CreatedAt:         now,
		ExpiresAt:         expiresAt,
	})
	if err != nil {
		return authstepup.OTPSendResponse{}, err
	}
	ipHash := sha256.Sum256([]byte("owner-signup-integration-ip"))
	sendEvent, err := authstepup.NewSecurityEvent(authstepup.EventAuthOTPRequested, authstepup.SecurityEventInput{
		EventID:    uuid.NewString(),
		PhoneHMAC:  phoneHMAC,
		IPHash:     ipHash[:],
		RequestID:  uuid.NewString(),
		Result:     string(authstepup.ProofSendStatusQueued),
		ReasonCode: "none",
		RiskLevel:  "low",
		CreatedAt:  now,
		Payload: map[string]any{
			"purpose":             string(request.Purpose),
			"retry_after_seconds": s.response.RetryAfterSeconds,
		},
	})
	if err != nil {
		return authstepup.OTPSendResponse{}, err
	}
	if err := s.store.RecordOTPSendDecision(ctx, record, sendEvent); err != nil {
		return authstepup.OTPSendResponse{}, err
	}
	acceptedEvent := sendEvent
	acceptedEvent.EventID = uuid.NewString()
	acceptedEvent.RequestID = uuid.NewString()
	acceptedEvent.Result = string(authstepup.ProofSendStatusSent)
	acceptedEvent.Payload["result"] = string(authstepup.ProofSendStatusSent)
	acceptedEvent.Payload["outcome"] = string(authstepup.ProofSendStatusSent)
	providerRef := sha256.Sum256([]byte("owner-signup-integration-provider-reference"))
	if err := s.store.RecordOTPSendProviderAccepted(
		ctx,
		proofFlowHash,
		providerRef[:],
		expiresAt,
		acceptedEvent,
	); err != nil {
		return authstepup.OTPSendResponse{}, err
	}
	s.recorded = true
	return s.response, nil
}
