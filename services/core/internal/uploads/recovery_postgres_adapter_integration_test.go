//go:build integration

package uploads

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	coredb "github.com/zapna/core/internal/db"
)

func TestRecoveryPostgresAdapterUsesExactForcedRLSScopeAndAuthenticatesKeyring(t *testing.T) {
	ctx, pool := openUploadIntegrationPool(t)
	first := seedUploadIntegrationScope(t, ctx, pool)
	second := seedUploadIntegrationScope(t, ctx, pool)
	keyring := mustUploadIntegrationKeyring(t, "recovery", 0x71)

	for _, fixture := range []uploadIntegrationFixture{first, second} {
		service := NewUploadService(UploadServiceConfig{
			Transactions: NewPostgresUploadStore(pool),
			Storage:      &postgresIntegrationStorage{keyring: keyring},
			NewUploadID:  uuid.NewString,
		})
		if _, err := service.Create(
			ctx,
			uploadIntegrationCreateCommand(fixture, "recovery-"+uuid.NewString(), uuid.NewString()),
		); err != nil {
			t.Fatalf("create recovery inventory upload: %v", err)
		}
	}

	store := NewPostgresUploadRecoveryStore(pool, keyring, recoveryIntegrationApproval{})
	request := UploadRequestContext{
		Scope: first.scope, ActorType: "platform_member",
		ActorID: first.actorID, RequestID: uuid.NewString(),
	}
	var inventory []recoveryExportInventoryItem
	err := store.WithRecoveryExportTenant(ctx, request, func(
		ctx context.Context,
		tx recoveryExportTransaction,
	) error {
		var listErr error
		inventory, listErr = tx.ListRecoveryExportInventory(ctx, first.scope)
		return listErr
	})
	if err != nil {
		t.Fatalf("list exact recovery inventory: %v", err)
	}
	if len(inventory) != 1 || !inventory[0].Identity.Scope.Matches(first.scope) {
		t.Fatalf("recovery inventory = %#v, want exactly first forced-RLS scope", inventory)
	}
	err = store.WithRecoveryExportTenant(ctx, request, func(
		ctx context.Context,
		tx recoveryExportTransaction,
	) error {
		_, listErr := tx.ListRecoveryExportInventory(ctx, second.scope)
		return listErr
	})
	if !errors.Is(err, ErrRecoveryValidation) {
		t.Fatalf("different configured scope error = %v, want %v", err, ErrRecoveryValidation)
	}

	err = store.WithRecoveryTenant(ctx, request, func(ctx context.Context, tx recoveryTransaction) error {
		return tx.ValidateStorageKeyringInventory(ctx, first.scope)
	})
	if err != nil {
		t.Fatalf("authenticate recovery keyring inventory: %v", err)
	}

	oldEnvelope := append([]byte(nil), inventory[0].SealedEnvelope...)
	newEnvelope := bytes.Repeat([]byte{'n'}, 80)
	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: first.scope.TenantID, RequestID: uuid.NewString(), ActorID: first.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		if _, resealErr := coredb.NewV2029Queries(tx).ResealV2029RecoveryUploadObject(
			ctx,
			coredb.ResealV2029RecoveryUploadObjectParams{
				TenantID:                    first.scope.TenantID,
				StoreID:                     first.scope.StoreID,
				OutletID:                    first.scope.OutletID,
				UploadID:                    inventory[0].Identity.UploadID,
				Kind:                        string(inventory[0].Identity.Kind),
				Phase:                       string(inventory[0].Phase),
				OldStorageReferenceEnvelope: oldEnvelope,
				NewStorageReferenceEnvelope: newEnvelope,
			},
		); resealErr != nil {
			return resealErr
		}
		var persisted []byte
		if queryErr := tx.QueryRow(ctx, `
			SELECT storage_reference_envelope
			FROM upload_object
			WHERE tenant_id = $1::uuid
			  AND store_id = $2::uuid
			  AND outlet_id = $3::uuid
			  AND upload_id = $4::uuid
			  AND kind = $5::text
		`, first.scope.TenantID, first.scope.StoreID, first.scope.OutletID,
			inventory[0].Identity.UploadID, inventory[0].Identity.Kind,
		).Scan(&persisted); queryErr != nil {
			return queryErr
		}
		if len(persisted) == 0 || bytes.Equal(persisted, oldEnvelope) || !bytes.Equal(persisted, newEnvelope) {
			t.Fatalf("pending envelope was not replaced with distinct non-empty target authority")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("replace recovery envelope: %v", err)
	}
	err = store.WithRecoveryTenant(ctx, request, func(ctx context.Context, tx recoveryTransaction) error {
		return tx.ValidateStorageKeyringInventory(ctx, first.scope)
	})
	if !errors.Is(err, ErrRecoveryValidation) {
		t.Fatalf("tampered keyring inventory error = %v, want %v", err, ErrRecoveryValidation)
	}
}

type recoveryIntegrationApproval struct{}

func (recoveryIntegrationApproval) ConsumeRecoveryApprovalTx(
	ctx context.Context,
	tx coredb.Tx,
	_ RecoveryApprovalConsumeRequest,
	mutation func(context.Context, coredb.Tx) error,
) error {
	return mutation(ctx, tx)
}

func TestRecoveryPostgresAdapterRequiresOfflineAuthorities(t *testing.T) {
	ctx, pool := openUploadIntegrationPool(t)
	fixture := seedUploadIntegrationScope(t, ctx, pool)
	request := UploadRequestContext{
		Scope: fixture.scope, ActorType: "platform_member",
		ActorID: fixture.actorID, RequestID: uuid.NewString(),
	}
	err := NewPostgresUploadStore(pool).WithRecoveryTenant(
		ctx,
		request,
		func(context.Context, recoveryTransaction) error { return nil },
	)
	if !errors.Is(err, ErrRecoveryConfiguration) {
		t.Fatalf("runtime store recovery error = %v, want %v", err, ErrRecoveryConfiguration)
	}
}
