package authstepup

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestTargetHashGoldenVectors(t *testing.T) {
	provider := targetHashTestPepperProvider()
	vectors := []struct {
		name      string
		target    Target
		canonical string
		hash      string
	}{
		{
			name: "Actor",
			target: Target{
				ActionKey:    StepUpActionAccountDelete,
				ActorID:      "11111111-1111-4111-8111-111111111111",
				Binding:      TargetBindingActor,
				OwnerActorID: "11111111-1111-4111-8111-111111111111",
				TargetID:     "11111111-1111-4111-8111-111111111111",
				TargetType:   "actor",
			},
			canonical: fmt.Sprintf(`{"action_key":%q,"actor_id":"11111111-1111-4111-8111-111111111111","binding":"actor","case_id":null,"owner_actor_id":"11111111-1111-4111-8111-111111111111","target_id":"11111111-1111-4111-8111-111111111111","target_type":"actor","tenant_id":null,"v":"auth-target-v1"}`, StepUpActionAccountDelete),
			hash:      "v1:test:9QhVaZv_Jp4zzya31PDfm3fEoar-VlmyNvaprUOavLs",
		},
		{
			name: "Tenant",
			target: Target{
				ActionKey:  StepUpActionPayoutConfigChange,
				ActorID:    "22222222-2222-4222-8222-222222222222",
				Binding:    TargetBindingTenant,
				TargetID:   "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
				TargetType: "tenant",
				TenantID:   "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
			},
			canonical: fmt.Sprintf(`{"action_key":%q,"actor_id":"22222222-2222-4222-8222-222222222222","binding":"tenant","case_id":null,"owner_actor_id":null,"target_id":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa","target_type":"tenant","tenant_id":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa","v":"auth-target-v1"}`, StepUpActionPayoutConfigChange),
			hash:      "v1:test:DoMwDKF_6ZBYtFFekYWNDxRaHI44bV5ud1DBB5lNznA",
		},
		{
			name: "Resource",
			target: Target{
				ActionKey:    StepUpActionPaymentMethodRemove,
				ActorID:      "33333333-3333-4333-8333-333333333333",
				Binding:      TargetBindingResource,
				OwnerActorID: "33333333-3333-4333-8333-333333333333",
				TargetID:     "pm_01HZY9R6W5R8H4M7VJ1N2Q3P4A",
				TargetType:   "payment_method",
			},
			canonical: fmt.Sprintf(`{"action_key":%q,"actor_id":"33333333-3333-4333-8333-333333333333","binding":"resource","case_id":null,"owner_actor_id":"33333333-3333-4333-8333-333333333333","target_id":"pm_01HZY9R6W5R8H4M7VJ1N2Q3P4A","target_type":"payment_method","tenant_id":null,"v":"auth-target-v1"}`, StepUpActionPaymentMethodRemove),
			hash:      "v1:test:280mJqnv1rmw_uDrqfuY4WNdMT89ynzJlkzAf_XF61Q",
		},
		{
			name: "Case",
			target: Target{
				ActionKey:  StepUpActionComplianceQueryRun,
				ActorID:    "44444444-4444-4444-8444-444444444444",
				Binding:    TargetBindingCase,
				CaseID:     "case_01HZY9R6W5R8H4M7VJ1N2Q3P4B",
				TargetID:   "case_01HZY9R6W5R8H4M7VJ1N2Q3P4B",
				TargetType: "platform_case",
			},
			canonical: fmt.Sprintf(`{"action_key":%q,"actor_id":"44444444-4444-4444-8444-444444444444","binding":"case","case_id":"case_01HZY9R6W5R8H4M7VJ1N2Q3P4B","owner_actor_id":null,"target_id":"case_01HZY9R6W5R8H4M7VJ1N2Q3P4B","target_type":"platform_case","tenant_id":null,"v":"auth-target-v1"}`, StepUpActionComplianceQueryRun),
			hash:      "v1:test:E7LEQWV0PkvgAlzWqdJ4RCrDp_nQZDSGzG198fRrEz0",
		},
	}

	for _, vector := range vectors {
		t.Run(vector.name, func(t *testing.T) {
			canonical, err := CanonicalTargetJSON(vector.target)
			if err != nil {
				t.Fatalf("CanonicalTargetJSON returned error: %v", err)
			}
			if canonical != vector.canonical {
				t.Fatalf("canonical JSON:\n%s\nwant:\n%s", canonical, vector.canonical)
			}
			result, err := ComputeTargetHash(context.Background(), provider, vector.target)
			if err != nil {
				t.Fatalf("ComputeTargetHash returned error: %v", err)
			}
			if result.Value != vector.hash {
				t.Fatalf("target hash = %q, want %q", result.Value, vector.hash)
			}
		})
	}
}

func TestTargetHashLowercasesUUIDStringsOnly(t *testing.T) {
	canonical, err := CanonicalTargetJSON(Target{
		ActionKey:    StepUpActionPaymentMethodRemove,
		ActorID:      "33333333-3333-4333-8333-333333333333",
		Binding:      TargetBindingResource,
		OwnerActorID: "33333333-3333-4333-8333-333333333333",
		TargetID:     "PM_01HZY9R6W5R8H4M7VJ1N2Q3P4A",
		TargetType:   "payment_method",
		TenantID:     "AAAAAAAA-AAAA-4AAA-8AAA-AAAAAAAAAAAA",
	})
	if err != nil {
		t.Fatalf("CanonicalTargetJSON returned error: %v", err)
	}
	if !containsAll(canonical, `"tenant_id":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"`, `"target_id":"PM_01HZY9R6W5R8H4M7VJ1N2Q3P4A"`) {
		t.Fatalf("canonical JSON did not lowercase only UUID strings: %s", canonical)
	}
}

func TestTargetHashValidationRejectsInvalidBindings(t *testing.T) {
	tests := []struct {
		name   string
		target Target
	}{
		{
			name: "unknown binding",
			target: Target{
				ActionKey:  StepUpActionAccountDelete,
				ActorID:    "actor-1",
				Binding:    TargetBinding("unknown"),
				TargetID:   "actor-1",
				TargetType: "actor",
			},
		},
		{
			name: "actor missing owner",
			target: Target{
				ActionKey:  StepUpActionAccountDelete,
				ActorID:    "actor-1",
				Binding:    TargetBindingActor,
				TargetID:   "actor-1",
				TargetType: "actor",
			},
		},
		{
			name: "tenant mismatch",
			target: Target{
				ActionKey:  StepUpActionPayoutConfigChange,
				ActorID:    "actor-1",
				Binding:    TargetBindingTenant,
				TargetID:   "tenant-a",
				TargetType: "tenant",
				TenantID:   "tenant-b",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := CanonicalTargetJSON(test.target); err == nil {
				t.Fatalf("CanonicalTargetJSON unexpectedly accepted %#v", test.target)
			}
		})
	}
}

func TestTargetHashDualReadUsesEmbeddedPepperID(t *testing.T) {
	provider := StaticPepperProvider{
		Purpose: TargetHashPepperPurpose,
		Active:  Pepper{ID: "new", Secret: []byte("new-auth-target-pepper-v1")},
		Peppers: map[string]Pepper{
			"old": {ID: "old", Secret: []byte("old-auth-target-pepper-v1")},
		},
	}
	target := Target{
		ActionKey:    StepUpActionAccountDelete,
		ActorID:      "11111111-1111-4111-8111-111111111111",
		Binding:      TargetBindingActor,
		OwnerActorID: "11111111-1111-4111-8111-111111111111",
		TargetID:     "11111111-1111-4111-8111-111111111111",
		TargetType:   "actor",
	}
	stored, err := ComputeTargetHashWithPepper(context.Background(), provider, target, "old")
	if err != nil {
		t.Fatalf("ComputeTargetHashWithPepper old returned error: %v", err)
	}
	active, err := ComputeTargetHash(context.Background(), provider, target)
	if err != nil {
		t.Fatalf("ComputeTargetHash active returned error: %v", err)
	}
	if stored.Value == active.Value {
		t.Fatalf("old and active target hashes unexpectedly match: %s", stored.Value)
	}
	ok, err := VerifyTargetHash(context.Background(), provider, target, stored.Value)
	if err != nil {
		t.Fatalf("VerifyTargetHash returned error: %v", err)
	}
	if !ok {
		t.Fatalf("VerifyTargetHash rejected old pepper hash during dual-read window")
	}
}

func TestTargetHashRejectsRetiredPepperAfterReadWindow(t *testing.T) {
	retiredUntil := time.Date(2026, 6, 29, 10, 10, 0, 0, time.UTC)
	target := Target{
		ActionKey:    StepUpActionAccountDelete,
		ActorID:      "11111111-1111-4111-8111-111111111111",
		Binding:      TargetBindingActor,
		OwnerActorID: "11111111-1111-4111-8111-111111111111",
		TargetID:     "11111111-1111-4111-8111-111111111111",
		TargetType:   "actor",
	}
	beforeExpiry := StaticPepperProvider{
		Purpose: TargetHashPepperPurpose,
		Active:  Pepper{ID: "new", Secret: []byte("new-auth-target-pepper-v1")},
		Peppers: map[string]Pepper{
			"old": {ID: "old", Secret: []byte("old-auth-target-pepper-v1"), ReadableUntil: retiredUntil},
		},
		Now: func() time.Time { return retiredUntil.Add(-time.Second) },
	}
	stored, err := ComputeTargetHashWithPepper(context.Background(), beforeExpiry, target, "old")
	if err != nil {
		t.Fatalf("ComputeTargetHashWithPepper old returned error before expiry: %v", err)
	}

	afterExpiry := beforeExpiry
	afterExpiry.Now = func() time.Time { return retiredUntil.Add(time.Second) }
	ok, err := VerifyTargetHash(context.Background(), afterExpiry, target, stored.Value)
	if !errors.Is(err, ErrPepperUnavailable) {
		t.Fatalf("VerifyTargetHash err = %v, want ErrPepperUnavailable", err)
	}
	if ok {
		t.Fatalf("VerifyTargetHash accepted retired pepper after read window")
	}
}

func TestTargetHashFailsClosedWhenRequiredPepperUnavailable(t *testing.T) {
	target := Target{
		ActionKey:    StepUpActionAccountDelete,
		ActorID:      "11111111-1111-4111-8111-111111111111",
		Binding:      TargetBindingActor,
		OwnerActorID: "11111111-1111-4111-8111-111111111111",
		TargetID:     "11111111-1111-4111-8111-111111111111",
		TargetType:   "actor",
	}
	provider := StaticPepperProvider{Purpose: TargetHashPepperPurpose, Err: ErrPepperUnavailable}
	if _, err := ComputeTargetHash(context.Background(), provider, target); !errors.Is(err, ErrPepperUnavailable) {
		t.Fatalf("ComputeTargetHash err = %v, want ErrPepperUnavailable", err)
	}
	if _, err := ComputeTargetHashWithPepper(context.Background(), provider, target, "retired"); !errors.Is(err, ErrPepperUnavailable) {
		t.Fatalf("ComputeTargetHashWithPepper err = %v, want ErrPepperUnavailable", err)
	}
}

func targetHashTestPepperProvider() StaticPepperProvider {
	return StaticPepperProvider{
		Purpose: TargetHashPepperPurpose,
		Active:  Pepper{ID: "test", Secret: []byte("auth-target-test-pepper-v1")},
	}
}

func containsAll(value string, needles ...string) bool {
	for _, needle := range needles {
		if !contains(value, needle) {
			return false
		}
	}
	return true
}

func contains(value string, needle string) bool {
	for i := 0; i+len(needle) <= len(value); i++ {
		if value[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}
