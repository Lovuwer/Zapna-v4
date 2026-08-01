package mapping

import (
	"context"
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"
)

const MappingDecisionIdempotencyScope = "v2-035.mapping.suggestion.decision.v1"

type Decision string

const (
	DecisionAccept Decision = "accept"
	DecisionEdit   Decision = "edit"
	DecisionReject Decision = "reject"
)

func (decision Decision) reviewState() (ReviewState, bool) {
	switch decision {
	case DecisionAccept:
		return ReviewStateAccepted, true
	case DecisionEdit:
		return ReviewStateEdited, true
	case DecisionReject:
		return ReviewStateRejected, true
	default:
		return "", false
	}
}

type DecisionCommand struct {
	Context         RequestContext
	SuggestionID    string
	ExpectedVersion int64
	IdempotencyKey  string
	Decision        Decision
	EditedValue     string
	SuggestionType  SuggestionType
}

type DecisionPersistenceRequest struct {
	Context         RequestContext
	SuggestionID    string
	ExpectedVersion int64
	IdempotencyKey  string
	RequestHash     string
	ReviewState     ReviewState
	EditedValue     string
	Now             time.Time
}

type DecisionResult struct {
	Suggestion StoredSuggestion
	Replayed   bool
}

type DecisionPersistence interface {
	Decide(context.Context, DecisionPersistenceRequest) (DecisionResult, error)
}

type DecisionSuggestionTypeReader interface {
	SuggestionType(context.Context, RequestContext, string) (SuggestionType, error)
}

type ReviewServiceConfig struct {
	Store                DecisionPersistence
	SuggestionTypeReader DecisionSuggestionTypeReader
	Now                  func() time.Time
}

type ReviewService struct {
	config ReviewServiceConfig
}

func NewReviewService(config ReviewServiceConfig) *ReviewService {
	if config.SuggestionTypeReader == nil {
		if reader, ok := config.Store.(DecisionSuggestionTypeReader); ok {
			config.SuggestionTypeReader = reader
		}
	}
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	return &ReviewService{config: config}
}

func (service *ReviewService) Decide(
	ctx context.Context,
	command DecisionCommand,
) (DecisionResult, error) {
	if service == nil || service.config.Store == nil ||
		!command.Context.valid() ||
		!canonicalMappingUUID(command.SuggestionID) ||
		command.ExpectedVersion < 1 ||
		!validOpaqueMappingKey(command.IdempotencyKey) {
		return DecisionResult{}, ErrMappingRequest
	}
	state, ok := command.Decision.reviewState()
	if !ok {
		return DecisionResult{}, ErrMappingRequest
	}
	switch command.Decision {
	case DecisionEdit:
		if service.config.SuggestionTypeReader != nil {
			storedType, err := service.config.SuggestionTypeReader.SuggestionType(
				ctx, command.Context, command.SuggestionID,
			)
			if err != nil {
				return DecisionResult{}, err
			}
			if command.SuggestionType != "" && command.SuggestionType != storedType {
				return DecisionResult{}, ErrMappingRequest
			}
			command.SuggestionType = storedType
		}
		if command.SuggestionType != SuggestionTypeDisplayName &&
			command.SuggestionType != SuggestionTypeCategory &&
			command.SuggestionType != SuggestionTypePackUOM {
			return DecisionResult{}, ErrMappingRequest
		}
		if command.EditedValue == "" ||
			command.EditedValue != strings.TrimSpace(command.EditedValue) ||
			len(command.EditedValue) > 512 ||
			!utf8.ValidString(command.EditedValue) {
			return DecisionResult{}, ErrMappingRequest
		}
	default:
		if command.EditedValue != "" {
			return DecisionResult{}, ErrMappingRequest
		}
	}
	now := service.config.Now().UTC()
	if now.IsZero() {
		return DecisionResult{}, ErrMappingConfiguration
	}
	return service.config.Store.Decide(ctx, DecisionPersistenceRequest{
		Context:         command.Context,
		SuggestionID:    command.SuggestionID,
		ExpectedVersion: command.ExpectedVersion,
		IdempotencyKey:  command.IdempotencyKey,
		RequestHash:     decisionRequestHash(command),
		ReviewState:     state,
		EditedValue:     command.EditedValue,
		Now:             now,
	})
}

func decisionRequestHash(command DecisionCommand) string {
	encoded, _ := json.Marshal(struct {
		TenantID        string   `json:"tenant_id"`
		StoreID         string   `json:"store_id"`
		OutletID        string   `json:"outlet_id"`
		ActorID         string   `json:"actor_id"`
		SuggestionID    string   `json:"suggestion_id"`
		ExpectedVersion int64    `json:"expected_version"`
		Decision        Decision `json:"decision"`
		EditedValue     string   `json:"edited_value,omitempty"`
	}{
		TenantID:        command.Context.Scope.TenantID,
		StoreID:         command.Context.Scope.StoreID,
		OutletID:        command.Context.Scope.OutletID,
		ActorID:         command.Context.ActorID,
		SuggestionID:    command.SuggestionID,
		ExpectedVersion: command.ExpectedVersion,
		Decision:        command.Decision,
		EditedValue:     command.EditedValue,
	})
	return mappingDigest("mapping-suggestion-decision-v1", encoded)
}
