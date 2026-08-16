package owneronboarding

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/idempotency"
)

const (
	InviteStatePending      = "pending"
	SignupStatePrepared     = "prepared"
	SignupStateOTPSent      = "otp_sent"
	SignupStateOTPVerified  = "otp_verified"
	SignupStateBootstrapped = "bootstrapped"
	ProvisionerActorID      = "service:owner-invite-provisioner"
	OnboardingActorID       = "service:owner-onboarding"
	ProvisionAction         = "owner.invite.provision"
	SignupStartAction       = "owner.signup.start"
	SignupCompleteAction    = "owner.signup.complete"
	MinimumInviteTTL        = 15 * time.Minute
	MaximumInviteTTL        = 72 * time.Hour
)

var (
	ErrInviteAlreadyExists = errors.New("initial owner invite already exists")
	ErrInviteNotFound      = errors.New("initial owner invite not found")
	ErrInviteUnavailable   = errors.New("initial owner invite unavailable")
	ErrSignupUnavailable   = errors.New("initial owner signup unavailable")
	ErrSignupOTPInvalid    = errors.New("initial owner signup OTP invalid")
	ErrSignupOTPExpired    = errors.New("initial owner signup OTP expired")
	ErrSignupOTPAttempts   = errors.New("initial owner signup OTP attempts exhausted")
	ErrSignupIdentity      = errors.New("initial owner signup identity unavailable")
	ErrInvalidProvisioning = errors.New("invalid initial owner invite provisioning request")
	ErrInvalidSignupStart  = errors.New("invalid initial owner signup start request")

	safeReferencePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{2,63}$`)
)

type Invitation struct {
	ID               uuid.UUID
	SupermarketRef   string
	StoreName        string
	PhoneHMAC        [sha256.Size]byte
	InvitationDigest [sha256.Size]byte
	State            string
	Version          int64
	CreatedByActorID string
	RequestID        string
	CreatedAt        time.Time
	ExpiresAt        time.Time
}

type ProvisionRequest struct {
	SupermarketRef   string
	StoreName        string
	OwnerPhoneE164   string
	CreatedByActorID string
	RequestID        string
	ExpiresAt        time.Time
	ExpiresIn        time.Duration
}

type ProvisionResult struct {
	InvitationID    string
	InviteSecret    string
	PhoneBindingRef string
	State           string
	ExpiresAt       time.Time
}

type InvitationStatus struct {
	InvitationID    string
	PhoneBindingRef string
	State           string
	Version         int64
	ExpiresAt       time.Time
}

type InvitationStore interface {
	CreatePending(context.Context, Invitation) error
	GetStatus(context.Context, uuid.UUID, string) (InvitationStatus, error)
}

type SignupAttempt struct {
	ID                 uuid.UUID
	InvitationID       uuid.UUID
	PhoneHMAC          [sha256.Size]byte
	IdempotencyKeyHash [sha256.Size]byte
	ProofFlowHash      [sha256.Size]byte
	State              string
	Version            int64
	CreatedAt          time.Time
	ExpiresAt          time.Time
	OTPExpiresAt       time.Time
}

type PrepareSignupAttemptRequest struct {
	Attempt             SignupAttempt
	InvitationDigest    [sha256.Size]byte
	ExpectedInviteState string
	RequestID           string
}

type MarkSignupOTPSentRequest struct {
	AttemptID       uuid.UUID
	ExpectedVersion int64
	ProofFlowHash   [sha256.Size]byte
	OTPExpiresAt    time.Time
	RequestID       string
}

type SignupStore interface {
	PrepareSignupAttempt(context.Context, PrepareSignupAttemptRequest) (SignupAttempt, error)
	MarkSignupOTPSent(context.Context, MarkSignupOTPSentRequest) error
}

type SignupOTPVerificationClaim struct {
	ID              uuid.UUID
	SignupAttemptID uuid.UUID
	ProofFlowHash   [sha256.Size]byte
	PhoneHMAC       [sha256.Size]byte
	CreatedAt       time.Time
	ExpiresAt       time.Time
	AlreadyVerified bool
}

type PrepareSignupOTPVerificationRequest struct {
	Claim               SignupOTPVerificationClaim
	InvitationDigest    [sha256.Size]byte
	IdempotencyKeyHash  [sha256.Size]byte
	ExpectedSignupState string
	RequestID           string
}

type RecordSignupOTPVerificationRequest struct {
	ClaimID         uuid.UUID
	SignupAttemptID uuid.UUID
	ProofFlowHash   [sha256.Size]byte
	PhoneHMAC       [sha256.Size]byte
	RequestID       string
	RecordedAt      time.Time
	SecurityEvent   audit.SecurityEvent
}

type RecordSignupOTPFailureRequest struct {
	ClaimID         uuid.UUID
	SignupAttemptID uuid.UUID
	ReasonCode      string
	RequestID       string
	RecordedAt      time.Time
	SecurityEvent   audit.SecurityEvent
}

type SignupOTPVerificationStore interface {
	PrepareSignupOTPVerification(context.Context, PrepareSignupOTPVerificationRequest) (SignupOTPVerificationClaim, error)
	RecordSignupOTPVerified(context.Context, RecordSignupOTPVerificationRequest) error
	RecordSignupOTPFailure(context.Context, RecordSignupOTPFailureRequest) error
}

type SignupVerificationStore interface {
	InvitationStore
	SignupStore
	SignupOTPVerificationStore
}

type SignupCompletionStore interface {
	SignupVerificationStore
	ReserveInitialOwnerBootstrap(context.Context, ReserveInitialOwnerBootstrapRequest) (InitialOwnerBootstrapReservation, error)
	CommitInitialOwnerBootstrap(context.Context, CommitInitialOwnerBootstrapRequest) (InitialOwnerBootstrap, error)
}

type OTPStarter interface {
	SendOTP(context.Context, authstepup.OTPSendRequest) (authstepup.OTPSendResponse, error)
}

type OTPVerifier interface {
	VerifyOTP(context.Context, string, string, string) error
}

type InitialOwnerIdentity struct {
	KratosIdentityID string
}

type InitialOwnerIdentityRequest struct {
	OwnerPhoneE164  string
	SignupAttemptID string
	OwnerActorID    string
	TenantID        string
	StoreID         string
}

type InitialOwnerIdentityProvisioner interface {
	ProvisionInitialOwnerIdentity(context.Context, InitialOwnerIdentityRequest) (InitialOwnerIdentity, error)
	ActivateInitialOwnerIdentity(context.Context, InitialOwnerIdentity, InitialOwnerIdentityRequest) error
}

type StartSignupRequest struct {
	InviteSecret          string
	OwnerPhoneE164        string
	ClientSurface         string
	RequestID             string
	RemoteAddr            string
	UserAgent             string
	ClientFingerprintHash string
	IdempotencyKey        string
}

type StartSignupResult struct {
	SignupAttemptID string
	OTPChallengeID  string
	DeliveryHint    string
	ExpiresIn       int
	RetryAfter      int
	State           string
}

type VerifySignupOTPRequest struct {
	InviteSecret    string
	OwnerPhoneE164  string
	SignupAttemptID string
	OTPChallengeID  string
	OTPCode         string
	ClientSurface   string
	RequestID       string
	IdempotencyKey  string
}

type VerifySignupOTPResult struct {
	SignupAttemptID string
	OTPChallengeID  string
	State           string
}

type InitialOwnerBootstrap struct {
	SignupAttemptID string
	OwnerActorID    string
	TenantID        string
	StoreID         string
	State           string
}

type InitialOwnerBootstrapReservation struct {
	SignupAttemptID string
	OwnerActorID    string
	TenantID        string
	StoreID         string
	State           string
}

type ReserveInitialOwnerBootstrapRequest struct {
	SignupAttemptID uuid.UUID
	RequestID       string
}

type CommitInitialOwnerBootstrapRequest struct {
	SignupAttemptID    uuid.UUID
	KratosIdentityHash [sha256.Size]byte
	RequestID          string
}

type CompleteSignupRequest struct {
	VerifySignupOTPRequest
}

type CompleteSignupResult struct {
	SignupAttemptID string
	OwnerActorID    string
	TenantID        string
	StoreID         string
	State           string
}

type SecretSink func(ProvisionResult) error

type Service struct {
	store               InvitationStore
	signupStore         SignupStore
	otpStarter          OTPStarter
	otpVerifier         OTPVerifier
	verificationStore   SignupOTPVerificationStore
	completionStore     SignupCompletionStore
	identityProvisioner InitialOwnerIdentityProvisioner
	normalizer          authstepup.IndiaPhoneNormalizer
	phoneHasher         authstepup.PhoneHasher
	refHasher           authstepup.ReferenceHasher
	now                 func() time.Time
	newID               func() uuid.UUID
	newSecret           func() ([]byte, error)
	newEventID          func() string
}

func NewSignupCompletionService(
	store SignupCompletionStore,
	phoneHMACKey []byte,
	otpStarter OTPStarter,
	otpVerifier OTPVerifier,
	identityProvisioners ...InitialOwnerIdentityProvisioner,
) (*Service, error) {
	if store == nil || otpVerifier == nil {
		return nil, ErrSignupUnavailable
	}
	service, err := NewSignupService(store, phoneHMACKey, otpStarter)
	if err != nil {
		return nil, err
	}
	service.verificationStore = store
	service.completionStore = store
	service.otpVerifier = otpVerifier
	if len(identityProvisioners) == 1 && identityProvisioners[0] != nil {
		service.identityProvisioner = identityProvisioners[0]
	} else if len(identityProvisioners) > 0 {
		return nil, ErrSignupUnavailable
	}
	return service, nil
}

func NewSignupService(store SignupStore, phoneHMACKey []byte, otpStarter OTPStarter) (*Service, error) {
	invitationStore, ok := store.(InvitationStore)
	if !ok || otpStarter == nil {
		return nil, ErrSignupUnavailable
	}
	service, err := NewService(invitationStore, phoneHMACKey)
	if err != nil {
		return nil, err
	}
	service.signupStore = store
	service.otpStarter = otpStarter
	return service, nil
}

func NewService(store InvitationStore, phoneHMACKey []byte) (*Service, error) {
	if store == nil || len(phoneHMACKey) < sha256.Size {
		return nil, ErrInvalidProvisioning
	}
	referenceHasher, err := authstepup.NewReferenceHasher(phoneHMACKey)
	if err != nil {
		return nil, ErrInvalidProvisioning
	}
	return &Service{
		store:       store,
		normalizer:  authstepup.NewIndiaPhoneNormalizer(),
		phoneHasher: authstepup.NewPhoneHasher(phoneHMACKey),
		refHasher:   referenceHasher,
		now:         time.Now,
		newID:       uuid.New,
		newSecret:   randomInviteSecret,
		newEventID:  uuid.NewString,
	}, nil
}

func (s *Service) Provision(ctx context.Context, request ProvisionRequest) (ProvisionResult, error) {
	return s.ProvisionTo(ctx, request, nil)
}

// ProvisionTo writes the one-time secret to its caller-owned secure sink before
// making the invitation durable. This ordering prevents an active invitation
// from becoming unusable because its only secret could not be stored.
func (s *Service) ProvisionTo(
	ctx context.Context,
	request ProvisionRequest,
	secretSink SecretSink,
) (ProvisionResult, error) {
	if s == nil || s.store == nil || s.now == nil || s.newID == nil || s.newSecret == nil {
		return ProvisionResult{}, ErrInvalidProvisioning
	}

	now := s.now().UTC().Truncate(time.Microsecond)
	request.SupermarketRef = strings.TrimSpace(request.SupermarketRef)
	request.StoreName = strings.TrimSpace(request.StoreName)
	request.CreatedByActorID = strings.TrimSpace(request.CreatedByActorID)
	request.RequestID = strings.TrimSpace(request.RequestID)
	if request.ExpiresIn != 0 {
		if !request.ExpiresAt.IsZero() {
			return ProvisionResult{}, ErrInvalidProvisioning
		}
		request.ExpiresAt = now.Add(request.ExpiresIn)
	} else {
		request.ExpiresAt = request.ExpiresAt.UTC().Truncate(time.Microsecond)
	}
	if err := validateProvisionRequest(request, now); err != nil {
		return ProvisionResult{}, err
	}

	phone, err := s.normalizer.Normalize(request.OwnerPhoneE164)
	if err != nil {
		return ProvisionResult{}, ErrInvalidProvisioning
	}
	phoneDigest, err := s.phoneHasher.HMAC(phone)
	if err != nil || len(phoneDigest) != sha256.Size {
		return ProvisionResult{}, fmt.Errorf("hash owner phone: %w", err)
	}

	secretBytes, err := s.newSecret()
	if err != nil || len(secretBytes) != sha256.Size {
		return ProvisionResult{}, errors.New("generate initial owner invite")
	}
	secret := base64.RawURLEncoding.EncodeToString(secretBytes)
	invitationDigest := sha256.Sum256([]byte(secret))
	var phoneHMAC [sha256.Size]byte
	copy(phoneHMAC[:], phoneDigest)

	invitation := Invitation{
		ID:               s.newID(),
		SupermarketRef:   request.SupermarketRef,
		StoreName:        request.StoreName,
		PhoneHMAC:        phoneHMAC,
		InvitationDigest: invitationDigest,
		State:            InviteStatePending,
		Version:          1,
		CreatedByActorID: request.CreatedByActorID,
		RequestID:        request.RequestID,
		CreatedAt:        now,
		ExpiresAt:        request.ExpiresAt,
	}
	if invitation.ID == uuid.Nil {
		return ProvisionResult{}, errors.New("generate initial owner invite identifier")
	}
	result := ProvisionResult{
		InvitationID:    invitation.ID.String(),
		InviteSecret:    secret,
		PhoneBindingRef: hex.EncodeToString(phoneHMAC[:]),
		State:           invitation.State,
		ExpiresAt:       invitation.ExpiresAt,
	}
	if secretSink != nil {
		if err := secretSink(result); err != nil {
			return ProvisionResult{}, errors.New("store initial owner invite secret")
		}
	}
	if err := s.store.CreatePending(ctx, invitation); err != nil {
		return ProvisionResult{}, err
	}
	return result, nil
}

func (s *Service) Status(
	ctx context.Context,
	invitationID string,
	createdByActorID string,
	requestID string,
) (InvitationStatus, error) {
	if s == nil || s.store == nil ||
		strings.TrimSpace(createdByActorID) != ProvisionerActorID ||
		!safeOperatorReference(strings.TrimSpace(requestID)) {
		return InvitationStatus{}, ErrInvalidProvisioning
	}
	id, err := uuid.Parse(strings.TrimSpace(invitationID))
	if err != nil || id == uuid.Nil {
		return InvitationStatus{}, ErrInvalidProvisioning
	}
	return s.store.GetStatus(ctx, id, strings.TrimSpace(requestID))
}

func (s *Service) StartSignup(ctx context.Context, request StartSignupRequest) (StartSignupResult, error) {
	if s == nil || s.signupStore == nil || s.otpStarter == nil ||
		s.now == nil || s.newID == nil {
		return StartSignupResult{}, ErrSignupUnavailable
	}
	request.InviteSecret = strings.TrimSpace(request.InviteSecret)
	request.OwnerPhoneE164 = strings.TrimSpace(request.OwnerPhoneE164)
	request.ClientSurface = strings.TrimSpace(request.ClientSurface)
	request.RequestID = strings.TrimSpace(request.RequestID)
	request.IdempotencyKey = strings.TrimSpace(request.IdempotencyKey)
	if !safeInviteSecret(request.InviteSecret) ||
		request.ClientSurface != "owner_portal" ||
		!safeOperatorReference(request.RequestID) ||
		idempotency.ValidateKey(request.IdempotencyKey) != nil {
		return StartSignupResult{}, ErrInvalidSignupStart
	}

	phone, err := s.normalizer.Normalize(request.OwnerPhoneE164)
	if err != nil {
		return StartSignupResult{}, ErrInviteUnavailable
	}
	phoneDigest, err := s.phoneHasher.HMAC(phone)
	if err != nil || len(phoneDigest) != sha256.Size {
		return StartSignupResult{}, ErrSignupUnavailable
	}
	var phoneHMAC [sha256.Size]byte
	copy(phoneHMAC[:], phoneDigest)
	invitationDigest := sha256.Sum256([]byte(request.InviteSecret))
	idempotencyHash := sha256.Sum256([]byte(request.IdempotencyKey))
	now := s.now().UTC().Truncate(time.Microsecond)
	attempt := SignupAttempt{
		ID:                 s.newID(),
		PhoneHMAC:          phoneHMAC,
		IdempotencyKeyHash: idempotencyHash,
		State:              SignupStatePrepared,
		Version:            1,
		CreatedAt:          now,
		ExpiresAt:          now.Add(time.Duration(authstepup.DefaultOTPExpiresInSeconds) * time.Second),
	}
	if attempt.ID == uuid.Nil {
		return StartSignupResult{}, ErrSignupUnavailable
	}
	attempt, err = s.signupStore.PrepareSignupAttempt(ctx, PrepareSignupAttemptRequest{
		Attempt:             attempt,
		InvitationDigest:    invitationDigest,
		ExpectedInviteState: InviteStatePending,
		RequestID:           request.RequestID,
	})
	if err != nil {
		if errors.Is(err, ErrInviteUnavailable) {
			return StartSignupResult{}, ErrInviteUnavailable
		}
		return StartSignupResult{}, ErrSignupUnavailable
	}
	if attempt.State != SignupStatePrepared && attempt.State != SignupStateOTPSent {
		return StartSignupResult{}, ErrSignupUnavailable
	}

	otp, err := s.otpStarter.SendOTP(ctx, authstepup.OTPSendRequest{
		PhoneE164:             phone.E164,
		Purpose:               authstepup.ProofPurposeInitialOwnerSignup,
		TenantHint:            attempt.ID.String(),
		RegisterIfMissing:     true,
		ClientSurface:         request.ClientSurface,
		RequestID:             request.RequestID,
		RemoteAddr:            request.RemoteAddr,
		UserAgent:             request.UserAgent,
		ClientFingerprintHash: request.ClientFingerprintHash,
		IdempotencyKey:        request.IdempotencyKey,
	})
	if err != nil {
		return StartSignupResult{}, ErrSignupUnavailable
	}
	if !safeOpaqueReference(otp.ProofFlowRef) ||
		otp.ExpiresInSeconds <= 0 ||
		otp.ExpiresInSeconds > authstepup.DefaultOTPExpiresInSeconds {
		return StartSignupResult{}, ErrSignupUnavailable
	}
	proofFlowDigest, err := s.refHasher.ProofFlowRefDigest(otp.ProofFlowRef)
	if err != nil || len(proofFlowDigest) != sha256.Size {
		return StartSignupResult{}, ErrSignupUnavailable
	}
	var proofFlowHash [sha256.Size]byte
	copy(proofFlowHash[:], proofFlowDigest)
	var otpExpiresAt time.Time
	if attempt.State == SignupStateOTPSent {
		otpExpiresAt = attempt.OTPExpiresAt.UTC()
		if otpExpiresAt.IsZero() || otpExpiresAt.After(attempt.ExpiresAt) {
			return StartSignupResult{}, ErrSignupUnavailable
		}
	} else {
		otpExpiresAt = now.
			Add(time.Duration(otp.ExpiresInSeconds) * time.Second).
			UTC()
		if otpExpiresAt.After(attempt.ExpiresAt) {
			otpExpiresAt = attempt.ExpiresAt
		}
	}
	if !otpExpiresAt.After(now) {
		return StartSignupResult{}, ErrSignupUnavailable
	}
	expectedPreparedVersion := attempt.Version
	if attempt.State == SignupStateOTPSent {
		expectedPreparedVersion--
	}
	if err := s.signupStore.MarkSignupOTPSent(ctx, MarkSignupOTPSentRequest{
		AttemptID:       attempt.ID,
		ExpectedVersion: expectedPreparedVersion,
		ProofFlowHash:   proofFlowHash,
		OTPExpiresAt:    otpExpiresAt,
		RequestID:       request.RequestID,
	}); err != nil {
		return StartSignupResult{}, ErrSignupUnavailable
	}
	remainingSeconds := int(otpExpiresAt.Sub(now) / time.Second)
	return StartSignupResult{
		SignupAttemptID: attempt.ID.String(),
		OTPChallengeID:  otp.ProofFlowRef,
		DeliveryHint:    otp.DeliveryHint,
		ExpiresIn:       remainingSeconds,
		RetryAfter:      otp.RetryAfterSeconds,
		State:           SignupStateOTPSent,
	}, nil
}

func (s *Service) VerifySignupOTP(
	ctx context.Context,
	request VerifySignupOTPRequest,
) (VerifySignupOTPResult, error) {
	if s == nil || s.verificationStore == nil || s.otpVerifier == nil ||
		s.now == nil || s.newID == nil {
		return VerifySignupOTPResult{}, ErrSignupUnavailable
	}
	request.InviteSecret = strings.TrimSpace(request.InviteSecret)
	request.OwnerPhoneE164 = strings.TrimSpace(request.OwnerPhoneE164)
	request.SignupAttemptID = strings.TrimSpace(request.SignupAttemptID)
	request.OTPChallengeID = strings.TrimSpace(request.OTPChallengeID)
	request.OTPCode = strings.TrimSpace(request.OTPCode)
	request.ClientSurface = strings.TrimSpace(request.ClientSurface)
	request.RequestID = strings.TrimSpace(request.RequestID)
	request.IdempotencyKey = strings.TrimSpace(request.IdempotencyKey)
	attemptID, err := uuid.Parse(request.SignupAttemptID)
	if !safeInviteSecret(request.InviteSecret) ||
		err != nil || attemptID == uuid.Nil ||
		!safeOpaqueReference(request.OTPChallengeID) ||
		!safeOTPCode(request.OTPCode) ||
		request.ClientSurface != "owner_portal" ||
		!safeOperatorReference(request.RequestID) ||
		idempotency.ValidateKey(request.IdempotencyKey) != nil {
		return VerifySignupOTPResult{}, ErrInvalidSignupStart
	}
	phone, err := s.normalizer.Normalize(request.OwnerPhoneE164)
	if err != nil {
		return VerifySignupOTPResult{}, ErrInviteUnavailable
	}
	phoneDigest, err := s.phoneHasher.HMAC(phone)
	if err != nil || len(phoneDigest) != sha256.Size {
		return VerifySignupOTPResult{}, ErrSignupUnavailable
	}
	proofDigest, err := s.refHasher.ProofFlowRefDigest(request.OTPChallengeID)
	if err != nil || len(proofDigest) != sha256.Size {
		return VerifySignupOTPResult{}, ErrSignupUnavailable
	}
	var phoneHMAC [sha256.Size]byte
	var proofFlowHash [sha256.Size]byte
	copy(phoneHMAC[:], phoneDigest)
	copy(proofFlowHash[:], proofDigest)
	now := s.now().UTC().Truncate(time.Microsecond)
	claimID := s.newID()
	if claimID == uuid.Nil {
		return VerifySignupOTPResult{}, ErrSignupUnavailable
	}
	claim, err := s.verificationStore.PrepareSignupOTPVerification(ctx, PrepareSignupOTPVerificationRequest{
		Claim: SignupOTPVerificationClaim{
			ID:              claimID,
			SignupAttemptID: attemptID,
			ProofFlowHash:   proofFlowHash,
			PhoneHMAC:       phoneHMAC,
			CreatedAt:       now,
			ExpiresAt:       now.Add(time.Duration(authstepup.DefaultOTPExpiresInSeconds) * time.Second),
		},
		InvitationDigest:    sha256.Sum256([]byte(request.InviteSecret)),
		IdempotencyKeyHash:  sha256.Sum256([]byte(request.IdempotencyKey)),
		ExpectedSignupState: SignupStateOTPSent,
		RequestID:           request.RequestID,
	})
	if err != nil {
		return VerifySignupOTPResult{}, normalizeSignupOTPStoreError(err)
	}
	if claim.AlreadyVerified {
		return VerifySignupOTPResult{
			SignupAttemptID: request.SignupAttemptID,
			OTPChallengeID:  request.OTPChallengeID,
			State:           SignupStateOTPVerified,
		}, nil
	}
	err = s.otpVerifier.VerifyOTP(
		ctx,
		request.OTPChallengeID,
		phone.E164,
		request.OTPCode,
	)
	if err != nil {
		reasonCode := ""
		publicErr := ErrSignupUnavailable
		switch {
		case errors.Is(err, authstepup.ErrMSG91OTPInvalid):
			reasonCode = "otp_wrong"
			publicErr = ErrSignupOTPInvalid
		case errors.Is(err, authstepup.ErrMSG91OTPExpired):
			reasonCode = "otp_expired"
			publicErr = ErrSignupOTPExpired
		}
		if reasonCode != "" {
			event, eventErr := s.signupOTPEvent(
				authstepup.EventAuthOTPFailed,
				claim,
				request.RequestID,
				"failed",
				reasonCode,
				now,
			)
			if eventErr != nil {
				return VerifySignupOTPResult{}, ErrSignupUnavailable
			}
			recordErr := s.verificationStore.RecordSignupOTPFailure(ctx, RecordSignupOTPFailureRequest{
				ClaimID:         claim.ID,
				SignupAttemptID: attemptID,
				ReasonCode:      reasonCode,
				RequestID:       request.RequestID,
				RecordedAt:      now,
				SecurityEvent:   event,
			})
			if recordErr != nil {
				return VerifySignupOTPResult{}, ErrSignupUnavailable
			}
		}
		return VerifySignupOTPResult{}, publicErr
	}
	event, err := s.signupOTPEvent(
		authstepup.EventAuthOTPVerified,
		claim,
		request.RequestID,
		"verified",
		"none",
		now,
	)
	if err != nil {
		return VerifySignupOTPResult{}, ErrSignupUnavailable
	}
	if err := s.verificationStore.RecordSignupOTPVerified(ctx, RecordSignupOTPVerificationRequest{
		ClaimID:         claim.ID,
		SignupAttemptID: attemptID,
		ProofFlowHash:   proofFlowHash,
		PhoneHMAC:       phoneHMAC,
		RequestID:       request.RequestID,
		RecordedAt:      now,
		SecurityEvent:   event,
	}); err != nil {
		return VerifySignupOTPResult{}, normalizeSignupOTPStoreError(err)
	}
	return VerifySignupOTPResult{
		SignupAttemptID: request.SignupAttemptID,
		OTPChallengeID:  request.OTPChallengeID,
		State:           SignupStateOTPVerified,
	}, nil
}

func (s *Service) CompleteSignup(
	ctx context.Context,
	request CompleteSignupRequest,
) (CompleteSignupResult, error) {
	if s == nil || s.completionStore == nil || s.identityProvisioner == nil {
		return CompleteSignupResult{}, ErrSignupUnavailable
	}
	verified, err := s.VerifySignupOTP(ctx, request.VerifySignupOTPRequest)
	if err != nil {
		return CompleteSignupResult{}, err
	}
	attemptID, err := uuid.Parse(verified.SignupAttemptID)
	if err != nil || attemptID == uuid.Nil {
		return CompleteSignupResult{}, ErrSignupUnavailable
	}
	reservation, err := s.completionStore.ReserveInitialOwnerBootstrap(ctx, ReserveInitialOwnerBootstrapRequest{
		SignupAttemptID: attemptID,
		RequestID:       strings.TrimSpace(request.RequestID),
	})
	if err != nil {
		return CompleteSignupResult{}, normalizeSignupOTPStoreError(err)
	}
	normalizedPhone, err := s.normalizer.Normalize(request.OwnerPhoneE164)
	if err != nil {
		return CompleteSignupResult{}, ErrInvalidSignupStart
	}
	identityRequest := InitialOwnerIdentityRequest{
		OwnerPhoneE164:  normalizedPhone.E164,
		SignupAttemptID: attemptID.String(),
		OwnerActorID:    reservation.OwnerActorID,
		TenantID:        reservation.TenantID,
		StoreID:         reservation.StoreID,
	}
	identity, err := s.identityProvisioner.ProvisionInitialOwnerIdentity(ctx, identityRequest)
	if err != nil || strings.TrimSpace(identity.KratosIdentityID) == "" {
		return CompleteSignupResult{}, ErrSignupIdentity
	}
	identityReference := s.refHasher.KratosIdentityHash(strings.TrimSpace(identity.KratosIdentityID))
	const identityHashPrefix = "hmac-sha256:"
	if !strings.HasPrefix(identityReference, identityHashPrefix) {
		return CompleteSignupResult{}, ErrSignupIdentity
	}
	identityDigest, err := hex.DecodeString(strings.TrimPrefix(identityReference, identityHashPrefix))
	if err != nil || len(identityDigest) != sha256.Size {
		return CompleteSignupResult{}, ErrSignupIdentity
	}
	var identityHash [sha256.Size]byte
	copy(identityHash[:], identityDigest)
	bootstrap, err := s.completionStore.CommitInitialOwnerBootstrap(ctx, CommitInitialOwnerBootstrapRequest{
		SignupAttemptID:    attemptID,
		KratosIdentityHash: identityHash,
		RequestID:          strings.TrimSpace(request.RequestID),
	})
	if err != nil {
		return CompleteSignupResult{}, normalizeSignupOTPStoreError(err)
	}
	if err := s.identityProvisioner.ActivateInitialOwnerIdentity(ctx, identity, identityRequest); err != nil {
		return CompleteSignupResult{}, ErrSignupIdentity
	}
	return CompleteSignupResult{
		SignupAttemptID: bootstrap.SignupAttemptID,
		OwnerActorID:    bootstrap.OwnerActorID,
		TenantID:        bootstrap.TenantID,
		StoreID:         bootstrap.StoreID,
		State:           bootstrap.State,
	}, nil
}

func (s *Service) signupOTPEvent(
	name authstepup.SecurityEventName,
	claim SignupOTPVerificationClaim,
	requestID string,
	result string,
	reasonCode string,
	now time.Time,
) (audit.SecurityEvent, error) {
	if s == nil || s.newEventID == nil {
		return audit.SecurityEvent{}, ErrSignupUnavailable
	}
	return authstepup.NewSecurityEvent(name, authstepup.SecurityEventInput{
		EventID:    s.newEventID(),
		PhoneHMAC:  claim.PhoneHMAC[:],
		RequestID:  requestID,
		Result:     result,
		ReasonCode: reasonCode,
		RiskLevel:  "low",
		CreatedAt:  now,
		Payload: map[string]any{
			"proof_flow_ref_hash_prefix": hex.EncodeToString(claim.ProofFlowHash[:6]),
			"purpose":                    string(authstepup.ProofPurposeInitialOwnerSignup),
			"actor_id":                   "unmapped",
			"session_id":                 "pending-bootstrap",
			"device_binding_id":          "pending-bootstrap",
		},
	})
}

func normalizeSignupOTPStoreError(err error) error {
	switch {
	case errors.Is(err, ErrInviteUnavailable):
		return ErrInviteUnavailable
	case errors.Is(err, ErrSignupOTPInvalid):
		return ErrSignupOTPInvalid
	case errors.Is(err, ErrSignupOTPExpired):
		return ErrSignupOTPExpired
	case errors.Is(err, ErrSignupOTPAttempts):
		return ErrSignupOTPAttempts
	default:
		return ErrSignupUnavailable
	}
}

func validateProvisionRequest(request ProvisionRequest, now time.Time) error {
	if !safeReferencePattern.MatchString(request.SupermarketRef) ||
		request.CreatedByActorID != ProvisionerActorID ||
		!safeOperatorReference(request.RequestID) ||
		len(request.StoreName) < 2 ||
		len(request.StoreName) > 120 ||
		strings.ContainsAny(request.StoreName, "\r\n\t") {
		return ErrInvalidProvisioning
	}
	ttl := request.ExpiresAt.Sub(now)
	if ttl < MinimumInviteTTL || ttl > MaximumInviteTTL {
		return ErrInvalidProvisioning
	}
	return nil
}

func safeOperatorReference(value string) bool {
	if value == "" || len(value) > 128 || strings.ContainsAny(value, "\r\n\t") {
		return false
	}
	return true
}

func safeInviteSecret(value string) bool {
	decoded, err := base64.RawURLEncoding.DecodeString(value)
	return err == nil && len(decoded) == sha256.Size
}

func safeOpaqueReference(value string) bool {
	value = strings.TrimSpace(value)
	return value != "" && len(value) <= 256 && !strings.ContainsAny(value, "\r\n\t")
}

func safeOTPCode(value string) bool {
	if len(value) < 4 || len(value) > 8 {
		return false
	}
	for _, character := range value {
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}

func randomInviteSecret() ([]byte, error) {
	value := make([]byte, sha256.Size)
	if _, err := rand.Read(value); err != nil {
		return nil, err
	}
	return value, nil
}
