package uploads

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestRecoveryManifestLogicalIDAndPathAreCanonical(t *testing.T) {
	identity := recoveryObjectIdentity{
		Scope: Scope{
			TenantID: "11111111-1111-4111-8111-111111111111",
			StoreID:  "22222222-2222-4222-8222-222222222222",
			OutletID: "33333333-3333-4333-8333-333333333333",
		},
		UploadID: "44444444-4444-4444-8444-444444444444",
		Kind:     KindStockSheet,
	}
	logicalID, err := recoveryLogicalID(identity)
	if err != nil {
		t.Fatalf("recoveryLogicalID() error = %v", err)
	}
	const want = "7403e4b01f589d109a70f66570297c2a7eeb66a28a1381733e8905d91dec53c0"
	if logicalID != want {
		t.Fatalf("recoveryLogicalID() = %q, want %q", logicalID, want)
	}
	path, err := recoveryBackupPath(logicalID)
	if err != nil {
		t.Fatalf("recoveryBackupPath() error = %v", err)
	}
	if path != "objects/74/"+want {
		t.Fatalf("recoveryBackupPath() = %q", path)
	}

	variant := identity
	variant.Kind = KindProductImage
	variant.Variant = VariantThumbnail
	variantID, err := recoveryLogicalID(variant)
	if err != nil {
		t.Fatalf("variant recoveryLogicalID() error = %v", err)
	}
	if variantID == logicalID {
		t.Fatal("variant logical ID collided with original logical ID")
	}
}

func TestRecoveryManifestLogicalIDRejectsNonCanonicalIdentity(t *testing.T) {
	valid := recoveryObjectIdentity{
		Scope: Scope{
			TenantID: "11111111-1111-4111-8111-111111111111",
			StoreID:  "22222222-2222-4222-8222-222222222222",
			OutletID: "33333333-3333-4333-8333-333333333333",
		},
		UploadID: "44444444-4444-4444-8444-444444444444",
		Kind:     KindProductImage,
	}
	tests := []struct {
		name   string
		mutate func(*recoveryObjectIdentity)
	}{
		{name: "noncanonical scope", mutate: func(value *recoveryObjectIdentity) { value.Scope.TenantID = "tenant" }},
		{name: "noncanonical upload", mutate: func(value *recoveryObjectIdentity) { value.UploadID = "upload" }},
		{name: "unknown kind", mutate: func(value *recoveryObjectIdentity) { value.Kind = "document" }},
		{name: "stock variant", mutate: func(value *recoveryObjectIdentity) {
			value.Kind = KindStockSheet
			value.Variant = VariantThumbnail
		}},
		{name: "unknown variant", mutate: func(value *recoveryObjectIdentity) { value.Variant = "original" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			candidate := valid
			test.mutate(&candidate)
			if _, err := recoveryLogicalID(candidate); err == nil {
				t.Fatal("recoveryLogicalID() accepted invalid identity")
			}
		})
	}
	for _, logicalID := range []string{"", strings.Repeat("A", 64), strings.Repeat("a", 63), "../" + strings.Repeat("a", 64)} {
		if _, err := recoveryBackupPath(logicalID); err == nil {
			t.Fatalf("recoveryBackupPath(%q) accepted invalid logical ID", logicalID)
		}
	}
}

func TestRecoveryManifestParsesPendingFinalizedAndAllVariants(t *testing.T) {
	manifest, identities := recoveryManifestFixture(t)
	if err := validateRecoveryManifest(manifest); err != nil {
		t.Fatalf("fixture manifest invalid before encoding: %v objects=%#v", err, manifest.Objects)
	}
	encoded, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseRecoveryManifest(bytes.NewReader(encoded))
	if err != nil {
		t.Fatalf("ParseRecoveryManifest() error = %v", err)
	}
	if parsed.ObjectCount != len(identities) || len(parsed.Objects) != len(identities) {
		t.Fatalf("object count = %d/%d, want %d", parsed.ObjectCount, len(parsed.Objects), len(identities))
	}
	if err := validateRecoveryManifestInventory(parsed, identities); err != nil {
		t.Fatalf("validateRecoveryManifestInventory() error = %v", err)
	}
	text := string(encoded)
	for _, forbidden := range []string{
		identities[0].Scope.TenantID,
		identities[0].Scope.StoreID,
		identities[0].Scope.OutletID,
		identities[0].UploadID,
		"filename",
		"object_key",
		"version_id",
		"credential",
		"public_ref",
	} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("manifest serialized forbidden authority %q", forbidden)
		}
	}
}

func TestRecoveryManifestRejectsDuplicateFieldsAtEveryObjectDepth(t *testing.T) {
	manifest, _ := recoveryManifestFixture(t)
	encoded, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	logicalID := manifest.Objects[0].LogicalID
	validLogicalField := `"logical_id":"` + logicalID + `"`
	invalidLogicalField := `"logical_id":"` + strings.Repeat("f", 64) + `"`
	candidates := []string{
		strings.Replace(string(encoded), `"version":1`, `"version":2,"version":1`, 1),
		strings.Replace(string(encoded), `"version":1`, `"version":1,"version":2`, 1),
		strings.Replace(string(encoded), validLogicalField, invalidLogicalField+`,`+validLogicalField, 1),
		strings.Replace(string(encoded), validLogicalField, validLogicalField+`,`+invalidLogicalField, 1),
	}
	for _, candidate := range candidates {
		if _, err := ParseRecoveryManifest(strings.NewReader(candidate)); err == nil {
			t.Fatal("ParseRecoveryManifest() accepted duplicate JSON field")
		}
	}
}

func TestRecoveryManifestRejectsInvalidShapeAndAggregates(t *testing.T) {
	valid, _ := recoveryManifestFixture(t)
	tests := []struct {
		name   string
		mutate func(*RecoveryManifest)
	}{
		{name: "version", mutate: func(value *RecoveryManifest) { value.Version++ }},
		{name: "created at", mutate: func(value *RecoveryManifest) { value.CreatedAt = time.Time{} }},
		{name: "source spec", mutate: func(value *RecoveryManifest) { value.SourceSpec = "V2-030" }},
		{name: "maintenance epoch", mutate: func(value *RecoveryManifest) { value.MaintenanceEpoch = "epoch" }},
		{name: "database snapshot", mutate: func(value *RecoveryManifest) { value.DatabaseSnapshotID = "" }},
		{name: "database hash", mutate: func(value *RecoveryManifest) { value.DatabaseSHA256 = strings.Repeat("A", 64) }},
		{name: "count", mutate: func(value *RecoveryManifest) { value.ObjectCount++ }},
		{name: "bytes", mutate: func(value *RecoveryManifest) { value.TotalBytes++ }},
		{name: "unsorted", mutate: func(value *RecoveryManifest) {
			value.Objects[0], value.Objects[1] = value.Objects[1], value.Objects[0]
		}},
		{name: "duplicate logical id", mutate: func(value *RecoveryManifest) {
			value.Objects[1] = value.Objects[0]
			value.TotalBytes = recoveryFixtureTotalBytes(value.Objects)
		}},
		{name: "wrong path", mutate: func(value *RecoveryManifest) {
			value.Objects[0].BackupPath = "objects/ff/" + value.Objects[0].LogicalID
		}},
		{name: "path traversal", mutate: func(value *RecoveryManifest) {
			value.Objects[0].BackupPath = "../objects/" + value.Objects[0].LogicalID
		}},
		{name: "unknown kind", mutate: func(value *RecoveryManifest) { value.Objects[0].Kind = "document" }},
		{name: "variant on stock sheet", mutate: func(value *RecoveryManifest) {
			index := recoveryObjectIndex(t, value.Objects, func(object RecoveryObject) bool { return object.Variant != "" })
			value.Objects[index].Kind = string(KindStockSheet)
		}},
		{name: "absent variant", mutate: func(value *RecoveryManifest) {
			index := recoveryObjectIndex(t, value.Objects, func(object RecoveryObject) bool { return object.Variant != "" })
			value.Objects[index].Present = false
			value.Objects[index].ContentType = ""
			value.Objects[index].SHA256 = ""
			value.TotalBytes -= value.Objects[index].SizeBytes
			value.Objects[index].SizeBytes = 0
		}},
		{name: "absent metadata", mutate: func(value *RecoveryManifest) {
			index := recoveryObjectIndex(t, value.Objects, func(object RecoveryObject) bool { return !object.Present })
			value.Objects[index].SHA256 = strings.Repeat("a", 64)
		}},
		{name: "present hash", mutate: func(value *RecoveryManifest) {
			index := recoveryObjectIndex(t, value.Objects, func(object RecoveryObject) bool { return object.Present })
			value.Objects[index].SHA256 = "sha256"
		}},
		{name: "present size", mutate: func(value *RecoveryManifest) {
			index := recoveryObjectIndex(t, value.Objects, func(object RecoveryObject) bool { return object.Present })
			value.TotalBytes -= value.Objects[index].SizeBytes
			value.Objects[index].SizeBytes = 0
		}},
		{name: "content type", mutate: func(value *RecoveryManifest) {
			index := recoveryObjectIndex(t, value.Objects, func(object RecoveryObject) bool { return object.Present })
			value.Objects[index].ContentType = "text/plain"
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			candidate := cloneRecoveryManifest(valid)
			test.mutate(&candidate)
			encoded, err := json.Marshal(candidate)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := ParseRecoveryManifest(bytes.NewReader(encoded)); err == nil {
				t.Fatal("ParseRecoveryManifest() accepted invalid manifest")
			}
		})
	}
}

func TestRecoveryManifestRejectsUnknownFieldsAndTrailingJSON(t *testing.T) {
	manifest, _ := recoveryManifestFixture(t)
	encoded, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	withUnknown := bytes.Replace(encoded, []byte(`"version":1`), []byte(`"version":1,"tenant_id":"secret"`), 1)
	for _, candidate := range [][]byte{
		withUnknown,
		append(append([]byte(nil), encoded...), []byte(` {}`)...),
		append(append([]byte(nil), encoded...), []byte(` trailing`)...),
	} {
		if _, err := ParseRecoveryManifest(bytes.NewReader(candidate)); err == nil {
			t.Fatalf("ParseRecoveryManifest() accepted %q", candidate[len(candidate)-minIntForRecoveryTest(len(candidate), 24):])
		}
	}
}

func TestRecoveryManifestInventoryRejectsMissingExtraDuplicateAndCollision(t *testing.T) {
	manifest, identities := recoveryManifestFixture(t)
	tests := []struct {
		name       string
		manifest   RecoveryManifest
		identities []recoveryObjectIdentity
	}{
		{name: "missing row", manifest: manifest, identities: identities[:len(identities)-1]},
		{name: "extra row", manifest: manifest, identities: append(append([]recoveryObjectIdentity(nil), identities...), recoveryObjectIdentity{
			Scope: identities[0].Scope, UploadID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", Kind: KindStockSheet,
		})},
		{name: "duplicate row", manifest: manifest, identities: func() []recoveryObjectIdentity {
			values := append([]recoveryObjectIdentity(nil), identities...)
			values[len(values)-1] = values[0]
			return values
		}()},
		{name: "identity mismatch", manifest: manifest, identities: func() []recoveryObjectIdentity {
			values := append([]recoveryObjectIdentity(nil), identities...)
			values[0].UploadID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
			return values
		}()},
		{name: "presence mismatch", manifest: manifest, identities: func() []recoveryObjectIdentity {
			values := append([]recoveryObjectIdentity(nil), identities...)
			values[0].Present = true
			return values
		}()},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := validateRecoveryManifestInventory(test.manifest, test.identities); err == nil {
				t.Fatal("validateRecoveryManifestInventory() accepted mismatched inventory")
			}
		})
	}
}

func recoveryManifestFixture(t *testing.T) (RecoveryManifest, []recoveryObjectIdentity) {
	t.Helper()
	scope := Scope{
		TenantID: "11111111-1111-4111-8111-111111111111",
		StoreID:  "22222222-2222-4222-8222-222222222222",
		OutletID: "33333333-3333-4333-8333-333333333333",
	}
	identities := []recoveryObjectIdentity{
		{Scope: scope, UploadID: "40000000-0000-4000-8000-000000000001", Kind: KindStockSheet},
		{Scope: scope, UploadID: "40000000-0000-4000-8000-000000000002", Kind: KindStockSheet, Present: true},
		{Scope: scope, UploadID: "40000000-0000-4000-8000-000000000004", Kind: KindFreshProduceSheet},
		{Scope: scope, UploadID: "40000000-0000-4000-8000-000000000005", Kind: KindFreshProduceSheet, Present: true},
		{Scope: scope, UploadID: "40000000-0000-4000-8000-000000000003", Kind: KindProductImage, Present: true},
		{Scope: scope, UploadID: "40000000-0000-4000-8000-000000000003", Kind: KindProductImage, Variant: VariantThumbnail, Present: true},
		{Scope: scope, UploadID: "40000000-0000-4000-8000-000000000003", Kind: KindProductImage, Variant: VariantListing, Present: true},
		{Scope: scope, UploadID: "40000000-0000-4000-8000-000000000003", Kind: KindProductImage, Variant: VariantDetail, Present: true},
	}
	objects := make([]RecoveryObject, 0, len(identities))
	for index, identity := range identities {
		logicalID, err := recoveryLogicalID(identity)
		if err != nil {
			t.Fatal(err)
		}
		path, err := recoveryBackupPath(logicalID)
		if err != nil {
			t.Fatal(err)
		}
		object := RecoveryObject{
			LogicalID:  logicalID,
			Kind:       string(identity.Kind),
			Variant:    string(identity.Variant),
			Present:    identity.Present,
			BackupPath: path,
		}
		if object.Present {
			object.ContentType = MIMETextCSV
			if identity.Kind == KindProductImage {
				object.ContentType = MIMEImagePNG
			}
			object.SHA256 = strings.Repeat("0123456789abcdef"[index:index+1], 64)
			object.SizeBytes = int64(index + 1)
		}
		objects = append(objects, object)
	}
	sortRecoveryObjects(objects)
	manifest := RecoveryManifest{
		Version:                    recoveryManifestVersion,
		CreatedAt:                  time.Date(2026, time.July, 18, 10, 0, 0, 0, time.UTC),
		SourceSpec:                 recoveryManifestSourceSpec,
		MaintenanceEpoch:           "55555555-5555-4555-8555-555555555555",
		DatabaseSnapshotID:         "postgres-20260718T100000Z",
		ObjectCount:                len(objects),
		TotalBytes:                 recoveryFixtureTotalBytes(objects),
		Objects:                    objects,
		DatabaseSHA256:             strings.Repeat("1", 64),
		OpenBaoSHA256:              strings.Repeat("2", 64),
		DeploymentInventorySHA256:  strings.Repeat("3", 64),
		StorageKeyringEscrowSHA256: strings.Repeat("4", 64),
	}
	return manifest, identities
}

func cloneRecoveryManifest(value RecoveryManifest) RecoveryManifest {
	value.Objects = append([]RecoveryObject(nil), value.Objects...)
	return value
}

func recoveryFixtureTotalBytes(objects []RecoveryObject) int64 {
	var total int64
	for _, object := range objects {
		total += object.SizeBytes
	}
	return total
}

func minIntForRecoveryTest(left, right int) int {
	if left < right {
		return left
	}
	return right
}

func recoveryObjectIndex(t *testing.T, objects []RecoveryObject, predicate func(RecoveryObject) bool) int {
	t.Helper()
	for index, object := range objects {
		if predicate(object) {
			return index
		}
	}
	t.Fatal("recovery object fixture did not contain expected object")
	return -1
}
