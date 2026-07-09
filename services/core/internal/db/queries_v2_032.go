package db

import (
	"context"
	"database/sql"
	"time"
)

type SourceTruthGuardrailEvent struct {
	EventID       string
	TenantID      string
	StoreID       string
	OutletID      string
	SourceSpec    string
	GuardrailCode string
	Result        string
	SafeRef       string
	AuditEventID  sql.NullString
	CreatedAt     time.Time
}

type InsertSourceTruthGuardrailEventParams struct {
	EventID       string
	TenantID      string
	StoreID       string
	OutletID      string
	SourceSpec    string
	GuardrailCode string
	Result        string
	SafeRef       string
	AuditEventID  sql.NullString
	CreatedAt     time.Time
}

type ListSourceTruthGuardrailEventsParams struct {
	StoreID       string
	OutletID      string
	SafeRef       string
	CreatedSince  time.Time
	CreatedBefore time.Time
	LimitCount    int32
}

type LatestSourceTruthGuardrailAuthorityEventParams struct {
	StoreID       string
	OutletID      string
	CreatedBefore time.Time
}

type HasActiveSourceTruthGuardrailSupportCaseScopeParams struct {
	SupportCaseID string
	StoreID       string
	OutletID      string
	NowAt         time.Time
}

func (q *Queries) InsertSourceTruthGuardrailEvent(ctx context.Context, arg InsertSourceTruthGuardrailEventParams) (SourceTruthGuardrailEvent, error) {
	return scanSourceTruthGuardrailEvent(queryRower(q.db).QueryRow(ctx, `
		INSERT INTO source_truth_guardrail_event (
			event_id, tenant_id, store_id, outlet_id, source_spec, guardrail_code,
			result, safe_ref, audit_event_id, created_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9::uuid, $10
		)
		RETURNING event_id::text, tenant_id::text, store_id::text, outlet_id::text,
			source_spec, guardrail_code, result, safe_ref, audit_event_id::text, created_at
	`, arg.EventID, arg.TenantID, arg.StoreID, arg.OutletID, arg.SourceSpec, arg.GuardrailCode,
		arg.Result, arg.SafeRef, nullStringArg(arg.AuditEventID), arg.CreatedAt))
}

func (q *Queries) ListSourceTruthGuardrailEvents(ctx context.Context, arg ListSourceTruthGuardrailEventsParams) ([]SourceTruthGuardrailEvent, error) {
	rows, err := queryer(q.db).Query(ctx, `
		SELECT event_id::text, tenant_id::text, store_id::text, outlet_id::text,
		       source_spec, guardrail_code, result, safe_ref, audit_event_id::text, created_at
		FROM source_truth_guardrail_event
		WHERE store_id = $1
		  AND outlet_id = $2
		  AND ($3::text = '' OR safe_ref = $3)
		  AND created_at >= $4
		  AND created_at < $5
		ORDER BY created_at DESC
		LIMIT $6
	`, arg.StoreID, arg.OutletID, arg.SafeRef, arg.CreatedSince, arg.CreatedBefore, arg.LimitCount)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []SourceTruthGuardrailEvent{}
	for rows.Next() {
		var row SourceTruthGuardrailEvent
		if err := rows.Scan(
			&row.EventID,
			&row.TenantID,
			&row.StoreID,
			&row.OutletID,
			&row.SourceSpec,
			&row.GuardrailCode,
			&row.Result,
			&row.SafeRef,
			&row.AuditEventID,
			&row.CreatedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func (q *Queries) LatestSourceTruthGuardrailAuthorityEvent(ctx context.Context, arg LatestSourceTruthGuardrailAuthorityEventParams) (SourceTruthGuardrailEvent, error) {
	return scanSourceTruthGuardrailEvent(queryRower(q.db).QueryRow(ctx, `
		SELECT event_id::text, tenant_id::text, store_id::text, outlet_id::text,
		       source_spec, guardrail_code, result, safe_ref, audit_event_id::text, created_at
		FROM source_truth_guardrail_event
		WHERE store_id = $1
		  AND outlet_id = $2
		  AND created_at < $3
		  AND (
		    source_spec IN ('V2-029', 'V2-033', 'V2-035')
		    OR (source_spec = 'V2-025' AND guardrail_code = 'guardrail.approval_required_before_apply')
		    OR (
		      source_spec = 'V2-024'
		      AND guardrail_code = 'guardrail.published_catalog_required_for_checkout'
		      AND result = 'passed'
		    )
		  )
		ORDER BY created_at DESC
		LIMIT 1
	`, arg.StoreID, arg.OutletID, arg.CreatedBefore))
}

func (q *Queries) HasActiveSourceTruthGuardrailSupportCaseScope(ctx context.Context, arg HasActiveSourceTruthGuardrailSupportCaseScopeParams) (bool, error) {
	var active bool
	err := queryRower(q.db).QueryRow(ctx, `
		SELECT EXISTS (
		  SELECT 1
		  FROM source_truth_guardrail_support_case_scope
		  WHERE support_case_id = $1::uuid
		    AND store_id = $2::uuid
		    AND outlet_id = $3::uuid
		    AND status = 'active'
		    AND expires_at > $4
		    AND source_truth_guardrail_support_case_authorizes_target(
		      $1::uuid,
		      $2::uuid,
		      $3::uuid,
		      $4
		    )
		)::bool
	`, arg.SupportCaseID, arg.StoreID, arg.OutletID, arg.NowAt).Scan(&active)
	return active, err
}

func scanSourceTruthGuardrailEvent(row Row) (SourceTruthGuardrailEvent, error) {
	var event SourceTruthGuardrailEvent
	err := row.Scan(
		&event.EventID,
		&event.TenantID,
		&event.StoreID,
		&event.OutletID,
		&event.SourceSpec,
		&event.GuardrailCode,
		&event.Result,
		&event.SafeRef,
		&event.AuditEventID,
		&event.CreatedAt,
	)
	return event, err
}
