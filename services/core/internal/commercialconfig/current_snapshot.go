package commercialconfig

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/tenantscope"
)

// currentSnapshotSQL deliberately reads the outlet and its latest revision in
// one tenant-scoped query.  The non-null revision_present marker distinguishes
// an existing outlet with no revision from a corrupt partially-null revision.
const currentSnapshotSQL = `
	SELECT outlet.tenant_id::text, outlet.store_id::text, outlet.outlet_id::text,
		revision.revision_present,
		revision.version, revision.minimum_order_subtotal_paise,
		revision.delivery_fee_paise,
		revision.free_delivery_subtotal_threshold_paise
	FROM public.outlet AS outlet
	LEFT JOIN LATERAL (
		SELECT TRUE::boolean AS revision_present,
			version, minimum_order_subtotal_paise, delivery_fee_paise,
			free_delivery_subtotal_threshold_paise
		FROM public.commerce_configuration_revision
		WHERE tenant_id = outlet.tenant_id
			AND store_id = outlet.store_id
			AND outlet_id = outlet.outlet_id
		ORDER BY version DESC
		LIMIT 1
	) AS revision ON TRUE
	WHERE outlet.tenant_id = $1::uuid
		AND outlet.store_id = $2::uuid
		AND outlet.outlet_id = $3::uuid
`

// CurrentSnapshot is the product-owned distinction between outlet existence
// and a configured commercial revision.  An unconfigured outlet is a valid
// state for the public read contract and must not be treated as corruption.
type CurrentSnapshot struct {
	OutletExists bool
	Configured   bool
	Facts        Facts
}

type currentSnapshotRow struct {
	scope           tenantscope.Scope
	revisionPresent pgtype.Bool
	version         pgtype.Int8
	minimum         pgtype.Int8
	delivery        pgtype.Int8
	threshold       pgtype.Int8
}

func readCurrentSnapshot(
	ctx context.Context,
	tx db.Tx,
	scope tenantscope.Scope,
) (CurrentSnapshot, error) {
	var row currentSnapshotRow
	err := tx.QueryRow(
		ctx,
		currentSnapshotSQL,
		scope.TenantID,
		scope.StoreID,
		scope.OutletID,
	).Scan(
		&row.scope.TenantID,
		&row.scope.StoreID,
		&row.scope.OutletID,
		&row.revisionPresent,
		&row.version,
		&row.minimum,
		&row.delivery,
		&row.threshold,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return CurrentSnapshot{}, nil
	}
	if err != nil {
		return CurrentSnapshot{}, err
	}
	if !row.scope.CanonicalUUIDs() || !row.scope.Matches(scope) {
		return CurrentSnapshot{}, ErrCurrentCorrupt
	}

	if !row.revisionPresent.Valid {
		if row.version.Valid || row.minimum.Valid || row.delivery.Valid || row.threshold.Valid {
			return CurrentSnapshot{}, ErrCurrentCorrupt
		}
		return CurrentSnapshot{OutletExists: true}, nil
	}
	if !row.revisionPresent.Bool || !row.version.Valid || !row.minimum.Valid ||
		!row.delivery.Valid || !row.threshold.Valid {
		return CurrentSnapshot{}, ErrCurrentCorrupt
	}

	facts := Facts{
		Scope:                              row.scope,
		Version:                            row.version.Int64,
		MinimumOrderSubtotalPaise:          Paise(row.minimum.Int64),
		DeliveryFeePaise:                   Paise(row.delivery.Int64),
		FreeDeliverySubtotalThresholdPaise: Paise(row.threshold.Int64),
	}
	if facts.Validate() != nil {
		return CurrentSnapshot{}, ErrCurrentCorrupt
	}
	return CurrentSnapshot{OutletExists: true, Configured: true, Facts: facts}, nil
}
