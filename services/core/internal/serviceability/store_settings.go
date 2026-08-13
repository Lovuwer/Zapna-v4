package serviceability

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

const (
	readStoreSettingsCapability   = "commercial.configuration.read"
	updateStoreSettingsCapability = "operator.owner"
	updateStoreSettingsScope      = "operator.store_settings.update.v1"
	updateStoreSettingsOperation  = "updateOperatorStoreSettings"
	storeSettingsPath             = "/v1/operator/store-settings"
)

var (
	ErrStoreSettingsUnready = errors.New("store_settings.scope_unready")
	indianSupportPhone      = regexp.MustCompile(`^\+91[6-9][0-9]{9}$`)
	localTimeMinute         = regexp.MustCompile(`^(?:[01][0-9]|2[0-3]):[0-5][0-9]$`)
)

type UpdateStoreSettingsCommand struct {
	ExpectedVersion  int64  `json:"expected_version"`
	LegalName        string `json:"legal_name"`
	SupportPhoneE164 string `json:"support_phone_e164"`
	AddressLine1     string `json:"address_line_1"`
	AddressLine2     string `json:"address_line_2,omitempty"`
	City             string `json:"city"`
	State            string `json:"state"`
	PostalCode       string `json:"postal_code"`
	TimeZone         string `json:"time_zone"`
	OpensAtLocal     string `json:"opens_at_local"`
	ClosesAtLocal    string `json:"closes_at_local"`
	IdempotencyKey   string `json:"-"`
	RequestID        string `json:"-"`
}

type StoreSettingsSnapshot struct {
	StoreID          string `json:"store_id"`
	OutletID         string `json:"outlet_id"`
	Configured       bool   `json:"configured"`
	Version          int64  `json:"version"`
	LegalName        string `json:"legal_name,omitempty"`
	SupportPhoneE164 string `json:"support_phone_e164,omitempty"`
	AddressLine1     string `json:"address_line_1,omitempty"`
	AddressLine2     string `json:"address_line_2,omitempty"`
	City             string `json:"city,omitempty"`
	State            string `json:"state,omitempty"`
	PostalCode       string `json:"postal_code,omitempty"`
	TimeZone         string `json:"time_zone,omitempty"`
	OpensAtLocal     string `json:"opens_at_local,omitempty"`
	ClosesAtLocal    string `json:"closes_at_local,omitempty"`
	Replayed         bool   `json:"-"`
}

type StoreSettingsRepository interface {
	ReadStoreSettings(context.Context, db.Tx, Authorization) (StoreSettingsSnapshot, error)
	UpdateStoreSettings(context.Context, db.Tx, Authorization, UpdateStoreSettingsCommand) (StoreSettingsSnapshot, error)
}

type StoreSettingsService struct {
	database    db.Beginner
	idempotency idempotencyStore
	audit       audit.TxWriter
	repository  StoreSettingsRepository
}

func NewStoreSettingsService(
	database db.Beginner,
	idempotencyStore idempotencyStore,
	auditWriter audit.TxWriter,
	repository StoreSettingsRepository,
) *StoreSettingsService {
	return &StoreSettingsService{
		database: database, idempotency: idempotencyStore,
		audit: auditWriter, repository: repository,
	}
}

func (service *StoreSettingsService) Read(
	ctx context.Context,
	authorization Authorization,
	requestID string,
) (StoreSettingsSnapshot, error) {
	requestID = strings.TrimSpace(requestID)
	if err := validateStoreSettingsRead(authorization, requestID); err != nil {
		return StoreSettingsSnapshot{}, err
	}
	if service == nil || service.database == nil || service.audit == nil || service.repository == nil {
		return StoreSettingsSnapshot{}, ErrUnavailable
	}
	var result StoreSettingsSnapshot
	err := db.WithTenant(ctx, service.database, db.TenantContext{
		TenantID: authorization.TenantID, RequestID: requestID, ActorID: authorization.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var err error
		result, err = service.repository.ReadStoreSettings(ctx, tx, authorization)
		if err != nil {
			return err
		}
		if !validStoreSettingsSnapshot(result) {
			return ErrUnavailable
		}
		return audit.RequiredWriteTx(ctx, service.audit, tx, audit.Entry{
			TenantID: authorization.TenantID, RequestID: requestID,
			ActorType: authorization.ActorType, ActorID: authorization.ActorID,
			Capability: authorization.Capability, Action: "operator.store_settings.read",
			TargetType: "phase1_store_settings", TargetID: result.OutletID,
			Decision: "allow", Reason: "authenticated_scope_read",
			SafeDiff: map[string]any{
				"configured": result.Configured,
				"version":    result.Version,
			},
			RetentionClass: audit.RetentionClassOperationalAudit,
			CreatedAt:      time.Now().UTC(), OperationID: "readOperatorStoreSettings",
			HighRiskAbortable: true,
		})
	})
	if err != nil {
		if errors.Is(err, ErrStoreSettingsUnready) {
			return StoreSettingsSnapshot{}, err
		}
		return StoreSettingsSnapshot{}, ErrUnavailable
	}
	return result, nil
}

func (service *StoreSettingsService) Update(
	ctx context.Context,
	authorization Authorization,
	command UpdateStoreSettingsCommand,
) (StoreSettingsSnapshot, error) {
	command = normalizeStoreSettingsCommand(command)
	if err := validateStoreSettingsCommand(authorization, command); err != nil {
		return StoreSettingsSnapshot{}, err
	}
	if service == nil || service.database == nil || service.idempotency == nil ||
		service.audit == nil || service.repository == nil {
		return StoreSettingsSnapshot{}, ErrUnavailable
	}
	body, err := json.Marshal(command)
	if err != nil {
		return StoreSettingsSnapshot{}, ErrUnavailable
	}
	requestHash, err := idempotency.CanonicalRequestHash(idempotency.HashInput{
		Method: http.MethodPut, Path: storeSettingsPath, Body: body,
		ActorID: authorization.ActorID, ActorType: authorization.ActorType,
		TenantID: authorization.TenantID, OperationID: updateStoreSettingsOperation,
		Scope: updateStoreSettingsScope, RequestID: command.RequestID,
	})
	if err != nil {
		return StoreSettingsSnapshot{}, ErrUnavailable
	}

	var result StoreSettingsSnapshot
	var committedOutcome error
	err = db.WithTenant(ctx, service.database, db.TenantContext{
		TenantID: authorization.TenantID, RequestID: command.RequestID, ActorID: authorization.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		begin, err := service.idempotency.BeginTx(ctx, tx, idempotency.Record{
			TenantID: authorization.TenantID, Scope: updateStoreSettingsScope,
			Key: command.IdempotencyKey, RequestHash: requestHash,
			ActorType: authorization.ActorType, ActorID: authorization.ActorID,
			RequestID: command.RequestID,
		})
		if err != nil {
			return ErrUnavailable
		}
		switch begin.Outcome {
		case idempotency.BeginKeyReuse:
			committedOutcome = ErrKeyReuse
			return service.writeStoreSettingsAudit(ctx, tx, authorization, command, result, "deny", "key_reuse")
		case idempotency.BeginInProgress:
			committedOutcome = ErrRequestInProgress
			return service.writeStoreSettingsAudit(ctx, tx, authorization, command, result, "deny", "in_progress")
		case idempotency.BeginReplay, idempotency.BeginTerminalReplay:
			stored, err := service.idempotency.LoadStoredReplayTx(
				ctx, tx, authorization.TenantID, updateStoreSettingsScope,
				command.IdempotencyKey, requestHash,
			)
			if err != nil || stored.ResponseStatus != http.StatusOK ||
				json.Unmarshal(stored.ResponseBody, &result) != nil ||
				!validStoreSettingsSnapshot(result) || !result.Configured {
				return ErrUnavailable
			}
			result.Replayed = true
			return service.writeStoreSettingsAudit(ctx, tx, authorization, command, result, "replay", "replay")
		case idempotency.BeginStarted:
			result, err = service.repository.UpdateStoreSettings(ctx, tx, authorization, command)
			if err != nil {
				return err
			}
			if !validStoreSettingsSnapshot(result) || !result.Configured {
				return ErrUnavailable
			}
			if err := service.writeStoreSettingsAudit(ctx, tx, authorization, command, result, "allow", "configured"); err != nil {
				return err
			}
			response, err := json.Marshal(result)
			if err != nil {
				return ErrUnavailable
			}
			return service.idempotency.CompleteStoredResponseTx(ctx, tx, idempotency.StoredResponseCompletion{
				TenantID: authorization.TenantID, Scope: updateStoreSettingsScope,
				Key: command.IdempotencyKey, RequestHash: requestHash,
				AttemptID: begin.Record.RequestID, ResponseStatus: http.StatusOK,
				ResponseBody: response,
			})
		default:
			return ErrUnavailable
		}
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrVersionConflict), errors.Is(err, ErrStoreSettingsUnready):
			return StoreSettingsSnapshot{}, err
		default:
			return StoreSettingsSnapshot{}, ErrUnavailable
		}
	}
	return result, committedOutcome
}

func normalizeStoreSettingsCommand(command UpdateStoreSettingsCommand) UpdateStoreSettingsCommand {
	command.LegalName = strings.TrimSpace(command.LegalName)
	command.SupportPhoneE164 = strings.TrimSpace(command.SupportPhoneE164)
	command.AddressLine1 = strings.TrimSpace(command.AddressLine1)
	command.AddressLine2 = strings.TrimSpace(command.AddressLine2)
	command.City = strings.TrimSpace(command.City)
	command.State = strings.TrimSpace(command.State)
	command.PostalCode = strings.TrimSpace(command.PostalCode)
	command.TimeZone = strings.TrimSpace(command.TimeZone)
	command.OpensAtLocal = strings.TrimSpace(command.OpensAtLocal)
	command.ClosesAtLocal = strings.TrimSpace(command.ClosesAtLocal)
	command.IdempotencyKey = strings.TrimSpace(command.IdempotencyKey)
	command.RequestID = strings.TrimSpace(command.RequestID)
	return command
}

func validateStoreSettingsRead(authorization Authorization, requestID string) error {
	if !canonicalRequestIdentities(authorization, requestID) {
		return ErrInvalidRequest
	}
	if authorization.ActorType != "tenant_member" || authorization.Capability != readStoreSettingsCapability {
		return ErrUnauthorized
	}
	return nil
}

func validateStoreSettingsCommand(authorization Authorization, command UpdateStoreSettingsCommand) error {
	command = normalizeStoreSettingsCommand(command)
	if !canonicalRequestIdentities(authorization, command.RequestID) {
		return ErrInvalidRequest
	}
	if authorization.ActorType != "tenant_member" || authorization.Capability != updateStoreSettingsCapability {
		return ErrUnauthorized
	}
	if command.ExpectedVersion < 0 ||
		len(command.LegalName) < 1 || len(command.LegalName) > 160 ||
		!indianSupportPhone.MatchString(command.SupportPhoneE164) ||
		len(command.AddressLine1) < 1 || len(command.AddressLine1) > 180 ||
		len(command.AddressLine2) > 180 ||
		len(command.City) < 1 || len(command.City) > 100 ||
		len(command.State) < 1 || len(command.State) > 100 ||
		len(command.PostalCode) != 6 ||
		command.TimeZone != "Asia/Kolkata" ||
		!localTimeMinute.MatchString(command.OpensAtLocal) ||
		!localTimeMinute.MatchString(command.ClosesAtLocal) ||
		command.OpensAtLocal == command.ClosesAtLocal ||
		idempotency.ValidateKey(command.IdempotencyKey) != nil {
		return ErrInvalidRequest
	}
	for _, digit := range command.PostalCode {
		if digit < '0' || digit > '9' {
			return ErrInvalidRequest
		}
	}
	return nil
}

func canonicalRequestIdentities(authorization Authorization, requestID string) bool {
	for _, value := range []string{authorization.TenantID, authorization.ActorID, requestID} {
		parsed, err := uuid.Parse(value)
		if err != nil || parsed == uuid.Nil || parsed.String() != value {
			return false
		}
	}
	return true
}

func validStoreSettingsSnapshot(snapshot StoreSettingsSnapshot) bool {
	if uuid.Validate(snapshot.StoreID) != nil || uuid.Validate(snapshot.OutletID) != nil ||
		snapshot.Version < 0 {
		return false
	}
	if !snapshot.Configured {
		return snapshot.Version == 0
	}
	return validateStoreSettingsCommand(Authorization{
		TenantID:  "10000000-0000-4000-8000-000000000001",
		ActorID:   "10000000-0000-4000-8000-000000000002",
		ActorType: "tenant_member", Capability: updateStoreSettingsCapability,
	}, UpdateStoreSettingsCommand{
		ExpectedVersion: snapshot.Version - 1,
		LegalName:       snapshot.LegalName, SupportPhoneE164: snapshot.SupportPhoneE164,
		AddressLine1: snapshot.AddressLine1, AddressLine2: snapshot.AddressLine2,
		City: snapshot.City, State: snapshot.State, PostalCode: snapshot.PostalCode,
		TimeZone: snapshot.TimeZone, OpensAtLocal: snapshot.OpensAtLocal,
		ClosesAtLocal:  snapshot.ClosesAtLocal,
		IdempotencyKey: "snapshot-validation", RequestID: "10000000-0000-4000-8000-000000000003",
	}) == nil
}

func (service *StoreSettingsService) writeStoreSettingsAudit(
	ctx context.Context,
	tx db.Tx,
	authorization Authorization,
	command UpdateStoreSettingsCommand,
	settings StoreSettingsSnapshot,
	decision string,
	outcome string,
) error {
	return audit.RequiredWriteTx(ctx, service.audit, tx, audit.Entry{
		TenantID: authorization.TenantID, RequestID: command.RequestID,
		ActorType: authorization.ActorType, ActorID: authorization.ActorID,
		Capability: authorization.Capability, Action: "operator.store_settings.update",
		TargetType: "phase1_store_settings", TargetID: settings.OutletID,
		Decision: decision, Reason: outcome,
		IdempotencyScope: updateStoreSettingsScope,
		IdempotencyKey:   audit.SafeIdempotencyReference(command.IdempotencyKey),
		SafeNew: map[string]any{
			"outcome": outcome,
			"version": settings.Version,
		},
		RetentionClass: audit.RetentionClassOperationalAudit,
		CreatedAt:      time.Now().UTC(), OperationID: updateStoreSettingsOperation,
		HighRiskAbortable: true,
	})
}
