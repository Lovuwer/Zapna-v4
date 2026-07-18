//go:build integration

package uploads

import (
	"bytes"
	"context"
	"errors"
	"strings"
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

func TestRecoveryPostgresAdapterResumesCheckpointAfterFencedTargetTakeover(t *testing.T) {
	ctx, pool := openUploadIntegrationPool(t)
	fixture := seedUploadIntegrationScope(t, ctx, pool)
	keyring := mustUploadIntegrationKeyring(t, "recovery-resume", 0x72)
	creator := NewUploadService(UploadServiceConfig{
		Transactions: NewPostgresUploadStore(pool),
		Storage:      &postgresIntegrationStorage{keyring: keyring},
		NewUploadID:  uuid.NewString,
	})
	for range 2 {
		if _, err := creator.Create(
			ctx,
			uploadIntegrationCreateCommand(fixture, "recovery-resume-"+uuid.NewString(), uuid.NewString()),
		); err != nil {
			t.Fatalf("create recovery resume upload: %v", err)
		}
	}

	coordinator := NewPostgresUploadMaintenanceCoordinator(pool)
	source := maintenanceIntegrationRequest(fixture.scope, fixture.actorID)
	sourceLease, err := coordinator.BeginSourceMaintenance(ctx, source)
	if err != nil {
		t.Fatalf("begin source maintenance: %v", err)
	}
	t.Cleanup(func() {
		_ = coordinator.FinishSourceMaintenance(ctx, source, sourceLease.FencingToken)
	})
	target := UploadRestoreLeaseRequest{
		UploadMaintenanceRequest: maintenanceIntegrationRequest(fixture.scope, fixture.actorID),
		ManifestSHA256:           strings.Repeat("a", 64),
	}
	target.EpochID = source.EpochID
	firstLease, err := coordinator.BeginTargetRestore(ctx, target)
	if err != nil {
		t.Fatalf("begin target restore: %v", err)
	}
	activeTarget := target
	activeTargetFence := firstLease.FencingToken
	t.Cleanup(func() {
		_ = coordinator.FinishTargetRestore(ctx, activeTarget, activeTargetFence)
	})

	approval := &singleUseRecoveryIntegrationApproval{}
	store := NewPostgresUploadRecoveryStore(pool, keyring, approval)
	request := UploadRequestContext{
		Scope: fixture.scope, ActorType: "platform_member",
		ActorID: fixture.actorID, RequestID: uuid.NewString(),
	}
	authorization := recoveryApplyAuthorization{
		Scope:               fixture.scope,
		Action:              recoveryApplyAction,
		ActorID:             fixture.actorID,
		RequestID:           request.RequestID,
		ApprovalID:          uuid.NewString(),
		IdempotencyKey:      uuid.NewString(),
		DryRunReportSHA256:  strings.Repeat("b", 64),
		InputBindingSHA256:  strings.Repeat("c", 64),
		CompletedLogicalIDs: map[string]struct{}{},
	}

	var rows []recoveryRestoreRow
	var firstLogicalID string
	err = store.WithRecoveryTenant(ctx, request, func(ctx context.Context, tx recoveryTransaction) error {
		if err := tx.RequireTargetRestore(ctx, target, firstLease.FencingToken); err != nil {
			return err
		}
		var listErr error
		rows, listErr = tx.ListRecoveryRestoreRows(ctx, fixture.scope)
		if listErr != nil {
			return listErr
		}
		if len(rows) != 2 {
			t.Fatalf("restore rows = %d, want 2", len(rows))
		}
		claim, beginErr := tx.BeginRecoveryApply(ctx, authorization)
		if beginErr != nil || claim.Disposition != recoveryApplyStarted {
			t.Fatalf("begin recovery apply: claim=%#v err=%v", claim, beginErr)
		}
		firstLogicalID, beginErr = recoveryLogicalID(rows[0].Identity)
		if beginErr != nil {
			return beginErr
		}
		envelope, sealErr := recoveryIntegrationEnvelope(keyring, rows[0], "first")
		if sealErr != nil {
			return sealErr
		}
		return tx.ResealRecoveryObject(ctx, authorization, rows[0], firstLogicalID, envelope)
	})
	if err != nil {
		t.Fatalf("checkpoint first recovery object: %v", err)
	}
	if approval.calls != 1 {
		t.Fatalf("approval consumptions = %d, want 1", approval.calls)
	}

	expireMaintenanceIntegrationLease(t, ctx, pool, fixture.scope, fixture.actorID, "upload_restore_lease")
	takeover := target
	takeover.LeaseID = uuid.NewString()
	takeover.RequestID = uuid.NewString()
	secondLease, err := coordinator.BeginTargetRestore(ctx, takeover)
	if err != nil {
		t.Fatalf("take over target restore: %v", err)
	}
	if secondLease.FencingToken != firstLease.FencingToken+1 {
		t.Fatalf("takeover fence = %d, want %d", secondLease.FencingToken, firstLease.FencingToken+1)
	}
	activeTarget = takeover
	activeTargetFence = secondLease.FencingToken
	err = store.WithRecoveryTenant(ctx, request, func(ctx context.Context, tx recoveryTransaction) error {
		return tx.RequireTargetRestore(ctx, target, firstLease.FencingToken)
	})
	if !errors.Is(err, ErrUploadMaintenanceLeaseStale) {
		t.Fatalf("stale restore lease error = %v, want %v", err, ErrUploadMaintenanceLeaseStale)
	}

	err = store.WithRecoveryTenant(ctx, request, func(ctx context.Context, tx recoveryTransaction) error {
		if err := tx.RequireTargetRestore(ctx, takeover, secondLease.FencingToken); err != nil {
			return err
		}
		claim, beginErr := tx.BeginRecoveryApply(ctx, authorization)
		if beginErr != nil {
			return beginErr
		}
		if claim.Disposition != recoveryApplyResume || len(claim.CompletedLogicalIDs) != 1 {
			t.Fatalf("resume claim = %#v", claim)
		}
		if _, completed := claim.CompletedLogicalIDs[firstLogicalID]; !completed {
			t.Fatalf("resume lost completed checkpoint %s", firstLogicalID)
		}
		authorization.CompletedLogicalIDs = claim.CompletedLogicalIDs
		for _, row := range rows {
			logicalID, logicalErr := recoveryLogicalID(row.Identity)
			if logicalErr != nil {
				return logicalErr
			}
			if _, completed := authorization.CompletedLogicalIDs[logicalID]; completed {
				continue
			}
			envelope, sealErr := recoveryIntegrationEnvelope(keyring, row, "resume")
			if sealErr != nil {
				return sealErr
			}
			if resealErr := tx.ResealRecoveryObject(
				ctx, authorization, row, logicalID, envelope,
			); resealErr != nil {
				return resealErr
			}
			authorization.CompletedLogicalIDs[logicalID] = struct{}{}
		}
		return tx.CompleteRecoveryApply(
			ctx,
			authorization,
			recoveryApplyReport(authorization.InputBindingSHA256),
		)
	})
	if err != nil {
		t.Fatalf("resume recovery apply: %v", err)
	}
	if approval.calls != 1 {
		t.Fatalf("resume consumed approval again: calls=%d", approval.calls)
	}

	for name, mutate := range map[string]func(*recoveryApplyAuthorization){
		"actor": func(candidate *recoveryApplyAuthorization) {
			candidate.ActorID = uuid.NewString()
		},
		"request": func(candidate *recoveryApplyAuthorization) {
			candidate.RequestID = uuid.NewString()
		},
		"approval": func(candidate *recoveryApplyAuthorization) {
			candidate.ApprovalID = uuid.NewString()
		},
		"scope": func(candidate *recoveryApplyAuthorization) {
			candidate.Scope.OutletID = uuid.NewString()
		},
	} {
		t.Run(name, func(t *testing.T) {
			candidate := authorization
			mutate(&candidate)
			err := store.WithRecoveryTenant(ctx, request, func(ctx context.Context, tx recoveryTransaction) error {
				_, beginErr := tx.BeginRecoveryApply(ctx, candidate)
				return beginErr
			})
			if err == nil {
				t.Fatalf("changed %s resumed recovery checkpoint", name)
			}
		})
	}
	differentKey := authorization
	differentKey.IdempotencyKey = uuid.NewString()
	err = store.WithRecoveryTenant(ctx, request, func(ctx context.Context, tx recoveryTransaction) error {
		_, beginErr := tx.BeginRecoveryApply(ctx, differentKey)
		return beginErr
	})
	if !errors.Is(err, ErrRecoveryApproval) || approval.calls != 2 {
		t.Fatalf("different idempotency key: err=%v approval calls=%d", err, approval.calls)
	}
	wrongManifest := takeover
	wrongManifest.ManifestSHA256 = strings.Repeat("d", 64)
	err = store.WithRecoveryTenant(ctx, request, func(ctx context.Context, tx recoveryTransaction) error {
		return tx.RequireTargetRestore(ctx, wrongManifest, secondLease.FencingToken)
	})
	if !errors.Is(err, ErrUploadMaintenanceLeaseStale) {
		t.Fatalf("different manifest lease error = %v, want %v", err, ErrUploadMaintenanceLeaseStale)
	}
}

type singleUseRecoveryIntegrationApproval struct {
	calls    int
	consumed bool
}

func (approval *singleUseRecoveryIntegrationApproval) ConsumeRecoveryApprovalTx(
	ctx context.Context,
	tx coredb.Tx,
	_ RecoveryApprovalConsumeRequest,
	mutation func(context.Context, coredb.Tx) error,
) error {
	approval.calls++
	if approval.consumed {
		return ErrRecoveryApproval
	}
	if err := mutation(ctx, tx); err != nil {
		return err
	}
	approval.consumed = true
	return nil
}

func recoveryIntegrationEnvelope(
	keyring *StorageReferenceKeyring,
	row recoveryRestoreRow,
	suffix string,
) ([]byte, error) {
	return keyring.seal(storageReferenceContext{
		Scope:    row.Identity.Scope,
		UploadID: row.Identity.UploadID,
		Kind:     row.Identity.Kind,
		Phase:    row.Phase,
	}, storageReference{
		Provider:  "s3",
		Bucket:    "recovery-target",
		ObjectKey: "raw/recovery/" + suffix + "/" + row.Identity.UploadID,
	})
}
