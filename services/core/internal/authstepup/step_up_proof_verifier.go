package authstepup

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
)

type PostgresStepUpProofVerifier struct {
	DB                  db.Beginner
	TokenVerifier       StepUpTokenVerifier
	SecurityEventWriter audit.SecurityEventTxWriter
	ReferenceHasher     ReferenceHasher
	Now                 func() time.Time
	NewEventID          func() string
}

func NewPostgresStepUpProofVerifier(database db.Beginner, verifier StepUpTokenVerifier, writer audit.SecurityEventTxWriter) *PostgresStepUpProofVerifier {
	return &PostgresStepUpProofVerifier{DB: database, TokenVerifier: verifier, SecurityEventWriter: writer}
}

func (v *PostgresStepUpProofVerifier) VerifyStepUpProof(ctx context.Context, request StepUpProofRequest) (final AuthorizationDecision, err error) {
	started := time.Now()
	defer func() {
		outcome := "consumed"
		reason := "none"
		if err != nil {
			outcome = "failed"
			reason = "provider_unknown"
		} else if !final.Allowed {
			outcome = "denied"
			reason = stepUpProofTelemetryReason(final)
		}
		recordAuthMetric("auth_step_up_token_consume_total", map[string]string{
			"action_key": firstNonEmpty(strings.TrimSpace(request.ActionKey), "unknown"),
			"outcome":    authTelemetryOutcome(outcome),
		})
		if outcome != "consumed" {
			recordAuthMetric("auth_step_up_denied_total", map[string]string{
				"action_key":  firstNonEmpty(strings.TrimSpace(request.ActionKey), "unknown"),
				"reason_code": authTelemetryReasonCode(reason),
			})
		}
		event := authTelemetryEvent(string(EventAuthStepUpConsumed), request.RequestID, outcome, reason, started)
		event.ActionKey = firstNonEmpty(strings.TrimSpace(request.ActionKey), "unknown")
		event.TargetHash = authTelemetryTargetRef(request.TargetHash)
		event.TenantID = authTelemetryScopedRef("tenant", request.TenantID)
		event.ActorID = authTelemetryScopedRef("actor", request.ActorID)
		event.SessionID = authTelemetryScopedRef("session", request.SessionID)
		event.DeviceBindingID = authTelemetryScopedRef("device", request.DeviceBindingID)
		emitAuthOperationalTelemetryFromContext(ctx, event, AuthTelemetryMetric{}, AuthTelemetrySpan{
			Name: "auth.step_up.token.consume",
			Attributes: mergeAuthTelemetryAttributes(map[string]string{
				"request_id":  firstNonEmpty(request.RequestID, "unavailable"),
				"action_key":  firstNonEmpty(strings.TrimSpace(request.ActionKey), "unknown"),
				"outcome":     authTelemetryOutcome(outcome),
				"reason_code": authTelemetryReasonCode(reason),
			}, authTelemetryProofRequestAttributes(request)),
		})
	}()
	if strings.TrimSpace(request.StepUpToken) == "" {
		return stepUpProofDenied(CodeStepUpRequired, "proof_missing"), nil
	}
	if !v.available() {
		return stepUpProofDenied(CodeStepUpUnavailable, "verifier_unavailable"), nil
	}
	if strings.TrimSpace(request.ActorID) == "" || strings.TrimSpace(request.RequestID) == "" {
		return stepUpProofDenied(CodeStepUpProofInvalid, "request_context_missing"), nil
	}

	diagnostic, err := DecodeStepUpTokenDiagnostics(strings.TrimSpace(request.StepUpToken))
	if err != nil {
		return stepUpProofDenied(CodeStepUpProofInvalid, "token_decode_failed"), nil
	}
	if !uuidStringPattern.MatchString(diagnostic.Claims.ChallengeID) {
		return stepUpProofDenied(CodeStepUpProofInvalid, "challenge_id_invalid"), nil
	}
	jtiHash, err := digestBytesFromReference(v.ReferenceHasher.reference("step_up_token_jti", diagnostic.Claims.JTI))
	if err != nil {
		return stepUpProofDenied(CodeStepUpProofInvalid, "token_jti_invalid"), nil
	}

	var decision AuthorizationDecision
	err = v.withProofTx(ctx, request, func(ctx context.Context, tx db.Tx) error {
		challenge, err := loadStepUpProofChallenge(ctx, tx, diagnostic.Claims.ChallengeID)
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			decision = stepUpProofDenied(CodeStepUpProofInvalid, "challenge_missing")
			return nil
		}
		if err != nil {
			return err
		}
		if !challenge.matchesRequest(request) {
			decision = stepUpProofDenied(CodeStepUpProofInvalid, "challenge_context_mismatch")
			return nil
		}
		action, err := loadCurrentStepUpProofAction(ctx, tx, challenge.ActionKey)
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			decision = registryMissingDecision(challenge.ActionKey, protectedRoutePatternKey(request.RouteMethod, request.RoutePattern))
			return nil
		}
		if err != nil {
			return err
		}
		if registryDecision := action.evaluateProofConsume(request, challenge); !registryDecision.Allowed {
			if registryDecision.Code == CodeStepUpActionDisabled {
				if err := v.recordDeniedEvent(ctx, tx, request, challenge, registryDecision); err != nil {
					return err
				}
			}
			decision = registryDecision
			return nil
		}
		deviceDecision, err := loadStepUpProofDeviceDecision(ctx, tx, challenge)
		if err != nil {
			return err
		}
		if !deviceDecision.Allowed {
			decision = deviceDecision
			return nil
		}
		token, err := loadStepUpProofToken(ctx, tx, jtiHash, challenge.ID)
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			decision = stepUpProofDenied(CodeStepUpProofInvalid, "token_missing")
			return nil
		}
		if err != nil {
			return err
		}
		now := v.now()
		if !token.matchesChallenge(challenge) {
			decision = stepUpProofDenied(CodeStepUpProofInvalid, "token_context_mismatch")
			return nil
		}
		if token.Status != StepUpTokenStatusIssued {
			decision = stepUpProofDenied(stepUpProofCodeForTokenStatus(token.Status), stepUpProofReasonForTokenStatus(token.Status))
			return nil
		}
		if !token.ExpiresAt.After(now) {
			if err := expireStepUpProofTokenAndChallenge(ctx, tx, token.JTIHash, challenge.ID, now); err != nil {
				return err
			}
			decision = stepUpProofDenied(CodeStepUpTokenExpired, "token_expired")
			return nil
		}

		verified, verifyErr := v.TokenVerifier.Verify(ctx, strings.TrimSpace(request.StepUpToken), token.tokenState(diagnostic.Claims.JTI))
		if verifyErr != nil {
			if errors.Is(verifyErr, ErrStepUpTokenExpired) {
				_ = expireStepUpProofTokenAndChallenge(ctx, tx, token.JTIHash, challenge.ID, now)
			}
			decision = stepUpProofDenied(stepUpProofCodeForError(verifyErr), stepUpProofReasonForError(verifyErr))
			return nil
		}
		event, err := v.consumedEvent(request, challenge, verified)
		if err != nil {
			return err
		}
		if err := RequireTokenConsumptionSecurityEventTx(ctx, v.SecurityEventWriter, tx, event, func(ctx context.Context, tx db.Tx) error {
			if err := ValidateStateTransition(StateMachineStepUpChallengeToken, ChallengeStatusTokenIssued, ChallengeStatusConsumed, StateTransitionGuardData{AuditWritten: true}); err != nil {
				return err
			}
			tag, err := tx.Exec(ctx, `
				UPDATE auth_step_up_challenge
				SET status = 'consumed'
				WHERE id = $1::uuid
				  AND status = 'token_issued'
			`, challenge.ID)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 1 {
				return ErrStepUpTokenConsumed
			}
			tag, err = tx.Exec(ctx, `
				UPDATE auth_step_up_token
				SET status = 'consumed',
				    consumed_at = $2,
				    consuming_request_id = $3::uuid
				WHERE jti_hash = $1
				  AND status = 'issued'
				  AND expires_at > $2
			`, token.JTIHash, now, request.RequestID)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 1 {
				return ErrStepUpTokenConsumed
			}
			return nil
		}); err != nil {
			return err
		}
		decision = allowAuthorization(string(EventAuthStepUpConsumed), map[string]any{
			"action_key":      challenge.ActionKey,
			"capability":      challenge.Capability,
			"challenge_id":    challenge.ID,
			"token_consumed":  true,
			"target_binding":  challenge.TargetType,
			"target_hash_ref": nonceHashPrefix(challenge.TargetHash),
		})
		return nil
	})
	if err != nil {
		if errors.Is(err, ErrStepUpTokenConsumed) {
			return stepUpProofDenied(CodeStepUpTokenConsumed, "token_consumed"), nil
		}
		if errors.Is(err, audit.ErrAuditWriteFailed) {
			return AuthorizationDecision{}, SessionProblem(CodeAuditUnavailable, err)
		}
		return AuthorizationDecision{}, SessionProblem(CodeStepUpUnavailable, err)
	}
	if !decision.Allowed && decision.Code == "" {
		return stepUpProofDenied(CodeStepUpProofInvalid, "proof_unverified"), nil
	}
	return decision, nil
}

func (v *PostgresStepUpProofVerifier) available() bool {
	return v != nil && v.DB != nil && v.SecurityEventWriter != nil &&
		v.ReferenceHasher.Available() &&
		strings.TrimSpace(v.TokenVerifier.issuer) != "" && len(v.TokenVerifier.keys) > 0
}

func (v *PostgresStepUpProofVerifier) withProofTx(ctx context.Context, request StepUpProofRequest, fn func(context.Context, db.Tx) error) error {
	if tenantID := strings.TrimSpace(request.TenantID); tenantID != "" {
		return db.WithTenant(ctx, v.DB, db.TenantContext{
			TenantID:  tenantID,
			RequestID: request.RequestID,
			ActorID:   request.ActorID,
		}, fn)
	}
	return db.WithPlatformGlobal(ctx, v.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "step_up.consume",
		RequestID: request.RequestID,
		ActorID:   request.ActorID,
	}, fn)
}

func (v *PostgresStepUpProofVerifier) consumedEvent(request StepUpProofRequest, challenge stepUpProofChallengeRow, verified VerifiedStepUpToken) (audit.SecurityEvent, error) {
	return NewSecurityEvent(EventAuthStepUpConsumed, SecurityEventInput{
		EventID:         v.newEventID(),
		TenantID:        challenge.TenantID,
		ActorID:         challenge.ActorID,
		SessionID:       challenge.SessionID,
		DeviceBindingID: challenge.DeviceBindingID,
		ActionKey:       challenge.ActionKey,
		TargetHash:      challenge.TargetHash,
		CaseID:          challenge.CaseID,
		RequestID:       request.RequestID,
		Result:          "consumed",
		ReasonCode:      "none",
		RiskLevel:       "low",
		CreatedAt:       v.now(),
		Payload: map[string]any{
			"jti_hash_prefix":      safeHashPrefix("step_up_jti", verified.Claims.JTI),
			"challenge_id":         challenge.ID,
			"action_key":           challenge.ActionKey,
			"capability":           challenge.Capability,
			"target_hash":          challenge.TargetHash,
			"consuming_request_id": request.RequestID,
		},
	})
}

func (v *PostgresStepUpProofVerifier) now() time.Time {
	if v != nil && v.Now != nil {
		return v.Now().UTC()
	}
	return time.Now().UTC()
}

func (v *PostgresStepUpProofVerifier) newEventID() string {
	if v != nil && v.NewEventID != nil {
		return v.NewEventID()
	}
	return uuidV4String(nil)
}

type stepUpProofChallengeRow struct {
	ID                 string
	ActionKey          string
	Capability         string
	RegistryVersion    int
	TenantID           string
	ActorID            string
	SessionID          string
	DeviceBindingID    string
	TargetType         string
	TargetID           string
	TargetHash         string
	CaseID             string
	ChallengeNonceHash string
	Status             string
	CreatedAt          time.Time
	ExpiresAt          time.Time
}

type stepUpProofTokenRow struct {
	JTIHash            []byte
	ChallengeID        string
	ActionKey          string
	Capability         string
	RegistryVersion    int
	SessionID          string
	DeviceBindingID    string
	TenantID           string
	TargetHash         string
	ChallengeNonceHash string
	Status             string
	IssuedAt           time.Time
	ExpiresAt          time.Time
}

type stepUpProofActionRow struct {
	ActionKey       string
	Capability      string
	RoutePatterns   []string
	Enabled         bool
	EnforcementMode EnforcementMode
	RegistryVersion int
}

func loadStepUpProofChallenge(ctx context.Context, tx db.Tx, challengeID string) (stepUpProofChallengeRow, error) {
	var row stepUpProofChallengeRow
	err := tx.QueryRow(ctx, `
		SELECT id::text,
		       action_key,
		       capability,
		       registry_version,
		       COALESCE(tenant_id::text, ''),
		       actor_id::text,
		       session_id,
		       COALESCE(device_binding_id::text, ''),
		       target_type,
		       target_id,
		       target_hash,
		       COALESCE(case_id::text, ''),
		       challenge_nonce_hash,
		       status,
		       created_at,
		       expires_at
		FROM auth_step_up_challenge
		WHERE id = $1::uuid
		FOR UPDATE
	`, challengeID).Scan(
		&row.ID,
		&row.ActionKey,
		&row.Capability,
		&row.RegistryVersion,
		&row.TenantID,
		&row.ActorID,
		&row.SessionID,
		&row.DeviceBindingID,
		&row.TargetType,
		&row.TargetID,
		&row.TargetHash,
		&row.CaseID,
		&row.ChallengeNonceHash,
		&row.Status,
		&row.CreatedAt,
		&row.ExpiresAt,
	)
	return row, err
}

func loadCurrentStepUpProofAction(ctx context.Context, tx db.Tx, actionKey string) (stepUpProofActionRow, error) {
	var row stepUpProofActionRow
	var mode string
	err := tx.QueryRow(ctx, `
		SELECT action_key,
		       capability,
		       route_patterns,
		       enabled,
		       enforcement_mode,
		       registry_version
		FROM auth_step_up_action
		WHERE action_key = $1
		FOR UPDATE
	`, actionKey).Scan(
		&row.ActionKey,
		&row.Capability,
		&row.RoutePatterns,
		&row.Enabled,
		&mode,
		&row.RegistryVersion,
	)
	row.EnforcementMode = EnforcementMode(mode)
	return row, err
}

func (r stepUpProofActionRow) evaluateProofConsume(request StepUpProofRequest, challenge stepUpProofChallengeRow) AuthorizationDecision {
	if r.ActionKey != challenge.ActionKey ||
		r.ActionKey != strings.TrimSpace(request.ActionKey) ||
		r.Capability != challenge.Capability ||
		r.Capability != strings.TrimSpace(request.Capability) ||
		r.RegistryVersion != challenge.RegistryVersion {
		return stepUpProofDenied(CodeStepUpProofInvalid, "registry_context_mismatch")
	}
	routeKey := protectedRoutePatternKey(request.RouteMethod, request.RoutePattern)
	if routeKey != "" && !stepUpProofRouteMatches(r.RoutePatterns, routeKey) {
		return registryMissingDecision(r.ActionKey, routeKey)
	}
	if !r.Enabled || r.EnforcementMode != EnforcementModeEnforce {
		return registryDisabledDecision(r.ActionKey, r.EnforcementMode)
	}
	return allowAuthorization(string(EventAuthStepUpConsumed), map[string]any{
		"action_key":       r.ActionKey,
		"registry_version": r.RegistryVersion,
	})
}

func stepUpProofRouteMatches(routePatterns []string, routeKey string) bool {
	for _, pattern := range routePatterns {
		if pattern == routeKey {
			return true
		}
	}
	return false
}

func loadStepUpProofDeviceDecision(ctx context.Context, tx db.Tx, challenge stepUpProofChallengeRow) (AuthorizationDecision, error) {
	var status string
	var attestationStatus string
	err := tx.QueryRow(ctx, `
		SELECT status,
		       attestation_status
		FROM auth_device_binding
		WHERE id = $1::uuid
		  AND actor_id = $2::uuid
		FOR UPDATE
	`, challenge.DeviceBindingID, challenge.ActorID).Scan(&status, &attestationStatus)
	if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
		return stepUpDeviceBindingDenied("device_missing"), nil
	}
	if err != nil {
		return AuthorizationDecision{}, err
	}
	if status != DeviceStatusActive || attestationStatus == AttestationStatusFailed {
		return stepUpDeviceBindingDenied("device_not_active"), nil
	}
	return allowAuthorization(string(EventAuthStepUpConsumed), map[string]any{
		"device_binding": "active",
	}), nil
}

func (v *PostgresStepUpProofVerifier) recordDeniedEvent(ctx context.Context, tx db.Tx, request StepUpProofRequest, challenge stepUpProofChallengeRow, decision AuthorizationDecision) error {
	reasonCode := stepUpChallengeDenialReasonCode(decision.Code)
	event, err := NewSecurityEvent(EventAuthStepUpDenied, SecurityEventInput{
		EventID:         v.newEventID(),
		TenantID:        challenge.TenantID,
		ActorID:         challenge.ActorID,
		SessionID:       challenge.SessionID,
		DeviceBindingID: challenge.DeviceBindingID,
		ActionKey:       challenge.ActionKey,
		TargetHash:      challenge.TargetHash,
		CaseID:          challenge.CaseID,
		RequestID:       request.RequestID,
		Result:          "denied",
		ReasonCode:      reasonCode,
		RiskLevel:       stepUpChallengeDenialRiskLevel(reasonCode),
		CreatedAt:       v.now(),
		Payload: map[string]any{
			"challenge_id":      challenge.ID,
			"action_key":        challenge.ActionKey,
			"reason_code":       reasonCode,
			"nonce_hash_prefix": nonceHashPrefix(challenge.ChallengeNonceHash),
			"proof_method":      "unavailable",
			"outcome":           "denied",
		},
	})
	if err != nil {
		return err
	}
	return audit.RequiredSecurityEventWriteTx(ctx, v.SecurityEventWriter, tx, event)
}

func stepUpDeviceBindingDenied(reason string) AuthorizationDecision {
	return denyAuthorization(CodeDeviceRiskLocked, DenialReasonDeviceRiskLocked, string(EventAuthStepUpDenied), map[string]any{
		"step_up_proof": reason,
	})
}

func (r stepUpProofChallengeRow) matchesRequest(request StepUpProofRequest) bool {
	if r.ActorID != strings.TrimSpace(request.ActorID) ||
		r.ActionKey != strings.TrimSpace(request.ActionKey) ||
		r.Capability != strings.TrimSpace(request.Capability) ||
		r.SessionID != strings.TrimSpace(request.SessionID) ||
		r.DeviceBindingID != strings.TrimSpace(request.DeviceBindingID) {
		return false
	}
	if r.TenantID != strings.TrimSpace(request.TenantID) {
		return false
	}
	if targetHash := strings.TrimSpace(request.TargetHash); targetHash != "" && r.TargetHash != targetHash {
		return false
	}
	targetType := strings.TrimSpace(request.TargetType)
	targetID := strings.TrimSpace(request.TargetID)
	if targetType != "" || targetID != "" {
		if r.TargetType != targetType || r.TargetID != targetID {
			return false
		}
		if caseID := strings.TrimSpace(request.CaseID); caseID != "" && r.CaseID != caseID {
			return false
		}
		if strings.TrimSpace(request.CaseID) == "" && r.CaseID != "" {
			return false
		}
		return true
	}
	if caseID := strings.TrimSpace(request.CaseID); caseID != "" {
		return r.CaseID == caseID && r.TargetType == "platform_case" && r.TargetID == caseID
	}
	if r.CaseID != "" {
		return false
	}
	targetActorID := strings.TrimSpace(request.TargetActorID)
	return targetActorID != "" && r.TargetType == "actor" && r.TargetID == targetActorID
}

func loadStepUpProofToken(ctx context.Context, tx db.Tx, jtiHash []byte, challengeID string) (stepUpProofTokenRow, error) {
	var row stepUpProofTokenRow
	err := tx.QueryRow(ctx, `
		SELECT jti_hash,
		       challenge_id::text,
		       action_key,
		       capability,
		       registry_version,
		       COALESCE(session_id, ''),
		       COALESCE(device_binding_id::text, ''),
		       COALESCE(tenant_id::text, ''),
		       target_hash,
		       challenge_nonce_hash,
		       status,
		       issued_at,
		       expires_at
		FROM auth_step_up_token
		WHERE jti_hash = $1
		  AND challenge_id = $2::uuid
		FOR UPDATE
	`, jtiHash, challengeID).Scan(
		&row.JTIHash,
		&row.ChallengeID,
		&row.ActionKey,
		&row.Capability,
		&row.RegistryVersion,
		&row.SessionID,
		&row.DeviceBindingID,
		&row.TenantID,
		&row.TargetHash,
		&row.ChallengeNonceHash,
		&row.Status,
		&row.IssuedAt,
		&row.ExpiresAt,
	)
	return row, err
}

func (r stepUpProofTokenRow) matchesChallenge(challenge stepUpProofChallengeRow) bool {
	return r.ChallengeID == challenge.ID &&
		r.ActionKey == challenge.ActionKey &&
		r.Capability == challenge.Capability &&
		r.RegistryVersion == challenge.RegistryVersion &&
		r.SessionID == challenge.SessionID &&
		r.DeviceBindingID == challenge.DeviceBindingID &&
		r.TenantID == challenge.TenantID &&
		r.TargetHash == challenge.TargetHash &&
		r.ChallengeNonceHash == challenge.ChallengeNonceHash
}

func (r stepUpProofTokenRow) tokenState(jti string) StepUpTokenState {
	issuedAt := r.IssuedAt.UTC().Truncate(time.Second)
	expiresAt := r.ExpiresAt.UTC().Truncate(time.Second)
	return StepUpTokenState{
		JTI:             jti,
		ChallengeID:     r.ChallengeID,
		SessionID:       r.SessionID,
		DeviceBindingID: r.DeviceBindingID,
		TenantID:        r.TenantID,
		ActionKey:       r.ActionKey,
		Capability:      r.Capability,
		TargetHash:      r.TargetHash,
		NonceHash:       r.ChallengeNonceHash,
		Status:          r.Status,
		RegistryVersion: r.RegistryVersion,
		TTLSeconds:      int(expiresAt.Sub(issuedAt) / time.Second),
		ExpiresAt:       r.ExpiresAt.UTC(),
	}
}

func expireStepUpProofTokenAndChallenge(ctx context.Context, tx db.Tx, jtiHash []byte, challengeID string, now time.Time) error {
	if err := ValidateStateTransition(StateMachineStepUpChallengeToken, ChallengeStatusTokenIssued, ChallengeStatusExpired, StateTransitionGuardData{}); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE auth_step_up_token
		SET status = 'expired'
		WHERE jti_hash = $1
		  AND status = 'issued'
		  AND expires_at <= $2
	`, jtiHash, now); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `
		UPDATE auth_step_up_challenge
		SET status = 'expired'
		WHERE id = $1::uuid
		  AND status = 'token_issued'
	`, challengeID)
	return err
}

func stepUpProofDenied(code string, reason string) AuthorizationDecision {
	return denyAuthorization(code, DenialReasonStepUpRequired, string(EventAuthStepUpDenied), map[string]any{
		"step_up_proof": reason,
	})
}

func stepUpProofCodeForError(err error) string {
	switch {
	case errors.Is(err, ErrStepUpNonceMismatch):
		return CodeStepUpNonceMismatch
	case errors.Is(err, ErrStepUpTokenConsumed):
		return CodeStepUpTokenConsumed
	case errors.Is(err, ErrStepUpTokenExpired):
		return CodeStepUpTokenExpired
	default:
		return CodeStepUpProofInvalid
	}
}

func stepUpProofReasonForError(err error) string {
	switch {
	case errors.Is(err, ErrStepUpNonceMismatch):
		return "nonce_mismatch"
	case errors.Is(err, ErrStepUpTokenConsumed):
		return "token_consumed"
	case errors.Is(err, ErrStepUpTokenExpired):
		return "token_expired"
	default:
		return "token_invalid"
	}
}

func stepUpProofCodeForTokenStatus(status string) string {
	switch status {
	case StepUpTokenStatusExpired:
		return CodeStepUpTokenExpired
	case StepUpTokenStatusConsumed, StepUpTokenStatusRevoked:
		return CodeStepUpTokenConsumed
	default:
		return CodeStepUpProofInvalid
	}
}

func stepUpProofReasonForTokenStatus(status string) string {
	switch status {
	case StepUpTokenStatusExpired:
		return "token_expired"
	case StepUpTokenStatusRevoked:
		return "token_revoked"
	case StepUpTokenStatusConsumed:
		return "token_consumed"
	default:
		return "token_invalid"
	}
}

func safeHashPrefix(kind string, value string) string {
	hashed := audit.HashValue(kind, value)
	const prefixLength = len("sha256:") + 12
	if len(hashed) < prefixLength {
		return "unavailable"
	}
	return hashed[:prefixLength]
}
