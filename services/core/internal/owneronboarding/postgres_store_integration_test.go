//go:build integration

package owneronboarding

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

func TestInitialOwnerInvitationMigratesAndRoundTripsThroughForcedRLS(t *testing.T) {
	if os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL") == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	pool, cleanup, err := integrationdb.OpenMigratedHead(
		ctx,
		migrationDirectory,
		"owner-bootstrap",
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cleanup(context.Background()) })

	store := NewPostgresStore(pool)
	service, err := NewService(store, bytes.Repeat([]byte{0x41}, sha256.Size))
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.Provision(ctx, ProvisionRequest{
		SupermarketRef:   "pilot-supermarket",
		StoreName:        "Pilot Supermarket",
		OwnerPhoneE164:   "+919876543210",
		CreatedByActorID: ProvisionerActorID,
		RequestID:        "owner-bootstrap-integration-provision",
		ExpiresAt:        time.Now().UTC().Add(24 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	status, err := service.Status(
		ctx,
		result.InvitationID,
		ProvisionerActorID,
		"owner-bootstrap-integration-status",
	)
	if err != nil {
		t.Fatal(err)
	}
	if status.InvitationID != result.InvitationID ||
		status.PhoneBindingRef != result.PhoneBindingRef ||
		status.State != InviteStatePending ||
		status.Version != 1 ||
		!status.ExpiresAt.Equal(result.ExpiresAt) {
		t.Fatalf("durable invitation status = %#v, provision result = %#v", status, result)
	}

	var unscopedCount int
	if err := pool.QueryRow(ctx, `
		SELECT count(*)
		FROM public.initial_owner_invitation
	`).Scan(&unscopedCount); err != nil {
		t.Fatal(err)
	}
	if unscopedCount != 0 {
		t.Fatalf("unscoped runtime read exposed %d owner invitations", unscopedCount)
	}

	var storeCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.store`).Scan(&storeCount); err != nil {
		t.Fatal(err)
	}
	if storeCount != 0 {
		t.Fatalf("invite provisioning created %d store rows before OTP bootstrap", storeCount)
	}
	if _, err := service.Provision(ctx, ProvisionRequest{
		SupermarketRef:   "second-supermarket",
		StoreName:        "Second Supermarket",
		OwnerPhoneE164:   "+919876543211",
		CreatedByActorID: ProvisionerActorID,
		RequestID:        "owner-bootstrap-second-provision",
		ExpiresIn:        24 * time.Hour,
	}); !errors.Is(err, ErrInviteAlreadyExists) {
		t.Fatalf("second pilot bootstrap authority = %v, want singleton rejection", err)
	}
	updateErr := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "owner.invite.consume",
		RequestID: "owner-bootstrap-forbidden-update",
		ActorID:   "service:owner-onboarding",
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE public.initial_owner_invitation
			SET state = 'consumed',
				version = version + 1,
				consumed_at = now()
			WHERE invitation_id = $1::uuid
		`, result.InvitationID)
		return err
	})
	if updateErr == nil {
		t.Fatal("runtime received table-wide invitation update authority")
	}
	t.Logf(
		"safe_invite_receipt invitation_id=%s phone_binding_ref=%s state=%s",
		status.InvitationID,
		status.PhoneBindingRef,
		status.State,
	)
}

func TestInitialOwnerInvitationUpgradeFromApplied013RepairsAuthority(t *testing.T) {
	if os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL") == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	fixture, cleanup, err := integrationdb.OpenMigratedStagedAtVersion(
		ctx,
		migrationDirectory,
		"owner-bootstrap-upgrade",
		202608100013,
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cleanup(context.Background()) })

	store := NewPostgresStore(fixture.Runtime)
	service, err := NewService(store, bytes.Repeat([]byte{0x42}, sha256.Size))
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.Provision(ctx, ProvisionRequest{
		SupermarketRef:   "approved-pilot",
		StoreName:        "Approved Pilot",
		OwnerPhoneE164:   "+919876543210",
		CreatedByActorID: ProvisionerActorID,
		RequestID:        "owner-bootstrap-upgrade-provision",
		ExpiresIn:        24 * time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := fixture.ApplyRepositoryHead(ctx); err != nil {
		t.Fatal(err)
	}

	var slot string
	if err := db.WithPlatformGlobal(ctx, fixture.Runtime, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    ProvisionAction,
		RequestID: "owner-bootstrap-upgrade-slot-read",
		ActorID:   ProvisionerActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT bootstrap_slot
			FROM public.initial_owner_invitation
			WHERE invitation_id = $1::uuid
		`, result.InvitationID).Scan(&slot)
	}); err != nil {
		t.Fatal(err)
	}
	if slot != "pilot-initial-owner" {
		t.Fatalf("backfilled bootstrap slot = %q", slot)
	}

	updateErr := db.WithPlatformGlobal(ctx, fixture.Runtime, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "owner.invite.consume",
		RequestID: "owner-bootstrap-upgrade-forbidden-update",
		ActorID:   "service:owner-onboarding",
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE public.initial_owner_invitation
			SET state = 'consumed',
				version = version + 1,
				consumed_at = now()
			WHERE invitation_id = $1::uuid
		`, result.InvitationID)
		return err
	})
	if updateErr == nil {
		t.Fatal("forward migration retained table-wide invitation update authority")
	}

	if _, err := service.Provision(ctx, ProvisionRequest{
		SupermarketRef:   "second-approved-pilot",
		StoreName:        "Second Approved Pilot",
		OwnerPhoneE164:   "+919876543211",
		CreatedByActorID: ProvisionerActorID,
		RequestID:        "owner-bootstrap-upgrade-second-provision",
		ExpiresIn:        24 * time.Hour,
	}); !errors.Is(err, ErrInviteAlreadyExists) {
		t.Fatalf("post-upgrade second bootstrap authority = %v, want singleton rejection", err)
	}
}
