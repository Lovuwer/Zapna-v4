package uploads

import (
	"bytes"
	"errors"
	"testing"
)

func TestStorageReferencePendingAndFinalizedRoundTrip(t *testing.T) {
	keyring := mustStorageReferenceKeyring(t,
		storageReferenceKey{ID: "primary-2026-07", Material: bytes.Repeat([]byte{0x11}, 32)},
	)
	context := storageReferenceContext{
		Scope: Scope{
			TenantID: "11111111-1111-4111-8111-111111111111",
			StoreID:  "22222222-2222-4222-8222-222222222222",
			OutletID: "33333333-3333-4333-8333-333333333333",
		},
		UploadID: "44444444-4444-4444-8444-444444444444",
		Kind:     KindStockSheet,
		Phase:    storageReferencePending,
	}
	pending := storageReference{
		Provider:  "s3",
		Bucket:    "zapna-private-uploads",
		ObjectKey: "tenant/opaque-object",
	}

	sealedPending, err := keyring.seal(context, pending)
	if err != nil {
		t.Fatalf("seal pending reference: %v", err)
	}
	if bytes.Contains(sealedPending, []byte(pending.Bucket)) || bytes.Contains(sealedPending, []byte(pending.ObjectKey)) {
		t.Fatal("sealed pending reference exposed plaintext storage authority")
	}
	openedPending, err := keyring.open(context, sealedPending)
	if err != nil {
		t.Fatalf("open pending reference: %v", err)
	}
	if openedPending != pending {
		t.Fatalf("opened pending reference = %#v, want %#v", openedPending, pending)
	}

	finalizedContext := context
	finalizedContext.Phase = storageReferenceFinalized
	finalized := pending
	finalized.VersionID = "opaque-version-id"
	sealedFinalized, err := keyring.seal(finalizedContext, finalized)
	if err != nil {
		t.Fatalf("seal finalized reference: %v", err)
	}
	openedFinalized, err := keyring.open(finalizedContext, sealedFinalized)
	if err != nil {
		t.Fatalf("open finalized reference: %v", err)
	}
	if openedFinalized != finalized {
		t.Fatalf("opened finalized reference = %#v, want %#v", openedFinalized, finalized)
	}

	if _, err := keyring.seal(context, finalized); !errors.Is(err, errStorageReferenceInvalid) {
		t.Fatalf("pending reference accepted version ID: %v", err)
	}
	if _, err := keyring.seal(finalizedContext, pending); !errors.Is(err, errStorageReferenceInvalid) {
		t.Fatalf("finalized reference accepted missing version ID: %v", err)
	}
	reserved := finalized
	reserved.VersionID = "null"
	if _, err := keyring.seal(finalizedContext, reserved); !errors.Is(err, errStorageReferenceInvalid) {
		t.Fatalf("finalized reference accepted reserved null version ID: %v", err)
	}
}

func TestStorageReferenceRejectsTamperingAndContextSubstitution(t *testing.T) {
	keyring := mustStorageReferenceKeyring(t,
		storageReferenceKey{ID: "primary-a", Material: bytes.Repeat([]byte{0x21}, 32)},
	)
	context := storageReferenceContext{
		Scope: Scope{
			TenantID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
			StoreID:  "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
			OutletID: "cccccccc-cccc-4ccc-8ccc-cccccccccccc",
		},
		UploadID: "dddddddd-dddd-4ddd-8ddd-dddddddddddd",
		Kind:     KindProductImage,
		Phase:    storageReferencePending,
	}
	sealed, err := keyring.seal(context, storageReference{
		Provider:  "s3",
		Bucket:    "private-bucket",
		ObjectKey: "opaque-key",
	})
	if err != nil {
		t.Fatal(err)
	}

	tampered := append([]byte(nil), sealed...)
	tampered[len(tampered)-1] ^= 0x01
	if _, err := keyring.open(context, tampered); !errors.Is(err, errStorageReferenceAuthentication) {
		t.Fatalf("ciphertext tampering error = %v", err)
	}

	for name, mutate := range map[string]func(*storageReferenceContext){
		"tenant": func(candidate *storageReferenceContext) {
			candidate.Scope.TenantID = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
		},
		"store": func(candidate *storageReferenceContext) {
			candidate.Scope.StoreID = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
		},
		"outlet": func(candidate *storageReferenceContext) {
			candidate.Scope.OutletID = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
		},
		"upload": func(candidate *storageReferenceContext) { candidate.UploadID = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee" },
		"kind":   func(candidate *storageReferenceContext) { candidate.Kind = KindStockSheet },
		"phase":  func(candidate *storageReferenceContext) { candidate.Phase = storageReferenceFinalized },
	} {
		t.Run(name, func(t *testing.T) {
			candidate := context
			mutate(&candidate)
			if _, err := keyring.open(candidate, sealed); !errors.Is(err, errStorageReferenceAuthentication) {
				t.Fatalf("context substitution error = %v", err)
			}
		})
	}

	parsed, err := parseStorageReferenceEnvelope(sealed)
	if err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*storageReferenceEnvelope){
		"domain":    func(candidate *storageReferenceEnvelope) { candidate.Domain = "zapna.upload.other" },
		"algorithm": func(candidate *storageReferenceEnvelope) { candidate.Algorithm = "AES-128-GCM" },
		"version":   func(candidate *storageReferenceEnvelope) { candidate.Version = 2 },
		"key_id":    func(candidate *storageReferenceEnvelope) { candidate.KeyID = "unknown-key" },
	} {
		t.Run(name, func(t *testing.T) {
			candidate := parsed.clone()
			mutate(&candidate)
			mutated, err := candidate.marshal()
			if err != nil {
				t.Fatal(err)
			}
			if _, err := keyring.open(context, mutated); err == nil {
				t.Fatal("header substitution unexpectedly authenticated")
			}
		})
	}

	if _, err := keyring.open(context, append(sealed, 0)); !errors.Is(err, errStorageReferenceEncoding) {
		t.Fatalf("trailing noncanonical envelope error = %v", err)
	}
}

func TestStorageReferenceKeyRotationAndConfigurationValidation(t *testing.T) {
	oldKey := storageReferenceKey{ID: "old", Material: bytes.Repeat([]byte{0x31}, 32)}
	newKey := storageReferenceKey{ID: "new", Material: bytes.Repeat([]byte{0x32}, 32)}
	oldRing := mustStorageReferenceKeyring(t, oldKey)
	rotatedRing := mustStorageReferenceKeyring(t, newKey, oldKey)
	context := storageReferenceContext{
		Scope: Scope{
			TenantID: "11111111-1111-4111-8111-111111111111",
			StoreID:  "22222222-2222-4222-8222-222222222222",
			OutletID: "33333333-3333-4333-8333-333333333333",
		},
		UploadID: "44444444-4444-4444-8444-444444444444",
		Kind:     KindProductImage,
		Phase:    storageReferencePending,
	}
	reference := storageReference{Provider: "s3", Bucket: "private", ObjectKey: "opaque"}

	oldEnvelope, err := oldRing.seal(context, reference)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rotatedRing.open(context, oldEnvelope); err != nil {
		t.Fatalf("retained decrypt-only key did not open old envelope: %v", err)
	}
	newEnvelope, err := rotatedRing.seal(context, reference)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := parseStorageReferenceEnvelope(newEnvelope)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.KeyID != newKey.ID {
		t.Fatalf("new write key ID = %q, want primary %q", parsed.KeyID, newKey.ID)
	}
	if _, err := oldRing.open(context, newEnvelope); !errors.Is(err, errStorageReferenceUnknownKey) {
		t.Fatalf("removed key error = %v", err)
	}

	invalid := []struct {
		name        string
		primary     storageReferenceKey
		decryptOnly []storageReferenceKey
	}{
		{name: "empty key id", primary: storageReferenceKey{Material: bytes.Repeat([]byte{1}, 32)}},
		{name: "short material", primary: storageReferenceKey{ID: "primary", Material: bytes.Repeat([]byte{1}, 31)}},
		{name: "duplicate id", primary: newKey, decryptOnly: []storageReferenceKey{{ID: "new", Material: bytes.Repeat([]byte{3}, 32)}}},
		{name: "duplicate material alias", primary: newKey, decryptOnly: []storageReferenceKey{{ID: "alias", Material: append([]byte(nil), newKey.Material...)}}},
	}
	for _, test := range invalid {
		t.Run(test.name, func(t *testing.T) {
			if _, err := newStorageReferenceKeyring(test.primary, test.decryptOnly...); !errors.Is(err, errStorageReferenceKeyring) {
				t.Fatalf("configuration error = %v", err)
			}
		})
	}
}

func mustStorageReferenceKeyring(t *testing.T, primary storageReferenceKey, decryptOnly ...storageReferenceKey) *storageReferenceKeyring {
	t.Helper()
	keyring, err := newStorageReferenceKeyring(primary, decryptOnly...)
	if err != nil {
		t.Fatalf("new storage reference keyring: %v", err)
	}
	return keyring
}
