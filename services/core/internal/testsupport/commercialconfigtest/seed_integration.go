//go:build integration

package commercialconfigtest

import (
	"context"

	"github.com/zapna/core/internal/commercialconfig"
	"github.com/zapna/core/internal/db"
)

const (
	seedRevisionActorID   = "v2-039-commercialconfigtest"
	seedRevisionRequestID = "v2-039-commercialconfigtest-seed"
)

const insertRevisionSQL = `
	INSERT INTO public.commerce_configuration_revision (
		tenant_id,
		store_id,
		outlet_id,
		version,
		minimum_order_subtotal_paise,
		delivery_fee_paise,
		free_delivery_subtotal_threshold_paise,
		created_by_actor_id
	)
	VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5, $6, $7, $8)
`

func SeedRevision(
	ctx context.Context,
	database db.Beginner,
	facts commercialconfig.Facts,
) error {
	if err := facts.Validate(); err != nil {
		return err
	}
	return db.WithTenant(ctx, database, db.TenantContext{
		TenantID:  facts.Scope.TenantID,
		RequestID: seedRevisionRequestID,
		ActorID:   seedRevisionActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		if err := commercialconfig.LockScope(ctx, tx, facts.Scope); err != nil {
			return err
		}
		_, err := tx.Exec(
			ctx,
			insertRevisionSQL,
			facts.Scope.TenantID,
			facts.Scope.StoreID,
			facts.Scope.OutletID,
			facts.Version,
			facts.MinimumOrderSubtotalPaise,
			facts.DeliveryFeePaise,
			facts.FreeDeliverySubtotalThresholdPaise,
			seedRevisionActorID,
		)
		return err
	})
}
