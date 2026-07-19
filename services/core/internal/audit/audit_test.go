package audit

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

func TestAuditRejectsUnsafeSafeDiff(t *testing.T) {
	err := ValidateEntry(Entry{SafeDiff: map[string]any{"token": "Bearer abc.def.ghi"}})
	if !errors.Is(err, ErrUnsafeAuditValue) {
		t.Fatalf("expected unsafe audit value, got %v", err)
	}
}

func TestAuditRejectsV2026ForbiddenAuthSecurityFields(t *testing.T) {
	bearer := "Bearer abc.def.ghi"
	tests := []struct {
		name    string
		payload map[string]any
	}{
		{name: "raw otp", payload: map[string]any{"proof": "otp: 123456"}},
		{name: "raw token", payload: map[string]any{"raw_token": "token.secret.value"}},
		{name: "raw phone", payload: map[string]any{"phone": "+919876543210"}},
		{name: "full ip", payload: map[string]any{"ip_address": "203.0.113.42"}},
		{name: "provider secret", payload: map[string]any{"provider_secret": "msg91-secret"}},
		{name: "private key", payload: map[string]any{"key": "-----BEGIN PRIVATE KEY-----"}},
		{name: "full address", payload: map[string]any{"shipping": "221B Baker Street, Bengaluru 560001"}},
		{name: "provider payload", payload: map[string]any{"provider_payload": map[string]any{"status": "sent"}}},
		{name: "bearer token", payload: map[string]any{"authorization": "Bearer abc.def.ghi"}},
		{name: "refresh token", payload: map[string]any{"refresh_token": "refresh.secret.value"}},
		{name: "cookie", payload: map[string]any{"cookie": "sid=secret; Path=/"}},
		{name: "webauthn payload", payload: map[string]any{"webauthn_payload": map[string]any{"clientDataJSON": "raw"}}},
		{name: "standalone webauthn key", payload: map[string]any{"WebAuthn": "redacted"}},
		{name: "webauthn client data", payload: map[string]any{"clientDataJSON": "redacted"}},
		{name: "webauthn attestation object", payload: map[string]any{"attestationObject": "redacted"}},
		{name: "webauthn authenticator data", payload: map[string]any{"authenticatorData": "redacted"}},
		{name: "totp secret", payload: map[string]any{"totp_secret": "JBSWY3DPEHPK3PXP"}},
		{name: "standalone totp", payload: map[string]any{"TOTP": "123456"}},
		{name: "totp uri", payload: map[string]any{"totpURI": "otpauth://totp/zapna"}},
		{name: "nested array", payload: map[string]any{"events": []any{"Bearer abc.def.ghi"}}},
		{name: "structured otp", payload: map[string]any{"otp": "123456"}},
		{name: "collapsed otp code", payload: map[string]any{"otpcode": "123456"}},
		{name: "one time password", payload: map[string]any{"oneTimePassword": "123456"}},
		{name: "raw request body", payload: map[string]any{"request_body": map[string]any{"ok": true}}},
		{name: "collapsed raw request body", payload: map[string]any{"rawrequestbody": map[string]any{"ok": true}}},
		{name: "collapsed raw response body", payload: map[string]any{"rawresponsebody": map[string]any{"ok": true}}},
		{name: "typed map", payload: map[string]any{"metadata": map[string]string{"refresh_token": "secret"}}},
		{name: "typed slice", payload: map[string]any{"metadata": []string{"Bearer abc.def.ghi"}}},
		{name: "verification code", payload: map[string]any{"verification_code": "123456"}},
		{name: "camel verification code", payload: map[string]any{"verificationCode": "123456"}},
		{name: "camel sms code", payload: map[string]any{"smsCode": "123456"}},
		{name: "camel pass code", payload: map[string]any{"passCode": "123456"}},
		{name: "mfa code", payload: map[string]any{"mfaCode": "123456"}},
		{name: "security code", payload: map[string]any{"securityCode": "123456"}},
		{name: "auth code", payload: map[string]any{"authCode": "123456"}},
		{name: "verification pin", payload: map[string]any{"verificationPin": "123456"}},
		{name: "recovery code", payload: map[string]any{"recoveryCode": "123456"}},
		{name: "confirmation code", payload: map[string]any{"confirmation_code": "123456"}},
		{name: "backup pin", payload: map[string]any{"backup_pin": "123456"}},
		{name: "generic numeric code", payload: map[string]any{"code": "123456"}},
		{name: "generic numeric code as number", payload: map[string]any{"code": 123456}},
		{name: "generic numeric code as json number", payload: map[string]any{"code": json.Number("123456")}},
		{name: "set cookie key", payload: map[string]any{"set_cookie": "sid=secret"}},
		{name: "set-cookie key", payload: map[string]any{"Set-Cookie": "sid=secret"}},
		{name: "cookies key", payload: map[string]any{"cookies": []string{"sid=secret"}}},
		{name: "session token key", payload: map[string]any{"sessionToken": "redacted"}},
		{name: "client token key", payload: map[string]any{"clientToken": "redacted"}},
		{name: "cookie header value", payload: map[string]any{"headers": []string{"Set-Cookie: sid=secret; Path=/"}}},
		{name: "request cookie header value", payload: map[string]any{"headers": []string{"Cookie: sid=secret"}}},
		{name: "numeric phone-like value", payload: map[string]any{"contact_ref": 9876543210}},
		{name: "token key", payload: map[string]any{"token": "redacted"}},
		{name: "user agent key", payload: map[string]any{"user_agent": "Mozilla/5.0"}},
		{name: "camel raw phone key", payload: map[string]any{"rawPhone": "+919876543210"}},
		{name: "camel phone number key", payload: map[string]any{"phoneNumber": "+919876543210"}},
		{name: "camel refresh token key", payload: map[string]any{"refreshToken": "redacted"}},
		{name: "camel provider payload key", payload: map[string]any{"providerPayload": map[string]any{"status": "sent"}}},
		{name: "camel request body key", payload: map[string]any{"requestBody": map[string]any{"ok": true}}},
		{name: "camel response body key", payload: map[string]any{"responseBody": map[string]any{"ok": true}}},
		{name: "camel user agent key", payload: map[string]any{"userAgent": "Mozilla/5.0"}},
		{name: "hyphen user agent key", payload: map[string]any{"User-Agent": "Mozilla/5.0"}},
		{name: "ua alias key", payload: map[string]any{"ua": "Mozilla/5.0"}},
		{name: "raw user agent compound key", payload: map[string]any{"rawUserAgent": "redacted"}},
		{name: "request user agent compound key", payload: map[string]any{"requestUserAgent": "redacted"}},
		{name: "camel private key", payload: map[string]any{"privateKey": "redacted"}},
		{name: "pincode key", payload: map[string]any{"pincode": "560001"}},
		{name: "address line key", payload: map[string]any{"addressLine": "Bengaluru"}},
		{name: "api key", payload: map[string]any{"apiKey": "redacted"}},
		{name: "acronym api key", payload: map[string]any{"APIKey": "redacted"}},
		{name: "collapsed api key", payload: map[string]any{"apikey": "redacted"}},
		{name: "uppercase collapsed api key", payload: map[string]any{"APIKEY": "redacted"}},
		{name: "authkey", payload: map[string]any{"authkey": "redacted"}},
		{name: "secret key", payload: map[string]any{"secret": "redacted"}},
		{name: "compound client secret key", payload: map[string]any{"clientSecret": "redacted"}},
		{name: "collapsed private key", payload: map[string]any{"privatekey": "redacted"}},
		{name: "collapsed provider payload", payload: map[string]any{"providerpayload": "redacted"}},
		{name: "compound shipping address key", payload: map[string]any{"shippingAddress": "Bengaluru"}},
		{name: "compound billing address line key", payload: map[string]any{"billingAddressLine": "Bengaluru"}},
		{name: "formatted phone value", payload: map[string]any{"contact_ref": "+91 98765 43210"}},
		{name: "ipv6 value", payload: map[string]any{"ip_ref": "2001:db8::1"}},
		{name: "user agent value alias", payload: map[string]any{"client": "Mozilla/5.0"}},
		{name: "unsafe numeric map key", payload: map[string]any{"metadata": map[int]string{9876543210: "redacted"}}},
		{name: "raw phone bytes", payload: map[string]any{"metadata": []byte("+919876543210")}},
		{name: "raw phone byte array", payload: map[string]any{"metadata": [13]byte{'+', '9', '1', '9', '8', '7', '6', '5', '4', '3', '2', '1', '0'}}},
		{name: "struct raw phone bytes", payload: map[string]any{"metadata": struct {
			Phone []byte `json:"phone"`
		}{Phone: []byte("+919876543210")}}},
		{name: "struct raw phone byte array", payload: map[string]any{"metadata": struct {
			Phone [13]byte `json:"phone"`
		}{Phone: [13]byte{'+', '9', '1', '9', '8', '7', '6', '5', '4', '3', '2', '1', '0'}}}},
		{name: "normalized digest alias phone hmac", payload: map[string]any{"phoneHmac": "redacted"}},
		{name: "hyphen digest alias ip hash", payload: map[string]any{"ip-hash": "redacted"}},
		{name: "camel digest alias idempotency ref hash", payload: map[string]any{"idempotencyRecordRefHash": "redacted"}},
		{name: "camel struct projection", payload: map[string]any{"metadata": struct {
			RefreshToken string `json:"refreshToken"`
		}{RefreshToken: "redacted"}}},
		{name: "unsafe pointer value", payload: map[string]any{"metadata": &bearer}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateEntry(Entry{SafeDiff: test.payload})
			if !errors.Is(err, ErrUnsafeAuditValue) {
				t.Fatalf("expected unsafe audit value, got %v", err)
			}
		})
	}
}

func TestAuditAcceptsOpaqueIdentifiersWithPhoneLikeDigitRuns(t *testing.T) {
	err := ValidateSecurityEvent(SecurityEvent{
		EventID:         "02600000-0000-4000-8000-aa8462945328",
		SchemaVersion:   AuthSecurityEventSchemaVersion,
		EventName:       "auth.identity_adapter.denied",
		TenantID:        "02600000-0000-4000-8000-bb8462945328",
		ActorID:         "02600000-0000-4000-8000-cc8462945328",
		SessionID:       "zs_ec79769c-d78e91d6-64f74784-62945328",
		DeviceBindingID: "02600000-0000-4000-8000-dd8462945328",
		RequestID:       "02600000-0000-4000-8000-ee8462945328",
		Result:          "denied",
		ReasonCode:      "session_revoked",
		RiskLevel:       "low",
		Payload: map[string]any{
			"kratos_session_id_hash_prefix": "hmac-sha256:aa8462945328",
			"session_state":                 "revoked",
		},
	})
	if err != nil {
		t.Fatalf("opaque identifier values should be audit-safe: %v", err)
	}
}

func TestRequiredWriteFailsClosedWhenHighRiskWriterMissing(t *testing.T) {
	err := RequiredWrite(context.Background(), nil, Entry{HighRiskAbortable: true})
	if !errors.Is(err, ErrAuditWriteFailed) {
		t.Fatalf("expected nil high-risk audit writer to fail closed, got %v", err)
	}
}

func TestAuditHashesRequestFacts(t *testing.T) {
	ipHash, userAgentHash, deviceHash := SafeRequestFacts("10.0.0.1", "Mozilla", "device-1")
	for _, value := range []string{ipHash, userAgentHash, deviceHash} {
		if len(value) != len("sha256:")+64 {
			t.Fatalf("expected sha256 hash, got %q", value)
		}
	}
}

func TestRequiredWriteAbortsHighRiskAuditFailure(t *testing.T) {
	writerErr := errors.New("db down")
	writer := &MemoryWriter{Err: writerErr}
	err := RequiredWrite(context.Background(), writer, Entry{HighRiskAbortable: true})
	if !errors.Is(err, ErrAuditWriteFailed) {
		t.Fatalf("expected audit write failure, got %v", err)
	}
	if !errors.Is(err, writerErr) {
		t.Fatalf("expected audit write failure to preserve its cause, got %v", err)
	}
}

func TestRequiredWriteTxFailsClosedWithoutTransactionWriter(t *testing.T) {
	entry := Entry{
		TenantID:          "11111111-1111-4111-8111-111111111111",
		RequestID:         "22222222-2222-4222-8222-222222222222",
		ActorID:           "33333333-3333-4333-8333-333333333333",
		TargetID:          "44444444-4444-4444-8444-444444444444",
		Action:            "catalog.visibility.updated",
		Decision:          "allow",
		Reason:            "updated",
		RetentionClass:    RetentionClassOperationalAudit,
		HighRiskAbortable: true,
	}
	if err := RequiredWriteTx(context.Background(), nil, nil, entry); err == nil || !errors.Is(err, ErrAuditWriteFailed) {
		t.Fatalf("RequiredWriteTx missing writer/transaction error = %v, want audit write failure", err)
	}
}

func TestRequiredSecurityEventWriteAlwaysFailsClosed(t *testing.T) {
	writer := &MemorySecurityEventWriter{Err: errors.New("db down")}
	event := SecurityEvent{
		EventID:       "00000000-0000-4000-8000-000000000001",
		SchemaVersion: AuthSecurityEventSchemaVersion,
		EventName:     "auth.step_up.challenge_created",
		RequestID:     "00000000-0000-4000-8000-000000000002",
		Result:        "created",
		ReasonCode:    "none",
		RiskLevel:     "low",
	}

	err := RequiredSecurityEventWrite(context.Background(), writer, event)
	if !errors.Is(err, ErrAuditWriteFailed) {
		t.Fatalf("expected fail-closed security event write, got %v", err)
	}
}

func TestHiddenObjectAuditShape(t *testing.T) {
	entry := NewHiddenObjectDenied("req-1", "tenant-1", "customer", "actor-1", "customer.orders.read", "order", "order-1", map[string]any{"authz_outcome": "hidden_cross_tenant"})
	if entry.TenantID != "tenant-1" || entry.Decision != "deny" || entry.Action != "authorization.object_hidden.denied" {
		t.Fatalf("unexpected hidden audit entry: %#v", entry)
	}
}

func TestHiddenObjectAuditFailsClosedWithoutTenantContext(t *testing.T) {
	entry := NewHiddenObjectDenied("req-1", "", "customer", "actor-1", "customer.orders.read", "order", "order-1", map[string]any{"authz_outcome": "hidden_cross_tenant"})
	err := RequiredWrite(context.Background(), &MemoryWriter{}, entry)
	if !errors.Is(err, ErrAuditTenantRequired) {
		t.Fatalf("hidden object audit without tenant must fail closed before write, got %v", err)
	}
}
