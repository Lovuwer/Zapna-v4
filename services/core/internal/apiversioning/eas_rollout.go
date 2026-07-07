package apiversioning

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	coredb "github.com/zapna/core/internal/db"
)

type EASRolloutState string

const (
	EASRolloutStatePlanned             EASRolloutState = "planned"
	EASRolloutStateStagingPublished    EASRolloutState = "staging_published"
	EASRolloutStateProductionStarted   EASRolloutState = "production_rollout_started"
	EASRolloutStateProductionIncreased EASRolloutState = "production_rollout_increased"
	EASRolloutStateProductionActive    EASRolloutState = "production_active"
	EASRolloutStateFrozen              EASRolloutState = "frozen"
	EASRolloutStateReverted            EASRolloutState = "reverted"
	EASRolloutStateRolledBack          EASRolloutState = "rolled_back"
)

type EASRolloutDecisionKind string

const (
	EASRolloutDecisionPublishStaging    EASRolloutDecisionKind = "publish_staging"
	EASRolloutDecisionStartProduction   EASRolloutDecisionKind = "start_production_rollout"
	EASRolloutDecisionIncreaseRollout   EASRolloutDecisionKind = "increase_rollout"
	EASRolloutDecisionFreezeRollout     EASRolloutDecisionKind = "freeze_rollout"
	EASRolloutDecisionRevertUpdate      EASRolloutDecisionKind = "revert_update"
	EASRolloutDecisionRepublishPrevious EASRolloutDecisionKind = "republish_previous"
	EASRolloutDecisionMarkActive        EASRolloutDecisionKind = "mark_production_active"
	EASRolloutDecisionRollbackBinary    EASRolloutDecisionKind = "rollback_binary"
)

var (
	ErrInvalidEASRolloutDecision   = errors.New("invalid eas rollout decision")
	ErrInvalidEASRolloutTransition = errors.New("invalid eas rollout transition")
	ErrEASRolloutMissingEvidence   = errors.New("eas rollout missing required evidence")
	ErrEASRolloutMissingApproval   = errors.New("eas rollout missing release owner approval")
)

const (
	easRolloutMinimumCrashFreeSessionsPercent = 99.8
	easRolloutMaximumAPIErrorRatePercent      = 0.10
	easRolloutMaximumVersionPolicyErrorRate   = 0.05
	easRolloutMaximumUpdateFailureRatePercent = 0.05
	easRolloutMaximumSupportSpikeCount        = 5
	easRolloutMonitorEvidenceFreshness        = 15 * time.Minute
)

type EASRolloutRecord struct {
	RolloutID         string
	App               string
	Platform          string
	Channel           string
	RuntimeVersion    string
	NativeVersion     string
	EASUpdateGroupID  string
	CurrentState      EASRolloutState
	CurrentPercentage int
	ExpectedVersion   int64
}

type EASRolloutDecision struct {
	DecisionID               string
	RolloutID                string
	Decision                 EASRolloutDecisionKind
	FromState                EASRolloutState
	ToState                  EASRolloutState
	FromPercentage           *int
	ToPercentage             *int
	EASUpdateGroupID         string
	RollbackArtifactID       string
	Evidence                 EASRolloutEvidence
	Reason                   string
	IdempotencyRecordScope   string
	IdempotencyRecordRefHash string
	ApprovedByActorID        string
	AuditEventID             string
	RequestID                string
}

type PersistedEASRolloutDecision struct {
	DecisionID   string
	AuditEventID string
	CreatedAt    time.Time
}

type EASRolloutDecisionResult struct {
	Rollout  EASRolloutRecord
	Decision PersistedEASRolloutDecision
}

type EASRolloutDecisionStore interface {
	GetEASRolloutRecord(context.Context, string) (EASRolloutRecord, error)
	GetEASRolloutMonitorEvidence(context.Context, string, string) (PersistedEASRolloutMonitorEvidence, error)
	RecordEASRolloutDecision(context.Context, EASRolloutRecord, int64, EASRolloutDecision) (EASRolloutDecisionResult, error)
}

type easRolloutMonitorEvidenceGetter interface {
	GetEASRolloutMonitorEvidence(context.Context, string, string) (PersistedEASRolloutMonitorEvidence, error)
}

type EASRolloutDecisionService struct {
	Store EASRolloutDecisionStore
	Now   func() time.Time
}

func (service EASRolloutDecisionService) RecordDecision(ctx context.Context, expectedVersion int64, decision EASRolloutDecision) (EASRolloutDecisionResult, error) {
	if service.Store == nil {
		return EASRolloutDecisionResult{}, errors.New("eas rollout decision store is required")
	}
	record, err := service.Store.GetEASRolloutRecord(ctx, decision.RolloutID)
	if err != nil {
		return EASRolloutDecisionResult{}, err
	}
	if record.ExpectedVersion != expectedVersion {
		return EASRolloutDecisionResult{}, ErrExpectedVersionConflict
	}
	decision, err = service.resolvePersistedMonitorEvidence(ctx, record, decision)
	if err != nil {
		return EASRolloutDecisionResult{}, err
	}
	if err := ValidateEASRolloutDecision(record, decision); err != nil {
		return EASRolloutDecisionResult{}, err
	}
	return service.Store.RecordEASRolloutDecision(ctx, record, expectedVersion, decision)
}

func (service EASRolloutDecisionService) resolvePersistedMonitorEvidence(ctx context.Context, record EASRolloutRecord, decision EASRolloutDecision) (EASRolloutDecision, error) {
	return resolvePersistedEASRolloutMonitorEvidence(ctx, service.Store, record, decision, service.now())
}

func resolvePersistedEASRolloutMonitorEvidence(ctx context.Context, store easRolloutMonitorEvidenceGetter, record EASRolloutRecord, decision EASRolloutDecision, now time.Time) (EASRolloutDecision, error) {
	if !easRolloutDecisionRequiresMonitorEvidence(decision.Decision) {
		return decision, nil
	}
	evidenceID := strings.TrimSpace(decision.Evidence.MonitorEvidenceID)
	if evidenceID == "" {
		return decision, ErrEASRolloutMissingEvidence
	}
	evidence, err := store.GetEASRolloutMonitorEvidence(ctx, record.RolloutID, evidenceID)
	if err != nil {
		return decision, ErrEASRolloutMissingEvidence
	}
	if err := validatePersistedEASRolloutMonitorEvidence(record, decision, evidence, now); err != nil {
		return decision, err
	}
	decision.Evidence = evidence.ApplyToDecisionEvidence(decision.Evidence)
	return decision, nil
}

func (service EASRolloutDecisionService) now() time.Time {
	if service.Now != nil {
		return service.Now().UTC()
	}
	return time.Now().UTC()
}

type EASRolloutPostgresStore struct {
	DB  coredb.Beginner
	Now func() time.Time
}

func NewEASRolloutPostgresStore(database coredb.Beginner) *EASRolloutPostgresStore {
	return &EASRolloutPostgresStore{DB: database}
}

func (store *EASRolloutPostgresStore) GetEASRolloutRecord(ctx context.Context, rolloutID string) (EASRolloutRecord, error) {
	if store == nil || store.DB == nil {
		return EASRolloutRecord{}, errors.New("eas rollout postgres store requires database")
	}
	queryable, ok := store.DB.(interface {
		QueryRow(context.Context, string, ...any) coredb.Row
	})
	if !ok {
		return EASRolloutRecord{}, fmt.Errorf("unsupported eas rollout query source %T", store.DB)
	}
	return scanEASRolloutRecord(queryable.QueryRow(ctx, `
		SELECT rollout_id::text, app, platform, channel, runtime_version, native_version,
		       eas_update_group_id, current_state, current_percentage, expected_version
		FROM eas_rollout_record
		WHERE rollout_id = $1
	`, rolloutID))
}

func (store *EASRolloutPostgresStore) GetEASRolloutMonitorEvidence(ctx context.Context, rolloutID string, evidenceID string) (PersistedEASRolloutMonitorEvidence, error) {
	if store == nil || store.DB == nil {
		return PersistedEASRolloutMonitorEvidence{}, errors.New("eas rollout postgres store requires database")
	}
	queryable, ok := store.DB.(interface {
		QueryRow(context.Context, string, ...any) coredb.Row
	})
	if !ok {
		return PersistedEASRolloutMonitorEvidence{}, fmt.Errorf("unsupported eas rollout query source %T", store.DB)
	}
	return scanPersistedEASRolloutMonitorEvidence(queryable.QueryRow(ctx, `
		SELECT evidence.idempotency_key, evidence.rollout_id::text, evidence.app, evidence.platform,
		       evidence.channel, evidence.runtime_version, rollout.eas_update_group_id,
		       evidence.window_start, evidence.window_end,
		       evidence.crash_free_sessions_percent::float8,
		       evidence.api_error_rate_percent::float8,
		       evidence.version_policy_error_rate_percent::float8,
		       evidence.update_failure_rate_percent::float8,
		       evidence.support_spike_count,
		       evidence.minimum_crash_free_sessions_percent::float8,
		       evidence.maximum_api_error_rate_percent::float8,
		       evidence.maximum_version_policy_error_rate_percent::float8,
		       evidence.maximum_update_failure_rate_percent::float8,
		       evidence.maximum_support_spike_count,
		       evidence.can_increase, evidence.block_reasons, evidence.created_at
		FROM eas_rollout_monitor_evidence AS evidence
		JOIN eas_rollout_record AS rollout ON rollout.rollout_id = evidence.rollout_id
		WHERE evidence.rollout_id = $1
		  AND evidence.idempotency_key = $2
	`, rolloutID, evidenceID))
}

func (store *EASRolloutPostgresStore) RecordEASRolloutDecision(ctx context.Context, record EASRolloutRecord, expectedVersion int64, decision EASRolloutDecision) (EASRolloutDecisionResult, error) {
	if store == nil || store.DB == nil {
		return EASRolloutDecisionResult{}, errors.New("eas rollout postgres store requires database")
	}
	var result EASRolloutDecisionResult
	err := coredb.WithPlatformGlobal(ctx, store.DB, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "api_version.eas_rollout_decision",
		RequestID: easRolloutRequestID(decision),
		ActorID:   decision.ApprovedByActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		if err := insertEASRolloutAuditEvent(ctx, tx, record, decision, store.now()); err != nil {
			return err
		}
		queries := coredb.New(tx)
		persisted, err := queries.AppendEASRolloutDecision(ctx, appendEASRolloutDecisionParams(decision))
		if err != nil {
			return err
		}
		toPercentage := record.CurrentPercentage
		if decision.ToPercentage != nil {
			toPercentage = *decision.ToPercentage
		}
		updated, err := queries.UpdateEASRolloutActiveDecision(ctx, coredb.UpdateEASRolloutActiveDecisionParams{
			RolloutID:       record.RolloutID,
			ExpectedVersion: expectedVersion,
			ToState:         string(decision.ToState),
			ToPercentage:    rolloutPercentageInt32(toPercentage),
			DecisionID:      persisted.DecisionID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrExpectedVersionConflict
		}
		if err != nil {
			return err
		}
		result = EASRolloutDecisionResult{
			Rollout: easRolloutRecordFromDB(updated),
			Decision: PersistedEASRolloutDecision{
				DecisionID:   persisted.DecisionID,
				AuditEventID: persisted.AuditEventID,
				CreatedAt:    persisted.CreatedAt,
			},
		}
		return nil
	})
	if err != nil {
		return EASRolloutDecisionResult{}, err
	}
	RecordEASRolloutDecision(EASRolloutDecisionMetric{
		App:            record.App,
		Platform:       record.Platform,
		Channel:        record.Channel,
		RuntimeVersion: record.RuntimeVersion,
		Decision:       string(decision.Decision),
		ToState:        string(decision.ToState),
	})
	return result, nil
}

func (store *EASRolloutPostgresStore) now() time.Time {
	if store.Now != nil {
		return store.Now().UTC()
	}
	return time.Now().UTC()
}

type easRolloutRecordRow interface {
	Scan(...any) error
}

func scanEASRolloutRecord(row easRolloutRecordRow) (EASRolloutRecord, error) {
	var record EASRolloutRecord
	err := row.Scan(
		&record.RolloutID,
		&record.App,
		&record.Platform,
		&record.Channel,
		&record.RuntimeVersion,
		&record.NativeVersion,
		&record.EASUpdateGroupID,
		&record.CurrentState,
		&record.CurrentPercentage,
		&record.ExpectedVersion,
	)
	return record, err
}

func scanPersistedEASRolloutMonitorEvidence(row easRolloutRecordRow) (PersistedEASRolloutMonitorEvidence, error) {
	var evidence PersistedEASRolloutMonitorEvidence
	err := row.Scan(
		&evidence.EvidenceID,
		&evidence.RolloutID,
		&evidence.App,
		&evidence.Platform,
		&evidence.Channel,
		&evidence.RuntimeVersion,
		&evidence.EASUpdateGroupID,
		&evidence.WindowStart,
		&evidence.WindowEnd,
		&evidence.Metrics.CrashFreeSessionsPercent,
		&evidence.Metrics.APIErrorRatePercent,
		&evidence.Metrics.VersionPolicyErrorRatePercent,
		&evidence.Metrics.UpdateFailureRatePercent,
		&evidence.Metrics.SupportSpikeCount,
		&evidence.Thresholds.MinimumCrashFreeSessionsPercent,
		&evidence.Thresholds.MaximumAPIErrorRatePercent,
		&evidence.Thresholds.MaximumVersionPolicyErrorRate,
		&evidence.Thresholds.MaximumUpdateFailureRatePercent,
		&evidence.Thresholds.MaximumSupportSpikeCount,
		&evidence.CanIncrease,
		&evidence.BlockReasons,
		&evidence.CreatedAt,
	)
	return evidence, err
}

func insertEASRolloutAuditEvent(ctx context.Context, tx coredb.Tx, record EASRolloutRecord, decision EASRolloutDecision, createdAt time.Time) error {
	safeDiff, err := json.Marshal(map[string]any{
		"rollout_id":       decision.RolloutID,
		"app":              record.App,
		"platform":         record.Platform,
		"channel":          record.Channel,
		"runtime_version":  record.RuntimeVersion,
		"decision":         string(decision.Decision),
		"from_state":       string(decision.FromState),
		"to_state":         string(decision.ToState),
		"from_percentage":  percentageValue(decision.FromPercentage),
		"to_percentage":    percentageValue(decision.ToPercentage),
		"eas_update_group": decision.EASUpdateGroupID,
	})
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO api_audit_log (
			id, tenant_id, request_id, actor_type, actor_id, capability, action,
			target_type, target_id, decision, reason, idempotency_scope,
			idempotency_key, safe_diff, retention_class, created_at
		)
		VALUES (
			$1, $2, $3, 'service_account', $4, 'api.versioning.eas_rollout.write',
			'api_version.eas_rollout_decision', 'eas_rollout', $5, 'allow', $6,
			$7, $8, $9::jsonb, 'release', $10
		)
	`, decision.AuditEventID, coredb.PlatformTenantID, easRolloutRequestID(decision), decision.ApprovedByActorID,
		decision.RolloutID, decision.Reason, decision.IdempotencyRecordScope, decision.IdempotencyRecordRefHash,
		string(safeDiff), createdAt)
	return err
}

func easRolloutRequestID(decision EASRolloutDecision) string {
	if decision.RequestID != "" {
		return decision.RequestID
	}
	return decision.AuditEventID
}

func appendEASRolloutDecisionParams(decision EASRolloutDecision) coredb.AppendEASRolloutDecisionParams {
	return coredb.AppendEASRolloutDecisionParams{
		DecisionID:               decision.DecisionID,
		RolloutID:                decision.RolloutID,
		Decision:                 string(decision.Decision),
		FromState:                string(decision.FromState),
		ToState:                  string(decision.ToState),
		FromPercentage:           nullInt32FromPtr(decision.FromPercentage),
		ToPercentage:             nullInt32FromPtr(decision.ToPercentage),
		EASUpdateGroupID:         decision.EASUpdateGroupID,
		RollbackArtifactID:       nullStringFromValue(decision.RollbackArtifactID),
		Evidence:                 easRolloutEvidenceJSON(decision.Evidence),
		Reason:                   decision.Reason,
		IdempotencyRecordScope:   decision.IdempotencyRecordScope,
		IdempotencyRecordRefHash: decision.IdempotencyRecordRefHash,
		ApprovedByActorID:        decision.ApprovedByActorID,
		AuditEventID:             decision.AuditEventID,
	}
}

func easRolloutEvidenceJSON(evidence EASRolloutEvidence) []byte {
	body, err := json.Marshal(evidence)
	if err != nil {
		return []byte(`{}`)
	}
	return body
}

func easRolloutRecordFromDB(record coredb.EASRolloutRecord) EASRolloutRecord {
	return EASRolloutRecord{
		RolloutID:         record.RolloutID,
		App:               record.App,
		Platform:          record.Platform,
		Channel:           record.Channel,
		RuntimeVersion:    record.RuntimeVersion,
		NativeVersion:     record.NativeVersion,
		EASUpdateGroupID:  record.EASUpdateGroupID,
		CurrentState:      EASRolloutState(record.CurrentState),
		CurrentPercentage: int(record.CurrentPercentage),
		ExpectedVersion:   record.ExpectedVersion,
	}
}

func nullInt32FromPtr(value *int) sql.NullInt32 {
	if value == nil {
		return sql.NullInt32{}
	}
	return sql.NullInt32{Int32: rolloutPercentageInt32(*value), Valid: true}
}

func rolloutPercentageInt32(value int) int32 {
	return int32(value) // #nosec G115 -- EAS rollout percentages are validated in the 0..100 range before persistence.
}

func nullStringFromValue(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

func percentageValue(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}

type EASRolloutEvidence struct {
	StagingSmokeID                string    `json:"staging_smoke_id,omitempty"`
	StagingRuntimeVersion         string    `json:"staging_runtime_version,omitempty"`
	ProductionRuntimeVersion      string    `json:"production_runtime_version,omitempty"`
	MetricsWindowStart            time.Time `json:"metrics_window_start,omitempty"`
	MetricsWindowEnd              time.Time `json:"metrics_window_end,omitempty"`
	CrashFreeSessionsPercent      float64   `json:"crash_free_sessions_percent,omitempty"`
	APIErrorRatePercent           float64   `json:"api_error_rate_percent,omitempty"`
	VersionPolicyErrorRatePercent float64   `json:"version_policy_error_rate_percent,omitempty"`
	UpdateFailureRatePercent      float64   `json:"update_failure_rate_percent,omitempty"`
	SupportSpikeCount             int       `json:"support_spike_count,omitempty"`
	CanIncrease                   bool      `json:"can_increase,omitempty"`
	MonitorEvidenceID             string    `json:"monitor_evidence_id,omitempty"`
	EASArtifactURL                string    `json:"eas_artifact_url,omitempty"`
	RollbackArtifactURL           string    `json:"rollback_artifact_url,omitempty"`
	SupportNote                   string    `json:"support_note,omitempty"`
	CommitSHA                     string    `json:"commit_sha,omitempty"`
}

type EASRolloutMonitorMetrics struct {
	CrashFreeSessionsPercent      float64
	APIErrorRatePercent           float64
	VersionPolicyErrorRatePercent float64
	UpdateFailureRatePercent      float64
	SupportSpikeCount             int
}

type EASRolloutMonitorThresholds struct {
	MinimumCrashFreeSessionsPercent float64
	MaximumAPIErrorRatePercent      float64
	MaximumVersionPolicyErrorRate   float64
	MaximumUpdateFailureRatePercent float64
	MaximumSupportSpikeCount        int
}

type PersistedEASRolloutMonitorEvidence struct {
	EvidenceID       string
	RolloutID        string
	App              string
	Platform         string
	Channel          string
	RuntimeVersion   string
	EASUpdateGroupID string
	WindowStart      time.Time
	WindowEnd        time.Time
	Metrics          EASRolloutMonitorMetrics
	Thresholds       EASRolloutMonitorThresholds
	CanIncrease      bool
	BlockReasons     []string
	CreatedAt        time.Time
}

func (evidence PersistedEASRolloutMonitorEvidence) ApplyToDecisionEvidence(base EASRolloutEvidence) EASRolloutEvidence {
	base.MonitorEvidenceID = evidence.EvidenceID
	base.MetricsWindowStart = evidence.WindowStart.UTC()
	base.MetricsWindowEnd = evidence.WindowEnd.UTC()
	base.CrashFreeSessionsPercent = evidence.Metrics.CrashFreeSessionsPercent
	base.APIErrorRatePercent = evidence.Metrics.APIErrorRatePercent
	base.VersionPolicyErrorRatePercent = evidence.Metrics.VersionPolicyErrorRatePercent
	base.UpdateFailureRatePercent = evidence.Metrics.UpdateFailureRatePercent
	base.SupportSpikeCount = evidence.Metrics.SupportSpikeCount
	base.CanIncrease = evidence.CanIncrease
	return base
}

func easRolloutDecisionRequiresMonitorEvidence(decision EASRolloutDecisionKind) bool {
	return decision == EASRolloutDecisionIncreaseRollout || decision == EASRolloutDecisionMarkActive
}

func validatePersistedEASRolloutMonitorEvidence(record EASRolloutRecord, decision EASRolloutDecision, evidence PersistedEASRolloutMonitorEvidence, now time.Time) error {
	if evidence.EvidenceID == "" || evidence.EvidenceID != strings.TrimSpace(decision.Evidence.MonitorEvidenceID) {
		return ErrEASRolloutMissingEvidence
	}
	if evidence.RolloutID != record.RolloutID || evidence.RolloutID != decision.RolloutID ||
		evidence.App != record.App || evidence.Platform != record.Platform ||
		evidence.Channel != record.Channel || evidence.RuntimeVersion != record.RuntimeVersion {
		return ErrEASRolloutMissingEvidence
	}
	if evidence.EASUpdateGroupID == "" || evidence.EASUpdateGroupID != decision.EASUpdateGroupID {
		return ErrEASRolloutMissingEvidence
	}
	if record.EASUpdateGroupID != "" && evidence.EASUpdateGroupID != record.EASUpdateGroupID {
		return ErrEASRolloutMissingEvidence
	}
	if evidence.WindowStart.IsZero() || evidence.WindowEnd.IsZero() || !evidence.WindowEnd.After(evidence.WindowStart) {
		return ErrEASRolloutMissingEvidence
	}
	now = now.UTC()
	if evidence.WindowEnd.After(now) || now.Sub(evidence.WindowEnd) > easRolloutMonitorEvidenceFreshness {
		return ErrEASRolloutMissingEvidence
	}
	if !evidence.CanIncrease || !persistedEASRolloutMonitorMetricsPassReleaseThresholds(evidence) {
		return ErrEASRolloutMissingEvidence
	}
	return nil
}

func persistedEASRolloutMonitorMetricsPassReleaseThresholds(evidence PersistedEASRolloutMonitorEvidence) bool {
	return evidence.Metrics.CrashFreeSessionsPercent >= easRolloutMinimumCrashFreeSessionsPercent &&
		evidence.Metrics.APIErrorRatePercent <= easRolloutMaximumAPIErrorRatePercent &&
		evidence.Metrics.VersionPolicyErrorRatePercent <= easRolloutMaximumVersionPolicyErrorRate &&
		evidence.Metrics.UpdateFailureRatePercent <= easRolloutMaximumUpdateFailureRatePercent &&
		evidence.Metrics.SupportSpikeCount <= easRolloutMaximumSupportSpikeCount
}

func ValidateEASRolloutDecision(record EASRolloutRecord, decision EASRolloutDecision) error {
	if decision.DecisionID == "" || decision.RolloutID == "" || decision.RolloutID != record.RolloutID ||
		decision.Reason == "" || decision.IdempotencyRecordScope == "" || decision.IdempotencyRecordRefHash == "" ||
		decision.EASUpdateGroupID == "" || decision.AuditEventID == "" {
		return fmt.Errorf("%w: missing identifier, idempotency, EAS update, audit, or reason", ErrInvalidEASRolloutDecision)
	}
	if decision.ApprovedByActorID == "" {
		return ErrEASRolloutMissingApproval
	}
	if decision.FromState != record.CurrentState {
		return fmt.Errorf("%w: from_state %s does not match current state %s", ErrInvalidEASRolloutTransition, decision.FromState, record.CurrentState)
	}
	if decision.FromPercentage != nil && *decision.FromPercentage != record.CurrentPercentage {
		return fmt.Errorf("%w: from_percentage %d does not match current percentage %d", ErrInvalidEASRolloutDecision, *decision.FromPercentage, record.CurrentPercentage)
	}
	if !easRolloutTransitionAllowed(decision.Decision, decision.FromState, decision.ToState) {
		return fmt.Errorf("%w: %s %s -> %s", ErrInvalidEASRolloutTransition, decision.Decision, decision.FromState, decision.ToState)
	}
	if err := validateEASRolloutPercentages(decision); err != nil {
		return err
	}
	if err := validateEASRolloutEvidence(record, decision); err != nil {
		return err
	}
	return nil
}

func easRolloutTransitionAllowed(decision EASRolloutDecisionKind, from, to EASRolloutState) bool {
	switch decision {
	case EASRolloutDecisionPublishStaging:
		return from == EASRolloutStatePlanned && to == EASRolloutStateStagingPublished
	case EASRolloutDecisionStartProduction:
		return from == EASRolloutStateStagingPublished && to == EASRolloutStateProductionStarted
	case EASRolloutDecisionIncreaseRollout:
		return (from == EASRolloutStateProductionStarted || from == EASRolloutStateProductionIncreased) && to == EASRolloutStateProductionIncreased
	case EASRolloutDecisionFreezeRollout:
		return (from == EASRolloutStateProductionStarted || from == EASRolloutStateProductionIncreased) && to == EASRolloutStateFrozen
	case EASRolloutDecisionRevertUpdate:
		return (from == EASRolloutStateProductionStarted || from == EASRolloutStateProductionIncreased || from == EASRolloutStateFrozen) && to == EASRolloutStateReverted
	case EASRolloutDecisionRepublishPrevious:
		return from == EASRolloutStateReverted && to == EASRolloutStateProductionStarted
	case EASRolloutDecisionMarkActive:
		return from == EASRolloutStateProductionIncreased && to == EASRolloutStateProductionActive
	case EASRolloutDecisionRollbackBinary:
		return from == EASRolloutStateProductionActive && to == EASRolloutStateRolledBack
	default:
		return false
	}
}

func validateEASRolloutPercentages(decision EASRolloutDecision) error {
	if decision.Decision == EASRolloutDecisionPublishStaging {
		return nil
	}
	if decision.FromPercentage == nil || decision.ToPercentage == nil {
		return fmt.Errorf("%w: production decisions require from_percentage and to_percentage", ErrInvalidEASRolloutDecision)
	}
	from, to := *decision.FromPercentage, *decision.ToPercentage
	if from < 0 || from > 100 || to < 0 || to > 100 {
		return fmt.Errorf("%w: rollout percentage out of range", ErrInvalidEASRolloutDecision)
	}
	switch decision.Decision {
	case EASRolloutDecisionStartProduction, EASRolloutDecisionIncreaseRollout:
		if to <= from {
			return fmt.Errorf("%w: rollout percentage must increase", ErrInvalidEASRolloutDecision)
		}
	case EASRolloutDecisionFreezeRollout, EASRolloutDecisionRevertUpdate, EASRolloutDecisionRepublishPrevious:
		if to != from {
			return fmt.Errorf("%w: freeze/revert/republish must preserve current percentage", ErrInvalidEASRolloutDecision)
		}
	case EASRolloutDecisionMarkActive:
		if from != 100 || to != 100 {
			return fmt.Errorf("%w: production activation requires 100 percent", ErrInvalidEASRolloutDecision)
		}
	case EASRolloutDecisionRollbackBinary:
		if to != 0 {
			return fmt.Errorf("%w: binary rollback must end at 0 percent active rollout", ErrInvalidEASRolloutDecision)
		}
	}
	return nil
}

func validateEASRolloutEvidence(record EASRolloutRecord, decision EASRolloutDecision) error {
	evidence := decision.Evidence
	if evidence.EASArtifactURL == "" || evidence.SupportNote == "" {
		return ErrEASRolloutMissingEvidence
	}
	if evidence.MetricsWindowStart.IsZero() || evidence.MetricsWindowEnd.IsZero() || !evidence.MetricsWindowEnd.After(evidence.MetricsWindowStart) {
		return ErrEASRolloutMissingEvidence
	}
	if decision.Decision == EASRolloutDecisionStartProduction {
		if evidence.StagingSmokeID == "" || evidence.StagingRuntimeVersion == "" || evidence.ProductionRuntimeVersion == "" {
			return ErrEASRolloutMissingEvidence
		}
		if evidence.StagingRuntimeVersion != record.RuntimeVersion || evidence.ProductionRuntimeVersion != record.RuntimeVersion {
			return ErrEASRolloutMissingEvidence
		}
	}
	if easRolloutDecisionRequiresMonitorEvidence(decision.Decision) {
		if evidence.MonitorEvidenceID == "" || evidence.CrashFreeSessionsPercent <= 0 || !evidence.CanIncrease {
			return ErrEASRolloutMissingEvidence
		}
		if !easRolloutMetricsPassReleaseThresholds(evidence) {
			return ErrEASRolloutMissingEvidence
		}
	}
	if decision.Decision == EASRolloutDecisionRevertUpdate ||
		decision.Decision == EASRolloutDecisionRepublishPrevious ||
		decision.Decision == EASRolloutDecisionRollbackBinary {
		if decision.RollbackArtifactID == "" || evidence.RollbackArtifactURL == "" {
			return ErrEASRolloutMissingEvidence
		}
	}
	return nil
}

func easRolloutMetricsPassReleaseThresholds(evidence EASRolloutEvidence) bool {
	return evidence.CrashFreeSessionsPercent >= easRolloutMinimumCrashFreeSessionsPercent &&
		evidence.APIErrorRatePercent <= easRolloutMaximumAPIErrorRatePercent &&
		evidence.VersionPolicyErrorRatePercent <= easRolloutMaximumVersionPolicyErrorRate &&
		evidence.UpdateFailureRatePercent <= easRolloutMaximumUpdateFailureRatePercent &&
		evidence.SupportSpikeCount <= easRolloutMaximumSupportSpikeCount
}

type EASUpdateChangeSet struct {
	JavaScriptChanged         bool
	AssetsChanged             bool
	NativeDependencyChanged   bool
	NativeConfigChanged       bool
	PermissionChanged         bool
	EntitlementChanged        bool
	ConfigPluginChanged       bool
	CustomNativeModuleChanged bool
	ExpoSDKChanged            bool
}

func (changes EASUpdateChangeSet) RequiresNativeBuild() bool {
	return changes.NativeDependencyChanged ||
		changes.NativeConfigChanged ||
		changes.PermissionChanged ||
		changes.EntitlementChanged ||
		changes.ConfigPluginChanged ||
		changes.CustomNativeModuleChanged ||
		changes.ExpoSDKChanged
}
