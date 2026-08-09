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
	"github.com/zapna/core/internal/authstepup"
)

const (
	InviteStatePending = "pending"
	ProvisionerActorID = "service:owner-invite-provisioner"
	ProvisionAction    = "owner.invite.provision"
	MinimumInviteTTL   = 15 * time.Minute
	MaximumInviteTTL   = 72 * time.Hour
)

var (
	ErrInviteAlreadyExists = errors.New("initial owner invite already exists")
	ErrInviteNotFound      = errors.New("initial owner invite not found")
	ErrInvalidProvisioning = errors.New("invalid initial owner invite provisioning request")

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

type SecretSink func(ProvisionResult) error

type Service struct {
	store       InvitationStore
	normalizer  authstepup.IndiaPhoneNormalizer
	phoneHasher authstepup.PhoneHasher
	now         func() time.Time
	newID       func() uuid.UUID
	newSecret   func() ([]byte, error)
}

func NewService(store InvitationStore, phoneHMACKey []byte) (*Service, error) {
	if store == nil || len(phoneHMACKey) < sha256.Size {
		return nil, ErrInvalidProvisioning
	}
	return &Service{
		store:       store,
		normalizer:  authstepup.NewIndiaPhoneNormalizer(),
		phoneHasher: authstepup.NewPhoneHasher(phoneHMACKey),
		now:         time.Now,
		newID:       uuid.New,
		newSecret:   randomInviteSecret,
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

func randomInviteSecret() ([]byte, error) {
	value := make([]byte, sha256.Size)
	if _, err := rand.Read(value); err != nil {
		return nil, err
	}
	return value, nil
}
