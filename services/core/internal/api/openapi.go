package api

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/buildinfo"
	"github.com/zapna/core/internal/uploadcontract"
)

func BuildAPI(info buildinfo.Info) huma.API {
	router := chi.NewRouter()
	app := humachi.New(router, Config(info))
	RegisterHealthRoutes(app, info)
	registerV2050MetaDocumentationRoutes(app)
	registerV2024CatalogDocumentationRoutes(app)
	registerV2014ServiceabilityDocumentationRoutes(app)
	registerV2068OrderDocumentationRoutes(app)
	registerV2071FulfilmentWindowDocumentationRoutes(app)
	registerV2029UploadDocumentationRoutes(app)
	registerV2033ImportParserDocumentationRoutes(app)
	registerV2050OperatorImportDocumentationRoutes(app)
	registerV2050AdminDocumentationRoutes(app)
	registerOwnerOnboardingDocumentationRoutes(app)
	registerV2026AuthDocumentationRoutes(app)
	registerV2032SourceTruthDocumentationRoutes(app)
	applyV2026AuthSchemaConstraints(app)
	ApplyProblemEnvelope(app)
	return app
}

func Config(info buildinfo.Info) huma.Config {
	config := huma.DefaultConfig("Zapna Core API", info.Version)
	config.OpenAPI.Info.Description = "V2-004 Storefront API base scaffold with V2-050 API versioning lifecycle metadata."
	config.OpenAPI.Info.License = &huma.License{Name: "Proprietary"}
	config.OpenAPI.Info.Extensions = map[string]any{
		"x-owner": info.Owner,
	}
	config.OpenAPI.Servers = []*huma.Server{
		{URL: "https://api.zapna.invalid"},
	}
	config.OpenAPI.Tags = []*huma.Tag{
		{Name: "system-v1", Description: "Versioned system readiness endpoints."},
	}
	config.OpenAPI.Extensions = map[string]any{
		"x-zapna-source": "services/core",
		"x-zapna-owner":  info.Owner,
	}
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"BearerAuth": {
			Type:         "http",
			Scheme:       "bearer",
			BearerFormat: "JWT",
			Description:  "Zapna actor bearer session token.",
		},
		"InternalNetworkAuth": {
			Type:        "apiKey",
			In:          "header",
			Name:        InternalCapabilityHeader,
			Description: "Internal-listener capability header; runtime also requires an internal network source.",
		},
		"InternalContractTokenAuth": {
			Type:        "http",
			Scheme:      "bearer",
			Description: "Service token for internal OpenAPI contract access.",
		},
		"ServiceTokenAuth": {
			Type:        "http",
			Scheme:      "bearer",
			Description: "Zapna service-to-service bearer token.",
		},
		"ProviderSignatureAuth": {
			Type:        "apiKey",
			In:          "header",
			Name:        "X-Zapna-Provider-Signature",
			Description: "Provider webhook signature header over the raw request body.",
		},
	}
	return config
}

type routeInventoryOutput struct {
	Body RouteInventoryEnvelope `nameHint:"RouteInventoryEnvelope"`
}

type namespaceInventoryOutput struct {
	Body NamespaceInventoryEnvelope `nameHint:"NamespaceInventoryEnvelope"`
}

type versionPolicyInput struct {
	App              string `query:"app"`
	Platform         string `query:"platform"`
	NativeVersion    string `query:"native_version"`
	BuildNumber      string `query:"build_number"`
	RuntimeVersion   string `query:"runtime_version"`
	UpdateChannel    string `query:"update_channel"`
	APIClientVersion string `query:"api_client_version"`
}

type versionPolicyOutput struct {
	Body VersionPolicyEnvelope `nameHint:"VersionPolicyEnvelope"`
}

type webBuildInput struct {
	Surface string `query:"surface"`
	BuildID string `query:"build_id"`
}

type webBuildOutput struct {
	Body WebBuildEnvelope `nameHint:"WebBuildEnvelope"`
}

type blockedClientSupportInput struct {
	App         string `query:"app"`
	Platform    string `query:"platform"`
	Decision    string `query:"decision"`
	SupportCode string `query:"support_code"`
}

type blockedClientSupportOutput struct {
	Body BlockedClientSupportEnvelope `nameHint:"BlockedClientSupportEnvelope"`
}

type CatalogScopeHeaders struct {
	StoreID  string `header:"X-Zapna-Store-ID" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$" doc:"Store scope resolved with the authenticated tenant context."`
	OutletID string `header:"X-Zapna-Outlet-ID" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$" doc:"Outlet scope resolved with the authenticated tenant context."`
}

type catalogCategoryListInput struct {
	CatalogScopeHeaders
	Limit  int    `query:"limit" required:"false" minimum:"1" maximum:"200" doc:"Page size. Defaults to 100."`
	Cursor string `query:"cursor" required:"false" maxLength:"2048" doc:"Opaque signed cursor from the previous page."`
}

type catalogListingListInput struct {
	CatalogScopeHeaders
	CategoryID string `query:"category_id" required:"false" minLength:"36" maxLength:"36" pattern:"^$|^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$" doc:"Optional category UUID filter."`
	Search     string `query:"search" required:"false" maxLength:"80" doc:"Optional product search text. Matching is bounded to published catalog identity fields."`
	Limit      int    `query:"limit" required:"false" minimum:"1" maximum:"100" doc:"Page size. Defaults to 25."`
	Cursor     string `query:"cursor" required:"false" maxLength:"2048" doc:"Opaque signed cursor from the previous page."`
}

type catalogListingDetailInput struct {
	CatalogScopeHeaders
	ListingID string `path:"listing_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$" doc:"Opaque listing UUID."`
}

type CatalogCategoryResponse struct {
	CategoryID       string  `json:"category_id" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	ParentCategoryID *string `json:"parent_category_id,omitempty" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	DisplayName      string  `json:"display_name" minLength:"1" maxLength:"120"`
	SortOrder        int32   `json:"sort_order" minimum:"0"`
}

type CatalogCategoryListResponse struct {
	Categories []CatalogCategoryResponse   `json:"categories" nullable:"false" maxItems:"200"`
	Page       CatalogCategoryPageMetadata `json:"page"`
}

type CatalogCategoryListEnvelope struct {
	Data CatalogCategoryListResponse `json:"data"`
	Meta ResponseMeta                `json:"meta"`
}

type CatalogListingProductResponse struct {
	ProductID       string  `json:"product_id" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	DisplayName     string  `json:"display_name" minLength:"1" maxLength:"180"`
	Brand           *string `json:"brand,omitempty" maxLength:"120"`
	PackSize        string  `json:"pack_size" minLength:"1" maxLength:"80"`
	UnitOfMeasure   string  `json:"unit_of_measure" minLength:"1" maxLength:"24"`
	ImageUploadID   *string `json:"image_upload_id,omitempty" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$" doc:"Upload reference ID only; no object keys or signed URLs."`
	PrimaryImageRef string  `json:"primary_image_ref" minLength:"1" maxLength:"2048" doc:"Safe public reference for the approved primary image variant. Never an object key or signed URL."`
}

type CatalogListingCategoryResponse struct {
	CategoryID  string `json:"category_id" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	DisplayName string `json:"display_name" minLength:"1" maxLength:"120"`
}

type CatalogListingPriceResponse struct {
	MRPPaise            *int32 `json:"mrp_paise" minimum:"0" doc:"Integer paise. Never rupees or floats."`
	SellingPricePaise   *int32 `json:"selling_price_paise" minimum:"0" doc:"Integer paise. Never rupees or floats."`
	DisplayMRP          string `json:"display_mrp" minLength:"1" maxLength:"32" doc:"Server-authored INR display value."`
	DisplaySellingPrice string `json:"display_selling_price" minLength:"1" maxLength:"32" doc:"Server-authored INR display value."`
}

type CatalogListingStockResponse struct {
	QuantityAvailable *string `json:"quantity_available" pattern:"^[0-9]+\\.[0-9]{3}$" example:"4.000" doc:"Fixed-scale decimal quantity string."`
	State             string  `json:"state" minLength:"1" maxLength:"32"`
	Version           *int64  `json:"version" minimum:"0"`
	FreshnessAt       *string `json:"freshness_at" format:"date-time"`
}

type CatalogSourceRef struct {
	Kind string `json:"kind" minLength:"1" maxLength:"40"`
	ID   string `json:"id" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
}

type CatalogListingSummary struct {
	ListingID      string                         `json:"listing_id" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	Product        CatalogListingProductResponse  `json:"product"`
	Category       CatalogListingCategoryResponse `json:"category"`
	Price          CatalogListingPriceResponse    `json:"price"`
	Stock          CatalogListingStockResponse    `json:"stock"`
	IsOrderable    bool                           `json:"is_orderable"`
	ListingVersion int64                          `json:"listing_version" minimum:"0"`
}

type CatalogListingDetail struct {
	CatalogListingSummary
	SourceRefs []CatalogSourceRef `json:"source_refs" nullable:"false" maxItems:"4" doc:"Safe source import run references only."`
}

type CatalogCategoryPageMetadata struct {
	Limit      int    `json:"limit" minimum:"1" maximum:"200"`
	NextCursor string `json:"next_cursor" maxLength:"2048"`
	HasMore    bool   `json:"has_more"`
	Sort       string `json:"sort" minLength:"1" maxLength:"120"`
}

type CatalogPageMetadata struct {
	Limit      int    `json:"limit" minimum:"1" maximum:"100"`
	NextCursor string `json:"next_cursor" maxLength:"2048"`
	HasMore    bool   `json:"has_more"`
	Sort       string `json:"sort" minLength:"1" maxLength:"120"`
}

type CatalogListingListResponse struct {
	Listings []CatalogListingSummary `json:"listings" nullable:"false" maxItems:"100"`
	Page     CatalogPageMetadata     `json:"page"`
}

type CatalogListingListEnvelope struct {
	Data CatalogListingListResponse `json:"data"`
	Meta ResponseMeta               `json:"meta"`
}

type CatalogListingDetailResponse struct {
	Listing CatalogListingDetail `json:"listing"`
}

type CatalogListingDetailEnvelope struct {
	Data CatalogListingDetailResponse `json:"data"`
	Meta ResponseMeta                 `json:"meta"`
}

type CustomerOrderAdmissionRequest struct {
	QuoteID string `json:"quote_id" required:"true" format:"uuid" doc:"Server-issued, unexpired COD checkout quote."`
}

type CustomerCheckoutPreviewRequest struct {
	AddressID         string `json:"address_id" required:"true" format:"uuid"`
	AddressVersion    int64  `json:"address_version" required:"true" minimum:"1"`
	WindowSlotID      string `json:"window_slot_id" required:"true" format:"uuid"`
	WindowSlotVersion int64  `json:"window_slot_version" required:"true" minimum:"1"`
	PaymentMethod     string `json:"payment_method" required:"true" pattern:"^cod$" doc:"Phase 1 checkout is cash on delivery only."`
}

type customerCheckoutPreviewInput struct {
	CatalogScopeHeaders
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Stable key for exact replay of this checkout preview."`
	Body           CustomerCheckoutPreviewRequest
}

type CustomerCartReadRequest struct {
	CatalogScopeHeaders
}

type CustomerCartLineRequest struct {
	ListingID string `json:"listing_id" required:"true" format:"uuid"`
	Quantity  int32  `json:"quantity" required:"true" minimum:"1" maximum:"99"`
}

type CustomerCartReplaceRequest struct {
	ExpectedVersion int64                     `json:"expected_version" minimum:"0" doc:"Zero creates the first active cart; otherwise this must match the current server version."`
	Lines           []CustomerCartLineRequest `json:"lines" nullable:"false" maxItems:"99"`
}

type customerCartReplaceInput struct {
	CatalogScopeHeaders
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Stable key for exact replay of this cart replacement."`
	Body           CustomerCartReplaceRequest
}

type customerCartReadInput struct {
	CatalogScopeHeaders
}

type CustomerCartLineResponse struct {
	ListingID        string `json:"listing_id" format:"uuid"`
	ProductID        string `json:"product_id" format:"uuid"`
	DisplayName      string `json:"display_name" minLength:"1" maxLength:"180"`
	PackSize         string `json:"pack_size" minLength:"1" maxLength:"80"`
	UnitOfMeasure    string `json:"unit_of_measure" minLength:"1" maxLength:"24"`
	ImageUploadID    string `json:"image_upload_id" format:"uuid"`
	Quantity         int32  `json:"quantity" minimum:"1" maximum:"99"`
	UnitPricePaise   int64  `json:"unit_price_paise" minimum:"0"`
	LineTotalPaise   int64  `json:"line_total_paise" minimum:"0"`
	DisplayUnitPrice string `json:"display_unit_price" minLength:"1" maxLength:"32" doc:"Server-authored INR display value."`
	DisplayLineTotal string `json:"display_line_total" minLength:"1" maxLength:"32" doc:"Server-authored INR display value."`
	AvailableToSell  int64  `json:"available_to_sell" minimum:"0"`
	ListingVersion   int64  `json:"listing_version" minimum:"1"`
	StockVersion     int64  `json:"stock_version" minimum:"1"`
}

type CustomerCartResponse struct {
	CartID          string                     `json:"cart_id,omitempty" format:"uuid" doc:"Present only when an active server cart exists."`
	Version         int64                      `json:"version" minimum:"0" doc:"Zero only when state is empty."`
	State           string                     `json:"state" enum:"empty,active"`
	Lines           []CustomerCartLineResponse `json:"lines" nullable:"false" maxItems:"99"`
	SubtotalPaise   int64                      `json:"subtotal_paise" minimum:"0"`
	DisplaySubtotal string                     `json:"display_subtotal" minLength:"1" maxLength:"32" doc:"Server-authored INR display value."`
}

type CustomerCartEnvelope struct {
	Data CustomerCartResponse `json:"data"`
	Meta ResponseMeta         `json:"meta"`
}

type CustomerFulfilmentWindowsRequest struct {
	CatalogScopeHeaders
	AddressID      string `query:"address_id" required:"true" format:"uuid"`
	AddressVersion int64  `query:"address_version" required:"true" minimum:"1"`
}

type customerFulfilmentWindowsInput struct {
	CatalogScopeHeaders
	AddressID      string `query:"address_id" required:"true" format:"uuid"`
	AddressVersion int64  `query:"address_version" required:"true" minimum:"1"`
}

type CustomerFulfilmentWindowResponse struct {
	SlotID           string    `json:"slot_id" format:"uuid"`
	Version          int64     `json:"version" minimum:"1"`
	LocalServiceDate string    `json:"local_service_date" format:"date"`
	StartsAt         time.Time `json:"starts_at" format:"date-time"`
	EndsAt           time.Time `json:"ends_at" format:"date-time"`
	CutoffAt         time.Time `json:"cutoff_at" format:"date-time"`
}

type CustomerFulfilmentWindowsResponse struct {
	AddressID      string                             `json:"address_id" format:"uuid"`
	AddressVersion int64                              `json:"address_version" minimum:"1"`
	Windows        []CustomerFulfilmentWindowResponse `json:"windows" nullable:"false"`
}

type CustomerFulfilmentWindowsEnvelope struct {
	Data CustomerFulfilmentWindowsResponse `json:"data"`
	Meta ResponseMeta                      `json:"meta"`
}

type CustomerCheckoutPreviewResponse struct {
	QuoteID                        string                           `json:"quote_id" format:"uuid"`
	CartID                         string                           `json:"cart_id" format:"uuid"`
	CartVersion                    int64                            `json:"cart_version" minimum:"1"`
	AddressID                      string                           `json:"address_id" format:"uuid"`
	AddressVersion                 int64                            `json:"address_version" minimum:"1"`
	ServiceabilityVersion          int64                            `json:"serviceability_version" minimum:"1"`
	Window                         CustomerFulfilmentWindowResponse `json:"window"`
	CommercialConfigurationVersion int64                            `json:"commercial_configuration_version" minimum:"1"`
	SubtotalPaise                  int64                            `json:"subtotal_paise" minimum:"0"`
	DeliveryFeePaise               int64                            `json:"delivery_fee_paise" minimum:"0"`
	TotalPaise                     int64                            `json:"total_paise" minimum:"0"`
	PaymentMethod                  string                           `json:"payment_method" pattern:"^cod$"`
	ExpiresAt                      time.Time                        `json:"expires_at" format:"date-time"`
}

type CustomerCheckoutPreviewEnvelope struct {
	Data CustomerCheckoutPreviewResponse `json:"data"`
	Meta ResponseMeta                    `json:"meta"`
}

type customerCheckoutPreviewOutput struct {
	Status int                             `status:"201"`
	Body   CustomerCheckoutPreviewEnvelope `nameHint:"CustomerCheckoutPreviewEnvelope"`
}

type customerFulfilmentWindowsOutput struct {
	Body CustomerFulfilmentWindowsEnvelope `nameHint:"CustomerFulfilmentWindowsEnvelope"`
}

type OperatorFulfilmentWindowTemplateListRequest struct {
	CatalogScopeHeaders
	Limit  int    `query:"limit" minimum:"1" maximum:"100"`
	Cursor string `query:"cursor,omitempty" maxLength:"512"`
}

type operatorFulfilmentWindowTemplateListInput struct {
	CatalogScopeHeaders
	Limit  int    `query:"limit" minimum:"1" maximum:"100"`
	Cursor string `query:"cursor,omitempty" maxLength:"512"`
}

type OperatorFulfilmentWindowTemplateCreateRequest struct {
	Mode                   string  `json:"mode" required:"true" enum:"delivery"`
	LocalStartMinute       int     `json:"local_start_minute" required:"true" minimum:"0" maximum:"1439"`
	Capacity               int     `json:"capacity" required:"true" minimum:"1"`
	PreparationLeadMinutes *int    `json:"preparation_lead_minutes,omitempty" minimum:"0" maximum:"1440"`
	EffectiveFrom          string  `json:"effective_from" required:"true" format:"date"`
	EffectiveTo            *string `json:"effective_to,omitempty" format:"date"`
	State                  string  `json:"state" required:"true" enum:"enabled,disabled"`
	ExpectedVersion        int64   `json:"expected_version" minimum:"0"`
}

type operatorFulfilmentWindowTemplateCreateInput struct {
	CatalogScopeHeaders
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128"`
	Body           OperatorFulfilmentWindowTemplateCreateRequest
}

type OperatorFulfilmentWindowTemplateResponse struct {
	TemplateID            string     `json:"template_id" format:"uuid"`
	Version               int64      `json:"version" minimum:"1"`
	Mode                  string     `json:"mode" enum:"delivery"`
	LocalStartMinute      int        `json:"local_start_minute" minimum:"0" maximum:"1439"`
	DurationMinutes       int        `json:"duration_minutes" minimum:"120" maximum:"120"`
	Capacity              int        `json:"capacity" minimum:"1"`
	PreparationLeadMinute int        `json:"preparation_lead_minutes" minimum:"0" maximum:"1440"`
	EffectiveFrom         time.Time  `json:"effective_from" format:"date-time"`
	EffectiveTo           *time.Time `json:"effective_to,omitempty" format:"date-time"`
	State                 string     `json:"state" enum:"enabled,disabled"`
}

type OperatorFulfilmentWindowTemplatePage struct {
	Items      []OperatorFulfilmentWindowTemplateResponse `json:"items" nullable:"false"`
	NextCursor string                                     `json:"next_cursor,omitempty"`
}

type operatorFulfilmentWindowTemplateListOutput struct {
	Body OperatorFulfilmentWindowTemplatePage `nameHint:"OperatorFulfilmentWindowTemplatePage"`
}

type OperatorFulfilmentWindowTemplateEnvelopeData struct {
	Template OperatorFulfilmentWindowTemplateResponse `json:"template"`
}

type OperatorFulfilmentWindowTemplateEnvelope struct {
	Data OperatorFulfilmentWindowTemplateEnvelopeData `json:"data"`
}

type operatorFulfilmentWindowTemplateCreateOutput struct {
	Status int                                      `status:"201"`
	Body   OperatorFulfilmentWindowTemplateEnvelope `nameHint:"OperatorFulfilmentWindowTemplateEnvelope"`
}

type CustomerAddressConfirmRequest struct {
	Label        string `json:"label" required:"true" minLength:"1" maxLength:"40"`
	AddressLine1 string `json:"address_line_1" required:"true" minLength:"1" maxLength:"180"`
	AddressLine2 string `json:"address_line_2,omitempty" maxLength:"180"`
	City         string `json:"city" required:"true" minLength:"1" maxLength:"100"`
	State        string `json:"state" required:"true" minLength:"1" maxLength:"100"`
	PostalCode   string `json:"postal_code" required:"true" pattern:"^[0-9]{6}$"`
	LatitudeE7   int32  `json:"latitude_e7" required:"true" minimum:"-900000000" maximum:"900000000" doc:"Explicitly confirmed WGS84 latitude scaled by 1e7."`
	LongitudeE7  int32  `json:"longitude_e7" required:"true" minimum:"-1800000000" maximum:"1800000000" doc:"Explicitly confirmed WGS84 longitude scaled by 1e7."`
}

type customerAddressConfirmInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128"`
	Body           CustomerAddressConfirmRequest
}

type CustomerAddressConfirmResponse struct {
	AddressID             string `json:"address_id" format:"uuid"`
	AddressVersion        int64  `json:"address_version" minimum:"1"`
	DecisionID            string `json:"decision_id" format:"uuid"`
	ServiceabilityVersion int64  `json:"serviceability_version" minimum:"1"`
	StoreID               string `json:"store_id" format:"uuid"`
	OutletID              string `json:"outlet_id" format:"uuid"`
	Serviceable           bool   `json:"serviceable"`
	Reason                string `json:"reason" enum:"within_radius,outside_radius"`
	DistanceMeters        int64  `json:"distance_meters" minimum:"0"`
}

type CustomerAddressConfirmEnvelope struct {
	Data CustomerAddressConfirmResponse `json:"data"`
	Meta ResponseMeta                   `json:"meta"`
}

type customerAddressConfirmOutput struct {
	Body CustomerAddressConfirmEnvelope `nameHint:"CustomerAddressConfirmEnvelope"`
}

type CustomerSelectedAddressResponse struct {
	AddressID             string `json:"address_id" format:"uuid"`
	AddressVersion        int64  `json:"address_version" minimum:"1"`
	Label                 string `json:"label" minLength:"1" maxLength:"40"`
	AddressLine1          string `json:"address_line_1" minLength:"1" maxLength:"180"`
	AddressLine2          string `json:"address_line_2,omitempty" maxLength:"180"`
	City                  string `json:"city" minLength:"1" maxLength:"100"`
	State                 string `json:"state" minLength:"1" maxLength:"100"`
	PostalCode            string `json:"postal_code" pattern:"^[0-9]{6}$"`
	LatitudeE7            int32  `json:"latitude_e7" minimum:"-900000000" maximum:"900000000"`
	LongitudeE7           int32  `json:"longitude_e7" minimum:"-1800000000" maximum:"1800000000"`
	DecisionID            string `json:"decision_id" format:"uuid"`
	ServiceabilityVersion int64  `json:"serviceability_version" minimum:"1"`
	StoreID               string `json:"store_id" format:"uuid"`
	OutletID              string `json:"outlet_id" format:"uuid"`
	Serviceable           bool   `json:"serviceable"`
	Reason                string `json:"reason" enum:"within_radius,outside_radius"`
	DistanceMeters        int64  `json:"distance_meters" minimum:"0"`
}

type CustomerSelectedAddressEnvelope struct {
	Data CustomerSelectedAddressResponse `json:"data"`
	Meta ResponseMeta                    `json:"meta"`
}

type customerSelectedAddressOutput struct {
	Body CustomerSelectedAddressEnvelope `nameHint:"CustomerSelectedAddressEnvelope"`
}

type CustomerLocationAutocompleteRequest struct {
	Query        string `json:"query" required:"true" minLength:"2" maxLength:"120"`
	SessionToken string `json:"session_token" required:"true" format:"uuid" doc:"Client-generated Google Autocomplete session token reused for the selected Place Details call."`
}

type customerLocationAutocompleteInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128"`
	Body           CustomerLocationAutocompleteRequest
}

type CustomerLocationSuggestion struct {
	PlaceID       string `json:"place_id" minLength:"5" maxLength:"256"`
	PrimaryText   string `json:"primary_text" minLength:"1" maxLength:"180"`
	SecondaryText string `json:"secondary_text" maxLength:"256"`
	FullText      string `json:"full_text" minLength:"1" maxLength:"320"`
}

type CustomerLocationAutocompleteResponse struct {
	Suggestions []CustomerLocationSuggestion `json:"suggestions" nullable:"false" maxItems:"5"`
}

type CustomerLocationAutocompleteEnvelope struct {
	Data CustomerLocationAutocompleteResponse `json:"data"`
	Meta ResponseMeta                         `json:"meta"`
}

type customerLocationAutocompleteOutput struct {
	Body CustomerLocationAutocompleteEnvelope `nameHint:"CustomerLocationAutocompleteEnvelope"`
}

type CustomerLocationPlaceDetailsRequest struct {
	PlaceID      string `json:"place_id" required:"true" minLength:"5" maxLength:"256"`
	SessionToken string `json:"session_token" required:"true" format:"uuid"`
}

type customerLocationPlaceDetailsInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128"`
	Body           CustomerLocationPlaceDetailsRequest
}

type CustomerLocationReverseGeocodeRequest struct {
	LatitudeE7  int32 `json:"latitude_e7" required:"true" minimum:"-900000000" maximum:"900000000"`
	LongitudeE7 int32 `json:"longitude_e7" required:"true" minimum:"-1800000000" maximum:"1800000000"`
}

type customerLocationReverseGeocodeInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128"`
	Body           CustomerLocationReverseGeocodeRequest
}

type CustomerLocationResolvedPlaceResponse struct {
	ProviderPlaceID  string `json:"provider_place_id" minLength:"5" maxLength:"256"`
	FormattedAddress string `json:"formatted_address" minLength:"1" maxLength:"320"`
	AddressLine1     string `json:"address_line_1" minLength:"1" maxLength:"180"`
	AddressLine2     string `json:"address_line_2,omitempty" maxLength:"180"`
	City             string `json:"city" maxLength:"100"`
	State            string `json:"state" maxLength:"100"`
	PostalCode       string `json:"postal_code" pattern:"^$|^[0-9]{6}$"`
	LatitudeE7       int32  `json:"latitude_e7" minimum:"-900000000" maximum:"900000000"`
	LongitudeE7      int32  `json:"longitude_e7" minimum:"-1800000000" maximum:"1800000000"`
}

type CustomerLocationResolvedPlaceEnvelope struct {
	Data CustomerLocationResolvedPlaceResponse `json:"data"`
	Meta ResponseMeta                          `json:"meta"`
}

type customerLocationResolvedPlaceOutput struct {
	Body CustomerLocationResolvedPlaceEnvelope `nameHint:"CustomerLocationResolvedPlaceEnvelope"`
}

type OperatorServiceabilityPolicyConfigureRequest struct {
	ExpectedVersion      int64 `json:"expected_version" minimum:"0"`
	CenterLatitudeE7     int32 `json:"center_latitude_e7" minimum:"-900000000" maximum:"900000000"`
	CenterLongitudeE7    int32 `json:"center_longitude_e7" minimum:"-1800000000" maximum:"1800000000"`
	DeliveryRadiusMeters int64 `json:"delivery_radius_meters" minimum:"100" maximum:"100000"`
}

type operatorServiceabilityPolicyConfigureInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128"`
	Body           OperatorServiceabilityPolicyConfigureRequest
}

type OperatorServiceabilityPolicyResponse struct {
	StoreID              string `json:"store_id" format:"uuid"`
	OutletID             string `json:"outlet_id" format:"uuid"`
	Version              int64  `json:"version" minimum:"1"`
	CenterLatitudeE7     int32  `json:"center_latitude_e7" minimum:"-900000000" maximum:"900000000"`
	CenterLongitudeE7    int32  `json:"center_longitude_e7" minimum:"-1800000000" maximum:"1800000000"`
	DeliveryRadiusMeters int64  `json:"delivery_radius_meters" minimum:"100" maximum:"100000"`
}

type OperatorServiceabilityPolicyEnvelope struct {
	Data OperatorServiceabilityPolicyResponse `json:"data"`
	Meta ResponseMeta                         `json:"meta"`
}

type operatorServiceabilityPolicyOutput struct {
	Body OperatorServiceabilityPolicyEnvelope `nameHint:"OperatorServiceabilityPolicyEnvelope"`
}

type OperatorStoreSettingsUpdateRequest struct {
	ExpectedVersion  int64  `json:"expected_version" minimum:"0"`
	LegalName        string `json:"legal_name" minLength:"1" maxLength:"160"`
	SupportPhoneE164 string `json:"support_phone_e164" minLength:"13" maxLength:"13" pattern:"^\\+91[6-9][0-9]{9}$"`
	AddressLine1     string `json:"address_line_1" minLength:"1" maxLength:"180"`
	AddressLine2     string `json:"address_line_2,omitempty" maxLength:"180"`
	City             string `json:"city" minLength:"1" maxLength:"100"`
	State            string `json:"state" minLength:"1" maxLength:"100"`
	PostalCode       string `json:"postal_code" minLength:"6" maxLength:"6" pattern:"^[0-9]{6}$"`
	TimeZone         string `json:"time_zone" enum:"Asia/Kolkata"`
	OpensAtLocal     string `json:"opens_at_local" pattern:"^(?:[01][0-9]|2[0-3]):[0-5][0-9]$"`
	ClosesAtLocal    string `json:"closes_at_local" pattern:"^(?:[01][0-9]|2[0-3]):[0-5][0-9]$"`
}

type OperatorStoreSettingsResponse struct {
	StoreID          string `json:"store_id" format:"uuid"`
	OutletID         string `json:"outlet_id" format:"uuid"`
	Configured       bool   `json:"configured"`
	Version          int64  `json:"version" minimum:"0"`
	LegalName        string `json:"legal_name" maxLength:"160"`
	SupportPhoneE164 string `json:"support_phone_e164" maxLength:"13"`
	AddressLine1     string `json:"address_line_1" maxLength:"180"`
	AddressLine2     string `json:"address_line_2,omitempty" maxLength:"180"`
	City             string `json:"city" maxLength:"100"`
	State            string `json:"state" maxLength:"100"`
	PostalCode       string `json:"postal_code" maxLength:"6"`
	TimeZone         string `json:"time_zone"`
	OpensAtLocal     string `json:"opens_at_local"`
	ClosesAtLocal    string `json:"closes_at_local"`
}

type OperatorStoreSettingsEnvelope struct {
	Data OperatorStoreSettingsResponse `json:"data"`
	Meta ResponseMeta                  `json:"meta"`
}

type operatorStoreSettingsReadInput struct {
	DeviceBindingProof string `header:"X-Device-Binding-Proof" required:"true" minLength:"16" doc:"Current operator device-binding proof."`
}

type operatorStoreSettingsUpdateInput struct {
	DeviceBindingProof string `header:"X-Device-Binding-Proof" required:"true" minLength:"16" doc:"Current operator device-binding proof."`
	IdempotencyKey     string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128"`
	Body               OperatorStoreSettingsUpdateRequest
}

type operatorStoreSettingsOutput struct {
	Body OperatorStoreSettingsEnvelope `nameHint:"OperatorStoreSettingsEnvelope"`
}

type customerCartOutput struct {
	Body CustomerCartEnvelope `nameHint:"CustomerCartEnvelope"`
}

type customerOrderAdmissionInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Stable key for exact replay of this atomic order admission."`
	Body           CustomerOrderAdmissionRequest
}

type CustomerOrderAdmissionResponse struct {
	OrderID          string `json:"order_id" format:"uuid"`
	OrderNumber      string `json:"order_number" minLength:"1" maxLength:"64"`
	Status           string `json:"status" pattern:"^confirmed$"`
	SubtotalPaise    int64  `json:"subtotal_paise" minimum:"0"`
	DeliveryFeePaise int64  `json:"delivery_fee_paise" minimum:"0"`
	TotalPaise       int64  `json:"total_paise" minimum:"0"`
	CODDuePaise      int64  `json:"cod_due_paise" minimum:"0" doc:"Amount due in cash at delivery."`
}

type CustomerOrderAdmissionEnvelope struct {
	Data CustomerOrderAdmissionResponse `json:"data"`
	Meta ResponseMeta                   `json:"meta"`
}

type customerOrderAdmissionOutput struct {
	Status int                            `status:"201"`
	Body   CustomerOrderAdmissionEnvelope `nameHint:"CustomerOrderAdmissionEnvelope"`
}

type OrderListRequest struct{}

type orderListInput struct{}

type FulfilmentActionRequest struct {
	Action        string `json:"action" required:"true" enum:"picker_claim,line_picked,line_unavailable,pack,rider_claim,rider_pickup,out_for_delivery,cod_collected,delivered,delivery_failed"`
	OrderLineID   string `json:"order_line_id,omitempty" format:"uuid" doc:"Required only for a picker line decision."`
	CODPaise      int64  `json:"cod_paise,omitempty" minimum:"0" doc:"Required only when recording exact COD collection."`
	FailureReason string `json:"failure_reason,omitempty" enum:"customer_unavailable,address_unreachable,customer_refused" doc:"Allowlisted only for delivery_failed."`
}

type fulfilmentActionInput struct {
	OrderID        string `path:"order_id" required:"true" format:"uuid"`
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128"`
	Body           FulfilmentActionRequest
}

type OrderLineProjectionResponse struct {
	OrderLineID      string         `json:"order_line_id" format:"uuid"`
	ListingID        string         `json:"listing_id" format:"uuid"`
	ProductID        string         `json:"product_id" format:"uuid"`
	ApprovedName     string         `json:"approved_name" minLength:"1" maxLength:"180"`
	PackSnapshot     map[string]any `json:"pack_snapshot"`
	Quantity         int32          `json:"quantity" minimum:"1" maximum:"99"`
	UnitPricePaise   int64          `json:"unit_price_paise" minimum:"0"`
	DisplayUnitPrice string         `json:"display_unit_price" pattern:"^₹[0-9]+\\.[0-9]{2}$"`
	LineTotalPaise   int64          `json:"line_total_paise" minimum:"0"`
	DisplayLineTotal string         `json:"display_line_total" pattern:"^₹[0-9]+\\.[0-9]{2}$"`
	State            string         `json:"state" enum:"reserved,picked,unavailable,released,fulfilled"`
}

type OrderProjectionResponse struct {
	OrderID             string                        `json:"order_id" format:"uuid"`
	OrderNumber         string                        `json:"order_number" minLength:"1" maxLength:"64"`
	StoreName           string                        `json:"store_name" minLength:"1" maxLength:"180"`
	Status              string                        `json:"status" enum:"confirmed,scheduled,picking,packed,rider_claimed,out_for_delivery,delivered,cancelled,delivery_failed"`
	PaymentMethod       string                        `json:"payment_method" enum:"cod"`
	SubtotalPaise       int64                         `json:"subtotal_paise" minimum:"0"`
	DisplaySubtotal     string                        `json:"display_subtotal" pattern:"^₹[0-9]+\\.[0-9]{2}$"`
	DeliveryFeePaise    int64                         `json:"delivery_fee_paise" minimum:"0"`
	DisplayDeliveryFee  string                        `json:"display_delivery_fee" pattern:"^₹[0-9]+\\.[0-9]{2}$"`
	TotalPaise          int64                         `json:"total_paise" minimum:"0"`
	DisplayTotal        string                        `json:"display_total" pattern:"^₹[0-9]+\\.[0-9]{2}$"`
	CODDuePaise         int64                         `json:"cod_due_paise" minimum:"0"`
	DisplayCODDue       string                        `json:"display_cod_due" pattern:"^₹[0-9]+\\.[0-9]{2}$"`
	AddressSnapshot     map[string]any                `json:"address_snapshot,omitempty" doc:"Own customer address, or claimed rider address after pickup; omitted from other projections."`
	WindowSnapshot      map[string]any                `json:"window_snapshot"`
	Lines               []OrderLineProjectionResponse `json:"lines" nullable:"false" maxItems:"99"`
	PickerTaskID        string                        `json:"picker_task_id,omitempty" format:"uuid"`
	PickerTaskState     string                        `json:"picker_task_state,omitempty" enum:"available,claimed,packed,cancelled"`
	DeliveryTaskID      string                        `json:"delivery_task_id,omitempty" format:"uuid"`
	DeliveryTaskState   string                        `json:"delivery_task_state,omitempty" enum:"available,claimed,picked_up,out_for_delivery,delivered,failed"`
	CODCollectedPaise   int64                         `json:"cod_collected_paise" minimum:"0"`
	DisplayCODCollected string                        `json:"display_cod_collected" pattern:"^₹[0-9]+\\.[0-9]{2}$"`
	Version             int64                         `json:"version" minimum:"1"`
	AdmittedAt          string                        `json:"admitted_at" format:"date-time"`
	UpdatedAt           string                        `json:"updated_at" format:"date-time"`
}

type OrderListEnvelope struct {
	Data []OrderProjectionResponse `json:"data" nullable:"false" maxItems:"100"`
	Meta ResponseMeta              `json:"meta"`
}

type orderListOutput struct {
	Body OrderListEnvelope `nameHint:"OrderListEnvelope"`
}

type FulfilmentActionResponse struct {
	OrderID           string `json:"order_id" format:"uuid"`
	OrderNumber       string `json:"order_number" minLength:"1" maxLength:"64"`
	Status            string `json:"status" enum:"confirmed,scheduled,picking,packed,rider_claimed,out_for_delivery,delivered,cancelled,delivery_failed"`
	CODDuePaise       int64  `json:"cod_due_paise" minimum:"0"`
	CODCollectedPaise int64  `json:"cod_collected_paise" minimum:"0"`
	TaskState         string `json:"task_state" enum:"available,claimed,packed,cancelled,picked_up,out_for_delivery,delivered,failed"`
	Version           int64  `json:"version" minimum:"1"`
}

type FulfilmentActionEnvelope struct {
	Data FulfilmentActionResponse `json:"data"`
	Meta ResponseMeta             `json:"meta"`
}

type fulfilmentActionOutput struct {
	Body FulfilmentActionEnvelope `nameHint:"FulfilmentActionEnvelope"`
}

type CatalogSnapshotRequest struct {
	StoreID                string `json:"store_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	OutletID               string `json:"outlet_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	ListingID              string `json:"listing_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	ExpectedListingVersion int64  `json:"expected_listing_version,omitempty" minimum:"0" doc:"Rejects stale listing facts when supplied."`
	ExpectedStockVersion   int64  `json:"expected_stock_version,omitempty" minimum:"0" doc:"Rejects stale stock facts when supplied."`
	RequestedQuantity      string `json:"requested_quantity" required:"true" pattern:"^[0-9]+\\.[0-9]{3}$" example:"1.000" doc:"Fixed-scale decimal checkout quantity string."`
	SourceAuthority        string `json:"source_authority,omitempty" enum:"zapna_published_catalog" doc:"Checkout snapshots are authoritative only from the Zapna published catalog."`
	SourceRef              string `json:"source_ref,omitempty" minLength:"9" maxLength:"160" pattern:"^listing:[A-Za-z0-9][A-Za-z0-9_-]{0,127}$" doc:"Opaque safe listing reference only; not a raw source row or provider object."`
	IdempotencyKeyHash     string `json:"idempotency_key_hash,omitempty" minLength:"71" maxLength:"71" pattern:"^sha256:[0-9a-f]{64}$"`
}

type CatalogSnapshotProductResponse struct {
	ProductID     string  `json:"product_id" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	DisplayName   string  `json:"display_name" minLength:"1" maxLength:"180"`
	Brand         *string `json:"brand,omitempty" maxLength:"120"`
	PackSize      string  `json:"pack_size" minLength:"1" maxLength:"80"`
	UnitOfMeasure string  `json:"unit_of_measure" minLength:"1" maxLength:"24"`
	Barcode       *string `json:"barcode,omitempty" maxLength:"64" doc:"Product barcode identity only; no raw source payload."`
	LocalSKU      *string `json:"local_sku,omitempty" maxLength:"80"`
	ImageUploadID *string `json:"image_upload_id,omitempty" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$" doc:"Upload reference ID only; no object keys or signed URLs."`
}

type CatalogSnapshot struct {
	ListingID      string                         `json:"listing_id" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	Product        CatalogSnapshotProductResponse `json:"product"`
	Category       CatalogListingCategoryResponse `json:"category"`
	Price          CatalogListingPriceResponse    `json:"price"`
	Stock          CatalogListingStockResponse    `json:"stock"`
	IsOrderable    bool                           `json:"is_orderable"`
	ListingVersion int64                          `json:"listing_version" minimum:"0"`
	SourceRefs     []CatalogSourceRef             `json:"source_refs" nullable:"false" maxItems:"4" doc:"Safe source import run references only."`
	SnapshotHash   string                         `json:"snapshot_hash" minLength:"71" maxLength:"71" pattern:"^sha256:[0-9a-f]{64}$"`
}

type CatalogSnapshotResponse struct {
	Snapshot CatalogSnapshot `json:"snapshot"`
}

type CatalogSnapshotEnvelope struct {
	Data CatalogSnapshotResponse `json:"data"`
	Meta ResponseMeta            `json:"meta"`
}

type CatalogVisibilityRequest struct {
	StoreID                string `json:"store_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	OutletID               string `json:"outlet_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	ListingID              string `json:"listing_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	Action                 string `json:"action" required:"true" enum:"hide,unhide,pause" doc:"Narrow post-publish visibility action; it cannot change product, price, stock, image, or import facts."`
	ReasonCode             string `json:"reason_code" required:"true" enum:"inventory_review,incident_response,stock_unavailable,quality_hold,compliance_hold,catalog_correction,seasonal_pause,operator_review" doc:"Closed operational reason code only; free-form operator text is not accepted."`
	ExpectedListingVersion int64  `json:"expected_listing_version" required:"true" minimum:"1" doc:"Required optimistic-lock version for the current listing."`
	IdempotencyKeyHash     string `json:"idempotency_key_hash,omitempty" minLength:"71" maxLength:"71" pattern:"^sha256:[0-9a-f]{64}$" doc:"Optional echo of Idempotency-Key hash; when sent it must match the request header and does not affect replay identity."`
}

type CatalogVisibilityListingResponse struct {
	ListingID         string `json:"listing_id" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	PreviousStatus    string `json:"previous_status" enum:"published,hidden"`
	Status            string `json:"status" enum:"published,hidden"`
	IsOrderable       bool   `json:"is_orderable"`
	Version           int64  `json:"version" minimum:"1"`
	SourceImportRunID string `json:"source_import_run_id" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
}

type CatalogVisibilityResponse struct {
	Listing       CatalogVisibilityListingResponse `json:"listing"`
	AuditEventRef string                           `json:"audit_event_ref" minLength:"71" maxLength:"71" pattern:"^sha256:[0-9a-f]{64}$"`
}

type CatalogVisibilityEnvelope struct {
	Data CatalogVisibilityResponse `json:"data"`
	Meta ResponseMeta              `json:"meta"`
}

type CatalogPrimaryImageRequest struct {
	StoreID                string `json:"store_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	OutletID               string `json:"outlet_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	ListingID              string `json:"listing_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	ImageUploadID          string `json:"image_upload_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$" doc:"A V2-029 product-image upload that has passed scanning, metadata stripping, safe transformation, and readiness checks."`
	ExpectedListingVersion int64  `json:"expected_listing_version" required:"true" minimum:"1" doc:"Required optimistic-lock version for the current listing."`
}

type CatalogPrimaryImageListingResponse struct {
	ListingID         string `json:"listing_id" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	ProductID         string `json:"product_id" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	ImageUploadID     string `json:"image_upload_id" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	PrimaryImageRef   string `json:"primary_image_ref" minLength:"1" maxLength:"2048"`
	PrimaryImageState string `json:"primary_image_state" enum:"ready"`
	Status            string `json:"status" enum:"published,hidden"`
	IsOrderable       bool   `json:"is_orderable"`
	Version           int64  `json:"version" minimum:"1"`
	SourceImportRunID string `json:"source_import_run_id" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
}

type CatalogPrimaryImageResponse struct {
	Listing       CatalogPrimaryImageListingResponse `json:"listing"`
	AuditEventRef string                             `json:"audit_event_ref" minLength:"71" maxLength:"71" pattern:"^sha256:[0-9a-f]{64}$"`
}

type CatalogPrimaryImageEnvelope struct {
	Data CatalogPrimaryImageResponse `json:"data"`
	Meta ResponseMeta                `json:"meta"`
}

type OperatorCatalogListing struct {
	ListingID         string `json:"listing_id" minLength:"36" maxLength:"36" format:"uuid"`
	ProductID         string `json:"product_id" minLength:"36" maxLength:"36" format:"uuid"`
	CategoryID        string `json:"category_id" minLength:"36" maxLength:"36" format:"uuid"`
	CategoryName      string `json:"category_name" minLength:"1" maxLength:"240"`
	StockSnapshotID   string `json:"stock_snapshot_id,omitempty" minLength:"36" maxLength:"36" format:"uuid"`
	DisplayName       string `json:"display_name" minLength:"1" maxLength:"240"`
	Brand             string `json:"brand,omitempty" maxLength:"160"`
	PackSize          string `json:"pack_size" minLength:"1" maxLength:"80"`
	UnitOfMeasure     string `json:"unit_of_measure" minLength:"1" maxLength:"32"`
	LocalSKU          string `json:"local_sku,omitempty" maxLength:"160"`
	ImageUploadID     string `json:"image_upload_id,omitempty" format:"uuid"`
	MRPPaise          *int32 `json:"mrp_paise,omitempty" minimum:"0"`
	SellingPricePaise *int32 `json:"selling_price_paise,omitempty" minimum:"0"`
	AvailableStock    string `json:"available_stock,omitempty" pattern:"^[0-9]+\\.[0-9]{3}$"`
	StockState        string `json:"stock_state,omitempty" enum:"unknown,in_stock,low_stock,out_of_stock,paused"`
	PrimaryImageState string `json:"primary_image_state" enum:"pending,ready,blocked"`
	Status            string `json:"status" enum:"draft,published,hidden,out_of_stock,archived"`
	IsOrderable       bool   `json:"is_orderable"`
	Version           int64  `json:"version" minimum:"1"`
	StockVersion      int64  `json:"stock_version,omitempty" minimum:"1"`
	SourceImportRunID string `json:"source_import_run_id" format:"uuid"`
}

type OperatorCatalogResponse struct {
	Listings   []OperatorCatalogListing `json:"listings" nullable:"false" maxItems:"200"`
	NextCursor string                   `json:"next_cursor,omitempty" format:"uuid"`
	HasMore    bool                     `json:"has_more"`
}

type OperatorCatalogEnvelope struct {
	Data OperatorCatalogResponse `json:"data"`
	Meta ResponseMeta            `json:"meta"`
}

type CatalogPublishApplyRequest struct {
	StoreID              string                   `json:"store_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	OutletID             string                   `json:"outlet_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	SourceImportRunID    string                   `json:"source_import_run_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	Approved             bool                     `json:"approved" required:"true"`
	ApprovedEvidenceRef  string                   `json:"approved_evidence_ref" required:"true" minLength:"10" maxLength:"160" pattern:"^approval:[A-Za-z0-9][A-Za-z0-9_-]{0,127}$"`
	ApprovedEvidenceHash string                   `json:"approved_evidence_hash" required:"true" minLength:"71" maxLength:"71" pattern:"^sha256:[0-9a-f]{64}$"`
	ApprovedByActorID    string                   `json:"approved_by_actor_id" required:"true" minLength:"1" maxLength:"128" pattern:"^([0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}|(owner|manager|operator|tenant_member|platform_member|human):[A-Za-z0-9][A-Za-z0-9_-]{0,127})$"`
	ApprovedAt           time.Time                `json:"approved_at" required:"true" format:"date-time"`
	IdempotencyKeyHash   string                   `json:"idempotency_key_hash,omitempty" minLength:"71" maxLength:"71" pattern:"^sha256:[0-9a-f]{64}$"`
	Rows                 []CatalogPublishApplyRow `json:"rows" required:"true" nullable:"false" minItems:"1" maxItems:"1000"`
}

type CatalogPublishApplyRow struct {
	Category CatalogPublishCategoryInput `json:"category" required:"true"`
	Product  CatalogPublishProductInput  `json:"product" required:"true"`
	Listing  CatalogPublishListingInput  `json:"listing" required:"true"`
	Stock    CatalogPublishStockInput    `json:"stock" required:"true"`
}

type CatalogPublishCategoryInput struct {
	CategoryID       string `json:"category_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	ParentCategoryID string `json:"parent_category_id,omitempty" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	DisplayName      string `json:"display_name" required:"true" minLength:"1" maxLength:"120"`
	SortOrder        int32  `json:"sort_order" minimum:"0"`
	Status           string `json:"status" required:"true" enum:"active,hidden"`
}

type CatalogPublishProductInput struct {
	ProductID     string `json:"product_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	DisplayName   string `json:"display_name" required:"true" minLength:"1" maxLength:"180"`
	Brand         string `json:"brand,omitempty" maxLength:"120"`
	PackSize      string `json:"pack_size" required:"true" minLength:"1" maxLength:"80"`
	UnitOfMeasure string `json:"unit_of_measure" required:"true" minLength:"1" maxLength:"24"`
	Barcode       string `json:"barcode,omitempty" maxLength:"64"`
	LocalSKU      string `json:"local_sku,omitempty" maxLength:"80"`
	ImageUploadID string `json:"image_upload_id,omitempty" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$" doc:"Upload reference ID only; no object keys or signed URLs."`
	Status        string `json:"status" required:"true" enum:"draft,published,hidden,archived"`
}

type CatalogPublishListingInput struct {
	ListingID         string `json:"listing_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	ProductID         string `json:"product_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	CategoryID        string `json:"category_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	MRPPaise          *int64 `json:"mrp_paise,omitempty" minimum:"0" maximum:"2147483647" doc:"Integer paise. Never rupees or floats."`
	SellingPricePaise *int64 `json:"selling_price_paise,omitempty" minimum:"0" maximum:"2147483647" doc:"Integer paise. Never rupees or floats."`
	IsOrderable       bool   `json:"is_orderable"`
	Status            string `json:"status" required:"true" enum:"draft,published,hidden,out_of_stock,archived"`
	Version           int64  `json:"version" minimum:"1"`
}

type CatalogPublishStockInput struct {
	StockSnapshotID   string    `json:"stock_snapshot_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	ListingID         string    `json:"listing_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	QuantityAvailable string    `json:"quantity_available" required:"true" pattern:"^[0-9]+\\.[0-9]{3}$" doc:"Fixed-scale decimal quantity string."`
	StockState        string    `json:"stock_state" required:"true" enum:"unknown,in_stock,low_stock,out_of_stock,paused"`
	FreshnessAt       time.Time `json:"freshness_at" required:"true" format:"date-time"`
	Version           int64     `json:"version" minimum:"1"`
}

type CatalogPublishApplyResponse struct {
	PublishLedgerID   string                       `json:"publish_ledger_id" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	SourceImportRunID string                       `json:"source_import_run_id" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	Classification    string                       `json:"classification" enum:"applied,repair_required"`
	BeforeHash        string                       `json:"before_hash" minLength:"71" maxLength:"71" pattern:"^sha256:[0-9a-f]{64}$"`
	AfterHash         string                       `json:"after_hash" minLength:"71" maxLength:"71" pattern:"^sha256:[0-9a-f]{64}$"`
	RowCounts         CatalogPublishApplyRowCounts `json:"row_counts"`
	MutationCounts    CatalogPublishMutationCounts `json:"mutation_counts"`
	Warnings          []CatalogPublishApplyWarning `json:"warnings" nullable:"false" maxItems:"32"`
	AppliedAt         string                       `json:"applied_at" format:"date-time"`
}

type CatalogPublishMutationCounts struct {
	Created CatalogPublishApplyRowCounts `json:"created"`
	Updated CatalogPublishApplyRowCounts `json:"updated"`
}

type CatalogPublishApplyRowCounts struct {
	Category int32 `json:"category" minimum:"0"`
	Product  int32 `json:"product" minimum:"0"`
	Listing  int32 `json:"listing" minimum:"0"`
	Stock    int32 `json:"stock" minimum:"0"`
}

type CatalogPublishApplyWarning struct {
	Code   string `json:"code" enum:"catalog.duplicate_barcode_same_scope,catalog.duplicate_local_sku_same_scope"`
	Count  int    `json:"count" minimum:"1"`
	Detail string `json:"detail" maxLength:"80"`
}

type CatalogPublishApplyEnvelope struct {
	Data CatalogPublishApplyResponse `json:"data"`
	Meta ResponseMeta                `json:"meta"`
}

type catalogCategoryListOutput struct {
	Body CatalogCategoryListEnvelope `nameHint:"CatalogCategoryListEnvelope"`
}

type catalogListingListOutput struct {
	Body CatalogListingListEnvelope `nameHint:"CatalogListingListEnvelope"`
}

type catalogListingDetailOutput struct {
	Body CatalogListingDetailEnvelope `nameHint:"CatalogListingDetailEnvelope"`
}

type catalogPublishApplyInput struct {
	IdempotencyKey     string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this approved catalog publish apply request."`
	InternalAPIVersion string `header:"X-Internal-API-Version" required:"true" enum:"1" doc:"Closed internal catalog-publish contract version."`
	Body               CatalogPublishApplyRequest
}

type catalogSnapshotInput struct {
	ListingID          string `path:"listing_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$" doc:"Opaque listing UUID for the published catalog row to snapshot."`
	InternalAPIVersion string `header:"X-Internal-API-Version" required:"true" enum:"1" doc:"Internal API contract version required for staging and production internal callers."`
	IdempotencyKey     string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this checkout snapshot request."`
	Body               CatalogSnapshotRequest
}

type catalogPublishApplyOutput struct {
	Status                   int                         `status:"202"`
	ZapnaIdempotencyReplayed string                      `header:"X-Zapna-Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	IdempotencyReplayed      string                      `header:"Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	Body                     CatalogPublishApplyEnvelope `nameHint:"CatalogPublishApplyEnvelope"`
}

type catalogSnapshotOutput struct {
	ZapnaIdempotencyReplayed string                  `header:"X-Zapna-Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	IdempotencyReplayed      string                  `header:"Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	Body                     CatalogSnapshotEnvelope `nameHint:"CatalogSnapshotEnvelope"`
}

type catalogVisibilityInput struct {
	ListingID      string `path:"listing_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$" doc:"Opaque listing UUID for the existing published catalog row."`
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this visibility overlay request."`
	Body           CatalogVisibilityRequest
}

type catalogVisibilityOutput struct {
	ZapnaIdempotencyReplayed string                    `header:"X-Zapna-Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	IdempotencyReplayed      string                    `header:"Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	Body                     CatalogVisibilityEnvelope `nameHint:"CatalogVisibilityEnvelope"`
}

type catalogPrimaryImageInput struct {
	ListingID      string `path:"listing_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$" doc:"Opaque listing UUID for the existing imported catalogue row."`
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this image attachment request."`
	Body           CatalogPrimaryImageRequest
}

type catalogPrimaryImageOutput struct {
	ZapnaIdempotencyReplayed string                      `header:"X-Zapna-Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	IdempotencyReplayed      string                      `header:"Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	Body                     CatalogPrimaryImageEnvelope `nameHint:"CatalogPrimaryImageEnvelope"`
}

type operatorCatalogListInput struct {
	Limit          int    `query:"limit" default:"50" minimum:"1" maximum:"200"`
	AfterListingID string `query:"after_listing_id,omitempty" format:"uuid"`
}

type operatorCatalogListOutput struct {
	Body OperatorCatalogEnvelope `nameHint:"OperatorCatalogEnvelope"`
}

type uploadScopeHeaders struct {
	StoreID  string `header:"X-Zapna-Store-ID" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$" doc:"Authoritative store scope within the authenticated tenant membership."`
	OutletID string `header:"X-Zapna-Outlet-ID" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$" doc:"Authoritative outlet scope within the authenticated tenant membership."`
}

// ImportParserScopeHeaders names the existing scope contract so Huma includes
// its fields when the parser documentation routes embed it.
type ImportParserScopeHeaders uploadScopeHeaders

type InternalTenantScopeHeaders struct {
	HeaderTenantID string `header:"X-Zapna-Tenant-ID" required:"true" format:"uuid" doc:"Exact tenant scope bound to the service token."`
	HeaderStoreID  string `header:"X-Zapna-Store-ID" required:"true" format:"uuid" doc:"Exact store scope bound to the service token."`
	HeaderOutletID string `header:"X-Zapna-Outlet-ID" required:"true" format:"uuid" doc:"Exact outlet scope bound to the service token."`
}

type createUploadInput struct {
	uploadScopeHeaders
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key whose exact replay reuses the upload identity and refreshes only the short-lived transfer target."`
	Body           uploadcontract.CreateUploadRequest
}

type createFreshProduceSheetUploadInput struct {
	StoreID        string `header:"X-Zapna-Store-ID" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$" doc:"Authoritative store scope within the authenticated tenant membership."`
	OutletID       string `header:"X-Zapna-Outlet-ID" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$" doc:"Authoritative outlet scope within the authenticated tenant membership."`
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key whose exact replay reuses the upload identity and refreshes only the short-lived transfer target."`
	Body           uploadcontract.CreateFreshProduceSheetUploadRequest
}

type emptyUploadMutationRequest struct{}

type finalizeUploadInput struct {
	uploadScopeHeaders
	UploadID       string `path:"upload_id" required:"true" format:"uuid"`
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128"`
	Body           emptyUploadMutationRequest
}

type cancelUploadInput struct {
	uploadScopeHeaders
	UploadID       string `path:"upload_id" required:"true" format:"uuid"`
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128"`
	Body           emptyUploadMutationRequest
}

type getUploadMetadataInput struct {
	UploadID      string `path:"upload_id" required:"true" format:"uuid"`
	StoreID       string `header:"X-Zapna-Store-ID" required:"false" format:"uuid" doc:"Tenant-member store scope. Exact support-case access derives scope server-side and omits this header."`
	OutletID      string `header:"X-Zapna-Outlet-ID" required:"false" format:"uuid" doc:"Tenant-member outlet scope. Exact support-case access derives scope server-side and omits this header."`
	SupportCaseID string `header:"X-Zapna-Support-Case-ID" required:"false" format:"uuid" doc:"Untrusted exact-case lookup key accepted only for server-classified support or security actors."`
}

type CreateUploadEnvelope struct {
	Data uploadcontract.CreateUploadResponse `json:"data"`
	Meta ResponseMeta                        `json:"meta"`
}

type UploadMetadataEnvelope struct {
	Data uploadcontract.SafeMetadata `json:"data"`
	Meta ResponseMeta                `json:"meta"`
}

type StockSheetReadinessEnvelope struct {
	Data uploadcontract.StockSheetReadiness `json:"data"`
	Meta ResponseMeta                       `json:"meta"`
}

type ProductImageReadinessEnvelope struct {
	Data uploadcontract.ProductImageReadiness `json:"data"`
	Meta ResponseMeta                         `json:"meta"`
}

type uploadReadinessInput struct {
	InternalTenantScopeHeaders
	UploadID           string `path:"upload_id" required:"true" format:"uuid"`
	InternalAPIVersion string `header:"X-Internal-API-Version" required:"true" enum:"1" doc:"Closed internal upload-readiness contract version."`
}

type stockSheetReadinessOutput struct {
	CacheControl string                      `header:"Cache-Control"`
	Body         StockSheetReadinessEnvelope `nameHint:"StockSheetReadinessEnvelope"`
}

type productImageReadinessOutput struct {
	CacheControl string                        `header:"Cache-Control"`
	Body         ProductImageReadinessEnvelope `nameHint:"ProductImageReadinessEnvelope"`
}

type uploadVariantOriginInput struct {
	VariantRef         string `path:"variant_ref" required:"true" minLength:"64" maxLength:"64" pattern:"^[0-9a-f]{64}$"`
	InternalAPIVersion string `header:"X-Internal-API-Version" required:"true" enum:"1" doc:"Closed internal variant-origin contract version."`
}

type uploadVariantOriginOutput struct {
	CacheControl  string `header:"Cache-Control"`
	ContentType   string `header:"Content-Type"`
	ContentLength int64  `header:"Content-Length"`
	ETag          string `header:"ETag"`
	Body          []byte
}

type uploadVariantAuthorizeOutput struct {
	Status       int    `status:"204"`
	CacheControl string `header:"Cache-Control"`
}

type createUploadOutput struct {
	Status                   int                  `status:"201"`
	CacheControl             string               `header:"Cache-Control"`
	ZapnaIdempotencyReplayed string               `header:"X-Zapna-Idempotency-Replayed"`
	IdempotencyReplayed      string               `header:"Idempotency-Replayed"`
	Body                     CreateUploadEnvelope `nameHint:"CreateUploadEnvelope"`
}

type uploadMetadataOutput struct {
	CacheControl string                 `header:"Cache-Control"`
	Body         UploadMetadataEnvelope `nameHint:"UploadMetadataEnvelope"`
}

const (
	importParserUUIDPattern   = `^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`
	importParserDigestPattern = `^sha256:[0-9a-f]{64}$`
	sampleImportParserDigest  = "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
)

type ImportParserUUID string

func (ImportParserUUID) Schema(huma.Registry) *huma.Schema {
	minLength, maxLength := 36, 36
	return &huma.Schema{
		Type:      huma.TypeString,
		Format:    "uuid",
		MinLength: &minLength,
		MaxLength: &maxLength,
		Pattern:   importParserUUIDPattern,
		Examples:  []any{"00000000-0000-4000-8000-000000000000"},
	}
}

type ImportParserDigest string

func (ImportParserDigest) Schema(huma.Registry) *huma.Schema {
	minLength, maxLength := 71, 71
	return &huma.Schema{
		Type:      huma.TypeString,
		MinLength: &minLength,
		MaxLength: &maxLength,
		Pattern:   importParserDigestPattern,
		Examples:  []any{sampleImportParserDigest},
	}
}

type ImportParserRunState string

func (ImportParserRunState) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{
		Type: huma.TypeString,
		Enum: []any{
			"created",
			"upload_verified",
			"parsing",
			"staged",
			"failed_upload_not_ready",
			"failed_unsafe_file",
			"failed_parser_error",
			"cancelled",
			"superseded",
		},
	}
}

type ImportParserSourceFormat string

func (ImportParserSourceFormat) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: huma.TypeString, Enum: []any{"csv", "xlsx"}}
}

type ImportParserImportKind string

func (ImportParserImportKind) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: huma.TypeString, Enum: []any{"stock_sheet", "fresh_produce_sheet"}}
}

type ImportParserRowState string

func (ImportParserRowState) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: huma.TypeString, Enum: []any{"staged", "parser_error", "ignored_blank"}}
}

type CreateImportParseRunRequest struct {
	UploadID        ImportParserUUID `json:"upload_id"`
	StoreID         ImportParserUUID `json:"store_id"`
	OutletID        ImportParserUUID `json:"outlet_id"`
	SourceSheetName string           `json:"source_sheet_name,omitempty" minLength:"1" maxLength:"200"`
	HeaderRowNumber uint64           `json:"header_row_number,omitempty" minimum:"1" maximum:"25"`
}

type ImportParseRunCreated struct {
	ParseRunID    ImportParserUUID         `json:"parse_run_id"`
	UploadID      ImportParserUUID         `json:"upload_id"`
	State         ImportParserRunState     `json:"state"`
	SourceFormat  ImportParserSourceFormat `json:"source_format"`
	ImportKind    ImportParserImportKind   `json:"import_kind"`
	ParserVersion string                   `json:"parser_version"`
	Version       uint64                   `json:"version,omitempty" minimum:"1"`
}

type CreateImportParseRunEnvelope struct {
	Data ImportParseRunCreated `json:"data"`
	Meta ResponseMeta          `json:"meta"`
}

type ImportParseRunSummary struct {
	ParseRunID     ImportParserUUID         `json:"parse_run_id"`
	UploadID       ImportParserUUID         `json:"upload_id"`
	UploadSHA256   ImportParserDigest       `json:"upload_sha256"`
	ParserVersion  string                   `json:"parser_version"`
	Version        uint64                   `json:"version,omitempty" minimum:"1"`
	State          ImportParserRunState     `json:"state"`
	SourceFormat   ImportParserSourceFormat `json:"source_format"`
	ImportKind     ImportParserImportKind   `json:"import_kind"`
	RowCountTotal  int32                    `json:"row_count_total"`
	RowCountStaged int32                    `json:"row_count_staged"`
	RowCountError  int32                    `json:"row_count_error"`
	StartedAt      *time.Time               `json:"started_at,omitempty"`
	CompletedAt    *time.Time               `json:"completed_at,omitempty"`
	CreatedAt      time.Time                `json:"created_at"`
	UpdatedAt      time.Time                `json:"updated_at"`
}

type ImportParseRunSummaryEnvelope struct {
	Data ImportParseRunSummary `json:"data"`
	Meta ResponseMeta          `json:"meta"`
}

type ListImportParseRunRowsRequest struct {
	Cursor     string `query:"cursor" required:"false" maxLength:"4096" doc:"Opaque signed cursor bound to the parse run and caller scope."`
	Limit      int    `query:"limit" required:"false" minimum:"1" maximum:"99" doc:"Page size. Defaults to 25."`
	IncludeRaw bool   `query:"include_raw" required:"false" doc:"Requests raw values when the guard, capability, and object authorization allow them."`
}

type ImportParseRunSafeParserError struct {
	Code      string `json:"code"`
	FieldPath string `json:"field_path"`
}

type ImportParseRunRow struct {
	StagedRowID      ImportParserUUID                `json:"staged_row_id"`
	SourceSheetName  string                          `json:"source_sheet_name"`
	SourceRowNumber  int32                           `json:"source_row_number"`
	SourceColumns    []string                        `json:"source_columns" nullable:"false"`
	RawValues        map[string]string               `json:"raw_values,omitempty"`
	NormalizedValues map[string]*string              `json:"normalized_values"`
	ParserErrors     []ImportParseRunSafeParserError `json:"parser_errors" nullable:"false"`
	RowHash          ImportParserDigest              `json:"row_hash"`
	RowState         ImportParserRowState            `json:"row_state"`
	CreatedAt        time.Time                       `json:"created_at"`
}

type ImportParseRunRowsData struct {
	ImportKind ImportParserImportKind `json:"import_kind"`
	Rows       []ImportParseRunRow    `json:"rows" nullable:"false"`
	Page       PageMetadata           `json:"page"`
}

type ImportParseRunRowsEnvelope struct {
	Data ImportParseRunRowsData `json:"data"`
	Meta ResponseMeta           `json:"meta"`
}

type ImportParseRunSafeValue struct {
	Name        string             `json:"name"`
	Value       string             `json:"value,omitempty"`
	RemovedCode string             `json:"removed_code,omitempty"`
	RemovedHash ImportParserDigest `json:"removed_hash,omitempty"`
}

type ImportParseRunSampleRow struct {
	StagedRowRef     ImportParserUUID          `json:"staged_row_ref"`
	Headers          []ImportParseRunSafeValue `json:"headers" nullable:"false"`
	Candidates       []ImportParseRunSafeValue `json:"candidates" nullable:"false"`
	ParserErrorCodes []string                  `json:"parser_error_codes" nullable:"false"`
	RowHash          ImportParserDigest        `json:"row_hash"`
}

type ImportParseRunSample struct {
	ParseRunID        ImportParserUUID          `json:"parse_run_id"`
	UploadSHA256      ImportParserDigest        `json:"upload_sha256"`
	ParserVersion     string                    `json:"parser_version"`
	SourceFormat      ImportParserSourceFormat  `json:"source_format"`
	ImportKind        ImportParserImportKind    `json:"import_kind"`
	RowCountStaged    int32                     `json:"row_count_staged"`
	Rows              []ImportParseRunSampleRow `json:"rows" nullable:"false"`
	SampleHash        ImportParserDigest        `json:"sample_hash"`
	InputSnapshotHash ImportParserDigest        `json:"input_snapshot_hash"`
}

type ImportParseRunSampleEnvelope struct {
	Data ImportParseRunSample `json:"data"`
	Meta ResponseMeta         `json:"meta"`
}

type ImportParseRunHandoffRow struct {
	StagedRowRef     ImportParserUUID          `json:"staged_row_ref"`
	RowHash          ImportParserDigest        `json:"row_hash"`
	RowState         ImportParserRowState      `json:"row_state"`
	Candidates       []ImportParseRunSafeValue `json:"candidates" nullable:"false"`
	ParserErrorCodes []string                  `json:"parser_error_codes" nullable:"false"`
}

type ImportParseRunHandoff struct {
	ParseRunID     ImportParserUUID           `json:"parse_run_id"`
	UploadSHA256   ImportParserDigest         `json:"upload_sha256"`
	ParserVersion  string                     `json:"parser_version"`
	SourceFormat   ImportParserSourceFormat   `json:"source_format"`
	ImportKind     ImportParserImportKind     `json:"import_kind"`
	RowCountTotal  int32                      `json:"row_count_total"`
	RowCountStaged int32                      `json:"row_count_staged"`
	RowCountError  int32                      `json:"row_count_error"`
	Rows           []ImportParseRunHandoffRow `json:"rows" nullable:"false"`
	HandoffHash    ImportParserDigest         `json:"handoff_hash"`
}

type ImportParseRunHandoffEnvelope struct {
	Data ImportParseRunHandoff `json:"data"`
	Meta ResponseMeta          `json:"meta"`
}

type createImportParseRunInput struct {
	ImportParserScopeHeaders
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128"`
	Body           CreateImportParseRunRequest
}

type createImportParseRunOutput struct {
	Body CreateImportParseRunEnvelope `nameHint:"CreateImportParseRunEnvelope"`
}

type getImportParseRunInput struct {
	ImportParserScopeHeaders
	ParseRunID ImportParserUUID `path:"parse_run_id" required:"true"`
}

type getImportParseRunOutput struct {
	Body ImportParseRunSummaryEnvelope `nameHint:"ImportParseRunSummaryEnvelope"`
}

type listImportParseRunRowsInput struct {
	ImportParserScopeHeaders
	ParseRunID ImportParserUUID `path:"parse_run_id" required:"true"`
	ListImportParseRunRowsRequest
}

type listImportParseRunRowsOutput struct {
	Body ImportParseRunRowsEnvelope `nameHint:"ImportParseRunRowsEnvelope"`
}

type internalImportParseRunInput struct {
	InternalTenantScopeHeaders
	ParseRunID         ImportParserUUID `path:"parse_run_id" required:"true"`
	InternalAPIVersion string           `header:"X-Internal-API-Version" required:"true" enum:"1" doc:"Closed internal import-parser contract version."`
}

type getImportParseRunSampleOutput struct {
	Body ImportParseRunSampleEnvelope `nameHint:"ImportParseRunSampleEnvelope"`
}

type getImportParseRunHandoffOutput struct {
	Body ImportParseRunHandoffEnvelope `nameHint:"ImportParseRunHandoffEnvelope"`
}

type SourceTruthGuardrailCheckRequest struct {
	StoreID        string            `json:"store_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$" doc:"UUID store reference for tenant-scoped worker assertions."`
	OutletID       string            `json:"outlet_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$" doc:"UUID outlet reference for tenant-scoped worker assertions."`
	SourceSpec     string            `json:"source_spec" required:"true" enum:"V2-029,V2-033,V2-035,V2-025,V2-024" doc:"V2 source spec being asserted."`
	CurrentState   string            `json:"current_state" required:"true" enum:"source_evidence_uploaded,source_evidence_staged,mapping_suggested,publish_review_pending,publish_approved_not_applied,zapna_published_authority,import_paused" doc:"Current V2-032 authority state."`
	ProposedAction string            `json:"proposed_action" required:"true" enum:"checkout_authority,upload_source_evidence,parse_source_evidence,suggest_mapping,approve_publish,publish_apply,phase2_pos_writeback_failure,feature_flag_update" doc:"Proposed action to check against V2-032 authority rules."`
	SafeRef        string            `json:"safe_ref" required:"true" minLength:"3" maxLength:"160" pattern:"^(?:(?:upload|parse_run|mapping_run|import_run|listing|order):[A-Za-z0-9][A-Za-z0-9_-]{0,127}|flag:source_truth\\.[A-Za-z0-9][A-Za-z0-9_.-]{0,127})$" doc:"Opaque safe reference such as upload:<id>, import_run:<id>, listing:<id>, order:<id>, or flag:source_truth.<key>."`
	RequestContext map[string]string `json:"request_context,omitempty" doc:"Bounded context keys only: approval_ref, change_intent, effect, flag_key, flag_value, reason_code, requested_value. Values must be opaque safe refs or compact tokens; raw rows, prompts, provider payloads, URLs, and object keys are forbidden."`
}

type SourceTruthGuardrailCheckResponse struct {
	GuardrailCode string `json:"guardrail_code" enum:"guardrail.source_file_not_checkout_authority,guardrail.staged_row_not_checkout_authority,guardrail.ai_not_publish_authority,guardrail.approval_required_before_apply,guardrail.published_catalog_required_for_checkout,guardrail.pending_import_invisible_to_customer,guardrail.phase2_pos_not_phase1_blocker,guardrail.domain_guard_cannot_weaken_security"`
	Result        string `json:"result" enum:"passed,warned,blocked"`
	SafeRef       string `json:"safe_ref"`
	Message       string `json:"message"`
	EvidenceRef   string `json:"evidence_ref"`
}

type SourceTruthGuardrailCheckEnvelope struct {
	Data SourceTruthGuardrailCheckResponse `json:"data"`
	Meta ResponseMeta                      `json:"meta"`
}

type sourceTruthGuardrailCheckInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this source-truth guardrail assertion."`
	Body           SourceTruthGuardrailCheckRequest
}

type sourceTruthGuardrailCheckOutput struct {
	ZapnaIdempotencyReplayed string                            `header:"X-Zapna-Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	IdempotencyReplayed      string                            `header:"Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	Body                     SourceTruthGuardrailCheckEnvelope `nameHint:"SourceTruthGuardrailCheckEnvelope"`
}

type SourceTruthDiagnosticsRequest struct {
	StoreID  string `path:"store_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$" doc:"UUID store scope for the support case."`
	OutletID string `path:"outlet_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$" doc:"UUID outlet scope for the support case."`
	CaseID   string `query:"case_id" required:"true" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$" doc:"Support case ID authorized for this store/outlet diagnostics read."`
}

type SourceTruthDiagnosticsEventCount struct {
	GuardrailCode string `json:"guardrail_code" enum:"guardrail.source_file_not_checkout_authority,guardrail.staged_row_not_checkout_authority,guardrail.ai_not_publish_authority,guardrail.approval_required_before_apply,guardrail.published_catalog_required_for_checkout,guardrail.pending_import_invisible_to_customer,guardrail.phase2_pos_not_phase1_blocker,guardrail.domain_guard_cannot_weaken_security"`
	Result        string `json:"result" enum:"passed,warned,blocked"`
	SourceSpec    string `json:"source_spec" enum:"V2-029,V2-033,V2-035,V2-025,V2-024"`
	Count         int    `json:"count" minimum:"0" maximum:"100"`
}

type SourceTruthDiagnosticsResponse struct {
	StoreID               string                             `json:"store_id" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	OutletID              string                             `json:"outlet_id" minLength:"36" maxLength:"36" pattern:"^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"`
	DerivedAuthorityState string                             `json:"derived_authority_state" enum:"source_evidence_uploaded,source_evidence_staged,mapping_suggested,publish_review_pending,publish_approved_not_applied,zapna_published_authority,import_paused"`
	EventCounts           []SourceTruthDiagnosticsEventCount `json:"event_counts" maxItems:"32"`
	LatestSafeRefs        []string                           `json:"latest_safe_refs" maxItems:"10" doc:"Opaque safe references only; no raw rows, prompts, object keys, signed URLs, provider payloads, or PII."`
	PauseStatus           string                             `json:"pause_status" enum:"active,inactive"`
	NextActions           []string                           `json:"next_actions" maxItems:"8" doc:"Support-safe action labels only."`
}

type SourceTruthDiagnosticsEnvelope struct {
	Data SourceTruthDiagnosticsResponse `json:"data"`
	Meta ResponseMeta                   `json:"meta"`
}

type sourceTruthDiagnosticsInput struct {
	SourceTruthDiagnosticsRequest
}

type sourceTruthDiagnosticsOutput struct {
	Body SourceTruthDiagnosticsEnvelope `nameHint:"SourceTruthDiagnosticsEnvelope"`
}

type StepUpJWKS struct {
	Keys []StepUpJWK `json:"keys"`
}

type StepUpJWK struct {
	KeyType   string `json:"kty"`
	Curve     string `json:"crv"`
	Use       string `json:"use"`
	Algorithm string `json:"alg"`
	KeyID     string `json:"kid"`
	X         string `json:"x"`
}

type authJWKSOutput struct {
	Body StepUpJWKS `nameHint:"StepUpJWKS"`
}

type InitialOwnerSignupStartRequest struct {
	InviteSecret   string `json:"invite_secret" minLength:"43" maxLength:"43" pattern:"^[A-Za-z0-9_-]{43}$"`
	OwnerPhoneE164 string `json:"owner_phone_e164" minLength:"13" maxLength:"13" pattern:"^\\+91[6-9][0-9]{9}$"`
	ClientSurface  string `json:"client_surface" pattern:"^owner_portal$"`
}

type InitialOwnerSignupStartResponse struct {
	SignupAttemptID string `json:"signup_attempt_id" format:"uuid"`
	OTPChallengeID  string `json:"otp_challenge_id"`
	DeliveryHint    string `json:"delivery_hint"`
	ExpiresIn       int    `json:"expires_in_seconds" minimum:"1" maximum:"300"`
	RetryAfter      int    `json:"retry_after_seconds" minimum:"0"`
	State           string `json:"state" pattern:"^otp_sent$"`
}

type InitialOwnerSignupStartEnvelope struct {
	Data InitialOwnerSignupStartResponse `json:"data"`
	Meta ResponseMeta                    `json:"meta"`
}

type initialOwnerSignupStartInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this owner signup start request."`
	Body           InitialOwnerSignupStartRequest
}

type initialOwnerSignupStartOutput struct {
	Status int                             `status:"202"`
	Body   InitialOwnerSignupStartEnvelope `nameHint:"InitialOwnerSignupStartEnvelope"`
}

type InitialOwnerSignupCompleteRequest struct {
	InviteSecret    string `json:"invite_secret" minLength:"43" maxLength:"43" pattern:"^[A-Za-z0-9_-]{43}$"`
	OwnerPhoneE164  string `json:"owner_phone_e164" minLength:"13" maxLength:"13" pattern:"^\\+91[6-9][0-9]{9}$"`
	SignupAttemptID string `json:"signup_attempt_id" format:"uuid"`
	OTPChallengeID  string `json:"otp_challenge_id"`
	OTPCode         string `json:"otp_code" minLength:"4" maxLength:"8" pattern:"^[0-9]{4,8}$"`
	ClientSurface   string `json:"client_surface" pattern:"^owner_portal$"`
}

type InitialOwnerSignupCompleteResponse struct {
	SignupAttemptID string `json:"signup_attempt_id" format:"uuid"`
	OwnerActorID    string `json:"owner_actor_id" format:"uuid"`
	TenantID        string `json:"tenant_id" format:"uuid"`
	StoreID         string `json:"store_id" format:"uuid"`
	State           string `json:"state" pattern:"^bootstrapped$"`
}

type InitialOwnerSignupCompleteEnvelope struct {
	Data InitialOwnerSignupCompleteResponse `json:"data"`
	Meta ResponseMeta                       `json:"meta"`
}

type initialOwnerSignupCompleteInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this owner signup completion request."`
	Body           InitialOwnerSignupCompleteRequest
}

type initialOwnerSignupCompleteOutput struct {
	Status int                                `status:"201"`
	Body   InitialOwnerSignupCompleteEnvelope `nameHint:"InitialOwnerSignupCompleteEnvelope"`
}

type InitialOwnerStoreShellResponse struct {
	OwnerActorID string `json:"owner_actor_id" format:"uuid"`
	TenantID     string `json:"tenant_id" format:"uuid"`
	StoreID      string `json:"store_id" format:"uuid"`
	OutletID     string `json:"outlet_id" format:"uuid"`
	Name         string `json:"name" minLength:"1"`
	Status       string `json:"status" pattern:"^(setup|active|paused|closed)$"`
}

type InitialOwnerStoreShellEnvelope struct {
	Data InitialOwnerStoreShellResponse `json:"data"`
	Meta ResponseMeta                   `json:"meta"`
}

type initialOwnerStoreShellInput struct {
	DeviceBindingProof string `header:"X-Device-Binding-Proof" required:"true" minLength:"16" doc:"Current operator device-binding proof."`
}

type initialOwnerStoreShellOutput struct {
	Body InitialOwnerStoreShellEnvelope `nameHint:"InitialOwnerStoreShellEnvelope"`
}

type OperatorWorkspaceResponse struct {
	ActorID  string `json:"actor_id" format:"uuid"`
	TenantID string `json:"tenant_id" format:"uuid"`
	StoreID  string `json:"store_id" format:"uuid"`
	OutletID string `json:"outlet_id" format:"uuid"`
	Name     string `json:"name" minLength:"1"`
	Status   string `json:"status" pattern:"^(setup|active|paused|closed)$"`
}

type OperatorWorkspaceEnvelope struct {
	Data OperatorWorkspaceResponse `json:"data"`
	Meta ResponseMeta              `json:"meta"`
}

type operatorWorkspaceInput struct {
	DeviceBindingProof string `header:"X-Device-Binding-Proof" required:"true" minLength:"16" doc:"Current operator device-binding proof."`
}

type operatorWorkspaceOutput struct {
	Body OperatorWorkspaceEnvelope `nameHint:"OperatorWorkspaceEnvelope"`
}

type OTPSendRequest struct {
	PhoneE164         string `json:"phone_e164"`
	Purpose           string `json:"purpose"`
	TenantHint        string `json:"tenant_hint,omitempty"`
	RegisterIfMissing bool   `json:"register_if_missing"`
	ClientSurface     string `json:"client_surface"`
}

type OTPSendResponse struct {
	ProofFlowRef      string `json:"proof_flow_ref"`
	DeliveryHint      string `json:"delivery_hint"`
	ExpiresInSeconds  int    `json:"expires_in_seconds"`
	RetryAfterSeconds int    `json:"retry_after_seconds"`
}

type OTPVerifyRequest struct {
	ProofFlowRef       string `json:"proof_flow_ref"`
	PhoneE164          string `json:"phone_e164"`
	OTPCode            string `json:"otp_code"`
	DeviceBindingProof string `json:"device_binding_proof"`
	ClientSurface      string `json:"client_surface"`
	AppVersion         string `json:"app_version"`
	RuntimeVersion     string `json:"runtime_version"`
}

type OTPIdentityContext struct {
	ActorID        string    `json:"actor_id"`
	ActorType      string    `json:"actor_type"`
	AssuranceLevel string    `json:"assurance_level"`
	RiskLevel      string    `json:"risk_level"`
	ExpiresAt      time.Time `json:"expires_at"`
}

type OTPVerifyResponse struct {
	IdentityContext OTPIdentityContext `json:"identity_context"`
}

type AuthSessionContextRequest struct {
	ClientSurface      string `json:"client_surface"`
	DeviceBindingProof string `json:"device_binding_proof"`
}

type AuthSessionContextResponse struct {
	ActorID         string    `json:"actor_id"`
	ActorType       string    `json:"actor_type"`
	TenantID        *string   `json:"tenant_id"`
	DeviceBindingID string    `json:"device_binding_id"`
	AssuranceLevel  string    `json:"assurance_level"`
	Capabilities    []string  `json:"capabilities"`
	ExpiresAt       time.Time `json:"expires_at"`
}

type AuthDeviceBindingEnrollmentRequest struct {
	ClientSurface       string `json:"client_surface" enum:"operator_web,customer_app,picker_app,rider_app"`
	DeviceBindingID     string `json:"device_binding_id" format:"uuid"`
	DeviceBindingSecret string `json:"device_binding_secret" minLength:"43" maxLength:"43" doc:"Device-generated 256-bit base64url secret. Never log or persist the raw value server-side."`
	AppVersion          string `json:"app_version" minLength:"1" maxLength:"64"`
	RuntimeVersion      string `json:"runtime_version" minLength:"1" maxLength:"64"`
}

type AuthDeviceBindingEnrollmentResponse struct {
	DeviceBindingID string    `json:"device_binding_id" format:"uuid"`
	ClientSurface   string    `json:"client_surface" enum:"operator_web,customer_app,picker_app,rider_app"`
	CreatedAt       time.Time `json:"created_at"`
}

type AuthStepUpChallengeCreateRequest struct {
	ActionKey  string  `json:"action_key"`
	TargetType string  `json:"target_type"`
	TargetID   string  `json:"target_id"`
	CaseID     *string `json:"case_id"`
	// ExpectedVersion is required by resource-bound actions whose registry
	// metadata enables authoritative version binding. It remains optional for
	// actor/tenant/case-bound actions that do not have a mutable resource
	// version; zero is valid for an explicitly unconfigured resource and the
	// server rejects unexpected or stale values.
	ExpectedVersion    *uint64 `json:"expected_version,omitempty" minimum:"0"`
	DeviceBindingProof string  `json:"device_binding_proof"`
}

type AuthStepUpChallengeCreateResponse struct {
	ChallengeID          string   `json:"challenge_id"`
	ActionKey            string   `json:"action_key"`
	RequiredProofMethods []string `json:"required_proof_methods" nullable:"false" minItems:"1"`
	ExpiresInSeconds     int      `json:"expires_in_seconds"`
	Nonce                string   `json:"nonce"`
}

type AuthTOTPEnrollmentStartRequest struct{}

type AuthTOTPEnrollmentStartResponse struct {
	EnrollmentID     string `json:"enrollment_id" format:"uuid"`
	ProvisioningURI  string `json:"provisioning_uri" pattern:"^otpauth://totp/" doc:"Transient authenticator provisioning URI. Never log or persist it."`
	ExpiresInSeconds int    `json:"expires_in_seconds" minimum:"1" maximum:"3600"`
}

type AuthTOTPEnrollmentConfirmRequest struct {
	TOTPCode string `json:"totp_code" pattern:"^[0-9]{6}$" doc:"Transient authenticator code. Never log or persist it."`
}

type AuthTOTPEnrollmentConfirmResponse struct {
	State string `json:"state" enum:"enrolled"`
}

type AuthTOTPEvidenceRequest struct {
	ChallengeNonce string `json:"challenge_nonce" minLength:"16" maxLength:"128"`
	TOTPCode       string `json:"totp_code" pattern:"^[0-9]{6}$" doc:"Transient authenticator code. Never log or persist it."`
}

type AuthTOTPEvidenceResponse struct {
	ProofMethod      string `json:"proof_method" enum:"totp"`
	ProofEvidenceRef string `json:"proof_evidence_ref" minLength:"16" maxLength:"256"`
}

type AuthStepUpChallengeVerifyRequest struct {
	ProofMethod      string `json:"proof_method"`
	ProofEvidenceRef string `json:"proof_evidence_ref"`
	ChallengeNonce   string `json:"challenge_nonce"`
}

type AuthStepUpTokenClaims struct {
	Audience   string `json:"aud"`
	Capability string `json:"capability"`
	TargetHash string `json:"target_hash"`
	NonceHash  string `json:"nonce_hash"`
}

type AuthStepUpChallengeVerifyResponse struct {
	StepUpToken      string                `json:"step_up_token"`
	ActionKey        string                `json:"action_key"`
	ExpiresInSeconds int                   `json:"expires_in_seconds"`
	TokenClaims      AuthStepUpTokenClaims `json:"token_claims"`
}

type AuthLogoutRequest struct {
	Reason string `json:"reason"`
}

type AuthLogoutAllRequest struct {
	Scope         string  `json:"scope"`
	TargetActorID *string `json:"target_actor_id"`
	CaseID        *string `json:"case_id"`
	Reason        string  `json:"reason"`
}

type AuthLogoutAllResponse struct {
	RevokedSessionIDs        []string `json:"revoked_session_ids"`
	AlreadyRevokedSessionIDs []string `json:"already_revoked_session_ids"`
}

type AuthSessionRow struct {
	SessionID       string    `json:"session_id"`
	DeviceBindingID string    `json:"device_binding_id"`
	ClientSurface   string    `json:"client_surface"`
	Status          string    `json:"status"`
	RiskLevel       string    `json:"risk_level"`
	CreatedAt       time.Time `json:"created_at"`
	LastSeenAt      time.Time `json:"last_seen_at"`
	ExpiresAt       time.Time `json:"expires_at"`
	Current         bool      `json:"current"`
}

type AuthSessionListResponse struct {
	Sessions []AuthSessionRow `json:"sessions"`
}

type AuthSessionRevokeRequest struct {
	CaseID *string `json:"case_id"`
	Reason string  `json:"reason"`
}

type AuthSessionRevokeResponse struct {
	SessionID      string    `json:"session_id"`
	Status         string    `json:"status"`
	RevokedAt      time.Time `json:"revoked_at"`
	AlreadyRevoked bool      `json:"already_revoked"`
}

type AuthSupportRecoveryRiskUnlockRequest struct {
	RiskStateAfter string   `json:"risk_state_after" enum:"clear,manual_monitoring"`
	ReasonCode     string   `json:"reason_code" minLength:"1" maxLength:"80" pattern:"^[a-z][a-z0-9_]{0,79}$"`
	EvidenceRefs   []string `json:"evidence_refs" nullable:"false" minItems:"1" maxItems:"20"`
}

type AuthSupportRecoveryRiskUnlockResponse struct {
	CaseID          string    `json:"case_id"`
	Status          string    `json:"status"`
	RiskStateBefore string    `json:"risk_state_before"`
	RiskStateAfter  string    `json:"risk_state_after"`
	ExecutedAt      time.Time `json:"executed_at"`
}

type AuthOTPSendEnvelope struct {
	Data OTPSendResponse `json:"data"`
	Meta ResponseMeta    `json:"meta"`
}

type AuthOTPVerifyEnvelope struct {
	Data OTPVerifyResponse `json:"data"`
	Meta ResponseMeta      `json:"meta"`
}

type AuthSessionContextEnvelope struct {
	Data AuthSessionContextResponse `json:"data"`
	Meta ResponseMeta               `json:"meta"`
}

type AuthDeviceBindingEnrollmentEnvelope struct {
	Data AuthDeviceBindingEnrollmentResponse `json:"data"`
	Meta ResponseMeta                        `json:"meta"`
}

type AuthStepUpChallengeCreateEnvelope struct {
	Data AuthStepUpChallengeCreateResponse `json:"data"`
	Meta ResponseMeta                      `json:"meta"`
}

type AuthTOTPEnrollmentStartEnvelope struct {
	Data AuthTOTPEnrollmentStartResponse `json:"data"`
	Meta ResponseMeta                    `json:"meta"`
}

type AuthTOTPEnrollmentConfirmEnvelope struct {
	Data AuthTOTPEnrollmentConfirmResponse `json:"data"`
	Meta ResponseMeta                      `json:"meta"`
}

type AuthTOTPEvidenceEnvelope struct {
	Data AuthTOTPEvidenceResponse `json:"data"`
	Meta ResponseMeta             `json:"meta"`
}

type AuthStepUpChallengeVerifyEnvelope struct {
	Data AuthStepUpChallengeVerifyResponse `json:"data"`
	Meta ResponseMeta                      `json:"meta"`
}

type AuthLogoutAllEnvelope struct {
	Data AuthLogoutAllResponse `json:"data"`
	Meta ResponseMeta          `json:"meta"`
}

type AuthSessionListEnvelope struct {
	Data AuthSessionListResponse `json:"data"`
	Meta ResponseMeta            `json:"meta"`
}

type AuthSessionRevokeEnvelope struct {
	Data AuthSessionRevokeResponse `json:"data"`
	Meta ResponseMeta              `json:"meta"`
}

type AuthSupportRecoveryRiskUnlockEnvelope struct {
	Data AuthSupportRecoveryRiskUnlockResponse `json:"data"`
	Meta ResponseMeta                          `json:"meta"`
}

type authOTPSendInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this OTP send request."`
	Body           OTPSendRequest
}

type authOTPSendOutput struct {
	Status int                 `status:"202"`
	Body   AuthOTPSendEnvelope `nameHint:"AuthOTPSendEnvelope"`
}

type authOTPVerifyInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this OTP verify request."`
	Body           OTPVerifyRequest
}

type authOTPVerifyOutput struct {
	Body AuthOTPVerifyEnvelope `nameHint:"AuthOTPVerifyEnvelope"`
}

type authSessionContextInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this session context request."`
	Body           AuthSessionContextRequest
}

type authSessionContextOutput struct {
	ZapnaIdempotencyReplayed string                     `header:"X-Zapna-Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	IdempotencyReplayed      string                     `header:"Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	Body                     AuthSessionContextEnvelope `nameHint:"AuthSessionContextEnvelope"`
}

type authDeviceBindingEnrollmentInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this device enrollment request."`
	Body           AuthDeviceBindingEnrollmentRequest
}

type authDeviceBindingEnrollmentOutput struct {
	Status int                                 `status:"201"`
	Body   AuthDeviceBindingEnrollmentEnvelope `nameHint:"AuthDeviceBindingEnrollmentEnvelope"`
}

type authStepUpChallengeCreateInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this step-up challenge request."`
	Body           AuthStepUpChallengeCreateRequest
}

type authStepUpChallengeCreateOutput struct {
	ZapnaIdempotencyReplayed string                            `header:"X-Zapna-Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	IdempotencyReplayed      string                            `header:"Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	Status                   int                               `status:"201"`
	Body                     AuthStepUpChallengeCreateEnvelope `nameHint:"AuthStepUpChallengeCreateEnvelope"`
}

type authTOTPEnrollmentStartInput struct {
	IdempotencyKey     string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128"`
	DeviceBindingProof string `header:"X-Device-Binding-Proof" required:"true" minLength:"16" maxLength:"512"`
	Body               AuthTOTPEnrollmentStartRequest
}

type authTOTPEnrollmentStartOutput struct {
	Status int                             `status:"201"`
	Body   AuthTOTPEnrollmentStartEnvelope `nameHint:"AuthTOTPEnrollmentStartEnvelope"`
}

type authTOTPEnrollmentConfirmInput struct {
	EnrollmentID       string `path:"enrollment_id" required:"true" format:"uuid"`
	IdempotencyKey     string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128"`
	DeviceBindingProof string `header:"X-Device-Binding-Proof" required:"true" minLength:"16" maxLength:"512"`
	Body               AuthTOTPEnrollmentConfirmRequest
}

type authTOTPEnrollmentConfirmOutput struct {
	Body AuthTOTPEnrollmentConfirmEnvelope `nameHint:"AuthTOTPEnrollmentConfirmEnvelope"`
}

type authTOTPEvidenceInput struct {
	ChallengeID        string `path:"challenge_id" required:"true" format:"uuid"`
	IdempotencyKey     string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128"`
	DeviceBindingProof string `header:"X-Device-Binding-Proof" required:"true" minLength:"16" maxLength:"512"`
	Body               AuthTOTPEvidenceRequest
}

type authTOTPEvidenceOutput struct {
	Body AuthTOTPEvidenceEnvelope `nameHint:"AuthTOTPEvidenceEnvelope"`
}

type authStepUpChallengeVerifyInput struct {
	ChallengeID    string `path:"challenge_id" required:"true" doc:"Step-up challenge identifier returned by challenge creation."`
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this step-up proof verification request."`
	Body           AuthStepUpChallengeVerifyRequest
}

type authStepUpChallengeVerifyOutput struct {
	ZapnaIdempotencyReplayed string                            `header:"X-Zapna-Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	IdempotencyReplayed      string                            `header:"Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	Body                     AuthStepUpChallengeVerifyEnvelope `nameHint:"AuthStepUpChallengeVerifyEnvelope"`
}

type authLogoutInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this logout request."`
	Body           AuthLogoutRequest
}

type authLogoutOutput struct {
	ZapnaIdempotencyReplayed string `header:"X-Zapna-Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	IdempotencyReplayed      string `header:"Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	Status                   int    `status:"204"`
}

type authLogoutAllInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this logout-all request."`
	StepUpToken    string `header:"X-Step-Up-Token" required:"false" doc:"Fresh step-up token when logout-all requires session_logout_all or session_revoke_any."`
	Body           AuthLogoutAllRequest
}

type authLogoutAllOutput struct {
	ZapnaIdempotencyReplayed string                `header:"X-Zapna-Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	IdempotencyReplayed      string                `header:"Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	Body                     AuthLogoutAllEnvelope `nameHint:"AuthLogoutAllEnvelope"`
}

type authSessionListInput struct {
	TargetActorID string `query:"target_actor_id" required:"false" doc:"Actor to inspect; omitted means current actor."`
	CaseID        string `query:"case_id" required:"false" doc:"Required when listing another actor sessions."`
	StepUpToken   string `header:"X-Step-Up-Token" required:"false" doc:"Fresh session_read_any proof when listing another actor sessions."`
}

type authSessionListOutput struct {
	Body AuthSessionListEnvelope `nameHint:"AuthSessionListEnvelope"`
}

type authSessionRevokeInput struct {
	SessionID      string `path:"session_id" required:"true" doc:"Zapna-local opaque session reference."`
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this single-session revocation request."`
	StepUpToken    string `header:"X-Step-Up-Token" required:"false" doc:"Fresh session_logout_all or session_revoke_any proof when required."`
	Body           AuthSessionRevokeRequest
}

type authSessionRevokeOutput struct {
	ZapnaIdempotencyReplayed string                    `header:"X-Zapna-Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	IdempotencyReplayed      string                    `header:"Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	Body                     AuthSessionRevokeEnvelope `nameHint:"AuthSessionRevokeEnvelope"`
}

type authSupportRecoveryRiskUnlockInput struct {
	CaseID         string `path:"case_id" required:"true" doc:"Platform support recovery case identifier."`
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this support recovery unlock request."`
	StepUpToken    string `header:"X-Step-Up-Token" required:"true" doc:"Fresh support_recovery_risk_unlock proof for this case."`
	Body           AuthSupportRecoveryRiskUnlockRequest
}

type authSupportRecoveryRiskUnlockOutput struct {
	ZapnaIdempotencyReplayed string                                `header:"X-Zapna-Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	IdempotencyReplayed      string                                `header:"Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	Body                     AuthSupportRecoveryRiskUnlockEnvelope `nameHint:"AuthSupportRecoveryRiskUnlockEnvelope"`
}

type adminNamespaceListInput struct {
	Surface  string `query:"surface"`
	Status   string `query:"status"`
	APIMajor int    `query:"api_major"`
}

type adminRouteListInput struct {
	NamespaceID  string `query:"namespace_id"`
	Status       string `query:"status"`
	RoutePattern string `query:"route"`
	Method       string `query:"method"`
	APIMajor     int    `query:"api_major"`
}

type adminMobilePolicyListInput struct {
	App         string `query:"app"`
	Platform    string `query:"platform"`
	Environment string `query:"environment"`
	Status      string `query:"status"`
}

type adminCompatibilityInput struct {
	App         string `query:"app"`
	Platform    string `query:"platform"`
	Route       string `query:"route"`
	Method      string `query:"method"`
	Decision    string `query:"decision"`
	WindowStart string `query:"window_start"`
	WindowEnd   string `query:"window_end"`
}

type adminBodyInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this admin mutation request."`
	Body           map[string]any
}

type adminRouteIDInput struct {
	RouteVersionID string `path:"route_version_id"`
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this admin route mutation request."`
	Body           map[string]any
}

type adminPolicyIDInput struct {
	PolicyID       string `path:"policy_id"`
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this admin mobile policy mutation request."`
	Body           map[string]any
}

type adminRolloutDecisionInput struct {
	RolloutID      string `path:"rollout_id"`
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this EAS rollout decision mutation request."`
	Body           map[string]any
}

type adminListOutput struct {
	Body ListEnvelope `nameHint:"APIVersioningAdminListEnvelope"`
}

type adminMutationOutput struct {
	ZapnaIdempotencyReplayed string          `header:"X-Zapna-Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	IdempotencyReplayed      string          `header:"Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	Body                     SuccessEnvelope `nameHint:"APIVersioningAdminMutationEnvelope"`
}

// V2-050 operator-import transport contracts. These types deliberately live
// in the API package instead of importing product packages: product handlers
// depend on api for envelopes/problem mapping, so importing them here would
// introduce a package cycle. The fields mirror the reviewed product-owned
// wire projections and contain no persistence, actor, or secret material.

type operatorImportScopeInput struct {
	CatalogScopeHeaders
}

type operatorImportMutationHeaders struct {
	CatalogScopeHeaders
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for exact replay of this mutation."`
}

type operatorImportStepUpMutationHeaders struct {
	CatalogScopeHeaders
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for exact replay of this mutation."`
	StepUpToken    string `header:"X-Step-Up-Token" required:"true" doc:"Fresh V2-026 step-up proof for this protected mutation."`
}

type mappingCreateRunBody struct {
	ParseRunID string `json:"parse_run_id" required:"true" format:"uuid"`
	Mode       string `json:"mode" required:"true" enum:"deterministic_only,provider_if_available"`
}

type CreateMappingRunRequest struct {
	ParseRunID string `json:"parse_run_id" required:"true" format:"uuid"`
	Mode       string `json:"mode" required:"true" enum:"deterministic_only,provider_if_available"`
}

type createMappingRunInput struct {
	CatalogScopeHeaders
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for exact replay of this mutation."`
	Body           CreateMappingRunRequest
}

type GetMappingRunRequest struct {
	MappingRunID string `path:"mapping_run_id" required:"true" format:"uuid"`
}

type getMappingRunInput struct {
	CatalogScopeHeaders
	GetMappingRunRequest
}

type GetMappingProfileRequest struct {
	MappingProfileID string `path:"mapping_profile_id" required:"true" format:"uuid"`
}

type getMappingProfileInput struct {
	CatalogScopeHeaders
	GetMappingProfileRequest
}

type ListMappingSuggestionsRequest struct {
	MappingRunID string `path:"mapping_run_id" required:"true" format:"uuid"`
	Limit        int    `query:"limit" required:"false" minimum:"1" maximum:"100" doc:"Page size. Defaults to 25."`
	Cursor       string `query:"cursor" required:"false" maxLength:"2048" doc:"Opaque cursor from the previous page."`
}

type listMappingSuggestionsInput struct {
	CatalogScopeHeaders
	ListMappingSuggestionsRequest
}

type ReviewMappingSuggestionRequest struct {
	Decision        string `json:"decision" required:"true" enum:"accept,edit,reject"`
	EditedValue     string `json:"edited_value,omitempty" maxLength:"512"`
	ExpectedVersion int64  `json:"expected_version" required:"true" minimum:"1"`
}

type reviewMappingSuggestionInput struct {
	CatalogScopeHeaders
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for exact replay of this mutation."`
	SuggestionID   string `path:"suggestion_id" required:"true" format:"uuid"`
	Body           ReviewMappingSuggestionRequest
}

type CreateMappingProfileRequest struct {
	MappingRunID string `json:"mapping_run_id,omitempty" format:"uuid"`
}

type createMappingProfileInput struct {
	CatalogScopeHeaders
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for exact replay of this mutation."`
	MappingRunID   string `path:"mapping_run_id" required:"true" format:"uuid"`
	Body           CreateMappingProfileRequest
}

type ActivateMappingProfileRequest struct {
	ExpectedVersion int64 `json:"expected_version" required:"true" minimum:"1"`
}

type activateMappingProfileInput struct {
	CatalogScopeHeaders
	IdempotencyKey   string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for exact replay of this mutation."`
	StepUpToken      string `header:"X-Step-Up-Token" required:"true" doc:"Fresh V2-026 step-up proof for this protected mutation."`
	MappingProfileID string `path:"mapping_profile_id" required:"true" format:"uuid"`
	Body             ActivateMappingProfileRequest
}

type RevokeMappingProfileRequest struct {
	ExpectedVersion int64 `json:"expected_version" required:"true" minimum:"1"`
}

type revokeMappingProfileInput struct {
	CatalogScopeHeaders
	IdempotencyKey   string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for exact replay of this mutation."`
	StepUpToken      string `header:"X-Step-Up-Token" required:"true" doc:"Fresh V2-026 step-up proof for this protected mutation."`
	MappingProfileID string `path:"mapping_profile_id" required:"true" format:"uuid"`
	Body             RevokeMappingProfileRequest
}

type InternalGetMappingRunRequest struct {
	MappingRunID string `path:"mapping_run_id" required:"true" format:"uuid"`
}

type internalGetMappingRunInput struct {
	InternalTenantScopeHeaders
	InternalAPIVersion string `header:"X-Internal-API-Version" required:"true" enum:"1" doc:"Closed internal mapping contract version."`
	InternalGetMappingRunRequest
}

type InternalGetMappingProfileRequest struct {
	MappingProfileID string `path:"mapping_profile_id" required:"true" format:"uuid"`
}

type internalGetMappingProfileInput struct {
	InternalTenantScopeHeaders
	InternalAPIVersion string `header:"X-Internal-API-Version" required:"true" enum:"1" doc:"Closed internal mapping contract version."`
	InternalGetMappingProfileRequest
}

type MappingRunResponse struct {
	MappingRunID    string `json:"mapping_run_id" format:"uuid"`
	ParseRunID      string `json:"parse_run_id" format:"uuid"`
	ImportKind      string `json:"import_kind" enum:"stock_sheet,fresh_produce_sheet"`
	ProviderKey     string `json:"provider_key" enum:"none,fake,gemini"`
	ProviderOutcome string `json:"provider_outcome" enum:"not_requested,suggested,unavailable,rejected,timed_out"`
	State           string `json:"state" enum:"created,deterministic_suggested,provider_pending,provider_suggested,review_ready,failed_schema,failed_provider,rejected_suspicious,cancelled,expired"`
	StateVersion    int64  `json:"state_version" minimum:"1"`
	CreatedAt       string `json:"created_at" format:"date-time"`
	UpdatedAt       string `json:"updated_at" format:"date-time"`
}

type MappingSuggestionResponse struct {
	SuggestionID       string `json:"suggestion_id" format:"uuid"`
	MappingRunID       string `json:"mapping_run_id" format:"uuid"`
	SuggestionType     string `json:"suggestion_type" enum:"column_mapping,row_warning,display_name,category,pack_uom"`
	SourceRef          string `json:"source_ref"`
	TargetField        string `json:"target_field,omitempty" enum:"item_code,barcode,display_name,brand,category,pack_size,unit,mrp_paise,selling_price_paise,stock_quantity,tax_hints,active_marker,image_reference"`
	SuggestedValue     string `json:"suggested_value,omitempty"`
	Confidence         int    `json:"confidence" minimum:"0" maximum:"100"`
	ReasonCode         string `json:"reason_code" enum:"header_dictionary_exact_v1,header_dictionary_ambiguous_v1,fresh_produce_mrp_optional_v1,normalized_candidate_v1,parser_warning_v1,provider_header_match_v1,provider_header_ambiguous_v1,provider_row_suspicious_v1,provider_normalized_value_v1"`
	ProviderKey        string `json:"provider_key" enum:"none,fake,gemini"`
	ProviderResultHash string `json:"provider_result_hash,omitempty" pattern:"^sha256:[0-9a-f]{64}$"`
	ReviewState        string `json:"review_state" enum:"suggested,accepted,edited,rejected,expired"`
	Version            int64  `json:"version" minimum:"1"`
}

type MappingProfileResponse struct {
	MappingProfileID string            `json:"mapping_profile_id" format:"uuid"`
	ParseRunID       string            `json:"parse_run_id" format:"uuid"`
	ImportKind       string            `json:"import_kind" enum:"stock_sheet,fresh_produce_sheet"`
	ProfileVersion   int64             `json:"profile_version" minimum:"1"`
	FieldMap         map[string]string `json:"field_map"`
	CreatedFromRunID string            `json:"created_from_run_id" format:"uuid"`
	State            string            `json:"state" enum:"candidate,approved,active,superseded,revoked,expired"`
	StateVersion     int64             `json:"state_version" minimum:"1"`
	CreatedAt        string            `json:"created_at" format:"date-time"`
	UpdatedAt        string            `json:"updated_at" format:"date-time"`
}

type MappingProfileMutationResponse struct {
	Profile         MappingProfileResponse  `json:"profile"`
	RestoredProfile *MappingProfileResponse `json:"restored_profile,omitempty"`
}

type MappingSuggestionPageResponse struct {
	RunVersion  int64                       `json:"run_version" minimum:"1"`
	Suggestions []MappingSuggestionResponse `json:"suggestions" nullable:"false"`
	Page        PageMetadata                `json:"page"`
}

type MappingRunEnvelope struct {
	Data MappingRunResponse `json:"data"`
	Meta ResponseMeta       `json:"meta"`
}

type InternalMappingRunEnvelope struct {
	Data MappingRunResponse `json:"data"`
	Meta ResponseMeta       `json:"meta"`
}

type MappingSuggestionEnvelope struct {
	Data MappingSuggestionResponse `json:"data"`
	Meta ResponseMeta              `json:"meta"`
}

type MappingSuggestionPageEnvelope struct {
	Data MappingSuggestionPageResponse `json:"data"`
	Meta ResponseMeta                  `json:"meta"`
}

type MappingProfileEnvelope struct {
	Data MappingProfileMutationResponse `json:"data"`
	Meta ResponseMeta                   `json:"meta"`
}

type InternalMappingProfileEnvelope struct {
	Data MappingProfileResponse `json:"data"`
	Meta ResponseMeta           `json:"meta"`
}

type mappingRunOutput struct {
	Status int                `status:"201"`
	Body   MappingRunEnvelope `nameHint:"MappingRunEnvelope"`
}

type mappingRunReadOutput struct {
	Body MappingRunEnvelope `nameHint:"MappingRunEnvelope"`
}

type internalMappingRunOutput struct {
	Body InternalMappingRunEnvelope `nameHint:"InternalMappingRunEnvelope"`
}

type mappingSuggestionOutput struct {
	Body MappingSuggestionEnvelope `nameHint:"MappingSuggestionEnvelope"`
}

type mappingSuggestionPageOutput struct {
	Body MappingSuggestionPageEnvelope `nameHint:"MappingSuggestionPageEnvelope"`
}

type mappingProfileOutput struct {
	Status int                    `status:"201"`
	Body   MappingProfileEnvelope `nameHint:"MappingProfileEnvelope"`
}

type mappingProfileMutationOutput struct {
	Body MappingProfileEnvelope `nameHint:"MappingProfileEnvelope"`
}

type internalMappingProfileOutput struct {
	Body InternalMappingProfileEnvelope `nameHint:"InternalMappingProfileEnvelope"`
}

type CatalogImportMappingProfileBinding struct {
	ProfileID string `json:"profile_id" required:"true" format:"uuid"`
	Version   uint64 `json:"version" required:"true" minimum:"1"`
}

type CatalogImportRunResponse struct {
	ImportRunID             string                              `json:"import_run_id" format:"uuid"`
	ParseRunID              string                              `json:"parse_run_id,omitempty" format:"uuid"`
	ParseRunVersion         uint64                              `json:"parse_run_version,omitempty" minimum:"1"`
	MappingProfile          *CatalogImportMappingProfileBinding `json:"mapping_profile,omitempty"`
	StockMutationMode       string                              `json:"stock_mutation_mode,omitempty" enum:"apply_stock,catalog_only"`
	State                   string                              `json:"state" enum:"created,validating,preview_ready,review_in_progress,approved,applying,applied,validation_failed,approval_revoked,apply_failed,repair_required,cancelled,superseded"`
	Version                 uint64                              `json:"version" minimum:"1"`
	PreviewHash             string                              `json:"preview_hash,omitempty" pattern:"^sha256:[0-9a-f]{64}$"`
	ApprovedDecisionSetHash string                              `json:"approved_decision_set_hash,omitempty" pattern:"^sha256:[0-9a-f]{64}$"`
	IdentityBindingSetHash  string                              `json:"identity_binding_set_hash,omitempty" pattern:"^sha256:[0-9a-f]{64}$"`
	Summary                 *CatalogImportPreviewSummary        `json:"summary,omitempty"`
	ActionCoordinates       *CatalogImportActionCoordinates     `json:"action_coordinates,omitempty"`
}

type CatalogImportActionCoordinates struct {
	Apply  *CatalogImportApplyRequest  `json:"apply,omitempty"`
	Repair *CatalogImportRepairRequest `json:"repair,omitempty"`
}

type CatalogImportRowActionCoordinateResponse struct {
	DecisionID      string `json:"decision_id" format:"uuid"`
	ImportRunID     string `json:"import_run_id" format:"uuid"`
	StagedRowID     string `json:"staged_row_id" format:"uuid"`
	RunVersion      uint64 `json:"run_version" minimum:"1"`
	DecisionVersion uint64 `json:"decision_version" minimum:"1"`
}

type CatalogImportPreviewSummary struct {
	Accepted            uint64 `json:"accepted" minimum:"0"`
	NeedsReview         uint64 `json:"needs_review" minimum:"0"`
	Rejected            uint64 `json:"rejected" minimum:"0"`
	DuplicateCandidates uint64 `json:"duplicate_candidates" minimum:"0"`
	MissingPrice        uint64 `json:"missing_price" minimum:"0"`
	MissingStock        uint64 `json:"missing_stock" minimum:"0"`
	SuspiciousUnit      uint64 `json:"suspicious_unit" minimum:"0"`
	PriceAboveMRP       uint64 `json:"price_above_mrp" minimum:"0"`
	UnsafeImage         uint64 `json:"unsafe_image" minimum:"0"`
	InactiveRows        uint64 `json:"inactive_rows" minimum:"0"`
}

type CatalogImportRowCoordinate struct {
	SourceSheetName string `json:"source_sheet_name" minLength:"1" maxLength:"200"`
	SourceRowNumber uint64 `json:"source_row_number" minimum:"1"`
	StagedRowID     string `json:"staged_row_id" format:"uuid"`
	RowSHA256       string `json:"row_sha256" pattern:"^sha256:[0-9a-f]{64}$"`
}

type CatalogImportNormalizedCandidate struct {
	Fields map[string]string `json:"fields"`
}

type CatalogImportObservation struct {
	Kind              string `json:"kind" enum:"source_field,source_export_metadata,operator_attested"`
	SourceReference   string `json:"source_reference"`
	OriginalValue     string `json:"original_value"`
	Timezone          string `json:"timezone"`
	Precision         string `json:"precision" enum:"date,minute,second,instant"`
	EvidenceHash      string `json:"evidence_hash" pattern:"^sha256:[0-9a-f]{64}$"`
	NormalizedAt      string `json:"normalized_at" format:"date-time"`
	ServerReceivedAt  string `json:"server_received_at" format:"date-time"`
	AttestedByActorID string `json:"attested_by_actor_id,omitempty"`
}

type CatalogImportObservationRequest struct {
	Kind            string `json:"kind" required:"true" enum:"source_field,source_export_metadata,operator_attested"`
	SourceReference string `json:"source_reference" required:"true"`
	OriginalValue   string `json:"original_value" required:"true"`
	Timezone        string `json:"timezone" required:"true"`
	Precision       string `json:"precision" required:"true" enum:"date,minute,second,instant"`
	EvidenceHash    string `json:"evidence_hash" required:"true" pattern:"^sha256:[0-9a-f]{64}$"`
}

type CatalogImportIssueCode string

func (CatalogImportIssueCode) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{
		Type: huma.TypeString,
		Enum: []any{
			"catalog_import.missing_required_field",
			"catalog_import.duplicate_identity",
			"catalog_import.missing_price",
			"catalog_import.missing_stock",
			"catalog_import.suspicious_unit",
			"catalog_import.price_above_mrp",
			"catalog_import.unsafe_image",
			"catalog_import.inactive_row",
			"catalog_import.stock_observation_failure",
		},
		Extensions: map[string]any{"x-zapna-enum-mode": "closed"},
	}
}

type CatalogImportPreviewRow struct {
	Coordinate          CatalogImportRowCoordinate       `json:"coordinate"`
	Candidate           CatalogImportNormalizedCandidate `json:"candidate"`
	Issues              []CatalogImportIssueCode         `json:"issues" nullable:"false"`
	DuplicateCandidates []CatalogImportRowCoordinate     `json:"duplicate_candidates,omitempty" nullable:"false"`
	Decision            string                           `json:"decision" enum:"accept,edit_accept,reject,hold"`
	DecisionVersion     uint64                           `json:"decision_version" minimum:"1"`
	Observation         *CatalogImportObservation        `json:"observation,omitempty"`
	ApprovedRowHash     string                           `json:"approved_row_hash,omitempty" pattern:"^sha256:[0-9a-f]{64}$"`
}

type CatalogImportPreviewInputRow struct {
	Coordinate          CatalogImportRowCoordinate       `json:"coordinate" required:"true"`
	Candidate           CatalogImportNormalizedCandidate `json:"candidate" required:"true"`
	Issues              []CatalogImportIssueCode         `json:"issues" required:"true" nullable:"false"`
	DuplicateCandidates []CatalogImportRowCoordinate     `json:"duplicate_candidates,omitempty" nullable:"false"`
	Decision            string                           `json:"decision" required:"true" enum:"accept,edit_accept,reject,hold"`
	DecisionVersion     uint64                           `json:"decision_version" required:"true" minimum:"1"`
	Observation         *CatalogImportObservationRequest `json:"observation,omitempty"`
	ApprovedRowHash     string                           `json:"approved_row_hash,omitempty" pattern:"^sha256:[0-9a-f]{64}$"`
}

type CatalogImportPreviewResponse struct {
	ImportRunID             string                      `json:"import_run_id" format:"uuid"`
	RunVersion              uint64                      `json:"run_version" minimum:"1"`
	Rows                    []CatalogImportPreviewRow   `json:"rows" nullable:"false"`
	Summary                 CatalogImportPreviewSummary `json:"summary"`
	PreviewHash             string                      `json:"preview_hash" pattern:"^sha256:[0-9a-f]{64}$"`
	ApprovedDecisionSetHash string                      `json:"approved_decision_set_hash" pattern:"^sha256:[0-9a-f]{64}$"`
	Page                    PageMetadata                `json:"page"`
}

type RecordCatalogImportDecisionRequest struct {
	ImportRunID           string                            `json:"import_run_id" required:"true" format:"uuid"`
	StagedRowID           string                            `json:"staged_row_id" required:"true" format:"uuid"`
	ExpectedRunVersion    uint64                            `json:"expected_run_version" required:"true" minimum:"1"`
	ExpectedRowVersion    uint64                            `json:"expected_row_version" required:"true" minimum:"1"`
	Decision              string                            `json:"decision" required:"true" enum:"accept,edit_accept,reject,hold"`
	ApprovedCandidate     *CatalogImportNormalizedCandidate `json:"approved_candidate,omitempty"`
	Observation           *CatalogImportObservationRequest  `json:"observation,omitempty"`
	ReopenRevokedApproval bool                              `json:"reopen_revoked_approval,omitempty"`
}

type CatalogImportReviewBatchAcceptedRowRequest struct {
	StagedRowID        string                           `json:"staged_row_id" required:"true" format:"uuid"`
	ExpectedRowVersion uint64                           `json:"expected_row_version" required:"true" minimum:"1"`
	ApprovedCandidate  CatalogImportNormalizedCandidate `json:"approved_candidate" required:"true"`
	Observation        *CatalogImportObservationRequest `json:"observation,omitempty"`
	IdentitySelection  CatalogIdentitySelectionsRequest `json:"identity_selection" required:"true"`
}

type RecordCatalogImportReviewBatchRequest struct {
	ExpectedRunVersion  uint64                                       `json:"expected_run_version" required:"true" minimum:"1"`
	ExpectedPreviewHash string                                       `json:"expected_preview_hash" required:"true" pattern:"^sha256:[0-9a-f]{64}$"`
	AcceptedRows        []CatalogImportReviewBatchAcceptedRowRequest `json:"accepted_rows" required:"true" nullable:"false" maxItems:"10000"`
	RejectUnlisted      bool                                         `json:"reject_unlisted" required:"true"`
}

type CatalogImportReviewBatchResponse struct {
	AcceptedCount          uint64 `json:"accepted_count"`
	RejectedCount          uint64 `json:"rejected_count"`
	RunVersion             uint64 `json:"run_version" minimum:"1"`
	DecisionSetHash        string `json:"decision_set_hash" pattern:"^sha256:[0-9a-f]{64}$"`
	IdentityBindingSetHash string `json:"identity_binding_set_hash" pattern:"^sha256:[0-9a-f]{64}$"`
}

type CatalogImportDecisionResponse struct {
	Decision                string `json:"decision" enum:"accept,edit_accept,reject,hold"`
	RowVersion              uint64 `json:"row_version" minimum:"1"`
	RunVersion              uint64 `json:"run_version" minimum:"1"`
	ApprovedDecisionSetHash string `json:"approved_decision_set_hash" pattern:"^sha256:[0-9a-f]{64}$"`
}

type CatalogImportApprovalRequest struct {
	ExpectedRunVersion  uint64 `json:"expected_run_version" required:"true" minimum:"1"`
	ExpectedPreviewHash string `json:"expected_preview_hash" required:"true" pattern:"^sha256:[0-9a-f]{64}$"`
	ApprovalEvidenceRef string `json:"approval_evidence_ref" required:"true" minLength:"1" maxLength:"256"`
}

type CatalogImportApprovalResponse struct {
	ImportRunID   string `json:"import_run_id" format:"uuid"`
	ApplyLedgerID string `json:"apply_ledger_id" format:"uuid"`
	State         string `json:"state" enum:"created,validating,preview_ready,review_in_progress,approved,applying,applied,validation_failed,approval_revoked,apply_failed,repair_required,cancelled,superseded"`
	RunVersion    uint64 `json:"run_version" minimum:"1"`
}

type CatalogImportApplyRequest struct {
	ApplyLedgerID              string `json:"apply_ledger_id" required:"true" format:"uuid"`
	ExpectedRunVersion         uint64 `json:"expected_run_version" required:"true" minimum:"1"`
	ExpectedApplyVersion       uint64 `json:"expected_apply_version" required:"true" minimum:"1"`
	ExpectedAttemptFenceDigest string `json:"expected_attempt_fence_digest,omitempty" pattern:"^sha256:[0-9a-f]{64}$"`
	PreviewHash                string `json:"preview_hash" required:"true" pattern:"^sha256:[0-9a-f]{64}$"`
	ApprovedRowsHash           string `json:"approved_rows_hash" required:"true" pattern:"^sha256:[0-9a-f]{64}$"`
	ApprovedDecisionSetHash    string `json:"approved_decision_set_hash" required:"true" pattern:"^sha256:[0-9a-f]{64}$"`
	CatalogPublishRowsHash     string `json:"catalog_publish_rows_hash" required:"true" pattern:"^sha256:[0-9a-f]{64}$"`
	ApprovalEvidenceHash       string `json:"approval_evidence_hash" required:"true" pattern:"^sha256:[0-9a-f]{64}$"`
	ProvenanceHash             string `json:"provenance_hash" required:"true" pattern:"^sha256:[0-9a-f]{64}$"`
	IdentityBindingSetHash     string `json:"identity_binding_set_hash" required:"true" pattern:"^sha256:[0-9a-f]{64}$"`
}

type CatalogImportApplyResponse struct {
	ImportRunID             string                      `json:"import_run_id" format:"uuid"`
	ApplyLedgerID           string                      `json:"apply_ledger_id" format:"uuid"`
	PublishLedgerID         string                      `json:"publish_ledger_id" format:"uuid"`
	CatalogPublishInputHash string                      `json:"catalog_publish_input_hash" pattern:"^sha256:[0-9a-f]{64}$"`
	IdentityBindingSetHash  string                      `json:"identity_binding_set_hash" pattern:"^sha256:[0-9a-f]{64}$"`
	Classification          string                      `json:"classification" enum:"applied,failed,repair_required,rolled_forward,rolled_back"`
	State                   string                      `json:"state" enum:"created,validating,preview_ready,review_in_progress,approved,applying,applied,validation_failed,approval_revoked,apply_failed,repair_required,cancelled,superseded"`
	RunVersion              uint64                      `json:"run_version" minimum:"1"`
	ApplyVersion            uint64                      `json:"apply_version" minimum:"1"`
	Catalog                 CatalogPublishApplyResponse `json:"catalog"`
}

type CatalogImportRepairAgreement struct {
	ApplyLedgerID           string `json:"apply_ledger_id" required:"true" format:"uuid"`
	IdentityBindingSetHash  string `json:"identity_binding_set_hash" required:"true" pattern:"^sha256:[0-9a-f]{64}$"`
	CatalogPublishInputHash string `json:"catalog_publish_input_hash" required:"true" pattern:"^sha256:[0-9a-f]{64}$"`
	CatalogPublishLedgerID  string `json:"catalog_publish_ledger_id" required:"true" format:"uuid"`
	StoredResponseHash      string `json:"stored_response_hash" required:"true" pattern:"^sha256:[0-9a-f]{64}$"`
}

type CatalogImportRepairRequest struct {
	ApplyLedgerID          string                       `json:"apply_ledger_id" required:"true" format:"uuid"`
	ExpectedRunVersion     uint64                       `json:"expected_run_version" required:"true" minimum:"1"`
	ExpectedApplyVersion   uint64                       `json:"expected_apply_version" required:"true" minimum:"1"`
	RecoveryEvidenceID     string                       `json:"recovery_evidence_id" required:"true" format:"uuid"`
	RecoveryFactDigest     string                       `json:"recovery_fact_digest" required:"true" pattern:"^sha256:[0-9a-f]{64}$"`
	Classification         string                       `json:"classification" required:"true" enum:"confirmed_rollback,confirmed_committed,ambiguous_or_mismatch"`
	Agreement              CatalogImportRepairAgreement `json:"agreement" required:"true"`
	CatalogPublishRowsHash string                       `json:"catalog_publish_rows_hash" required:"true" pattern:"^sha256:[0-9a-f]{64}$"`
	BeforeHash             string                       `json:"before_hash" required:"true" pattern:"^sha256:[0-9a-f]{64}$"`
	AfterHash              string                       `json:"after_hash" required:"true" pattern:"^sha256:[0-9a-f]{64}$"`
}

type CatalogImportRepairResponse struct {
	ImportRunID        string `json:"import_run_id" format:"uuid"`
	ApplyLedgerID      string `json:"apply_ledger_id" format:"uuid"`
	RecoveryEvidenceID string `json:"recovery_evidence_id" format:"uuid"`
	State              string `json:"state" enum:"created,validating,preview_ready,review_in_progress,approved,applying,applied,validation_failed,approval_revoked,apply_failed,repair_required,cancelled,superseded"`
	RunVersion         uint64 `json:"run_version" minimum:"1"`
	ApplyVersion       uint64 `json:"apply_version" minimum:"1"`
	Classification     string `json:"classification" enum:"confirmed_rollback,confirmed_committed,ambiguous_or_mismatch"`
}

type CatalogIdentityEntityRequest struct {
	Disposition     string `json:"disposition" required:"true" enum:"existing,create_new"`
	SelectedID      string `json:"selected_id,omitempty" format:"uuid"`
	ExpectedVersion uint64 `json:"expected_version" required:"true" minimum:"0"`
	RenameIntent    string `json:"rename_intent" required:"true" enum:"preserve,rename_to_approved_display,not_applicable"`
	ApprovedName    string `json:"approved_name,omitempty" maxLength:"180"`
}

type CatalogIdentitySelectionsRequest struct {
	BindingRowID string                       `json:"binding_row_id" required:"true" format:"uuid"`
	Category     CatalogIdentityEntityRequest `json:"category" required:"true"`
	Product      CatalogIdentityEntityRequest `json:"product" required:"true"`
	Listing      CatalogIdentityEntityRequest `json:"listing" required:"true"`
	Stock        CatalogIdentityEntityRequest `json:"stock" required:"true"`
}

type BindCatalogImportRowIdentityRequest struct {
	ImportRunID        string                           `json:"import_run_id" required:"true" format:"uuid"`
	ExpectedRunVersion uint64                           `json:"expected_run_version" required:"true" minimum:"1"`
	ExpectedRowVersion uint64                           `json:"expected_row_version" required:"true" minimum:"1"`
	Selections         CatalogIdentitySelectionsRequest `json:"selections" required:"true"`
}

type CatalogIdentityEntityBindingResponse struct {
	Disposition       string `json:"disposition" enum:"existing,create_new"`
	EntityID          string `json:"entity_id" format:"uuid"`
	ExpectedStateHash string `json:"expected_state_hash" pattern:"^sha256:[0-9a-f]{64}$"`
	ExpectedVersion   uint64 `json:"expected_version" minimum:"1"`
	RenameIntent      string `json:"rename_intent" enum:"preserve,rename_to_approved_display,not_applicable"`
	ApprovedName      string `json:"approved_name,omitempty"`
	ProductID         string `json:"product_id,omitempty" format:"uuid"`
	CategoryID        string `json:"category_id,omitempty" format:"uuid"`
	ListingID         string `json:"listing_id,omitempty" format:"uuid"`
}

type CatalogIdentityBindingResponse struct {
	BindingID       string                               `json:"binding_id" format:"uuid"`
	ImportRunID     string                               `json:"import_run_id" format:"uuid"`
	DecisionID      string                               `json:"decision_id" format:"uuid"`
	StagedRowID     string                               `json:"staged_row_id" format:"uuid"`
	DecisionVersion uint64                               `json:"decision_version" minimum:"1"`
	ApprovedRowHash string                               `json:"approved_row_hash" pattern:"^sha256:[0-9a-f]{64}$"`
	Category        CatalogIdentityEntityBindingResponse `json:"category"`
	Product         CatalogIdentityEntityBindingResponse `json:"product"`
	Listing         CatalogIdentityEntityBindingResponse `json:"listing"`
	Stock           CatalogIdentityEntityBindingResponse `json:"stock"`
	ResolverVersion string                               `json:"resolver_version"`
	BindingHash     string                               `json:"binding_hash" pattern:"^sha256:[0-9a-f]{64}$"`
	BindingVersion  uint64                               `json:"binding_version" minimum:"1"`
}

type CatalogIdentityBindingResultResponse struct {
	Binding                CatalogIdentityBindingResponse `json:"binding"`
	IdentityBindingSetHash string                         `json:"identity_binding_set_hash" pattern:"^sha256:[0-9a-f]{64}$"`
	RunVersion             uint64                         `json:"run_version" minimum:"1"`
}

type CreateCatalogImportRunRequest struct {
	ImportRunID       string                              `json:"import_run_id" required:"true" format:"uuid"`
	ParseRunID        string                              `json:"parse_run_id" required:"true" format:"uuid"`
	ParseRunVersion   uint64                              `json:"parse_run_version" required:"true" minimum:"1"`
	MappingProfile    *CatalogImportMappingProfileBinding `json:"mapping_profile,omitempty"`
	StockMutationMode string                              `json:"stock_mutation_mode" required:"true" enum:"apply_stock,catalog_only"`
}

type GetCatalogImportRunRequest struct {
	ImportRunID string `path:"import_run_id" required:"true" format:"uuid"`
}

type ValidateCatalogImportRunRequest struct {
	ExpectedRunVersion uint64                              `json:"expected_run_version" required:"true" minimum:"1"`
	ParseRunID         string                              `json:"parse_run_id" required:"true" format:"uuid"`
	ParseRunVersion    uint64                              `json:"parse_run_version" required:"true" minimum:"1"`
	MappingProfile     *CatalogImportMappingProfileBinding `json:"mapping_profile,omitempty"`
	StockMutationMode  string                              `json:"stock_mutation_mode" required:"true" enum:"apply_stock,catalog_only"`
	Rows               []CatalogImportPreviewInputRow      `json:"rows" required:"true" nullable:"false"`
}

type GetCatalogImportPreviewRequest struct {
	ImportRunID string `path:"import_run_id" required:"true" format:"uuid"`
	Limit       int    `query:"limit" required:"false" minimum:"1" maximum:"200" doc:"Page size. Defaults to 100."`
	Cursor      string `query:"cursor" required:"false" maxLength:"2048" doc:"Opaque cursor from the previous page."`
}

type GetCatalogImportRowActionCoordinateRequest struct {
	ImportRunID string `path:"import_run_id" required:"true" format:"uuid"`
	StagedRowID string `path:"staged_row_id" required:"true" format:"uuid"`
}

type recordCatalogImportDecisionInput struct {
	CatalogScopeHeaders
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for exact replay of this mutation."`
	DecisionID     string `path:"decision_id" required:"true" format:"uuid"`
	Body           RecordCatalogImportDecisionRequest
}

type recordCatalogImportReviewBatchInput struct {
	CatalogScopeHeaders
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for exact replay of this mutation."`
	ImportRunID    string `path:"import_run_id" required:"true" format:"uuid"`
	Body           RecordCatalogImportReviewBatchRequest
}

type BindCatalogImportIdentityInput struct {
	CatalogScopeHeaders
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for exact replay of this mutation."`
	DecisionID     string `path:"decision_id" required:"true" format:"uuid"`
	Body           BindCatalogImportRowIdentityRequest
}

type createCatalogImportInput struct {
	CatalogScopeHeaders
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for exact replay of this mutation."`
	Body           CreateCatalogImportRunRequest
}

type getCatalogImportInput struct {
	CatalogScopeHeaders
	GetCatalogImportRunRequest
}

type validateCatalogImportInput struct {
	CatalogScopeHeaders
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for exact replay of this mutation."`
	ImportRunID    string `path:"import_run_id" required:"true" format:"uuid"`
	Body           ValidateCatalogImportRunRequest
}

type getCatalogImportPreviewInput struct {
	CatalogScopeHeaders
	GetCatalogImportPreviewRequest
}

type getCatalogImportRowActionCoordinateInput struct {
	CatalogScopeHeaders
	GetCatalogImportRowActionCoordinateRequest
}

type approveCatalogImportInput struct {
	CatalogScopeHeaders
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for exact replay of this mutation."`
	StepUpToken    string `header:"X-Step-Up-Token" doc:"Fresh V2-026 step-up proof, unless deployment policy explicitly permits a recent authenticated owner session."`
	ImportRunID    string `path:"import_run_id" required:"true" format:"uuid"`
	Body           CatalogImportApprovalRequest
}

type applyCatalogImportInput struct {
	CatalogScopeHeaders
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for exact replay of this mutation."`
	StepUpToken    string `header:"X-Step-Up-Token" doc:"Fresh V2-026 step-up proof, unless deployment policy explicitly permits a recent authenticated owner session."`
	ImportRunID    string `path:"import_run_id" required:"true" format:"uuid"`
	Body           CatalogImportApplyRequest
}

type repairCatalogImportInput struct {
	CatalogScopeHeaders
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for exact replay of this mutation."`
	StepUpToken    string `header:"X-Step-Up-Token" required:"true" doc:"Fresh V2-026 step-up proof for this protected mutation."`
	ImportRunID    string `path:"import_run_id" required:"true" format:"uuid"`
	Body           CatalogImportRepairRequest
}

type catalogImportRunOutput struct {
	Status int                      `status:"201"`
	Body   CatalogImportRunEnvelope `nameHint:"CatalogImportRunEnvelope"`
}

type catalogImportRunReadOutput struct {
	Body CatalogImportRunEnvelope `nameHint:"CatalogImportRunEnvelope"`
}

type CatalogImportRunEnvelope struct {
	Data CatalogImportRunResponse `json:"data"`
	Meta ResponseMeta             `json:"meta"`
}

type CatalogImportPreviewEnvelope struct {
	Data CatalogImportPreviewResponse `json:"data"`
	Meta ResponseMeta                 `json:"meta"`
}

type CatalogImportDecisionEnvelope struct {
	Data CatalogImportDecisionResponse `json:"data"`
	Meta ResponseMeta                  `json:"meta"`
}

type CatalogImportReviewBatchEnvelope struct {
	Data CatalogImportReviewBatchResponse `json:"data"`
	Meta ResponseMeta                     `json:"meta"`
}

type CatalogIdentityBindingEnvelope struct {
	Data CatalogIdentityBindingResultResponse `json:"data"`
	Meta ResponseMeta                         `json:"meta"`
}

type CatalogImportApprovalEnvelope struct {
	Data CatalogImportApprovalResponse `json:"data"`
	Meta ResponseMeta                  `json:"meta"`
}

type CatalogImportApplyEnvelope struct {
	Data CatalogImportApplyResponse `json:"data"`
	Meta ResponseMeta               `json:"meta"`
}

type CatalogImportRepairEnvelope struct {
	Data CatalogImportRepairResponse `json:"data"`
	Meta ResponseMeta                `json:"meta"`
}

type CatalogImportRowActionCoordinateEnvelope struct {
	Data CatalogImportRowActionCoordinateResponse `json:"data"`
	Meta ResponseMeta                             `json:"meta"`
}

type catalogImportPreviewOutput struct {
	Body CatalogImportPreviewEnvelope `nameHint:"CatalogImportPreviewEnvelope"`
}

type catalogImportDecisionOutput struct {
	Body CatalogImportDecisionEnvelope `nameHint:"CatalogImportDecisionEnvelope"`
}

type catalogImportReviewBatchOutput struct {
	Body CatalogImportReviewBatchEnvelope `nameHint:"CatalogImportReviewBatchEnvelope"`
}

type catalogIdentityBindingOutput struct {
	Body CatalogIdentityBindingEnvelope `nameHint:"CatalogIdentityBindingEnvelope"`
}

type catalogImportApprovalOutput struct {
	Body CatalogImportApprovalEnvelope `nameHint:"CatalogImportApprovalEnvelope"`
}

type catalogImportApplyOutput struct {
	Body CatalogImportApplyEnvelope `nameHint:"CatalogImportApplyEnvelope"`
}

type catalogImportRepairOutput struct {
	Body CatalogImportRepairEnvelope `nameHint:"CatalogImportRepairEnvelope"`
}

type catalogImportRowActionCoordinateOutput struct {
	Body CatalogImportRowActionCoordinateEnvelope `nameHint:"CatalogImportRowActionCoordinateEnvelope"`
}

type GetCurrentCommercialConfigurationRequest struct {
	CatalogScopeHeaders
}

type CommercialConfigurationCurrentResponse struct {
	Configured                         bool   `json:"configured"`
	Version                            int64  `json:"version" minimum:"0"`
	MinimumOrderSubtotalPaise          *int64 `json:"minimum_order_subtotal_paise,omitempty" minimum:"0"`
	DeliveryFeePaise                   *int64 `json:"delivery_fee_paise,omitempty" minimum:"0"`
	FreeDeliverySubtotalThresholdPaise *int64 `json:"free_delivery_subtotal_threshold_paise,omitempty" minimum:"0"`
}

type CommercialConfigurationCurrentEnvelope struct {
	Data CommercialConfigurationCurrentResponse `json:"data"`
	Meta ResponseMeta                           `json:"meta"`
}

type commercialConfigurationReadInput struct {
	CatalogScopeHeaders
}

type commercialConfigurationReadOutput struct {
	Body CommercialConfigurationCurrentEnvelope `nameHint:"CommercialConfigurationCurrentEnvelope"`
}

type ActivateCommercialConfigurationRequest struct {
	ExpectedVersion                    uint64 `json:"expected_version" required:"true" minimum:"0"`
	MinimumOrderSubtotalPaise          int64  `json:"minimum_order_subtotal_paise" required:"true" minimum:"1"`
	DeliveryFeePaise                   int64  `json:"delivery_fee_paise" required:"true" minimum:"0"`
	FreeDeliverySubtotalThresholdPaise int64  `json:"free_delivery_subtotal_threshold_paise" required:"true" minimum:"0"`
}

type CommercialConfigurationActivationResponse struct {
	MinimumOrderSubtotalPaise          int64 `json:"minimum_order_subtotal_paise" minimum:"1"`
	DeliveryFeePaise                   int64 `json:"delivery_fee_paise" minimum:"0"`
	FreeDeliverySubtotalThresholdPaise int64 `json:"free_delivery_subtotal_threshold_paise" minimum:"0"`
	Version                            int64 `json:"version" minimum:"1"`
}

type CommercialConfigurationActivationEnvelope struct {
	Data CommercialConfigurationActivationResponse `json:"data"`
	Meta ResponseMeta                              `json:"meta"`
}

type activateCommercialConfigurationInput struct {
	CatalogScopeHeaders
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for exact replay of this mutation."`
	StepUpToken    string `header:"X-Step-Up-Token" required:"true" doc:"Fresh V2-026 step-up proof for this protected mutation."`
	Body           ActivateCommercialConfigurationRequest
}

type activateCommercialConfigurationOutput struct {
	Body CommercialConfigurationActivationEnvelope `nameHint:"CommercialConfigurationActivationEnvelope"`
}

type GetOperatorImportPublishedConfirmationRequest struct {
	ImportRunID string `path:"import_run_id" required:"true" format:"uuid"`
}

type CatalogPublishedImportConfirmationCounts struct {
	ApprovedRows              *int32 `json:"approved_rows,omitempty" minimum:"0"`
	CreatedProducts           *int32 `json:"created_products,omitempty" minimum:"0"`
	UpdatedListings           *int32 `json:"updated_listings,omitempty" minimum:"0"`
	UpdatedStock              *int32 `json:"updated_stock,omitempty" minimum:"0"`
	ExpectedPublishedListings *int32 `json:"expected_published_listings,omitempty" minimum:"0"`
	ExpectedPublishedStock    *int32 `json:"expected_published_stock,omitempty" minimum:"0"`
	ObservedCurrentListings   *int32 `json:"observed_current_listings,omitempty" minimum:"0"`
	ObservedCurrentStock      *int32 `json:"observed_current_stock,omitempty" minimum:"0"`
	StockRebaseExceptions     *int32 `json:"stock_rebase_exceptions,omitempty" minimum:"0"`
}

type CatalogPublishedImportConfirmationProblem struct {
	Code string `json:"code"`
}

type CatalogPublishedImportConfirmationResponse struct {
	ImportRunID            string                                      `json:"import_run_id" format:"uuid"`
	ImportRunState         string                                      `json:"import_run_state" enum:"created,validating,preview_ready,review_in_progress,approved,applying,applied,validation_failed,approval_revoked,apply_failed,repair_required,cancelled,superseded"`
	ApplyState             *string                                     `json:"apply_state,omitempty" enum:"pending,approval_revoked,applied,failed,repair_required,rolled_forward"`
	ConfirmationState      string                                      `json:"confirmation_state" enum:"not_applied,pending,confirmed,failed,repair_required"`
	ProjectionState        string                                      `json:"projection_state" enum:"not_observed,current,partially_superseded,superseded"`
	Version                uint64                                      `json:"version" minimum:"1"`
	ApplyLedgerID          *string                                     `json:"apply_ledger_id,omitempty" format:"uuid"`
	CatalogPublishLedgerID *string                                     `json:"catalog_publish_ledger_id,omitempty" format:"uuid"`
	Counts                 *CatalogPublishedImportConfirmationCounts   `json:"counts,omitempty"`
	Problems               []CatalogPublishedImportConfirmationProblem `json:"problems,omitempty" nullable:"false"`
}

type CatalogPublishedImportConfirmationEnvelope struct {
	Data CatalogPublishedImportConfirmationResponse `json:"data"`
	Meta ResponseMeta                               `json:"meta"`
}

type publishedConfirmationInput struct {
	CatalogScopeHeaders
	GetOperatorImportPublishedConfirmationRequest
}

type publishedConfirmationOutput struct {
	Body CatalogPublishedImportConfirmationEnvelope `nameHint:"CatalogPublishedImportConfirmationEnvelope"`
}

func registerV2050MetaDocumentationRoutes(app huma.API) {
	huma.Register(app, operationWithProblem(RouteRecord{
		Method:              "GET",
		Path:                "/v1/_meta/version-policy",
		OperationID:         "getVersionPolicy",
		RequestSchema:       "VersionPolicyRequest",
		ResponseSchema:      "VersionPolicyEnvelope",
		Example:             map[string]any{"decision": "supported"},
		AuthAudience:        "public",
		AuthClass:           AuthClassNone,
		TenantSource:        TenantSourceNone,
		ObjectPredicate:     "none",
		Capability:          "public.read",
		RateLimitPolicyKey:  "public.meta.read.v1",
		AuditEvent:          "api.versioning.version_policy.read",
		ErrorCodes:          []string{"api.invalid_version_policy_request", "rate.limit_exceeded", "system.internal"},
		GeneratedClientTag:  "meta",
		PackageExportName:   "getVersionPolicy",
		APIMajor:            1,
		SchemaVersion:       "1.0.0",
		NamespacePathPrefix: "/v1/_meta",
		LifecycleStatus:     "active",
		ForceUpgradeAllowed: true,
		KillSwitchAllowed:   true,
	}, "getVersionPolicy"), func(context.Context, *versionPolicyInput) (*versionPolicyOutput, error) {
		request := DefaultVersionPolicyRequest("", "")
		decision := apiversioning.CompatibilityDecision{Decision: apiversioning.DecisionAllow, ReasonCode: "compatible"}
		return &versionPolicyOutput{Body: NewVersionPolicyEnvelope(apiversioning.VersionPolicyResponseFromDecision(request, decision), "")}, nil
	})

	huma.Register(app, operationWithProblem(RouteRecord{
		Method:              "GET",
		Path:                "/v1/_meta/routes",
		OperationID:         "listAPIRoutes",
		RequestSchema:       "EmptyRequest",
		ResponseSchema:      "RouteInventoryEnvelope",
		Example:             map[string]any{"routes": []any{}},
		AuthAudience:        "public",
		AuthClass:           AuthClassNone,
		TenantSource:        TenantSourceNone,
		ObjectPredicate:     "none",
		Capability:          "public.read",
		RateLimitPolicyKey:  "public.meta.read.v1",
		AuditEvent:          "api.versioning.route_inventory.read",
		ErrorCodes:          []string{"rate.limit_exceeded", "system.internal"},
		Pagination:          &PaginationMetadata{CursorFields: []string{"route_pattern", "method"}, DefaultSort: "route_pattern ASC, method ASC", DefaultLimit: 25, MaxLimit: 300, AllowedFilters: []string{"status", "api_major", "namespace"}},
		GeneratedClientTag:  "meta",
		PackageExportName:   "listAPIRoutes",
		APIMajor:            1,
		SchemaVersion:       "1.0.0",
		NamespacePathPrefix: "/v1/_meta",
		LifecycleStatus:     "active",
	}, "listAPIRoutes"), func(context.Context, *struct{}) (*routeInventoryOutput, error) {
		return &routeInventoryOutput{Body: NewRouteInventoryEnvelope(nil, "", "v1", zeroServedAt())}, nil
	})

	huma.Register(app, operationWithProblem(RouteRecord{
		Method:              "GET",
		Path:                "/v1/_meta/api-namespaces",
		OperationID:         "listAPINamespaces",
		RequestSchema:       "EmptyRequest",
		ResponseSchema:      "NamespaceInventoryEnvelope",
		Example:             map[string]any{"namespaces": []any{}},
		AuthAudience:        "public",
		AuthClass:           AuthClassNone,
		TenantSource:        TenantSourceNone,
		ObjectPredicate:     "none",
		Capability:          "public.read",
		RateLimitPolicyKey:  "public.meta.read.v1",
		AuditEvent:          "api.versioning.namespace_inventory.read",
		ErrorCodes:          []string{"rate.limit_exceeded", "system.internal"},
		Pagination:          &PaginationMetadata{CursorFields: []string{"path_prefix"}, DefaultSort: "path_prefix ASC", DefaultLimit: 25, MaxLimit: 100, AllowedFilters: []string{"surface", "status", "api_major"}},
		GeneratedClientTag:  "meta",
		PackageExportName:   "listAPINamespaces",
		APIMajor:            1,
		SchemaVersion:       "1.0.0",
		NamespacePathPrefix: "/v1/_meta",
		LifecycleStatus:     "active",
	}, "listAPINamespaces"), func(context.Context, *struct{}) (*namespaceInventoryOutput, error) {
		return &namespaceInventoryOutput{Body: NewNamespaceInventoryEnvelope(nil, "", "v1", zeroServedAt())}, nil
	})

	huma.Register(app, operationWithProblem(RouteRecord{
		Method:              "GET",
		Path:                "/v1/_meta/web-build",
		OperationID:         "getWebBuild",
		RequestSchema:       "WebBuildRequest",
		ResponseSchema:      "WebBuildEnvelope",
		Example:             map[string]any{"stale": false},
		AuthAudience:        "public",
		AuthClass:           AuthClassNone,
		TenantSource:        TenantSourceNone,
		ObjectPredicate:     "none",
		Capability:          "public.read",
		RateLimitPolicyKey:  "public.meta.read.v1",
		AuditEvent:          "api.versioning.web_build.read",
		ErrorCodes:          []string{"api.invalid_version_policy_request", "rate.limit_exceeded", "system.internal", "web.build_stale"},
		GeneratedClientTag:  "meta",
		PackageExportName:   "getWebBuild",
		APIMajor:            1,
		SchemaVersion:       "1.0.0",
		NamespacePathPrefix: "/v1/_meta",
		LifecycleStatus:     "active",
	}, "getWebBuild"), func(context.Context, *webBuildInput) (*webBuildOutput, error) {
		return &webBuildOutput{Body: NewWebBuildEnvelope(apiversioning.WebBuildDecision{}, "", "v1", zeroServedAt())}, nil
	})

	huma.Register(app, operationWithProblem(RouteRecord{
		Method:              "GET",
		Path:                "/v1/_meta/support/blocked-client",
		OperationID:         "getBlockedClientSupport",
		RequestSchema:       "BlockedClientSupportRequest",
		ResponseSchema:      "BlockedClientSupportEnvelope",
		Example:             map[string]any{"support_code": "blocked_client"},
		AuthAudience:        "public",
		AuthClass:           AuthClassNone,
		TenantSource:        TenantSourceNone,
		ObjectPredicate:     "none",
		Capability:          "public.read",
		RateLimitPolicyKey:  "public.meta.read.v1",
		AuditEvent:          "api.versioning.blocked_client_support.read",
		ErrorCodes:          []string{"api.invalid_blocked_client_support_request", "rate.limit_exceeded", "system.internal"},
		GeneratedClientTag:  "meta",
		PackageExportName:   "getBlockedClientSupport",
		APIMajor:            1,
		SchemaVersion:       "1.0.0",
		NamespacePathPrefix: "/v1/_meta",
		LifecycleStatus:     "active",
		ForceUpgradeAllowed: true,
		KillSwitchAllowed:   true,
	}, "getBlockedClientSupport"), func(context.Context, *blockedClientSupportInput) (*blockedClientSupportOutput, error) {
		return &blockedClientSupportOutput{Body: NewBlockedClientSupportEnvelope("force_upgrade", "mobile.force_upgrade_required", "")}, nil
	})
}

func registerV2024CatalogDocumentationRoutes(app huma.API) {
	huma.Register(app, operationWithProblem(catalogCategoriesRouteRecord(), "listCatalogCategories"), func(context.Context, *catalogCategoryListInput) (*catalogCategoryListOutput, error) {
		parent := "11111111-aaaa-4aaa-8aaa-111111111111"
		return &catalogCategoryListOutput{Body: CatalogCategoryListEnvelope{
			Data: CatalogCategoryListResponse{Categories: []CatalogCategoryResponse{
				{CategoryID: parent, DisplayName: "Staples", SortOrder: 10},
				{CategoryID: "22222222-aaaa-4aaa-8aaa-222222222222", ParentCategoryID: &parent, DisplayName: "Rice", SortOrder: 20},
			}, Page: CatalogCategoryPageMetadata{Limit: 100, NextCursor: "", HasMore: false, Sort: "sort_order ASC, display_name ASC, category_id ASC"}},
			Meta: sampleResponseMeta(),
		}}, nil
	})
	huma.Register(app, operationWithProblem(catalogListingsRouteRecord(), "listCatalogListings"), func(context.Context, *catalogListingListInput) (*catalogListingListOutput, error) {
		mrp := int32(12000)
		selling := int32(9900)
		quantity := "4.000"
		stockVersion := int64(7)
		freshness := "2026-07-09T12:00:00Z"
		brand := "Zapna"
		imageUploadID := "99999999-9999-4999-8999-999999999999"
		return &catalogListingListOutput{Body: CatalogListingListEnvelope{
			Data: CatalogListingListResponse{
				Listings: []CatalogListingSummary{{
					ListingID: "11111111-bbbb-4bbb-8bbb-111111111111",
					Product: CatalogListingProductResponse{
						ProductID:     "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
						DisplayName:   "Basmati Rice",
						Brand:         &brand,
						PackSize:      "1 kg",
						UnitOfMeasure: "kg",
						ImageUploadID: &imageUploadID,
					},
					Category:       CatalogListingCategoryResponse{CategoryID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", DisplayName: "Staples"},
					Price:          CatalogListingPriceResponse{MRPPaise: &mrp, SellingPricePaise: &selling},
					Stock:          CatalogListingStockResponse{QuantityAvailable: &quantity, State: "in_stock", Version: &stockVersion, FreshnessAt: &freshness},
					IsOrderable:    true,
					ListingVersion: 3,
				}},
				Page: CatalogPageMetadata{Limit: 25, NextCursor: "", HasMore: false, Sort: "category_sort_order ASC, product_display_name ASC, listing_id ASC"},
			},
			Meta: sampleResponseMeta(),
		}}, nil
	})
	huma.Register(app, operationWithProblem(catalogListingDetailRouteRecord(), "getCatalogListing"), func(context.Context, *catalogListingDetailInput) (*catalogListingDetailOutput, error) {
		mrp := int32(12000)
		selling := int32(9900)
		quantity := "4.000"
		stockVersion := int64(7)
		freshness := "2026-07-09T12:00:00Z"
		brand := "Zapna"
		imageUploadID := "99999999-9999-4999-8999-999999999999"
		return &catalogListingDetailOutput{Body: CatalogListingDetailEnvelope{
			Data: CatalogListingDetailResponse{Listing: CatalogListingDetail{
				CatalogListingSummary: CatalogListingSummary{
					ListingID: "11111111-bbbb-4bbb-8bbb-111111111111",
					Product: CatalogListingProductResponse{
						ProductID:     "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
						DisplayName:   "Basmati Rice",
						Brand:         &brand,
						PackSize:      "1 kg",
						UnitOfMeasure: "kg",
						ImageUploadID: &imageUploadID,
					},
					Category:       CatalogListingCategoryResponse{CategoryID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", DisplayName: "Staples"},
					Price:          CatalogListingPriceResponse{MRPPaise: &mrp, SellingPricePaise: &selling},
					Stock:          CatalogListingStockResponse{QuantityAvailable: &quantity, State: "in_stock", Version: &stockVersion, FreshnessAt: &freshness},
					IsOrderable:    true,
					ListingVersion: 3,
				},
				SourceRefs: []CatalogSourceRef{
					{Kind: "listing_import_run", ID: "77777777-7777-4777-8777-777777777777"},
					{Kind: "stock_import_run", ID: "88888888-8888-4888-8888-888888888888"},
				},
			}},
			Meta: sampleResponseMeta(),
		}}, nil
	})
	publishOp := operationWithProblem(catalogPublishRouteRecord(), "publishCatalog")
	publishOp.DefaultStatus = http.StatusAccepted
	huma.Register(app, publishOp, func(context.Context, *catalogPublishApplyInput) (*catalogPublishApplyOutput, error) {
		return &catalogPublishApplyOutput{Status: http.StatusAccepted, Body: CatalogPublishApplyEnvelope{
			Data: CatalogPublishApplyResponse{
				PublishLedgerID:   "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
				SourceImportRunID: "33333333-3333-4333-8333-333333333333",
				Classification:    "applied",
				BeforeHash:        "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
				AfterHash:         "sha256:abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789",
				RowCounts:         CatalogPublishApplyRowCounts{Category: 1, Product: 1, Listing: 1, Stock: 1},
				MutationCounts:    CatalogPublishMutationCounts{Created: CatalogPublishApplyRowCounts{Category: 1, Product: 1, Listing: 1, Stock: 1}},
				Warnings:          []CatalogPublishApplyWarning{},
				AppliedAt:         "2026-07-09T12:00:00Z",
			},
			Meta: sampleResponseMeta(),
		}}, nil
	})
	huma.Register(app, operationWithProblem(catalogSnapshotRouteRecord(), "createCatalogListingSnapshot"), func(context.Context, *catalogSnapshotInput) (*catalogSnapshotOutput, error) {
		mrp := int32(12000)
		selling := int32(9900)
		quantity := "4.000"
		stockVersion := int64(7)
		freshness := "2026-07-10T12:00:00Z"
		brand := "Zapna"
		barcode := "8901234567890"
		localSKU := "RICE-001"
		imageUploadID := "99999999-9999-4999-8999-999999999999"
		return &catalogSnapshotOutput{Body: CatalogSnapshotEnvelope{
			Data: CatalogSnapshotResponse{Snapshot: CatalogSnapshot{
				ListingID: "33333333-3333-4333-8333-333333333333",
				Product: CatalogSnapshotProductResponse{
					ProductID:     "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
					DisplayName:   "Basmati Rice",
					Brand:         &brand,
					PackSize:      "1 kg",
					UnitOfMeasure: "kg",
					Barcode:       &barcode,
					LocalSKU:      &localSKU,
					ImageUploadID: &imageUploadID,
				},
				Category:       CatalogListingCategoryResponse{CategoryID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", DisplayName: "Staples"},
				Price:          CatalogListingPriceResponse{MRPPaise: &mrp, SellingPricePaise: &selling},
				Stock:          CatalogListingStockResponse{QuantityAvailable: &quantity, State: "in_stock", Version: &stockVersion, FreshnessAt: &freshness},
				IsOrderable:    true,
				ListingVersion: 42,
				SourceRefs: []CatalogSourceRef{
					{Kind: "listing_import_run", ID: "77777777-7777-4777-8777-777777777777"},
					{Kind: "stock_import_run", ID: "88888888-8888-4888-8888-888888888888"},
				},
				SnapshotHash: "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
			}},
			Meta: sampleResponseMeta(),
		}}, nil
	})
	huma.Register(app, operationWithProblem(catalogVisibilityRouteRecord(), "updateCatalogListingVisibility"), func(context.Context, *catalogVisibilityInput) (*catalogVisibilityOutput, error) {
		return &catalogVisibilityOutput{Body: CatalogVisibilityEnvelope{
			Data: CatalogVisibilityResponse{
				Listing: CatalogVisibilityListingResponse{
					ListingID:         "33333333-3333-4333-8333-333333333333",
					PreviousStatus:    "published",
					Status:            "hidden",
					IsOrderable:       false,
					Version:           43,
					SourceImportRunID: "77777777-7777-4777-8777-777777777777",
				},
				AuditEventRef: "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
			},
			Meta: sampleResponseMeta(),
		}}, nil
	})
	huma.Register(app, operationWithProblem(operatorCatalogListRouteRecord(), "listOperatorCatalogListings"), func(context.Context, *operatorCatalogListInput) (*operatorCatalogListOutput, error) {
		mrp := int32(12000)
		selling := int32(9900)
		return &operatorCatalogListOutput{Body: OperatorCatalogEnvelope{
			Data: OperatorCatalogResponse{
				Listings: []OperatorCatalogListing{{
					ListingID: "33333333-3333-4333-8333-333333333333", ProductID: "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
					DisplayName: "Basmati Rice", Brand: "Zapna", PackSize: "1", UnitOfMeasure: "kg",
					LocalSKU: "RICE-001", MRPPaise: &mrp, SellingPricePaise: &selling,
					AvailableStock: "4.000", StockState: "in_stock", PrimaryImageState: "pending",
					Status: "published", IsOrderable: false, Version: 42,
					SourceImportRunID: "77777777-7777-4777-8777-777777777777",
				}},
				HasMore: false,
			},
			Meta: sampleResponseMeta(),
		}}, nil
	})
	huma.Register(app, operationWithProblem(catalogPrimaryImageRouteRecord(), "attachCatalogListingPrimaryImage"), func(context.Context, *catalogPrimaryImageInput) (*catalogPrimaryImageOutput, error) {
		return &catalogPrimaryImageOutput{Body: CatalogPrimaryImageEnvelope{
			Data: CatalogPrimaryImageResponse{
				Listing: CatalogPrimaryImageListingResponse{
					ListingID:         "33333333-3333-4333-8333-333333333333",
					ProductID:         "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
					ImageUploadID:     "44444444-4444-4444-8444-444444444444",
					PrimaryImageRef:   "images/products/44444444-4444-4444-8444-444444444444/card.webp",
					PrimaryImageState: "ready",
					Status:            "published",
					IsOrderable:       true,
					Version:           43,
					SourceImportRunID: "77777777-7777-4777-8777-777777777777",
				},
				AuditEventRef: "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
			},
			Meta: sampleResponseMeta(),
		}}, nil
	})
}

func registerV2068OrderDocumentationRoutes(app huma.API) {
	huma.Register(app, operationWithProblem(customerCartReadRouteRecord(), "getCustomerCart"), func(context.Context, *customerCartReadInput) (*customerCartOutput, error) {
		return &customerCartOutput{Body: sampleCustomerCartEnvelope()}, nil
	})
	huma.Register(app, operationWithProblem(customerCartReplaceRouteRecord(), "replaceCustomerCart"), func(context.Context, *customerCartReplaceInput) (*customerCartOutput, error) {
		return &customerCartOutput{Body: sampleCustomerCartEnvelope()}, nil
	})
	checkoutPreviewOperation := operationWithProblem(customerCheckoutPreviewRouteRecord(), "previewCustomerCheckout")
	checkoutPreviewOperation.DefaultStatus = http.StatusCreated
	huma.Register(app, checkoutPreviewOperation, func(context.Context, *customerCheckoutPreviewInput) (*customerCheckoutPreviewOutput, error) {
		return &customerCheckoutPreviewOutput{
			Status: http.StatusCreated,
			Body: CustomerCheckoutPreviewEnvelope{
				Data: CustomerCheckoutPreviewResponse{
					QuoteID:               "33333333-3333-4333-8333-333333333333",
					CartID:                "55555555-5555-4555-8555-555555555555",
					CartVersion:           4,
					AddressID:             "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
					AddressVersion:        3,
					ServiceabilityVersion: 5,
					Window: CustomerFulfilmentWindowResponse{
						SlotID:           "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
						Version:          2,
						LocalServiceDate: "2026-08-14",
						StartsAt:         time.Date(2026, 8, 14, 4, 30, 0, 0, time.UTC),
						EndsAt:           time.Date(2026, 8, 14, 6, 30, 0, 0, time.UTC),
						CutoffAt:         time.Date(2026, 8, 14, 3, 30, 0, 0, time.UTC),
					},
					CommercialConfigurationVersion: 6,
					SubtotalPaise:                  15000,
					DeliveryFeePaise:               500,
					TotalPaise:                     15500,
					PaymentMethod:                  "cod",
					ExpiresAt:                      time.Date(2026, 8, 14, 3, 40, 0, 0, time.UTC),
				},
				Meta: sampleResponseMeta(),
			},
		}, nil
	})
	operation := operationWithProblem(orderAdmissionRouteRecord(), "admitCustomerOrder")
	operation.DefaultStatus = http.StatusCreated
	huma.Register(app, operation, func(context.Context, *customerOrderAdmissionInput) (*customerOrderAdmissionOutput, error) {
		return &customerOrderAdmissionOutput{
			Status: http.StatusCreated,
			Body: CustomerOrderAdmissionEnvelope{
				Data: CustomerOrderAdmissionResponse{
					OrderID:          "44444444-4444-4444-8444-444444444444",
					OrderNumber:      "ZP-444444444444",
					Status:           "confirmed",
					SubtotalPaise:    15000,
					DeliveryFeePaise: 500,
					TotalPaise:       15500,
					CODDuePaise:      15500,
				},
				Meta: sampleResponseMeta(),
			},
		}, nil
	})
	for _, surface := range []string{"customer", "operator", "picker", "rider"} {
		record := orderListRouteRecord(surface)
		huma.Register(
			app,
			operationWithProblem(record, record.OperationID),
			func(context.Context, *orderListInput) (*orderListOutput, error) {
				return &orderListOutput{Body: sampleOrderListEnvelope()}, nil
			},
		)
	}
	for _, surface := range []string{"picker", "rider"} {
		record := fulfilmentActionRouteRecord(surface)
		huma.Register(
			app,
			operationWithProblem(record, record.OperationID),
			func(context.Context, *fulfilmentActionInput) (*fulfilmentActionOutput, error) {
				return &fulfilmentActionOutput{Body: FulfilmentActionEnvelope{
					Data: FulfilmentActionResponse{
						OrderID:     "44444444-4444-4444-8444-444444444444",
						OrderNumber: "ZP-444444444444", Status: "picking",
						CODDuePaise: 15500, CODCollectedPaise: 0,
						TaskState: "claimed", Version: 2,
					},
					Meta: sampleResponseMeta(),
				}}, nil
			},
		)
	}
}

func sampleOrderListEnvelope() OrderListEnvelope {
	return OrderListEnvelope{
		Data: []OrderProjectionResponse{{
			OrderID:     "44444444-4444-4444-8444-444444444444",
			OrderNumber: "ZP-444444444444", Status: "picking",
			StoreName: "Pilot Supermarket", PaymentMethod: "cod",
			SubtotalPaise: 15000, DisplaySubtotal: "₹150.00",
			DeliveryFeePaise: 500, DisplayDeliveryFee: "₹5.00",
			TotalPaise: 15500, DisplayTotal: "₹155.00",
			CODDuePaise: 15500, DisplayCODDue: "₹155.00",
			WindowSnapshot: map[string]any{
				"slot_id": "66666666-6666-4666-8666-666666666666",
				"mode":    "delivery",
			},
			Lines: []OrderLineProjectionResponse{{
				OrderLineID:  "77777777-7777-4777-8777-777777777777",
				ListingID:    "88888888-8888-4888-8888-888888888888",
				ProductID:    "99999999-9999-4999-8999-999999999999",
				ApprovedName: "Pilot Rice", PackSnapshot: map[string]any{
					"pack_size": "1 kg", "unit_of_measure": "kg",
				},
				Quantity: 1, UnitPricePaise: 15000,
				DisplayUnitPrice: "₹150.00", LineTotalPaise: 15000,
				DisplayLineTotal: "₹150.00", State: "reserved",
			}},
			PickerTaskID:    "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
			PickerTaskState: "claimed", Version: 2,
			DisplayCODCollected: "₹0.00",
			AdmittedAt:          "2026-08-11T17:40:00Z",
			UpdatedAt:           "2026-08-11T17:45:00Z",
		}},
		Meta: sampleResponseMeta(),
	}
}

func registerV2071FulfilmentWindowDocumentationRoutes(app huma.API) {
	huma.Register(
		app,
		operationWithProblem(
			customerFulfilmentWindowsRouteRecord(),
			"listCustomerFulfilmentWindows",
		),
		func(context.Context, *customerFulfilmentWindowsInput) (*customerFulfilmentWindowsOutput, error) {
			return &customerFulfilmentWindowsOutput{Body: CustomerFulfilmentWindowsEnvelope{
				Data: CustomerFulfilmentWindowsResponse{
					AddressID:      "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
					AddressVersion: 1,
					Windows: []CustomerFulfilmentWindowResponse{{
						SlotID:           "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
						Version:          1,
						LocalServiceDate: "2026-08-14",
						StartsAt:         time.Date(2026, 8, 14, 4, 30, 0, 0, time.UTC),
						EndsAt:           time.Date(2026, 8, 14, 6, 30, 0, 0, time.UTC),
						CutoffAt:         time.Date(2026, 8, 14, 3, 30, 0, 0, time.UTC),
					}},
				},
				Meta: sampleResponseMeta(),
			}}, nil
		},
	)
	huma.Register(
		app,
		operationWithProblem(
			operatorFulfilmentWindowTemplatesReadRouteRecord(),
			"listOperatorFulfilmentWindowTemplates",
		),
		func(context.Context, *operatorFulfilmentWindowTemplateListInput) (*operatorFulfilmentWindowTemplateListOutput, error) {
			return &operatorFulfilmentWindowTemplateListOutput{
				Body: OperatorFulfilmentWindowTemplatePage{Items: []OperatorFulfilmentWindowTemplateResponse{}},
			}, nil
		},
	)
	operation := operationWithProblem(
		operatorFulfilmentWindowTemplateCreateRouteRecord(),
		"createOperatorFulfilmentWindowTemplate",
	)
	operation.DefaultStatus = http.StatusCreated
	huma.Register(
		app,
		operation,
		func(context.Context, *operatorFulfilmentWindowTemplateCreateInput) (*operatorFulfilmentWindowTemplateCreateOutput, error) {
			return &operatorFulfilmentWindowTemplateCreateOutput{
				Status: http.StatusCreated,
				Body: OperatorFulfilmentWindowTemplateEnvelope{
					Data: OperatorFulfilmentWindowTemplateEnvelopeData{
						Template: OperatorFulfilmentWindowTemplateResponse{
							TemplateID:            "cccccccc-cccc-4ccc-8ccc-cccccccccccc",
							Version:               1,
							Mode:                  "delivery",
							LocalStartMinute:      600,
							DurationMinutes:       120,
							Capacity:              10,
							PreparationLeadMinute: 60,
							EffectiveFrom:         time.Date(2026, 8, 14, 0, 0, 0, 0, time.UTC),
							State:                 "enabled",
						},
					},
				},
			}, nil
		},
	)
}

func registerV2014ServiceabilityDocumentationRoutes(app huma.API) {
	huma.Register(
		app,
		operationWithProblem(
			operatorStoreSettingsReadRouteRecord(),
			"readOperatorStoreSettings",
		),
		func(context.Context, *operatorStoreSettingsReadInput) (*operatorStoreSettingsOutput, error) {
			return &operatorStoreSettingsOutput{Body: sampleOperatorStoreSettingsEnvelope()}, nil
		},
	)
	huma.Register(
		app,
		operationWithProblem(
			operatorStoreSettingsUpdateRouteRecord(),
			"updateOperatorStoreSettings",
		),
		func(context.Context, *operatorStoreSettingsUpdateInput) (*operatorStoreSettingsOutput, error) {
			return &operatorStoreSettingsOutput{Body: sampleOperatorStoreSettingsEnvelope()}, nil
		},
	)
	huma.Register(
		app,
		operationWithProblem(
			customerLocationAutocompleteRouteRecord(),
			"autocompleteCustomerLocation",
		),
		func(context.Context, *customerLocationAutocompleteInput) (*customerLocationAutocompleteOutput, error) {
			return &customerLocationAutocompleteOutput{Body: CustomerLocationAutocompleteEnvelope{
				Data: CustomerLocationAutocompleteResponse{
					Suggestions: []CustomerLocationSuggestion{{
						PlaceID: "ChIJKanjikuzhyPilot", PrimaryText: "Kanjikuzhy",
						SecondaryText: "Kottayam, Kerala, India",
						FullText:      "Kanjikuzhy, Kottayam, Kerala, India",
					}},
				},
				Meta: sampleResponseMeta(),
			}}, nil
		},
	)
	huma.Register(
		app,
		operationWithProblem(
			customerLocationPlaceDetailsRouteRecord(),
			"getCustomerLocationPlaceDetails",
		),
		func(context.Context, *customerLocationPlaceDetailsInput) (*customerLocationResolvedPlaceOutput, error) {
			return &customerLocationResolvedPlaceOutput{
				Body: sampleCustomerLocationResolvedPlaceEnvelope(),
			}, nil
		},
	)
	huma.Register(
		app,
		operationWithProblem(
			customerLocationReverseGeocodeRouteRecord(),
			"reverseGeocodeCustomerLocation",
		),
		func(context.Context, *customerLocationReverseGeocodeInput) (*customerLocationResolvedPlaceOutput, error) {
			return &customerLocationResolvedPlaceOutput{
				Body: sampleCustomerLocationResolvedPlaceEnvelope(),
			}, nil
		},
	)
	huma.Register(
		app,
		operationWithProblem(
			operatorServiceabilityPolicyReadRouteRecord(),
			"readOutletServiceability",
		),
		func(context.Context, *struct{}) (*operatorServiceabilityPolicyOutput, error) {
			return &operatorServiceabilityPolicyOutput{Body: OperatorServiceabilityPolicyEnvelope{
				Data: OperatorServiceabilityPolicyResponse{
					StoreID:  "20000000-0000-4000-8000-000000000003",
					OutletID: "20000000-0000-4000-8000-000000000004",
					Version:  1, CenterLatitudeE7: 95940000,
					CenterLongitudeE7: 765238000, DeliveryRadiusMeters: 5000,
				},
				Meta: sampleResponseMeta(),
			}}, nil
		},
	)
	huma.Register(
		app,
		operationWithProblem(
			operatorServiceabilityPolicyConfigureRouteRecord(),
			"configureOutletServiceability",
		),
		func(context.Context, *operatorServiceabilityPolicyConfigureInput) (*operatorServiceabilityPolicyOutput, error) {
			return &operatorServiceabilityPolicyOutput{Body: OperatorServiceabilityPolicyEnvelope{
				Data: OperatorServiceabilityPolicyResponse{
					StoreID:  "20000000-0000-4000-8000-000000000003",
					OutletID: "20000000-0000-4000-8000-000000000004",
					Version:  1, CenterLatitudeE7: 95940000,
					CenterLongitudeE7: 765238000, DeliveryRadiusMeters: 5000,
				},
				Meta: sampleResponseMeta(),
			}}, nil
		},
	)
	huma.Register(
		app,
		operationWithProblem(customerSelectedAddressReadRouteRecord(), "readSelectedCustomerAddress"),
		func(context.Context, *struct{}) (*customerSelectedAddressOutput, error) {
			return &customerSelectedAddressOutput{Body: CustomerSelectedAddressEnvelope{
				Data: CustomerSelectedAddressResponse{
					AddressID: "20000000-0000-4000-8000-000000000001", AddressVersion: 1,
					Label: "Home", AddressLine1: "12 Market Road", City: "Kottayam",
					State: "Kerala", PostalCode: "686001",
					LatitudeE7: 95940000, LongitudeE7: 765238000,
					DecisionID: "20000000-0000-4000-8000-000000000002", ServiceabilityVersion: 1,
					StoreID:     "20000000-0000-4000-8000-000000000003",
					OutletID:    "20000000-0000-4000-8000-000000000004",
					Serviceable: true, Reason: "within_radius", DistanceMeters: 240,
				},
				Meta: sampleResponseMeta(),
			}}, nil
		},
	)
	huma.Register(
		app,
		operationWithProblem(customerAddressConfirmRouteRecord(), "confirmCustomerAddress"),
		func(context.Context, *customerAddressConfirmInput) (*customerAddressConfirmOutput, error) {
			return &customerAddressConfirmOutput{Body: CustomerAddressConfirmEnvelope{
				Data: CustomerAddressConfirmResponse{
					AddressID:             "20000000-0000-4000-8000-000000000001",
					AddressVersion:        1,
					DecisionID:            "20000000-0000-4000-8000-000000000002",
					ServiceabilityVersion: 1,
					StoreID:               "20000000-0000-4000-8000-000000000003",
					OutletID:              "20000000-0000-4000-8000-000000000004",
					Serviceable:           true, Reason: "within_radius", DistanceMeters: 240,
				},
				Meta: sampleResponseMeta(),
			}}, nil
		},
	)
}

func sampleOperatorStoreSettingsEnvelope() OperatorStoreSettingsEnvelope {
	return OperatorStoreSettingsEnvelope{
		Data: OperatorStoreSettingsResponse{
			StoreID:    "20000000-0000-4000-8000-000000000003",
			OutletID:   "20000000-0000-4000-8000-000000000004",
			Configured: true, Version: 1,
			LegalName:        "Pilot Supermarket Private Limited",
			SupportPhoneE164: "+919876543210",
			AddressLine1:     "12 Market Road",
			City:             "Kottayam",
			State:            "Kerala",
			PostalCode:       "686001",
			TimeZone:         "Asia/Kolkata",
			OpensAtLocal:     "08:00",
			ClosesAtLocal:    "22:00",
		},
		Meta: sampleResponseMeta(),
	}
}

func sampleCustomerLocationResolvedPlaceEnvelope() CustomerLocationResolvedPlaceEnvelope {
	return CustomerLocationResolvedPlaceEnvelope{
		Data: CustomerLocationResolvedPlaceResponse{
			ProviderPlaceID:  "ChIJKanjikuzhyPilot",
			FormattedAddress: "Kanjikuzhy, Kottayam, Kerala 686004, India",
			AddressLine1:     "Kanjikuzhy", City: "Kottayam", State: "Kerala",
			PostalCode: "686004", LatitudeE7: 95916000, LongitudeE7: 765222000,
		},
		Meta: sampleResponseMeta(),
	}
}

func sampleCustomerCartEnvelope() CustomerCartEnvelope {
	return CustomerCartEnvelope{
		Data: CustomerCartResponse{
			CartID: "55555555-5555-4555-8555-555555555555", Version: 2,
			State: "active", SubtotalPaise: 19800, DisplaySubtotal: "₹198.00",
			Lines: []CustomerCartLineResponse{{
				ListingID:   "88888888-8888-4888-8888-888888888888",
				ProductID:   "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
				DisplayName: "Basmati Rice", PackSize: "1 kg", UnitOfMeasure: "kg",
				ImageUploadID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
				Quantity:      2, UnitPricePaise: 9900, LineTotalPaise: 19800,
				DisplayUnitPrice: "₹99.00", DisplayLineTotal: "₹198.00",
				AvailableToSell: 5, ListingVersion: 1, StockVersion: 1,
			}},
		},
		Meta: sampleResponseMeta(),
	}
}

func registerV2029UploadDocumentationRoutes(app huma.API) {
	stockCreate := operationWithProblem(uploadCreateRouteRecord(KindStockSheetRoute), "createStockSheetUpload")
	stockCreate.DefaultStatus = http.StatusCreated
	huma.Register(app, stockCreate, func(context.Context, *createUploadInput) (*createUploadOutput, error) {
		return sampleCreateUploadOutput("stock_sheet"), nil
	})
	freshProduceCreate := operationWithProblem(uploadCreateRouteRecord(KindFreshProduceSheetRoute), "createFreshProduceSheetUpload")
	freshProduceCreate.DefaultStatus = http.StatusCreated
	huma.Register(app, freshProduceCreate, func(context.Context, *createFreshProduceSheetUploadInput) (*createUploadOutput, error) {
		return sampleCreateUploadOutput("fresh_produce_sheet"), nil
	})
	imageCreate := operationWithProblem(uploadCreateRouteRecord(KindProductImageRoute), "createProductImageUpload")
	imageCreate.DefaultStatus = http.StatusCreated
	huma.Register(app, imageCreate, func(context.Context, *createUploadInput) (*createUploadOutput, error) {
		return sampleCreateUploadOutput("product_image"), nil
	})
	huma.Register(app, operationWithProblem(uploadFinalizeRouteRecord(), "finalizeUpload"), func(context.Context, *finalizeUploadInput) (*uploadMetadataOutput, error) {
		return sampleUploadMetadataOutput("stock_sheet", "scan_queued", "queued"), nil
	})
	huma.Register(app, operationWithProblem(uploadMetadataRouteRecord(), "getUploadMetadata"), func(context.Context, *getUploadMetadataInput) (*uploadMetadataOutput, error) {
		return sampleUploadMetadataOutput("stock_sheet", "scan_queued", "queued"), nil
	})
	huma.Register(app, operationWithProblem(uploadCancelRouteRecord(), "cancelUpload"), func(context.Context, *cancelUploadInput) (*uploadMetadataOutput, error) {
		return sampleUploadMetadataOutput("stock_sheet", "cancelled", "not_required"), nil
	})
	huma.Register(app, operationWithProblem(uploadReadinessRouteRecord(KindStockSheetRoute), "getUploadReadyForParse"), func(context.Context, *uploadReadinessInput) (*stockSheetReadinessOutput, error) {
		return &stockSheetReadinessOutput{CacheControl: "no-store", Body: StockSheetReadinessEnvelope{
			Data: uploadcontract.StockSheetReadiness{
				UploadID: "018f0f52-8c17-7a2e-8c2f-67a18d63d001", TenantID: "00000000-0000-4000-8000-000000000029",
				StoreID: "00000000-0000-4000-8000-000000000039", OutletID: "00000000-0000-4000-8000-000000000049",
				Kind: "stock_sheet", SHA256: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
				DetectedContentType: "text/csv", FinalSizeBytes: 128, ReadyAt: time.Date(2026, 7, 12, 12, 0, 0, 0, time.UTC), State: "ready",
			}, Meta: sampleResponseMeta(),
		}}, nil
	})
	huma.Register(app, operationWithProblem(uploadReadinessRouteRecord(KindProductImageRoute), "getUploadReadyImage"), func(context.Context, *uploadReadinessInput) (*productImageReadinessOutput, error) {
		return &productImageReadinessOutput{CacheControl: "no-store", Body: ProductImageReadinessEnvelope{
			Data: uploadcontract.ProductImageReadiness{
				UploadID: "018f0f52-8c17-7a2e-8c2f-67a18d63d001", TenantID: "00000000-0000-4000-8000-000000000029",
				StoreID: "00000000-0000-4000-8000-000000000039", OutletID: "00000000-0000-4000-8000-000000000049",
				SHA256: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", ReadyAt: time.Date(2026, 7, 12, 12, 0, 0, 0, time.UTC),
				Variants: []uploadcontract.ImageVariantReadiness{
					{Name: "thumbnail", WidthPixels: 160, HeightPixels: 120, SafePublicRef: "/variants/thumbnail"},
					{Name: "listing", WidthPixels: 800, HeightPixels: 600, SafePublicRef: "/variants/listing"},
					{Name: "detail", WidthPixels: 1600, HeightPixels: 1200, SafePublicRef: "/variants/detail"},
				},
			}, Meta: sampleResponseMeta(),
		}}, nil
	})
	originOperation := operationWithProblem(uploadVariantOriginRouteRecord(false), "getUploadVariantOrigin")
	if originOperation.Responses == nil {
		originOperation.Responses = map[string]*huma.Response{}
	}
	originOperation.Responses["200"] = &huma.Response{
		Description: "Verified processed image variant",
		Content: map[string]*huma.MediaType{
			"image/jpeg": {Schema: &huma.Schema{Type: "string", Format: "binary"}},
			"image/png":  {Schema: &huma.Schema{Type: "string", Format: "binary"}},
			"image/webp": {Schema: &huma.Schema{Type: "string", Format: "binary"}},
		},
	}
	huma.Register(app, originOperation, func(context.Context, *uploadVariantOriginInput) (*uploadVariantOriginOutput, error) {
		body := []byte("verified-processed-variant")
		return &uploadVariantOriginOutput{
			CacheControl: "no-store",
			ContentType:  "image/png", ContentLength: int64(len(body)), ETag: `"example-variant-etag"`, Body: body,
		}, nil
	})
	authorizeOperation := operationWithProblem(uploadVariantOriginRouteRecord(true), "authorizeUploadVariantOrigin")
	authorizeOperation.DefaultStatus = http.StatusNoContent
	huma.Register(app, authorizeOperation, func(context.Context, *uploadVariantOriginInput) (*uploadVariantAuthorizeOutput, error) {
		return &uploadVariantAuthorizeOutput{Status: http.StatusNoContent, CacheControl: "no-store"}, nil
	})
}

func registerV2033ImportParserDocumentationRoutes(app huma.API) {
	create := operationWithProblem(parseRunCreateRouteRecord(), "createImportParseRun")
	create.DefaultStatus = http.StatusCreated
	huma.Register(app, create, func(context.Context, *createImportParseRunInput) (*createImportParseRunOutput, error) {
		return &createImportParseRunOutput{Body: CreateImportParseRunEnvelope{
			Data: ImportParseRunCreated{
				ParseRunID:    "11111111-1111-4111-8111-111111111111",
				UploadID:      "22222222-2222-4222-8222-222222222222",
				State:         "created",
				SourceFormat:  "csv",
				ImportKind:    "stock_sheet",
				ParserVersion: "v2-033.1",
				Version:       1,
			},
			Meta: sampleResponseMeta(),
		}}, nil
	})
	huma.Register(
		app,
		operationWithProblem(parseRunSummaryRouteRecord(), "getImportParseRun"),
		func(context.Context, *getImportParseRunInput) (*getImportParseRunOutput, error) {
			now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)
			return &getImportParseRunOutput{Body: ImportParseRunSummaryEnvelope{
				Data: ImportParseRunSummary{
					ParseRunID: "11111111-1111-4111-8111-111111111111", UploadID: "22222222-2222-4222-8222-222222222222",
					UploadSHA256:  sampleImportParserDigest,
					ParserVersion: "v2-033.1", Version: 1, State: "staged", SourceFormat: "csv",
					ImportKind:    "stock_sheet",
					RowCountTotal: 1, RowCountStaged: 1, CreatedAt: now, UpdatedAt: now,
				},
				Meta: sampleResponseMeta(),
			}}, nil
		},
	)
	huma.Register(
		app,
		operationWithProblem(parseRunRowsRouteRecord(), "listImportParseRunRows"),
		func(context.Context, *listImportParseRunRowsInput) (*listImportParseRunRowsOutput, error) {
			return &listImportParseRunRowsOutput{Body: ImportParseRunRowsEnvelope{
				Data: ImportParseRunRowsData{
					ImportKind: "stock_sheet",
					Rows:       []ImportParseRunRow{},
					Page:       PageMetadata{Limit: 25, NextCursor: "", HasMore: false, Sort: "source_sheet_name,source_row_number,staged_row_id"},
				},
				Meta: sampleResponseMeta(),
			}}, nil
		},
	)
	huma.Register(
		app,
		operationWithProblem(parseRunSampleRouteRecord(), "getImportParseRunSample"),
		func(context.Context, *internalImportParseRunInput) (*getImportParseRunSampleOutput, error) {
			return &getImportParseRunSampleOutput{Body: ImportParseRunSampleEnvelope{
				Data: ImportParseRunSample{
					ParseRunID:    "11111111-1111-4111-8111-111111111111",
					UploadSHA256:  sampleImportParserDigest,
					ParserVersion: "v2-033.1", SourceFormat: "csv", RowCountStaged: 1,
					ImportKind: "stock_sheet",
					Rows:       []ImportParseRunSampleRow{}, SampleHash: sampleImportParserDigest,
					InputSnapshotHash: sampleImportParserDigest,
				},
				Meta: sampleResponseMeta(),
			}}, nil
		},
	)
	huma.Register(
		app,
		operationWithProblem(parseRunHandoffRouteRecord(), "getImportParseRunHandoff"),
		func(context.Context, *internalImportParseRunInput) (*getImportParseRunHandoffOutput, error) {
			return &getImportParseRunHandoffOutput{Body: ImportParseRunHandoffEnvelope{
				Data: ImportParseRunHandoff{
					ParseRunID:    "11111111-1111-4111-8111-111111111111",
					UploadSHA256:  sampleImportParserDigest,
					ParserVersion: "v2-033.1", SourceFormat: "csv",
					ImportKind:    "stock_sheet",
					RowCountTotal: 1, RowCountStaged: 1,
					Rows: []ImportParseRunHandoffRow{}, HandoffHash: sampleImportParserDigest,
				},
				Meta: sampleResponseMeta(),
			}}, nil
		},
	)
}

func sampleCreateUploadOutput(kind string) *createUploadOutput {
	contentType := "text/csv"
	if kind == "product_image" {
		contentType = "image/png"
	}
	return &createUploadOutput{
		Status:       http.StatusCreated,
		CacheControl: "no-store",
		Body: CreateUploadEnvelope{
			Data: uploadcontract.CreateUploadResponse{
				UploadID: "018f0f52-8c17-7a2e-8c2f-67a18d63d001",
				Transfer: uploadcontract.TransferTarget{
					URL:       "https://uploads.example.invalid/",
					Fields:    map[string]string{"policy": "ephemeral-policy-value", "Content-Type": contentType},
					ExpiresAt: time.Date(2026, 7, 12, 10, 10, 0, 0, time.UTC),
				},
			},
			Meta: sampleResponseMeta(),
		},
	}
}

func sampleUploadMetadataOutput(kind string, state string, scanState string) *uploadMetadataOutput {
	return &uploadMetadataOutput{
		CacheControl: "no-store",
		Body: UploadMetadataEnvelope{
			Data: uploadcontract.SafeMetadata{
				Scope: uploadcontract.Scope{
					TenantID: "00000000-0000-4000-8000-000000000029",
					StoreID:  "00000000-0000-4000-8000-000000000039",
					OutletID: "00000000-0000-4000-8000-000000000049",
				},
				UploadID:            "018f0f52-8c17-7a2e-8c2f-67a18d63d001",
				Kind:                kind,
				State:               state,
				OriginalFilename:    "stock.csv",
				DeclaredContentType: "text/csv",
				DetectedContentType: "text/csv",
				FinalSizeBytes:      128,
				SHA256:              "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
				ScanState:           scanState,
				ProcessingState:     "not_started",
				UploadedByActorID:   "00000000-0000-4000-8000-000000000059",
				CreatedAt:           time.Date(2026, 7, 12, 10, 0, 0, 0, time.UTC),
				UpdatedAt:           time.Date(2026, 7, 12, 10, 1, 0, 0, time.UTC),
			},
			Meta: sampleResponseMeta(),
		},
	}
}

func registerOwnerOnboardingDocumentationRoutes(app huma.API) {
	operation := operationWithProblem(
		ownerSignupStartRouteRecord(),
		"startInitialOwnerSignup",
	)
	operation.DefaultStatus = http.StatusAccepted
	huma.Register(
		app,
		operation,
		func(context.Context, *initialOwnerSignupStartInput) (*initialOwnerSignupStartOutput, error) {
			return &initialOwnerSignupStartOutput{
				Status: http.StatusAccepted,
				Body: InitialOwnerSignupStartEnvelope{
					Data: InitialOwnerSignupStartResponse{
						SignupAttemptID: "10000000-0000-4000-8000-000000000011",
						OTPChallengeID:  "opaque-proof-flow-ref",
						DeliveryHint:    "if_allowed",
						ExpiresIn:       300,
						RetryAfter:      30,
						State:           "otp_sent",
					},
					Meta: sampleResponseMeta(),
				},
			}, nil
		},
	)
	completeOperation := operationWithProblem(
		ownerSignupCompleteRouteRecord(),
		"completeInitialOwnerSignup",
	)
	completeOperation.DefaultStatus = http.StatusCreated
	huma.Register(
		app,
		completeOperation,
		func(context.Context, *initialOwnerSignupCompleteInput) (*initialOwnerSignupCompleteOutput, error) {
			return &initialOwnerSignupCompleteOutput{
				Status: http.StatusCreated,
				Body: InitialOwnerSignupCompleteEnvelope{
					Data: InitialOwnerSignupCompleteResponse{
						SignupAttemptID: "10000000-0000-4000-8000-000000000010",
						OwnerActorID:    "10000000-0000-4000-8000-000000000011",
						TenantID:        "10000000-0000-4000-8000-000000000012",
						StoreID:         "10000000-0000-4000-8000-000000000013",
						State:           "bootstrapped",
					},
					Meta: sampleResponseMeta(),
				},
			}, nil
		},
	)
	huma.Register(
		app,
		operationWithProblem(ownerStoreShellReadRouteRecord(), "getInitialOwnerStoreShell"),
		func(context.Context, *initialOwnerStoreShellInput) (*initialOwnerStoreShellOutput, error) {
			return &initialOwnerStoreShellOutput{
				Body: InitialOwnerStoreShellEnvelope{
					Data: InitialOwnerStoreShellResponse{
						OwnerActorID: "10000000-0000-4000-8000-000000000011",
						TenantID:     "10000000-0000-4000-8000-000000000012",
						StoreID:      "10000000-0000-4000-8000-000000000013",
						OutletID:     "10000000-0000-4000-8000-000000000014",
						Name:         "Pilot supermarket",
						Status:       "setup",
					},
					Meta: sampleResponseMeta(),
				},
			}, nil
		},
	)
	huma.Register(
		app,
		operationWithProblem(operatorWorkspaceReadRouteRecord(), "getOperatorWorkspace"),
		func(context.Context, *operatorWorkspaceInput) (*operatorWorkspaceOutput, error) {
			return &operatorWorkspaceOutput{
				Body: OperatorWorkspaceEnvelope{
					Data: OperatorWorkspaceResponse{
						ActorID:  "10000000-0000-4000-8000-000000000011",
						TenantID: "10000000-0000-4000-8000-000000000012",
						StoreID:  "10000000-0000-4000-8000-000000000013",
						OutletID: "10000000-0000-4000-8000-000000000014",
						Name:     "Pilot supermarket",
						Status:   "setup",
					},
					Meta: sampleResponseMeta(),
				},
			}, nil
		},
	)
}

func registerV2026AuthDocumentationRoutes(app huma.API) {
	huma.Register(app, operationWithProblem(authStepUpJWKSRouteRecord(), "getAuthStepUpJWKS"), func(context.Context, *struct{}) (*authJWKSOutput, error) {
		return &authJWKSOutput{Body: StepUpJWKS{Keys: []StepUpJWK{}}}, nil
	})
	sendOp := operationWithProblem(authOTPSendRouteRecord(), "sendAuthOTP")
	sendOp.DefaultStatus = http.StatusAccepted
	huma.Register(app, sendOp, func(context.Context, *authOTPSendInput) (*authOTPSendOutput, error) {
		return &authOTPSendOutput{Status: http.StatusAccepted, Body: AuthOTPSendEnvelope{Data: OTPSendResponse{
			ProofFlowRef:      "opaque-proof-flow-ref",
			DeliveryHint:      "if_allowed",
			ExpiresInSeconds:  300,
			RetryAfterSeconds: 30,
		}, Meta: sampleResponseMeta()}}, nil
	})
	huma.Register(app, operationWithProblem(authOTPVerifyRouteRecord(), "verifyAuthOTP"), func(context.Context, *authOTPVerifyInput) (*authOTPVerifyOutput, error) {
		return &authOTPVerifyOutput{Body: AuthOTPVerifyEnvelope{Data: OTPVerifyResponse{
			IdentityContext: OTPIdentityContext{
				ActorID:        "00000000-0000-4000-8000-000000000000",
				ActorType:      "customer",
				AssuranceLevel: "aal1",
				RiskLevel:      "low",
				ExpiresAt:      zeroServedAt(),
			},
		}, Meta: sampleResponseMeta()}}, nil
	})
	huma.Register(app, operationWithProblem(authSessionContextRouteRecord(), "getAuthSessionContext"), func(context.Context, *authSessionContextInput) (*authSessionContextOutput, error) {
		tenantID := "00000000-0000-4000-8000-000000000001"
		return &authSessionContextOutput{Body: AuthSessionContextEnvelope{Data: AuthSessionContextResponse{
			ActorID:         "00000000-0000-4000-8000-000000000000",
			ActorType:       "customer",
			TenantID:        &tenantID,
			DeviceBindingID: "00000000-0000-4000-8000-000000000002",
			AssuranceLevel:  "aal1",
			Capabilities:    []string{"customer.account.read"},
			ExpiresAt:       zeroServedAt(),
		}, Meta: sampleResponseMeta()}}, nil
	})
	deviceBindingOp := operationWithProblem(authDeviceBindingEnrollRouteRecord(), "enrollAuthDeviceBinding")
	deviceBindingOp.DefaultStatus = http.StatusCreated
	huma.Register(app, deviceBindingOp, func(context.Context, *authDeviceBindingEnrollmentInput) (*authDeviceBindingEnrollmentOutput, error) {
		return &authDeviceBindingEnrollmentOutput{
			Status: http.StatusCreated,
			Body: AuthDeviceBindingEnrollmentEnvelope{
				Data: AuthDeviceBindingEnrollmentResponse{
					DeviceBindingID: "00000000-0000-4000-8000-000000000002",
					ClientSurface:   "operator_web",
					CreatedAt:       zeroServedAt(),
				},
				Meta: sampleResponseMeta(),
			},
		}, nil
	})
	challengeOp := operationWithProblem(authStepUpChallengeCreateRouteRecord(), "createAuthStepUpChallenge")
	challengeOp.DefaultStatus = http.StatusCreated
	huma.Register(app, challengeOp, func(context.Context, *authStepUpChallengeCreateInput) (*authStepUpChallengeCreateOutput, error) {
		return &authStepUpChallengeCreateOutput{Status: http.StatusCreated, Body: AuthStepUpChallengeCreateEnvelope{Data: AuthStepUpChallengeCreateResponse{
			ChallengeID:          "00000000-0000-4000-8000-000000000000",
			ActionKey:            "payment_method_remove",
			RequiredProofMethods: []string{"otp"},
			ExpiresInSeconds:     180,
			Nonce:                "AAAAAAAAAAAAAAAAAAAAAA",
		}, Meta: sampleResponseMeta()}}, nil
	})
	totpEnrollmentStartOp := operationWithProblem(authTOTPEnrollmentStartRouteRecord(), "startAuthTOTPEnrollment")
	totpEnrollmentStartOp.DefaultStatus = http.StatusCreated
	huma.Register(app, totpEnrollmentStartOp, func(context.Context, *authTOTPEnrollmentStartInput) (*authTOTPEnrollmentStartOutput, error) {
		return &authTOTPEnrollmentStartOutput{
			Status: http.StatusCreated,
			Body: AuthTOTPEnrollmentStartEnvelope{
				Data: AuthTOTPEnrollmentStartResponse{
					EnrollmentID:     "00000000-0000-4000-8000-000000000000",
					ProvisioningURI:  "otpauth://totp/Zapna%20Pilot?secret=REDACTED&issuer=Zapna",
					ExpiresInSeconds: 300,
				},
				Meta: sampleResponseMeta(),
			},
		}, nil
	})
	huma.Register(app, operationWithProblem(authTOTPEnrollmentConfirmRouteRecord(), "confirmAuthTOTPEnrollment"), func(context.Context, *authTOTPEnrollmentConfirmInput) (*authTOTPEnrollmentConfirmOutput, error) {
		return &authTOTPEnrollmentConfirmOutput{Body: AuthTOTPEnrollmentConfirmEnvelope{
			Data: AuthTOTPEnrollmentConfirmResponse{State: "enrolled"},
			Meta: sampleResponseMeta(),
		}}, nil
	})
	huma.Register(app, operationWithProblem(authTOTPEvidenceRouteRecord(), "createAuthTOTPEvidence"), func(context.Context, *authTOTPEvidenceInput) (*authTOTPEvidenceOutput, error) {
		return &authTOTPEvidenceOutput{Body: AuthTOTPEvidenceEnvelope{
			Data: AuthTOTPEvidenceResponse{ProofMethod: "totp", ProofEvidenceRef: "hmac-sha256:opaque-evidence-reference"},
			Meta: sampleResponseMeta(),
		}}, nil
	})
	huma.Register(app, operationWithProblem(authStepUpChallengeVerifyRouteRecord(), "verifyAuthStepUpChallenge"), func(context.Context, *authStepUpChallengeVerifyInput) (*authStepUpChallengeVerifyOutput, error) {
		return &authStepUpChallengeVerifyOutput{Body: AuthStepUpChallengeVerifyEnvelope{Data: AuthStepUpChallengeVerifyResponse{
			StepUpToken:      "eyJhbGciOiJFZERTQSIsImtpZCI6InN0ZXAtdXAifQ.eyJhdWQiOiJzdGVwX3VwIn0.signature", // #nosec G101 -- static OpenAPI example token, not credential material.
			ActionKey:        "payment_method_remove",
			ExpiresInSeconds: 180,
			TokenClaims: AuthStepUpTokenClaims{
				Audience:   "step_up",
				Capability: "customer.payment_method.delete",
				TargetHash: "v1:target_hash",
				NonceHash:  "v1:nonce_hash",
			},
		}, Meta: sampleResponseMeta()}}, nil
	})
	logoutOp := operationWithProblem(authLogoutRouteRecord(), "logoutAuthSession")
	logoutOp.DefaultStatus = http.StatusNoContent
	huma.Register(app, logoutOp, func(context.Context, *authLogoutInput) (*authLogoutOutput, error) {
		return &authLogoutOutput{Status: http.StatusNoContent}, nil
	})
	huma.Register(app, operationWithProblem(authLogoutAllRouteRecord(), "logoutAllAuthSessions"), func(context.Context, *authLogoutAllInput) (*authLogoutAllOutput, error) {
		return &authLogoutAllOutput{Body: AuthLogoutAllEnvelope{Data: AuthLogoutAllResponse{
			RevokedSessionIDs:        []string{"zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd"},
			AlreadyRevokedSessionIDs: []string{},
		}, Meta: sampleResponseMeta()}}, nil
	})
	huma.Register(app, operationWithProblem(authSessionListRouteRecord(), "listAuthSessions"), func(context.Context, *authSessionListInput) (*authSessionListOutput, error) {
		return &authSessionListOutput{Body: AuthSessionListEnvelope{Data: AuthSessionListResponse{Sessions: []AuthSessionRow{
			{
				SessionID:       "zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd",
				DeviceBindingID: "00000000-0000-4000-8000-000000000002",
				ClientSurface:   "customer_app",
				Status:          "active",
				RiskLevel:       "low",
				CreatedAt:       zeroServedAt(),
				LastSeenAt:      zeroServedAt(),
				ExpiresAt:       zeroServedAt(),
				Current:         true,
			},
		}}, Meta: sampleResponseMeta()}}, nil
	})
	huma.Register(app, operationWithProblem(authSessionRevokeRouteRecord(), "revokeAuthSession"), func(context.Context, *authSessionRevokeInput) (*authSessionRevokeOutput, error) {
		return &authSessionRevokeOutput{Body: AuthSessionRevokeEnvelope{Data: AuthSessionRevokeResponse{
			SessionID:      "zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd",
			Status:         "revoked",
			RevokedAt:      zeroServedAt(),
			AlreadyRevoked: false,
		}, Meta: sampleResponseMeta()}}, nil
	})
	huma.Register(app, operationWithProblem(authSupportRecoveryRiskUnlockRouteRecord(), "unlockAuthSupportRecoveryRisk"), func(context.Context, *authSupportRecoveryRiskUnlockInput) (*authSupportRecoveryRiskUnlockOutput, error) {
		return &authSupportRecoveryRiskUnlockOutput{Body: AuthSupportRecoveryRiskUnlockEnvelope{Data: AuthSupportRecoveryRiskUnlockResponse{
			CaseID:          "00000000-0000-4000-8000-000000000000",
			Status:          "executed",
			RiskStateBefore: "support_review",
			RiskStateAfter:  "clear",
			ExecutedAt:      zeroServedAt(),
		}, Meta: sampleResponseMeta()}}, nil
	})
}

func applyV2026AuthSchemaConstraints(app huma.API) {
	schema := app.OpenAPI().Components.Schemas.Map()["AuthSupportRecoveryRiskUnlockRequest"]
	if schema == nil || schema.Properties == nil {
		return
	}
	if riskStateAfter := schema.Properties["risk_state_after"]; riskStateAfter != nil {
		riskStateAfter.Enum = []any{"clear", "manual_monitoring"}
		if riskStateAfter.Extensions == nil {
			riskStateAfter.Extensions = map[string]any{}
		}
		riskStateAfter.Extensions["x-zapna-enum-mode"] = "closed"
	}
	if reasonCode := schema.Properties["reason_code"]; reasonCode != nil {
		minLength := 1
		maxLength := 80
		reasonCode.MinLength = &minLength
		reasonCode.MaxLength = &maxLength
		reasonCode.Pattern = "^[a-z][a-z0-9_]{0,79}$"
	}
	if evidenceRefs := schema.Properties["evidence_refs"]; evidenceRefs != nil {
		minItems := 1
		maxItems := 20
		evidenceRefs.MinItems = &minItems
		evidenceRefs.MaxItems = &maxItems
		evidenceRefs.UniqueItems = true
		if evidenceRefs.Items == nil {
			evidenceRefs.Items = &huma.Schema{Type: "string"}
		}
		itemMinLength := 1
		itemMaxLength := 160
		evidenceRefs.Items.MinLength = &itemMinLength
		evidenceRefs.Items.MaxLength = &itemMaxLength
		evidenceRefs.Items.Pattern = "^[A-Za-z0-9:_./-]+$"
	}
}

func registerV2032SourceTruthDocumentationRoutes(app huma.API) {
	huma.Register(app, operationWithProblem(sourceTruthGuardrailCheckRouteRecord(), "checkSourceTruthGuardrail"), func(context.Context, *sourceTruthGuardrailCheckInput) (*sourceTruthGuardrailCheckOutput, error) {
		return &sourceTruthGuardrailCheckOutput{Body: SourceTruthGuardrailCheckEnvelope{
			Data: SourceTruthGuardrailCheckResponse{
				GuardrailCode: "guardrail.published_catalog_required_for_checkout",
				Result:        "passed",
				SafeRef:       "listing:listing-001",
				Message:       "Checkout authority is V2-024 Zapna published catalog and stock.",
				EvidenceRef:   "44444444-4444-4444-8444-444444444444",
			},
			Meta: sampleResponseMeta(),
		}}, nil
	})
	huma.Register(app, operationWithProblem(sourceTruthDiagnosticsRouteRecord(), "getSourceTruthDiagnostics"), func(context.Context, *sourceTruthDiagnosticsInput) (*sourceTruthDiagnosticsOutput, error) {
		return &sourceTruthDiagnosticsOutput{Body: SourceTruthDiagnosticsEnvelope{
			Data: SourceTruthDiagnosticsResponse{
				StoreID:               "11111111-1111-4111-8111-111111111111",
				OutletID:              "22222222-2222-4222-8222-222222222222",
				DerivedAuthorityState: "zapna_published_authority",
				EventCounts: []SourceTruthDiagnosticsEventCount{
					{GuardrailCode: "guardrail.published_catalog_required_for_checkout", Result: "passed", SourceSpec: "V2-024", Count: 1},
				},
				LatestSafeRefs: []string{"listing:listing-001"},
				PauseStatus:    "inactive",
				NextActions:    []string{"continue_guarded_import_flow", "confirm_published_catalog_for_checkout"},
			},
			Meta: sampleResponseMeta(),
		}}, nil
	})
}

func registerV2050OperatorImportDocumentationRoutes(app huma.API) {
	registerOperatorImportDocumentationRoute[createMappingRunInput, mappingRunOutput](app, mappingRouteRecords()[0], "Create mapping run")
	registerOperatorImportDocumentationRoute[getMappingRunInput, mappingRunReadOutput](app, mappingRouteRecords()[1], "Get mapping run")
	registerOperatorImportDocumentationRoute[listMappingSuggestionsInput, mappingSuggestionPageOutput](app, mappingRouteRecords()[2], "List mapping suggestions")
	registerOperatorImportDocumentationRoute[reviewMappingSuggestionInput, mappingSuggestionOutput](app, mappingRouteRecords()[3], "Review mapping suggestion")
	registerOperatorImportDocumentationRoute[createMappingProfileInput, mappingProfileOutput](app, mappingRouteRecords()[4], "Create mapping profile")
	registerOperatorImportDocumentationRoute[activateMappingProfileInput, mappingProfileMutationOutput](app, mappingRouteRecords()[5], "Activate mapping profile")
	registerOperatorImportDocumentationRoute[revokeMappingProfileInput, mappingProfileMutationOutput](app, mappingRouteRecords()[6], "Revoke mapping profile")
	registerOperatorImportDocumentationRoute[getMappingProfileInput, mappingProfileMutationOutput](app, mappingRouteRecords()[7], "Get mapping profile")
	registerOperatorImportDocumentationRoute[internalGetMappingRunInput, internalMappingRunOutput](app, mappingInternalRouteRecords()[0], "Read mapping run for an internal worker")
	registerOperatorImportDocumentationRoute[internalGetMappingProfileInput, internalMappingProfileOutput](app, mappingInternalRouteRecords()[1], "Read mapping profile for an internal worker")

	registerOperatorImportDocumentationRoute[createCatalogImportInput, catalogImportRunOutput](app, catalogImportRouteRecords()[0], "Create catalog import run")
	registerOperatorImportDocumentationRoute[getCatalogImportInput, catalogImportRunReadOutput](app, catalogImportRouteRecords()[1], "Get catalog import run")
	registerOperatorImportDocumentationRoute[validateCatalogImportInput, catalogImportRunReadOutput](app, catalogImportRouteRecords()[2], "Validate catalog import run")
	registerOperatorImportDocumentationRoute[getCatalogImportPreviewInput, catalogImportPreviewOutput](app, catalogImportRouteRecords()[3], "Get catalog import preview")
	registerOperatorImportDocumentationRoute[recordCatalogImportDecisionInput, catalogImportDecisionOutput](app, catalogImportRouteRecords()[4], "Record catalog import decision")
	registerOperatorImportDocumentationRoute[BindCatalogImportIdentityInput, catalogIdentityBindingOutput](app, catalogImportRouteRecords()[5], "Bind catalog import row identity")
	registerOperatorImportDocumentationRoute[approveCatalogImportInput, catalogImportApprovalOutput](app, catalogImportRouteRecords()[6], "Approve catalog import run")
	registerOperatorImportDocumentationRoute[applyCatalogImportInput, catalogImportApplyOutput](app, catalogImportRouteRecords()[7], "Apply catalog import run")
	registerOperatorImportDocumentationRoute[repairCatalogImportInput, catalogImportRepairOutput](app, catalogImportRouteRecords()[8], "Repair catalog import run")
	registerOperatorImportDocumentationRoute[getCatalogImportRowActionCoordinateInput, catalogImportRowActionCoordinateOutput](app, catalogImportRouteRecords()[9], "Get catalog import row action coordinate")
	registerOperatorImportDocumentationRoute[recordCatalogImportReviewBatchInput, catalogImportReviewBatchOutput](app, catalogImportRouteRecords()[10], "Record an atomic catalog import review batch")

	registerOperatorImportDocumentationRoute[commercialConfigurationReadInput, commercialConfigurationReadOutput](app, commercialConfigurationReadRouteRecord(), "Get current commercial configuration")
	registerOperatorImportDocumentationRoute[activateCommercialConfigurationInput, activateCommercialConfigurationOutput](app, commercialConfigurationActivationRouteRecord(), "Activate commercial configuration")
	registerOperatorImportDocumentationRoute[publishedConfirmationInput, publishedConfirmationOutput](app, publishedConfirmationRouteRecord(), "Get published import confirmation")
}

func registerOperatorImportDocumentationRoute[I any, O any](app huma.API, record RouteRecord, summary string) {
	op := operationWithProblem(record, summary)
	op.DefaultStatus = operatorImportSuccessStatus(record)
	huma.Register(app, op, func(context.Context, *I) (*O, error) {
		return new(O), nil
	})
}

func operatorImportSuccessStatus(record RouteRecord) int {
	switch record.OperationID {
	case "createMappingRun", "createMappingProfile", "createCatalogImportRun":
		return http.StatusCreated
	default:
		return http.StatusOK
	}
}

func registerV2050AdminDocumentationRoutes(app huma.API) {
	listEnvelope := func() adminListOutput {
		return adminListOutput{Body: NewListEnvelope(nil, PageMetadata{Limit: 100, Sort: "created_at DESC"}, "", "v1", zeroServedAt(), "")}
	}
	mutationEnvelope := func(operation string) adminMutationOutput {
		return adminMutationOutput{Body: NewSuccessEnvelope(map[string]any{"operation": operation}, "", "v1", zeroServedAt())}
	}

	huma.Register(app, operationWithProblem(adminRouteRecord("GET", "/v1/admin/api-versioning/namespaces", "listAPIVersioningNamespaces", "api.versioning.read", "", "api_version.registry_viewed"), "listAPIVersioningNamespaces"), func(context.Context, *adminNamespaceListInput) (*adminListOutput, error) {
		out := listEnvelope()
		return &out, nil
	})
	huma.Register(app, operationWithProblem(adminRouteRecord("POST", "/v1/admin/api-versioning/namespaces", "createAPIVersioningNamespace", "api.versioning.namespace.write", "api.versioning.namespace.write.v1", "api_version.namespace_created"), "createAPIVersioningNamespace"), func(context.Context, *adminBodyInput) (*adminMutationOutput, error) {
		out := mutationEnvelope("createAPIVersioningNamespace")
		return &out, nil
	})
	huma.Register(app, operationWithProblem(adminRouteRecord("GET", "/v1/admin/api-versioning/routes", "listAPIVersioningRoutes", "api.versioning.read", "", "api_version.registry_viewed"), "listAPIVersioningRoutes"), func(context.Context, *adminRouteListInput) (*adminListOutput, error) {
		out := listEnvelope()
		return &out, nil
	})
	huma.Register(app, operationWithProblem(adminRouteRecord("POST", "/v1/admin/api-versioning/routes", "registerAPIVersioningRoute", "api.versioning.route.write", "api.versioning.route.write.v1", "api_version.route_registered"), "registerAPIVersioningRoute"), func(context.Context, *adminBodyInput) (*adminMutationOutput, error) {
		out := mutationEnvelope("registerAPIVersioningRoute")
		return &out, nil
	})
	huma.Register(app, operationWithProblem(adminRouteRecord("PATCH", "/v1/admin/api-versioning/routes/{route_version_id}", "patchAPIVersioningRoute", "api.versioning.route.write", "api.versioning.route.write.v1", "api_version.route_deprecated"), "patchAPIVersioningRoute"), func(context.Context, *adminRouteIDInput) (*adminMutationOutput, error) {
		out := mutationEnvelope("patchAPIVersioningRoute")
		return &out, nil
	})
	huma.Register(app, operationWithProblem(adminRouteRecord("POST", "/v1/admin/api-versioning/routes/{route_version_id}/emergency-sunset", "emergencySunsetAPIVersioningRoute", "api.versioning.emergency_sunset", "api.versioning.emergency_sunset.v1", "api_version.route_emergency_sunset"), "emergencySunsetAPIVersioningRoute"), func(context.Context, *adminRouteIDInput) (*adminMutationOutput, error) {
		out := mutationEnvelope("emergencySunsetAPIVersioningRoute")
		return &out, nil
	})
	huma.Register(app, operationWithProblem(adminRouteRecord("GET", "/v1/admin/api-versioning/mobile-policies", "listAPIVersioningMobilePolicies", "api.versioning.read", "", "api_version.registry_viewed"), "listAPIVersioningMobilePolicies"), func(context.Context, *adminMobilePolicyListInput) (*adminListOutput, error) {
		out := listEnvelope()
		return &out, nil
	})
	huma.Register(app, operationWithProblem(adminRouteRecord("POST", "/v1/admin/api-versioning/mobile-policies", "createAPIVersioningMobilePolicy", "api.versioning.mobile_policy.write", "api.versioning.mobile_policy.write.v1", "api_version.mobile_policy_created"), "createAPIVersioningMobilePolicy"), func(context.Context, *adminBodyInput) (*adminMutationOutput, error) {
		out := mutationEnvelope("createAPIVersioningMobilePolicy")
		return &out, nil
	})
	huma.Register(app, operationWithProblem(adminRouteRecord("PATCH", "/v1/admin/api-versioning/mobile-policies/{policy_id}", "patchAPIVersioningMobilePolicy", "api.versioning.mobile_policy.write", "api.versioning.mobile_policy.write.v1", "api_version.mobile_policy_activated"), "patchAPIVersioningMobilePolicy"), func(context.Context, *adminPolicyIDInput) (*adminMutationOutput, error) {
		out := mutationEnvelope("patchAPIVersioningMobilePolicy")
		return &out, nil
	})
	huma.Register(app, operationWithProblem(adminRouteRecord("GET", "/v1/admin/api-versioning/compatibility", "getAPIVersioningCompatibility", "api.versioning.read", "", "api_version.registry_viewed"), "getAPIVersioningCompatibility"), func(context.Context, *adminCompatibilityInput) (*adminListOutput, error) {
		out := listEnvelope()
		return &out, nil
	})
	huma.Register(app, operationWithProblem(adminRouteRecord("POST", "/v1/admin/api-versioning/eas-rollouts/{rollout_id}/decision", "recordAPIVersioningEASRolloutDecision", "api.versioning.eas_rollout.write", "api.versioning.eas_rollout.write.v1", "api_version.eas_rollout_decision"), "recordAPIVersioningEASRolloutDecision"), func(context.Context, *adminRolloutDecisionInput) (*adminMutationOutput, error) {
		out := mutationEnvelope("recordAPIVersioningEASRolloutDecision")
		return &out, nil
	})
}

func DefaultVersionPolicyRequest(app string, platform string) apiversioning.VersionPolicyRequest {
	return apiversioning.VersionPolicyRequest{
		App:              app,
		Platform:         platform,
		NativeVersion:    apiversioning.SemVer{},
		BuildNumber:      "0",
		RuntimeVersion:   apiversioning.SemVer{},
		UpdateChannel:    apiversioning.MobileChannelProduction,
		APIClientVersion: apiversioning.SemVer{Major: 1},
	}
}

func BuildOpenAPIDocument(info buildinfo.Info) (map[string]any, error) {
	data, err := json.Marshal(BuildAPI(info).OpenAPI())
	if err != nil {
		return nil, err
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	normalizeMetricsOpenAPIContent(doc)
	applyV2032SourceTruthEnumModes(doc)
	applyV2024CatalogPublishEnumModes(doc)
	applyV2029UploadEnumModes(doc)
	applyV2033ImportParserEnumModes(doc)
	applyV2050OperatorImportEnumModes(doc)
	applyPhase1CustomerCommerceEnumModes(doc)
	applyAuthDeviceBindingEnumModes(doc)
	applyClosedEnumModeToOperationParameter(doc, "/v1/internal/catalog/publish", "post", "header", apiversioning.InternalAPIVersionHeader)
	applyClosedEnumModeToOperationParameter(doc, "/v1/internal/catalog/listings/{listing_id}/snapshot", "post", "header", apiversioning.InternalAPIVersionHeader)
	applyClosedEnumModeToOperationParameter(doc, "/v1/internal/uploads/{upload_id}/ready-for-parse", "get", "header", apiversioning.InternalAPIVersionHeader)
	applyClosedEnumModeToOperationParameter(doc, "/v1/internal/uploads/{upload_id}/ready-image", "get", "header", apiversioning.InternalAPIVersionHeader)
	applyClosedEnumModeToOperationParameter(doc, "/v1/internal/imports/parse-runs/{parse_run_id}/sample", "get", "header", apiversioning.InternalAPIVersionHeader)
	applyClosedEnumModeToOperationParameter(doc, "/v1/internal/imports/parse-runs/{parse_run_id}/handoff", "get", "header", apiversioning.InternalAPIVersionHeader)
	applyClosedEnumModeToOperationParameter(doc, "/v1/internal/mapping/runs/{mapping_run_id}", "get", "header", apiversioning.InternalAPIVersionHeader)
	applyClosedEnumModeToOperationParameter(doc, "/v1/internal/mapping/profiles/{mapping_profile_id}", "get", "header", apiversioning.InternalAPIVersionHeader)
	applyOpenAPIExamples(doc, info)
	applyV2024CatalogFixedScaleExamples(doc)
	doc["x-zapna-problem-contracts"] = openAPIProblemContracts()
	return doc, nil
}

func applyPhase1CustomerCommerceEnumModes(doc map[string]any) {
	schemas, ok := openAPISchemas(doc)
	if !ok {
		return
	}
	for _, item := range []struct {
		schemaName string
		fields     []string
	}{
		{schemaName: "CustomerCartResponse", fields: []string{"state"}},
		{schemaName: "CustomerAddressConfirmResponse", fields: []string{"reason"}},
		{schemaName: "FulfilmentActionRequest", fields: []string{"action", "failure_reason"}},
		{schemaName: "FulfilmentActionResponse", fields: []string{"status", "task_state"}},
		{schemaName: "OrderLineProjectionResponse", fields: []string{"state"}},
		{
			schemaName: "OrderProjectionResponse",
			fields: []string{
				"status", "payment_method", "picker_task_state",
				"delivery_task_state",
			},
		},
	} {
		schema, ok := schemas[item.schemaName].(map[string]any)
		if !ok {
			continue
		}
		properties, ok := schema["properties"].(map[string]any)
		if !ok {
			continue
		}
		for _, field := range item.fields {
			if property, ok := properties[field].(map[string]any); ok {
				property["x-zapna-enum-mode"] = "closed"
			}
		}
	}
}

func applyAuthDeviceBindingEnumModes(doc map[string]any) {
	components, ok := doc["components"].(map[string]any)
	if !ok {
		return
	}
	schemas, ok := components["schemas"].(map[string]any)
	if !ok {
		return
	}
	for _, schemaName := range []string{
		"AuthDeviceBindingEnrollmentRequest",
		"AuthDeviceBindingEnrollmentResponse",
	} {
		schema, ok := schemas[schemaName].(map[string]any)
		if !ok {
			continue
		}
		properties, ok := schema["properties"].(map[string]any)
		if !ok {
			continue
		}
		if clientSurface, ok := properties["client_surface"].(map[string]any); ok {
			clientSurface["x-zapna-enum-mode"] = "closed"
		}
	}
}

func openAPIProblemContracts() map[string]any {
	contracts := make(map[string]any, len(ProblemCodeSpecs()))
	for _, spec := range ProblemCodeSpecs() {
		contracts[spec.Code] = map[string]any{"status": spec.Status, "retryable": spec.Retryable}
	}
	return contracts
}

func normalizeMetricsOpenAPIContent(doc map[string]any) {
	paths, ok := doc["paths"].(map[string]any)
	if !ok {
		return
	}
	pathItem, ok := paths["/metrics"].(map[string]any)
	if !ok {
		return
	}
	get, ok := pathItem["get"].(map[string]any)
	if !ok {
		return
	}
	responses, ok := get["responses"].(map[string]any)
	if !ok {
		return
	}
	response, ok := responses["200"].(map[string]any)
	if !ok {
		return
	}
	response["content"] = map[string]any{
		"text/plain": map[string]any{
			"schema": map[string]any{"type": "string"},
		},
	}
}

func applyV2032SourceTruthEnumModes(doc map[string]any) {
	schemas, ok := openAPISchemas(doc)
	if !ok {
		return
	}
	for _, item := range []struct {
		schemaName string
		fields     []string
	}{
		{schemaName: "SourceTruthGuardrailCheckRequest", fields: []string{"source_spec", "current_state", "proposed_action"}},
		{schemaName: "SourceTruthGuardrailCheckResponse", fields: []string{"guardrail_code", "result"}},
		{schemaName: "SourceTruthDiagnosticsResponse", fields: []string{"derived_authority_state", "pause_status"}},
		{schemaName: "SourceTruthDiagnosticsEventCount", fields: []string{"guardrail_code", "result", "source_spec"}},
	} {
		schema, ok := schemas[item.schemaName].(map[string]any)
		if !ok {
			continue
		}
		properties, ok := schema["properties"].(map[string]any)
		if !ok {
			continue
		}
		for _, field := range item.fields {
			property, ok := properties[field].(map[string]any)
			if !ok {
				continue
			}
			property["x-zapna-enum-mode"] = "closed"
		}
	}
	applyV2032SourceTruthSchemaConstraints(schemas)
}

func applyV2024CatalogPublishEnumModes(doc map[string]any) {
	schemas, ok := openAPISchemas(doc)
	if !ok {
		return
	}
	for _, item := range []struct {
		schemaName string
		fields     []string
	}{
		{schemaName: "CatalogPublishCategoryInput", fields: []string{"status"}},
		{schemaName: "CatalogPublishProductInput", fields: []string{"status"}},
		{schemaName: "CatalogPublishListingInput", fields: []string{"status"}},
		{schemaName: "CatalogPublishStockInput", fields: []string{"stock_state"}},
		{schemaName: "CatalogPublishApplyResponse", fields: []string{"classification"}},
		{schemaName: "CatalogPublishApplyWarning", fields: []string{"code"}},
		{schemaName: "CatalogSnapshotRequest", fields: []string{"source_authority"}},
		{schemaName: "CatalogVisibilityRequest", fields: []string{"action", "reason_code"}},
		{schemaName: "CatalogVisibilityListingResponse", fields: []string{"previous_status", "status"}},
		{schemaName: "CatalogPrimaryImageListingResponse", fields: []string{"primary_image_state", "status"}},
		{schemaName: "OperatorCatalogListing", fields: []string{"stock_state", "primary_image_state", "status"}},
	} {
		schema, ok := schemas[item.schemaName].(map[string]any)
		if !ok {
			continue
		}
		properties, ok := schema["properties"].(map[string]any)
		if !ok {
			continue
		}
		for _, field := range item.fields {
			property, ok := properties[field].(map[string]any)
			if !ok {
				continue
			}
			property["x-zapna-enum-mode"] = "closed"
		}
	}
}

func applyV2029UploadEnumModes(doc map[string]any) {
	schemas, ok := openAPISchemas(doc)
	if !ok {
		return
	}
	for _, item := range []struct {
		schemaName string
		fields     []string
	}{
		{schemaName: "CreateFreshProduceSheetUploadRequest", fields: []string{"content_type"}},
		{schemaName: "SafeMetadata", fields: []string{"kind", "state"}},
		{schemaName: "StockSheetReadiness", fields: []string{"kind", "state"}},
		{schemaName: "ImageVariantReadiness", fields: []string{"name"}},
	} {
		schema, ok := schemas[item.schemaName].(map[string]any)
		if !ok {
			continue
		}
		properties, ok := schema["properties"].(map[string]any)
		if !ok {
			continue
		}
		for _, field := range item.fields {
			if property, ok := properties[field].(map[string]any); ok {
				property["x-zapna-enum-mode"] = "closed"
			}
		}
	}
}

func applyV2033ImportParserEnumModes(doc map[string]any) {
	schemas, ok := openAPISchemas(doc)
	if !ok {
		return
	}
	for _, item := range []struct {
		schemaName string
		fields     []string
	}{
		{schemaName: "ImportParseRunCreated", fields: []string{"state", "source_format", "import_kind"}},
		{schemaName: "ImportParseRunSummary", fields: []string{"state", "source_format", "import_kind"}},
		{schemaName: "ImportParseRunRowsData", fields: []string{"import_kind"}},
		{schemaName: "ImportParseRunRow", fields: []string{"row_state"}},
		{schemaName: "ImportParseRunSample", fields: []string{"source_format", "import_kind"}},
		{schemaName: "ImportParseRunHandoff", fields: []string{"source_format", "import_kind"}},
		{schemaName: "ImportParseRunHandoffRow", fields: []string{"row_state"}},
	} {
		schema, ok := schemas[item.schemaName].(map[string]any)
		if !ok {
			continue
		}
		properties, ok := schema["properties"].(map[string]any)
		if !ok {
			continue
		}
		for _, field := range item.fields {
			if property, ok := properties[field].(map[string]any); ok {
				property["x-zapna-enum-mode"] = "closed"
			}
		}
	}
}

func applyV2050OperatorImportEnumModes(doc map[string]any) {
	schemas, ok := openAPISchemas(doc)
	if !ok {
		return
	}
	for _, item := range []struct {
		schemaName string
		fields     []string
	}{
		{schemaName: "CreateMappingRunRequest", fields: []string{"mode"}},
		{schemaName: "MappingRunResponse", fields: []string{"import_kind", "provider_key", "provider_outcome", "state"}},
		{schemaName: "MappingSuggestionResponse", fields: []string{"suggestion_type", "target_field", "reason_code", "provider_key", "review_state"}},
		{schemaName: "MappingProfileResponse", fields: []string{"import_kind", "state"}},
		{schemaName: "CreateCatalogImportRunRequest", fields: []string{"stock_mutation_mode"}},
		{schemaName: "CatalogImportRunResponse", fields: []string{"stock_mutation_mode", "state"}},
		{schemaName: "ValidateCatalogImportRunRequest", fields: []string{"stock_mutation_mode"}},
		{schemaName: "CatalogImportPreviewRow", fields: []string{"decision"}},
		{schemaName: "CatalogImportPreviewInputRow", fields: []string{"decision"}},
		{schemaName: "CatalogImportObservation", fields: []string{"kind", "precision"}},
		{schemaName: "CatalogImportObservationRequest", fields: []string{"kind", "precision"}},
		{schemaName: "RecordCatalogImportDecisionRequest", fields: []string{"decision"}},
		{schemaName: "ReviewMappingSuggestionRequest", fields: []string{"decision"}},
		{schemaName: "CatalogImportDecisionResponse", fields: []string{"decision"}},
		{schemaName: "CatalogImportApprovalResponse", fields: []string{"state"}},
		{schemaName: "CatalogImportApplyResponse", fields: []string{"classification", "state"}},
		{schemaName: "CatalogPublishApplyResponse", fields: []string{"classification"}},
		{schemaName: "CatalogPublishApplyWarning", fields: []string{"code"}},
		{schemaName: "CatalogImportRepairRequest", fields: []string{"classification"}},
		{schemaName: "CatalogImportRepairResponse", fields: []string{"state", "classification"}},
		{schemaName: "CatalogIdentityEntityRequest", fields: []string{"disposition", "rename_intent"}},
		{schemaName: "CatalogIdentityEntityBindingResponse", fields: []string{"disposition", "rename_intent"}},
		{schemaName: "CatalogPublishedImportConfirmationResponse", fields: []string{"import_run_state", "apply_state", "confirmation_state", "projection_state"}},
	} {
		schema, ok := schemas[item.schemaName].(map[string]any)
		if !ok {
			continue
		}
		properties, ok := schema["properties"].(map[string]any)
		if !ok {
			continue
		}
		for _, field := range item.fields {
			if property, ok := properties[field].(map[string]any); ok {
				property["x-zapna-enum-mode"] = "closed"
			}
		}
	}
	for _, schemaName := range []string{"CatalogImportNormalizedCandidate", "MappingProfileResponse"} {
		if schema, ok := schemas[schemaName].(map[string]any); ok {
			if properties, ok := schema["properties"].(map[string]any); ok {
				if field, ok := properties["fields"].(map[string]any); ok {
					field["x-zapna-map-key-enum"] = "product-owned-candidate-fields"
				}
			}
		}
	}
}

func applyClosedEnumModeToOperationParameter(doc map[string]any, path string, method string, in string, name string) {
	paths, ok := doc["paths"].(map[string]any)
	if !ok {
		return
	}
	pathItem, ok := paths[path].(map[string]any)
	if !ok {
		return
	}
	operation, ok := pathItem[method].(map[string]any)
	if !ok {
		return
	}
	parameters, ok := operation["parameters"].([]any)
	if !ok {
		return
	}
	for _, candidate := range parameters {
		parameter, ok := candidate.(map[string]any)
		if !ok || parameter["in"] != in || parameter["name"] != name {
			continue
		}
		schema, ok := parameter["schema"].(map[string]any)
		if !ok {
			return
		}
		if _, hasEnum := schema["enum"]; hasEnum {
			schema["x-zapna-enum-mode"] = "closed"
		}
		return
	}
}

const sourceTruthSensitivePhoneValuePattern = `(?:91|0)?[6-9](?:[_.:-]*[0-9]){9}`
const sourceTruthSensitiveDisallowedFragmentPattern = `(?:[Pp][Aa][Yy]|[Pp][Aa][Yy][Mm][Ee][Nn][Tt]|[Pp][Oo][Ss]|[Pp][Oo][Ss][-_]?[Pp][Aa][Yy][Ll][Oo][Aa][Dd]|[Cc][Aa][Rr][Dd]|[Uu][Pp][Ii]|[Tt][Xx][Nn]|[Rr][Aa][Zz][Oo][Rr][Pp][Aa][Yy]|[Mm][Ss][Gg]91|[Tt][Ww][Ii][Ll][Ii][Oo]|[Pp][Rr][Oo][Vv][Ii][Dd][Ee][Rr]|[Pp][Rr][Oo][Vv][Ii][Dd][Ee][Rr][-_]?[Pp][Aa][Yy][Ll][Oo][Aa][Dd]|[Cc][Uu][Ss][Tt][Oo][Mm][Ee][Rr]|[Rr][Aa][Ww][-_]?[Rr][Oo][Ww]|[Rr][Aa][Ww][-_]?[Ss][Tt][Oo][Cc][Kk]|[Pp][Rr][Oo][Mm][Pp][Tt]|[Ss][Ii][Gg][Nn][Ee][Dd][-_]?[Uu][Rr][Ll]|[Oo][Bb][Jj][Ee][Cc][Tt][-_]?[Kk][Ee][Yy]|[Pp][Ii])`
const sourceTruthSensitiveValueExclusionPattern = `(?![A-Za-z0-9_.:-]*` + sourceTruthSensitivePhoneValuePattern + `)(?![A-Za-z0-9_.:-]*` + sourceTruthSensitiveDisallowedFragmentPattern + `)`
const sourceTruthPolicyMarkerPattern = `(?:auth[_.-]bypass|bypass[_.-]auth|disable[_.-]auth|auth[_.-]disabled|rls[_.-]bypass|bypass[_.-]rls|disable[_.-]rls|rls[_.-]disabled|audit[_.-]bypass|bypass[_.-]audit|disable[_.-]audit|audit[_.-]disabled|idempotency[_.-]bypass|bypass[_.-]idempotency|disable[_.-]idempotency|idempotency[_.-]disabled|tenant[_.-]bypass|disable[_.-]tenant|outlet[_.-]bypass|disable[_.-]outlet|tenant[_.-]outlet[_.-]bypass|skip[_.-]scan[_.-]clean|disable[_.-]scan[_.-]clean|skip[_.-]validation|skip[_.-]approval|disable[_.-]validation|disable[_.-]approval|live[_.-]pos[_.-]authority|pos[_.-]authority|checkout[_.-]pos[_.-]authority|ai[_.-]publish[_.-]authority|ai[_.-]direct[_.-]publish|pos[_.-]writeback|direct[_.-]erp[_.-]access|erp[_.-]direct[_.-]access)`
const sourceTruthContextValuePattern = `(?:` + sourceTruthPolicyMarkerPattern + `|` + sourceTruthSensitiveValueExclusionPattern + `[A-Za-z0-9][A-Za-z0-9_.:-]{0,127})`
const sourceTruthUUIDPattern = `^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`

func applyV2032SourceTruthSchemaConstraints(schemas map[string]any) {
	requestSchema, ok := schemas["SourceTruthGuardrailCheckRequest"].(map[string]any)
	if !ok {
		return
	}
	properties, ok := requestSchema["properties"].(map[string]any)
	if !ok {
		return
	}
	for _, item := range []struct {
		field   string
		example string
	}{
		{field: "store_id", example: "11111111-1111-4111-8111-111111111111"},
		{field: "outlet_id", example: "22222222-2222-4222-8222-222222222222"},
	} {
		if property, ok := properties[item.field].(map[string]any); ok {
			property["minLength"] = float64(36)
			property["maxLength"] = float64(36)
			property["pattern"] = sourceTruthUUIDPattern
			property["example"] = item.example
		}
	}
	// Huma struct tags use Go RE2 regexes; the emitted JSON Schema can carry
	// lookahead-based exclusions that keep docs/client contracts aligned with
	// runtime privacy validation.
	if safeRef, ok := properties["safe_ref"].(map[string]any); ok {
		safeRef["pattern"] = `^(?:(?:upload|parse_run|mapping_run|import_run|listing|order):` + sourceTruthSensitiveValueExclusionPattern + `[A-Za-z0-9][A-Za-z0-9_-]{0,127}|flag:source_truth\.(?:` + sourceTruthPolicyMarkerPattern + `|` + sourceTruthSensitiveValueExclusionPattern + `[A-Za-z0-9][A-Za-z0-9_.-]{0,127}))$`
		safeRef["example"] = "listing:listing-001"
	}
	if responseSchema, ok := schemas["SourceTruthGuardrailCheckResponse"].(map[string]any); ok {
		if responseProperties, ok := responseSchema["properties"].(map[string]any); ok {
			if guardrailCode, ok := responseProperties["guardrail_code"].(map[string]any); ok {
				guardrailCode["example"] = "guardrail.source_file_not_checkout_authority"
			}
			if result, ok := responseProperties["result"].(map[string]any); ok {
				result["example"] = "blocked"
			}
			if message, ok := responseProperties["message"].(map[string]any); ok {
				message["example"] = "Uploaded source evidence is not checkout authority."
			}
			if safeRef, ok := responseProperties["safe_ref"].(map[string]any); ok {
				safeRef["example"] = "listing:listing-001"
			}
			if evidenceRef, ok := responseProperties["evidence_ref"].(map[string]any); ok {
				evidenceRef["minLength"] = float64(36)
				evidenceRef["maxLength"] = float64(36)
				evidenceRef["pattern"] = sourceTruthUUIDPattern
				evidenceRef["example"] = "44444444-4444-4444-8444-444444444444"
			}
		}
	}
	if requestContext, ok := properties["request_context"].(map[string]any); ok {
		requestContext["type"] = "object"
		requestContext["additionalProperties"] = false
		requestContext["maxProperties"] = 7
		requestContext["properties"] = map[string]any{
			"approval_ref":    sourceTruthContextStringSchema(`^approval:`+sourceTruthSensitiveValueExclusionPattern+`[A-Za-z0-9][A-Za-z0-9_-]{0,127}$`, "approval:approval-001"),
			"change_intent":   sourceTruthContextStringSchema(`^`+sourceTruthContextValuePattern+`$`, "preserve_guardrails"),
			"effect":          sourceTruthContextStringSchema(`^`+sourceTruthContextValuePattern+`$`, "preserve_guardrails"),
			"flag_key":        sourceTruthContextStringSchema(`^source_truth\.[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$`, "source_truth.guardrail_checks.enabled"),
			"flag_value":      sourceTruthContextStringSchema(`^`+sourceTruthContextValuePattern+`$`, "enabled"),
			"reason_code":     sourceTruthContextStringSchema(`^`+sourceTruthContextValuePattern+`$`, "guardrail_review"),
			"requested_value": sourceTruthContextStringSchema(`^`+sourceTruthContextValuePattern+`$`, "enabled"),
		}
	}
}

func sourceTruthContextStringSchema(pattern string, example string) map[string]any {
	return map[string]any{
		"type":      "string",
		"minLength": 1,
		"maxLength": 128,
		"pattern":   pattern,
		"example":   example,
	}
}

func openAPISchemas(doc map[string]any) (map[string]any, bool) {
	components, ok := doc["components"].(map[string]any)
	if !ok {
		return nil, false
	}
	schemas, ok := components["schemas"].(map[string]any)
	return schemas, ok
}

func applyOpenAPIExamples(doc map[string]any, info buildinfo.Info) {
	paths, ok := doc["paths"].(map[string]any)
	if !ok {
		return
	}
	records := map[string]RouteRecord{}
	for _, record := range RuntimeRouteRecords(info) {
		record = normalizeRouteRecord(record)
		records[strings.ToUpper(record.Method)+" "+record.Path] = record
	}
	for path, item := range paths {
		operations, ok := item.(map[string]any)
		if !ok {
			continue
		}
		for method, rawOperation := range operations {
			if !isHTTPMethod(method) {
				continue
			}
			operation, ok := rawOperation.(map[string]any)
			if !ok {
				continue
			}
			record, hasRecord := records[strings.ToUpper(method)+" "+path]
			if hasRecord && record.Example != nil {
				operation["x-zapna-example"] = record.Example
			}
			applyOpenAPIRequestExamples(operation, doc, record, hasRecord)
			applyOpenAPIResponseExamples(operation, doc, record, hasRecord)
		}
	}
}

func applyV2024CatalogFixedScaleExamples(doc map[string]any) {
	paths, ok := doc["paths"].(map[string]any)
	if !ok {
		return
	}
	for _, route := range []string{
		"/v1/catalog/categories",
		"/v1/catalog/listings",
		"/v1/catalog/listings/{listing_id}",
		"/v1/internal/catalog/publish",
		"/v1/internal/catalog/listings/{listing_id}/snapshot",
		"/v1/operator/catalog/listings/{listing_id}/visibility",
	} {
		if item, ok := paths[route]; ok {
			replaceV2024CatalogQuantityPlaceholders(item)
		}
	}
}

func replaceV2024CatalogQuantityPlaceholders(value any) {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			if text, ok := child.(string); ok && text == "example" {
				switch key {
				case "quantity_available":
					typed[key] = "4.000"
				case "requested_quantity":
					typed[key] = "1.000"
				}
				continue
			}
			replaceV2024CatalogQuantityPlaceholders(child)
		}
	case []any:
		for _, child := range typed {
			replaceV2024CatalogQuantityPlaceholders(child)
		}
	}
}

func applyOpenAPIRequestExamples(operation map[string]any, doc map[string]any, record RouteRecord, hasRecord bool) {
	requestBody, ok := operation["requestBody"].(map[string]any)
	if !ok {
		return
	}
	content, ok := requestBody["content"].(map[string]any)
	if !ok {
		return
	}
	for mediaType, rawMedia := range content {
		media, ok := rawMedia.(map[string]any)
		if !ok {
			continue
		}
		if mediaType == ProblemContentType {
			continue
		}
		if hasRecord && record.RequestSchema == "SourceTruthGuardrailCheckRequest" && record.Example != nil {
			media["example"] = record.Example
			continue
		}
		if mediaHasExample(media) {
			continue
		}
		example := openAPIExampleValueForSchema(media["schema"], doc, "")
		if isEmptyOpenAPIExample(example) && hasRecord {
			example = record.Example
		}
		if isEmptyOpenAPIExample(example) {
			example = map[string]any{"example": "redacted"}
		}
		media["example"] = example
	}
}

func applyOpenAPIResponseExamples(operation map[string]any, doc map[string]any, record RouteRecord, hasRecord bool) {
	responses, ok := operation["responses"].(map[string]any)
	if !ok {
		return
	}
	for status, rawResponse := range responses {
		response, ok := rawResponse.(map[string]any)
		if !ok {
			continue
		}
		content, ok := response["content"].(map[string]any)
		if !ok {
			continue
		}
		for mediaType, rawMedia := range content {
			media, ok := rawMedia.(map[string]any)
			if !ok || mediaHasExample(media) {
				continue
			}
			if mediaType == ProblemContentType {
				media["example"] = openAPIProblemExample(status, record, hasRecord)
				continue
			}
			if mediaType == "text/plain" {
				media["example"] = "storefront_api_http_requests_total 0\n"
				continue
			}
			example := openAPIExampleValueForSchema(media["schema"], doc, "")
			if isEmptyOpenAPIExample(example) && hasRecord {
				example = record.Example
			}
			if isEmptyOpenAPIExample(example) {
				example = map[string]any{"status": "ok"}
			}
			media["example"] = example
		}
	}
}

func mediaHasExample(media map[string]any) bool {
	if _, ok := media["example"]; ok {
		return true
	}
	if examples, ok := media["examples"].(map[string]any); ok && len(examples) > 0 {
		return true
	}
	return false
}

func openAPIProblemExample(status string, record RouteRecord, hasRecord bool) map[string]any {
	statusCode := http.StatusInternalServerError
	if parsed, err := strconv.Atoi(status); err == nil {
		statusCode = parsed
	}
	code := problemCodeForExampleStatus(statusCode, record, hasRecord)
	spec := problemSpec(code)
	return map[string]any{
		"type":       "https://api.zapna.invalid/problems/" + spec.Code,
		"title":      spec.Title,
		"status":     statusCode,
		"code":       spec.Code,
		"detail":     spec.Detail,
		"request_id": "req_example_0000000000000000",
		"retryable":  spec.Retryable,
		"fields":     []any{},
		"meta":       map[string]any{},
	}
}

func problemCodeForExampleStatus(statusCode int, record RouteRecord, hasRecord bool) string {
	if hasRecord {
		for _, code := range record.ErrorCodes {
			if problemSpec(code).Status == statusCode {
				return code
			}
		}
		for _, code := range record.ErrorCodes {
			if problemSpec(code).Status >= 400 {
				return code
			}
		}
	}
	switch statusCode {
	case http.StatusBadRequest:
		return "request.validation_failed"
	case http.StatusUnauthorized:
		return "auth.identity_session_invalid"
	case http.StatusForbidden:
		return "permission.denied"
	case http.StatusNotFound:
		return "object.not_found"
	case http.StatusConflict:
		return "object.version_conflict"
	case http.StatusRequestEntityTooLarge:
		return "request.body_too_large"
	case http.StatusPreconditionRequired:
		return "request.precondition_required"
	case http.StatusTooManyRequests:
		return "rate.limit_exceeded"
	case http.StatusUpgradeRequired:
		return "api.internal_version_unsupported"
	case http.StatusServiceUnavailable:
		return "system.dependency_unready"
	default:
		return "system.internal"
	}
}

func openAPIExampleValueForSchema(schema any, doc map[string]any, fieldName string) any {
	return openAPIExampleValueForSchemaSeen(schema, doc, fieldName, map[string]struct{}{})
}

func openAPIExampleValueForSchemaSeen(schema any, doc map[string]any, fieldName string, seen map[string]struct{}) any {
	schemaMap, ok := schema.(map[string]any)
	if !ok {
		return nil
	}
	if ref, ok := schemaMap["$ref"].(string); ok {
		if _, exists := seen[ref]; exists {
			return nil
		}
		seen[ref] = struct{}{}
		if resolved := resolveOpenAPISchemaRef(doc, ref); resolved != nil {
			return openAPIExampleValueForSchemaSeen(resolved, doc, fieldName, seen)
		}
	}
	if value, ok := schemaMap["example"]; ok {
		return value
	}
	if values, ok := schemaMap["examples"].([]any); ok && len(values) > 0 {
		return values[0]
	}
	if values, ok := schemaMap["enum"].([]any); ok && len(values) > 0 {
		return values[0]
	}
	for _, composition := range []string{"const", "default"} {
		if value, ok := schemaMap[composition]; ok {
			return value
		}
	}
	for _, composition := range []string{"oneOf", "anyOf", "allOf"} {
		if values, ok := schemaMap[composition].([]any); ok && len(values) > 0 {
			return openAPIExampleValueForSchemaSeen(values[0], doc, fieldName, seen)
		}
	}
	switch openAPISchemaType(schemaMap) {
	case "object":
		return openAPIObjectExample(schemaMap, doc, seen)
	case "array":
		return []any{}
	case "integer", "number":
		return 1
	case "boolean":
		return false
	case "string":
		return openAPIStringExample(schemaMap, fieldName)
	default:
		if _, ok := schemaMap["properties"]; ok {
			return openAPIObjectExample(schemaMap, doc, seen)
		}
		return nil
	}
}

func resolveOpenAPISchemaRef(doc map[string]any, ref string) map[string]any {
	const prefix = "#/components/schemas/"
	if !strings.HasPrefix(ref, prefix) {
		return nil
	}
	components, ok := doc["components"].(map[string]any)
	if !ok {
		return nil
	}
	schemas, ok := components["schemas"].(map[string]any)
	if !ok {
		return nil
	}
	schema, _ := schemas[strings.TrimPrefix(ref, prefix)].(map[string]any)
	return schema
}

func openAPIObjectExample(schema map[string]any, doc map[string]any, seen map[string]struct{}) any {
	properties, ok := schema["properties"].(map[string]any)
	if !ok || len(properties) == 0 {
		return map[string]any{"example": "redacted"}
	}
	required := map[string]struct{}{}
	if requiredValues, ok := schema["required"].([]any); ok {
		for _, value := range requiredValues {
			if key, ok := value.(string); ok {
				required[key] = struct{}{}
			}
		}
	}
	keys := make([]string, 0, len(properties))
	if len(required) > 0 {
		for key := range required {
			if _, exists := properties[key]; exists {
				keys = append(keys, key)
			}
		}
	} else {
		for key := range properties {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	example := make(map[string]any, len(keys))
	for _, key := range keys {
		example[key] = openAPIExampleValueForSchemaSeen(properties[key], doc, key, cloneSeenRefs(seen))
	}
	return example
}

func cloneSeenRefs(seen map[string]struct{}) map[string]struct{} {
	clone := make(map[string]struct{}, len(seen))
	for key := range seen {
		clone[key] = struct{}{}
	}
	return clone
}

func openAPISchemaType(schema map[string]any) string {
	if value, ok := schema["type"].(string); ok {
		return value
	}
	if values, ok := schema["type"].([]any); ok {
		for _, value := range values {
			if kind, ok := value.(string); ok && kind != "null" {
				return kind
			}
		}
	}
	return ""
}

func openAPIStringExample(schema map[string]any, fieldName string) string {
	lowerField := strings.ToLower(fieldName)
	switch lowerField {
	case "safe_ref":
		return "listing:listing-001"
	case "approval_ref":
		return "approval:approval-001"
	case "flag_key":
		return "source_truth.guardrail_checks.enabled"
	}
	if strings.Contains(lowerField, "token") || strings.Contains(lowerField, "secret") ||
		strings.Contains(lowerField, "password") || strings.Contains(lowerField, "signature") ||
		strings.Contains(lowerField, "otp") || strings.Contains(lowerField, "phone") ||
		strings.Contains(lowerField, "email") || strings.Contains(lowerField, "cookie") {
		return "redacted_" + strings.ReplaceAll(strings.Trim(lowerField, "_"), "-", "_")
	}
	switch schema["format"] {
	case "uuid":
		return "00000000-0000-4000-8000-000000000000"
	case "date-time":
		return zeroServedAt().Format(time.RFC3339)
	case "date":
		return "1970-01-01"
	case "uri", "url":
		return "https://example.invalid/resource"
	default:
		return "example"
	}
}

func isEmptyOpenAPIExample(value any) bool {
	if value == nil {
		return true
	}
	if text, ok := value.(string); ok {
		return text == ""
	}
	if object, ok := value.(map[string]any); ok {
		return len(object) == 0
	}
	return false
}

func GenerateOpenAPIJSON(info buildinfo.Info) ([]byte, error) {
	doc, err := BuildOpenAPIDocument(info)
	if err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func OpenAPIRouteKeys(info buildinfo.Info) ([]string, error) {
	doc, err := BuildOpenAPIDocument(info)
	if err != nil {
		return nil, err
	}
	paths, ok := doc["paths"].(map[string]any)
	if !ok {
		return nil, nil
	}
	keys := []string{}
	for path, item := range paths {
		operations, ok := item.(map[string]any)
		if !ok {
			continue
		}
		for method := range operations {
			if isHTTPMethod(method) {
				keys = append(keys, strings.ToUpper(method)+" "+path)
			}
		}
	}
	sort.Strings(keys)
	return keys, nil
}

func WriteOpenAPIFile(path string, info buildinfo.Info) error {
	data, err := GenerateOpenAPIJSON(info)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func ApplyProblemEnvelope(app huma.API) {
	app.OpenAPI().Components.Schemas.Map()["ProblemEnvelope"] = &huma.Schema{
		Type:                 "object",
		AdditionalProperties: false,
		Required:             []string{"type", "title", "status", "code", "detail", "request_id", "retryable", "fields", "meta"},
		Properties: map[string]*huma.Schema{
			"type":       {Type: "string"},
			"title":      {Type: "string"},
			"status":     {Type: "integer"},
			"code":       {Type: "string", Enum: ProblemEnvelopeCodeValues(), Extensions: map[string]any{"x-zapna-enum-mode": "open"}},
			"detail":     {Type: "string"},
			"request_id": {Type: "string"},
			"retryable":  {Type: "boolean"},
			"fields":     {Type: "array", Items: &huma.Schema{Type: "object", AdditionalProperties: true}},
			"meta":       {Type: "object", AdditionalProperties: true},
		},
	}
	errorResponse := &huma.Response{
		Description: "Shared problem envelope.",
		Content: map[string]*huma.MediaType{
			ProblemContentType: {Schema: &huma.Schema{Ref: "#/components/schemas/ProblemEnvelope"}},
		},
	}
	for path, item := range app.OpenAPI().Paths {
		if item == nil {
			continue
		}
		for _, operation := range []*huma.Operation{
			item.Get,
			item.Put,
			item.Post,
			item.Delete,
			item.Options,
			item.Head,
			item.Patch,
			item.Trace,
		} {
			applyProblemResponses(path, operation, errorResponse)
		}
	}
}

func applyProblemResponses(path string, operation *huma.Operation, errorResponse *huma.Response) {
	if operation == nil {
		return
	}
	for code := range operation.Responses {
		if code == "default" || !strings.HasPrefix(code, "2") {
			operation.Responses[code] = errorResponse
		}
	}
	if suppressExplicitProblemStatusForCompatibility(path, "503") {
		delete(operation.Responses, "503")
	}
	operation.Responses["default"] = errorResponse
}

func suppressExplicitProblemStatusForCompatibility(path string, status string) bool {
	return status == "503" && (path == "/health" || path == "/readiness")
}

func sampleResponseMeta() ResponseMeta {
	return NewSuccessEnvelope(map[string]any{}, "", "v1", zeroServedAt()).Meta
}

func isHTTPMethod(method string) bool {
	switch strings.ToLower(method) {
	case "get", "put", "post", "delete", "options", "head", "patch", "trace":
		return true
	default:
		return false
	}
}

func zeroServedAt() time.Time {
	return time.Unix(0, 0).UTC()
}
