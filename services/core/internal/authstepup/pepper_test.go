package authstepup

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestDerivedPepperProviderIsDeterministicPurposeBoundAndRejectsEmptySecret(t *testing.T) {
	if _, err := NewDerivedPepperProvider(" "); !errors.Is(err, ErrPepperUnavailable) {
		t.Fatalf("empty derived provider error = %v", err)
	}
	first, err := NewDerivedPepperProvider("production-reference-secret")
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewDerivedPepperProvider("production-reference-secret")
	if err != nil {
		t.Fatal(err)
	}
	targetFirst, err := first.ActivePepper(context.Background(), TargetHashPepperPurpose)
	if err != nil {
		t.Fatal(err)
	}
	targetSecond, _ := second.ActivePepper(context.Background(), TargetHashPepperPurpose)
	nonce, _ := first.ActivePepper(context.Background(), NoncePepperPurpose)
	if !bytes.Equal(targetFirst.Secret, targetSecond.Secret) || bytes.Equal(targetFirst.Secret, nonce.Secret) || targetFirst.ID != "v2-026" {
		t.Fatalf("derived peppers are not deterministic and purpose-bound")
	}
	targetFirst.Secret[0] ^= 0xff
	targetAgain, _ := first.ActivePepper(context.Background(), TargetHashPepperPurpose)
	if bytes.Equal(targetFirst.Secret, targetAgain.Secret) {
		t.Fatal("derived provider exposed mutable pepper material")
	}
}

type StaticPepperProvider struct {
	Purpose string
	Active  Pepper
	Peppers map[string]Pepper
	Err     error
	Now     func() time.Time
}

func (p StaticPepperProvider) ActivePepper(_ context.Context, purpose string) (Pepper, error) {
	if p.Err != nil {
		return Pepper{}, fmt.Errorf("%w: %v", ErrPepperUnavailable, p.Err)
	}
	if purpose != p.Purpose {
		return Pepper{}, fmt.Errorf("%w: purpose %s unavailable", ErrPepperUnavailable, purpose)
	}
	return validatePepperForWrite(p.Active, p.now())
}

func (p StaticPepperProvider) PepperByID(_ context.Context, purpose string, pepperID string) (Pepper, error) {
	if p.Err != nil {
		return Pepper{}, fmt.Errorf("%w: %v", ErrPepperUnavailable, p.Err)
	}
	if purpose != p.Purpose || pepperID == "" {
		return Pepper{}, fmt.Errorf("%w: pepper %s unavailable", ErrPepperUnavailable, pepperID)
	}
	if p.Active.ID == pepperID {
		return validatePepperForRead(p.Active, p.now())
	}
	if pepper, ok := p.Peppers[pepperID]; ok {
		return validatePepperForRead(pepper, p.now())
	}
	return Pepper{}, fmt.Errorf("%w: pepper %s unavailable", ErrPepperUnavailable, pepperID)
}

func (p StaticPepperProvider) now() time.Time {
	if p.Now != nil {
		return p.Now().UTC()
	}
	return time.Now().UTC()
}

func TestPepperProviderRequiresPurposeAndActivePepper(t *testing.T) {
	provider := StaticPepperProvider{
		Purpose: TargetHashPepperPurpose,
		Active:  Pepper{ID: "test", Secret: []byte("auth-target-test-pepper-v1")},
	}

	pepper, err := provider.ActivePepper(context.Background(), TargetHashPepperPurpose)
	if err != nil {
		t.Fatalf("ActivePepper returned error: %v", err)
	}
	if pepper.ID != "test" || string(pepper.Secret) != "auth-target-test-pepper-v1" {
		t.Fatalf("ActivePepper = %#v", pepper)
	}

	if _, err := provider.ActivePepper(context.Background(), "auth_nonce_pepper"); !errors.Is(err, ErrPepperUnavailable) {
		t.Fatalf("wrong purpose err = %v, want ErrPepperUnavailable", err)
	}
}

func TestPepperIDParsingRejectsMalformedTargetHashes(t *testing.T) {
	valid, err := ParseTargetHash("v1:test:9QhVaZv_Jp4zzya31PDfm3fEoar-VlmyNvaprUOavLs")
	if err != nil {
		t.Fatalf("ParseTargetHash valid returned error: %v", err)
	}
	if valid.PepperID != "test" {
		t.Fatalf("PepperID = %q, want test", valid.PepperID)
	}

	for _, value := range []string{
		"",
		"v2:test:9QhVaZv_Jp4zzya31PDfm3fEoar-VlmyNvaprUOavLs",
		"v1::9QhVaZv_Jp4zzya31PDfm3fEoar-VlmyNvaprUOavLs",
		"v1:test:",
		"v1:test:not+base64",
		"v1:test:short",
	} {
		t.Run(value, func(t *testing.T) {
			if _, err := ParseTargetHash(value); err == nil {
				t.Fatalf("ParseTargetHash(%q) unexpectedly succeeded", value)
			}
		})
	}
}

func TestPepperUnavailableMapsToStepUpUnavailableDecision(t *testing.T) {
	decision := TargetHashUnavailableDecision(ErrPepperUnavailable)
	if decision.Allowed {
		t.Fatalf("pepper outage must fail closed: %#v", decision)
	}
	if decision.Code != CodeStepUpUnavailable {
		t.Fatalf("Code = %q, want %q", decision.Code, CodeStepUpUnavailable)
	}
	if decision.SafeDiff["target_hash"] != "pepper_unavailable" {
		t.Fatalf("SafeDiff = %#v", decision.SafeDiff)
	}
}
