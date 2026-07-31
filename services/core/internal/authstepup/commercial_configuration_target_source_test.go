package authstepup

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/zapna/core/internal/tenantscope"
)

const (
	commercialTestTenantID = "11111111-1111-4111-8111-111111111111"
	commercialTestStoreID  = "22222222-2222-4222-8222-222222222222"
	commercialTestOutletID = "33333333-3333-4333-8333-333333333333"
	commercialTestActorID  = "44444444-4444-4444-8444-444444444444"
	commercialTestRequest  = "55555555-5555-4555-8555-555555555555"
)

func TestCommercialConfigurationTargetIDRequiresCanonicalStoreAndOutlet(t *testing.T) {
	t.Parallel()

	targetID, err := CommercialConfigurationTargetID(commercialTestStoreID, commercialTestOutletID)
	if err != nil {
		t.Fatalf("CommercialConfigurationTargetID returned error: %v", err)
	}
	want := commercialConfigurationTargetIDVersion + ":" + commercialTestStoreID + ":" + commercialTestOutletID
	if targetID != want {
		t.Fatalf("target id = %q, want %q", targetID, want)
	}

	for _, test := range []struct {
		name     string
		storeID  string
		outletID string
	}{
		{name: "blank store", outletID: commercialTestOutletID},
		{name: "blank outlet", storeID: commercialTestStoreID},
		{name: "padded store", storeID: " " + commercialTestStoreID, outletID: commercialTestOutletID},
		{name: "padded outlet", storeID: commercialTestStoreID, outletID: commercialTestOutletID + " "},
		{name: "uppercase store", storeID: "22222222-2222-4222-8111-AAAAAAAAAAAA", outletID: commercialTestOutletID},
		{name: "uppercase outlet", storeID: commercialTestStoreID, outletID: "33333333-3333-4333-8333-BBBBBBBBBBBB"},
		{name: "nil store", storeID: "00000000-0000-0000-0000-000000000000", outletID: commercialTestOutletID},
		{name: "nil outlet", storeID: commercialTestStoreID, outletID: "00000000-0000-0000-0000-000000000000"},
		{name: "malformed store", storeID: "store", outletID: commercialTestOutletID},
		{name: "malformed outlet", storeID: commercialTestStoreID, outletID: "outlet"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := CommercialConfigurationTargetID(test.storeID, test.outletID); err == nil {
				t.Fatal("CommercialConfigurationTargetID returned nil error")
			}
		})
	}
}

func TestCommercialConfigurationResourceTargetSourceRejectsNilFactsSource(t *testing.T) {
	t.Parallel()

	if _, err := NewCommercialConfigurationResourceTargetSource(nil); err == nil {
		t.Fatal("NewCommercialConfigurationResourceTargetSource returned nil error")
	}
}

func TestCommercialConfigurationResourceTargetSourceShortCircuitsInvalidAuthorityAndIdentity(t *testing.T) {
	targetID := mustCommercialConfigurationTargetID(t, commercialTestStoreID, commercialTestOutletID)
	validContext := commercialTargetLookupContext(context.Background())

	tests := []struct {
		name       string
		ctx        context.Context
		targetType string
		targetID   string
		wantErr    bool
	}{
		{name: "missing lookup context", ctx: context.Background(), targetType: CommercialConfigurationTargetType, targetID: targetID, wantErr: true},
		{name: "missing request", ctx: commercialTargetLookupContextWith(context.Background(), "", commercialTestActorID, commercialTestTenantID), targetType: CommercialConfigurationTargetType, targetID: targetID, wantErr: true},
		{name: "missing actor", ctx: commercialTargetLookupContextWith(context.Background(), commercialTestRequest, "", commercialTestTenantID), targetType: CommercialConfigurationTargetType, targetID: targetID, wantErr: true},
		{name: "noncanonical tenant", ctx: commercialTargetLookupContextWith(context.Background(), commercialTestRequest, commercialTestActorID, "tenant-a"), targetType: CommercialConfigurationTargetType, targetID: targetID, wantErr: true},
		{name: "wrong type", ctx: validContext, targetType: "commercial_configuration_v2", targetID: targetID},
		{name: "blank id", ctx: validContext, targetType: CommercialConfigurationTargetType},
		{name: "versionless", ctx: validContext, targetType: CommercialConfigurationTargetType, targetID: commercialTestStoreID + ":" + commercialTestOutletID},
		{name: "wrong version", ctx: validContext, targetType: CommercialConfigurationTargetType, targetID: "commercial-configuration-v2:" + commercialTestStoreID + ":" + commercialTestOutletID},
		{name: "store only", ctx: validContext, targetType: CommercialConfigurationTargetType, targetID: commercialConfigurationTargetIDVersion + ":" + commercialTestStoreID},
		{name: "outlet only", ctx: validContext, targetType: CommercialConfigurationTargetType, targetID: commercialConfigurationTargetIDVersion + ":" + commercialTestOutletID},
		{name: "extra component", ctx: validContext, targetType: CommercialConfigurationTargetType, targetID: targetID + ":extra"},
		{name: "padded", ctx: validContext, targetType: CommercialConfigurationTargetType, targetID: " " + targetID},
		{name: "uppercase store", ctx: validContext, targetType: CommercialConfigurationTargetType, targetID: commercialConfigurationTargetIDVersion + ":22222222-2222-4222-8111-AAAAAAAAAAAA:" + commercialTestOutletID},
		{name: "uppercase outlet", ctx: validContext, targetType: CommercialConfigurationTargetType, targetID: commercialConfigurationTargetIDVersion + ":" + commercialTestStoreID + ":33333333-3333-4333-8333-BBBBBBBBBBBB"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			factsSource := &recordingCommercialConfigurationTargetFactsSource{
				facts: validCommercialConfigurationTargetFacts(0),
			}
			source, err := NewCommercialConfigurationResourceTargetSource(factsSource)
			if err != nil {
				t.Fatalf("construct source: %v", err)
			}

			resource, err := source.LoadStepUpResourceTarget(test.ctx, test.targetType, test.targetID)
			if test.wantErr {
				if !errors.Is(err, ErrCommercialConfigurationTargetFactsUnavailable) {
					t.Fatalf("error = %v, want stable facts unavailable", err)
				}
			} else if err != nil {
				t.Fatalf("LoadStepUpResourceTarget returned error: %v", err)
			}
			if resource != (ResourceTarget{}) {
				t.Fatalf("resource = %#v, want unowned zero result", resource)
			}
			if factsSource.calls != 0 {
				t.Fatalf("facts source calls = %d, want 0", factsSource.calls)
			}
		})
	}
}

func TestCommercialConfigurationResourceTargetSourceLoadsExactFactsOnce(t *testing.T) {
	targetID := mustCommercialConfigurationTargetID(t, commercialTestStoreID, commercialTestOutletID)
	factsSource := &recordingCommercialConfigurationTargetFactsSource{
		facts: validCommercialConfigurationTargetFacts(7),
	}
	source, err := NewCommercialConfigurationResourceTargetSource(factsSource)
	if err != nil {
		t.Fatalf("construct source: %v", err)
	}

	resource, err := source.LoadStepUpResourceTarget(
		commercialTargetLookupContext(context.Background()),
		CommercialConfigurationTargetType,
		targetID,
	)
	if err != nil {
		t.Fatalf("LoadStepUpResourceTarget returned error: %v", err)
	}
	if factsSource.calls != 1 {
		t.Fatalf("facts source calls = %d, want 1", factsSource.calls)
	}
	wantLookup := CommercialConfigurationTargetFactsLookup{
		Scope: tenantscope.Scope{
			TenantID: commercialTestTenantID,
			StoreID:  commercialTestStoreID,
			OutletID: commercialTestOutletID,
		},
		RequestID: commercialTestRequest,
		ActorID:   commercialTestActorID,
	}
	if factsSource.last != wantLookup {
		t.Fatalf("facts lookup = %#v, want %#v", factsSource.last, wantLookup)
	}
	if !resource.Exists || resource.SoftDeleted ||
		resource.TargetType != CommercialConfigurationTargetType ||
		resource.TargetID != targetID ||
		resource.TenantID != commercialTestTenantID ||
		!resource.Scope.Matches(wantLookup.Scope) ||
		resource.AuthoritativeVersion == nil ||
		*resource.AuthoritativeVersion != 7 {
		t.Fatalf("resource = %#v, want exact authoritative target", resource)
	}
}

func TestCommercialConfigurationResourceTargetSourceReturnsFreshVersionPointers(t *testing.T) {
	targetID := mustCommercialConfigurationTargetID(t, commercialTestStoreID, commercialTestOutletID)
	factsSource := &recordingCommercialConfigurationTargetFactsSource{
		facts: validCommercialConfigurationTargetFacts(0),
	}
	source, err := NewCommercialConfigurationResourceTargetSource(factsSource)
	if err != nil {
		t.Fatalf("construct source: %v", err)
	}
	ctx := commercialTargetLookupContext(context.Background())

	first, err := source.LoadStepUpResourceTarget(ctx, CommercialConfigurationTargetType, targetID)
	if err != nil {
		t.Fatal(err)
	}
	second, err := source.LoadStepUpResourceTarget(ctx, CommercialConfigurationTargetType, targetID)
	if err != nil {
		t.Fatal(err)
	}
	if first.AuthoritativeVersion == nil || second.AuthoritativeVersion == nil {
		t.Fatal("authoritative version pointer is nil")
	}
	if first.AuthoritativeVersion == second.AuthoritativeVersion {
		t.Fatal("source reused an authoritative version pointer")
	}
	*first.AuthoritativeVersion = 99
	if *second.AuthoritativeVersion != 0 {
		t.Fatalf("mutating first result changed second version to %d", *second.AuthoritativeVersion)
	}
}

func TestCommercialConfigurationResourceTargetSourceHandlesAbsentOutlet(t *testing.T) {
	targetID := mustCommercialConfigurationTargetID(t, commercialTestStoreID, commercialTestOutletID)

	for _, test := range []struct {
		name    string
		facts   CommercialConfigurationTargetFacts
		wantErr bool
	}{
		{name: "canonical absence", facts: CommercialConfigurationTargetFacts{}},
		{name: "absence with scope", facts: CommercialConfigurationTargetFacts{Scope: validCommercialConfigurationTargetFacts(0).Scope}, wantErr: true},
		{name: "absence with version", facts: CommercialConfigurationTargetFacts{CurrentVersion: 1}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			factsSource := &recordingCommercialConfigurationTargetFactsSource{facts: test.facts}
			source, err := NewCommercialConfigurationResourceTargetSource(factsSource)
			if err != nil {
				t.Fatal(err)
			}
			resource, err := source.LoadStepUpResourceTarget(
				commercialTargetLookupContext(context.Background()),
				CommercialConfigurationTargetType,
				targetID,
			)
			if test.wantErr {
				if !errors.Is(err, ErrCommercialConfigurationTargetFactsUnavailable) {
					t.Fatalf("error = %v, want stable facts unavailable", err)
				}
			} else if err != nil {
				t.Fatalf("LoadStepUpResourceTarget returned error: %v", err)
			}
			if resource != (ResourceTarget{}) {
				t.Fatalf("resource = %#v, want zero unowned result", resource)
			}
			if factsSource.calls != 1 {
				t.Fatalf("facts source calls = %d, want 1", factsSource.calls)
			}
		})
	}
}

func TestCommercialConfigurationResourceTargetSourceRejectsCorruptFacts(t *testing.T) {
	targetID := mustCommercialConfigurationTargetID(t, commercialTestStoreID, commercialTestOutletID)
	differentTenant := "66666666-6666-4666-8666-666666666666"
	differentStore := "77777777-7777-4777-8777-777777777777"
	differentOutlet := "88888888-8888-4888-8888-888888888888"

	tests := []struct {
		name  string
		facts CommercialConfigurationTargetFacts
	}{
		{
			name: "tenant mismatch",
			facts: CommercialConfigurationTargetFacts{
				Scope:        tenantscope.Scope{TenantID: differentTenant, StoreID: commercialTestStoreID, OutletID: commercialTestOutletID},
				OutletExists: true,
			},
		},
		{
			name: "store mismatch",
			facts: CommercialConfigurationTargetFacts{
				Scope:        tenantscope.Scope{TenantID: commercialTestTenantID, StoreID: differentStore, OutletID: commercialTestOutletID},
				OutletExists: true,
			},
		},
		{
			name: "outlet mismatch",
			facts: CommercialConfigurationTargetFacts{
				Scope:        tenantscope.Scope{TenantID: commercialTestTenantID, StoreID: commercialTestStoreID, OutletID: differentOutlet},
				OutletExists: true,
			},
		},
		{
			name: "noncanonical scope",
			facts: CommercialConfigurationTargetFacts{
				Scope:        tenantscope.Scope{TenantID: commercialTestTenantID, StoreID: commercialTestStoreID, OutletID: "outlet"},
				OutletExists: true,
			},
		},
		{
			name: "out of signed domain",
			facts: CommercialConfigurationTargetFacts{
				Scope:          validCommercialConfigurationTargetFacts(0).Scope,
				OutletExists:   true,
				CurrentVersion: uint64(math.MaxInt64) + 1,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			factsSource := &recordingCommercialConfigurationTargetFactsSource{facts: test.facts}
			source, err := NewCommercialConfigurationResourceTargetSource(factsSource)
			if err != nil {
				t.Fatal(err)
			}
			resource, err := source.LoadStepUpResourceTarget(
				commercialTargetLookupContext(context.Background()),
				CommercialConfigurationTargetType,
				targetID,
			)
			if !errors.Is(err, ErrCommercialConfigurationTargetFactsUnavailable) {
				t.Fatalf("error = %v, want stable facts unavailable", err)
			}
			if resource != (ResourceTarget{}) {
				t.Fatalf("resource = %#v, want zero result", resource)
			}
			if factsSource.calls != 1 {
				t.Fatalf("facts source calls = %d, want 1", factsSource.calls)
			}
		})
	}
}

func TestCommercialConfigurationResourceTargetSourceMapsSourceErrors(t *testing.T) {
	targetID := mustCommercialConfigurationTargetID(t, commercialTestStoreID, commercialTestOutletID)
	underlying := errors.New("secret database topology")
	factsSource := &recordingCommercialConfigurationTargetFactsSource{err: underlying}
	source, err := NewCommercialConfigurationResourceTargetSource(factsSource)
	if err != nil {
		t.Fatal(err)
	}

	resource, err := source.LoadStepUpResourceTarget(
		commercialTargetLookupContext(context.Background()),
		CommercialConfigurationTargetType,
		targetID,
	)
	if err != ErrCommercialConfigurationTargetFactsUnavailable {
		t.Fatalf("error = %v, want exact stable facts unavailable", err)
	}
	if errors.Is(err, underlying) {
		t.Fatal("stable adapter error retained the source error")
	}
	if resource != (ResourceTarget{}) || factsSource.calls != 1 {
		t.Fatalf("resource/calls = %#v/%d, want zero/1", resource, factsSource.calls)
	}
}

func mustCommercialConfigurationTargetID(t *testing.T, storeID string, outletID string) string {
	t.Helper()
	targetID, err := CommercialConfigurationTargetID(storeID, outletID)
	if err != nil {
		t.Fatalf("CommercialConfigurationTargetID: %v", err)
	}
	return targetID
}

func commercialTargetLookupContext(ctx context.Context) context.Context {
	return commercialTargetLookupContextWith(ctx, commercialTestRequest, commercialTestActorID, commercialTestTenantID)
}

func commercialTargetLookupContextWith(ctx context.Context, requestID string, actorID string, tenantID string) context.Context {
	return ContextWithTargetLookup(ctx, TargetLookupContext{
		RequestID: requestID,
		ActorID:   actorID,
		ActorType: ActorTypeTenantMember,
		TenantID:  tenantID,
	})
}

func validCommercialConfigurationTargetFacts(version uint64) CommercialConfigurationTargetFacts {
	return CommercialConfigurationTargetFacts{
		Scope: tenantscope.Scope{
			TenantID: commercialTestTenantID,
			StoreID:  commercialTestStoreID,
			OutletID: commercialTestOutletID,
		},
		OutletExists:   true,
		CurrentVersion: version,
	}
}

type recordingCommercialConfigurationTargetFactsSource struct {
	calls int
	last  CommercialConfigurationTargetFactsLookup
	facts CommercialConfigurationTargetFacts
	err   error
}

func (source *recordingCommercialConfigurationTargetFactsSource) LoadCommercialConfigurationTargetFacts(
	_ context.Context,
	lookup CommercialConfigurationTargetFactsLookup,
) (CommercialConfigurationTargetFacts, error) {
	source.calls++
	source.last = lookup
	return source.facts, source.err
}
