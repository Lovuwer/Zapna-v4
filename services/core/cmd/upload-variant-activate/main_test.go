package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zapna/core/internal/uploads"
)

func TestVariantActivationSecretsAreMountedFilesOnly(t *testing.T) {
	source, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	command := string(source)
	for _, forbidden := range []string{
		`ZAPNA_UPLOAD_VARIANT_ACTIVATION_TOKEN"`,
		`ZAPNA_DATABASE_URL"`,
		`ZAPNA_CORE_UPLOAD_STORAGE_REF_PRIMARY_KEY_BASE64`,
		`ZAPNA_CORE_UPLOAD_STORAGE_REF_PRIMARY_ID`,
	} {
		if strings.Contains(command, forbidden) {
			t.Errorf("activation command still accepts secret value environment %q", forbidden)
		}
	}
	for _, required := range []string{
		"ZAPNA_UPLOAD_VARIANT_ACTIVATION_TOKEN_FILE",
		"ZAPNA_UPLOAD_VARIANT_ACTIVATION_DATABASE_URL_FILE",
		"ZAPNA_UPLOAD_STORAGE_REFERENCE_KEYRING_FILE",
		"safefile.ReadExactLineWithinParent",
	} {
		if !strings.Contains(command, required) {
			t.Errorf("activation command missing mounted-secret boundary %q", required)
		}
	}
}

func TestMountedActivationSecretLineIsBoundedExactAndRemovalDeniesUse(t *testing.T) {
	path := filepath.Join(t.TempDir(), "activation-token")
	if err := os.WriteFile(path, []byte("mounted-token\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	value, err := readMountedActivationSecretLine(path, 64)
	if err != nil || value != "mounted-token" {
		t.Fatalf("mounted secret value=%q error=%v", value, err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := readMountedActivationSecretLine(path, 64); err == nil {
		t.Fatal("removed mounted secret remained usable")
	}

	for _, invalid := range []string{"first\nsecond\n", "nul\x00value\n", strings.Repeat("x", 65)} {
		if err := os.WriteFile(path, []byte(invalid), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := readMountedActivationSecretLine(path, 64); err == nil {
			t.Fatalf("invalid mounted secret accepted: %q", invalid)
		}
	}
	if _, err := readMountedActivationSecretLine("relative-secret", 64); err == nil {
		t.Fatal("relative mounted secret path accepted")
	}
}

func TestVariantActivationAuthorizationBindsDedicatedIdentityCapabilityCredentialAndScope(t *testing.T) {
	scope := commandActivationScope()
	authorization, err := parseVariantActivationAuthorization([]byte(validActivationAuthorizationJSON("activation-token", scope)), scope, "activation-token")
	if err != nil {
		t.Fatalf("parseVariantActivationAuthorization: %v", err)
	}
	if authorization.ActorID != uploads.VariantActivationActorID || authorization.Capability != uploads.VariantActivationCapability || authorization.RevocationID == "" {
		t.Fatalf("authorization = %#v", authorization)
	}

	for _, test := range []struct {
		name       string
		json       string
		fixedScope uploads.Scope
		credential string
	}{
		{name: "forged actor", json: strings.Replace(validActivationAuthorizationJSON("activation-token", scope), uploads.VariantActivationActorID, "service:core", 1), fixedScope: scope, credential: "activation-token"},
		{name: "long-running worker identity", json: strings.Replace(validActivationAuthorizationJSON("activation-token", scope), uploads.VariantActivationActorID, UploadWorkerActorIDForCommandTest, 1), fixedScope: scope, credential: "activation-token"},
		{name: "forged capability", json: strings.Replace(validActivationAuthorizationJSON("activation-token", scope), uploads.VariantActivationCapability, "upload.worker.process", 1), fixedScope: scope, credential: "activation-token"},
		{name: "wrong credential", json: validActivationAuthorizationJSON("activation-token", scope), fixedScope: scope, credential: "wrong-token"},
		{name: "missing revocation", json: strings.Replace(validActivationAuthorizationJSON("activation-token", scope), `"revocation_id":"variant-activation-20260714",`, "", 1), fixedScope: scope, credential: "activation-token"},
		{name: "wrong fixed scope", json: validActivationAuthorizationJSON("activation-token", scope), fixedScope: uploads.Scope{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"}, credential: "activation-token"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := parseVariantActivationAuthorization([]byte(test.json), test.fixedScope, test.credential); err == nil {
				t.Fatal("forged activation authorization accepted")
			}
		})
	}
}

func TestVariantActivationAuthorizationRejectsOldCredentialAfterRotationAndPostUseRemoval(t *testing.T) {
	scope := commandActivationScope()
	rotated := validActivationAuthorizationJSON("rotated-token", scope)
	if _, err := parseVariantActivationAuthorization([]byte(rotated), scope, "activation-token"); err == nil {
		t.Fatal("old credential accepted after authorization rotation")
	}
	if _, err := parseVariantActivationAuthorization([]byte(rotated), scope, ""); err == nil {
		t.Fatal("missing post-use credential did not deny command")
	}
}

func TestVariantActivationCommandExitRemainsNonzeroUntilZeroNullGate(t *testing.T) {
	for _, test := range []struct {
		remaining int64
		wantExit  int
	}{
		{remaining: 1, wantExit: 1},
		{remaining: 0, wantExit: 0},
	} {
		report := uploads.VariantActivationReport{Complete: test.remaining == 0, Remaining: test.remaining}
		if got := variantActivationExitCode(report, nil); got != test.wantExit {
			t.Fatalf("remaining=%d exit=%d want=%d", test.remaining, got, test.wantExit)
		}
	}
	if got := variantActivationExitCode(uploads.VariantActivationReport{}, fmt.Errorf("provider unavailable")); got == 0 {
		t.Fatal("activation error returned successful command exit")
	}
}

func validActivationAuthorizationJSON(token string, scope uploads.Scope) string {
	digest := sha256.Sum256([]byte(token))
	return fmt.Sprintf(`{"version":"v1","actor_id":%q,"capability":%q,"token_sha256":%q,"tenant_id":%q,"store_id":%q,"outlet_id":%q,"revocation_id":"variant-activation-20260714","image_workers_stopped":true}`,
		uploads.VariantActivationActorID, uploads.VariantActivationCapability, hex.EncodeToString(digest[:]), scope.TenantID, scope.StoreID, scope.OutletID)
}

func commandActivationScope() uploads.Scope {
	return uploads.Scope{TenantID: "11111111-1111-4111-8111-111111111111", StoreID: "22222222-2222-4222-8222-222222222222", OutletID: "33333333-3333-4333-8333-333333333333"}
}

const UploadWorkerActorIDForCommandTest = "service:v2-029-upload-worker"
