package serviceability

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

const (
	confirmAddressCapability     = "customer.address.write"
	confirmAddressScope          = "customer.address.confirm.v1"
	confirmAddressOperation      = "confirmCustomerAddress"
	confirmAddressPath           = "/v1/customer/addresses/confirm"
	readSelectedAddressOperation = "readSelectedCustomerAddress"
	readSelectedAddressPath      = "/v1/customer/addresses/selected"

	configurePolicyCapability = "operator.owner"
	configurePolicyScope      = "operator.serviceability.policy.configure.v1"
	configurePolicyOperation  = "configureOutletServiceability"
	configurePolicyPath       = "/v1/operator/serviceability/policy"
	readPolicyCapability      = "commercial.configuration.read"
	readPolicyOperation       = "readOutletServiceability"
)

var (
	ErrInvalidRequest    = errors.New("serviceability.invalid_request")
	ErrUnauthorized      = errors.New("serviceability.unauthorized")
	ErrUnavailable       = errors.New("serviceability.unavailable")
	ErrPolicyUnready     = errors.New("serviceability.policy_unready")
	ErrVersionConflict   = errors.New("object.version_conflict")
	ErrKeyReuse          = errors.New("serviceability.idempotency_key_reuse")
	ErrRequestInProgress = errors.New("serviceability.idempotency_in_progress")
)

type dependencyStageError struct {
	reason string
}

func (err dependencyStageError) Error() string { return ErrUnavailable.Error() }
func (err dependencyStageError) Unwrap() error { return ErrUnavailable }

func dependencyUnavailable(reason string) error {
	return dependencyStageError{reason: reason}
}

func dependencyReason(err error) string {
	var staged dependencyStageError
	if errors.As(err, &staged) {
		return staged.reason
	}
	return ""
}

type Authorization struct {
	TenantID   string
	ActorID    string
	ActorType  string
	Capability string
}

type ConfirmAddressCommand struct {
	Label          string `json:"label"`
	AddressLine1   string `json:"address_line_1"`
	AddressLine2   string `json:"address_line_2,omitempty"`
	City           string `json:"city"`
	State          string `json:"state"`
	PostalCode     string `json:"postal_code"`
	LatitudeE7     int32  `json:"latitude_e7"`
	LongitudeE7    int32  `json:"longitude_e7"`
	IdempotencyKey string `json:"-"`
	RequestID      string `json:"-"`
}

type Policy struct {
	TenantID             string
	StoreID              string
	OutletID             string
	Version              int64
	CenterLatitudeE7     int32
	CenterLongitudeE7    int32
	DeliveryRadiusMeters int64
}

type ConfigurePolicyCommand struct {
	ExpectedVersion      int64  `json:"expected_version"`
	CenterLatitudeE7     int32  `json:"center_latitude_e7"`
	CenterLongitudeE7    int32  `json:"center_longitude_e7"`
	DeliveryRadiusMeters int64  `json:"delivery_radius_meters"`
	IdempotencyKey       string `json:"-"`
	RequestID            string `json:"-"`
}

type PolicySnapshot struct {
	StoreID              string `json:"store_id"`
	OutletID             string `json:"outlet_id"`
	Version              int64  `json:"version"`
	CenterLatitudeE7     int32  `json:"center_latitude_e7"`
	CenterLongitudeE7    int32  `json:"center_longitude_e7"`
	DeliveryRadiusMeters int64  `json:"delivery_radius_meters"`
	Replayed             bool   `json:"-"`
}

type AddressDecision struct {
	AddressID             string `json:"address_id"`
	AddressVersion        int64  `json:"address_version"`
	DecisionID            string `json:"decision_id"`
	ServiceabilityVersion int64  `json:"serviceability_version"`
	StoreID               string `json:"store_id"`
	OutletID              string `json:"outlet_id"`
	Serviceable           bool   `json:"serviceable"`
	Reason                string `json:"reason"`
	DistanceMeters        int64  `json:"distance_meters"`
	Replayed              bool   `json:"-"`
}

type SelectedAddressSnapshot struct {
	AddressID             string `json:"address_id"`
	AddressVersion        int64  `json:"address_version"`
	Label                 string `json:"label"`
	AddressLine1          string `json:"address_line_1"`
	AddressLine2          string `json:"address_line_2,omitempty"`
	City                  string `json:"city"`
	State                 string `json:"state"`
	PostalCode            string `json:"postal_code"`
	LatitudeE7            int32  `json:"latitude_e7"`
	LongitudeE7           int32  `json:"longitude_e7"`
	DecisionID            string `json:"decision_id"`
	ServiceabilityVersion int64  `json:"serviceability_version"`
	StoreID               string `json:"store_id"`
	OutletID              string `json:"outlet_id"`
	Serviceable           bool   `json:"serviceable"`
	Reason                string `json:"reason"`
	DistanceMeters        int64  `json:"distance_meters"`
}

type ConfirmPersistenceCommand struct {
	Authorization  Authorization
	Command        ConfirmAddressCommand
	Policy         Policy
	AddressID      string
	DecisionID     string
	DistanceMeters int64
	Serviceable    bool
	ConfirmedAt    time.Time
}

type ConfigurePolicyPersistenceCommand struct {
	Authorization Authorization
	Command       ConfigurePolicyCommand
}

type repository interface {
	LoadActivePolicy(context.Context, db.Tx, Authorization) (Policy, error)
	ReadSelectedAddress(context.Context, db.Tx, Authorization) (SelectedAddressSnapshot, error)
	ConfirmAddress(context.Context, db.Tx, ConfirmPersistenceCommand) (AddressDecision, error)
	ConfigurePolicy(context.Context, db.Tx, ConfigurePolicyPersistenceCommand) (PolicySnapshot, error)
}

type idempotencyStore interface {
	BeginTx(context.Context, db.Tx, idempotency.Record) (idempotency.BeginResult, error)
	LoadStoredReplayTx(context.Context, db.Tx, string, string, string, string) (idempotency.Record, error)
	CompleteStoredResponseTx(context.Context, db.Tx, idempotency.StoredResponseCompletion) error
}

type Service struct {
	database    db.Beginner
	idempotency idempotencyStore
	audit       audit.TxWriter
	repository  repository
	now         func() time.Time
	newUUID     func() (uuid.UUID, error)
}

func NewService(
	database db.Beginner,
	idempotencyStore idempotencyStore,
	auditWriter audit.TxWriter,
	repository repository,
) *Service {
	return &Service{
		database: database, idempotency: idempotencyStore,
		audit: auditWriter, repository: repository,
	}
}

func (service *Service) ReadSelectedAddress(
	ctx context.Context,
	authorization Authorization,
	requestID string,
) (SelectedAddressSnapshot, error) {
	requestID = strings.TrimSpace(requestID)
	if err := validateSelectedAddressRead(authorization, requestID); err != nil {
		return SelectedAddressSnapshot{}, err
	}
	if service == nil || service.database == nil || service.audit == nil || service.repository == nil {
		return SelectedAddressSnapshot{}, ErrUnavailable
	}
	var result SelectedAddressSnapshot
	err := db.WithTenant(ctx, service.database, db.TenantContext{
		TenantID: authorization.TenantID, RequestID: requestID, ActorID: authorization.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		selected, err := service.repository.ReadSelectedAddress(ctx, tx, authorization)
		if err != nil {
			return dependencyUnavailable("selected_address_read_unavailable")
		}
		if !validSelectedAddress(selected) {
			return dependencyUnavailable("selected_address_read_unavailable")
		}
		result = selected
		if err := audit.RequiredWriteTx(ctx, service.audit, tx, audit.Entry{
			TenantID: authorization.TenantID, RequestID: requestID,
			ActorType: authorization.ActorType, ActorID: authorization.ActorID,
			Capability: authorization.Capability, Action: "customer.address.selected.read",
			TargetType: "customer_address", TargetID: result.AddressID,
			Decision: "allow", Reason: "authenticated_actor_read",
			SafeDiff:       selectedAddressAuditDiff(result),
			RetentionClass: audit.RetentionClassOperationalAudit,
			CreatedAt:      time.Now().UTC(), OperationID: readSelectedAddressOperation,
			HighRiskAbortable: true,
		}); err != nil {
			return dependencyUnavailable("audit_write_unavailable")
		}
		return nil
	})
	if err != nil {
		if dependencyReason(err) != "" {
			return SelectedAddressSnapshot{}, err
		}
		return SelectedAddressSnapshot{}, dependencyUnavailable("tenant_transaction_unavailable")
	}
	return result, nil
}

func selectedAddressAuditDiff(result SelectedAddressSnapshot) map[string]any {
	return map[string]any{
		"resource_version":       result.AddressVersion,
		"serviceability_version": result.ServiceabilityVersion,
		"serviceable":            result.Serviceable,
	}
}

func (service *Service) ReadPolicy(
	ctx context.Context,
	authorization Authorization,
	requestID string,
) (PolicySnapshot, error) {
	requestID = strings.TrimSpace(requestID)
	if err := validateReadPolicy(authorization, requestID); err != nil {
		return PolicySnapshot{}, err
	}
	if service == nil || service.database == nil || service.audit == nil || service.repository == nil {
		return PolicySnapshot{}, ErrUnavailable
	}
	var result PolicySnapshot
	err := db.WithTenant(ctx, service.database, db.TenantContext{
		TenantID: authorization.TenantID, RequestID: requestID, ActorID: authorization.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		policy, err := service.repository.LoadActivePolicy(ctx, tx, authorization)
		if err != nil {
			return err
		}
		result = PolicySnapshot{
			StoreID:              policy.StoreID,
			OutletID:             policy.OutletID,
			Version:              policy.Version,
			CenterLatitudeE7:     policy.CenterLatitudeE7,
			CenterLongitudeE7:    policy.CenterLongitudeE7,
			DeliveryRadiusMeters: policy.DeliveryRadiusMeters,
		}
		if !validPolicySnapshot(result) {
			return ErrUnavailable
		}
		return audit.RequiredWriteTx(ctx, service.audit, tx, audit.Entry{
			TenantID: authorization.TenantID, RequestID: requestID,
			ActorType: authorization.ActorType, ActorID: authorization.ActorID,
			Capability: authorization.Capability, Action: "operator.serviceability.policy.read",
			TargetType: "outlet_delivery_policy", TargetID: result.OutletID,
			Decision: "allow", Reason: "authenticated_scope_read",
			SafeDiff: map[string]any{
				"version": result.Version,
			},
			RetentionClass: audit.RetentionClassOperationalAudit,
			CreatedAt:      time.Now().UTC(), OperationID: readPolicyOperation,
			HighRiskAbortable: true,
		})
	})
	if err != nil {
		if errors.Is(err, ErrPolicyUnready) {
			return PolicySnapshot{}, err
		}
		return PolicySnapshot{}, ErrUnavailable
	}
	return result, nil
}

func validateSelectedAddressRead(authorization Authorization, requestID string) error {
	for _, value := range []string{authorization.TenantID, authorization.ActorID, requestID} {
		parsed, err := uuid.Parse(value)
		if err != nil || parsed == uuid.Nil || parsed.String() != value {
			return ErrInvalidRequest
		}
	}
	if authorization.ActorType != "customer" || authorization.Capability != confirmAddressCapability {
		return ErrUnauthorized
	}
	return nil
}

func (service *Service) ConfigurePolicy(
	ctx context.Context,
	authorization Authorization,
	command ConfigurePolicyCommand,
) (PolicySnapshot, error) {
	command.IdempotencyKey = strings.TrimSpace(command.IdempotencyKey)
	command.RequestID = strings.TrimSpace(command.RequestID)
	if err := validateConfigurePolicy(authorization, command); err != nil {
		return PolicySnapshot{}, err
	}
	if service == nil || service.database == nil || service.idempotency == nil ||
		service.audit == nil || service.repository == nil {
		return PolicySnapshot{}, ErrUnavailable
	}
	body, err := json.Marshal(command)
	if err != nil {
		return PolicySnapshot{}, ErrUnavailable
	}
	requestHash, err := idempotency.CanonicalRequestHash(idempotency.HashInput{
		Method: http.MethodPut, Path: configurePolicyPath, Body: body,
		ActorID: authorization.ActorID, ActorType: authorization.ActorType,
		TenantID: authorization.TenantID, OperationID: configurePolicyOperation,
		Scope: configurePolicyScope, RequestID: command.RequestID,
	})
	if err != nil {
		return PolicySnapshot{}, ErrUnavailable
	}
	var result PolicySnapshot
	var committedOutcome error
	err = db.WithTenant(ctx, service.database, db.TenantContext{
		TenantID: authorization.TenantID, RequestID: command.RequestID, ActorID: authorization.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		begin, err := service.idempotency.BeginTx(ctx, tx, idempotency.Record{
			TenantID: authorization.TenantID, Scope: configurePolicyScope,
			Key: command.IdempotencyKey, RequestHash: requestHash,
			ActorType: authorization.ActorType, ActorID: authorization.ActorID,
			RequestID: command.RequestID,
		})
		if err != nil {
			return dependencyUnavailable("idempotency_begin_unavailable")
		}
		switch begin.Outcome {
		case idempotency.BeginKeyReuse:
			committedOutcome = ErrKeyReuse
			return service.writePolicyAudit(ctx, tx, authorization, command, PolicySnapshot{}, "deny", "key_reuse")
		case idempotency.BeginInProgress:
			committedOutcome = ErrRequestInProgress
			return service.writePolicyAudit(ctx, tx, authorization, command, PolicySnapshot{}, "deny", "in_progress")
		case idempotency.BeginReplay, idempotency.BeginTerminalReplay:
			stored, err := service.idempotency.LoadStoredReplayTx(
				ctx, tx, authorization.TenantID, configurePolicyScope,
				command.IdempotencyKey, requestHash,
			)
			if err != nil || stored.ResponseStatus != http.StatusOK ||
				json.Unmarshal(stored.ResponseBody, &result) != nil ||
				!validPolicySnapshot(result) {
				return ErrUnavailable
			}
			result.Replayed = true
			return service.writePolicyAudit(ctx, tx, authorization, command, result, "replay", "replay")
		case idempotency.BeginStarted:
			result, err = service.repository.ConfigurePolicy(ctx, tx, ConfigurePolicyPersistenceCommand{
				Authorization: authorization, Command: command,
			})
			if err != nil {
				return err
			}
			if !validPolicySnapshot(result) {
				return ErrUnavailable
			}
			if err := service.writePolicyAudit(ctx, tx, authorization, command, result, "allow", "configured"); err != nil {
				return err
			}
			response, err := json.Marshal(result)
			if err != nil {
				return ErrUnavailable
			}
			return service.idempotency.CompleteStoredResponseTx(ctx, tx, idempotency.StoredResponseCompletion{
				TenantID: authorization.TenantID, Scope: configurePolicyScope,
				Key: command.IdempotencyKey, RequestHash: requestHash,
				AttemptID: begin.Record.RequestID, ResponseStatus: http.StatusOK,
				ResponseBody: response,
			})
		default:
			return ErrUnavailable
		}
	})
	if err != nil {
		if errors.Is(err, ErrVersionConflict) {
			return PolicySnapshot{}, ErrVersionConflict
		}
		return PolicySnapshot{}, ErrUnavailable
	}
	return result, committedOutcome
}

func (service *Service) ConfirmAddress(
	ctx context.Context,
	authorization Authorization,
	command ConfirmAddressCommand,
) (AddressDecision, error) {
	command = normalizeCommand(command)
	if err := validateCommand(authorization, command); err != nil {
		return AddressDecision{}, err
	}
	if service == nil || service.database == nil || service.idempotency == nil ||
		service.audit == nil || service.repository == nil {
		return AddressDecision{}, ErrUnavailable
	}
	body, err := json.Marshal(command)
	if err != nil {
		return AddressDecision{}, ErrUnavailable
	}
	requestHash, err := idempotency.CanonicalRequestHash(idempotency.HashInput{
		Method: http.MethodPost, Path: confirmAddressPath, Body: body,
		ActorID: authorization.ActorID, ActorType: authorization.ActorType,
		TenantID: authorization.TenantID, OperationID: confirmAddressOperation,
		Scope: confirmAddressScope, RequestID: command.RequestID,
	})
	if err != nil {
		return AddressDecision{}, ErrUnavailable
	}
	newUUID := uuid.NewRandom
	if service.newUUID != nil {
		newUUID = service.newUUID
	}
	addressID, err := newUUID()
	if err != nil || addressID == uuid.Nil {
		return AddressDecision{}, ErrUnavailable
	}
	decisionID, err := newUUID()
	if err != nil || decisionID == uuid.Nil {
		return AddressDecision{}, ErrUnavailable
	}
	now := time.Now().UTC()
	if service.now != nil {
		now = service.now().UTC()
	}

	var result AddressDecision
	var committedOutcome error
	err = db.WithTenant(ctx, service.database, db.TenantContext{
		TenantID: authorization.TenantID, RequestID: command.RequestID, ActorID: authorization.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		begin, err := service.idempotency.BeginTx(ctx, tx, idempotency.Record{
			TenantID: authorization.TenantID, Scope: confirmAddressScope,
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
			return service.writeAudit(ctx, tx, authorization, command, "", "deny", "key_reuse")
		case idempotency.BeginInProgress:
			committedOutcome = ErrRequestInProgress
			return service.writeAudit(ctx, tx, authorization, command, "", "deny", "in_progress")
		case idempotency.BeginReplay, idempotency.BeginTerminalReplay:
			stored, err := service.idempotency.LoadStoredReplayTx(
				ctx, tx, authorization.TenantID, confirmAddressScope,
				command.IdempotencyKey, requestHash,
			)
			if err != nil || stored.ResponseStatus != http.StatusOK ||
				json.Unmarshal(stored.ResponseBody, &result) != nil ||
				!validDecision(result) {
				return dependencyUnavailable("idempotency_replay_unavailable")
			}
			result.Replayed = true
			return service.writeAudit(ctx, tx, authorization, command, result.AddressID, "replay", "replay")
		case idempotency.BeginStarted:
			policy, err := service.repository.LoadActivePolicy(ctx, tx, authorization)
			if err != nil {
				return err
			}
			distance, err := distanceMeters(
				command.LatitudeE7, command.LongitudeE7,
				policy.CenterLatitudeE7, policy.CenterLongitudeE7,
			)
			if err != nil {
				return ErrInvalidRequest
			}
			result, err = service.repository.ConfirmAddress(ctx, tx, ConfirmPersistenceCommand{
				Authorization: authorization, Command: command, Policy: policy,
				AddressID: addressID.String(), DecisionID: decisionID.String(),
				DistanceMeters: distance, Serviceable: distance <= policy.DeliveryRadiusMeters,
				ConfirmedAt: now,
			})
			if err != nil {
				if errors.Is(err, ErrPolicyUnready) {
					return err
				}
				return dependencyUnavailable("address_persistence_unavailable")
			}
			if !validDecision(result) {
				return ErrUnavailable
			}
			if err := service.writeAudit(ctx, tx, authorization, command, result.AddressID, "allow", result.Reason); err != nil {
				return dependencyUnavailable("audit_write_unavailable")
			}
			response, err := json.Marshal(result)
			if err != nil {
				return ErrUnavailable
			}
			if err := service.idempotency.CompleteStoredResponseTx(ctx, tx, idempotency.StoredResponseCompletion{
				TenantID: authorization.TenantID, Scope: confirmAddressScope,
				Key: command.IdempotencyKey, RequestHash: requestHash,
				AttemptID: begin.Record.RequestID, ResponseStatus: http.StatusOK,
				ResponseBody: response,
			}); err != nil {
				return dependencyUnavailable("idempotency_complete_unavailable")
			}
			return nil
		default:
			return ErrUnavailable
		}
	})
	if err != nil {
		if dependencyReason(err) != "" {
			return AddressDecision{}, err
		}
		switch {
		case errors.Is(err, ErrPolicyUnready), errors.Is(err, ErrInvalidRequest):
			return AddressDecision{}, err
		default:
			return AddressDecision{}, dependencyUnavailable("tenant_transaction_unavailable")
		}
	}
	return result, committedOutcome
}

func validateReadPolicy(authorization Authorization, requestID string) error {
	for _, value := range []string{authorization.TenantID, authorization.ActorID, requestID} {
		parsed, err := uuid.Parse(value)
		if err != nil || parsed == uuid.Nil || parsed.String() != value {
			return ErrInvalidRequest
		}
	}
	if authorization.ActorType != "tenant_member" || authorization.Capability != readPolicyCapability {
		return ErrUnauthorized
	}
	return nil
}

func validateConfigurePolicy(authorization Authorization, command ConfigurePolicyCommand) error {
	for _, value := range []string{authorization.TenantID, authorization.ActorID, command.RequestID} {
		parsed, err := uuid.Parse(value)
		if err != nil || parsed == uuid.Nil || parsed.String() != value {
			return ErrInvalidRequest
		}
	}
	if authorization.ActorType != "tenant_member" || authorization.Capability != configurePolicyCapability {
		return ErrUnauthorized
	}
	if command.ExpectedVersion < 0 ||
		command.CenterLatitudeE7 < -900000000 || command.CenterLatitudeE7 > 900000000 ||
		command.CenterLongitudeE7 < -1800000000 || command.CenterLongitudeE7 > 1800000000 ||
		command.DeliveryRadiusMeters < 100 || command.DeliveryRadiusMeters > 100000 ||
		idempotency.ValidateKey(command.IdempotencyKey) != nil {
		return ErrInvalidRequest
	}
	return nil
}

func normalizeCommand(command ConfirmAddressCommand) ConfirmAddressCommand {
	command.Label = strings.TrimSpace(command.Label)
	command.AddressLine1 = strings.TrimSpace(command.AddressLine1)
	command.AddressLine2 = strings.TrimSpace(command.AddressLine2)
	command.City = strings.TrimSpace(command.City)
	command.State = strings.TrimSpace(command.State)
	command.PostalCode = strings.TrimSpace(command.PostalCode)
	command.IdempotencyKey = strings.TrimSpace(command.IdempotencyKey)
	command.RequestID = strings.TrimSpace(command.RequestID)
	return command
}

func validateCommand(authorization Authorization, command ConfirmAddressCommand) error {
	for _, value := range []string{authorization.TenantID, authorization.ActorID, command.RequestID} {
		parsed, err := uuid.Parse(value)
		if err != nil || parsed == uuid.Nil || parsed.String() != value {
			return ErrInvalidRequest
		}
	}
	if authorization.ActorType != "customer" || authorization.Capability != confirmAddressCapability {
		return ErrUnauthorized
	}
	if command.Label == "" || len(command.Label) > 40 ||
		command.AddressLine1 == "" || len(command.AddressLine1) > 180 ||
		len(command.AddressLine2) > 180 ||
		command.City == "" || len(command.City) > 100 ||
		command.State == "" || len(command.State) > 100 ||
		len(command.PostalCode) != 6 ||
		command.LatitudeE7 < -900000000 || command.LatitudeE7 > 900000000 ||
		command.LongitudeE7 < -1800000000 || command.LongitudeE7 > 1800000000 ||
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

func distanceMeters(latAE7, lngAE7, latBE7, lngBE7 int32) (int64, error) {
	const earthRadiusMeters = 6371008.8
	toRadians := func(value int32) float64 {
		return float64(value) / 1e7 * math.Pi / 180
	}
	latA, lngA := toRadians(latAE7), toRadians(lngAE7)
	latB, lngB := toRadians(latBE7), toRadians(lngBE7)
	dLat, dLng := latB-latA, lngB-lngA
	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(latA)*math.Cos(latB)*math.Sin(dLng/2)*math.Sin(dLng/2)
	if h < 0 || h > 1 || math.IsNaN(h) {
		return 0, ErrInvalidRequest
	}
	return int64(math.Round(2 * earthRadiusMeters * math.Asin(math.Sqrt(h)))), nil
}

func validDecision(result AddressDecision) bool {
	for _, value := range []string{
		result.AddressID, result.DecisionID, result.StoreID, result.OutletID,
	} {
		if uuid.Validate(value) != nil {
			return false
		}
	}
	return result.AddressVersion > 0 && result.ServiceabilityVersion > 0 &&
		result.DistanceMeters >= 0 &&
		(result.Reason == "within_radius" || result.Reason == "outside_radius") &&
		result.Serviceable == (result.Reason == "within_radius")
}

func validSelectedAddress(result SelectedAddressSnapshot) bool {
	if !validDecision(AddressDecision{
		AddressID: result.AddressID, AddressVersion: result.AddressVersion,
		DecisionID: result.DecisionID, ServiceabilityVersion: result.ServiceabilityVersion,
		StoreID: result.StoreID, OutletID: result.OutletID,
		Serviceable: result.Serviceable, Reason: result.Reason,
		DistanceMeters: result.DistanceMeters,
	}) {
		return false
	}
	return strings.TrimSpace(result.Label) != "" &&
		strings.TrimSpace(result.AddressLine1) != "" &&
		strings.TrimSpace(result.City) != "" &&
		strings.TrimSpace(result.State) != "" &&
		len(result.PostalCode) == 6 &&
		result.LatitudeE7 >= -900000000 && result.LatitudeE7 <= 900000000 &&
		result.LongitudeE7 >= -1800000000 && result.LongitudeE7 <= 1800000000
}

func validPolicySnapshot(result PolicySnapshot) bool {
	return uuid.Validate(result.StoreID) == nil &&
		uuid.Validate(result.OutletID) == nil &&
		result.Version > 0 &&
		result.CenterLatitudeE7 >= -900000000 && result.CenterLatitudeE7 <= 900000000 &&
		result.CenterLongitudeE7 >= -1800000000 && result.CenterLongitudeE7 <= 1800000000 &&
		result.DeliveryRadiusMeters >= 100 && result.DeliveryRadiusMeters <= 100000
}

func (service *Service) writeAudit(
	ctx context.Context,
	tx db.Tx,
	authorization Authorization,
	command ConfirmAddressCommand,
	addressID string,
	decision string,
	outcome string,
) error {
	return audit.RequiredWriteTx(ctx, service.audit, tx, audit.Entry{
		TenantID: authorization.TenantID, RequestID: command.RequestID,
		ActorType: authorization.ActorType, ActorID: authorization.ActorID,
		Capability: authorization.Capability, Action: "customer.address.confirm",
		TargetType: "customer_address", TargetID: addressID,
		Decision: decision, Reason: outcome,
		IdempotencyScope: confirmAddressScope,
		IdempotencyKey:   audit.SafeIdempotencyReference(command.IdempotencyKey),
		SafeNew:          map[string]any{"outcome": outcome},
		RetentionClass:   audit.RetentionClassOperationalAudit,
		CreatedAt:        time.Now().UTC(), OperationID: confirmAddressOperation,
		HighRiskAbortable: true,
	})
}

func (service *Service) writePolicyAudit(
	ctx context.Context,
	tx db.Tx,
	authorization Authorization,
	command ConfigurePolicyCommand,
	policy PolicySnapshot,
	decision string,
	outcome string,
) error {
	return audit.RequiredWriteTx(ctx, service.audit, tx, audit.Entry{
		TenantID: authorization.TenantID, RequestID: command.RequestID,
		ActorType: authorization.ActorType, ActorID: authorization.ActorID,
		Capability: authorization.Capability, Action: "operator.serviceability.policy.configure",
		TargetType: "outlet_delivery_policy", TargetID: policy.OutletID,
		Decision: decision, Reason: outcome,
		IdempotencyScope: configurePolicyScope,
		IdempotencyKey:   audit.SafeIdempotencyReference(command.IdempotencyKey),
		SafeNew: map[string]any{
			"outcome": outcome,
			"version": policy.Version,
		},
		RetentionClass: audit.RetentionClassOperationalAudit,
		CreatedAt:      time.Now().UTC(), OperationID: configurePolicyOperation,
		HighRiskAbortable: true,
	})
}
