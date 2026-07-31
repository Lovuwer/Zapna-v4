package mapping

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/actorref"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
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
		validMappingActorRef(request.ActorID) &&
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
		!validMappingActorRef(run.CreatedByActorID) ||
		run.SampleHash == "" || run.InputSnapshotHash == "" ||
		run.DeterministicRulesVersion != DeterministicRulesVersionV1 ||
		run.ResponseSchemaVersion != ResponseSchemaVersionV1 ||
		!run.ProviderKey.Valid() || !providerOutcomeValid(run.ProviderOutcome) ||
		!run.State.Valid() || run.StateVersion < 1 ||
		run.CreatedAt.IsZero() || run.UpdatedAt.IsZero() {
		return false
	}
	if run.ProviderKey == ProviderNone {
		if run.ModelID != "" {
			return false
		}
	} else if !validMappingModel(run.ModelID) {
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
	return (ProviderClaimRequest{
		MappingRunID:   job.MappingRunID,
		RequestRef:     job.RequestRef,
		IdempotencyRef: job.IdempotencyRef,
	}).matches(job.MappingRunID)
}

type ProviderClaimRequest struct {
	MappingRunID        string
	RequestRef          string
	IdempotencyRef      string
	ExpectedProviderKey ProviderKey
	Now                 time.Time
	Lease               time.Duration
}

func (request ProviderClaimRequest) matches(mappingRunID string) bool {
	return canonicalMappingUUID(mappingRunID) &&
		request.MappingRunID == mappingRunID &&
		request.RequestRef == "mapping_run:"+mappingRunID &&
		request.IdempotencyRef == mappingDigest("mapping-provider-job-v1", []byte(mappingRunID))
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
	actorType, _ := mappingActorType(command.Context.ActorID)
	encoded, _ := json.Marshal(struct {
		TenantID   string  `json:"tenant_id"`
		StoreID    string  `json:"store_id"`
		OutletID   string  `json:"outlet_id"`
		ActorType  string  `json:"actor_type"`
		ActorID    string  `json:"actor_id"`
		ParseRunID string  `json:"parse_run_id"`
		Mode       RunMode `json:"mode"`
	}{
		TenantID:   command.Context.Scope.TenantID,
		StoreID:    command.Context.Scope.StoreID,
		OutletID:   command.Context.Scope.OutletID,
		ActorType:  actorType,
		ActorID:    command.Context.ActorID,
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
	seen := make(map[string]struct{}, len(ordered))
	for _, suggestion := range ordered {
		if err := ValidateSuggestion(suggestion); err != nil {
			return "", err
		}
		identity := suggestionIdentityKey(suggestion)
		if _, duplicate := seen[identity]; duplicate {
			return "", ErrInvalidSuggestion
		}
		seen[identity] = struct{}{}
	}
	slices.SortFunc(ordered, func(left, right Suggestion) int {
		return strings.Compare(suggestionSortKey(left), suggestionSortKey(right))
	})
	encoded, err := json.Marshal(ordered)
	if err != nil {
		return "", err
	}
	return mappingDigest("mapping-provider-result-v1", encoded), nil
}

func providerResultHashForSample(
	sample importparser.ParseRunSample,
	suggestions []Suggestion,
) (string, error) {
	input, err := newProviderInput(sample, TargetFields())
	if err != nil {
		return "", ErrInvalidSuggestion
	}
	columnRefs := make(map[string]struct{}, len(input.columns))
	for _, column := range input.columns {
		columnRefs[column.SourceRef] = struct{}{}
	}
	for _, suggestion := range suggestions {
		if suggestion.ImportKind != input.importKind ||
			!providerSuggestionAllowed(
				structuredSuggestion{
					Type:           suggestion.Type,
					SourceRef:      suggestion.SourceRef,
					Target:         suggestion.Target,
					SuggestedValue: suggestion.SuggestedValue,
					Confidence:     suggestion.Confidence,
					ReasonCode:     suggestion.ReasonCode,
				},
				input,
				columnRefs,
			) {
			return "", ErrInvalidSuggestion
		}
	}
	return providerResultHash(suggestions)
}

func suggestionKey(providerKey ProviderKey, suggestion Suggestion) string {
	encoded, _ := json.Marshal(struct {
		ProviderKey ProviderKey `json:"provider_key"`
		Suggestion  Suggestion  `json:"suggestion"`
	}{providerKey, suggestion})
	return mappingDigest("mapping-suggestion-v1", encoded)
}

func suggestionIdentityKey(suggestion Suggestion) string {
	return fmt.Sprintf(
		"%s\x00%s\x00%s",
		suggestion.SourceRef,
		suggestion.Type,
		suggestion.Target,
	)
}

func suggestionSortKey(suggestion Suggestion) string {
	return fmt.Sprintf(
		"%s\x00%s\x00%s\x00%s\x00%03d\x00%s",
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
	_, _ = hash.Write([]byte(domain))
	_, _ = hash.Write([]byte{0})
	_, _ = hash.Write(value)
	return "sha256:" + hex.EncodeToString(hash.Sum(nil))
}

func providerOutcomeValid(outcome ProviderOutcome) bool {
	return slices.Contains([]ProviderOutcome{
		ProviderOutcomeNotRequested,
		ProviderOutcomeSuggested,
		ProviderOutcomeUnavailable,
		ProviderOutcomeRejected,
		ProviderOutcomeTimedOut,
	}, outcome)
}

func canonicalMappingUUID(value string) bool {
	parsed, err := uuid.Parse(value)
	return err == nil && parsed.String() == value
}

// mappingActorType reuses actorref as the identity-shape authority, narrows its
// namespaced form to the principals V2-035 permits, and classifies provenance.
// Hash references are evidence identifiers, not principals.
func mappingActorType(value string) (string, bool) {
	if parsed, err := uuid.Parse(value); err == nil && parsed.String() == value {
		if parsed.Version() >= 1 && parsed.Version() <= 5 &&
			parsed.Variant() == uuid.RFC4122 {
			return "operator", true
		}
		return "", false
	}
	if !actorref.Valid(value) {
		return "", false
	}
	prefix, _, ok := strings.Cut(value, ":")
	if !ok {
		return "", false
	}
	switch prefix {
	case "service":
		return "service", true
	case "worker":
		return "worker", true
	case "owner", "manager", "operator",
		"tenant_member", "platform_member", "human":
		return "operator", true
	default:
		return "", false
	}
}

func validMappingActorRef(value string) bool {
	_, ok := mappingActorType(value)
	return ok
}

func validOpaqueMappingKey(value string) bool {
	return idempotency.ValidateKey(value) == nil
}

func validMappingModel(value string) bool {
	if len(value) < 1 || len(value) > 128 || value != strings.TrimSpace(value) {
		return false
	}
	for _, character := range []byte(value) {
		if character < 0x21 || character > 0x7e {
			return false
		}
	}
	return true
}

func mappingSourceRef(
	sourceRef string,
) (kind string, columnIndex int32, stagedRowID string, err error) {
	if value, ok := strings.CutPrefix(sourceRef, "column:"); ok {
		index, conversionErr := strconv.ParseInt(value, 10, 32)
		if conversionErr != nil || index < 1 ||
			strconv.FormatInt(index, 10) != value {
			return "", 0, "", ErrInvalidSuggestion
		}
		return "column", int32(index), "", nil
	}
	if value, ok := strings.CutPrefix(sourceRef, "row:"); ok &&
		canonicalMappingUUID(value) {
		return "staged_row", 0, value, nil
	}
	return "", 0, "", ErrInvalidSuggestion
}
