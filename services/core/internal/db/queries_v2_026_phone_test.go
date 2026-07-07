package db

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestPhoneDigestValidationRejectsUnsafeQueryInputs(t *testing.T) {
	queries := New(nil)
	ctx := context.Background()
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)

	if err := queries.CreateProofSendDecision(ctx, CreateProofSendDecisionParams{
		ID:             "11111111-1111-4111-8111-111111111111",
		PhoneHMAC:      []byte("short-phone-hmac"),
		Purpose:        "login",
		Channel:        "sms",
		Status:         "queued",
		RiskDecisionID: "22222222-2222-4222-8222-222222222222",
		CreatedAt:      now,
		ExpiresAt:      now.Add(5 * time.Minute),
	}); err == nil {
		t.Fatalf("CreateProofSendDecision accepted unsafe phone HMAC")
	}

	if err := queries.CreateProofSendDecision(ctx, CreateProofSendDecisionParams{
		ID:                     "11111111-1111-4111-8111-111111111111",
		PhoneHMAC:              bytes.Repeat([]byte{0x42}, sha256.Size),
		ProviderMessageRefHash: []byte("raw-provider-ref"),
		Purpose:                "login",
		Channel:                "sms",
		Status:                 "queued",
		RiskDecisionID:         "22222222-2222-4222-8222-222222222222",
		CreatedAt:              now,
		ExpiresAt:              now.Add(5 * time.Minute),
	}); err == nil {
		t.Fatalf("CreateProofSendDecision accepted unsafe provider reference hash")
	}

	if _, err := queries.GetPhoneRiskByHMAC(ctx, []byte("short-phone-hmac")); err == nil {
		t.Fatalf("GetPhoneRiskByHMAC accepted unsafe phone HMAC")
	}

	if err := queries.UpsertPhoneRisk(ctx, UpsertPhoneRiskParams{
		PhoneHMAC:      []byte("short-phone-hmac"),
		RiskState:      "clear",
		RiskReasons:    []string{},
		Source:         "manual",
		EffectiveUntil: sql.NullTime{},
		LastCheckedAt:  now,
	}); err == nil {
		t.Fatalf("UpsertPhoneRisk accepted unsafe phone HMAC")
	}

	if _, err := queries.GetPhoneBlocklistByHMAC(ctx, []byte("short-phone-hmac")); err == nil {
		t.Fatalf("GetPhoneBlocklistByHMAC accepted unsafe phone HMAC")
	}

	if err := queries.UpsertPhoneRisk(ctx, UpsertPhoneRiskParams{
		PhoneHMAC:      bytes.Repeat([]byte{0x43}, sha256.Size),
		RiskState:      "clear",
		RiskReasons:    []string{"raw provider said +919999999999 failed"},
		Source:         "manual",
		EffectiveUntil: sql.NullTime{},
		LastCheckedAt:  now,
	}); err == nil {
		t.Fatalf("UpsertPhoneRisk accepted unsafe reason code")
	}
}

func TestAuthStateMutationsRequireSecurityEventWriteMarker(t *testing.T) {
	queries := New(nil)
	ctx := context.Background()
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)

	err := queries.CreateProofSendDecision(ctx, CreateProofSendDecisionParams{
		ID:                     "11111111-1111-4111-8111-111111111111",
		PhoneHMAC:              bytes.Repeat([]byte{0x42}, sha256.Size),
		Purpose:                "login",
		Channel:                "sms",
		Status:                 "queued",
		ProviderMessageRefHash: bytes.Repeat([]byte{0x43}, sha256.Size),
		RiskDecisionID:         "22222222-2222-4222-8222-222222222222",
		CreatedAt:              now,
		ExpiresAt:              now.Add(5 * time.Minute),
	})
	if !errors.Is(err, ErrAuthSecurityEventRequired) {
		t.Fatalf("CreateProofSendDecision err = %v, want ErrAuthSecurityEventRequired", err)
	}

	rows, err := queries.UpdateDeviceBindingStatus(ctx, UpdateDeviceBindingStatusParams{
		ID:       "33333333-3333-4333-8333-333333333333",
		ActorID:  "44444444-4444-4444-8444-444444444444",
		Status:   "revoked",
		TenantID: sql.NullString{String: "55555555-5555-4555-8555-555555555555", Valid: true},
	})
	if !errors.Is(err, ErrAuthSecurityEventRequired) || rows != 0 {
		t.Fatalf("UpdateDeviceBindingStatus rows=%d err=%v, want ErrAuthSecurityEventRequired and zero rows", rows, err)
	}
}

func TestAuthSecurityEventQueryRejectsUnsafeSafePayload(t *testing.T) {
	queries := New(nil)
	ctx := context.Background()
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	base := CreateAuthSecurityEventParams{
		EventID:                  "11111111-1111-4111-8111-111111111111",
		SchemaVersion:            "auth-security-event-v1",
		EventName:                "auth.raw_phone_accessed",
		PhoneHMAC:                bytes.Repeat([]byte{0x42}, sha256.Size),
		RequestID:                "22222222-2222-4222-8222-222222222222",
		IdempotencyRecordRefHash: bytes.Repeat([]byte{0x43}, sha256.Size),
		Result:                   "accepted",
		ReasonCode:               "none",
		RiskLevel:                "low",
		CreatedAt:                now,
	}

	for _, payload := range []string{
		`{"phone":"+919876543210"}`,
		`{"rawPhone":"+919876543210"}`,
		`{"phoneNumber":"+919876543210"}`,
		`{"provider_payload":{"status":"sent"}}`,
		`{"providerPayload":{"status":"sent"}}`,
		`{"verification_code":"123456"}`,
		`{"otpcode":"123456"}`,
		`{"oneTimePassword":"123456"}`,
		`{"TOTP":"123456"}`,
		`{"totpURI":"otpauth://totp/zapna"}`,
		`{"verificationCode":"123456"}`,
		`{"smsCode":"123456"}`,
		`{"passCode":"123456"}`,
		`{"mfaCode":"123456"}`,
		`{"securityCode":"123456"}`,
		`{"authCode":"123456"}`,
		`{"verificationPin":"123456"}`,
		`{"recoveryCode":"123456"}`,
		`{"confirmation_code":"123456"}`,
		`{"backup_pin":"123456"}`,
		`{"code":123456}`,
		`{"contact_ref":9876543210}`,
		`{"contact_ref":"+91 98765 43210"}`,
		`{"headers":["Set-Cookie: sid=secret; Path=/"]}`,
		`{"headers":["Cookie: sid=secret"]}`,
		`{"Set-Cookie":"sid=secret"}`,
		`{"token":"redacted"}`,
		`{"sessionToken":"redacted"}`,
		`{"clientToken":"redacted"}`,
		`{"user_agent":"Mozilla/5.0"}`,
		`{"userAgent":"Mozilla/5.0"}`,
		`{"User-Agent":"Mozilla/5.0"}`,
		`{"ua":"Mozilla/5.0"}`,
		`{"rawUserAgent":"redacted"}`,
		`{"requestUserAgent":"redacted"}`,
		`{"client":"Mozilla/5.0"}`,
		`{"request_body":{"raw":"body"}}`,
		`{"rawrequestbody":{"raw":"body"}}`,
		`{"rawresponsebody":{"raw":"body"}}`,
		`{"requestBody":{"raw":"body"}}`,
		`{"responseBody":{"raw":"body"}}`,
		`{"pincode":"560001"}`,
		`{"addressLine":"Bengaluru"}`,
		`{"apiKey":"redacted"}`,
		`{"APIKey":"redacted"}`,
		`{"apikey":"redacted"}`,
		`{"APIKEY":"redacted"}`,
		`{"authkey":"redacted"}`,
		`{"secret":"redacted"}`,
		`{"clientSecret":"redacted"}`,
		`{"privatekey":"redacted"}`,
		`{"providerpayload":"redacted"}`,
		`{"WebAuthn":"redacted"}`,
		`{"clientDataJSON":"redacted"}`,
		`{"attestationObject":"redacted"}`,
		`{"authenticatorData":"redacted"}`,
		`{"shippingAddress":"Bengaluru"}`,
		`{"billingAddressLine":"Bengaluru"}`,
		`{"phoneHmac":"redacted"}`,
		`{"ip-hash":"redacted"}`,
		`{"idempotencyRecordRefHash":"redacted"}`,
		`{"kratos_identity_id":"kratos-identity-raw"}`,
		`{"kratosSessionID":"kratos-session-raw"}`,
		`{"raw_kratos_session_id":"kratos-session-raw"}`,
		`{"rawKratosIdentityID":"kratos-identity-raw"}`,
		`{"kratos_identity_id_hash_prefix":"kratos-identity-raw"}`,
		`{"kratos_session_id_hash_prefix":"kratos-session-raw"}`,
		`{"kratosIdentityIDHashPrefix":"kratos-identity-raw"}`,
		`{"kratosSessionIDHashPrefix":"kratos-session-raw"}`,
		`{"ip_ref":"2001:db8::1"}`,
		`{"9876543210":"redacted"}`,
		`["not-an-object"]`,
	} {
		t.Run(payload, func(t *testing.T) {
			params := base
			params.SafePayload = payload
			if err := queries.CreateAuthSecurityEvent(ctx, params); err == nil {
				t.Fatalf("CreateAuthSecurityEvent accepted unsafe safe_payload %s", payload)
			}
		})
	}
}

func TestAuthSecurityEventQueryAcceptsSafeHMACPrefixPayloadWithPhoneLikeDigits(t *testing.T) {
	execDB := &recordingAuthSecurityEventExec{}
	queries := New(execDB)
	ctx := context.Background()
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)

	err := queries.CreateAuthSecurityEvent(ctx, CreateAuthSecurityEventParams{
		EventID:                  "11111111-1111-4111-8111-111111111111",
		SchemaVersion:            "auth-security-event-v1",
		EventName:                "auth.identity_adapter.denied",
		RequestID:                "22222222-2222-4222-8222-222222222222",
		IdempotencyRecordRefHash: bytes.Repeat([]byte{0x43}, sha256.Size),
		Result:                   "denied",
		ReasonCode:               "session_revoked",
		RiskLevel:                "low",
		SafePayload:              `{"kratos_session_id_hash_prefix":"hmac-sha256:aa8462945328","kratos_identity_id_hash_prefix":"hmac-sha256:bb8462945328"}`,
		CreatedAt:                now,
	})
	if err != nil {
		t.Fatalf("CreateAuthSecurityEvent rejected safe HMAC prefix payload: %v", err)
	}
	if !execDB.called {
		t.Fatalf("CreateAuthSecurityEvent did not reach insert after safe payload validation")
	}
}

type recordingAuthSecurityEventExec struct {
	called bool
}

func (r *recordingAuthSecurityEventExec) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	r.called = true
	return pgconn.NewCommandTag("INSERT 0 1"), nil
}
