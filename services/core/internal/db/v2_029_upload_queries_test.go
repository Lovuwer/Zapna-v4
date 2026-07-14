package db

import (
	"reflect"
	"strings"
	"testing"

	v2029sqlc "github.com/zapna/core/internal/db/v2029sqlc"
)

var _ V2029QueryModule = (*v2029sqlc.Queries)(nil)

func TestNewV2029QueriesRejectsNilDatabase(t *testing.T) {
	t.Parallel()

	defer func() {
		if recovered := recover(); recovered == nil {
			t.Fatal("NewV2029Queries(nil) did not fail fast")
		}
	}()
	NewV2029Queries(nil)
}

func TestV2029UploadSafeProjectionCannotExposeSealedOrTransferMaterial(t *testing.T) {
	t.Parallel()

	fields := reflect.VisibleFields(reflect.TypeOf(V2029UploadSafeMetadata{}))
	for _, field := range fields {
		name := strings.ToLower(field.Name)
		for _, forbidden := range []string{"Storage", "Lease", "Signed", "ObjectKey"} {
			if strings.Contains(name, strings.ToLower(forbidden)) {
				t.Errorf("V2029UploadSafeMetadata exposes forbidden field %s", field.Name)
			}
		}
	}
}

func TestV2029UploadSupportQueriesAcceptOnlyServerAuthoritativeScope(t *testing.T) {
	t.Parallel()

	assertExactStructFields(t, reflect.TypeOf(ResolveV2029UploadTenantLineageForBindParams{}), "TenantID", "UploadID")
	assertExactStructFields(t, reflect.TypeOf(ResolveV2029UploadSupportCaseParams{}), "ActorID", "CaseID", "UploadID")
}

func TestV2029VariantOriginQueryUsesOnlyFixedScopeAndOpaqueToken(t *testing.T) {
	t.Parallel()

	assertExactStructFields(t, reflect.TypeOf(ListV2029VariantOriginCandidatesParams{}),
		"TenantID", "StoreID", "OutletID", "OpaqueReference")
	assertExactStructFields(t, reflect.TypeOf(V2029VariantOriginCandidate{}),
		"TenantID", "StoreID", "OutletID", "VariantID", "ParentUploadID", "VariantName",
		"ContentSHA256", "PublicReference", "StorageReferenceEnvelope", "OpaqueReference",
		"ParentKind", "ParentState", "ParentScanState", "ParentProcessingState")
}

func assertExactStructFields(t *testing.T, typ reflect.Type, want ...string) {
	t.Helper()

	actual := make(map[string]struct{}, typ.NumField())
	for index := range typ.NumField() {
		actual[typ.Field(index).Name] = struct{}{}
	}
	if len(actual) != len(want) {
		t.Fatalf("%s fields = %v, want exactly %v", typ.Name(), actual, want)
	}
	for _, name := range want {
		if _, ok := actual[name]; !ok {
			t.Fatalf("%s fields = %v, missing %s", typ.Name(), actual, name)
		}
	}
}
