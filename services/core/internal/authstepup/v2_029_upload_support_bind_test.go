package authstepup

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
)

const (
	v2029SupportTestActorID   = "11111111-1111-4111-8111-111111111111"
	v2029SupportTestCaseID    = "22222222-2222-4222-8222-222222222222"
	v2029SupportTestUploadID  = "33333333-3333-4333-8333-333333333333"
	v2029SupportTestRequestID = "44444444-4444-4444-8444-444444444444"
	v2029SupportTestApproval  = "55555555-5555-4555-8555-555555555555"
	v2029SupportTestTenantID  = "66666666-6666-4666-8666-666666666666"
)

func TestV2029UploadSupportBindRequestHasNoCallerScopeAuthority(t *testing.T) {
	for name, typ := range map[string]reflect.Type{
		"bind":    reflect.TypeOf(V2029UploadSupportBindRequest{}),
		"resolve": reflect.TypeOf(V2029UploadSupportResolveRequest{}),
		"revoke":  reflect.TypeOf(V2029UploadSupportRevokeRequest{}),
	} {
		for _, forbidden := range []string{"TenantID", "StoreID", "OutletID", "TargetHash", "Capability", "ActionKey"} {
			if _, ok := typ.FieldByName(forbidden); ok {
				t.Fatalf("V2029UploadSupport%sRequest exposes caller authority field %s", name, forbidden)
			}
		}
	}

	request := V2029UploadSupportBindRequest{
		ActorID:            v2029SupportTestActorID,
		CaseID:             v2029SupportTestCaseID,
		UploadID:           v2029SupportTestUploadID,
		TwoPersonRequestID: v2029SupportTestApproval,
		RequestContextID:   v2029SupportTestRequestID,
	}
	if err := validateV2029UploadSupportBindRequest(request); err != nil {
		t.Fatalf("validateV2029UploadSupportBindRequest: %v", err)
	}

	request.ActorID = ""
	if err := validateV2029UploadSupportBindRequest(request); err == nil {
		t.Fatal("empty authenticated actor accepted")
	}
}

func TestV2029UploadSupportTargetUsesOnlyAuthoritativeResourceFields(t *testing.T) {
	target := v2029UploadSupportTarget(v2029SupportTestActorID, v2029SupportTestUploadID, v2029SupportTestTenantID)
	canonical, err := CanonicalTargetJSON(target)
	if err != nil {
		t.Fatalf("CanonicalTargetJSON: %v", err)
	}
	want := `{"action_key":"v2_029_upload_support_case_bind","actor_id":"11111111-1111-4111-8111-111111111111","binding":"resource","case_id":null,"owner_actor_id":null,"target_id":"33333333-3333-4333-8333-333333333333","target_type":"upload_metadata","tenant_id":"66666666-6666-4666-8666-666666666666","v":"auth-target-v1"}`
	if canonical != want {
		t.Fatalf("canonical target = %s, want %s", canonical, want)
	}
}

func TestV2029UploadSupportBindAuditIsBoundedAndPIISafe(t *testing.T) {
	now := time.Date(2026, 7, 11, 12, 0, 0, 0, time.UTC)
	entry := v2029UploadSupportBindAuditEntry(V2029UploadSupportCaseBinding{
		CaseID:                v2029SupportTestCaseID,
		TenantID:              v2029SupportTestTenantID,
		StoreID:               "77777777-7777-4777-8777-777777777777",
		OutletID:              "88888888-8888-4888-8888-888888888888",
		UploadID:              v2029SupportTestUploadID,
		BinderActorID:         v2029SupportTestActorID,
		BindingVersion:        1,
		ConsumedBindRequestID: v2029SupportTestApproval,
	}, v2029SupportTestRequestID, now)

	if err := audit.ValidateEntry(entry); err != nil {
		t.Fatalf("ValidateEntry: %v", err)
	}
	if entry.Action != V2029UploadSupportBindAuditAction || entry.TenantID != v2029SupportTestTenantID || entry.TargetID != v2029SupportTestUploadID {
		t.Fatalf("audit binding fields = %#v", entry)
	}
	for _, forbidden := range []string{"target_hash", "storage_reference", "filename", "phone", "evidence"} {
		if _, ok := entry.SafeDiff[forbidden]; ok {
			t.Fatalf("audit safe diff contains forbidden key %q", forbidden)
		}
	}
}

func TestV2029UploadSupportResolveMalformedLookupIsHidden(t *testing.T) {
	store := &PostgresV2029UploadSupportCaseStore{}
	for _, request := range []V2029UploadSupportResolveRequest{
		{},
		{ActorID: v2029SupportTestActorID, CaseID: "not-a-case", UploadID: v2029SupportTestUploadID, RequestContextID: v2029SupportTestRequestID},
		{ActorID: v2029SupportTestActorID, CaseID: v2029SupportTestCaseID, UploadID: "", RequestContextID: v2029SupportTestRequestID},
	} {
		metadata, decision, err := store.Resolve(context.Background(), request)
		if err != nil {
			t.Fatalf("Resolve(%#v) exposed an internal validation error: %v", request, err)
		}
		if decision.Allowed || decision.Code != CodePermissionDenied || metadata.UploadID != "" {
			t.Fatalf("Resolve(%#v) metadata=%#v decision=%#v, want hidden denial", request, metadata, decision)
		}
	}
}
