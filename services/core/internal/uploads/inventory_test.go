package uploads

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

func TestStorageReferenceKeyInventoryAuthenticatesBeforeCountingAndBlocksRetirement(t *testing.T) {
	old := storageReferenceKey{ID: "old", Material: bytes.Repeat([]byte{0x41}, 32)}
	newKey := storageReferenceKey{ID: "new", Material: bytes.Repeat([]byte{0x42}, 32)}
	oldKeyring := mustStorageReferenceKeyring(t, old)
	rotated := mustStorageReferenceKeyring(t, newKey, old)
	scope := validCreateUploadCommand().Creation.Scope
	pendingContext := storageReferenceContext{Scope: scope, UploadID: "018f0f52-8c17-7a2e-8c2f-67a18d63d011", Kind: KindStockSheet, Phase: storageReferencePending}
	oldSealed, err := oldKeyring.seal(pendingContext, storageReference{Provider: "s3", Bucket: "private", ObjectKey: "raw/old"})
	if err != nil {
		t.Fatal(err)
	}
	finalContext := storageReferenceContext{Scope: scope, UploadID: "018f0f52-8c17-7a2e-8c2f-67a18d63d012", Kind: KindProductImage, Phase: storageReferenceFinalized}
	newSealed, err := rotated.seal(finalContext, storageReference{Provider: "s3", Bucket: "private", ObjectKey: "raw/new", VersionID: "v1"})
	if err != nil {
		t.Fatal(err)
	}
	store := &memoryInventoryStore{candidates: []storageReferenceCandidate{
		{Scope: scope, UploadID: pendingContext.UploadID, Kind: pendingContext.Kind, State: StateRequested, Phase: storageReferencePending, SealedEnvelope: oldSealed},
		{Scope: scope, UploadID: finalContext.UploadID, Kind: finalContext.Kind, State: StateReady, Phase: storageReferenceFinalized, SealedEnvelope: newSealed},
	}}
	inventory := NewStorageReferenceInventory(store, rotated)
	counts, err := inventory.CountsByAuthenticatedKeyID(context.Background(), validFinalizeCommand().Request)
	if err != nil {
		t.Fatalf("CountsByAuthenticatedKeyID: %v", err)
	}
	if counts["old"] != 1 || counts["new"] != 1 || len(counts) != 2 {
		t.Fatalf("counts = %#v", counts)
	}
	canRetire, err := inventory.CanRetireDecryptOnlyKey(context.Background(), validFinalizeCommand().Request, "old")
	if err != nil || canRetire {
		t.Fatalf("old retirement = %v, %v", canRetire, err)
	}
	if _, err := inventory.CanRetireDecryptOnlyKey(context.Background(), validFinalizeCommand().Request, "not-configured"); !errors.Is(err, ErrStorageReferenceInventoryInvalid) {
		t.Fatalf("unknown key retirement error = %v", err)
	}
	var nilInventory *StorageReferenceInventory
	if _, err := nilInventory.CanRetireDecryptOnlyKey(context.Background(), validFinalizeCommand().Request, "old"); !errors.Is(err, ErrStorageReferenceInventoryInvalid) {
		t.Fatalf("nil inventory retirement error = %v", err)
	}
}

func TestStorageReferenceKeyInventoryFailsClosedOnTamperOrContextMismatch(t *testing.T) {
	keyring := mustStorageReferenceKeyring(t, storageReferenceKey{ID: "primary", Material: bytes.Repeat([]byte{0x51}, 32)})
	scope := validCreateUploadCommand().Creation.Scope
	referenceContext := storageReferenceContext{Scope: scope, UploadID: "018f0f52-8c17-7a2e-8c2f-67a18d63d021", Kind: KindStockSheet, Phase: storageReferencePending}
	sealed, err := keyring.seal(referenceContext, storageReference{Provider: "s3", Bucket: "private", ObjectKey: "raw/item"})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name      string
		candidate storageReferenceCandidate
	}{
		{name: "tamper", candidate: storageReferenceCandidate{Scope: scope, UploadID: referenceContext.UploadID, Kind: KindStockSheet, State: StateRequested, Phase: storageReferencePending, SealedEnvelope: append(append([]byte(nil), sealed...), 0)}},
		{name: "context", candidate: storageReferenceCandidate{Scope: scope, UploadID: "018f0f52-8c17-7a2e-8c2f-67a18d63d022", Kind: KindStockSheet, State: StateRequested, Phase: storageReferencePending, SealedEnvelope: sealed}},
		{name: "requested row with finalized phase", candidate: storageReferenceCandidate{Scope: scope, UploadID: referenceContext.UploadID, Kind: KindStockSheet, State: StateRequested, Phase: storageReferenceFinalized, SealedEnvelope: sealed}},
		{name: "finalized row with pending phase", candidate: storageReferenceCandidate{Scope: scope, UploadID: referenceContext.UploadID, Kind: KindStockSheet, State: StateReady, Phase: storageReferencePending, SealedEnvelope: sealed}},
	} {
		t.Run(test.name, func(t *testing.T) {
			inventory := NewStorageReferenceInventory(&memoryInventoryStore{candidates: []storageReferenceCandidate{test.candidate}}, keyring)
			if counts, err := inventory.CountsByAuthenticatedKeyID(context.Background(), validFinalizeCommand().Request); err == nil || counts != nil {
				t.Fatalf("counts=%#v error=%v", counts, err)
			}
		})
	}
}

type memoryInventoryStore struct {
	candidates []storageReferenceCandidate
}

func (store *memoryInventoryStore) WithInventoryTenant(_ context.Context, _ UploadRequestContext, fn func(context.Context, storageReferenceInventoryTransaction) error) error {
	return fn(context.Background(), store)
}

func (store *memoryInventoryStore) ListStorageReferenceCandidates(_ context.Context, _ Scope, after string, limit int32) ([]storageReferenceCandidate, error) {
	result := make([]storageReferenceCandidate, 0, len(store.candidates))
	for _, candidate := range store.candidates {
		if candidate.UploadID > after {
			result = append(result, candidate)
		}
		if len(result) == int(limit) {
			break
		}
	}
	return result, nil
}
