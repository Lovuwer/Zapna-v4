package authstepup

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestDemoOTPTransportVerifiesOnlyAllowlistedPhonesWithFixedSecret(t *testing.T) {
	now := time.Date(2026, 8, 14, 13, 0, 0, 0, time.UTC)
	transport, err := NewDemoOTPTransport(DemoOTPConfig{
		Code:          "482731",
		AllowedPhones: []string{"+919999000001"},
		Now:           func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := transport.SendOTP(context.Background(), "+919999000002"); !errors.Is(err, ErrMSG91Unavailable) {
		t.Fatalf("unknown phone error = %v", err)
	}
	sent, err := transport.SendOTP(context.Background(), "+919999000001")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(sent.ProviderRequestID, "demo-") ||
		strings.Contains(sent.ProviderRequestID, "9999000001") {
		t.Fatalf("unsafe provider request reference %q", sent.ProviderRequestID)
	}

	if _, err := transport.VerifyOTPIdentity(
		context.Background(),
		sent.ProviderRequestID,
		"000000",
	); !errors.Is(err, ErrMSG91OTPInvalid) {
		t.Fatalf("wrong code error = %v", err)
	}
	phone, err := transport.VerifyOTPIdentity(
		context.Background(),
		sent.ProviderRequestID,
		"482731",
	)
	if err != nil {
		t.Fatal(err)
	}
	if phone.E164 != "+919999000001" || phone.Region != "IN" {
		t.Fatalf("verified phone = %#v", phone)
	}
	if _, err := transport.VerifyOTPIdentity(
		context.Background(),
		sent.ProviderRequestID,
		"482731",
	); !errors.Is(err, ErrMSG91OTPExpired) {
		t.Fatalf("replay error = %v", err)
	}
}

func TestDemoOTPTransportExpiresChallengesAndRejectsUnsafeConfiguration(t *testing.T) {
	tests := []DemoOTPConfig{
		{},
		{Code: "123", AllowedPhones: []string{"+919999000001"}},
		{Code: "123456", AllowedPhones: []string{"+910000000001"}},
		{Code: "123456", AllowedPhones: []string{"+919999000001", "+919999000001"}},
	}
	for index, config := range tests {
		if _, err := NewDemoOTPTransport(config); err == nil {
			t.Fatalf("unsafe config %d accepted", index)
		}
	}

	now := time.Date(2026, 8, 14, 13, 0, 0, 0, time.UTC)
	transport, err := NewDemoOTPTransport(DemoOTPConfig{
		Code:          "482731",
		AllowedPhones: []string{"+919999000001"},
		Now:           func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	sent, err := transport.SendOTP(context.Background(), "+919999000001")
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Duration(DefaultOTPExpiresInSeconds+1) * time.Second)
	if _, err := transport.VerifyOTPIdentity(
		context.Background(),
		sent.ProviderRequestID,
		"482731",
	); !errors.Is(err, ErrMSG91OTPExpired) {
		t.Fatalf("expired challenge error = %v", err)
	}
	if err != nil &&
		(strings.Contains(err.Error(), "482731") || strings.Contains(err.Error(), "9999000001")) {
		t.Fatalf("unsafe error %q", err)
	}
}
