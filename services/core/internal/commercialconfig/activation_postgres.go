package commercialconfig

import (
	"context"

	"github.com/zapna/core/internal/db"
)

const insertActivationFactsSQL = `
	INSERT INTO public.commerce_configuration_revision (
		tenant_id, store_id, outlet_id, version,
		minimum_order_subtotal_paise, delivery_fee_paise,
		free_delivery_subtotal_threshold_paise, created_by_actor_id
	)
	VALUES ($1::uuid, $2::uuid, $3::uuid, $4::bigint, $5::bigint, $6::bigint, $7::bigint, $8)
`

func insertActivationFacts(ctx context.Context, tx db.Tx, facts Facts, actorID string) error {
	if tx == nil || facts.Validate() != nil || actorID == "" {
		return ErrActivationUnavailable
	}
	tag, err := tx.Exec(
		ctx, insertActivationFactsSQL,
		facts.Scope.TenantID, facts.Scope.StoreID, facts.Scope.OutletID, facts.Version,
		facts.MinimumOrderSubtotalPaise, facts.DeliveryFeePaise,
		facts.FreeDeliverySubtotalThresholdPaise, actorID,
	)
	if err != nil || tag.RowsAffected() != 1 {
		return ErrActivationUnavailable
	}
	return nil
}
