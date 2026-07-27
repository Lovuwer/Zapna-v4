package api

import (
	"net/http"
	"reflect"
	"testing"
)

func TestV2029FreshProduceCreateRouteContract(t *testing.T) {
	record := uploadCreateRouteRecord(KindFreshProduceSheetRoute)
	if err := ValidateRouteRecord(record); err != nil {
		t.Fatalf("fresh-produce route record must validate: %v", err)
	}
	if record.Method != http.MethodPost ||
		record.Path != "/v1/uploads/fresh-produce-sheets" ||
		record.OperationID != "createFreshProduceSheetUpload" ||
		record.Capability != "upload.request" ||
		record.AuthClass != AuthClassBearer ||
		record.AuthAudience != "tenant_member" ||
		record.AuthAdapter != "ZapnaAuthAdapter" ||
		record.TenantSource != TenantSourceJWTMembership ||
		record.ObjectPredicate != PredicateOperatorTenantMembershipRoute ||
		record.IdempotencyScope != "upload.create.fresh_produce_sheet.v1" ||
		record.IdempotencyStrategy != IdempotencyStrategyResourceRefresh ||
		record.UploadGuard != "uploads.fresh_produce_sheet.enabled" ||
		record.RateLimitPolicyKey != "admin.high_risk.default.v1" ||
		record.AuditEvent != "upload.create.accepted" ||
		record.RequestSchema != "CreateFreshProduceSheetUploadRequest" ||
		record.ResponseSchema != "CreateUploadEnvelope" ||
		record.GeneratedClientTag != "uploads" ||
		record.PackageExportName != record.OperationID ||
		record.Internal ||
		record.Hidden {
		t.Fatalf("fresh-produce route metadata = %#v", record)
	}
	if !reflect.DeepEqual(record.ErrorCodes, uploadMutationProblemCodes()) {
		t.Fatalf("fresh-produce error codes = %#v, want %#v", record.ErrorCodes, uploadMutationProblemCodes())
	}
}

func TestV2029FreshProduceAddsOnlyOnePublicCreateRoute(t *testing.T) {
	freshRoutes := 0
	for _, record := range RuntimeRouteRecords(testBuildInfo()) {
		if record.Path == "/v1/uploads/fresh-produce-sheets" {
			freshRoutes++
			if record.Internal || record.Method != http.MethodPost {
				t.Fatalf("fresh-produce route is not public POST: %#v", record)
			}
		}
		if record.Path == "/v1/internal/uploads/{upload_id}/ready-for-parse" &&
			(!record.Internal || record.Method != http.MethodGet) {
			t.Fatalf("ready-for-parse route moved off the internal listener: %#v", record)
		}
	}
	if freshRoutes != 1 {
		t.Fatalf("fresh-produce create route count = %d, want 1", freshRoutes)
	}
}
