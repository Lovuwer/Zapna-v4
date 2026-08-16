package fulfilmentwindows

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

const (
	ProblemConfirmedOrdersPresent = "fulfilment_window.confirmed_orders_present"

	configureTemplateOperationID = "createOperatorFulfilmentWindowTemplate"
	configureTemplatePath        = "/v1/operator/fulfilment-window-templates"
	configureTemplateScope       = "operator.fulfilment_window_templates.create"
	closeWindowOperationID       = "closeOperatorFulfilmentWindow"
	closeWindowScope             = "operator.fulfilment_windows.close"
)

var ErrConfirmedOrdersPresent = errors.New(ProblemConfirmedOrdersPresent)

type ConfigureTemplateCommand struct {
	Request                AuthorizedRequest
	IdempotencyKey         string
	RequestBody            []byte
	Mode                   Mode
	LocalStartMinute       int
	Capacity               int
	PreparationLeadMinutes *int
	EffectiveFrom          time.Time
	EffectiveTo            *time.Time
	State                  TemplateState
	ExpectedVersion        int64
}

type CloseWindowCommand struct {
	Request         AuthorizedRequest
	IdempotencyKey  string
	RequestBody     []byte
	SlotID          string
	ExpectedVersion int64
}

type MutationResponse struct {
	StatusCode        int               `json:"-"`
	Headers           map[string]string `json:"-"`
	Body              []byte            `json:"-"`
	Replayed          bool              `json:"-"`
	RetryAfterSeconds int               `json:"-"`
	ProblemCode       string            `json:"-"`
	Template          OperatorTemplate  `json:"-"`
	Window            OperatorWindow    `json:"-"`
}

type mutationCommand struct {
	Request        AuthorizedRequest
	IdempotencyKey string
	RequestHash    string
	OperationID    string
	Path           string
	Scope          string
	Capability     string
	Action         ConfigurationAction
	TargetType     string
	TargetID       string
}

type mutationResponse struct {
	MutationResponse
	audit audit.Entry
}

type mutationWireResponse struct {
	Data *mutationWireData `json:"data,omitempty"`
	Code string            `json:"code,omitempty"`
}

type mutationWireData struct {
	Template *OperatorTemplate `json:"template,omitempty"`
	Window   *OperatorWindow   `json:"window,omitempty"`
}

func (s *Service) ConfigureTemplate(
	ctx context.Context,
	command ConfigureTemplateCommand,
) (MutationResponse, error) {
	if s == nil {
		return MutationResponse{}, idempotency.ErrStoreUnavailable
	}
	if err := requireCapability(command.Request, CapabilityOwnerConfigure); err != nil {
		return MutationResponse{}, err
	}
	resolvedLead, err := validateConfigureTemplateCommand(command)
	if err != nil {
		return MutationResponse{}, err
	}
	requestHash, err := mutationRequestHash(
		command.Request,
		command.RequestBody,
		http.MethodPost,
		configureTemplatePath,
		configureTemplateOperationID,
		configureTemplateScope,
	)
	if err != nil {
		return MutationResponse{}, err
	}
	common := mutationCommand{
		Request:        command.Request,
		IdempotencyKey: command.IdempotencyKey,
		RequestHash:    requestHash,
		OperationID:    configureTemplateOperationID,
		Path:           configureTemplatePath,
		Scope:          configureTemplateScope,
		Capability:     CapabilityOwnerConfigure,
		Action:         ConfigurationActionCreateTemplate,
		TargetType:     "fulfilment_window_template",
		TargetID:       command.Request.Scope.OutletID,
	}
	out, err := s.runMutation(ctx, common, func(ctx context.Context, tx db.Tx) (mutationResponse, error) {
		if !command.Request.Guards.OperatorConfigEnabled {
			return mutationResponse{}, ErrGuardDisabled
		}
		request := mutationStoreContext(command.Request)
		template, err := applyConfigurationTx(ctx, tx, request, createTemplateVersionCommand{
			TemplateID:            uuid.NewString(),
			Mode:                  command.Mode,
			LocalStartMinute:      command.LocalStartMinute,
			Capacity:              command.Capacity,
			PreparationLeadMinute: resolvedLead,
			EffectiveFrom:         command.EffectiveFrom,
			EffectiveTo:           command.EffectiveTo,
			State:                 command.State,
			ExpectedVersion:       command.ExpectedVersion,
		})
		if err != nil {
			return mutationResponse{}, err
		}
		safeTemplate := safeOperatorTemplate(template)
		body, err := json.Marshal(mutationWireResponse{
			Data: &mutationWireData{Template: &safeTemplate},
		})
		if err != nil {
			return mutationResponse{}, fmt.Errorf("encode configure response: %w", err)
		}
		response := mutationResponse{MutationResponse: MutationResponse{
			StatusCode: http.StatusCreated,
			Headers:    successfulMutationHeaders(),
			Body:       body,
			Template:   safeTemplate,
		}}
		response.audit = successAudit(
			common,
			template.TemplateID,
			"fulfilment_window.template_version_created",
			map[string]any{
				"mode":   string(template.Mode),
				"result": string(MutationResultSucceeded),
			},
		)
		return response, nil
	})
	if err != nil {
		return MutationResponse{}, err
	}
	s.observeConfiguration(
		ConfigurationActionCreateTemplate,
		mutationObservationResult(out),
		true,
	)
	return out, nil
}

func (s *Service) CloseWindow(
	ctx context.Context,
	command CloseWindowCommand,
) (MutationResponse, error) {
	if s == nil {
		return MutationResponse{}, idempotency.ErrStoreUnavailable
	}
	if err := requireCapability(command.Request, CapabilityOperatorClose); err != nil {
		return MutationResponse{}, err
	}
	if err := validateCloseWindowCommand(command); err != nil {
		return MutationResponse{}, err
	}
	path := "/v1/operator/fulfilment-windows/" + command.SlotID + "/close"
	requestHash, err := mutationRequestHash(
		command.Request,
		command.RequestBody,
		http.MethodPost,
		path,
		closeWindowOperationID,
		closeWindowScope,
	)
	if err != nil {
		return MutationResponse{}, err
	}
	common := mutationCommand{
		Request:        command.Request,
		IdempotencyKey: command.IdempotencyKey,
		RequestHash:    requestHash,
		OperationID:    closeWindowOperationID,
		Path:           path,
		Scope:          closeWindowScope,
		Capability:     CapabilityOperatorClose,
		Action:         ConfigurationActionCloseWindow,
		TargetType:     "fulfilment_window_slot",
		TargetID:       command.SlotID,
	}
	out, err := s.runMutation(ctx, common, func(ctx context.Context, tx db.Tx) (mutationResponse, error) {
		if !command.Request.Guards.OperatorConfigEnabled {
			return mutationResponse{}, ErrGuardDisabled
		}
		slot, err := closeSlotTx(
			ctx,
			tx,
			mutationStoreContext(command.Request),
			command.SlotID,
			command.ExpectedVersion,
			true,
		)
		if err != nil {
			return mutationResponse{}, err
		}
		safeWindow := OperatorWindow{
			Snapshot:    slot.Snapshot,
			BookedCount: slot.BookedCount,
		}
		body, err := json.Marshal(mutationWireResponse{
			Data: &mutationWireData{Window: &safeWindow},
		})
		if err != nil {
			return mutationResponse{}, fmt.Errorf("encode close response: %w", err)
		}
		response := mutationResponse{MutationResponse: MutationResponse{
			StatusCode: http.StatusOK,
			Headers:    successfulMutationHeaders(),
			Body:       body,
			Window:     safeWindow,
		}}
		response.audit = successAudit(
			common,
			command.SlotID,
			"fulfilment_window.slot_closed",
			map[string]any{
				"action": "close",
				"result": string(MutationResultSucceeded),
			},
		)
		return response, nil
	})
	if err != nil {
		return MutationResponse{}, err
	}
	s.observeConfiguration(
		ConfigurationActionCloseWindow,
		mutationObservationResult(out),
		true,
	)
	return out, nil
}

func (s *Service) runMutation(
	ctx context.Context,
	command mutationCommand,
	apply func(context.Context, db.Tx) (mutationResponse, error),
) (MutationResponse, error) {
	if s.database == nil || s.idempotencyStore == nil {
		return MutationResponse{}, idempotency.ErrStoreUnavailable
	}
	var out mutationResponse
	err := db.WithTenant(ctx, s.database, command.Request.tenantContext(), func(ctx context.Context, tx db.Tx) error {
		begin, err := s.idempotencyStore.BeginTx(ctx, tx, idempotency.Record{
			TenantID:    command.Request.Scope.TenantID,
			Scope:       command.Scope,
			Key:         command.IdempotencyKey,
			RequestHash: command.RequestHash,
			ActorType:   command.Request.ActorType,
			ActorID:     command.Request.ActorID,
			RequestID:   command.Request.RequestID,
			ExpiresAt:   s.clock.Now().UTC().Add(24 * time.Hour),
		})
		if err != nil {
			return err
		}
		switch begin.Outcome {
		case idempotency.BeginReplay:
			out = replayMutationResponse(begin.Record)
			return audit.RequiredWriteTx(ctx, s.auditWriter, tx, outcomeAudit(
				command,
				"idempotency.replay",
				"replay",
				"completed_response_replayed",
			))
		case idempotency.BeginKeyReuse:
			out = problemMutationResponse("idempotency.key_reuse", false)
			return audit.RequiredWriteTx(ctx, s.auditWriter, tx, outcomeAudit(
				command,
				"idempotency.key_reuse",
				"deny",
				"canonical_request_hash_mismatch",
			))
		case idempotency.BeginInProgress:
			out = problemMutationResponse("idempotency.in_progress", true)
			return audit.RequiredWriteTx(ctx, s.auditWriter, tx, outcomeAudit(
				command,
				"idempotency.in_progress",
				"deny",
				"same_request_in_progress",
			))
		case idempotency.BeginStarted:
			out, err = apply(ctx, tx)
			if err != nil {
				return err
			}
			if err := audit.RequiredWriteTx(ctx, s.auditWriter, tx, out.audit); err != nil {
				return err
			}
			return s.idempotencyStore.CompleteStoredResponseTx(ctx, tx, idempotency.StoredResponseCompletion{
				TenantID:       command.Request.Scope.TenantID,
				Scope:          command.Scope,
				Key:            command.IdempotencyKey,
				ResponseStatus: out.StatusCode,
				ResponseBody:   out.Body,
			})
		default:
			return idempotency.ErrStoreUnavailable
		}
	})
	if err != nil {
		return MutationResponse{}, err
	}
	return out.MutationResponse, nil
}

func applyConfigurationTx(
	ctx context.Context,
	tx db.Tx,
	request storeContext,
	command createTemplateVersionCommand,
) (Template, error) {
	if err := lockOutletTx(ctx, tx, request.Scope); err != nil {
		return Template{}, err
	}
	template, err := insertTemplateVersionTx(ctx, tx, request, command)
	if err != nil {
		return Template{}, err
	}

	rows, err := tx.Query(ctx, `
		SELECT starts_at, booked_count
		  FROM fulfilment_window_slot
		 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3
		   AND mode=$4
		   AND local_service_date >= $5
		   AND ($6::date IS NULL OR local_service_date <= $6)
		   AND (
			 EXTRACT(HOUR FROM starts_at AT TIME ZONE 'Asia/Kolkata')::integer * 60 +
			 EXTRACT(MINUTE FROM starts_at AT TIME ZONE 'Asia/Kolkata')::integer
		   ) = $7
		 ORDER BY local_service_date, starts_at, slot_id
		 FOR UPDATE
	`, request.Scope.TenantID, request.Scope.StoreID, request.Scope.OutletID,
		command.Mode, command.EffectiveFrom.Format(time.DateOnly), command.EffectiveTo,
		command.LocalStartMinute)
	if err != nil {
		return Template{}, fmt.Errorf("lock affected fulfilment window slots: %w", err)
	}
	type affectedSlot struct {
		startsAt    time.Time
		bookedCount int
	}
	var affected []affectedSlot
	for rows.Next() {
		var slot affectedSlot
		if err := rows.Scan(&slot.startsAt, &slot.bookedCount); err != nil {
			rows.Close()
			return Template{}, fmt.Errorf("scan affected fulfilment window slot: %w", err)
		}
		affected = append(affected, slot)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return Template{}, fmt.Errorf("iterate affected fulfilment window slots: %w", err)
	}
	rows.Close()

	var databaseNow time.Time
	if err := tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&databaseNow); err != nil {
		return Template{}, fmt.Errorf("read database time after slot locks: %w", err)
	}
	effectiveWindow, err := FreezeWindow(
		command.EffectiveFrom,
		command.LocalStartMinute,
		command.Capacity,
		time.Duration(command.PreparationLeadMinute)*time.Minute,
		command.Mode,
	)
	if err != nil {
		return Template{}, err
	}
	if !effectiveWindow.StartsAt.After(databaseNow) {
		return Template{}, ErrConfigurationNotFuture
	}
	for _, slot := range affected {
		if slot.startsAt.After(databaseNow) && slot.bookedCount > command.Capacity {
			return Template{}, ErrConfirmedOrdersPresent
		}
	}

	slotState := SlotOpen
	if command.State == TemplateDisabled {
		slotState = SlotDisabled
	}
	if _, err := tx.Exec(ctx, `
		UPDATE fulfilment_window_slot
		   SET template_id=$8,
		       template_version=$9,
		       capacity=$10,
		       cutoff_at=CASE
		           WHEN state='closed' THEN LEAST(
		               cutoff_at,
		               starts_at - ($11::integer * interval '1 minute')
		           )
		           ELSE starts_at - ($11::integer * interval '1 minute')
		       END,
		       state=CASE WHEN state='closed' THEN state ELSE $12 END,
		       version=version+1
		 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3
		   AND mode=$4
		   AND local_service_date >= $5
		   AND ($6::date IS NULL OR local_service_date <= $6)
		   AND (
			 EXTRACT(HOUR FROM starts_at AT TIME ZONE 'Asia/Kolkata')::integer * 60 +
			 EXTRACT(MINUTE FROM starts_at AT TIME ZONE 'Asia/Kolkata')::integer
		   ) = $7
		   AND starts_at > $13
	`, request.Scope.TenantID, request.Scope.StoreID, request.Scope.OutletID,
		command.Mode, command.EffectiveFrom.Format(time.DateOnly), command.EffectiveTo,
		command.LocalStartMinute, template.TemplateID, template.Version, command.Capacity,
		command.PreparationLeadMinute, slotState, databaseNow); err != nil {
		return Template{}, fmt.Errorf("apply fulfilment window configuration: %w", err)
	}
	if _, err := materializeHorizonTx(ctx, tx, request.Scope); err != nil {
		return Template{}, err
	}
	if err := appendConfigurationEventTx(ctx, tx, request, template.TemplateID); err != nil {
		return Template{}, err
	}
	return template, nil
}

func validateConfigureTemplateCommand(command ConfigureTemplateCommand) (int, error) {
	if err := idempotency.ValidateKey(command.IdempotencyKey); err != nil {
		return 0, err
	}
	if len(command.RequestBody) == 0 {
		return 0, invalid("request_body", "must be set")
	}
	lead := 60
	if command.PreparationLeadMinutes != nil {
		lead = *command.PreparationLeadMinutes
	}
	validation := createTemplateVersionCommand{
		TemplateID:            uuid.NewString(),
		Mode:                  command.Mode,
		LocalStartMinute:      command.LocalStartMinute,
		Capacity:              command.Capacity,
		PreparationLeadMinute: lead,
		EffectiveFrom:         command.EffectiveFrom,
		EffectiveTo:           command.EffectiveTo,
		State:                 command.State,
		ExpectedVersion:       command.ExpectedVersion,
	}
	if err := validateCreateTemplateVersion(validation); err != nil {
		return 0, err
	}
	return lead, nil
}

func validateCloseWindowCommand(command CloseWindowCommand) error {
	if err := idempotency.ValidateKey(command.IdempotencyKey); err != nil {
		return err
	}
	if len(command.RequestBody) == 0 {
		return invalid("request_body", "must be set")
	}
	if !canonicalUUID(command.SlotID) {
		return invalid("slot_id", "must be a canonical non-nil UUID")
	}
	if command.ExpectedVersion <= 0 {
		return invalid("expected_version", "must be positive")
	}
	return nil
}

func mutationRequestHash(
	request AuthorizedRequest,
	body []byte,
	method string,
	path string,
	operationID string,
	scope string,
) (string, error) {
	return idempotency.CanonicalRequestHash(idempotency.HashInput{
		Method:      method,
		Path:        path,
		Body:        body,
		ActorID:     request.ActorID,
		ActorType:   request.ActorType,
		TenantID:    request.Scope.TenantID,
		OperationID: operationID,
		Scope:       scope,
	})
}

func mutationStoreContext(request AuthorizedRequest) storeContext {
	return storeContext{
		Scope:     request.Scope,
		RequestID: request.RequestID,
		ActorID:   audit.HashValue("fulfilment_window_actor", request.ActorID),
	}
}

func (request AuthorizedRequest) tenantContext() db.TenantContext {
	return db.TenantContext{
		TenantID:  request.Scope.TenantID,
		RequestID: request.RequestID,
		ActorID:   request.ActorID,
	}
}

func successfulMutationHeaders() map[string]string {
	return map[string]string{
		"Cache-Control": "no-store",
		"Content-Type":  "application/json",
	}
}

func replayMutationResponse(record idempotency.Record) mutationResponse {
	response := mutationResponse{MutationResponse: MutationResponse{
		StatusCode: record.ResponseStatus,
		Headers: map[string]string{
			"Cache-Control":                "no-store",
			"Content-Type":                 "application/json",
			"Idempotency-Replayed":         "true",
			"X-Zapna-Idempotency-Replayed": "true",
		},
		Body:     append([]byte(nil), record.ResponseBody...),
		Replayed: true,
	}}
	var wire mutationWireResponse
	if json.Unmarshal(record.ResponseBody, &wire) == nil && wire.Data != nil {
		if wire.Data.Template != nil {
			response.Template = *wire.Data.Template
		}
		if wire.Data.Window != nil {
			response.Window = *wire.Data.Window
		}
	}
	return response
}

func problemMutationResponse(code string, retry bool) mutationResponse {
	body, _ := json.Marshal(mutationWireResponse{Code: code})
	headers := map[string]string{
		"Cache-Control": "no-store",
		"Content-Type":  "application/problem+json",
	}
	retryAfter := 0
	if retry {
		retryAfter = 1
		headers["Retry-After"] = strconv.Itoa(retryAfter)
	}
	return mutationResponse{MutationResponse: MutationResponse{
		StatusCode:        http.StatusConflict,
		Headers:           headers,
		Body:              body,
		RetryAfterSeconds: retryAfter,
		ProblemCode:       code,
	}}
}

func successAudit(
	command mutationCommand,
	targetID string,
	action string,
	safeNew map[string]any,
) audit.Entry {
	entry := baseMutationAudit(command)
	entry.Action = action
	entry.TargetID = targetID
	entry.Decision = "allow"
	entry.Reason = "mutation_committed"
	entry.SafeNew = safeNew
	return entry
}

func outcomeAudit(
	command mutationCommand,
	action string,
	decision string,
	reason string,
) audit.Entry {
	entry := baseMutationAudit(command)
	entry.Action = action
	entry.Decision = decision
	entry.Reason = reason
	entry.SafeDiff = map[string]any{
		"result": decision,
	}
	return entry
}

func baseMutationAudit(command mutationCommand) audit.Entry {
	return audit.Entry{
		TenantID:         command.Request.Scope.TenantID,
		RequestID:        command.Request.RequestID,
		TraceID:          command.Request.TraceID,
		ActorType:        command.Request.ActorType,
		ActorID:          audit.HashValue("fulfilment_window_actor", command.Request.ActorID),
		Capability:       command.Capability,
		TargetType:       command.TargetType,
		TargetID:         command.TargetID,
		IdempotencyScope: command.Scope,
		IdempotencyKey:   audit.SafeIdempotencyReference(command.IdempotencyKey),
		RetentionClass:   audit.RetentionClassOperationalAudit,
		CreatedAt:        time.Now().UTC(),
		OperationID:      command.OperationID,
	}
}

func mutationObservationResult(response MutationResponse) MutationResult {
	if response.Replayed {
		return MutationResultReplayed
	}
	if response.ProblemCode != "" {
		return MutationResultRejected
	}
	return MutationResultSucceeded
}
