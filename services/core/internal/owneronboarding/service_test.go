package owneronboarding

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

type recordingInvitationStore struct {
	invitations []Invitation
	err         error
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
