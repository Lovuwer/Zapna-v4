package authstepup

import (
	"context"
	"encoding/json"
	"errors"
	"io"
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
		if r.Method != http.MethodPost || r.URL.Path != "/api/v5/widget/sendOtp" {
			t.Fatalf("request = %s %s", r.Method, r.URL.Path)
		}
		var payload map[string]string
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if got := payload["widgetId"]; got != "widget-owner" {
			t.Fatalf("widgetId = %q", got)
		}
		if got := payload["identifier"]; got != "919876543210" {
			t.Fatalf("identifier = %q", got)
		}
		if r.URL.RawQuery != "" {
			t.Fatalf("credentials or PII leaked into URL query: %q", r.URL.RawQuery)
		}
		if strings.Contains(r.URL.String(), authKey) {
			t.Fatal("auth key leaked into URL query")
		}
		observedAuthKey = r.Header.Get("authkey")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"message":"msg91-request-013","type":"success"}`))
	}))
	defer server.Close()

	client, err := NewMSG91OTPClient(MSG91OTPConfig{
		BaseURL:    server.URL,
		AuthKey:    authKey,
		WidgetID:   "widget-owner",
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
		verifyBody string
		accessBody string
		want       error
	}{
		{
			name:       "verified",
			statusCode: http.StatusOK,
			verifyBody: `{"type":"success","access-token":"header.payload.signature-0123456789"}`,
			accessBody: `{"type":"success","message":"919876543210"}`,
		},
		{
			name:       "mismatched identifier",
			statusCode: http.StatusOK,
			verifyBody: `{"type":"success","access-token":"header.payload.signature-0123456789"}`,
			accessBody: `{"type":"success","message":"919876543211"}`,
			want:       ErrMSG91OTPInvalid,
		},
		{name: "missing access token", statusCode: http.StatusOK, verifyBody: `{"type":"success"}`, want: ErrMSG91Unavailable},
		{name: "invalid", statusCode: http.StatusOK, verifyBody: `{"type":"error","message":"OTP not match"}`, want: ErrMSG91OTPInvalid},
		{name: "expired", statusCode: http.StatusBadRequest, verifyBody: `{"type":"error","message":"OTP expired"}`, want: ErrMSG91OTPExpired},
		{name: "unavailable", statusCode: http.StatusBadGateway, verifyBody: `provider leaked +919876543210 and 123456`, want: ErrMSG91Unavailable},
		{name: "malformed", statusCode: http.StatusOK, verifyBody: `{`, want: ErrMSG91Unavailable},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			authKey := strings.Repeat("a", 24)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost {
					t.Fatalf("request = %s %s", r.Method, r.URL.Path)
				}
				if r.Header.Get("authkey") != authKey {
					t.Fatal("missing authkey header")
				}
				var payload map[string]string
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Fatal(err)
				}
				if r.URL.RawQuery != "" {
					t.Fatalf("OTP leaked into URL query: %q", r.URL.RawQuery)
				}
				switch r.URL.Path {
				case "/api/v5/widget/verifyOtp":
					if payload["widgetId"] != "widget-owner" ||
						payload["reqId"] != "msg91-request-013" ||
						payload["otp"] != "123456" {
						t.Fatalf("unexpected verify payload: %#v", payload)
					}
					w.WriteHeader(test.statusCode)
					_, _ = w.Write([]byte(test.verifyBody))
				case "/api/v5/widget/verifyAccessToken":
					if payload["access-token"] != "header.payload.signature-0123456789" {
						t.Fatal("unexpected access token payload")
					}
					_, _ = w.Write([]byte(test.accessBody))
				default:
					t.Fatalf("unexpected path %q", r.URL.Path)
				}
			}))
			defer server.Close()

			client, err := NewMSG91OTPClient(MSG91OTPConfig{
				BaseURL:    server.URL,
				AuthKey:    authKey,
				WidgetID:   "widget-owner",
				HTTPClient: server.Client(),
			})
			if err != nil {
				t.Fatal(err)
			}
			err = client.VerifyOTP(
				context.Background(),
				"msg91-request-013",
				"+919876543210",
				"123456",
			)
			if !errors.Is(err, test.want) {
				t.Fatalf("VerifyOTP error = %v, want %v", err, test.want)
			}
			if err != nil && (strings.Contains(err.Error(), "+919876543210") || strings.Contains(err.Error(), "123456")) {
				t.Fatalf("unsafe error: %v", err)
			}
		})
	}
}

func TestMSG91OTPClientReturnsProviderAttestedNormalizedPhone(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v5/widget/verifyOtp":
			_, _ = w.Write([]byte(`{"type":"success","access-token":"header.payload.signature-0123456789"}`))
		case "/api/v5/widget/verifyAccessToken":
			_, _ = w.Write([]byte(`{"type":"success","message":"919876543210"}`))
		default:
			t.Fatalf("unexpected path %q", r.URL.Path)
		}
	}))
	defer server.Close()

	client, err := NewMSG91OTPClient(MSG91OTPConfig{
		BaseURL:    server.URL,
		AuthKey:    strings.Repeat("a", 24),
		WidgetID:   "widget-owner",
		HTTPClient: server.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	phone, err := client.VerifyOTPIdentity(context.Background(), "msg91-request-013", "123456")
	if err != nil {
		t.Fatal(err)
	}
	if phone.E164 != "+919876543210" || phone.Region != "IN" {
		t.Fatalf("verified phone = %#v", phone)
	}
}

func TestMSG91OTPClientRejectsUnsafeConfigurationAndInputs(t *testing.T) {
	if _, err := NewMSG91OTPClient(MSG91OTPConfig{
		AuthKey:  "short",
		WidgetID: "widget-owner",
	}); !errors.Is(err, ErrMSG91Configuration) {
		t.Fatalf("short auth key error = %v", err)
	}
	client, err := NewMSG91OTPClient(MSG91OTPConfig{
		AuthKey:    strings.Repeat("a", 24),
		WidgetID:   "widget-owner",
		HTTPClient: &http.Client{Timeout: time.Second},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.SendOTP(context.Background(), "+14155550123"); !errors.Is(err, ErrMSG91Request) {
		t.Fatalf("non-India phone error = %v", err)
	}
	if err := client.VerifyOTP(
		context.Background(),
		"msg91-request-013",
		"+919876543210",
		"12 3456",
	); !errors.Is(err, ErrMSG91Request) {
		t.Fatalf("unsafe OTP error = %v", err)
	}
	if _, err := NewMSG91OTPClient(MSG91OTPConfig{
		BaseURL:  "http://msg91.example.test",
		AuthKey:  strings.Repeat("a", 24),
		WidgetID: "widget-owner",
	}); !errors.Is(err, ErrMSG91Configuration) {
		t.Fatalf("insecure remote endpoint error = %v", err)
	}
}

func TestMSG91OTPClientRefusesRedirectWithoutForwardingSecretsOrPayload(t *testing.T) {
	var (
		redirectedRequests int
		redirectedAuthKey  string
		redirectedBody     string
	)
	redirectTarget := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirectedRequests++
		redirectedAuthKey = r.Header.Get("authkey")
		body, _ := io.ReadAll(r.Body)
		redirectedBody = string(body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"type":"success","message":"unsafe-second-hop"}`))
	}))
	defer redirectTarget.Close()

	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, redirectTarget.URL+"/captured", http.StatusTemporaryRedirect)
	}))
	defer origin.Close()

	client, err := NewMSG91OTPClient(MSG91OTPConfig{
		BaseURL:    origin.URL,
		AuthKey:    strings.Repeat("a", 24),
		WidgetID:   "widget-owner",
		HTTPClient: origin.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.SendOTP(
		context.Background(),
		"+919876543210",
	); !errors.Is(err, ErrMSG91Unavailable) {
		t.Fatalf("redirect error = %v", err)
	}
	if redirectedRequests != 0 || redirectedAuthKey != "" || redirectedBody != "" {
		t.Fatalf(
			"redirect target received requests=%d authkey_present=%t body_present=%t",
			redirectedRequests,
			redirectedAuthKey != "",
			redirectedBody != "",
		)
	}
}
