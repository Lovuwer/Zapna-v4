package uploadrc

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zapna/core/internal/uploads"
)

func TestLoadCandidateRuntimeConfigUsesTheExistingProviderEnvironment(t *testing.T) {
	values := map[string]string{
		"ZAPNA_UPLOAD_RC_SYNTHETIC":                        "true",
		"ZAPNA_DATABASE_URL":                               "postgres://opaque",
		"ZAPNA_CORE_ENVIRONMENT":                           "local",
		"ZAPNA_CORE_UPLOAD_S3_REGION":                      "self-hosted-region",
		"ZAPNA_CORE_UPLOAD_S3_BUCKET":                      "zapna-private-uploads",
		"ZAPNA_CORE_UPLOAD_S3_KMS_KEY_ID":                  "zapna-v2-029-upload",
		"ZAPNA_CORE_UPLOAD_S3_RAW_PREFIX":                  "raw",
		"ZAPNA_CORE_UPLOAD_S3_VARIANT_PREFIX":              "variants",
		"ZAPNA_CORE_UPLOAD_S3_ENDPOINT":                    "https://storage-ingress:8333",
		"ZAPNA_CORE_UPLOAD_S3_ADDRESSING_STYLE":            "path",
		"ZAPNA_CORE_UPLOAD_S3_TLS_CA_FILE":                 "/run/secrets/internal_ca_cert",
		"ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL":                "https://images.example.test",
		"ZAPNA_CORE_UPLOAD_STORAGE_REFERENCE_KEYRING_FILE": "/run/secrets/upload_storage_ref_keyring",
		"ZAPNA_CORE_UPLOAD_FINALIZER_ACTOR_ID":             "44444444-4444-4444-8444-444444444444",
	}
	config, err := LoadCandidateRuntimeConfig(func(name string) string { return values[name] })
	if err != nil {
		t.Fatalf("LoadCandidateRuntimeConfig: %v", err)
	}
	if config.DatabaseURL != values["ZAPNA_DATABASE_URL"] || config.KeyringFile != values["ZAPNA_CORE_UPLOAD_STORAGE_REFERENCE_KEYRING_FILE"] || config.FinalizerActorID != values["ZAPNA_CORE_UPLOAD_FINALIZER_ACTOR_ID"] {
		t.Fatalf("runtime config = %#v", config)
	}
	if !config.SyntheticRuntime {
		t.Fatal("explicit synthetic runtime authority was not retained")
	}
	if config.Storage.Endpoint != values["ZAPNA_CORE_UPLOAD_S3_ENDPOINT"] || config.Storage.AddressingStyle != uploads.S3AddressingPath || config.Storage.TLSCAFile != values["ZAPNA_CORE_UPLOAD_S3_TLS_CA_FILE"] || uploads.ValidateS3StorageConfig(config.Storage) != nil {
		t.Fatalf("provider config = %#v", config.Storage)
	}
	for _, invalid := range []string{"false", "1", " true ", "TRUE"} {
		values["ZAPNA_UPLOAD_RC_SYNTHETIC"] = invalid
		if _, err := LoadCandidateRuntimeConfig(func(name string) string { return values[name] }); err == nil {
			t.Fatalf("non-exact synthetic candidate flag %q was accepted", invalid)
		}
	}
	values["ZAPNA_UPLOAD_RC_SYNTHETIC"] = "true"
	values["ZAPNA_CORE_ENVIRONMENT"] = "production"
	if _, err := LoadCandidateRuntimeConfig(func(name string) string { return values[name] }); err == nil {
		t.Fatal("production environment accepted synthetic candidate runtime authority")
	}
}

func TestCandidateKeyringSelectionRequiresExplicitSyntheticRuntime(t *testing.T) {
	primary := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x95}, 32))
	production := fmt.Sprintf(`{"schema_version":"v2-029.storage-reference-keyring.v1","synthetic":false,"primary":{"id":"primary","key_base64":%q},"decrypt_only":[]}`+"\n", primary)
	synthetic := strings.Replace(production, `"synthetic":false`, `"synthetic":true`, 1)
	writeKeyring := func(name, contents string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}

	config := CandidateRuntimeConfig{SyntheticRuntime: true, KeyringFile: writeKeyring("synthetic.json", synthetic)}
	if keyring, err := loadCandidateStorageReferenceKeyring(config); err != nil || keyring == nil {
		t.Fatalf("synthetic candidate keyring=%v error=%v", keyring, err)
	}
	config.SyntheticRuntime = false
	if _, err := loadCandidateStorageReferenceKeyring(config); err == nil {
		t.Fatal("candidate accepted synthetic keyring without explicit synthetic runtime authority")
	}
	config.SyntheticRuntime = true
	config.KeyringFile = writeKeyring("production.json", production)
	if _, err := loadCandidateStorageReferenceKeyring(config); err == nil {
		t.Fatal("candidate synthetic runtime accepted production keyring authority")
	}
}

func TestTransferSignedUploadSendsTheReturnedFieldsAndImageOnly(t *testing.T) {
	body := DeterministicCandidatePNG()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if err := request.ParseMultipartForm(1 << 20); err != nil {
			t.Fatalf("ParseMultipartForm: %v", err)
		}
		if request.FormValue("policy") != "opaque" || request.FormValue("key") != "private/raw" {
			t.Fatalf("signed fields = %#v", request.MultipartForm.Value)
		}
		file, _, err := request.FormFile("file")
		if err != nil {
			t.Fatalf("FormFile: %v", err)
		}
		defer file.Close()
		received, _ := io.ReadAll(file)
		if !bytes.Equal(received, body) {
			t.Fatalf("uploaded body = %x", received)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	if err := transferSignedUpload(context.Background(), server.Client(), uploads.UploadTransferTarget{
		URL: server.URL, Fields: map[string]string{"policy": "opaque", "key": "private/raw"},
	}, body); err != nil {
		t.Fatalf("transferSignedUpload: %v", err)
	}

	denied := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "provider detail", http.StatusForbidden) }))
	defer denied.Close()
	if err := transferSignedUpload(context.Background(), denied.Client(), uploads.UploadTransferTarget{URL: denied.URL, Fields: map[string]string{"policy": "opaque"}}, body); err == nil {
		t.Fatal("provider denial was accepted")
	}
}
