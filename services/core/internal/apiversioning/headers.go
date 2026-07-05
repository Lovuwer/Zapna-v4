package apiversioning

import (
	"fmt"
	"net/http"
	"time"
)

const (
	APIHeaderVersion       = "X-Zapna-Api-Version"
	SchemaHeaderVersion    = "X-Zapna-Schema-Version"
	RouteStatusHeader      = "X-Zapna-Route-Status"
	DefaultAPIVersion      = "v1"
	DefaultSchemaVersion   = "1.0.0"
	RequestIDHeader        = "X-Request-Id"
	ProblemJSONContentType = "application/problem+json"
	JSONContentType        = "application/json"
)

type VersionHeaderContext struct {
	RequestID     string
	APIVersion    string
	SchemaVersion string
}

type DeprecationHeaderContext struct {
	DeprecatedAt     time.Time
	SunsetAt         time.Time
	ReplacementRoute string
	MigrationDocURL  string
}

func ApplyJSONHeaders(header http.Header, context VersionHeaderContext) {
	if context.RequestID != "" {
		header.Set(RequestIDHeader, context.RequestID)
	}
	header.Set(APIHeaderVersion, valueOrDefault(context.APIVersion, DefaultAPIVersion))
	header.Set(SchemaHeaderVersion, valueOrDefault(context.SchemaVersion, DefaultSchemaVersion))
	header.Set("Content-Type", JSONContentType)
}

func ApplyProblemHeaders(header http.Header, requestID string) {
	if requestID != "" {
		header.Set(RequestIDHeader, requestID)
	}
	header.Set("Content-Type", ProblemJSONContentType)
}

func ApplyDeprecationHeaders(header http.Header, context DeprecationHeaderContext) {
	ApplySunsetHeaders(header, context)
	if !context.DeprecatedAt.IsZero() {
		header.Set("Deprecation", context.DeprecatedAt.UTC().Format(http.TimeFormat))
	}
	header.Set(RouteStatusHeader, string(RouteStatusDeprecated))
}

func ApplySunsetHeaders(header http.Header, context DeprecationHeaderContext) {
	if !context.SunsetAt.IsZero() {
		header.Set("Sunset", context.SunsetAt.UTC().Format(http.TimeFormat))
	}
	if context.ReplacementRoute != "" {
		header.Add("Link", fmt.Sprintf("<%s>; rel=\"successor-version\"", context.ReplacementRoute))
	}
	if context.MigrationDocURL != "" {
		header.Add("Link", fmt.Sprintf("<%s>; rel=\"deprecation\"; type=\"text/html\"", context.MigrationDocURL))
	}
}

func valueOrDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
