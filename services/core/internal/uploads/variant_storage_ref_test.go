package uploads

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestVariantStorageReferenceAuthenticatesFullPublicAuthority(t *testing.T) {
	if variantStorageReferenceDomain != "zapna.upload.variant-storage-ref.v1" {
		t.Fatalf("variant domain = %q", variantStorageReferenceDomain)
	}
	keyring := mustStorageReferenceKeyring(t, storageReferenceKey{ID: "variant-primary", Material: bytes.Repeat([]byte{0x81}, 32)})
	refContext := testVariantStorageReferenceContext()
	want := storageReference{Provider: "s3", Bucket: "private", ObjectKey: "variants/staging/" + refContext.OpaqueRef, VersionID: "version-7"}

	sealed, err := keyring.sealVariant(refContext, want)
	if err != nil {
		t.Fatalf("seal variant reference: %v", err)
	}
	if len(sealed) < 64 || len(sealed) > 4096 {
		t.Fatalf("sealed length = %d, want migration-safe envelope", len(sealed))
	}
	got, err := keyring.openVariant(refContext, sealed)
	if err != nil {
		t.Fatalf("open variant reference: %v", err)
	}
	if got != want {
		t.Fatalf("opened reference = %#v, want %#v", got, want)
	}

	mutations := []struct {
		name   string
		mutate func(*variantStorageReferenceContext)
	}{
		{name: "tenant", mutate: func(value *variantStorageReferenceContext) {
			value.Scope.TenantID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
		}},
		{name: "store", mutate: func(value *variantStorageReferenceContext) {
			value.Scope.StoreID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
		}},
		{name: "outlet", mutate: func(value *variantStorageReferenceContext) {
			value.Scope.OutletID = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
		}},
		{name: "upload", mutate: func(value *variantStorageReferenceContext) { value.UploadID = "dddddddd-dddd-4ddd-8ddd-dddddddddddd" }},
		{name: "variant", mutate: func(value *variantStorageReferenceContext) { value.VariantName = VariantDetail }},
		{name: "hash", mutate: func(value *variantStorageReferenceContext) { value.SHA256 = strings.Repeat("cd", 32) }},
		{name: "full public reference", mutate: func(value *variantStorageReferenceContext) { value.PublicRef = "/elsewhere/" + value.OpaqueRef }},
		{name: "opaque reference", mutate: func(value *variantStorageReferenceContext) { value.OpaqueRef = strings.Repeat("c", 64) }},
	}
	for _, test := range mutations {
		t.Run(test.name, func(t *testing.T) {
			candidate := refContext
			test.mutate(&candidate)
			if _, err := keyring.openVariant(candidate, sealed); !errors.Is(err, errStorageReferenceAuthentication) {
				t.Fatalf("open swapped context error = %v, want authentication failure", err)
			}
		})
	}
}

func TestVariantStorageReferenceRejectsTamperUnknownKeyAndInvalidContext(t *testing.T) {
	keyring := mustStorageReferenceKeyring(t, storageReferenceKey{ID: "variant-primary", Material: bytes.Repeat([]byte{0x82}, 32)})
	refContext := testVariantStorageReferenceContext()
	reference := storageReference{Provider: "s3", Bucket: "private", ObjectKey: "variants/staging/" + refContext.OpaqueRef, VersionID: "version-8"}
	sealed, err := keyring.sealVariant(refContext, reference)
	if err != nil {
		t.Fatal(err)
	}
	tampered := append([]byte(nil), sealed...)
	tampered[len(tampered)-1] ^= 0x01
	if _, err := keyring.openVariant(refContext, tampered); !errors.Is(err, errStorageReferenceAuthentication) {
		t.Fatalf("tampered envelope error = %v", err)
	}
	rotatedOut := mustStorageReferenceKeyring(t, storageReferenceKey{ID: "variant-next", Material: bytes.Repeat([]byte{0x83}, 32)})
	if _, err := rotatedOut.openVariant(refContext, sealed); !errors.Is(err, errStorageReferenceUnknownKey) {
		t.Fatalf("rotated-out key error = %v", err)
	}

	invalid := refContext
	invalid.OpaqueRef = strings.ToUpper(invalid.OpaqueRef)
	if _, err := keyring.sealVariant(invalid, reference); !errors.Is(err, errStorageReferenceInvalid) {
		t.Fatalf("noncanonical opaque reference error = %v", err)
	}
	missingVersion := reference
	missingVersion.VersionID = ""
	if _, err := keyring.sealVariant(refContext, missingVersion); !errors.Is(err, errStorageReferenceInvalid) {
		t.Fatalf("missing version error = %v", err)
	}
	reservedVersion := reference
	reservedVersion.VersionID = "null"
	if _, err := keyring.sealVariant(refContext, reservedVersion); !errors.Is(err, errStorageReferenceInvalid) {
		t.Fatalf("reserved null version error = %v", err)
	}
}

func testVariantStorageReferenceContext() variantStorageReferenceContext {
	return variantStorageReferenceContext{
		Scope: Scope{
			TenantID: "11111111-1111-4111-8111-111111111111",
			StoreID:  "22222222-2222-4222-8222-222222222222",
			OutletID: "33333333-3333-4333-8333-333333333333",
		},
		UploadID:    "44444444-4444-4444-8444-444444444444",
		VariantName: VariantThumbnail,
		SHA256:      strings.Repeat("ab", 32),
		PublicRef:   "https://images.example.test/base/variants/staging/" + strings.Repeat("a", 64),
		OpaqueRef:   strings.Repeat("a", 64),
	}
}
