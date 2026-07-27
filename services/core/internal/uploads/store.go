package uploads

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/idempotency"
)

const (
	uploadResourceType           = "upload_object"
	stockSheetCreateScope        = "upload.create.stock_sheet.v1"
	freshProduceSheetCreateScope = "upload.create.fresh_produce_sheet.v1"
	productImageCreateScope      = "upload.create.product_image.v1"
	uploadCreateAuditAction      = "upload.create.accepted"
	uploadCreateRetention        = 24 * time.Hour
)

var (
	ErrUploadConfiguration         = errors.New("upload service configuration is invalid")
	ErrUploadGuardDisabled         = errors.New("upload action is disabled")
	ErrUploadIdempotencyKeyReuse   = errors.New("upload idempotency key was reused")
	ErrUploadIdempotencyInProgress = errors.New("upload request is already in progress")
	ErrUploadTransferIneligible    = errors.New("upload is not eligible for transfer")
	ErrUploadTransferUnavailable   = errors.New("upload transfer provider is unavailable")
	ErrUploadNotFound              = errors.New("upload not found")
	ErrUploadDependency            = errors.New("upload dependency is unavailable")

	canonicalRequestHashPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
)

// UploadRequestContext is the authenticated, server-resolved command context.
// It deliberately contains no display role or client-selected support scope.
type UploadRequestContext struct {
	Scope     Scope
	ActorType string
	ActorID   string
	RequestID string
	TraceID   string
}

type CreateUploadCommand struct {
	Creation       CreationInput
	ActorType      string
	ActorID        string
	RequestID      string
	TraceID        string
	IdempotencyKey string
	RequestHash    string
}

type UploadTransferTarget struct {
	URL       string            `json:"url"`
	Fields    map[string]string `json:"fields"`
	ExpiresAt time.Time         `json:"expires_at"`
}

type CreateUploadResult struct {
	UploadID string               `json:"upload_id"`
	Transfer UploadTransferTarget `json:"transfer"`
	Replayed bool                 `json:"-"`
}

type uploadRecord struct {
	Scope                    Scope
	UploadID                 string
	Kind                     UploadKind
	State                    LifecycleState
	OriginalFilename         string
	DeclaredContentType      string
	DetectedContentType      string
	FinalSizeBytes           int64
	ContentSHA256            string
	StorageReferenceEnvelope []byte
	ScanState                ScanState
	ProcessingState          ProcessingState
	FailureCode              string
	UploadedByActorID        string
	WorkVersion              int64
	AttemptCount             int32
	CreatedAt                time.Time
	UpdatedAt                time.Time
	ReadyAt                  time.Time
}

// uploadTransactions is the shared atomic boundary for all public upload
// commands. Provider signing intentionally sits outside this interface so it
// can only occur after a successful database commit.
type UploadTransactions interface {
	WithTenant(context.Context, UploadRequestContext, func(context.Context, uploadTransaction) error) error
}

type uploadTransaction interface {
	GuardSnapshot(context.Context, Scope) GuardSnapshot
	BeginCreate(context.Context, idempotency.Record) (idempotency.BeginResult, error)
	CreateUpload(context.Context, uploadRecord) (uploadRecord, error)
	GetUploadForTransfer(context.Context, Scope, string) (uploadRecord, error)
	WriteAudit(context.Context, audit.Entry) error
	CompleteCreate(context.Context, idempotency.ResourceCompletion, string) error
}

type UploadServiceConfig struct {
	Transactions   UploadTransactions
	Storage        UploadStorage
	GuardTelemetry UploadGuardTelemetry
	Now            func() time.Time
	NewUploadID    func() string
}

type UploadService struct {
	transactions   UploadTransactions
	storage        UploadStorage
	guardTelemetry UploadGuardTelemetry
	now            func() time.Time
	newUploadID    func() string
}

func NewUploadService(config UploadServiceConfig) *UploadService {
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	if config.NewUploadID == nil {
		config.NewUploadID = func() string {
			value, err := uuid.NewV7()
			if err != nil {
				return ""
			}
			return value.String()
		}
	}
	return &UploadService{
		transactions:   config.Transactions,
		storage:        config.Storage,
		guardTelemetry: config.GuardTelemetry,
		now:            config.Now,
		newUploadID:    config.NewUploadID,
	}
}

func (service *UploadService) Create(ctx context.Context, command CreateUploadCommand) (CreateUploadResult, error) {
	if service == nil || service.transactions == nil || service.storage == nil || service.now == nil || service.newUploadID == nil {
		return CreateUploadResult{}, ErrUploadConfiguration
	}
	if result := ValidateCreationInput(command.Creation); !result.OK() {
		return CreateUploadResult{}, validationError(result)
	}
	if err := validateCreateCommand(command); err != nil {
		return CreateUploadResult{}, err
	}

	requestContext := UploadRequestContext{
		Scope:     command.Creation.Scope,
		ActorType: command.ActorType,
		ActorID:   command.ActorID,
		RequestID: command.RequestID,
		TraceID:   command.TraceID,
	}
	createScope, err := createIdempotencyScope(command.Creation.Kind)
	if err != nil {
		return CreateUploadResult{}, err
	}

	var record uploadRecord
	var replayed bool
	err = service.transactions.WithTenant(ctx, requestContext, func(ctx context.Context, tx uploadTransaction) error {
		snapshot := tx.GuardSnapshot(ctx, command.Creation.Scope)
		if service.guardTelemetry != nil {
			service.guardTelemetry.RecordUploadGuardSnapshot(snapshot)
		}
		guard := EvaluateGuard(PolicyCreate, command.Creation.Kind, snapshot)
		if !guard.Allowed {
			return fmt.Errorf("%w: %s", ErrUploadGuardDisabled, guard.ReasonCode)
		}
		begin, err := tx.BeginCreate(ctx, idempotency.Record{
			TenantID:    command.Creation.Scope.TenantID,
			Scope:       createScope,
			Key:         command.IdempotencyKey,
			RequestHash: command.RequestHash,
			ActorType:   command.ActorType,
			ActorID:     command.ActorID,
			RequestID:   command.RequestID,
			ExpiresAt:   service.now().UTC().Add(uploadCreateRetention),
		})
		if err != nil {
			return fmt.Errorf("%w: begin create", ErrUploadDependency)
		}

		switch begin.Outcome {
		case idempotency.BeginStarted:
			uploadID := strings.TrimSpace(service.newUploadID())
			if _, err := uuid.Parse(uploadID); err != nil {
				return ErrUploadConfiguration
			}
			referenceContext := pendingStorageReferenceContext(command.Creation.Scope, uploadID, command.Creation.Kind)
			sealedReference, err := service.storage.CreatePendingReference(ctx, referenceContext)
			if err != nil {
				return fmt.Errorf("%w: create pending reference", ErrUploadTransferUnavailable)
			}
			now := service.now().UTC()
			record, err = tx.CreateUpload(ctx, uploadRecord{
				Scope:                    command.Creation.Scope,
				UploadID:                 uploadID,
				Kind:                     command.Creation.Kind,
				State:                    StateRequested,
				OriginalFilename:         command.Creation.OriginalFilename,
				DeclaredContentType:      command.Creation.ContentType,
				StorageReferenceEnvelope: sealedReference,
				ScanState:                ScanNotRequired,
				ProcessingState:          ProcessingNotStarted,
				UploadedByActorID:        command.ActorID,
				CreatedAt:                now,
				UpdatedAt:                now,
			})
			if err != nil {
				return fmt.Errorf("%w: create upload", ErrUploadDependency)
			}
			if err := tx.WriteAudit(ctx, createAcceptedAudit(command, record, createScope, now)); err != nil {
				return fmt.Errorf("%w: write create audit", ErrUploadDependency)
			}
			if err := tx.CompleteCreate(ctx, idempotency.ResourceCompletion{
				TenantID:     command.Creation.Scope.TenantID,
				Scope:        createScope,
				Key:          command.IdempotencyKey,
				ResourceType: uploadResourceType,
				ResourceID:   record.UploadID,
			}, begin.Record.RequestID); err != nil {
				return fmt.Errorf("%w: complete create", ErrUploadDependency)
			}
		case idempotency.BeginReplay:
			if begin.Record.ResourceType != uploadResourceType {
				return ErrUploadDependency
			}
			record, err = tx.GetUploadForTransfer(ctx, command.Creation.Scope, begin.Record.ResourceID)
			if err != nil {
				return ErrUploadNotFound
			}
			replayed = true
		case idempotency.BeginKeyReuse:
			return ErrUploadIdempotencyKeyReuse
		case idempotency.BeginInProgress:
			return ErrUploadIdempotencyInProgress
		default:
			return ErrUploadDependency
		}
		if record.State != StateRequested || record.Kind != command.Creation.Kind || !record.Scope.Matches(command.Creation.Scope) {
			return ErrUploadTransferIneligible
		}
		return nil
	})
	if err != nil {
		return CreateUploadResult{}, err
	}

	var target signedTransferTarget
	err = service.transactions.WithTenant(ctx, requestContext, func(ctx context.Context, tx uploadTransaction) error {
		current, err := tx.GetUploadForTransfer(ctx, command.Creation.Scope, record.UploadID)
		if err != nil {
			return ErrUploadNotFound
		}
		if current.State != StateRequested || current.Kind != command.Creation.Kind ||
			!current.Scope.Matches(command.Creation.Scope) {
			return ErrUploadTransferIneligible
		}
		target, err = service.storage.SignTransferTarget(
			ctx,
			pendingStorageReferenceContext(current.Scope, current.UploadID, current.Kind),
			current.StorageReferenceEnvelope,
			uploadTransferConstraints{
				ContentType: command.Creation.ContentType,
				SizeBytes:   command.Creation.SizeBytes,
				SHA256:      command.Creation.SHA256,
			},
		)
		if err != nil {
			return fmt.Errorf("%w: sign transfer target", ErrUploadTransferUnavailable)
		}
		return nil
	})
	if err != nil {
		return CreateUploadResult{}, err
	}
	return CreateUploadResult{
		UploadID: record.UploadID,
		Transfer: UploadTransferTarget{
			URL:       target.URL,
			Fields:    cloneStringMap(target.Fields),
			ExpiresAt: target.ExpiresAt,
		},
		Replayed: replayed,
	}, nil
}

func validateCreateCommand(command CreateUploadCommand) error {
	for _, value := range []string{command.ActorType, command.ActorID, command.RequestID} {
		if value == "" || value != strings.TrimSpace(value) {
			return ErrUploadConfiguration
		}
	}
	if _, err := uuid.Parse(command.ActorID); err != nil {
		return ErrUploadConfiguration
	}
	if _, err := uuid.Parse(command.RequestID); err != nil {
		return ErrUploadConfiguration
	}
	if err := idempotency.ValidateKey(command.IdempotencyKey); err != nil {
		return err
	}
	if !canonicalRequestHashPattern.MatchString(command.RequestHash) {
		return ErrUploadConfiguration
	}
	return nil
}

func createIdempotencyScope(kind UploadKind) (string, error) {
	switch kind {
	case KindStockSheet:
		return stockSheetCreateScope, nil
	case KindFreshProduceSheet:
		return freshProduceSheetCreateScope, nil
	case KindProductImage:
		return productImageCreateScope, nil
	default:
		return "", ErrUploadConfiguration
	}
}

func pendingStorageReferenceContext(scope Scope, uploadID string, kind UploadKind) storageReferenceContext {
	return storageReferenceContext{Scope: scope, UploadID: uploadID, Kind: kind, Phase: storageReferencePending}
}

func createAcceptedAudit(command CreateUploadCommand, record uploadRecord, idempotencyScope string, now time.Time) audit.Entry {
	return audit.Entry{
		TenantID:         record.Scope.TenantID,
		RequestID:        command.RequestID,
		TraceID:          command.TraceID,
		ActorType:        command.ActorType,
		ActorID:          command.ActorID,
		Capability:       "upload.request",
		Action:           uploadCreateAuditAction,
		TargetType:       uploadResourceType,
		TargetID:         record.UploadID,
		Decision:         "allow",
		Reason:           "created",
		IdempotencyScope: idempotencyScope,
		SafeNew: map[string]any{
			"kind":  string(record.Kind),
			"state": string(record.State),
		},
		RetentionClass:    audit.RetentionClassOperationalAudit,
		CreatedAt:         now,
		OperationID:       "createUpload",
		HighRiskAbortable: true,
	}
}

func validationError(result ValidationResult) error {
	if len(result.Issues) == 0 {
		return ErrUploadConfiguration
	}
	return result.Issues[0]
}

func cloneStringMap(source map[string]string) map[string]string {
	if source == nil {
		return nil
	}
	clone := make(map[string]string, len(source))
	for key, value := range source {
		clone[key] = value
	}
	return clone
}
