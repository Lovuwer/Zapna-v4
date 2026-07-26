package uploads

import (
	"time"

	"github.com/zapna/core/internal/tenantscope"
)

type Scope = tenantscope.Scope

type UploadKind string
type LifecycleState string
type ScanState string
type ProcessingState string
type VariantName string

const (
	KindStockSheet        UploadKind = "stock_sheet"
	KindFreshProduceSheet UploadKind = "fresh_produce_sheet"
	KindProductImage      UploadKind = "product_image"
)

const (
	StateRequested        LifecycleState = "requested"
	StateUploaded         LifecycleState = "uploaded"
	StateFinalizePending  LifecycleState = "finalize_pending"
	StateScanQueued       LifecycleState = "scan_queued"
	StateScanning         LifecycleState = "scanning"
	StateProcessing       LifecycleState = "processing"
	StateReady            LifecycleState = "ready"
	StateCancelled        LifecycleState = "cancelled"
	StateFailedValidation LifecycleState = "failed_validation"
	StateFailedProcessing LifecycleState = "failed_processing"
	StateQuarantined      LifecycleState = "quarantined"
	StateDeleted          LifecycleState = "deleted"
)

const (
	ScanNotRequired ScanState = "not_required"
	ScanQueued      ScanState = "queued"
	ScanClean       ScanState = "clean"
	ScanInfected    ScanState = "infected"
	ScanFailed      ScanState = "failed"
)

const (
	ProcessingNotStarted      ProcessingState = "not_started"
	ProcessingQueued          ProcessingState = "queued"
	ProcessingInProgress      ProcessingState = "in_progress"
	ProcessingBlockedByPolicy ProcessingState = "blocked_by_policy"
	ProcessingComplete        ProcessingState = "complete"
	ProcessingFailed          ProcessingState = "failed"
)

const (
	VariantThumbnail VariantName = "thumbnail"
	VariantListing   VariantName = "listing"
	VariantDetail    VariantName = "detail"
)

var uploadKinds = [...]UploadKind{KindStockSheet, KindFreshProduceSheet, KindProductImage}

var lifecycleStates = [...]LifecycleState{
	StateRequested, StateUploaded, StateFinalizePending, StateScanQueued,
	StateScanning, StateProcessing, StateReady, StateCancelled,
	StateFailedValidation, StateFailedProcessing, StateQuarantined, StateDeleted,
}

var scanStates = [...]ScanState{ScanNotRequired, ScanQueued, ScanClean, ScanInfected, ScanFailed}

var processingStates = [...]ProcessingState{
	ProcessingNotStarted, ProcessingQueued, ProcessingInProgress,
	ProcessingBlockedByPolicy, ProcessingComplete, ProcessingFailed,
}

func UploadKinds() []UploadKind { return append([]UploadKind(nil), uploadKinds[:]...) }

func isSheetKind(kind UploadKind) bool {
	return kind == KindStockSheet || kind == KindFreshProduceSheet
}

func LifecycleStates() []LifecycleState {
	return append([]LifecycleState(nil), lifecycleStates[:]...)
}

func ScanStates() []ScanState { return append([]ScanState(nil), scanStates[:]...) }

func ProcessingStates() []ProcessingState {
	return append([]ProcessingState(nil), processingStates[:]...)
}

type UploadStatus struct {
	State           LifecycleState
	ScanState       ScanState
	ProcessingState ProcessingState
}

type CreationInput struct {
	Scope            Scope
	Kind             UploadKind
	OriginalFilename string
	ContentType      string
	SizeBytes        int64
	SHA256           string
}

// FinalizeInput separates client-declared creation facts from server-observed
// object facts. Public handlers never populate detected facts from JSON.
type FinalizeInput struct {
	Creation            CreationInput
	DetectedContentType string
	FinalSizeBytes      int64
	ContentSHA256       string
}

type MetadataSource struct {
	Scope               Scope
	UploadID            string
	Kind                UploadKind
	State               LifecycleState
	OriginalFilename    string
	DeclaredContentType string
	DetectedContentType string
	FinalSizeBytes      int64
	ContentSHA256       string
	ScanState           ScanState
	ProcessingState     ProcessingState
	UploadedByActorID   string
	CreatedAt           time.Time
	UpdatedAt           time.Time
	ReadyAt             time.Time
}

// SafeMetadata is allowlisted by construction. It has no storage-reference,
// signed-transfer, scanner-response, raw-content, or free-form diagnostic field.
type SafeMetadata struct {
	Scope               Scope           `json:"scope"`
	UploadID            string          `json:"upload_id"`
	Kind                UploadKind      `json:"kind"`
	State               LifecycleState  `json:"state"`
	OriginalFilename    string          `json:"original_filename"`
	DeclaredContentType string          `json:"declared_content_type"`
	DetectedContentType string          `json:"detected_content_type"`
	FinalSizeBytes      int64           `json:"final_size_bytes"`
	ContentSHA256       string          `json:"sha256"`
	ScanState           ScanState       `json:"scan_state"`
	ProcessingState     ProcessingState `json:"processing_state"`
	UploadedByActorID   string          `json:"uploaded_by_actor_id"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
	ReadyAt             time.Time       `json:"ready_at,omitempty"`
}

// SafeReadiness is the internal domain value. Plan 06 owns the versioned route
// DTOs that project this value for stock-sheet and image consumers.
type SafeReadiness struct {
	Scope               Scope          `json:"scope"`
	UploadID            string         `json:"upload_id"`
	Kind                UploadKind     `json:"kind"`
	State               LifecycleState `json:"state"`
	DetectedContentType string         `json:"detected_content_type"`
	FinalSizeBytes      int64          `json:"final_size_bytes"`
	ContentSHA256       string         `json:"sha256"`
	ReadyAt             time.Time      `json:"ready_at"`
}

type StockSheetReadiness struct {
	Scope               Scope
	UploadID            string
	Kind                UploadKind
	ContentSHA256       string
	DetectedContentType string
	FinalSizeBytes      int64
	ReadyAt             time.Time
	State               LifecycleState
}

type ImageReadinessVariant struct {
	Name          VariantName
	Width         int32
	Height        int32
	SafePublicRef string
}

type ProductImageReadiness struct {
	Scope         Scope
	UploadID      string
	ContentSHA256 string
	ReadyAt       time.Time
	Variants      []ImageReadinessVariant
}

type ImageVariantSpec struct {
	Name        VariantName
	MaxLongEdge int
}

type ImageVariantPlan struct {
	Name        VariantName
	Width       int
	Height      int
	ContentType string
	JPEGQuality int
}
