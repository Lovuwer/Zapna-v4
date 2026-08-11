package orderroot

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/db"
)

type PostgresFulfilmentRepository struct {
	newUUID func() (uuid.UUID, error)
}

func NewPostgresFulfilmentRepository() *PostgresFulfilmentRepository {
	return &PostgresFulfilmentRepository{}
}

func (repository *PostgresFulfilmentRepository) Apply(
	ctx context.Context,
	tx db.Tx,
	command FulfilmentPersistenceCommand,
) (FulfilmentResult, error) {
	if repository == nil || tx == nil {
		return FulfilmentResult{}, ErrFulfilmentUnavailable
	}
	newUUID := uuid.NewRandom
	if repository.newUUID != nil {
		newUUID = repository.newUUID
	}
	eventID, err := newUUID()
	if err != nil || eventID == uuid.Nil {
		return FulfilmentResult{}, ErrFulfilmentUnavailable
	}
	var orderLineID any
	if strings.TrimSpace(command.OrderLineID) != "" {
		orderLineID = command.OrderLineID
	}
	var codPaise any
	if command.Action == ActionCODCollected {
		codPaise = command.CODPaise
	}
	var failureReason any
	if strings.TrimSpace(command.FailureReason) != "" {
		failureReason = command.FailureReason
	}
	var result FulfilmentResult
	err = tx.QueryRow(ctx, `
		SELECT
		  resulting_order_id::text,
		  resulting_order_number,
		  resulting_order_status,
		  resulting_cod_due_paise,
		  resulting_cod_collected_paise,
		  resulting_task_state,
		  resulting_version
		FROM public.v2_003_apply_fulfilment_action(
		  $1::uuid,
		  $2::text,
		  $3::text,
		  $4::uuid,
		  $5::text,
		  $6::uuid,
		  $7::bigint,
		  $8::text,
		  $9::uuid,
		  $10::text,
		  $11::timestamptz
		)
	`,
		command.Authorization.TenantID, command.Authorization.ActorID,
		command.Authorization.ActorType, command.OrderID, command.Action,
		orderLineID, codPaise, failureReason, eventID.String(),
		command.RequestHash, command.OccurredAt,
	).Scan(
		&result.OrderID, &result.OrderNumber, &result.Status,
		&result.CODDuePaise, &result.CODCollectedPaise,
		&result.TaskState, &result.Version,
	)
	if err != nil {
		return FulfilmentResult{}, classifyFulfilmentPostgresError(err)
	}
	return result, nil
}

func classifyFulfilmentPostgresError(err error) error {
	var postgresError *pgconn.PgError
	if !errors.As(err, &postgresError) {
		return ErrFulfilmentUnavailable
	}
	switch postgresError.Message {
	case "order.lifecycle_unauthorized":
		return ErrFulfilmentUnauthorized
	case "order.lifecycle_not_found":
		return ErrFulfilmentNotFound
	case "order.lifecycle_line_missing":
		return ErrLifecycleLineMissing
	case "order.lifecycle_cod_mismatch":
		return ErrLifecycleCODMismatch
	case "order.lifecycle_cod_required":
		return ErrLifecycleCODRequired
	case "order.lifecycle_invalid_transition", "order.lifecycle_stock_inconsistent":
		return ErrLifecycleTransition
	default:
		return fmt.Errorf(
			"%w: sqlstate=%s table=%s constraint=%s",
			ErrFulfilmentUnavailable, postgresError.Code,
			postgresError.TableName, postgresError.ConstraintName,
		)
	}
}
