package uploadcontract

import "time"

type Scope struct {
	TenantID string `json:"tenant_id"`
	StoreID  string `json:"store_id"`
	OutletID string `json:"outlet_id"`
}

type CreateUploadRequest struct {
	OriginalFilename string `json:"original_filename" minLength:"1" maxLength:"255"`
	ContentType      string `json:"content_type"`
	SizeBytes        int64  `json:"size_bytes" minimum:"1" maximum:"15728640"`
	SHA256           string `json:"sha256" minLength:"64" maxLength:"64" pattern:"^[0-9a-f]{64}$"`
}

// CreateFreshProduceSheetUploadRequest is the public fresh-sheet create
// contract. Runtime validation still uses the shared upload policy, while this
// route-specific DTO keeps generated clients bounded to CSV/XLSX and 15 MiB.
type CreateFreshProduceSheetUploadRequest struct {
	OriginalFilename string `json:"original_filename" minLength:"1" maxLength:"255" example:"fresh-produce-sheet.csv"`
	ContentType      string `json:"content_type" enum:"text/csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" example:"text/csv"`
	SizeBytes        int64  `json:"size_bytes" minimum:"1" maximum:"15728640" example:"1024"`
	SHA256           string `json:"sha256" minLength:"64" maxLength:"64" pattern:"^[0-9a-f]{64}$" example:"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"`
}

type TransferTarget struct {
	URL       string            `json:"url" format:"uri"`
	Fields    map[string]string `json:"fields"`
	ExpiresAt time.Time         `json:"expires_at"`
}

type CreateUploadResponse struct {
	UploadID string         `json:"upload_id" format:"uuid"`
	Transfer TransferTarget `json:"transfer"`
}

type SafeMetadata struct {
	Scope               Scope     `json:"scope"`
	UploadID            string    `json:"upload_id" format:"uuid"`
	Kind                string    `json:"kind" enum:"stock_sheet,fresh_produce_sheet,product_image"`
	State               string    `json:"state"`
	OriginalFilename    string    `json:"original_filename" maxLength:"255"`
	DeclaredContentType string    `json:"declared_content_type"`
	DetectedContentType string    `json:"detected_content_type,omitempty"`
	FinalSizeBytes      int64     `json:"final_size_bytes" minimum:"0" maximum:"15728640"`
	SHA256              string    `json:"sha256,omitempty" pattern:"^$|^[0-9a-f]{64}$"`
	ScanState           string    `json:"scan_state"`
	ProcessingState     string    `json:"processing_state"`
	UploadedByActorID   string    `json:"uploaded_by_actor_id" format:"uuid"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
	ReadyAt             time.Time `json:"ready_at,omitempty"`
}

// StockSheetReadiness is the versioned V2-033 consumer boundary. It omits the
// display filename, raw storage authority, scanner data, and parsed rows.
type StockSheetReadiness struct {
	UploadID            string    `json:"upload_id" format:"uuid"`
	TenantID            string    `json:"tenant_id" format:"uuid"`
	StoreID             string    `json:"store_id" format:"uuid"`
	OutletID            string    `json:"outlet_id" format:"uuid"`
	Kind                string    `json:"kind" enum:"stock_sheet,fresh_produce_sheet"`
	SHA256              string    `json:"sha256" pattern:"^[0-9a-f]{64}$"`
	DetectedContentType string    `json:"detected_content_type" enum:"text/csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"`
	FinalSizeBytes      int64     `json:"final_size_bytes" minimum:"1" maximum:"15728640"`
	ReadyAt             time.Time `json:"ready_at"`
	State               string    `json:"state" enum:"ready"`
}

// ImageVariantReadiness exposes only processed customer-safe variants. The
// reference is never a raw object key or signed transfer URL.
type ImageVariantReadiness struct {
	Name          string `json:"name" enum:"thumbnail,listing,detail"`
	WidthPixels   int32  `json:"width_pixels" minimum:"1" maximum:"1600"`
	HeightPixels  int32  `json:"height_pixels" minimum:"1" maximum:"1600"`
	SafePublicRef string `json:"safe_public_ref" minLength:"1" maxLength:"2048"`
}

// ProductImageReadiness is the versioned V2-025/V2-024 consumer boundary. It
// cannot expose the raw image, EXIF, scanner payload, or upload authority.
type ProductImageReadiness struct {
	UploadID string                  `json:"upload_id" format:"uuid"`
	TenantID string                  `json:"tenant_id" format:"uuid"`
	StoreID  string                  `json:"store_id" format:"uuid"`
	OutletID string                  `json:"outlet_id" format:"uuid"`
	SHA256   string                  `json:"sha256" pattern:"^[0-9a-f]{64}$"`
	ReadyAt  time.Time               `json:"ready_at"`
	Variants []ImageVariantReadiness `json:"variants" minItems:"3" maxItems:"3"`
}
