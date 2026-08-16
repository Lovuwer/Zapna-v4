package orderroot

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/db"
)

type PostgresOrderReadRepository struct{}

func NewPostgresOrderReadRepository() *PostgresOrderReadRepository {
	return &PostgresOrderReadRepository{}
}

func (*PostgresOrderReadRepository) List(
	ctx context.Context,
	tx db.Tx,
	authorization OrderReadAuthorization,
) ([]OrderProjection, error) {
	if tx == nil {
		return nil, ErrOrderReadUnavailable
	}
	rows, err := tx.Query(ctx, `
		SELECT
		  orders.order_id::text,
		  orders.order_number,
		  store.name,
		  orders.status,
		  orders.payment_method,
		  orders.subtotal_paise,
		  orders.delivery_fee_paise,
		  orders.total_paise,
		  orders.cod_due_paise,
		  CASE
		    WHEN $3::text = 'customer' THEN orders.address_snapshot
		    WHEN $3::text = 'rider'
		      AND delivery.rider_actor_id = $2::text
		      AND delivery.state IN ('picked_up', 'out_for_delivery', 'delivered', 'failed')
		      THEN orders.address_snapshot
		    ELSE NULL
		  END,
		  orders.window_snapshot,
		  COALESCE(
		    jsonb_agg(
		      jsonb_build_object(
		        'order_line_id', line.order_line_id,
		        'listing_id', line.listing_id,
		        'product_id', line.product_id,
		        'approved_name', line.approved_name,
		        'pack_snapshot', line.pack_snapshot,
		        'quantity', line.quantity,
		        'unit_price_paise', line.unit_price_paise,
		        'line_total_paise', line.line_total_paise,
		        'state', line.state
		      )
		      ORDER BY line.order_line_id
		    ),
		    '[]'::jsonb
		  ),
		  COALESCE(picking.task_id::text, ''),
		  COALESCE(picking.state, ''),
		  COALESCE(delivery.task_id::text, ''),
		  COALESCE(delivery.state, ''),
		  COALESCE(delivery.cod_collected_paise, 0),
		  orders.version,
		  orders.admitted_at,
		  orders.updated_at
		FROM public.commerce_order AS orders
		JOIN public.store AS store
		  ON store.tenant_id = orders.tenant_id
		  AND store.store_id = orders.store_id
		JOIN public.commerce_order_line AS line
		  ON line.tenant_id = orders.tenant_id
		  AND line.store_id = orders.store_id
		  AND line.outlet_id = orders.outlet_id
		  AND line.order_id = orders.order_id
		LEFT JOIN public.picking_task AS picking
		  ON picking.tenant_id = orders.tenant_id
		  AND picking.store_id = orders.store_id
		  AND picking.outlet_id = orders.outlet_id
		  AND picking.order_id = orders.order_id
		LEFT JOIN public.delivery_task AS delivery
		  ON delivery.tenant_id = orders.tenant_id
		  AND delivery.store_id = orders.store_id
		  AND delivery.outlet_id = orders.outlet_id
		  AND delivery.order_id = orders.order_id
		WHERE orders.tenant_id = $1::uuid
		  AND (
		    ($3::text = 'customer' AND orders.customer_actor_id = $2::text)
		    OR $3::text = 'operator'
		    OR (
		      $3::text = 'picker'
		      AND picking.task_id IS NOT NULL
		      AND (
		        picking.state = 'available'
		        OR picking.picker_actor_id = $2::text
		      )
		    )
		    OR (
		      $3::text = 'rider'
		      AND delivery.task_id IS NOT NULL
		      AND (
		        delivery.state = 'available'
		        OR delivery.rider_actor_id = $2::text
		      )
		    )
		  )
		GROUP BY
		  orders.tenant_id,
		  orders.store_id,
		  orders.outlet_id,
		  orders.order_id,
		  store.name,
		  picking.task_id,
		  picking.state,
		  delivery.task_id,
		  delivery.state,
		  delivery.rider_actor_id,
		  delivery.cod_collected_paise
		ORDER BY orders.updated_at DESC, orders.order_id DESC
		LIMIT 100
	`, authorization.TenantID, authorization.ActorID, authorization.ActorType)
	if err != nil {
		return nil, ErrOrderReadUnavailable
	}
	defer rows.Close()

	results := make([]OrderProjection, 0)
	for rows.Next() {
		var result OrderProjection
		var addressJSON []byte
		var windowJSON []byte
		var linesJSON []byte
		var admittedAt time.Time
		var updatedAt time.Time
		if err := rows.Scan(
			&result.OrderID, &result.OrderNumber, &result.StoreName, &result.Status,
			&result.PaymentMethod, &result.SubtotalPaise,
			&result.DeliveryFeePaise, &result.TotalPaise,
			&result.CODDuePaise, &addressJSON, &windowJSON, &linesJSON,
			&result.PickerTaskID, &result.PickerTaskState,
			&result.DeliveryTaskID, &result.DeliveryTaskState,
			&result.CODCollectedPaise, &result.Version, &admittedAt, &updatedAt,
		); err != nil {
			return nil, ErrOrderReadUnavailable
		}
		if len(addressJSON) > 0 && string(addressJSON) != "null" {
			result.AddressSnapshot = append(json.RawMessage(nil), addressJSON...)
		}
		result.WindowSnapshot = append(json.RawMessage(nil), windowJSON...)
		if json.Unmarshal(linesJSON, &result.Lines) != nil {
			return nil, ErrOrderReadUnavailable
		}
		for index := range result.Lines {
			result.Lines[index].DisplayUnitPrice = DisplayOrderINR(result.Lines[index].UnitPricePaise)
			result.Lines[index].DisplayLineTotal = DisplayOrderINR(result.Lines[index].LineTotalPaise)
		}
		result.DisplaySubtotal = DisplayOrderINR(result.SubtotalPaise)
		result.DisplayDeliveryFee = DisplayOrderINR(result.DeliveryFeePaise)
		result.DisplayTotal = DisplayOrderINR(result.TotalPaise)
		result.DisplayCODDue = DisplayOrderINR(result.CODDuePaise)
		result.DisplayCODCollected = DisplayOrderINR(result.CODCollectedPaise)
		result.AdmittedAt = admittedAt.UTC().Format(time.RFC3339Nano)
		result.UpdatedAt = updatedAt.UTC().Format(time.RFC3339Nano)
		results = append(results, result)
	}
	if err := rows.Err(); err != nil && err != pgx.ErrNoRows {
		return nil, ErrOrderReadUnavailable
	}
	return results, nil
}
