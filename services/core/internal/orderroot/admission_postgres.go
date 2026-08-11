package orderroot

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/db"
)

type PostgresAdmissionRepository struct {
	newUUID func() (uuid.UUID, error)
}

func NewPostgresAdmissionRepository() *PostgresAdmissionRepository {
	return &PostgresAdmissionRepository{}
}

func (repository *PostgresAdmissionRepository) AdmitStarted(
	ctx context.Context,
	tx db.Tx,
	command AdmissionPersistenceCommand,
) (AdmissionResult, error) {
	if repository == nil || tx == nil {
		return AdmissionResult{}, ErrAdmissionUnavailable
	}
	newUUID := uuid.NewRandom
	if repository.newUUID != nil {
		newUUID = repository.newUUID
	}
	orderID, err := newUUID()
	if err != nil || orderID == uuid.Nil {
		return AdmissionResult{}, ErrAdmissionUnavailable
	}
	bookingID, err := newUUID()
	if err != nil || bookingID == uuid.Nil {
		return AdmissionResult{}, ErrAdmissionUnavailable
	}
	eventID, err := newUUID()
	if err != nil || eventID == uuid.Nil {
		return AdmissionResult{}, ErrAdmissionUnavailable
	}
	var result AdmissionResult
	err = tx.QueryRow(ctx, `
		SELECT
		  admitted_order_id::text,
		  admitted_order_number,
		  admitted_status,
		  admitted_subtotal_paise,
		  admitted_delivery_fee_paise,
		  admitted_total_paise,
		  admitted_cod_due_paise
		FROM public.v2_068_admit_cod_order(
		  $1::uuid,
		  $2::text,
		  gen_random_uuid(),
		  $4::uuid,
		  $5::uuid,
		  $6::uuid,
		  $7::text,
		  $8::timestamptz
		)
	`,
		command.Authorization.TenantID,
		command.Authorization.ActorID,
		command.QuoteID,
		orderID.String(),
		bookingID.String(),
		eventID.String(),
		command.RequestHash,
		command.AdmittedAt,
	).Scan(
		&result.OrderID,
		&result.OrderNumber,
		&result.Status,
		&result.SubtotalPaise,
		&result.DeliveryFeePaise,
		&result.TotalPaise,
		&result.CODDuePaise,
	)
	if err != nil {
		return AdmissionResult{}, classifyAdmissionPostgresError(err)
	}
	commandTag, err := tx.Exec(ctx, `
		INSERT INTO public.picking_task (
		  tenant_id,
		  store_id,
		  outlet_id,
		  task_id,
		  order_id,
		  state,
		  version,
		  available_at,
		  updated_at
		)
		SELECT
		  orders.tenant_id,
		  orders.store_id,
		  orders.outlet_id,
		  gen_random_uuid(),
		  orders.order_id,
		  'available',
		  1,
		  $3::timestamptz,
		  $3::timestamptz
		FROM public.commerce_order AS orders
		WHERE orders.tenant_id = $1::uuid
		  AND orders.order_id = $2::uuid
		  AND orders.status = 'confirmed'
		ON CONFLICT (tenant_id, store_id, outlet_id, order_id) DO NOTHING
	`,
		command.Authorization.TenantID,
		result.OrderID,
		command.AdmittedAt,
	)
	if err != nil || commandTag.RowsAffected() != 1 {
		return AdmissionResult{}, ErrAdmissionUnavailable
	}
	return result, nil
}

func classifyAdmissionPostgresError(err error) error {
	var postgresError *pgconn.PgError
	if !errors.As(err, &postgresError) {
		return ErrAdmissionUnavailable
	}
	switch postgresError.Message {
	case "order.admission_unauthorized":
		return ErrAdmissionUnauthorized
	case "order.quote_stale":
		return ErrAdmissionQuoteStale
	case "order.cart_changed":
		return ErrAdmissionCartChanged
	case "order.catalog_changed":
		return ErrAdmissionCatalogChanged
	case "order.insufficient_stock":
		return ErrAdmissionInsufficientStock
	case "order.window_unavailable":
		return ErrAdmissionWindowUnavailable
	default:
		return fmt.Errorf(
			"%w: sqlstate=%s table=%s constraint=%s",
			ErrAdmissionUnavailable,
			postgresError.Code,
			postgresError.TableName,
			postgresError.ConstraintName,
		)
	}
}
