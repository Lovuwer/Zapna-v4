package authstepup

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
)

func TestSecurityEventBuildersCoverSpecEvents(t *testing.T) {
	for _, name := range []SecurityEventName{
		EventAuthOTPRequested,
		EventAuthOTPVerified,
		EventAuthOTPFailed,
		EventAuthIdentityAdapterAccepted,
		EventAuthIdentityAdapterDenied,
		EventAuthIdentityAdapterReconciled,
		EventAuthStepUpChallengeCreated,
		EventAuthStepUpProofVerified,
		EventAuthStepUpDenied,
		EventAuthStepUpConsumed,
		EventAuthTwoPersonRequested,
		EventAuthTwoPersonApproved,
		EventAuthSupportRecoveryOpened,
		EventAuthSupportRecoveryExecuted,
		EventAuthSupportRecoveryRolledBack,
		EventAuthRawPhoneAccessed,
		EventAuthRegistryChanged,
	} {
		t.Run(string(name), func(t *testing.T) {
			event, err := NewSecurityEvent(name, completeSecurityEventInput())
			if err != nil {
				t.Fatalf("NewSecurityEvent: %v", err)
			}
			if event.SchemaVersion != audit.AuthSecurityEventSchemaVersion {
				t.Fatalf("SchemaVersion = %q, want %q", event.SchemaVersion, audit.AuthSecurityEventSchemaVersion)
			}
			if event.EventName != string(name) {
				t.Fatalf("EventName = %q, want %q", event.EventName, name)
			}
			if event.RequestID == "" || event.EventID == "" {
				t.Fatalf("event identifiers must be populated: %#v", event)
			}
			if err := audit.ValidateSecurityEvent(event); err != nil {
				t.Fatalf("ValidateSecurityEvent: %v", err)
			}

			body, err := json.Marshal(event.Payload)
			if err != nil {
				t.Fatalf("marshal payload: %v", err)
			}
			for _, forbidden := range []string{
				"+919876543210",
				"123456",
				"Bearer",
				"203.0.113.42",
				"provider_payload",
				"clientDataJSON",
				"totp_secret",
			} {
				if strings.Contains(string(body), forbidden) {
					t.Fatalf("payload leaked forbidden value %q: %s", forbidden, body)
				}
			}
		})
	}
}

func TestRawPhoneAccessEventIncludesProviderPurposeAndNoPhoneValue(t *testing.T) {
	input := completeSecurityEventInput()
	input.Payload["provider"] = "msg91"
	input.Payload["purpose"] = "login"

	event, err := NewSecurityEvent(EventAuthRawPhoneAccessed, input)
	if err != nil {
		t.Fatalf("NewSecurityEvent: %v", err)
	}
	if event.Payload["provider"] != "msg91" || event.Payload["purpose"] != "login" {
		t.Fatalf("raw phone access payload missing provider or purpose: %#v", event.Payload)
	}
	if _, ok := event.Payload["phone"]; ok {
		t.Fatalf("raw phone access payload contains phone field: %#v", event.Payload)
	}

	input.Payload["phone"] = "+919876543210"
	_, err = NewSecurityEvent(EventAuthRawPhoneAccessed, input)
	if !errors.Is(err, audit.ErrUnsafeAuditValue) {
		t.Fatalf("expected unsafe raw phone payload rejection, got %v", err)
	}
}

func TestStepUpSecurityEventPayloadDoesNotCopyRawDeviceBindingID(t *testing.T) {
	for _, name := range []SecurityEventName{EventAuthStepUpDenied, EventAuthStepUpConsumed} {
		t.Run(string(name), func(t *testing.T) {
			input := completeSecurityEventInput()
			input.Payload["device_binding_id"] = input.DeviceBindingID
			event, err := NewSecurityEvent(name, input)
			if err != nil {
				t.Fatalf("NewSecurityEvent: %v", err)
			}
			if event.DeviceBindingID != input.DeviceBindingID {
				t.Fatalf("top-level DeviceBindingID = %q, want structured audit column", event.DeviceBindingID)
			}
			if got, ok := event.Payload["device_binding_id"]; ok {
				t.Fatalf("payload copied raw device_binding_id = %v", got)
			}
			ref, ok := event.Payload["device_binding_id_hash_prefix"].(string)
			if !ok || !strings.HasPrefix(ref, "sha256:") {
				t.Fatalf("device_binding_id_hash_prefix = %#v, want safe hash prefix", event.Payload["device_binding_id_hash_prefix"])
			}
			body, err := json.Marshal(event.Payload)
			if err != nil {
				t.Fatalf("marshal payload: %v", err)
			}
			if strings.Contains(string(body), input.DeviceBindingID) {
				t.Fatalf("payload leaked raw device binding ID: %s", body)
			}
		})
	}
}

func TestStepUpSecurityEventPayloadDropsRawDeviceBindingIDWhenStructuredColumnMissing(t *testing.T) {
	input := completeSecurityEventInput()
	input.DeviceBindingID = ""
	input.Payload["device_binding_id"] = "00000000-0000-4000-8000-000000026099"

	event, err := NewSecurityEvent(EventAuthStepUpDenied, input)
	if err != nil {
		t.Fatalf("NewSecurityEvent: %v", err)
	}
	if _, ok := event.Payload["device_binding_id"]; ok {
		t.Fatalf("payload copied raw device_binding_id without structured column: %#v", event.Payload)
	}
	if _, ok := event.Payload["device_binding_id_hash_prefix"]; ok {
		t.Fatalf("payload added device hash prefix without structured column: %#v", event.Payload)
	}
	body, err := json.Marshal(event.Payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	if strings.Contains(string(body), "00000000-0000-4000-8000-000000026099") {
		t.Fatalf("payload leaked raw device binding ID: %s", body)
	}
}

func TestTwoPersonSecurityEventPayloadOmitsRawSessionAndDeviceEvidence(t *testing.T) {
	for _, name := range []SecurityEventName{EventAuthTwoPersonRequested, EventAuthTwoPersonApproved} {
		t.Run(string(name), func(t *testing.T) {
			input := completeSecurityEventInput()
			input.Payload["session_id"] = input.SessionID
			input.Payload["device_binding_id"] = input.DeviceBindingID

			event, err := NewSecurityEvent(name, input)
			if err != nil {
				t.Fatalf("NewSecurityEvent: %v", err)
			}
			if got, ok := event.Payload["session_id"]; ok {
				t.Fatalf("two-person payload copied raw session_id = %v", got)
			}
			if got, ok := event.Payload["device_binding_id"]; ok {
				t.Fatalf("two-person payload copied raw device_binding_id = %v", got)
			}
			if _, ok := event.Payload["device_binding_id_hash_prefix"]; ok {
				t.Fatalf("two-person payload included device evidence hash: %#v", event.Payload)
			}
			body, err := json.Marshal(event.Payload)
			if err != nil {
				t.Fatalf("marshal payload: %v", err)
			}
			if strings.Contains(string(body), input.SessionID) || strings.Contains(string(body), input.DeviceBindingID) {
				t.Fatalf("two-person payload leaked raw evidence: %s", body)
			}
		})
	}
}

func TestFailClosedSecurityEventHelpersAbortAuthMutations(t *testing.T) {
	for _, test := range securityEventHelperCases() {
		t.Run(test.name, func(t *testing.T) {
			event, err := NewSecurityEvent(test.eventName, completeSecurityEventInput())
			if err != nil {
				t.Fatalf("NewSecurityEvent: %v", err)
			}
			writer := &audit.MemorySecurityEventWriter{Err: errors.New("audit sink down")}
			mutated := false
			err = test.call(context.Background(), writer, event, func(context.Context) error {
				mutated = true
				return nil
			})
			if !errors.Is(err, audit.ErrAuditWriteFailed) {
				t.Fatalf("expected fail-closed audit error, got %v", err)
			}
			if mutated {
				t.Fatalf("mutation ran after failed audit write")
			}
		})
	}
}

func TestFailClosedSecurityEventTxHelpersUseCallerTransaction(t *testing.T) {
	for _, test := range securityEventTxHelperCases() {
		t.Run(test.name, func(t *testing.T) {
			event, err := NewSecurityEvent(test.eventName, completeSecurityEventInput())
			if err != nil {
				t.Fatalf("NewSecurityEvent: %v", err)
			}
			writer := &audit.MemorySecurityEventWriter{}
			tx := fakeSecurityEventTx{}
			mutated := false

			err = test.call(context.Background(), writer, tx, event, func(_ context.Context, mutationTx db.Tx) error {
				mutated = true
				if mutationTx != tx {
					t.Fatalf("mutation did not receive caller transaction")
				}
				return nil
			})
			if err != nil {
				t.Fatalf("transaction security event helper: %v", err)
			}
			if !mutated || len(writer.Events) != 1 {
				t.Fatalf("transaction audit-before-mutation contract failed mutated=%t events=%d", mutated, len(writer.Events))
			}
		})
	}
}

func TestFailClosedSecurityEventTxHelpersAbortOnAuditFailure(t *testing.T) {
	event, err := NewSecurityEvent(EventAuthStepUpChallengeCreated, completeSecurityEventInput())
	if err != nil {
		t.Fatalf("NewSecurityEvent: %v", err)
	}
	writer := &audit.MemorySecurityEventWriter{Err: errors.New("audit sink down")}
	mutated := false
	err = RequireStepUpChallengeCreationSecurityEventTx(context.Background(), writer, fakeSecurityEventTx{}, event, func(context.Context, db.Tx) error {
		mutated = true
		return nil
	})
	if !errors.Is(err, audit.ErrAuditWriteFailed) {
		t.Fatalf("expected fail-closed audit error, got %v", err)
	}
	if mutated {
		t.Fatalf("transaction mutation ran after failed audit write")
	}
}

func TestNonTxSecurityEventHelpersRejectStateChangingMutation(t *testing.T) {
	event, err := NewSecurityEvent(EventAuthStepUpChallengeCreated, completeSecurityEventInput())
	if err != nil {
		t.Fatalf("NewSecurityEvent: %v", err)
	}
	writer := &audit.MemorySecurityEventWriter{}
	mutated := false

	err = RequireStepUpChallengeCreationSecurityEvent(context.Background(), writer, event, func(context.Context) error {
		mutated = true
		return nil
	})
	if !errors.Is(err, audit.ErrAuditWriteFailed) {
		t.Fatalf("expected non-transactional helper to fail closed, got %v", err)
	}
	if mutated || len(writer.Events) != 0 {
		t.Fatalf("non-transactional helper wrote or mutated mutated=%t events=%d", mutated, len(writer.Events))
	}
}

func TestFailClosedSecurityEventHelpersRequireMutationCallback(t *testing.T) {
	event, err := NewSecurityEvent(EventAuthStepUpChallengeCreated, completeSecurityEventInput())
	if err != nil {
		t.Fatalf("NewSecurityEvent: %v", err)
	}

	err = RequireStepUpChallengeCreationSecurityEvent(context.Background(), &audit.MemorySecurityEventWriter{}, event, nil)
	if err == nil {
		t.Fatalf("nil mutation callback was accepted")
	}
}

func TestSecurityEventRejectsRawBodiesAndStructuredSecrets(t *testing.T) {
	for _, payload := range []map[string]any{
		{"otp": "123456"},
		{"otpcode": "123456"},
		{"oneTimePassword": "123456"},
		{"TOTP": "123456"},
		{"totpURI": "otpauth://totp/zapna"},
		{"code": "123456"},
		{"code": 123456},
		{"code": json.Number("123456")},
		{"verification_code": "123456"},
		{"mfaCode": "123456"},
		{"verificationPin": "123456"},
		{"recoveryCode": "123456"},
		{"confirmation_code": "123456"},
		{"backup_pin": "123456"},
		{"request_body": map[string]any{"value": "redacted"}},
		{"rawrequestbody": map[string]any{"value": "redacted"}},
		{"rawresponsebody": map[string]any{"value": "redacted"}},
		{"provider_response": map[string]string{"status": "sent"}},
		{"WebAuthn": "redacted"},
		{"clientDataJSON": "redacted"},
		{"attestationObject": "redacted"},
		{"authenticatorData": "redacted"},
		{"set_cookie": "sid=secret"},
		{"Set-Cookie": "sid=secret"},
		{"headers": []string{"Set-Cookie: sid=secret; Path=/"}},
		{"headers": []string{"Cookie: sid=secret"}},
		{"contact_ref": 9876543210},
		{"token": "redacted"},
		{"sessionToken": "redacted"},
		{"user_agent": "Mozilla/5.0"},
		{"rawUserAgent": "redacted"},
		{"metadata": []byte("+919876543210")},
		{"metadata": struct {
			Phone []byte `json:"phone"`
		}{Phone: []byte("+919876543210")}},
		{"phoneHmac": "redacted"},
		{"APIKey": "redacted"},
		{"apikey": "redacted"},
		{"privatekey": "redacted"},
		{"providerpayload": "redacted"},
		{"metadata": []string{"Bearer abc.def.ghi"}},
	} {
		t.Run("", func(t *testing.T) {
			input := completeSecurityEventInput()
			input.Payload = payload
			_, err := NewSecurityEvent(EventAuthOTPRequested, input)
			if !errors.Is(err, audit.ErrUnsafeAuditValue) {
				t.Fatalf("expected unsafe payload rejection, got %v", err)
			}
		})
	}
}

func completeSecurityEventInput() SecurityEventInput {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	return SecurityEventInput{
		EventID:                  "00000000-0000-4000-8000-000000026001",
		TenantID:                 "00000000-0000-4000-8000-000000026002",
		ActorID:                  "00000000-0000-4000-8000-000000026003",
		SessionID:                "zapna-session-026001",
		DeviceBindingID:          "00000000-0000-4000-8000-000000026004",
		PhoneHMAC:                testDigest("phone-hmac"),
		IPHash:                   testDigest("ip-hash"),
		ActionKey:                "tenant.payout.write",
		TargetHash:               "hmac-sha256:target-026001",
		CaseID:                   "00000000-0000-4000-8000-000000026005",
		RequestID:                "00000000-0000-4000-8000-000000026006",
		IdempotencyRecordRefHash: testDigest("idempotency-ref"),
		Result:                   "created",
		ReasonCode:               "none",
		RiskLevel:                "low",
		CreatedAt:                now,
		Payload: map[string]any{
			"purpose":                        "login",
			"retry_after_seconds":            0,
			"proof_flow_ref_hash_prefix":     "hmac-sha256:proof",
			"kratos_identity_id_hash_prefix": "hmac-sha256:111111111111",
			"kratos_session_id_hash_prefix":  "hmac-sha256:222222222222",
			"assurance_level":                "aal2",
			"expires_at":                     now.Add(5 * time.Minute).Format(time.RFC3339),
			"challenge_id":                   "00000000-0000-4000-8000-000000026007",
			"capability":                     "tenant.payout.write",
			"registry_version":               "2026-06-29T00:00:00Z",
			"nonce_hash_prefix":              "hmac-sha256:nonce",
			"proof_method":                   "otp",
			"jti_hash_prefix":                "hmac-sha256:jti",
			"consuming_request_id":           "00000000-0000-4000-8000-000000026008",
			"requester_actor_id":             "00000000-0000-4000-8000-000000026009",
			"approver_actor_id":              "00000000-0000-4000-8000-000000026010",
			"target_actor_id":                "00000000-0000-4000-8000-000000026011",
			"risk_state_before":              "support_review",
			"risk_state_after":               "clear",
			"producer":                       "proof_dispatch",
			"provider":                       "msg91",
			"enforcement_mode":               "enforce",
			"changed_by":                     "migration",
		},
	}
}

type securityEventHelperCase struct {
	name      string
	eventName SecurityEventName
	call      func(context.Context, audit.SecurityEventWriter, audit.SecurityEvent, SecurityEventMutation) error
}

func securityEventHelperCases() []securityEventHelperCase {
	return []securityEventHelperCase{
		{name: "proof dispatch", eventName: EventAuthOTPRequested, call: RequireProofDispatchSecurityEvent},
		{name: "adapter context mutation", eventName: EventAuthIdentityAdapterAccepted, call: RequireAdapterContextMutationSecurityEvent},
		{name: "step-up challenge creation", eventName: EventAuthStepUpChallengeCreated, call: RequireStepUpChallengeCreationSecurityEvent},
		{name: "token issuance", eventName: EventAuthStepUpProofVerified, call: RequireTokenIssuanceSecurityEvent},
		{name: "token consumption", eventName: EventAuthStepUpConsumed, call: RequireTokenConsumptionSecurityEvent},
		{name: "support recovery execution", eventName: EventAuthSupportRecoveryExecuted, call: RequireSupportRecoveryExecutionSecurityEvent},
		{name: "two-person approval execution", eventName: EventAuthTwoPersonApproved, call: RequireTwoPersonApprovalExecutionSecurityEvent},
	}
}

type securityEventTxHelperCase struct {
	name      string
	eventName SecurityEventName
	call      func(context.Context, audit.SecurityEventTxWriter, db.Tx, audit.SecurityEvent, SecurityEventTxMutation) error
}

func securityEventTxHelperCases() []securityEventTxHelperCase {
	return []securityEventTxHelperCase{
		{name: "proof dispatch", eventName: EventAuthOTPRequested, call: RequireProofDispatchSecurityEventTx},
		{name: "adapter context mutation", eventName: EventAuthIdentityAdapterAccepted, call: RequireAdapterContextMutationSecurityEventTx},
		{name: "step-up challenge creation", eventName: EventAuthStepUpChallengeCreated, call: RequireStepUpChallengeCreationSecurityEventTx},
		{name: "token issuance", eventName: EventAuthStepUpProofVerified, call: RequireTokenIssuanceSecurityEventTx},
		{name: "token consumption", eventName: EventAuthStepUpConsumed, call: RequireTokenConsumptionSecurityEventTx},
		{name: "support recovery execution", eventName: EventAuthSupportRecoveryExecuted, call: RequireSupportRecoveryExecutionSecurityEventTx},
		{name: "two-person approval execution", eventName: EventAuthTwoPersonApproved, call: RequireTwoPersonApprovalExecutionSecurityEventTx},
	}
}

type fakeSecurityEventTx struct{}

func (fakeSecurityEventTx) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

func (fakeSecurityEventTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("fake transaction query is not implemented")
}

func (fakeSecurityEventTx) QueryRow(context.Context, string, ...any) pgx.Row {
	return nil
}

func (fakeSecurityEventTx) Commit(context.Context) error {
	return nil
}

func (fakeSecurityEventTx) Rollback(context.Context) error {
	return nil
}
