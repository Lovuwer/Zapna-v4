package authstepup

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

const (
	PickerOutletMembershipBindScope   = "auth.picker_outlet_membership.bind.v1"
	PickerOutletMembershipRevokeScope = "auth.picker_outlet_membership.revoke.v1"
	PickerOutletMembershipRequesterID = "a0260000-0016-4026-8026-000000000001"

	PickerOutletMembershipProblemInProgress       = "idempotency.in_progress"
	PickerOutletMembershipProblemKeyReuse         = "idempotency.key_reuse"
	PickerOutletMembershipProblemNotFound         = "object.not_found"
	PickerOutletMembershipProblemVersionConflict  = "object.version_conflict"
	PickerOutletMembershipProblemAuditUnavailable = "auth.audit_unavailable"
)

type PickerOutletMembershipBindRequest struct {
	RequesterActorID string
	TargetActorID    string
	TenantID         string
	StoreID          string
	OutletID         string
	IdempotencyKey   string
	RequestID        string
}

type PickerOutletMembershipRevokeRequest struct {
	RequesterActorID string
	TargetActorID    string
	TenantID         string
	StoreID          string
	OutletID         string
	IdempotencyKey   string
	RequestID        string
	ExpectedVersion  int64
}

type PickerOutletMembershipResult struct {
	TargetActorID string     `json:"target_actor_id"`
	TenantID      string     `json:"tenant_id"`
	StoreID       string     `json:"store_id"`
	OutletID      string     `json:"outlet_id"`
	Status        string     `json:"status"`
	Version       int64      `json:"version"`
	GrantedAt     time.Time  `json:"granted_at"`
	RevokedAt     *time.Time `json:"revoked_at,omitempty"`
}

type PickerOutletMembershipProblem struct {
	Code      string
	Retryable bool
	Current   *PickerOutletMembershipResult
}

func (problem *PickerOutletMembershipProblem) Error() string {
	if problem == nil {
		return "picker outlet membership failed"
	}
	return problem.Code
}

type PostgresPickerOutletMembershipStore struct {
	DB          db.Beginner
	Idempotency *idempotency.PostgresStore
	AuditWriter audit.TxWriter
	Now         func() time.Time
}

func NewPostgresPickerOutletMembershipStore(database db.Beginner) *PostgresPickerOutletMembershipStore {
	return &PostgresPickerOutletMembershipStore{
		DB:          database,
		Idempotency: idempotency.NewPostgresStore(database),
		AuditWriter: audit.NewPostgresWriter(database),
	}
}

func (store *PostgresPickerOutletMembershipStore) Bind(ctx context.Context, request PickerOutletMembershipBindRequest) (PickerOutletMembershipResult, error) {
	request = normalizePickerOutletMembershipBindRequest(request)
	if err := validatePickerOutletMembershipBindRequest(request); err != nil {
		return PickerOutletMembershipResult{}, err
	}
	return store.mutate(ctx, "bind", request.RequesterActorID, request.TargetActorID, request.TenantID, request.StoreID, request.OutletID, request.IdempotencyKey, request.RequestID, 0)
}

func (store *PostgresPickerOutletMembershipStore) Revoke(ctx context.Context, request PickerOutletMembershipRevokeRequest) (PickerOutletMembershipResult, error) {
	request = normalizePickerOutletMembershipRevokeRequest(request)
	if err := validatePickerOutletMembershipRevokeRequest(request); err != nil {
		return PickerOutletMembershipResult{}, err
	}
	return store.mutate(ctx, "revoke", request.RequesterActorID, request.TargetActorID, request.TenantID, request.StoreID, request.OutletID, request.IdempotencyKey, request.RequestID, request.ExpectedVersion)
}

func (store *PostgresPickerOutletMembershipStore) mutate(ctx context.Context, operation, requesterActorID, targetActorID, tenantID, storeID, outletID, key, requestID string, expectedVersion int64) (PickerOutletMembershipResult, error) {
	if store == nil || store.DB == nil || store.Idempotency == nil || store.AuditWriter == nil {
		return PickerOutletMembershipResult{}, errors.New("picker outlet membership store unavailable")
	}
	var result PickerOutletMembershipResult
	scope := PickerOutletMembershipBindScope
	if operation == "revoke" {
		scope = PickerOutletMembershipRevokeScope
	}
	now := store.now()
	err := db.WithPlatformGlobal(ctx, store.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "picker_outlet_membership_" + operation,
		RequestID: requestID,
		ActorID:   requesterActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		if err := lockPickerProvisionRequester(ctx, tx, requesterActorID); err != nil {
			return err
		}
		return db.WithTenantScopeTx(ctx, tx, tenantID, func(ctx context.Context, tx db.Tx) error {
			begin, err := store.Idempotency.BeginTx(ctx, tx, idempotency.Record{
				TenantID: tenantID, Scope: scope, Key: key,
				RequestHash: pickerOutletMembershipRequestHash(operation, targetActorID, tenantID, storeID, outletID, expectedVersion),
				ActorType:   "service", ActorID: requesterActorID, RequestID: requestID,
				ExpiresAt: now.Add(24 * time.Hour),
			})
			if err != nil {
				return err
			}
			switch begin.Outcome {
			case idempotency.BeginReplay:
				if err := json.Unmarshal(begin.Record.ResponseBody, &result); err != nil {
					return fmt.Errorf("decode picker membership replay: %w", err)
				}
				return nil
			case idempotency.BeginKeyReuse:
				return &PickerOutletMembershipProblem{Code: PickerOutletMembershipProblemKeyReuse}
			case idempotency.BeginInProgress:
				return &PickerOutletMembershipProblem{Code: PickerOutletMembershipProblemInProgress, Retryable: true}
			case idempotency.BeginStarted:
			default:
				return fmt.Errorf("unexpected idempotency outcome %q", begin.Outcome)
			}

			if err := lockPickerTargetActor(ctx, tx, targetActorID, tenantID); err != nil {
				return err
			}
			if err := lockActivePickerOutlet(ctx, tx, tenantID, storeID, outletID); err != nil {
				return err
			}
			memberships, err := lockPickerMemberships(ctx, tx, targetActorID, tenantID)
			if err != nil {
				return err
			}
			if operation == "bind" {
				result, err = bindPickerOutletMembership(ctx, tx, memberships, targetActorID, tenantID, storeID, outletID, now)
			} else {
				result, err = revokePickerOutletMembership(ctx, tx, memberships, targetActorID, tenantID, storeID, outletID, expectedVersion, now)
			}
			if err != nil {
				return err
			}
			if err := audit.RequiredWriteTx(ctx, store.AuditWriter, tx, pickerOutletMembershipAuditEntry(operation, result, requestID, key, now)); err != nil {
				return &PickerOutletMembershipProblem{Code: PickerOutletMembershipProblemAuditUnavailable}
			}
			body, err := json.Marshal(result)
			if err != nil {
				return err
			}
			return store.Idempotency.CompleteTx(ctx, tx, tenantID, scope, key, 200, body)
		})
	})
	return result, err
}

func (store *PostgresPickerOutletMembershipStore) ListActivePickerOutletMemberships(ctx context.Context, actorID, tenantID string) ([]PickerOutletMembershipResult, error) {
	actorID = normalizePickerOutletMembershipUUID(actorID)
	tenantID = normalizePickerOutletMembershipUUID(tenantID)
	if store == nil || store.DB == nil || !uuidStringPattern.MatchString(actorID) || !uuidStringPattern.MatchString(tenantID) {
		return nil, errors.New("picker outlet membership actor and tenant must be opaque UUIDs")
	}
	results := []PickerOutletMembershipResult{}
	err := db.WithTenant(ctx, store.DB, db.TenantContext{TenantID: tenantID, ActorID: actorID, RequestID: "picker-outlet-membership-list"}, func(ctx context.Context, tx db.Tx) error {
		rows, err := tx.Query(ctx, `SELECT tenant_id::text,store_id::text,outlet_id::text,actor_id::text,status,version,granted_at,revoked_at
			FROM auth_picker_outlet_membership
			WHERE tenant_id=$1 AND actor_id=$2 AND status='active'
			ORDER BY tenant_id,store_id,outlet_id,actor_id`, tenantID, actorID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			membership, err := scanPickerOutletMembership(rows)
			if err != nil {
				return err
			}
			results = append(results, membership)
		}
		return rows.Err()
	})
	return results, err
}

func lockPickerProvisionRequester(ctx context.Context, tx db.Tx, requesterActorID string) error {
	var actorType, status string
	err := tx.QueryRow(ctx, `SELECT actor_type,status FROM auth_actor_identity WHERE actor_id=$1 FOR UPDATE`, requesterActorID).Scan(&actorType, &status)
	if isPickerOutletMembershipNoRows(err) || actorType != "service" || status != "active" {
		return &PickerOutletMembershipProblem{Code: PickerOutletMembershipProblemNotFound}
	}
	if err != nil {
		return err
	}
	var capability string
	err = tx.QueryRow(ctx, `SELECT capability FROM auth_actor_capability
		WHERE actor_id=$1 AND tenant_id IS NULL AND case_id IS NULL
		AND capability=$2 AND source='system_seed' AND status='active'
		AND expires_at IS NULL AND revoked_at IS NULL FOR UPDATE`, requesterActorID, authz.CapabilityPickerOutletMembershipProvision).Scan(&capability)
	if isPickerOutletMembershipNoRows(err) {
		return &PickerOutletMembershipProblem{Code: PickerOutletMembershipProblemNotFound}
	}
	return err
}

func lockPickerTargetActor(ctx context.Context, tx db.Tx, actorID, tenantID string) error {
	var actorType, status string
	err := tx.QueryRow(ctx, `SELECT actor_type,status FROM auth_actor_identity WHERE actor_id=$1 FOR UPDATE`, actorID).Scan(&actorType, &status)
	if isPickerOutletMembershipNoRows(err) || actorType != "tenant_member" || status != "active" {
		return &PickerOutletMembershipProblem{Code: PickerOutletMembershipProblemNotFound}
	}
	if err != nil {
		return err
	}
	var capability string
	err = tx.QueryRow(ctx, `SELECT capability FROM auth_actor_capability
		WHERE actor_id=$1 AND tenant_id=$2 AND case_id IS NULL
		AND capability <> ALL($3::text[]) AND source='tenant_membership' AND status='active'
		AND (expires_at IS NULL OR expires_at>now())
		ORDER BY capability LIMIT 1 FOR UPDATE`, actorID, tenantID, authz.PickerCapabilities()).Scan(&capability)
	if isPickerOutletMembershipNoRows(err) {
		return &PickerOutletMembershipProblem{Code: PickerOutletMembershipProblemNotFound}
	}
	return err
}

func lockActivePickerOutlet(ctx context.Context, tx db.Tx, tenantID, storeID, outletID string) error {
	var status string
	err := tx.QueryRow(ctx, `SELECT status FROM outlet
		WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 FOR UPDATE`, tenantID, storeID, outletID).Scan(&status)
	if isPickerOutletMembershipNoRows(err) || status != "active" {
		return &PickerOutletMembershipProblem{Code: PickerOutletMembershipProblemNotFound}
	}
	return err
}

func lockPickerMemberships(ctx context.Context, tx db.Tx, actorID, tenantID string) ([]PickerOutletMembershipResult, error) {
	rows, err := tx.Query(ctx, `SELECT tenant_id::text,store_id::text,outlet_id::text,actor_id::text,status,version,granted_at,revoked_at
		FROM auth_picker_outlet_membership WHERE tenant_id=$1 AND actor_id=$2
		ORDER BY tenant_id,store_id,outlet_id,actor_id FOR UPDATE`, tenantID, actorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []PickerOutletMembershipResult
	for rows.Next() {
		result, err := scanPickerOutletMembership(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}
	return results, rows.Err()
}

type pickerMembershipScanner interface {
	Scan(...any) error
}

func scanPickerOutletMembership(scanner pickerMembershipScanner) (PickerOutletMembershipResult, error) {
	var result PickerOutletMembershipResult
	var revokedAt sql.NullTime
	err := scanner.Scan(&result.TenantID, &result.StoreID, &result.OutletID, &result.TargetActorID, &result.Status, &result.Version, &result.GrantedAt, &revokedAt)
	if revokedAt.Valid {
		value := revokedAt.Time.UTC()
		result.RevokedAt = &value
	}
	result.GrantedAt = result.GrantedAt.UTC()
	return result, err
}

func bindPickerOutletMembership(ctx context.Context, tx db.Tx, memberships []PickerOutletMembershipResult, actorID, tenantID, storeID, outletID string, now time.Time) (PickerOutletMembershipResult, error) {
	for _, membership := range memberships {
		if membership.StoreID == storeID && membership.OutletID == outletID {
			if membership.Status == "revoked" {
				result, err := updatePickerMembershipStatus(ctx, tx, actorID, tenantID, storeID, outletID, "active", now)
				if err != nil {
					return PickerOutletMembershipResult{}, err
				}
				if err := ensurePickerCapabilities(ctx, tx, actorID, tenantID, now); err != nil {
					return PickerOutletMembershipResult{}, err
				}
				return result, nil
			}
			if err := ensurePickerCapabilities(ctx, tx, actorID, tenantID, now); err != nil {
				return PickerOutletMembershipResult{}, err
			}
			return membership, nil
		}
	}
	row := tx.QueryRow(ctx, `INSERT INTO auth_picker_outlet_membership
		(tenant_id,store_id,outlet_id,actor_id,status,version,granted_at,revoked_at,updated_at)
		VALUES ($1,$2,$3,$4,'active',1,$5,NULL,$5)
		RETURNING tenant_id::text,store_id::text,outlet_id::text,actor_id::text,status,version,granted_at,revoked_at`, tenantID, storeID, outletID, actorID, now)
	result, err := scanPickerOutletMembership(row)
	if err != nil {
		return PickerOutletMembershipResult{}, err
	}
	if err := ensurePickerCapabilities(ctx, tx, actorID, tenantID, now); err != nil {
		return PickerOutletMembershipResult{}, err
	}
	return result, nil
}

func updatePickerMembershipStatus(ctx context.Context, tx db.Tx, actorID, tenantID, storeID, outletID, status string, now time.Time) (PickerOutletMembershipResult, error) {
	revokedAt := any(nil)
	if status == "revoked" {
		revokedAt = now
	}
	row := tx.QueryRow(ctx, `UPDATE auth_picker_outlet_membership
		SET status=$5,version=version+1,granted_at=CASE WHEN $5='active' THEN $6 ELSE granted_at END,
			revoked_at=$7,updated_at=$6
		WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND actor_id=$4
		RETURNING tenant_id::text,store_id::text,outlet_id::text,actor_id::text,status,version,granted_at,revoked_at`, tenantID, storeID, outletID, actorID, status, now, revokedAt)
	return scanPickerOutletMembership(row)
}

func revokePickerOutletMembership(ctx context.Context, tx db.Tx, memberships []PickerOutletMembershipResult, actorID, tenantID, storeID, outletID string, expectedVersion int64, now time.Time) (PickerOutletMembershipResult, error) {
	var selected *PickerOutletMembershipResult
	activeOthers := 0
	for index := range memberships {
		membership := &memberships[index]
		if membership.StoreID == storeID && membership.OutletID == outletID {
			selected = membership
		} else if membership.Status == "active" {
			activeOthers++
		}
	}
	if selected == nil {
		return PickerOutletMembershipResult{}, &PickerOutletMembershipProblem{Code: PickerOutletMembershipProblemNotFound}
	}
	if selected.Version != expectedVersion {
		current := *selected
		return PickerOutletMembershipResult{}, &PickerOutletMembershipProblem{Code: PickerOutletMembershipProblemVersionConflict, Retryable: true, Current: &current}
	}
	result := *selected
	var err error
	if selected.Status == "active" {
		result, err = updatePickerMembershipStatus(ctx, tx, actorID, tenantID, storeID, outletID, "revoked", now)
		if err != nil {
			return PickerOutletMembershipResult{}, err
		}
	}
	if activeOthers == 0 {
		if err := revokePickerCapabilities(ctx, tx, actorID, tenantID, now); err != nil {
			return PickerOutletMembershipResult{}, err
		}
	}
	return result, nil
}

func ensurePickerCapabilities(ctx context.Context, tx db.Tx, actorID, tenantID string, now time.Time) error {
	capabilities := authz.PickerCapabilities()
	slices.Sort(capabilities)
	for _, capability := range capabilities {
		if _, err := tx.Exec(ctx, `UPDATE auth_actor_capability SET status='expired'
			WHERE actor_id=$1 AND tenant_id=$2 AND capability=$3 AND case_id IS NULL
			AND source='tenant_membership' AND status='active' AND expires_at IS NOT NULL AND expires_at<=now()`, actorID, tenantID, capability); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO auth_actor_capability
			(actor_id,tenant_id,capability,source,status,case_id,granted_at,expires_at,revoked_at)
			SELECT $1,$2,$3,'tenant_membership','active',NULL,$4,NULL,NULL
			WHERE NOT EXISTS (SELECT 1 FROM auth_actor_capability
				WHERE actor_id=$1 AND tenant_id=$2 AND capability=$3 AND case_id IS NULL
				AND source='tenant_membership' AND status='active' AND (expires_at IS NULL OR expires_at>now()))`, actorID, tenantID, capability, now); err != nil {
			return err
		}
	}
	return nil
}

func revokePickerCapabilities(ctx context.Context, tx db.Tx, actorID, tenantID string, now time.Time) error {
	capabilities := authz.PickerCapabilities()
	slices.Sort(capabilities)
	for _, capability := range capabilities {
		if _, err := tx.Exec(ctx, `UPDATE auth_actor_capability
			SET status='revoked',revoked_at=$4
			WHERE actor_id=$1 AND tenant_id=$2 AND capability=$3 AND case_id IS NULL
			AND source='tenant_membership' AND status='active'`, actorID, tenantID, capability, now); err != nil {
			return err
		}
	}
	return nil
}

func validatePickerOutletMembershipBindRequest(request PickerOutletMembershipBindRequest) error {
	if request.RequesterActorID != PickerOutletMembershipRequesterID || request.TargetActorID == request.RequesterActorID {
		return errors.New("picker outlet membership requester is invalid")
	}
	return validatePickerOutletMembershipIdentifiers(request.TargetActorID, request.TenantID, request.StoreID, request.OutletID, request.RequestID, request.IdempotencyKey)
}

func validatePickerOutletMembershipRevokeRequest(request PickerOutletMembershipRevokeRequest) error {
	if request.ExpectedVersion < 1 {
		return errors.New("picker outlet membership expected version must be positive")
	}
	return validatePickerOutletMembershipBindRequest(PickerOutletMembershipBindRequest{
		RequesterActorID: request.RequesterActorID, TargetActorID: request.TargetActorID,
		TenantID: request.TenantID, StoreID: request.StoreID, OutletID: request.OutletID,
		IdempotencyKey: request.IdempotencyKey, RequestID: request.RequestID,
	})
}

func validatePickerOutletMembershipIdentifiers(values ...string) error {
	for index, value := range values {
		if index == len(values)-1 {
			if err := idempotency.ValidateKey(value); err != nil {
				return errors.New("picker outlet membership idempotency key is invalid")
			}
			continue
		}
		if !uuidStringPattern.MatchString(value) {
			return errors.New("picker outlet membership identifier must be an opaque UUID")
		}
	}
	return nil
}

func normalizePickerOutletMembershipBindRequest(request PickerOutletMembershipBindRequest) PickerOutletMembershipBindRequest {
	request.RequesterActorID = normalizePickerOutletMembershipUUID(request.RequesterActorID)
	request.TargetActorID = normalizePickerOutletMembershipUUID(request.TargetActorID)
	request.TenantID = normalizePickerOutletMembershipUUID(request.TenantID)
	request.StoreID = normalizePickerOutletMembershipUUID(request.StoreID)
	request.OutletID = normalizePickerOutletMembershipUUID(request.OutletID)
	request.RequestID = normalizePickerOutletMembershipUUID(request.RequestID)
	return request
}

func normalizePickerOutletMembershipRevokeRequest(request PickerOutletMembershipRevokeRequest) PickerOutletMembershipRevokeRequest {
	bind := normalizePickerOutletMembershipBindRequest(PickerOutletMembershipBindRequest{
		RequesterActorID: request.RequesterActorID, TargetActorID: request.TargetActorID,
		TenantID: request.TenantID, StoreID: request.StoreID, OutletID: request.OutletID,
		IdempotencyKey: request.IdempotencyKey, RequestID: request.RequestID,
	})
	request.RequesterActorID, request.TargetActorID = bind.RequesterActorID, bind.TargetActorID
	request.TenantID, request.StoreID, request.OutletID = bind.TenantID, bind.StoreID, bind.OutletID
	request.IdempotencyKey, request.RequestID = bind.IdempotencyKey, bind.RequestID
	return request
}

func normalizePickerOutletMembershipUUID(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func pickerOutletMembershipRequestHash(operation, actorID, tenantID, storeID, outletID string, expectedVersion int64) string {
	body, _ := json.Marshal(struct {
		Operation       string `json:"operation"`
		TargetActorID   string `json:"target_actor_id"`
		TenantID        string `json:"tenant_id"`
		StoreID         string `json:"store_id"`
		OutletID        string `json:"outlet_id"`
		ExpectedVersion int64  `json:"expected_version,omitempty"`
	}{operation, actorID, tenantID, storeID, outletID, expectedVersion})
	sum := sha256.Sum256(body)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func pickerOutletMembershipAuditEntry(operation string, result PickerOutletMembershipResult, requestID, idempotencyKey string, now time.Time) audit.Entry {
	action := "auth.picker_outlet_membership.bound"
	scope := PickerOutletMembershipBindScope
	if operation == "revoke" {
		action = "auth.picker_outlet_membership.revoked"
		scope = PickerOutletMembershipRevokeScope
	}
	reference := audit.SafeIdempotencyReference(idempotencyKey)
	return audit.Entry{
		TenantID: result.TenantID, RequestID: requestID, ActorType: "service",
		ActorID: PickerOutletMembershipRequesterID, Capability: authz.CapabilityPickerOutletMembershipProvision,
		Action: action, TargetType: "picker_outlet_membership", TargetID: result.TargetActorID,
		Decision: "allow", Reason: "fixed_picker_provisioner", IdempotencyScope: scope,
		IdempotencyKey: reference, RetentionClass: audit.RetentionClassSecurity,
		CreatedAt: now.UTC(), HighRiskAbortable: true,
		SafeDiff: map[string]any{
			"requester_actor_id": PickerOutletMembershipRequesterID,
			"target_actor_id":    result.TargetActorID, "tenant_id": result.TenantID,
			"store_id": result.StoreID, "outlet_id": result.OutletID,
			"status": result.Status, "version": result.Version,
			"correlation_id": requestID, "idempotency_record_ref": reference,
		},
	}
}

func isPickerOutletMembershipNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows)
}

func (store *PostgresPickerOutletMembershipStore) now() time.Time {
	if store != nil && store.Now != nil {
		return store.Now().UTC()
	}
	return time.Now().UTC()
}
