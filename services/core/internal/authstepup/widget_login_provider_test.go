package authstepup

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMSG91WidgetLoginProviderVerifiesPhoneIssuesSessionAndEnrollsExactProof(t *testing.T) {
	now := time.Date(2026, 8, 13, 1, 10, 0, 0, time.UTC)
	msg91 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v5/widget/verifyOtp":
			_, _ = w.Write([]byte(`{"type":"success","access-token":"header.payload.signature-0123456789"}`))
		case "/api/v5/widget/verifyAccessToken":
			_, _ = w.Write([]byte(`{"type":"success","message":"919876543210"}`))
		default:
			t.Fatalf("unexpected MSG91 path %q", r.URL.Path)
		}
	}))
	defer msg91.Close()
	client, err := NewMSG91OTPClient(MSG91OTPConfig{
		BaseURL:    msg91.URL,
		AuthKey:    strings.Repeat("a", 24),
		WidgetID:   "widget",
		HTTPClient: msg91.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	phoneHasher := NewPhoneHasher([]byte("0123456789abcdef0123456789abcdef"))
	phoneHMAC, _ := phoneHasher.HMAC(NormalizedPhone{E164: "+919876543210", Region: "IN"})
	referenceHasher, _ := NewReferenceHasher([]byte("abcdef0123456789abcdef0123456789"))
	enrollment := &recordingWidgetEnrollment{}
	provider := &MSG91WidgetLoginProvider{
		MSG91:            client,
		PhoneHasher:      phoneHasher,
		ReferenceHasher:  referenceHasher,
		AccountResolver:  fixedWidgetAccountResolver{result: OTPAccountLookupResult{Known: true, ActorID: "11111111-1111-4111-8111-111111111111", ActorType: ActorTypeTenantMember, TenantID: "22222222-2222-4222-8222-222222222222"}},
		SessionIssuer:    fixedWidgetSessionIssuer{token: "native-session-token-0123456789"},
		DeviceEnrollment: enrollment,
		EvidenceResolver: fixedWidgetEvidenceResolver{result: ResolvedSessionEvidence{Evidence: KratosEvidence{
			KratosIdentityID:   "33333333-3333-4333-8333-333333333333",
			RawKratosSessionID: "kratos-session-0123456789",
			AssuranceLevel:     AssuranceLevel1,
			AuthTime:           now,
			AuthenticatedAt:    now,
			ExpiresAt:          now.Add(time.Hour),
			ActiveMethods:      []ProofMethod{ProofMethodPassword},
			IdentityState:      IdentityStateActive,
			SessionState:       SessionStateActive,
		}}},
		CustomerTenantID: "22222222-2222-4222-8222-222222222222",
		Now:              func() time.Time { return now },
	}
	result, err := provider.VerifyOTPFlow(context.Background(), OTPProviderVerifyRequest{
		ProofFlowRef:       "flow",
		OTPCode:            "123456",
		DeviceBindingProof: "v1:44444444-4444-4444-8444-444444444444:YWJjZGVmZ2hpamtsbW5vcHFyc3R1dnd4eXoxMjM0NTY",
		RequestID:          "request-1",
		IdempotencyKeyHash: "safe-key-hash",
		ClientSurface:      "picker_app",
		AppVersion:         "1.0.0",
		RuntimeVersion:     "1.0.0",
		SendDecision: ProofSendDecisionRecord{
			PhoneHMAC:          phoneHMAC,
			Purpose:            ProofPurposeLogin,
			Status:             ProofSendStatusSent,
			ProviderMessageRef: "msg91-request-013",
			ClientSurface:      "picker_app",
			ActorID:            "11111111-1111-4111-8111-111111111111",
			TenantID:           "22222222-2222-4222-8222-222222222222",
			ExpiresAt:          now.Add(5 * time.Minute),
		},
	})
	if err != nil || result.Status != OTPVerifyStatusVerified ||
		result.SessionToken != "native-session-token-0123456789" ||
		result.DeviceBindingID != "44444444-4444-4444-8444-444444444444" {
		t.Fatalf("result=%#v err=%v", result, err)
	}
	if enrollment.request.RawSessionEvidence != "Bearer native-session-token-0123456789" ||
		enrollment.request.ClientSurface != "picker_app" ||
		enrollment.request.DeviceBindingID != result.DeviceBindingID {
		t.Fatalf("enrollment=%#v", enrollment.request)
	}
}

func TestMSG91WidgetLoginProviderRefreshesCommittedHandoffWithoutReverifyingOTPOrReenrolling(t *testing.T) {
	now := time.Date(2026, 8, 13, 1, 10, 0, 0, time.UTC)
	phoneHasher := NewPhoneHasher([]byte("0123456789abcdef0123456789abcdef"))
	phoneHMAC, _ := phoneHasher.HMAC(NormalizedPhone{E164: "+919876543210", Region: "IN"})
	referenceHasher, _ := NewReferenceHasher([]byte("abcdef0123456789abcdef0123456789"))
	provider := &MSG91WidgetLoginProvider{
		PhoneHasher:      phoneHasher,
		ReferenceHasher:  referenceHasher,
		SessionIssuer:    fixedWidgetSessionIssuer{token: "replacement-session-token-012345"},
		EvidenceResolver: fixedWidgetEvidenceResolver{result: ResolvedSessionEvidence{Evidence: KratosEvidence{
			KratosIdentityID:   "33333333-3333-4333-8333-333333333333",
			RawKratosSessionID: "replacement-kratos-session-012345",
			AssuranceLevel:     AssuranceLevel1,
			AuthTime:           now,
			AuthenticatedAt:    now,
			ExpiresAt:          now.Add(time.Hour),
			ActiveMethods:      []ProofMethod{ProofMethodPassword},
			IdentityState:      IdentityStateActive,
			SessionState:       SessionStateActive,
		}}},
		CustomerTenantID: "22222222-2222-4222-8222-222222222222",
		Now:              func() time.Time { return now },
	}
	result, err := provider.RefreshVerifiedOTPFlow(context.Background(), OTPProviderRefreshRequest{
		PhoneE164:          "+919876543210",
		DeviceBindingProof: "v1:44444444-4444-4444-8444-444444444444:YWJjZGVmZ2hpamtsbW5vcHFyc3R1dnd4eXoxMjM0NTY",
		RequestID:          "request-refresh",
		ClientSurface:      "picker_app",
		AppVersion:         "1.0.0",
		RuntimeVersion:     "1.0.0",
		SendDecision: ProofSendDecisionRecord{
			PhoneHMAC:     phoneHMAC,
			Purpose:       ProofPurposeLogin,
			Status:        ProofSendStatusFlowCompleted,
			ClientSurface: "picker_app",
			ActorID:       "11111111-1111-4111-8111-111111111111",
			TenantID:      "22222222-2222-4222-8222-222222222222",
			ExpiresAt:     now.Add(5 * time.Minute),
		},
		Handoff: OTPVerifiedHandoffRecord{
			TenantID:        "22222222-2222-4222-8222-222222222222",
			Purpose:         ProofPurposeLogin,
			ActorID:         "11111111-1111-4111-8111-111111111111",
			ActorType:       ActorTypeTenantMember,
			DeviceBindingID: "44444444-4444-4444-8444-444444444444",
		},
	})
	if err != nil || result.Status != OTPVerifyStatusVerified ||
		result.SessionToken != "replacement-session-token-012345" {
		t.Fatalf("result=%#v err=%v", result, err)
	}
	if provider.MSG91 != nil || provider.AccountResolver != nil || provider.DeviceEnrollment != nil {
		t.Fatal("refresh test unexpectedly configured first-verification-only dependencies")
	}
}

type fixedWidgetAccountResolver struct {
	result OTPAccountLookupResult
}

func (r fixedWidgetAccountResolver) LookupActorByPhone(context.Context, OTPAccountLookupRequest) (OTPAccountLookupResult, error) {
	return r.result, nil
}

type fixedWidgetSessionIssuer struct {
	token string
}

func (i fixedWidgetSessionIssuer) IssueWidgetIdentitySession(context.Context, WidgetIdentitySessionRequest) (WidgetIdentitySession, error) {
	return WidgetIdentitySession{SessionToken: i.token}, nil
}

type recordingWidgetEnrollment struct {
	request DeviceBindingEnrollmentRequest
}

func (e *recordingWidgetEnrollment) EnrollDevice(_ context.Context, request DeviceBindingEnrollmentRequest) (DeviceBindingEnrollmentResponse, error) {
	e.request = request
	var decoded DeviceBindingEnrollmentRequest
	if err := json.Unmarshal(request.Body, &decoded); err != nil {
		return DeviceBindingEnrollmentResponse{}, err
	}
	return DeviceBindingEnrollmentResponse{DeviceBindingID: request.DeviceBindingID, ClientSurface: request.ClientSurface}, nil
}

type fixedWidgetEvidenceResolver struct {
	result ResolvedSessionEvidence
}

func (r fixedWidgetEvidenceResolver) ResolveSessionEvidence(context.Context, SessionEvidenceRequest) (ResolvedSessionEvidence, error) {
	return r.result, nil
}
