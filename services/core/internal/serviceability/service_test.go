package serviceability

import (
	"context"
	"testing"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
)

func TestDistanceMetersIncludesConfiguredBoundary(t *testing.T) {
	distance, err := distanceMeters(95940000, 765238000, 95940000, 765238000)
	if err != nil || distance != 0 {
		t.Fatalf("same point distance = %d, %v", distance, err)
	}
	near, err := distanceMeters(95940000, 765238000, 95950000, 765238000)
	if err != nil || near < 100 || near > 120 {
		t.Fatalf("near distance = %d, %v", near, err)
	}
}

func TestSelectedAddressAuditDiffContainsNoAddressPIIKey(t *testing.T) {
	entry := audit.Entry{
		SafeDiff: selectedAddressAuditDiff(SelectedAddressSnapshot{
			AddressVersion:        2,
			ServiceabilityVersion: 3,
			Serviceable:           true,
		}),
	}
	if err := audit.ValidateEntry(entry); err != nil {
		t.Fatalf("selected address audit diff = %v", err)
	}
}

func TestConfirmAddressRejectsClientWithoutExactCapabilityBeforeDatabase(t *testing.T) {
	repository := &recordingRepository{}
	service := NewService(nil, nil, nil, repository)
	_, err := service.ConfirmAddress(context.Background(), Authorization{
		TenantID:  "10000000-0000-4000-8000-000000000001",
		ActorID:   "10000000-0000-4000-8000-000000000002",
		ActorType: "customer", Capability: "catalog.read",
	}, validCommand())
	if err != ErrUnauthorized {
		t.Fatalf("ConfirmAddress error = %v", err)
	}
	if repository.loadCalls != 0 {
		t.Fatalf("repository calls = %d", repository.loadCalls)
	}
}

func TestReadSelectedAddressRejectsClientWithoutExactCapabilityBeforeDatabase(t *testing.T) {
	repository := &recordingRepository{}
	service := NewService(nil, nil, nil, repository)
	_, err := service.ReadSelectedAddress(context.Background(), Authorization{
		TenantID:  "10000000-0000-4000-8000-000000000001",
		ActorID:   "10000000-0000-4000-8000-000000000002",
		ActorType: "customer", Capability: "catalog.read",
	}, "10000000-0000-4000-8000-000000000003")
	if err != ErrUnauthorized {
		t.Fatalf("ReadSelectedAddress error = %v", err)
	}
	if repository.readAddressCalls != 0 {
		t.Fatalf("repository calls = %d", repository.readAddressCalls)
	}
}

func TestConfigurePolicyRejectsNonOwnerBeforeDatabase(t *testing.T) {
	repository := &recordingRepository{}
	service := NewService(nil, nil, nil, repository)
	_, err := service.ConfigurePolicy(context.Background(), Authorization{
		TenantID:  "10000000-0000-4000-8000-000000000001",
		ActorID:   "10000000-0000-4000-8000-000000000002",
		ActorType: "tenant_member", Capability: "commercial.configuration.read",
	}, ConfigurePolicyCommand{
		CenterLatitudeE7: 95940000, CenterLongitudeE7: 765238000,
		DeliveryRadiusMeters: 5000, ExpectedVersion: 0,
		IdempotencyKey: "serviceability-policy-configure-0001",
		RequestID:      "10000000-0000-4000-8000-000000000003",
	})
	if err != ErrUnauthorized {
		t.Fatalf("ConfigurePolicy error = %v", err)
	}
	if repository.configureCalls != 0 {
		t.Fatalf("repository calls = %d", repository.configureCalls)
	}
}

func TestReadPolicyRejectsIdentityWithoutExactReadCapabilityBeforeDatabase(t *testing.T) {
	repository := &recordingRepository{}
	service := NewService(nil, nil, nil, repository)
	_, err := service.ReadPolicy(context.Background(), Authorization{
		TenantID:  "10000000-0000-4000-8000-000000000001",
		ActorID:   "10000000-0000-4000-8000-000000000002",
		ActorType: "tenant_member", Capability: "operator.owner",
	}, "10000000-0000-4000-8000-000000000003")
	if err != ErrUnauthorized {
		t.Fatalf("ReadPolicy error = %v", err)
	}
	if repository.loadCalls != 0 {
		t.Fatalf("repository calls = %d", repository.loadCalls)
	}
}

func validCommand() ConfirmAddressCommand {
	return ConfirmAddressCommand{
		Label: "Home", AddressLine1: "12 Market Road", City: "Kottayam",
		State: "Kerala", PostalCode: "686001",
		LatitudeE7: 95940000, LongitudeE7: 765238000,
		IdempotencyKey: "customer-address-confirm-0001",
		RequestID:      "10000000-0000-4000-8000-000000000003",
	}
}

type recordingRepository struct {
	loadCalls        int
	readAddressCalls int
	configureCalls   int
}

func (repository *recordingRepository) LoadActivePolicy(
	context.Context,
	db.Tx,
	Authorization,
) (Policy, error) {
	repository.loadCalls++
	return Policy{}, nil
}

func (repository *recordingRepository) ReadSelectedAddress(
	context.Context,
	db.Tx,
	Authorization,
) (SelectedAddressSnapshot, error) {
	repository.readAddressCalls++
	return SelectedAddressSnapshot{}, nil
}

func (*recordingRepository) ConfirmAddress(
	context.Context,
	db.Tx,
	ConfirmPersistenceCommand,
) (AddressDecision, error) {
	return AddressDecision{}, nil
}

func (repository *recordingRepository) ConfigurePolicy(
	context.Context,
	db.Tx,
	ConfigurePolicyPersistenceCommand,
) (PolicySnapshot, error) {
	repository.configureCalls++
	return PolicySnapshot{}, nil
}
