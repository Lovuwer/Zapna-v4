package authstepup

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMSG91OTPClientSendsIndiaOTPWithoutLeakingCredentialsIntoURL(t *testing.T) {
	var observedAuthKey string
	authKey := strings.Repeat("a", 24)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v5/otp" {
			t.Fatalf("request = %s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("template_id"); got != "template-owner" {
			t.Fatalf("template_id = %q", got)
		}
		if got := r.URL.Query().Get("mobile"); got != "919876543210" {
			t.Fatalf("mobile = %q", got)
		}
		if r.URL.Query().Has("authkey") {
			t.Fatal("auth key leaked into URL query")
		}
		observedAuthKey = r.Header.Get("authkey")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"request_id":"msg91-request-013","type":"success"}`))
	}))
	defer server.Close()

	client, err := NewMSG91OTPClient(MSG91OTPConfig{
		BaseURL:    server.URL,
		AuthKey:    authKey,
		TemplateID: "template-owner",
		HTTPClient: server.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.SendOTP(context.Background(), "+919876543210")
	if err != nil {
		t.Fatal(err)
	}
	if result.ProviderRequestID != "msg91-request-013" {
		t.Fatalf("provider request id = %q", result.ProviderRequestID)
	}
	if observedAuthKey != authKey {
		t.Fatalf("authkey header = %q", observedAuthKey)
	}
}

func TestMSG91OTPClientVerifiesOTPAndClassifiesSafeFailures(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		want       error
	}{
		{name: "verified", statusCode: http.StatusOK, body: `{"type":"success","message":"OTP verified successfully"}`},
		{name: "invalid", statusCode: http.StatusOK, body: `{"type":"error","message":"OTP not match"}`, want: ErrMSG91OTPInvalid},
		{name: "expired", statusCode: http.StatusBadRequest, body: `{"type":"error","message":"OTP expired"}`, want: ErrMSG91OTPExpired},
		{name: "unavailable", statusCode: http.StatusBadGateway, body: `provider leaked +919876543210 and 123456`, want: ErrMSG91Unavailable},
		{name: "malformed", statusCode: http.StatusOK, body: `{`, want: ErrMSG91Unavailable},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			authKey := strings.Repeat("a", 24)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/api/v5/otp/verify" {
					t.Fatalf("request = %s %s", r.Method, r.URL.Path)
				}
				if r.Header.Get("authkey") != authKey {
					t.Fatal("missing authkey header")
				}
				if r.URL.Query().Get("mobile") != "919876543210" || r.URL.Query().Get("otp") != "123456" {
					t.Fatalf("unexpected verify query: %s", r.URL.RawQuery)
				}
				w.WriteHeader(test.statusCode)
				_, _ = w.Write([]byte(test.body))
			}))
			defer server.Close()

			client, err := NewMSG91OTPClient(MSG91OTPConfig{
				BaseURL:    server.URL,
				AuthKey:    authKey,
				TemplateID: "template-owner",
				HTTPClient: server.Client(),
			})
			if err != nil {
				t.Fatal(err)
			}
			err = client.VerifyOTP(context.Background(), "+919876543210", "123456")
			if !errors.Is(err, test.want) {
				t.Fatalf("VerifyOTP error = %v, want %v", err, test.want)
			}
			if err != nil && (strings.Contains(err.Error(), "+919876543210") || strings.Contains(err.Error(), "123456")) {
				t.Fatalf("unsafe error: %v", err)
			}
		})
	}
}

func TestMSG91OTPClientRejectsUnsafeConfigurationAndInputs(t *testing.T) {
	if _, err := NewMSG91OTPClient(MSG91OTPConfig{
		AuthKey:    "short",
		TemplateID: "template-owner",
	}); !errors.Is(err, ErrMSG91Configuration) {
		t.Fatalf("short auth key error = %v", err)
	}
	client, err := NewMSG91OTPClient(MSG91OTPConfig{
		AuthKey:    strings.Repeat("a", 24),
		TemplateID: "template-owner",
		HTTPClient: &http.Client{Timeout: time.Second},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.SendOTP(context.Background(), "+14155550123"); !errors.Is(err, ErrMSG91Request) {
		t.Fatalf("non-India phone error = %v", err)
	}
	if err := client.VerifyOTP(context.Background(), "+919876543210", "12 3456"); !errors.Is(err, ErrMSG91Request) {
		t.Fatalf("unsafe OTP error = %v", err)
	}
}
