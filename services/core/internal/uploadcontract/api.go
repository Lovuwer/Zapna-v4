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
	Kind                string    `json:"kind" enum:"stock_sheet,product_image"`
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
