package uploads

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const storageReferenceInventoryPageSize = 500

var ErrStorageReferenceInventoryInvalid = errors.New("storage reference inventory is invalid")

type storageReferenceCandidate struct {
	Scope          Scope
	UploadID       string
	Kind           UploadKind
	State          LifecycleState
	Phase          storageReferencePhase
	SealedEnvelope []byte
}

type StorageReferenceInventoryStore interface {
	WithInventoryTenant(context.Context, UploadRequestContext, func(context.Context, storageReferenceInventoryTransaction) error) error
}

type storageReferenceInventoryTransaction interface {
	ListStorageReferenceCandidates(context.Context, Scope, string, int32) ([]storageReferenceCandidate, error)
}

type StorageReferenceInventory struct {
	store   StorageReferenceInventoryStore
	keyring *StorageReferenceKeyring
}

func NewStorageReferenceInventory(store StorageReferenceInventoryStore, keyring *StorageReferenceKeyring) *StorageReferenceInventory {
	return &StorageReferenceInventory{store: store, keyring: keyring}
}

// CountsByAuthenticatedKeyID returns aggregate non-secret key IDs only. One
// bad row fails the entire inventory, so an unauthenticated outer key ID can
// never influence retirement decisions.
func (inventory *StorageReferenceInventory) CountsByAuthenticatedKeyID(ctx context.Context, request UploadRequestContext) (map[string]int64, error) {
	if inventory == nil || inventory.store == nil || inventory.keyring == nil || !request.Scope.Complete() {
		return nil, ErrStorageReferenceInventoryInvalid
	}
	counts := map[string]int64{}
	afterUploadID := ""
	for {
		var candidates []storageReferenceCandidate
		err := inventory.store.WithInventoryTenant(ctx, request, func(ctx context.Context, tx storageReferenceInventoryTransaction) error {
			var err error
			candidates, err = tx.ListStorageReferenceCandidates(ctx, request.Scope, afterUploadID, storageReferenceInventoryPageSize)
			return err
		})
		if err != nil {
			return nil, fmt.Errorf("%w: candidate read", ErrStorageReferenceInventoryInvalid)
		}
		for _, candidate := range candidates {
			keyID, err := inventory.authenticateCandidate(candidate)
			if err != nil {
				return nil, err
			}
			counts[keyID]++
			afterUploadID = candidate.UploadID
		}
		if len(candidates) < storageReferenceInventoryPageSize {
			break
		}
	}
	return counts, nil
}

func (inventory *StorageReferenceInventory) CanRetireDecryptOnlyKey(ctx context.Context, request UploadRequestContext, keyID string) (bool, error) {
	if inventory == nil || inventory.keyring == nil || keyID == "" || keyID != strings.TrimSpace(keyID) || keyID == inventory.keyring.primaryID {
		return false, ErrStorageReferenceInventoryInvalid
	}
	if _, configured := inventory.keyring.keys[keyID]; !configured {
		return false, ErrStorageReferenceInventoryInvalid
	}
	counts, err := inventory.CountsByAuthenticatedKeyID(ctx, request)
	if err != nil {
		return false, err
	}
	return counts[keyID] == 0, nil
}

func (inventory *StorageReferenceInventory) authenticateCandidate(candidate storageReferenceCandidate) (string, error) {
	if !candidate.Scope.Complete() || candidate.UploadID == "" || candidate.Kind == "" || len(candidate.SealedEnvelope) == 0 ||
		!storageReferencePhaseMatchesState(candidate.State, candidate.Phase) {
		return "", ErrStorageReferenceInventoryInvalid
	}
	context := storageReferenceContext{
		Scope: candidate.Scope, UploadID: candidate.UploadID, Kind: candidate.Kind, Phase: candidate.Phase,
	}
	keyID, err := inventory.keyring.authenticateKeyID(context, candidate.SealedEnvelope)
	if err != nil {
		return "", ErrStorageReferenceInventoryInvalid
	}
	return keyID, nil
}

func storageReferencePhaseMatchesState(state LifecycleState, phase storageReferencePhase) bool {
	switch state {
	case StateRequested, StateUploaded:
		return phase == storageReferencePending
	case StateFinalizePending, StateScanQueued, StateScanning, StateProcessing, StateReady,
		StateFailedValidation, StateFailedProcessing, StateQuarantined:
		return phase == storageReferenceFinalized
	case StateCancelled:
		return phase == storageReferencePending || phase == storageReferenceFinalized
	default:
		return false
	}
}
