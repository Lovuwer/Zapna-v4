package api

import (
	"time"

	"github.com/zapna/core/internal/apiversioning"
)

type ResponseMeta struct {
	RequestID     string `json:"request_id"`
	ServedAt      string `json:"served_at"`
	APIVersion    string `json:"api_version"`
	SchemaVersion string `json:"schema_version,omitempty"`
	FilterHash    string `json:"filter_hash,omitempty"`
}

type SuccessEnvelope struct {
	Data map[string]any `json:"data"`
	Meta ResponseMeta   `json:"meta"`
}

type VersionData struct {
	Service       string `json:"service"`
	Version       string `json:"version"`
	BuildSHA      string `json:"build_sha"`
	SchemaVersion string `json:"schema_version"`
	APIVersion    string `json:"api_version"`
}

type VersionEnvelope struct {
	Data VersionData  `json:"data"`
	Meta ResponseMeta `json:"meta"`
}

type RouteInventoryData struct {
	Routes []apiversioning.PublicRoute `json:"routes"`
}

type RouteInventoryEnvelope struct {
	Data RouteInventoryData `json:"data"`
	Meta ResponseMeta       `json:"meta"`
}

type NamespaceInventoryData struct {
	Namespaces []apiversioning.PublicNamespace `json:"namespaces"`
}

type NamespaceInventoryEnvelope struct {
	Data NamespaceInventoryData `json:"data"`
	Meta ResponseMeta           `json:"meta"`
}

type VersionPolicyEnvelope struct {
	Meta                         apiversioning.VersionPolicyMeta         `json:"_meta"`
	App                          string                                  `json:"app"`
	Platform                     string                                  `json:"platform"`
	Decision                     apiversioning.CompatibilityDecisionKind `json:"decision"`
	ReasonCode                   string                                  `json:"reason_code"`
	NativeVersion                string                                  `json:"native_version"`
	BuildNumber                  string                                  `json:"build_number"`
	RuntimeVersion               string                                  `json:"runtime_version"`
	UpdateChannel                string                                  `json:"update_channel"`
	APIClientVersion             string                                  `json:"api_client_version"`
	MinSupportedNativeVersion    string                                  `json:"min_supported_native_version"`
	RecommendedNativeVersion     string                                  `json:"recommended_native_version"`
	MinSupportedRuntimeVersion   string                                  `json:"min_supported_runtime_version"`
	MinSupportedAPIClientVersion string                                  `json:"min_supported_api_client_version"`
	GraceDeadlineAt              *string                                 `json:"grace_deadline_at"`
	StoreURL                     string                                  `json:"store_url"`
	UpdateCheck                  apiversioning.VersionPolicyUpdateCheck  `json:"update_check"`
	ReleaseNotesURL              string                                  `json:"release_notes_url"`
	Support                      apiversioning.VersionPolicySupport      `json:"support"`
	FeatureFlags                 map[string]bool                         `json:"feature_flags,omitempty"`
}

type WebBuildEnvelope struct {
	Data apiversioning.WebBuildDecision `json:"data"`
	Meta ResponseMeta                   `json:"meta"`
}

type BlockedClientSupportEnvelope struct {
	Meta           apiversioning.VersionPolicyMeta `json:"_meta"`
	SupportCode    string                          `json:"support_code"`
	Decision       string                          `json:"decision"`
	AllowedActions []string                        `json:"allowed_actions"`
	SupportURL     string                          `json:"support_url"`
	StatusPageURL  string                          `json:"status_page_url"`
}

type PageMetadata struct {
	Limit      int    `json:"limit"`
	NextCursor string `json:"next_cursor"`
	HasMore    bool   `json:"has_more"`
	Sort       string `json:"sort"`
}

type ListEnvelope struct {
	Data []map[string]any `json:"data"`
	Page PageMetadata     `json:"page"`
	Meta ResponseMeta     `json:"meta"`
}

func NewSuccessEnvelope(data map[string]any, requestID string, apiVersion string, servedAt time.Time) SuccessEnvelope {
	return SuccessEnvelope{
		Data: data,
		Meta: ResponseMeta{
			RequestID:     requestID,
			ServedAt:      formatServedAt(servedAt),
			APIVersion:    apiVersion,
			SchemaVersion: "1.0.0",
		},
	}
}

func NewVersionEnvelope(data VersionData, requestID string, apiVersion string, servedAt time.Time) VersionEnvelope {
	return VersionEnvelope{
		Data: data,
		Meta: ResponseMeta{
			RequestID:     requestID,
			ServedAt:      formatServedAt(servedAt),
			APIVersion:    apiVersion,
			SchemaVersion: "1.0.0",
		},
	}
}

func NewRouteInventoryEnvelope(routes []apiversioning.PublicRoute, requestID string, apiVersion string, servedAt time.Time) RouteInventoryEnvelope {
	return RouteInventoryEnvelope{
		Data: RouteInventoryData{Routes: routes},
		Meta: ResponseMeta{
			RequestID:     requestID,
			ServedAt:      formatServedAt(servedAt),
			APIVersion:    apiVersion,
			SchemaVersion: "1.0.0",
		},
	}
}

func NewNamespaceInventoryEnvelope(namespaces []apiversioning.PublicNamespace, requestID string, apiVersion string, servedAt time.Time) NamespaceInventoryEnvelope {
	return NamespaceInventoryEnvelope{
		Data: NamespaceInventoryData{Namespaces: namespaces},
		Meta: ResponseMeta{
			RequestID:     requestID,
			ServedAt:      formatServedAt(servedAt),
			APIVersion:    apiVersion,
			SchemaVersion: "1.0.0",
		},
	}
}

func NewVersionPolicyEnvelope(response apiversioning.VersionPolicyResponse, requestID string) VersionPolicyEnvelope {
	response.Meta.RequestID = requestID
	if response.Meta.SchemaVersion == "" {
		response.Meta.SchemaVersion = apiversioning.DefaultSchemaVersion
	}
	return VersionPolicyEnvelope{
		Meta:                         response.Meta,
		App:                          response.App,
		Platform:                     response.Platform,
		Decision:                     response.Decision,
		ReasonCode:                   response.ReasonCode,
		NativeVersion:                response.NativeVersion,
		BuildNumber:                  response.BuildNumber,
		RuntimeVersion:               response.RuntimeVersion,
		UpdateChannel:                response.UpdateChannel,
		APIClientVersion:             response.APIClientVersion,
		MinSupportedNativeVersion:    response.MinSupportedNativeVersion,
		RecommendedNativeVersion:     response.RecommendedNativeVersion,
		MinSupportedRuntimeVersion:   response.MinSupportedRuntimeVersion,
		MinSupportedAPIClientVersion: response.MinSupportedAPIClientVersion,
		GraceDeadlineAt:              response.GraceDeadlineAt,
		StoreURL:                     response.StoreURL,
		UpdateCheck:                  response.UpdateCheck,
		ReleaseNotesURL:              response.ReleaseNotesURL,
		Support:                      response.Support,
		FeatureFlags:                 response.FeatureFlags,
	}
}

func NewWebBuildEnvelope(data apiversioning.WebBuildDecision, requestID string, apiVersion string, servedAt time.Time) WebBuildEnvelope {
	return WebBuildEnvelope{
		Data: data,
		Meta: ResponseMeta{
			RequestID:     requestID,
			ServedAt:      formatServedAt(servedAt),
			APIVersion:    apiVersion,
			SchemaVersion: "1.0.0",
		},
	}
}

func NewBlockedClientSupportEnvelope(decision string, supportCode string, requestID string) BlockedClientSupportEnvelope {
	return BlockedClientSupportEnvelope{
		Meta:           apiversioning.VersionPolicyMeta{SchemaVersion: apiversioning.DefaultSchemaVersion, RequestID: requestID},
		SupportCode:    supportCode,
		Decision:       decision,
		AllowedActions: []string{"open_store", "check_again", "logout", "contact_support"},
		SupportURL:     "https://support.zapna.in/mobile-update",
		StatusPageURL:  "https://status.zapna.in",
	}
}

func NewListEnvelope(data []map[string]any, page PageMetadata, requestID string, apiVersion string, servedAt time.Time, filterHash string) ListEnvelope {
	return ListEnvelope{
		Data: data,
		Page: page,
		Meta: ResponseMeta{
			RequestID:     requestID,
			ServedAt:      formatServedAt(servedAt),
			APIVersion:    apiVersion,
			SchemaVersion: "1.0.0",
			FilterHash:    filterHash,
		},
	}
}

func formatServedAt(value time.Time) string {
	return value.UTC().Format("2006-01-02T15:04:05.000Z")
}
