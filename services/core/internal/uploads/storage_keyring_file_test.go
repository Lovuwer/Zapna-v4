package uploads

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadStorageReferenceKeyringFileUsesProductionFormatAndRemovalDeniesUse(t *testing.T) {
	path := filepath.Join(t.TempDir(), "storage-reference-keyring.json")
	primary := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x91}, 32))
	old := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x92}, 32))
	data := fmt.Sprintf(`{"schema_version":"v2-029.storage-reference-keyring.v1","synthetic":false,"primary":{"id":"primary","key_base64":%q},"decrypt_only":[{"id":"old","key_base64":%q}]}`+"\n", primary, old)
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	keyring, err := LoadStorageReferenceKeyringFile(path)
	if err != nil || keyring == nil {
		t.Fatalf("load mounted keyring=%v error=%v", keyring, err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadStorageReferenceKeyringFile(path); err == nil {
		t.Fatal("removed mounted keyring remained usable")
	}
}

func TestStorageReferenceKeyringFileLoadersRequireTheDeclaredAuthority(t *testing.T) {
	primary := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x94}, 32))
	production := fmt.Sprintf(`{"schema_version":"v2-029.storage-reference-keyring.v1","synthetic":false,"primary":{"id":"primary","key_base64":%q},"decrypt_only":[]}`+"\n", primary)
	synthetic := strings.Replace(production, `"synthetic":false`, `"synthetic":true`, 1)

	productionPath := filepath.Join(t.TempDir(), "production-keyring.json")
	if err := os.WriteFile(productionPath, []byte(production), 0o600); err != nil {
		t.Fatal(err)
	}
	syntheticPath := filepath.Join(t.TempDir(), "synthetic-keyring.json")
	if err := os.WriteFile(syntheticPath, []byte(synthetic), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadStorageReferenceKeyringFile(syntheticPath); err == nil {
		t.Fatal("production loader accepted synthetic authority")
	}
	if _, err := LoadSyntheticStorageReferenceKeyringFile(productionPath); err == nil {
		t.Fatal("synthetic loader accepted production authority")
	}
	if keyring, err := LoadSyntheticStorageReferenceKeyringFile(syntheticPath); err != nil || keyring == nil {
		t.Fatalf("synthetic loader keyring=%v error=%v", keyring, err)
	}
}

func TestLoadStorageReferenceKeyringFileRejectsNoncanonicalOrUnboundedInput(t *testing.T) {
	primary := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x93}, 32))
	valid := fmt.Sprintf(`{"schema_version":"v2-029.storage-reference-keyring.v1","synthetic":false,"primary":{"id":"primary","key_base64":%q},"decrypt_only":[]}`, primary)
	for _, test := range []struct {
		name string
		data string
	}{
		{name: "synthetic release-candidate keyring", data: strings.Replace(valid, `"synthetic":false`, `"synthetic":true`, 1)},
		{name: "missing production marker", data: strings.Replace(valid, `,"synthetic":false`, "", 1)},
		{name: "unknown field", data: strings.Replace(valid, `"synthetic":false`, `"synthetic":false,"secret":"forbidden"`, 1)},
		{name: "wrong schema", data: strings.Replace(valid, "v2-029.storage-reference-keyring.v1", "v2-029.storage-reference-keyring.v0", 1)},
		{name: "multiline", data: strings.Replace(valid, `,"primary"`, ",\n\"primary\"", 1)},
		{name: "nul", data: valid + "\x00"},
		{name: "oversized", data: valid + strings.Repeat(" ", maximumStorageReferenceKeyringFileBytes)},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "keyring.json")
			if err := os.WriteFile(path, []byte(test.data), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := LoadStorageReferenceKeyringFile(path); err == nil {
				t.Fatal("invalid mounted keyring accepted")
			}
		})
	}
}
