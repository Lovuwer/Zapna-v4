package authstepup

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestPickerOutletMembershipMigrationContract(t *testing.T) {
	path := filepath.Join("..", "..", "migrations", "202607210026_v2_026_picker_outlet_membership.sql")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	sql := string(content)
	for _, required := range []string{
		"202606280001", "202606290053", "202607090024",
		"CREATE TABLE auth_picker_outlet_membership",
		"PRIMARY KEY (tenant_id, store_id, outlet_id, actor_id)",
		"FOREIGN KEY (tenant_id, store_id, outlet_id) REFERENCES outlet",
		"ALTER TABLE auth_picker_outlet_membership ENABLE ROW LEVEL SECURITY",
		"ALTER TABLE auth_picker_outlet_membership FORCE ROW LEVEL SECURITY",
		"FOR ALL",
		"USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)",
		"WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)",
		pickerProvisionServiceActorID,
		pickerProvisionServiceIdentityHash,
		"picker.outlet_membership.provision",
	} {
		if !strings.Contains(sql, required) {
			t.Fatalf("migration missing %q", required)
		}
	}
}

func TestPickerOutletMembershipRequestValidationAndCanonicalHash(t *testing.T) {
	request := PickerOutletMembershipBindRequest{
		RequesterActorID: pickerProvisionServiceActorID,
		TargetActorID:    "11111111-1111-4111-8111-111111111111",
		TenantID:         "22222222-2222-4222-8222-222222222222",
		StoreID:          "33333333-3333-4333-8333-333333333333",
		OutletID:         "44444444-4444-4444-8444-444444444444",
		IdempotencyKey:   "picker-bind-1",
		RequestID:        "55555555-5555-4555-8555-555555555555",
	}
	if err := validatePickerOutletMembershipBindRequest(request); err != nil {
		t.Fatalf("valid bind request: %v", err)
	}
	first := pickerOutletMembershipRequestHash("bind", request.TargetActorID, request.TenantID, request.StoreID, request.OutletID, 0)
	request.IdempotencyKey = "picker-bind-2"
	request.RequestID = "66666666-6666-4666-8666-666666666666"
	second := pickerOutletMembershipRequestHash("bind", request.TargetActorID, request.TenantID, request.StoreID, request.OutletID, 0)
	if first != second || !strings.HasPrefix(first, "sha256:") {
		t.Fatalf("request/correlation IDs changed canonical hash: %q / %q", first, second)
	}
	if first == pickerOutletMembershipRequestHash("revoke", request.TargetActorID, request.TenantID, request.StoreID, request.OutletID, 1) {
		t.Fatal("operation and expected version missing from canonical hash")
	}

	invalid := request
	invalid.RequesterActorID = "11111111-1111-4111-8111-111111111111"
	if err := validatePickerOutletMembershipBindRequest(invalid); err == nil {
		t.Fatal("caller-selected requester was accepted")
	}
	invalid = request
	invalid.TargetActorID = invalid.RequesterActorID
	if err := validatePickerOutletMembershipBindRequest(invalid); err == nil {
		t.Fatal("requester and target were allowed to match")
	}
	for _, key := range []string{"otp-123456", "customer@example.com", strings.Repeat("a", 129)} {
		invalid = request
		invalid.IdempotencyKey = key
		if err := validatePickerOutletMembershipBindRequest(invalid); err == nil {
			t.Fatalf("unsafe idempotency key %q was accepted", key)
		}
	}
}

func TestPickerOutletMembershipAuditIsBounded(t *testing.T) {
	now := time.Date(2026, 7, 21, 1, 2, 3, 0, time.UTC)
	result := PickerOutletMembershipResult{
		TargetActorID: "11111111-1111-4111-8111-111111111111",
		TenantID:      "22222222-2222-4222-8222-222222222222",
		StoreID:       "33333333-3333-4333-8333-333333333333",
		OutletID:      "44444444-4444-4444-8444-444444444444",
		Status:        "active",
		Version:       1,
		GrantedAt:     now,
	}
	entry := pickerOutletMembershipAuditEntry("bind", result, "55555555-5555-4555-8555-555555555555", "raw-key-must-not-appear", now)
	body, err := json.Marshal(entry)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "raw-key-must-not-appear") || !strings.Contains(string(body), "sha256:") {
		t.Fatalf("unsafe audit projection: %s", body)
	}
	if got, want := entry.Action, "auth.picker_outlet_membership.bound"; got != want {
		t.Fatalf("audit action=%q, want %q", got, want)
	}
	if !reflect.DeepEqual(entry.SafeDiff["target_actor_id"], result.TargetActorID) {
		t.Fatalf("audit target actor missing: %#v", entry.SafeDiff)
	}
}
