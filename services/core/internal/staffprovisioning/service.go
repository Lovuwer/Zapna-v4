package staffprovisioning

import (
	"context"
	"crypto/sha256"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/idempotency"
)

type Role string

const (
	RoleOperator Role = "operator"
	RolePicker   Role = "picker"
	RoleRider    Role = "rider"

	StateActive = "active"
)

var (
	ErrInvalidRequest      = errors.New("staff provisioning request invalid")
	ErrIdentityUnavailable = errors.New("staff identity unavailable")
	ErrStoreUnavailable    = errors.New("staff provisioning store unavailable")
	ErrConflict            = errors.New("staff provisioning conflict")
)

var staffActorNamespace = uuid.MustParse("f03fdd42-a521-4e3f-9eb0-56191585a5a5")

type Request struct {
	TenantID       string
	StoreID        string
	OutletID       string
	Name           string
	Phone          string
	Role           Role
	IdempotencyKey string
	RequestID      string
}

type Result struct {
	ActorID  string
	TenantID string
	StoreID  string
	OutletID string
	Role     Role
	State    string
	Replayed bool
}

type IdentityRequest struct {
	ActorID     string
	TenantID    string
	StoreID     string
	OutletID    string
	Role        Role
	DisplayName string
	PhoneE164   string
}

type Identity struct {
	KratosIdentityID string
}

type IdentityProvisioner interface {
	Prepare(context.Context, IdentityRequest) (Identity, error)
	Activate(context.Context, Identity, IdentityRequest) error
}

type Mutation struct {
	ActorID              string
	TenantID             string
	StoreID              string
	OutletID             string
	Role                 Role
	KratosIdentityDigest []byte
	PhoneHMAC            []byte
	IdempotencyKeyHash   []byte
	RequestHash          []byte
	RequestID            string
}

type StoreResult struct {
	ActorID  string
	Replayed bool
}

type Store interface {
	Provision(context.Context, Mutation) (StoreResult, error)
}

type Service struct {
	store       Store
	identity    IdentityProvisioner
	normalizer  authstepup.IndiaPhoneNormalizer
	phoneHasher authstepup.PhoneHasher
	references  authstepup.ReferenceHasher
}

func NewService(
	store Store,
	identity IdentityProvisioner,
	phoneHMACKey []byte,
	references authstepup.ReferenceHasher,
) *Service {
	return &Service{
		store:       store,
		identity:    identity,
		normalizer:  authstepup.NewIndiaPhoneNormalizer(),
		phoneHasher: authstepup.NewPhoneHasher(phoneHMACKey),
		references:  references,
	}
}

func (s *Service) Provision(ctx context.Context, request Request) (Result, error) {
	if s == nil || s.store == nil || s.identity == nil || !s.references.Available() {
		return Result{}, ErrStoreUnavailable
	}
	tenantID, storeID, outletID, name, role, err := validateRequest(request)
	if err != nil {
		return Result{}, err
	}
	if err := idempotency.ValidateKey(strings.TrimSpace(request.IdempotencyKey)); err != nil {
		return Result{}, ErrInvalidRequest
	}
	phone, err := s.normalizer.Normalize(request.Phone)
	if err != nil {
		return Result{}, ErrInvalidRequest
	}
	phoneHMAC, err := s.phoneHasher.HMAC(phone)
	if err != nil {
		return Result{}, ErrStoreUnavailable
	}
	actorID := deriveStaffActorID(tenantID, role, phoneHMAC)
	identityRequest := IdentityRequest{
		ActorID: actorID, TenantID: tenantID, StoreID: storeID, OutletID: outletID,
		Role: role, DisplayName: name, PhoneE164: phone.E164,
	}
	identity, err := s.identity.Prepare(ctx, identityRequest)
	if err != nil {
		return Result{}, ErrIdentityUnavailable
	}
	identityDigest, err := s.references.KratosIdentityDigest(identity.KratosIdentityID)
	if err != nil {
		return Result{}, ErrIdentityUnavailable
	}
	keyHash := digestFields("zapna:v2-013:staff-idempotency:v1", strings.TrimSpace(request.IdempotencyKey))
	requestHash := digestFields(
		"zapna:v2-013:staff-request:v1",
		tenantID, storeID, outletID, string(role), name, actorID,
		string(phoneHMAC), string(identityDigest),
	)
	stored, err := s.store.Provision(ctx, Mutation{
		ActorID: actorID, TenantID: tenantID, StoreID: storeID, OutletID: outletID,
		Role: role, KratosIdentityDigest: identityDigest, PhoneHMAC: phoneHMAC,
		IdempotencyKeyHash: keyHash, RequestHash: requestHash,
		RequestID: strings.TrimSpace(request.RequestID),
	})
	if err != nil {
		return Result{}, err
	}
	if stored.ActorID != actorID {
		return Result{}, ErrStoreUnavailable
	}
	if err := s.identity.Activate(ctx, identity, identityRequest); err != nil {
		return Result{}, ErrIdentityUnavailable
	}
	return Result{
		ActorID: actorID, TenantID: tenantID, StoreID: storeID, OutletID: outletID,
		Role: role, State: StateActive, Replayed: stored.Replayed,
	}, nil
}

func validateRequest(request Request) (string, string, string, string, Role, error) {
	tenantID := strings.TrimSpace(request.TenantID)
	storeID := strings.TrimSpace(request.StoreID)
	outletID := strings.TrimSpace(request.OutletID)
	name := strings.TrimSpace(request.Name)
	role := Role(strings.TrimSpace(string(request.Role)))
	if uuid.Validate(tenantID) != nil || uuid.Validate(storeID) != nil ||
		uuid.Validate(outletID) != nil || len(name) < 2 || len(name) > 80 ||
		containsControl(name) || !validRole(role) {
		return "", "", "", "", "", ErrInvalidRequest
	}
	return tenantID, storeID, outletID, name, role, nil
}

func validRole(role Role) bool {
	return role == RoleOperator || role == RolePicker || role == RoleRider
}

func containsControl(value string) bool {
	for _, character := range value {
		if character < 0x20 || character == 0x7f {
			return true
		}
	}
	return false
}

func deriveStaffActorID(tenantID string, role Role, phoneHMAC []byte) string {
	material := append([]byte(tenantID+"\x00"+string(role)+"\x00"), phoneHMAC...)
	return uuid.NewSHA1(staffActorNamespace, material).String()
}

func digestFields(domain string, fields ...string) []byte {
	digest := sha256.New()
	_, _ = digest.Write([]byte(domain))
	for _, field := range fields {
		_, _ = digest.Write([]byte{0})
		_, _ = digest.Write([]byte(field))
	}
	return digest.Sum(nil)
}
