package authstepup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/db"
)

const (
	V2029UploadSupportBindAction         = StepUpActionV2029UploadSupportCaseBind
	V2029UploadSupportBindCapability     = authz.CapabilityUploadMetadataRead
	V2029UploadSupportBindAuditAction    = "upload.support_case_bind_authorized"
	V2029UploadSupportResolveAction      = "v2_029_upload_support_case_resolve"
	V2029UploadSupportResolveAuditAction = "upload.support_case_metadata_resolved"
	V2029UploadSupportRevokeAuditAction  = "upload.support_case_binding_revoked"
	V2029UploadSupportPlatformTenantID   = db.PlatformTenantID
	v2029UploadSupportTargetType         = "upload_metadata"
)

var errV2029UploadSupportAuthorityDenied = errors.New("v2-029 upload support authority denied")

type V2029UploadSupportAuditWriter interface {
	audit.SecurityEventTxWriter
	audit.TxWriter
}

type PostgresV2029UploadSupportCaseStore struct {
	DB          db.Beginner
	Peppers     PepperProvider
	AuditWriter V2029UploadSupportAuditWriter
	Now         func() time.Time
}

func NewPostgresV2029UploadSupportCaseStore(database db.Beginner, peppers PepperProvider, writer V2029UploadSupportAuditWriter) *PostgresV2029UploadSupportCaseStore {
	return &PostgresV2029UploadSupportCaseStore{DB: database, Peppers: peppers, AuditWriter: writer}
}

type V2029UploadSupportBindRequest struct {
	ActorID            string
	CaseID             string
	UploadID           string
	TwoPersonRequestID string
	RequestContextID   string
}

type V2029UploadSupportCaseBinding struct {
	CaseID                string
	TenantID              string
	StoreID               string
	OutletID              string
	UploadID              string
	Status                string
	ExpiresAt             time.Time
	BinderActorID         string
	BindingVersion        int64
	ConsumedBindRequestID string
	ConsumedTargetHash    string
	CreatedAt             time.Time
	UpdatedAt             time.Time
	RevokedAt             time.Time
	Retried               bool
}

type V2029UploadSupportResolveRequest struct {
	ActorID          string
	CaseID           string
	UploadID         string
	RequestContextID string
}

type V2029UploadSupportRevokeRequest struct {
	ActorID                string
	CaseID                 string
	UploadID               string
	ExpectedBindingVersion int64
	RequestContextID       string
}

func (s *PostgresV2029UploadSupportCaseStore) Bind(ctx context.Context, request V2029UploadSupportBindRequest) (V2029UploadSupportCaseBinding, AuthorizationDecision, error) {
	return s.bind(ctx, request, true)
}

// ValidateBind performs the same authoritative registry, approval, lineage,
// capability, and target-hash checks as Bind without consuming the approval or
// writing binding/audit rows. It is the only dry-run authority used by the CLI.
func (s *PostgresV2029UploadSupportCaseStore) ValidateBind(ctx context.Context, request V2029UploadSupportBindRequest) (AuthorizationDecision, error) {
	_, decision, err := s.bind(ctx, request, false)
	return decision, err
}

func (s *PostgresV2029UploadSupportCaseStore) bind(ctx context.Context, request V2029UploadSupportBindRequest, execute bool) (V2029UploadSupportCaseBinding, AuthorizationDecision, error) {
	request = normalizeV2029UploadSupportBindRequest(request)
	if err := validateV2029UploadSupportBindRequest(request); err != nil {
		return V2029UploadSupportCaseBinding{}, v2029UploadSupportDenied("request_invalid"), err
	}
	if !s.available() {
		return V2029UploadSupportCaseBinding{}, v2029UploadSupportDenied("store_unavailable"), ErrTwoPersonApprovalUnavailable
	}

	now := s.now()
	var binding V2029UploadSupportCaseBinding
	decision := v2029UploadSupportDenied("approval_missing")
	err := db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    V2029UploadSupportBindAction,
		RequestID: request.RequestContextID,
		ActorID:   request.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		queries := db.NewV2029Queries(tx)
		if err := setV2029UploadSupportContext(ctx, queries, request.CaseID, request.UploadID, request.TwoPersonRequestID); err != nil {
			return err
		}

		action, registryDecision, err := loadTwoPersonRegistryAction(ctx, tx, V2029UploadSupportBindAction)
		if err != nil {
			return err
		}
		if !registryDecision.Allowed {
			decision = registryDecision
			return nil
		}

		approval, err := loadTwoPersonApprovalForUpdate(ctx, tx, request.TwoPersonRequestID)
		if isV2029UploadSupportNoRows(err) {
			decision = v2029UploadSupportDenied("approval_missing")
			return nil
		}
		if err != nil {
			return err
		}
		if approval.ActionKey != V2029UploadSupportBindAction || approval.RequesterActorID != request.ActorID || approval.CaseID != request.CaseID || approval.TenantID == "" {
			decision = targetMismatchDecision("two_person_context_mismatch")
			return nil
		}
		if approval.Status != TwoPersonApprovalStatusApproved && approval.Status != TwoPersonApprovalStatusExecuted {
			decision = twoPersonRequiredDecision("approval_" + approval.Status)
			return nil
		}
		if approval.Status == TwoPersonApprovalStatusApproved && (approval.ApprovedAt.IsZero() || !approval.ExpiresAt.After(now)) {
			decision = twoPersonRequiredDecision("approval_expired")
			return nil
		}

		lineage, err := resolveV2029UploadSupportLineage(ctx, tx, queries, approval.TenantID, request.UploadID)
		if isV2029UploadSupportNoRows(err) {
			decision = v2029UploadSupportDenied("upload_missing")
			return nil
		}
		if err != nil {
			return err
		}
		targetHashDecision, err := verifyStoredTargetHash(ctx, s.Peppers, v2029UploadSupportTarget(request.ActorID, lineage.UploadID, lineage.TenantID), approval.TargetHash)
		if err != nil || !targetHashDecision.Allowed {
			decision = targetHashDecision
			return nil
		}

		if approval.Status == TwoPersonApprovalStatusExecuted {
			existing, err := queries.GetV2029ExactUploadSupportCaseBinding(ctx, db.GetV2029ExactUploadSupportCaseBindingParams{
				ActorID: request.ActorID, CaseID: request.CaseID, UploadID: request.UploadID,
				TwoPersonRequestID: request.TwoPersonRequestID,
			})
			if isV2029UploadSupportNoRows(err) {
				decision = v2029UploadSupportDenied("approval_already_executed")
				return nil
			}
			if err != nil {
				return err
			}
			binding = v2029UploadSupportBindingFromDB(existing)
			if !bindingMatchesV2029UploadSupportAuthority(binding, request, lineage, approval.TargetHash) {
				decision = targetMismatchDecision("existing_binding_mismatch")
				return nil
			}
			binding.Retried = true
			decision = allowAuthorization(string(EventAuthTwoPersonApproved), map[string]any{"v2_029_upload_support_bind": "exact_retry"})
			return nil
		}
		if !execute {
			decision = allowAuthorization(string(EventAuthTwoPersonApproved), map[string]any{"v2_029_upload_support_bind": "dry_run_validated"})
			return nil
		}
		twoPerson := NewPostgresTwoPersonApprovalStore(s.DB, v2029UploadSupportSecurityEventWriter{
			delegate: s.AuditWriter,
			tenantID: lineage.TenantID,
		})
		twoPerson.Now = s.Now
		consumeDecision, err := twoPerson.ConsumeApprovedTwoPersonApprovalTx(ctx, tx, TwoPersonApprovalConsumeRequest{
			RequestID:             approval.RequestID,
			ActionKey:             V2029UploadSupportBindAction,
			TargetHash:            approval.TargetHash,
			RequesterActorID:      request.ActorID,
			TenantID:              lineage.TenantID,
			CaseID:                request.CaseID,
			RequestContextID:      request.RequestContextID,
			RequestContextActorID: request.ActorID,
			ExecutedAt:            now,
		}, func(ctx context.Context, tx db.Tx) error {
			row, err := queries.BindV2029UploadSupportCase(ctx, db.BindV2029UploadSupportCaseParams{
				ActorID: request.ActorID, CaseID: request.CaseID, UploadID: lineage.UploadID,
				TenantID: lineage.TenantID, StoreID: lineage.StoreID, OutletID: lineage.OutletID,
				RequiredCapability: V2029UploadSupportBindCapability,
				TwoPersonRequestID: approval.RequestID, ConsumedTargetHash: approval.TargetHash,
				ExpiresAt: now.Add(time.Duration(action.TTLSeconds) * time.Second), NowAt: now,
			})
			if isV2029UploadSupportNoRows(err) {
				return errV2029UploadSupportAuthorityDenied
			}
			if err != nil {
				return err
			}
			binding = v2029UploadSupportBindingFromDB(row)
			return db.WithTenantScopeTx(ctx, tx, lineage.TenantID, func(ctx context.Context, tx db.Tx) error {
				return audit.RequiredWriteTx(ctx, s.AuditWriter, tx, v2029UploadSupportBindAuditEntry(binding, request.RequestContextID, now))
			})
		})
		decision = consumeDecision
		return err
	})
	if errors.Is(err, errV2029UploadSupportAuthorityDenied) {
		return V2029UploadSupportCaseBinding{}, v2029UploadSupportDenied("case_or_capability_denied"), nil
	}
	if err != nil {
		if errors.Is(err, audit.ErrAuditWriteFailed) {
			return V2029UploadSupportCaseBinding{}, denyAuthorization(CodeAuditUnavailable, DenialReasonReferenceUnavailable, string(EventAuthStepUpDenied), map[string]any{"v2_029_upload_support_bind": "audit_unavailable"}), err
		}
		return V2029UploadSupportCaseBinding{}, v2029UploadSupportDenied("transaction_failed"), err
	}
	return binding, decision, nil
}

func (s *PostgresV2029UploadSupportCaseStore) Resolve(ctx context.Context, request V2029UploadSupportResolveRequest) (db.V2029UploadSafeMetadata, AuthorizationDecision, error) {
	request = normalizeV2029UploadSupportResolveRequest(request)
	if err := validateV2029UploadSupportResolveRequest(request); err != nil {
		// Case and upload identifiers are untrusted lookup keys. Preserve the
		// hidden-object response shape for missing, empty, or malformed values.
		return db.V2029UploadSafeMetadata{}, v2029UploadSupportDenied("binding_missing"), nil
	}
	if !s.available() {
		return db.V2029UploadSafeMetadata{}, v2029UploadSupportDenied("store_unavailable"), ErrTwoPersonApprovalUnavailable
	}

	now := s.now()
	var metadata db.V2029UploadSafeMetadata
	decision := v2029UploadSupportDenied("binding_missing")
	err := db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID: db.PlatformTenantID, Action: V2029UploadSupportResolveAction,
		RequestID: request.RequestContextID, ActorID: request.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		queries := db.NewV2029Queries(tx)
		if err := setV2029UploadSupportContext(ctx, queries, request.CaseID, request.UploadID, ""); err != nil {
			return err
		}
		resolution, err := queries.ResolveV2029UploadSupportCase(ctx, db.ResolveV2029UploadSupportCaseParams{
			ActorID: request.ActorID, CaseID: request.CaseID, UploadID: request.UploadID,
		})
		if isV2029UploadSupportNoRows(err) {
			return nil
		}
		if err != nil {
			return err
		}
		return db.WithTenantScopeTx(ctx, tx, resolution.TenantID, func(ctx context.Context, tx db.Tx) error {
			metadata, err = queries.GetV2029UploadSafeMetadata(ctx, db.GetV2029UploadSafeMetadataParams{
				TenantID: resolution.TenantID, StoreID: resolution.StoreID,
				OutletID: resolution.OutletID, UploadID: resolution.UploadID,
			})
			if isV2029UploadSupportNoRows(err) {
				return errV2029UploadSupportAuthorityDenied
			}
			if err != nil {
				return err
			}
			entry := v2029UploadSupportAuditEntry(V2029UploadSupportResolveAuditAction, V2029UploadSupportCaseBinding{
				CaseID: request.CaseID, TenantID: resolution.TenantID, StoreID: resolution.StoreID,
				OutletID: resolution.OutletID, UploadID: resolution.UploadID, Status: "active", BinderActorID: request.ActorID,
			}, request.RequestContextID, now)
			if err := audit.RequiredWriteTx(ctx, s.AuditWriter, tx, entry); err != nil {
				return err
			}
			decision = allowAuthorization(string(EventAuthStepUpConsumed), map[string]any{"v2_029_upload_support_resolve": "exact"})
			return nil
		})
	})
	if errors.Is(err, errV2029UploadSupportAuthorityDenied) {
		return db.V2029UploadSafeMetadata{}, v2029UploadSupportDenied("binding_missing"), nil
	}
	if err != nil {
		return db.V2029UploadSafeMetadata{}, v2029UploadSupportDenied("transaction_failed"), err
	}
	return metadata, decision, nil
}

func (s *PostgresV2029UploadSupportCaseStore) Revoke(ctx context.Context, request V2029UploadSupportRevokeRequest) (V2029UploadSupportCaseBinding, AuthorizationDecision, error) {
	request = normalizeV2029UploadSupportRevokeRequest(request)
	if err := validateV2029UploadSupportRevokeRequest(request); err != nil {
		return V2029UploadSupportCaseBinding{}, v2029UploadSupportDenied("request_invalid"), err
	}
	if !s.available() {
		return V2029UploadSupportCaseBinding{}, v2029UploadSupportDenied("store_unavailable"), ErrTwoPersonApprovalUnavailable
	}

	now := s.now()
	var binding V2029UploadSupportCaseBinding
	decision := v2029UploadSupportDenied("binding_missing")
	err := db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID: db.PlatformTenantID, Action: V2029UploadSupportBindAction,
		RequestID: request.RequestContextID, ActorID: request.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		queries := db.NewV2029Queries(tx)
		if err := setV2029UploadSupportContext(ctx, queries, request.CaseID, request.UploadID, ""); err != nil {
			return err
		}
		row, err := queries.RevokeV2029UploadSupportCase(ctx, db.RevokeV2029UploadSupportCaseParams{
			ActorID: request.ActorID, CaseID: request.CaseID, UploadID: request.UploadID,
			ExpectedBindingVersion: request.ExpectedBindingVersion, NowAt: now,
		})
		if isV2029UploadSupportNoRows(err) {
			return nil
		}
		if err != nil {
			return err
		}
		binding = v2029UploadSupportBindingFromDB(row)
		return db.WithTenantScopeTx(ctx, tx, binding.TenantID, func(ctx context.Context, tx db.Tx) error {
			entry := v2029UploadSupportAuditEntry(V2029UploadSupportRevokeAuditAction, binding, request.RequestContextID, now)
			if err := audit.RequiredWriteTx(ctx, s.AuditWriter, tx, entry); err != nil {
				return err
			}
			decision = allowAuthorization(string(EventAuthStepUpConsumed), map[string]any{"v2_029_upload_support_revoke": "exact"})
			return nil
		})
	})
	if err != nil {
		return V2029UploadSupportCaseBinding{}, v2029UploadSupportDenied("transaction_failed"), err
	}
	return binding, decision, nil
}

func validateV2029UploadSupportBindRequest(request V2029UploadSupportBindRequest) error {
	return validateV2029UploadSupportIdentifiers(map[string]string{
		"actor_id":              request.ActorID,
		"case_id":               request.CaseID,
		"upload_id":             request.UploadID,
		"two_person_request_id": request.TwoPersonRequestID,
		"request_context_id":    request.RequestContextID,
	})
}

func validateV2029UploadSupportResolveRequest(request V2029UploadSupportResolveRequest) error {
	return validateV2029UploadSupportIdentifiers(map[string]string{
		"actor_id":           request.ActorID,
		"case_id":            request.CaseID,
		"upload_id":          request.UploadID,
		"request_context_id": request.RequestContextID,
	})
}

func validateV2029UploadSupportRevokeRequest(request V2029UploadSupportRevokeRequest) error {
	if request.ExpectedBindingVersion < 1 {
		return errors.New("v2-029 upload support expected binding version must be positive")
	}
	return validateV2029UploadSupportIdentifiers(map[string]string{
		"actor_id":           request.ActorID,
		"case_id":            request.CaseID,
		"upload_id":          request.UploadID,
		"request_context_id": request.RequestContextID,
	})
}

func validateV2029UploadSupportIdentifiers(values map[string]string) error {
	for name, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || !uuidStringPattern.MatchString(value) {
			return fmt.Errorf("v2-029 upload support %s must be an opaque UUID", name)
		}
	}
	return nil
}

func v2029UploadSupportTarget(actorID string, uploadID string, tenantID string) Target {
	return Target{
		ActionKey:  V2029UploadSupportBindAction,
		ActorID:    strings.TrimSpace(actorID),
		Binding:    TargetBindingResource,
		TargetID:   strings.TrimSpace(uploadID),
		TargetType: v2029UploadSupportTargetType,
		TenantID:   strings.TrimSpace(tenantID),
	}
}

func v2029UploadSupportBindAuditEntry(binding V2029UploadSupportCaseBinding, requestID string, createdAt time.Time) audit.Entry {
	return v2029UploadSupportAuditEntry(V2029UploadSupportBindAuditAction, binding, requestID, createdAt)
}

func v2029UploadSupportAuditEntry(action string, binding V2029UploadSupportCaseBinding, requestID string, createdAt time.Time) audit.Entry {
	reason := "exact_support_scope"
	if action == V2029UploadSupportBindAuditAction {
		reason = "two_person_approval_consumed"
	}
	safeDiff := map[string]any{
		"case_id":        binding.CaseID,
		"store_id":       binding.StoreID,
		"outlet_id":      binding.OutletID,
		"binding_status": binding.Status,
	}
	if binding.ConsumedBindRequestID != "" {
		safeDiff["approval_request_id"] = binding.ConsumedBindRequestID
	}
	if binding.BindingVersion > 0 {
		safeDiff["binding_version"] = binding.BindingVersion
	}
	return audit.Entry{
		TenantID:          binding.TenantID,
		RequestID:         strings.TrimSpace(requestID),
		ActorType:         string(ActorTypePlatformMember),
		ActorID:           binding.BinderActorID,
		Capability:        V2029UploadSupportBindCapability,
		Action:            action,
		TargetType:        v2029UploadSupportTargetType,
		TargetID:          binding.UploadID,
		Decision:          "allow",
		Reason:            reason,
		RetentionClass:    audit.RetentionClassSecurity,
		CreatedAt:         createdAt.UTC(),
		HighRiskAbortable: true,
		SafeDiff:          safeDiff,
	}
}

func normalizeV2029UploadSupportBindRequest(request V2029UploadSupportBindRequest) V2029UploadSupportBindRequest {
	request.ActorID = normalizeV2029UploadSupportUUID(request.ActorID)
	request.CaseID = normalizeV2029UploadSupportUUID(request.CaseID)
	request.UploadID = normalizeV2029UploadSupportUUID(request.UploadID)
	request.TwoPersonRequestID = normalizeV2029UploadSupportUUID(request.TwoPersonRequestID)
	request.RequestContextID = normalizeV2029UploadSupportUUID(request.RequestContextID)
	return request
}

func normalizeV2029UploadSupportResolveRequest(request V2029UploadSupportResolveRequest) V2029UploadSupportResolveRequest {
	request.ActorID = normalizeV2029UploadSupportUUID(request.ActorID)
	request.CaseID = normalizeV2029UploadSupportUUID(request.CaseID)
	request.UploadID = normalizeV2029UploadSupportUUID(request.UploadID)
	request.RequestContextID = normalizeV2029UploadSupportUUID(request.RequestContextID)
	return request
}

func normalizeV2029UploadSupportRevokeRequest(request V2029UploadSupportRevokeRequest) V2029UploadSupportRevokeRequest {
	request.ActorID = normalizeV2029UploadSupportUUID(request.ActorID)
	request.CaseID = normalizeV2029UploadSupportUUID(request.CaseID)
	request.UploadID = normalizeV2029UploadSupportUUID(request.UploadID)
	request.RequestContextID = normalizeV2029UploadSupportUUID(request.RequestContextID)
	return request
}

func normalizeV2029UploadSupportUUID(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func setV2029UploadSupportContext(ctx context.Context, queries db.V2029QueryModule, caseID string, uploadID string, twoPersonRequestID string) error {
	if strings.TrimSpace(twoPersonRequestID) == "" {
		return queries.SetV2029UploadSupportResolveContext(ctx, db.SetV2029UploadSupportResolveContextParams{CaseID: caseID, UploadID: uploadID})
	}
	return queries.SetV2029UploadSupportBindContext(ctx, db.SetV2029UploadSupportBindContextParams{
		CaseID: caseID, UploadID: uploadID, TwoPersonRequestID: twoPersonRequestID,
	})
}

func resolveV2029UploadSupportLineage(ctx context.Context, tx db.Tx, queries db.V2029QueryModule, tenantID string, uploadID string) (db.V2029UploadTenantLineage, error) {
	var lineage db.V2029UploadTenantLineage
	err := db.WithTenantScopeTx(ctx, tx, tenantID, func(ctx context.Context, _ db.Tx) error {
		var err error
		lineage, err = queries.ResolveV2029UploadTenantLineageForBind(ctx, db.ResolveV2029UploadTenantLineageForBindParams{TenantID: tenantID, UploadID: uploadID})
		return err
	})
	return lineage, err
}

func bindingMatchesV2029UploadSupportAuthority(binding V2029UploadSupportCaseBinding, request V2029UploadSupportBindRequest, lineage db.V2029UploadTenantLineage, targetHash string) bool {
	return binding.CaseID == request.CaseID && binding.TenantID == lineage.TenantID &&
		binding.StoreID == lineage.StoreID && binding.OutletID == lineage.OutletID &&
		binding.UploadID == request.UploadID && binding.BinderActorID == request.ActorID &&
		binding.ConsumedBindRequestID == request.TwoPersonRequestID &&
		binding.ConsumedTargetHash == targetHash && binding.Status == "active"
}

func v2029UploadSupportBindingFromDB(row db.V2029UploadSupportCaseScope) V2029UploadSupportCaseBinding {
	binding := V2029UploadSupportCaseBinding{
		CaseID: row.CaseID, TenantID: row.TenantID, StoreID: row.StoreID,
		OutletID: row.OutletID, UploadID: row.UploadID, Status: row.Status,
		ExpiresAt: row.ExpiresAt.UTC(), BinderActorID: row.BinderActorID,
		BindingVersion: row.BindingVersion, ConsumedBindRequestID: row.ConsumedBindRequestID,
		ConsumedTargetHash: row.ConsumedTargetHash, CreatedAt: row.CreatedAt.UTC(),
		UpdatedAt: row.UpdatedAt.UTC(),
	}
	if row.RevokedAt.Valid {
		binding.RevokedAt = row.RevokedAt.Time.UTC()
	}
	return binding
}

func v2029UploadSupportDenied(reason string) AuthorizationDecision {
	return denyAuthorization(CodePermissionDenied, DenialReasonCapabilityMissing, string(EventAuthStepUpDenied), map[string]any{
		"v2_029_upload_support": strings.TrimSpace(reason),
	})
}

func isV2029UploadSupportNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows)
}

func (s *PostgresV2029UploadSupportCaseStore) available() bool {
	return s != nil && s.DB != nil && s.Peppers != nil && s.AuditWriter != nil
}

func (s *PostgresV2029UploadSupportCaseStore) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

type v2029UploadSupportSecurityEventWriter struct {
	delegate audit.SecurityEventTxWriter
	tenantID string
}

func (writer v2029UploadSupportSecurityEventWriter) WriteSecurityEventTx(ctx context.Context, tx db.Tx, event audit.SecurityEvent) error {
	if writer.delegate == nil || strings.TrimSpace(event.TenantID) != strings.TrimSpace(writer.tenantID) {
		return fmt.Errorf("%w: v2-029 upload support security event tenant mismatch", audit.ErrAuditWriteFailed)
	}
	return db.WithTenantScopeTx(ctx, tx, writer.tenantID, func(ctx context.Context, tx db.Tx) error {
		return writer.delegate.WriteSecurityEventTx(ctx, tx, event)
	})
}
