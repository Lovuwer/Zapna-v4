package mapping

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/importparser"
)

const (
	MappingCreateIdempotencyScope   = "v2-035.mapping.run.create.v1"
	MappingProviderIdempotencyScope = "v2-035.mapping.provider.v1"
	MappingWorkerActor              = "service:v2-035-mapping-worker"
)

var (
	ErrMappingConfiguration       = errors.New("mapping.configuration_invalid")
	ErrMappingRequest             = errors.New("mapping.request_invalid")
	ErrMappingNotFound            = errors.New("mapping.not_found")
	ErrMappingIdempotencyConflict = errors.New("mapping.idempotency_conflict")
	ErrMappingInProgress          = errors.New("mapping.in_progress")
	ErrMappingStaleVersion        = errors.New("mapping.stale_version")
	ErrMappingSnapshotDrift       = errors.New("mapping.snapshot_drift")
	ErrMappingSuggestionsDisabled = errors.New("mapping.suggestions_disabled")
	ErrMappingProviderDisabled    = errors.New("mapping.provider_disabled")
	ErrMappingEmergencyStop       = errors.New("mapping.emergency_stop")
)

type Scope struct {
	TenantID string
	StoreID  string
	OutletID string
}

func (scope Scope) valid() bool {
	return canonicalMappingUUID(scope.TenantID) &&
		canonicalMappingUUID(scope.StoreID) &&
		canonicalMappingUUID(scope.OutletID)
}

type RequestContext struct {
	Scope     Scope
	ActorID   string
	RequestID string
}

func (request RequestContext) valid() bool {
	return request.Scope.valid() &&
		canonicalMappingUUID(request.ActorID) &&
		canonicalMappingUUID(request.RequestID)
}

type RunMode string

const (
	RunModeDeterministicOnly   RunMode = "deterministic_only"
	RunModeProviderIfAvailable RunMode = "provider_if_available"
)

func (mode RunMode) valid() bool {
	return mode == RunModeDeterministicOnly || mode == RunModeProviderIfAvailable
}

type GuardKey string

const (
	GuardSuggestionsEnabled GuardKey = "mapping.suggestions.enabled"
	GuardGeminiEnabled      GuardKey = "mapping.gemini.enabled"
	GuardProfileActivation  GuardKey = "mapping.profile.activation.enabled"
	GuardEmergencyStop      GuardKey = "mapping.emergency_stop"
)

type GuardSnapshot map[GuardKey]bool

func (snapshot GuardSnapshot) allowsNewRun() error {
	if snapshot[GuardEmergencyStop] {
		return ErrMappingEmergencyStop
	}
	if !snapshot[GuardSuggestionsEnabled] {
		return ErrMappingSuggestionsDisabled
	}
	return nil
}

func (snapshot GuardSnapshot) allowsProvider(key ProviderKey) error {
	if snapshot[GuardEmergencyStop] {
		return ErrMappingEmergencyStop
	}
	if key == ProviderGemini && !snapshot[GuardGeminiEnabled] {
		return ErrMappingProviderDisabled
	}
	return nil
}

type MappingRun struct {
	Scope                     Scope
	MappingRunID              string
	ParseRunID                string
	ImportKind                importparser.ImportKind
	SampleHash                string
	InputSnapshotHash         string
	DeterministicRulesVersion string
	ProviderKey               ProviderKey
	ModelID                   string
	ResponseSchemaVersion     string
	ProviderOutcome           ProviderOutcome
	ProviderResultHash        string
	State                     RunState
	StateVersion              int64
	CreatedByActorID          string
	ProviderAttemptID         string
	ProviderLeaseExpiresAt    *time.Time
	CreatedAt                 time.Time
	UpdatedAt                 time.Time
}

func (run MappingRun) validIdentity() bool {
	if !run.Scope.valid() || !canonicalMappingUUID(run.MappingRunID) ||
		!canonicalMappingUUID(run.ParseRunID) ||
		!canonicalMappingUUID(run.CreatedByActorID) ||
		run.SampleHash == "" || run.InputSnapshotHash == "" ||
		run.DeterministicRulesVersion != DeterministicRulesVersionV1 ||
		run.ResponseSchemaVersion != ResponseSchemaVersionV1 ||
		!run.ProviderKey.Valid() || !run.State.Valid() || run.StateVersion < 1 {
		return false
	}
	_, err := RequirementsFor(run.ImportKind)
	return err == nil
}

type StoredSuggestion struct {
	Scope              Scope
	MappingRunID       string
	ParseRunID         string
	SuggestionID       string
	SuggestionKey      string
	ProviderKey        ProviderKey
	ProviderResultHash string
	Suggestion         Suggestion
	ReviewState        ReviewState
	ReviewedByActorID  string
	Version            int64
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type CreateRunCommand struct {
	Context        RequestContext
	ParseRunID     string
	IdempotencyKey string
	Mode           RunMode
}

func (command CreateRunCommand) valid() bool {
	return command.Context.valid() &&
		canonicalMappingUUID(command.ParseRunID) &&
		validOpaqueMappingKey(command.IdempotencyKey) &&
		command.Mode.valid()
}

type PreparedRun struct {
	Run         MappingRun
	Suggestions []StoredSuggestion
	ProviderJob *MappingProviderJob
}

type CreateRunPersistenceRequest struct {
	Context        RequestContext
	ParseRunID     string
	IdempotencyKey string
	RequestHash    string
	Now            time.Time
}

type CreateRunResult struct {
	Run      MappingRun
	Replayed bool
}

type MappingProviderJob struct {
	MappingRunID   string `json:"mapping_run_id"`
	RequestRef     string `json:"request_ref"`
	IdempotencyRef string `json:"idempotency_ref"`
}

func (job MappingProviderJob) valid() bool {
	return canonicalMappingUUID(job.MappingRunID) &&
		validOpaqueMappingKey(job.RequestRef) &&
		validOpaqueMappingKey(job.IdempotencyRef)
}

type ProviderClaimRequest struct {
	MappingRunID   string
	RequestRef     string
	IdempotencyRef string
	Now            time.Time
	Lease          time.Duration
}

type ProviderClaim struct {
	Run                  MappingRun
	Sample               importparser.ParseRunSample
	AttemptID            string
	IdempotencyAttemptID string
	IdempotencyKey       string
	RequestHash          string
	AlreadyCompleted     bool
}

type ProviderFinishRequest struct {
	Claim       ProviderClaim
	Suggestions []Suggestion
	ProviderErr error
	Now         time.Time
}

type RunPersistence interface {
	CreateRun(
		context.Context,
		CreateRunPersistenceRequest,
		func(importparser.ParseRunSample, GuardSnapshot) (PreparedRun, error),
	) (CreateRunResult, error)
	ClaimProvider(context.Context, ProviderClaimRequest) (ProviderClaim, error)
	FinishProvider(context.Context, ProviderFinishRequest) error
}

type MappingProviderEnqueuer interface {
	EnqueueMappingProviderTx(context.Context, coredb.Tx, MappingProviderJob) error
}

func createRunRequestHash(command CreateRunCommand) string {
	encoded, _ := json.Marshal(struct {
		TenantID   string  `json:"tenant_id"`
		StoreID    string  `json:"store_id"`
		OutletID   string  `json:"outlet_id"`
		ParseRunID string  `json:"parse_run_id"`
		Mode       RunMode `json:"mode"`
	}{
		TenantID:   command.Context.Scope.TenantID,
		StoreID:    command.Context.Scope.StoreID,
		OutletID:   command.Context.Scope.OutletID,
		ParseRunID: command.ParseRunID,
		Mode:       command.Mode,
	})
	return mappingDigest("mapping-run-create-v1", encoded)
}

func providerRequestHash(run MappingRun) string {
	encoded, _ := json.Marshal(struct {
		MappingRunID      string      `json:"mapping_run_id"`
		InputSnapshotHash string      `json:"input_snapshot_hash"`
		ProviderKey       ProviderKey `json:"provider_key"`
		ModelID           string      `json:"model_id"`
		SchemaVersion     string      `json:"schema_version"`
	}{
		MappingRunID:      run.MappingRunID,
		InputSnapshotHash: run.InputSnapshotHash,
		ProviderKey:       run.ProviderKey,
		ModelID:           run.ModelID,
		SchemaVersion:     run.ResponseSchemaVersion,
	})
	return mappingDigest("mapping-provider-request-v1", encoded)
}

func providerResultHash(suggestions []Suggestion) (string, error) {
	ordered := append([]Suggestion(nil), suggestions...)
	for _, suggestion := range ordered {
		if err := ValidateSuggestion(suggestion); err != nil {
			return "", err
		}
	}
	slices.SortFunc(ordered, func(left, right Suggestion) int {
		leftKey := suggestionSortKey(left)
		rightKey := suggestionSortKey(right)
		return strings.Compare(leftKey, rightKey)
	})
	encoded, err := json.Marshal(ordered)
	if err != nil {
		return "", err
	}
	return mappingDigest("mapping-provider-result-v1", encoded), nil
}

func suggestionKey(providerKey ProviderKey, suggestion Suggestion) string {
	encoded, _ := json.Marshal(struct {
		ProviderKey ProviderKey `json:"provider_key"`
		Suggestion  Suggestion  `json:"suggestion"`
	}{providerKey, suggestion})
	return mappingDigest("mapping-suggestion-v1", encoded)
}

func suggestionSortKey(suggestion Suggestion) string {
	return fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%03d\x00%s",
		suggestion.SourceRef,
		suggestion.Type,
		suggestion.Target,
		suggestion.SuggestedValue,
		suggestion.Confidence,
		suggestion.ReasonCode,
	)
}

func mappingDigest(domain string, value []byte) string {
	hash := sha256.New()
	hash.Write([]byte(domain))
	hash.Write([]byte{0})
	hash.Write(value)
	return "sha256:" + hex.EncodeToString(hash.Sum(nil))
}

func canonicalMappingUUID(value string) bool {
	parsed, err := uuid.Parse(value)
	return err == nil && parsed.String() == value
}

func validOpaqueMappingKey(value string) bool {
	return value != "" && len(value) <= 256 &&
		value == strings.TrimSpace(value) &&
		strings.IndexFunc(value, func(character rune) bool {
			return character < 0x20 || character == 0x7f
		}) < 0
}
