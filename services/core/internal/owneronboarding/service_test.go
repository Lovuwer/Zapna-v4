package owneronboarding

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/authstepup"
)

type recordingInvitationStore struct {
	invitations []Invitation
	err         error
}

type recordingSignupStore struct {
	recordingInvitationStore
	prepareRequests []PrepareSignupAttemptRequest
	markRequests    []MarkSignupOTPSentRequest
	attempt         SignupAttempt
	prepareErr      error
	markErr         error
}

type recordingSignupCompletionStore struct {
	recordingSignupStore
	prepareVerificationRequests []PrepareSignupOTPVerificationRequest
	verifiedRequests            []RecordSignupOTPVerificationRequest
	failureRequests             []RecordSignupOTPFailureRequest
	claim                       SignupOTPVerificationClaim
	prepareVerificationErr      error
	recordVerifiedErr           error
	recordFailureErr            error
	reservationRequests         []ReserveInitialOwnerBootstrapRequest
	reservationResult           InitialOwnerBootstrapReservation
	reservationErr              error
	bootstrapRequests           []CommitInitialOwnerBootstrapRequest
	bootstrapResult             InitialOwnerBootstrap
	bootstrapErr                error
}

func (s *recordingSignupCompletionStore) ReserveInitialOwnerBootstrap(
	_ context.Context,
	request ReserveInitialOwnerBootstrapRequest,
) (InitialOwnerBootstrapReservation, error) {
	s.reservationRequests = append(s.reservationRequests, request)
	if s.reservationErr != nil {
		return InitialOwnerBootstrapReservation{}, s.reservationErr
	}
	if s.reservationResult.State != "" {
		return s.reservationResult, nil
	}
	return InitialOwnerBootstrapReservation{
		SignupAttemptID: request.SignupAttemptID.String(),
		OwnerActorID:    "10000000-0000-4000-8000-000000000012",
		TenantID:        "10000000-0000-4000-8000-000000000013",
		StoreID:         "10000000-0000-4000-8000-000000000014",
		State:           "reserved",
	}, nil
}

func (s *recordingSignupCompletionStore) CommitInitialOwnerBootstrap(
	_ context.Context,
	request CommitInitialOwnerBootstrapRequest,
) (InitialOwnerBootstrap, error) {
	s.bootstrapRequests = append(s.bootstrapRequests, request)
	if s.bootstrapErr != nil {
		return InitialOwnerBootstrap{}, s.bootstrapErr
	}
	if s.bootstrapResult.State != "" {
		return s.bootstrapResult, nil
	}
	return InitialOwnerBootstrap{
		SignupAttemptID: request.SignupAttemptID.String(),
		OwnerActorID:    "10000000-0000-4000-8000-000000000012",
		TenantID:        "10000000-0000-4000-8000-000000000013",
		StoreID:         "10000000-0000-4000-8000-000000000014",
		State:           SignupStateBootstrapped,
	}, nil
}

func (s *recordingSignupCompletionStore) PrepareSignupOTPVerification(
	_ context.Context,
	request PrepareSignupOTPVerificationRequest,
) (SignupOTPVerificationClaim, error) {
	s.prepareVerificationRequests = append(s.prepareVerificationRequests, request)
	if s.prepareVerificationErr != nil {
		return SignupOTPVerificationClaim{}, s.prepareVerificationErr
	}
	if s.claim.ID != uuid.Nil {
		return s.claim, nil
	}
	s.claim = request.Claim
	return s.claim, nil
}

func (s *recordingSignupCompletionStore) RecordSignupOTPVerified(
	_ context.Context,
	request RecordSignupOTPVerificationRequest,
) error {
	s.verifiedRequests = append(s.verifiedRequests, request)
	if s.recordVerifiedErr != nil {
		return s.recordVerifiedErr
	}
	s.claim.AlreadyVerified = true
	return nil
}

func (s *recordingSignupCompletionStore) RecordSignupOTPFailure(
	_ context.Context,
	request RecordSignupOTPFailureRequest,
) error {
	s.failureRequests = append(s.failureRequests, request)
	return s.recordFailureErr
}

func (s *recordingSignupStore) PrepareSignupAttempt(
	_ context.Context,
	request PrepareSignupAttemptRequest,
) (SignupAttempt, error) {
	s.prepareRequests = append(s.prepareRequests, request)
	if s.prepareErr != nil {
		return SignupAttempt{}, s.prepareErr
	}
	if s.attempt.ID != uuid.Nil {
		return s.attempt, nil
	}
	request.Attempt.InvitationID = uuid.MustParse("10000000-0000-4000-8000-000000000010")
	s.attempt = request.Attempt
	return s.attempt, nil
}

func (s *recordingSignupStore) MarkSignupOTPSent(
	_ context.Context,
	request MarkSignupOTPSentRequest,
) error {
	s.markRequests = append(s.markRequests, request)
	if s.markErr != nil {
		return s.markErr
	}
	if s.attempt.State == SignupStatePrepared {
		s.attempt.State = SignupStateOTPSent
		s.attempt.Version++
		s.attempt.ProofFlowHash = request.ProofFlowHash
		s.attempt.OTPExpiresAt = request.OTPExpiresAt
	}
	return nil
}

type recordingOTPStarter struct {
	requests []authstepup.OTPSendRequest
	response authstepup.OTPSendResponse
	err      error
}

type recordingOTPVerifier struct {
	challenges []string
	phones     []string
	codes      []string
	err        error
}

type recordingIdentityProvisioner struct {
	requests           []InitialOwnerIdentityRequest
	activationRequests []InitialOwnerIdentityRequest
	result             InitialOwnerIdentity
	err                error
	activationErr      error
}

func (p *recordingIdentityProvisioner) ProvisionInitialOwnerIdentity(
	_ context.Context,
	request InitialOwnerIdentityRequest,
) (InitialOwnerIdentity, error) {
	p.requests = append(p.requests, request)
	return p.result, p.err
}

func (p *recordingIdentityProvisioner) ActivateInitialOwnerIdentity(
	_ context.Context,
	_ InitialOwnerIdentity,
	request InitialOwnerIdentityRequest,
) error {
	p.activationRequests = append(p.activationRequests, request)
	return p.activationErr
}

func (v *recordingOTPVerifier) VerifyOTP(
	_ context.Context,
	challenge string,
	phoneE164 string,
	code string,
) error {
	v.challenges = append(v.challenges, challenge)
	v.phones = append(v.phones, phoneE164)
	v.codes = append(v.codes, code)
	return v.err
}

func (s *recordingOTPStarter) SendOTP(
	_ context.Context,
	request authstepup.OTPSendRequest,
) (authstepup.OTPSendResponse, error) {
	s.requests = append(s.requests, request)
	if s.err != nil {
		return authstepup.OTPSendResponse{}, s.err
	}
	return s.response, nil
}

func (s *recordingInvitationStore) CreatePending(_ context.Context, invitation Invitation) error {
	if s.err != nil {
		return s.err
	}
	s.invitations = append(s.invitations, invitation)
	return nil
}

func (s *recordingInvitationStore) GetStatus(
	_ context.Context,
	id uuid.UUID,
	_ string,
) (InvitationStatus, error) {
	for _, invitation := range s.invitations {
		if invitation.ID == id {
			return InvitationStatus{
				InvitationID:    invitation.ID.String(),
				PhoneBindingRef: strings.Repeat("a", sha256.Size*2),
				State:           invitation.State,
				Version:         invitation.Version,
				ExpiresAt:       invitation.ExpiresAt,
			}, nil
		}
	}
	return InvitationStatus{}, ErrInviteNotFound
}

func TestProvisionInvitePersistsOnlyDigestsAndReturnsSecretOnce(t *testing.T) {
	store := &recordingInvitationStore{}
	service, err := NewService(store, bytes.Repeat([]byte{0x41}, sha256.Size))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }
	service.newID = func() uuid.UUID {
		return uuid.MustParse("10000000-0000-4000-8000-000000000001")
	}
	service.newSecret = func() ([]byte, error) {
		return bytes.Repeat([]byte{0x52}, sha256.Size), nil
	}

	result, err := service.Provision(context.Background(), ProvisionRequest{
		SupermarketRef:   "pilot-supermarket",
		StoreName:        "Pilot Supermarket",
		OwnerPhoneE164:   "+919876543210",
		CreatedByActorID: "service:owner-invite-provisioner",
		RequestID:        "20000000-0000-4000-8000-000000000002",
		ExpiresAt:        now.Add(24 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.InvitationID != "10000000-0000-4000-8000-000000000001" {
		t.Fatalf("unexpected invitation id %q", result.InvitationID)
	}
	if result.InviteSecret == "" || strings.Contains(result.InviteSecret, "+919876543210") {
		t.Fatal("expected one opaque invitation secret")
	}
	if len(result.PhoneBindingRef) != sha256.Size*2 {
		t.Fatalf("unexpected phone binding length %d", len(result.PhoneBindingRef))
	}
	if len(store.invitations) != 1 {
		t.Fatalf("expected one invitation, got %d", len(store.invitations))
	}
	stored := store.invitations[0]
	if bytes.Contains(stored.PhoneHMAC[:], []byte("+919876543210")) {
		t.Fatal("raw owner phone reached persistence")
	}
	if got := sha256.Sum256([]byte(result.InviteSecret)); got != stored.InvitationDigest {
		t.Fatal("stored invitation digest does not bind the returned secret")
	}
	if stored.State != InviteStatePending || stored.Version != 1 {
		t.Fatalf("unexpected initial state %#v", stored)
	}
}

func TestProvisionInviteRejectsInvalidPhoneAndTTLBeforePersistence(t *testing.T) {
	store := &recordingInvitationStore{}
	service, err := NewService(store, bytes.Repeat([]byte{0x41}, sha256.Size))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }

	base := ProvisionRequest{
		SupermarketRef:   "pilot-supermarket",
		StoreName:        "Pilot Supermarket",
		OwnerPhoneE164:   "+919876543210",
		CreatedByActorID: "service:owner-invite-provisioner",
		RequestID:        "20000000-0000-4000-8000-000000000002",
		ExpiresAt:        now.Add(24 * time.Hour),
	}
	invalidPhone := base
	invalidPhone.OwnerPhoneE164 = "+14155550100"
	if _, err := service.Provision(context.Background(), invalidPhone); !errors.Is(err, ErrInvalidProvisioning) {
		t.Fatalf("expected invalid phone rejection, got %v", err)
	}
	invalidTTL := base
	invalidTTL.ExpiresAt = now.Add(5 * time.Minute)
	if _, err := service.Provision(context.Background(), invalidTTL); !errors.Is(err, ErrInvalidProvisioning) {
		t.Fatalf("expected invalid TTL rejection, got %v", err)
	}
	if len(store.invitations) != 0 {
		t.Fatal("invalid provisioning request reached persistence")
	}
}

func TestProvisionInviteDoesNotReturnSecretWhenPersistenceFails(t *testing.T) {
	store := &recordingInvitationStore{err: ErrInviteAlreadyExists}
	service, err := NewService(store, bytes.Repeat([]byte{0x41}, sha256.Size))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }
	service.newSecret = func() ([]byte, error) {
		return bytes.Repeat([]byte{0x52}, sha256.Size), nil
	}
	result, err := service.Provision(context.Background(), ProvisionRequest{
		SupermarketRef:   "pilot-supermarket",
		StoreName:        "Pilot Supermarket",
		OwnerPhoneE164:   "+919876543210",
		CreatedByActorID: "service:owner-invite-provisioner",
		RequestID:        "20000000-0000-4000-8000-000000000002",
		ExpiresAt:        now.Add(24 * time.Hour),
	})
	if !errors.Is(err, ErrInviteAlreadyExists) {
		t.Fatalf("expected store error, got %v", err)
	}
	if result.InviteSecret != "" {
		t.Fatal("failed persistence exposed an unusable invitation secret")
	}
}

func TestProvisionToDoesNotPersistWhenSecretSinkFails(t *testing.T) {
	store := &recordingInvitationStore{}
	service, err := NewService(store, bytes.Repeat([]byte{0x41}, sha256.Size))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }

	result, err := service.ProvisionTo(
		context.Background(),
		ProvisionRequest{
			SupermarketRef:   "pilot-supermarket",
			StoreName:        "Pilot Supermarket",
			OwnerPhoneE164:   "+919876543210",
			CreatedByActorID: ProvisionerActorID,
			RequestID:        "20000000-0000-4000-8000-000000000002",
			ExpiresAt:        now.Add(24 * time.Hour),
		},
		func(ProvisionResult) error { return errors.New("secret storage unavailable") },
	)
	if err == nil {
		t.Fatal("expected secret sink failure")
	}
	if len(store.invitations) != 0 {
		t.Fatal("invitation persisted without a durable one-time secret")
	}
	if result.InviteSecret != "" || result.InvitationID != "" {
		t.Fatal("secret or identifier returned after secret sink failure")
	}
}

func TestStatusRequiresDeploymentProvisionerAndReturnsNoSecret(t *testing.T) {
	store := &recordingInvitationStore{}
	service, err := NewService(store, bytes.Repeat([]byte{0x41}, sha256.Size))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC)
	id := uuid.MustParse("10000000-0000-4000-8000-000000000001")
	store.invitations = append(store.invitations, Invitation{
		ID:        id,
		State:     InviteStatePending,
		Version:   1,
		ExpiresAt: now.Add(24 * time.Hour),
	})
	status, err := service.Status(
		context.Background(),
		id.String(),
		ProvisionerActorID,
		"status-request",
	)
	if err != nil {
		t.Fatal(err)
	}
	if status.InvitationID != id.String() ||
		status.State != InviteStatePending ||
		status.Version != 1 {
		t.Fatalf("unexpected safe invitation status %#v", status)
	}
	if _, err := service.Status(
		context.Background(),
		id.String(),
		"tenant-member:owner",
		"status-request",
	); !errors.Is(err, ErrInvalidProvisioning) {
		t.Fatalf("non-provisioner status access = %v", err)
	}
}

func TestProvisionNormalizesDatabaseTimestampPrecision(t *testing.T) {
	store := &recordingInvitationStore{}
	service, err := NewService(store, bytes.Repeat([]byte{0x41}, sha256.Size))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 10, 0, 0, 0, 123456789, time.UTC)
	service.now = func() time.Time { return now }
	result, err := service.Provision(context.Background(), ProvisionRequest{
		SupermarketRef:   "pilot-supermarket",
		StoreName:        "Pilot Supermarket",
		OwnerPhoneE164:   "+919876543210",
		CreatedByActorID: ProvisionerActorID,
		RequestID:        "timestamp-precision",
		ExpiresAt:        now.Add(24 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	want := now.Add(24 * time.Hour).Truncate(time.Microsecond)
	if !result.ExpiresAt.Equal(want) || !store.invitations[0].ExpiresAt.Equal(want) {
		t.Fatalf(
			"expiry precision result=%s stored=%s want=%s",
			result.ExpiresAt,
			store.invitations[0].ExpiresAt,
			want,
		)
	}
}

func TestProvisionDurationUsesOneAuthoritativeClockAtMinimumTTL(t *testing.T) {
	store := &recordingInvitationStore{}
	service, err := NewService(store, bytes.Repeat([]byte{0x41}, sha256.Size))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 10, 0, 0, 0, 123456789, time.UTC)
	service.now = func() time.Time { return now }
	result, err := service.Provision(context.Background(), ProvisionRequest{
		SupermarketRef:   "pilot-supermarket",
		StoreName:        "Pilot Supermarket",
		OwnerPhoneE164:   "+919876543210",
		CreatedByActorID: ProvisionerActorID,
		RequestID:        "minimum-ttl",
		ExpiresIn:        MinimumInviteTTL,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := now.Truncate(time.Microsecond).Add(MinimumInviteTTL)
	if !result.ExpiresAt.Equal(want) {
		t.Fatalf("minimum TTL expiry = %s, want %s", result.ExpiresAt, want)
	}
}

func TestStartSignupBindsInviteAndPhoneBeforeStartingIdempotentOTP(t *testing.T) {
	store := &recordingSignupStore{}
	otp := &recordingOTPStarter{response: authstepup.OTPSendResponse{
		ProofFlowRef:      "proof-flow-owner-bootstrap-001",
		DeliveryHint:      "if_allowed",
		ExpiresInSeconds:  300,
		RetryAfterSeconds: 30,
	}}
	service, err := NewSignupService(
		store,
		bytes.Repeat([]byte{0x41}, sha256.Size),
		otp,
	)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 10, 2, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }
	service.newID = func() uuid.UUID {
		return uuid.MustParse("10000000-0000-4000-8000-000000000011")
	}
	secret := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{0x52}, sha256.Size))
	request := StartSignupRequest{
		InviteSecret:          secret,
		OwnerPhoneE164:        "+919876543210",
		ClientSurface:         "owner_portal",
		RequestID:             "owner-signup-start-001",
		RemoteAddr:            "127.0.0.1:4321",
		UserAgent:             "owner-portal-test",
		ClientFingerprintHash: "fingerprint-owner-bootstrap-001",
		IdempotencyKey:        "owner-signup-idempotency-001",
	}

	result, err := service.StartSignup(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if result.SignupAttemptID != "10000000-0000-4000-8000-000000000011" ||
		result.OTPChallengeID != otp.response.ProofFlowRef ||
		result.State != SignupStateOTPSent ||
		result.ExpiresIn != 300 {
		t.Fatalf("unexpected signup start result %#v", result)
	}
	if len(store.prepareRequests) != 1 || len(store.markRequests) != 1 ||
		len(otp.requests) != 1 {
		t.Fatalf(
			"unexpected call counts prepare=%d mark=%d otp=%d",
			len(store.prepareRequests),
			len(store.markRequests),
			len(otp.requests),
		)
	}
	prepared := store.prepareRequests[0]
	if prepared.InvitationDigest != sha256.Sum256([]byte(secret)) ||
		prepared.Attempt.PhoneHMAC == ([sha256.Size]byte{}) ||
		prepared.Attempt.IdempotencyKeyHash != sha256.Sum256([]byte(request.IdempotencyKey)) {
		t.Fatalf("signup attempt was not bound to digested authority %#v", prepared)
	}
	if strings.Contains(string(prepared.Attempt.PhoneHMAC[:]), request.OwnerPhoneE164) {
		t.Fatal("raw phone reached signup persistence")
	}
	sent := otp.requests[0]
	if sent.PhoneE164 != request.OwnerPhoneE164 ||
		sent.Purpose != authstepup.ProofPurposeInitialOwnerSignup ||
		!sent.RegisterIfMissing ||
		sent.TenantHint != result.SignupAttemptID ||
		sent.IdempotencyKey != request.IdempotencyKey {
		t.Fatalf("unexpected OTP start request %#v", sent)
	}
	wantProofDigest, err := service.refHasher.ProofFlowRefDigest(otp.response.ProofFlowRef)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(store.markRequests[0].ProofFlowHash[:], wantProofDigest) {
		t.Fatal("provider proof reference was not stored as a digest")
	}

	replayed, err := service.StartSignup(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if replayed != result {
		t.Fatalf("idempotent replay = %#v, want %#v", replayed, result)
	}
	if len(otp.requests) != 2 ||
		otp.requests[1].IdempotencyKey != otp.requests[0].IdempotencyKey {
		t.Fatal("replay did not preserve the OTP service idempotency key")
	}
}

func TestStartSignupUsesCapturedClockForRecoveredOTPExpiry(t *testing.T) {
	now := time.Date(2026, 8, 10, 2, 0, 0, 0, time.UTC)
	store := &recordingSignupStore{attempt: SignupAttempt{
		ID:           uuid.MustParse("10000000-0000-4000-8000-000000000011"),
		InvitationID: uuid.MustParse("10000000-0000-4000-8000-000000000010"),
		State:        SignupStatePrepared,
		Version:      1,
		CreatedAt:    now.Add(time.Millisecond),
		ExpiresAt:    now.Add(5*time.Minute + time.Millisecond),
	}}
	otp := &recordingOTPStarter{response: authstepup.OTPSendResponse{
		ProofFlowRef:      "proof-flow-owner-bootstrap-recovered",
		DeliveryHint:      "if_allowed",
		ExpiresInSeconds:  300,
		RetryAfterSeconds: 30,
	}}
	service, err := NewSignupService(
		store,
		bytes.Repeat([]byte{0x41}, sha256.Size),
		otp,
	)
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time { return now }
	secret := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{0x52}, sha256.Size))
	if _, err := service.StartSignup(context.Background(), StartSignupRequest{
		InviteSecret:          secret,
		OwnerPhoneE164:        "+919876543210",
		ClientSurface:         "owner_portal",
		RequestID:             "10000000-0000-4000-8000-000000000099",
		RemoteAddr:            "127.0.0.1:4321",
		UserAgent:             "owner-portal-test",
		ClientFingerprintHash: "fingerprint-owner-bootstrap-recovered",
		IdempotencyKey:        "owner-signup-idempotency-recovered",
	}); err != nil {
		t.Fatal(err)
	}
	if len(store.markRequests) != 1 {
		t.Fatalf("mark requests = %d, want 1", len(store.markRequests))
	}
	want := now.Add(5 * time.Minute)
	if got := store.markRequests[0].OTPExpiresAt; !got.Equal(want) {
		t.Fatalf("recovered OTP expiry = %s, want captured-clock expiry %s", got, want)
	}
}

func TestStartSignupReplayReusesPersistedOTPExpiry(t *testing.T) {
	now := time.Date(2026, 8, 10, 2, 0, 0, 0, time.UTC)
	persistedExpiry := now.Add(4*time.Minute + 123*time.Millisecond)
	store := &recordingSignupStore{attempt: SignupAttempt{
		ID:           uuid.MustParse("10000000-0000-4000-8000-000000000011"),
		InvitationID: uuid.MustParse("10000000-0000-4000-8000-000000000010"),
		State:        SignupStateOTPSent,
		Version:      2,
		CreatedAt:    now.Add(-time.Minute),
		ExpiresAt:    now.Add(5 * time.Minute),
		OTPExpiresAt: persistedExpiry,
	}}
	otp := &recordingOTPStarter{response: authstepup.OTPSendResponse{
		ProofFlowRef:      "proof-flow-owner-bootstrap-replay",
		DeliveryHint:      "if_allowed",
		ExpiresInSeconds:  240,
		RetryAfterSeconds: 30,
	}}
	service, err := NewSignupService(
		store,
		bytes.Repeat([]byte{0x41}, sha256.Size),
		otp,
	)
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time { return now }
	secret := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{0x52}, sha256.Size))
	if _, err := service.StartSignup(context.Background(), StartSignupRequest{
		InviteSecret:          secret,
		OwnerPhoneE164:        "+919876543210",
		ClientSurface:         "owner_portal",
		RequestID:             "10000000-0000-4000-8000-000000000098",
		RemoteAddr:            "127.0.0.1:4321",
		UserAgent:             "owner-portal-test",
		ClientFingerprintHash: "fingerprint-owner-bootstrap-replay",
		IdempotencyKey:        "owner-signup-idempotency-replay",
	}); err != nil {
		t.Fatal(err)
	}
	if len(store.markRequests) != 1 {
		t.Fatalf("mark requests = %d, want 1", len(store.markRequests))
	}
	if got := store.markRequests[0].OTPExpiresAt; !got.Equal(persistedExpiry) {
		t.Fatalf("replayed OTP expiry = %s, want persisted expiry %s", got, persistedExpiry)
	}
}

func TestStartSignupHidesInviteAndPhoneMismatchAndFailsClosedOnProviderError(t *testing.T) {
	store := &recordingSignupStore{prepareErr: ErrInviteUnavailable}
	otp := &recordingOTPStarter{}
	service, err := NewSignupService(
		store,
		bytes.Repeat([]byte{0x41}, sha256.Size),
		otp,
	)
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time {
		return time.Date(2026, 8, 10, 2, 0, 0, 0, time.UTC)
	}
	secret := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{0x52}, sha256.Size))
	request := StartSignupRequest{
		InviteSecret:   secret,
		OwnerPhoneE164: "+919876543210",
		ClientSurface:  "owner_portal",
		RequestID:      "owner-signup-start-002",
		IdempotencyKey: "owner-signup-idempotency-002",
	}
	if _, err := service.StartSignup(
		context.Background(),
		request,
	); !errors.Is(err, ErrInviteUnavailable) {
		t.Fatalf("mismatched invite error = %v", err)
	}
	if len(otp.requests) != 0 {
		t.Fatal("OTP dispatch was attempted before invite and phone binding")
	}

	store.prepareErr = nil
	store.attempt = SignupAttempt{}
	otp.err = errors.New("provider unavailable")
	if _, err := service.StartSignup(
		context.Background(),
		request,
	); !errors.Is(err, ErrSignupUnavailable) {
		t.Fatalf("provider failure = %v", err)
	}
}

func TestVerifySignupOTPRequiresBoundAttemptAndPersistsOnlyDigests(t *testing.T) {
	store := &recordingSignupCompletionStore{}
	starter := &recordingOTPStarter{}
	verifier := &recordingOTPVerifier{}
	service, err := NewSignupCompletionService(
		store,
		bytes.Repeat([]byte{0x41}, sha256.Size),
		starter,
		verifier,
	)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 10, 3, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }
	service.newID = func() uuid.UUID {
		return uuid.MustParse("10000000-0000-4000-8000-000000000021")
	}
	secret := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{0x52}, sha256.Size))
	request := VerifySignupOTPRequest{
		InviteSecret:    secret,
		OwnerPhoneE164:  "+91 98765-43210",
		SignupAttemptID: "10000000-0000-4000-8000-000000000011",
		OTPChallengeID:  "proof-flow-owner-bootstrap-001",
		OTPCode:         "123456",
		ClientSurface:   "owner_portal",
		RequestID:       "owner-signup-complete-001",
		IdempotencyKey:  "owner-signup-complete-idempotency-001",
	}
	result, err := service.VerifySignupOTP(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if result.SignupAttemptID != request.SignupAttemptID ||
		result.OTPChallengeID != request.OTPChallengeID ||
		result.State != SignupStateOTPVerified {
		t.Fatalf("verification result = %#v", result)
	}
	if len(verifier.challenges) != 1 ||
		verifier.challenges[0] != request.OTPChallengeID ||
		len(verifier.phones) != 1 || verifier.phones[0] != "+919876543210" ||
		len(verifier.codes) != 1 || verifier.codes[0] != request.OTPCode {
		t.Fatalf(
			"provider inputs challenges=%v phones=%v codes=%v",
			verifier.challenges,
			verifier.phones,
			verifier.codes,
		)
	}
	if len(store.prepareVerificationRequests) != 1 || len(store.verifiedRequests) != 1 {
		t.Fatalf(
			"store calls prepare=%d verified=%d",
			len(store.prepareVerificationRequests),
			len(store.verifiedRequests),
		)
	}
	prepared := store.prepareVerificationRequests[0]
	if prepared.InvitationDigest != sha256.Sum256([]byte(secret)) ||
		prepared.IdempotencyKeyHash != sha256.Sum256([]byte(request.IdempotencyKey)) ||
		prepared.Claim.PhoneHMAC == ([sha256.Size]byte{}) ||
		prepared.Claim.ProofFlowHash == ([sha256.Size]byte{}) {
		t.Fatalf("verification authority was not bound as digests: %#v", prepared)
	}
	if strings.Contains(string(prepared.Claim.PhoneHMAC[:]), request.OwnerPhoneE164) ||
		strings.Contains(string(prepared.Claim.ProofFlowHash[:]), request.OTPChallengeID) {
		t.Fatal("raw phone or proof reference reached persistence")
	}

	replayed, err := service.VerifySignupOTP(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if replayed != result {
		t.Fatalf("replay = %#v, want %#v", replayed, result)
	}
	if len(verifier.codes) != 1 {
		t.Fatal("verified replay called MSG91 again")
	}
}

func TestVerifySignupOTPRecordsBoundedFailureAndDoesNotPersistProviderUnavailable(t *testing.T) {
	store := &recordingSignupCompletionStore{}
	verifier := &recordingOTPVerifier{err: authstepup.ErrMSG91OTPInvalid}
	service, err := NewSignupCompletionService(
		store,
		bytes.Repeat([]byte{0x41}, sha256.Size),
		&recordingOTPStarter{},
		verifier,
	)
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time {
		return time.Date(2026, 8, 10, 3, 0, 0, 0, time.UTC)
	}
	service.newID = func() uuid.UUID {
		return uuid.MustParse("10000000-0000-4000-8000-000000000022")
	}
	request := VerifySignupOTPRequest{
		InviteSecret:    base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{0x52}, sha256.Size)),
		OwnerPhoneE164:  "98765 43210",
		SignupAttemptID: "10000000-0000-4000-8000-000000000011",
		OTPChallengeID:  "proof-flow-owner-bootstrap-001",
		OTPCode:         "123456",
		ClientSurface:   "owner_portal",
		RequestID:       "owner-signup-complete-002",
		IdempotencyKey:  "owner-signup-complete-idempotency-002",
	}
	if _, err := service.VerifySignupOTP(context.Background(), request); !errors.Is(err, ErrSignupOTPInvalid) {
		t.Fatalf("invalid OTP error = %v", err)
	}
	if len(store.failureRequests) != 1 || store.failureRequests[0].ReasonCode != "otp_wrong" {
		t.Fatalf("failure receipts = %#v", store.failureRequests)
	}

	store.claim = SignupOTPVerificationClaim{}
	store.failureRequests = nil
	verifier.err = authstepup.ErrMSG91Unavailable
	if _, err := service.VerifySignupOTP(context.Background(), request); !errors.Is(err, ErrSignupUnavailable) {
		t.Fatalf("provider unavailable error = %v", err)
	}
	if len(store.failureRequests) != 0 {
		t.Fatal("provider outage consumed an OTP attempt")
	}
}

func TestCompleteSignupCommitsDeterministicOwnerTenantAndStoreAfterVerification(t *testing.T) {
	store := &recordingSignupCompletionStore{}
	identity := &recordingIdentityProvisioner{
		result: InitialOwnerIdentity{
			KratosIdentityID: "10000000-0000-4000-8000-000000000099",
		},
	}
	service, err := NewSignupCompletionService(
		store,
		bytes.Repeat([]byte{0x41}, sha256.Size),
		&recordingOTPStarter{},
		&recordingOTPVerifier{},
		identity,
	)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 10, 3, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }
	service.newID = func() uuid.UUID {
		return uuid.MustParse("10000000-0000-4000-8000-000000000021")
	}
	request := CompleteSignupRequest{VerifySignupOTPRequest: VerifySignupOTPRequest{
		InviteSecret:    base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{0x52}, sha256.Size)),
		OwnerPhoneE164:  "98765 43210",
		SignupAttemptID: "10000000-0000-4000-8000-000000000011",
		OTPChallengeID:  "proof-flow-owner-bootstrap-001",
		OTPCode:         "123456",
		ClientSurface:   "owner_portal",
		RequestID:       "owner-signup-complete-003",
		IdempotencyKey:  "owner-signup-complete-idempotency-003",
	}}

	result, err := service.CompleteSignup(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if result.State != SignupStateBootstrapped ||
		result.SignupAttemptID != request.SignupAttemptID ||
		len(identity.requests) != 1 ||
		len(identity.activationRequests) != 1 ||
		len(store.reservationRequests) != 1 ||
		len(store.bootstrapRequests) != 1 {
		t.Fatalf("result=%#v identity=%#v bootstrap=%#v", result, identity.requests, store.bootstrapRequests)
	}
	identityRequest := identity.requests[0]
	bootstrapRequest := store.bootstrapRequests[0]
	if identityRequest.OwnerPhoneE164 != "+919876543210" ||
		identityRequest.OwnerActorID != result.OwnerActorID ||
		identityRequest.TenantID != result.TenantID ||
		identityRequest.StoreID != result.StoreID ||
		bootstrapRequest.KratosIdentityHash == ([sha256.Size]byte{}) {
		t.Fatalf("identity request=%#v bootstrap=%#v", identityRequest, bootstrapRequest)
	}

	store.bootstrapErr = errors.New("database commit unavailable")
	if _, err := service.CompleteSignup(context.Background(), request); err == nil {
		t.Fatal("database commit failure was accepted")
	}
	if len(identity.requests) != 2 || len(identity.activationRequests) != 1 {
		t.Fatalf(
			"commit failure identity_calls=%d activation_calls=%d",
			len(identity.requests),
			len(identity.activationRequests),
		)
	}
}
