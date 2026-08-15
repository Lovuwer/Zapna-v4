package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/buildinfo"
)

const (
	AuthClassNone              = "none"
	AuthClassPublic            = "public"
	AuthClassBearer            = "bearer"
	AuthClassInternalNetwork   = "internal_network"
	AuthClassServiceToken      = "service_token"
	AuthClassProviderSignature = "provider_signature"

	TenantSourceNone            = "none"
	TenantSourceJWTMembership   = "jwt_membership"
	TenantSourceObjectLookup    = "object_lookup"
	TenantSourceProviderMapping = "provider_mapping"
	TenantSourcePlatformCase    = "platform_case"
	TenantSourceWorkerSource    = "worker_source"

	MiddlewareRequestID                     = "request_id"
	MiddlewareRawBodyCapture                = "raw_body_capture"
	MiddlewareProviderSignatureVerification = "provider_signature_verification"
	MiddlewareSchemaValidation              = "schema_validation"
	MiddlewareAuthn                         = "authn"
	MiddlewareTenantResolution              = "tenant_resolution"
	MiddlewareRateLimit                     = "rate_limit"
	MiddlewareIdempotency                   = "idempotency"
	MiddlewareObjectAuthorization           = "object_authorization"
	MiddlewareStepUpGuard                   = "step_up_guard"
	MiddlewareHandler                       = "handler"
	MiddlewareAuditResponse                 = "audit_response"

	IdempotencyStrategyStoredResponse  = "stored_response"
	IdempotencyStrategyResourceRefresh = "resource_refresh"
)

type PaginationMetadata struct {
	CursorFields   []string
	DefaultSort    string
	DefaultLimit   int
	MaxLimit       int
	AllowedFilters []string
}

type RouteRecord struct {
	Method                string
	Path                  string
	OperationID           string
	RequestSchema         string
	ResponseSchema        string
	Example               map[string]any
	AuthAudience          string
	AuthClass             string
	AuthAdapter           string
	TokenFreshness        string
	TenantSource          string
	ObjectPredicate       string
	Capability            string
	Capabilities          []string
	StepUpAction          string
	StepUpActions         []string
	ExpectedVersionFields []string
	IdempotencyScope      string
	IdempotencyStrategy   string
	UploadGuard           string
	FeatureGuard          string
	EmergencyGuard        string
	CatalogGuard          string
	CatalogEmergencyGuard string
	RateLimitPolicyKey    string
	AuditEvent            string
	ErrorCodes            []string
	Pagination            *PaginationMetadata
	GeneratedClientTag    string
	PackageExportName     string
	APIMajor              int
	SchemaVersion         string
	NamespacePathPrefix   string
	LifecycleStatus       string
	DeprecatedAt          time.Time
	SunsetAt              time.Time
	ForceUpgradeAllowed   bool
	KillSwitchAllowed     bool
	MobileImpactRequired  bool
	ReplacementRoute      string
	MigrationDocURL       string
	Internal              bool
	Hidden                bool
}

func ValidateRouteRecord(record RouteRecord) error {
	record = normalizeRouteRecord(record)
	if record.Method == "" || record.Path == "" || record.OperationID == "" ||
		record.RequestSchema == "" || record.ResponseSchema == "" || record.Example == nil ||
		record.AuthAudience == "" || record.AuthClass == "" || record.TenantSource == "" ||
		record.ObjectPredicate == "" || record.Capability == "" || record.RateLimitPolicyKey == "" ||
		record.AuditEvent == "" || len(record.ErrorCodes) == 0 || record.GeneratedClientTag == "" ||
		record.PackageExportName == "" {
		return errors.New("route record is missing required V2-004 metadata")
	}
	if !allowedRoutePath(record.Path) || strings.Contains(record.Path, "{tenant_slug}") {
		return errors.New("route path is not allowed by V2-050")
	}
	if err := validateV2050RouteMetadata(record); err != nil {
		return err
	}
	if strings.HasPrefix(record.OperationID, "tmp") || strings.Contains(record.OperationID, " ") {
		return errors.New("operation id is not stable")
	}
	if routeRequiresIdempotency(record) && record.IdempotencyScope == "" {
		return errors.New("mutating route requires idempotency scope")
	}
	if record.IdempotencyScope != "" && record.IdempotencyStrategy != IdempotencyStrategyStoredResponse && record.IdempotencyStrategy != IdempotencyStrategyResourceRefresh {
		return errors.New("route idempotency strategy is not supported")
	}
	if record.IdempotencyScope == "" && record.IdempotencyStrategy != "" {
		return errors.New("route idempotency strategy requires a scope")
	}
	if strings.HasPrefix(record.Path, "/v1/webhooks/") && record.AuthClass != AuthClassProviderSignature {
		return errors.New("provider webhook route requires provider_signature auth")
	}
	return nil
}

func allowedRoutePath(path string) bool {
	if path == "/health" || path == "/readiness" || path == "/metrics" || path == "/v1/openapi.json" || path == "/v1/version" {
		return true
	}
	for _, prefix := range []string{
		"/v1/customer/", "/v1/operator/", "/v1/owner/", "/v1/admin/", "/v1/auth/", "/v1/catalog/",
		"/v1/mapping/", "/v1/catalog-import/",
		"/v1/picker/", "/v1/rider/",
		"/v1/internal/", "/v1/support/", "/v1/uploads/", "/v1/imports/",
		"/v1/mobile/customer/", "/v1/mobile/picker/", "/v1/mobile/rider/",
		"/v1/web/", "/v1/webhooks/", "/v1/_meta/",
	} {
		if strings.HasPrefix(path, prefix) {
			return !strings.HasPrefix(path, "/v1/op/") && !strings.HasPrefix(path, "/v1/platform/")
		}
	}
	return false
}

func routeRequiresIdempotency(record RouteRecord) bool {
	return methodRequiresIdempotency(record.Method)
}

func methodRequiresIdempotency(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func OperationFromRouteRecord(record RouteRecord) (huma.Operation, error) {
	record = normalizeRouteRecord(record)
	if err := ValidateRouteRecord(record); err != nil {
		return huma.Operation{}, err
	}
	security := securityRequirementFor(record)
	extensions := map[string]any{
		"x-zapna-tenant-source":           record.TenantSource,
		"x-zapna-auth-audience":           record.AuthAudience,
		"x-zapna-auth-class":              record.AuthClass,
		"x-zapna-auth-adapter":            record.AuthAdapter,
		"x-zapna-capability":              record.Capability,
		"x-zapna-capabilities":            append([]string(nil), record.Capabilities...),
		"x-zapna-object-auth":             record.ObjectPredicate,
		"x-zapna-idempotency-scope":       record.IdempotencyScope,
		"x-zapna-idempotency-strategy":    record.IdempotencyStrategy,
		"x-zapna-catalog-guard":           record.CatalogGuard,
		"x-zapna-catalog-emergency-guard": record.CatalogEmergencyGuard,
		"x-zapna-rate-limit":              record.RateLimitPolicyKey,
		"x-zapna-audit-event":             record.AuditEvent,
		"x-zapna-pagination":              record.Pagination,
		"x-zapna-error-codes":             record.ErrorCodes,
		"x-zapna-generated-client-tag":    record.GeneratedClientTag,
		"x-zapna-package-export":          record.PackageExportName,
		"x-zapna-api-major":               record.APIMajor,
		"x-zapna-schema-version":          record.SchemaVersion,
		"x-zapna-namespace-path-prefix":   record.NamespacePathPrefix,
		"x-zapna-route-lifecycle-status":  record.LifecycleStatus,
		"x-zapna-force-upgrade-allowed":   record.ForceUpgradeAllowed,
		"x-zapna-kill-switch-allowed":     record.KillSwitchAllowed,
		"x-zapna-mobile-impact-required":  record.MobileImpactRequired,
		"x-zapna-replacement-route":       record.ReplacementRoute,
		"x-zapna-migration-doc-url":       record.MigrationDocURL,
		"x-zapna-internal":                record.Internal,
		"x-zapna-hidden":                  record.Hidden,
	}
	if !record.DeprecatedAt.IsZero() {
		extensions["x-zapna-deprecated-at"] = record.DeprecatedAt.UTC().Format(time.RFC3339)
	}
	if !record.SunsetAt.IsZero() {
		extensions["x-zapna-sunset-at"] = record.SunsetAt.UTC().Format(time.RFC3339)
	}
	if record.UploadGuard != "" {
		extensions["x-zapna-upload-guard"] = record.UploadGuard
	}
	if record.FeatureGuard != "" {
		extensions["x-zapna-feature-guard"] = record.FeatureGuard
	}
	if record.EmergencyGuard != "" {
		extensions["x-zapna-emergency-guard"] = record.EmergencyGuard
	}
	if record.StepUpAction != "" {
		extensions["x-zapna-step-up-action"] = record.StepUpAction
	}
	if len(record.StepUpActions) > 0 {
		extensions["x-zapna-step-up-actions"] = append([]string(nil), record.StepUpActions...)
	}
	if len(record.ExpectedVersionFields) > 0 {
		extensions["x-zapna-expected-version-fields"] = append([]string(nil), record.ExpectedVersionFields...)
	}
	return huma.Operation{
		Method:      record.Method,
		Path:        record.Path,
		OperationID: record.OperationID,
		Summary:     record.OperationID,
		Tags:        []string{record.GeneratedClientTag},
		Security:    security,
		Middlewares: routeLifecycleMiddlewares(record),
		Extensions:  extensions,
	}, nil
}

func securityRequirementFor(record RouteRecord) []map[string][]string {
	switch record.AuthClass {
	case AuthClassBearer:
		return []map[string][]string{{"BearerAuth": {}}}
	case AuthClassInternalNetwork:
		return []map[string][]string{{"InternalNetworkAuth": {}, "InternalContractTokenAuth": {}}}
	case AuthClassServiceToken:
		return []map[string][]string{{"ServiceTokenAuth": {}}}
	case AuthClassProviderSignature:
		return []map[string][]string{{"ProviderSignatureAuth": {}}}
	default:
		return []map[string][]string{}
	}
}

func RegisterRoute[I any, O any](app huma.API, record RouteRecord, handler func(context.Context, *I) (*O, error)) error {
	normalized := normalizeRouteRecord(record)
	if normalized.LifecycleStatus == "sunset" {
		return errors.New("sunset route must not be registered with an active handler")
	}
	op, err := OperationFromRouteRecord(record)
	if err != nil {
		return err
	}
	type output struct {
		Body O
	}
	huma.Register(app, op, func(ctx context.Context, input *I) (*output, error) {
		value, err := handler(ctx, input)
		if err != nil {
			return nil, err
		}
		if value == nil {
			return &output{}, nil
		}
		return &output{Body: *value}, nil
	})
	return nil
}

func routeLifecycleMiddlewares(record RouteRecord) huma.Middlewares {
	status := apiversioning.RouteLifecycleStatus(record.LifecycleStatus)
	if status != apiversioning.RouteStatusDeprecated && status != apiversioning.RouteStatusSunset {
		return nil
	}
	headerContext := apiversioning.DeprecationHeaderContext{
		DeprecatedAt:     record.DeprecatedAt,
		SunsetAt:         record.SunsetAt,
		ReplacementRoute: record.ReplacementRoute,
		MigrationDocURL:  record.MigrationDocURL,
	}
	return huma.Middlewares{func(ctx huma.Context, next func(huma.Context)) {
		switch status {
		case apiversioning.RouteStatusDeprecated:
			headers := http.Header{}
			apiversioning.ApplyDeprecationHeaders(headers, headerContext)
			applyHumaHeaders(ctx, headers)
			apiversioning.RecordDeprecationHeadersAttachedFor(apiversioning.RouteLifecycleDecision{
				RoutePattern:  record.Path,
				Method:        record.Method,
				APIMajor:      record.APIMajor,
				SchemaVersion: record.SchemaVersion,
				Status:        apiversioning.RouteStatusDeprecated,
			})
			next(ctx)
		case apiversioning.RouteStatusSunset:
			headers := http.Header{}
			apiversioning.ApplySunsetHeaders(headers, headerContext)
			applyHumaHeaders(ctx, headers)
			requestID, _ := ResolveRequestID(ctx.Header(RequestIDHeader))
			ctx.SetHeader(RequestIDHeader, requestID)
			ctx.SetHeader("Content-Type", ProblemContentType)
			ctx.SetStatus(http.StatusGone)
			_ = json.NewEncoder(ctx.BodyWriter()).Encode(NewProblem("api.route_sunset", requestID, nil, map[string]any{
				"successor":      record.ReplacementRoute,
				"migration_doc":  record.MigrationDocURL,
				"api_major":      record.APIMajor,
				"schema_version": record.SchemaVersion,
				"route_pattern":  record.Path,
			}))
		default:
			next(ctx)
		}
	}}
}

func applyHumaHeaders(ctx huma.Context, headers http.Header) {
	for key, values := range headers {
		for index, value := range values {
			if index == 0 {
				ctx.SetHeader(key, value)
				continue
			}
			ctx.AppendHeader(key, value)
		}
	}
}

func IngressMiddlewareOrderFor(record RouteRecord) []string {
	order := []string{MiddlewareRequestID}
	if strings.HasPrefix(record.Path, "/v1/webhooks/") {
		order = append(order, MiddlewareRawBodyCapture, MiddlewareProviderSignatureVerification)
	}
	order = append(order,
		MiddlewareSchemaValidation,
		MiddlewareAuthn,
		MiddlewareTenantResolution,
		MiddlewareRateLimit,
		MiddlewareIdempotency,
		MiddlewareObjectAuthorization,
	)
	if record.StepUpAction != "" || len(record.StepUpActions) > 0 {
		order = append(order, MiddlewareStepUpGuard)
	}
	return append(order, MiddlewareHandler, MiddlewareAuditResponse)
}

var schemaVersionPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

func normalizeRouteRecord(record RouteRecord) RouteRecord {
	record.ForceUpgradeAllowed = record.ForceUpgradeAllowed && apiversioning.IsForceUpgradeAllowedRoute(record.Path)
	record.KillSwitchAllowed = record.KillSwitchAllowed && apiversioning.IsKillSwitchAllowedRoute(record.Path)
	if record.LifecycleStatus == "" {
		record.LifecycleStatus = "active"
	}
	if record.SchemaVersion == "" {
		record.SchemaVersion = "1.0.0"
	}
	if record.APIMajor == 0 {
		record.APIMajor, _ = apiMajorFromPath(record.Path)
	}
	if record.NamespacePathPrefix == "" {
		record.NamespacePathPrefix = inferNamespacePathPrefix(record.Path)
	}
	if record.Internal || record.AuthClass == AuthClassInternalNetwork || record.AuthAudience == "internal" {
		record.Internal = true
	}
	if len(record.Capabilities) == 0 && record.Capability != "" {
		record.Capabilities = []string{record.Capability}
	}
	if record.IdempotencyScope != "" && record.IdempotencyStrategy == "" {
		record.IdempotencyStrategy = IdempotencyStrategyStoredResponse
	}
	if record.StepUpAction != "" || len(record.StepUpActions) > 0 {
		record.ErrorCodes = appendMissingProblemCodes(record.ErrorCodes, protectedSessionStepUpErrorCodes())
	}
	return record
}

func appendMissingProblemCodes(values, required []string) []string {
	if len(required) == 0 {
		return values
	}
	seen := make(map[string]struct{}, len(values)+len(required))
	for _, value := range values {
		seen[value] = struct{}{}
	}
	for _, value := range required {
		if _, ok := seen[value]; ok {
			continue
		}
		values = append(values, value)
		seen[value] = struct{}{}
	}
	return values
}

func validateV2050RouteMetadata(record RouteRecord) error {
	if record.LifecycleStatus != "active" && record.LifecycleStatus != "deprecated" && record.LifecycleStatus != "sunset" && record.LifecycleStatus != "proposed" {
		return errors.New("route lifecycle status is not supported")
	}
	if !schemaVersionPattern.MatchString(record.SchemaVersion) {
		return errors.New("route schema version must be SemVer")
	}
	if isUnversionedException(record.Path) {
		return nil
	}
	if record.NamespacePathPrefix == "" {
		return errors.New("route record is missing namespace path prefix")
	}
	if record.APIMajor <= 0 {
		return errors.New("route record is missing API major")
	}
	major, err := apiMajorFromPath(record.Path)
	if err != nil {
		return err
	}
	if major != record.APIMajor {
		return errors.New("route API major does not match path")
	}
	if !isCanonicalNamespace(record.NamespacePathPrefix) {
		return errors.New("route namespace is not registered as a V2-050 canonical root")
	}
	if namespaceMajor, err := apiMajorFromPath(record.NamespacePathPrefix); err != nil || namespaceMajor != record.APIMajor {
		return errors.New("route API major does not match namespace")
	}
	if !templateAwarePathPrefixMatch(record.NamespacePathPrefix, record.Path) {
		return errors.New("route path does not segment-boundary match namespace")
	}
	if record.Path == "/v1/webhooks/{provider}/{event_family}" && record.LifecycleStatus == "active" {
		return errors.New("active webhook provider event-family catch-all is forbidden")
	}
	return nil
}

func isUnversionedException(path string) bool {
	return path == "/health" || path == "/readiness" || path == "/metrics"
}

func apiMajorFromPath(path string) (int, error) {
	if !strings.HasPrefix(path, "/v") {
		return 0, errors.New("route path does not start with API major")
	}
	rest := strings.TrimPrefix(path, "/v")
	slash := strings.Index(rest, "/")
	if slash <= 0 {
		return 0, errors.New("route path does not include API major segment")
	}
	return strconv.Atoi(rest[:slash])
}

func inferNamespacePathPrefix(path string) string {
	switch {
	case path == "/v1/openapi.json":
		return "/v1/openapi.json"
	case strings.HasPrefix(path, "/v1/mobile/customer/"):
		return "/v1/mobile/customer"
	case strings.HasPrefix(path, "/v1/mobile/picker/"):
		return "/v1/mobile/picker"
	case strings.HasPrefix(path, "/v1/mobile/rider/"):
		return "/v1/mobile/rider"
	case strings.HasPrefix(path, "/v1/webhooks/"):
		return "/v1/webhooks/{provider}"
	case strings.HasPrefix(path, "/v1/web/"):
		return "/v1/web/{surface}"
	case strings.HasPrefix(path, "/v1/_meta/"):
		return "/v1/_meta"
	}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) >= 2 && parts[0] == "v1" {
		return "/" + parts[0] + "/" + parts[1]
	}
	return ""
}

func isCanonicalNamespace(prefix string) bool {
	switch prefix {
	case "/v1/customer", "/v1/operator", "/v1/owner", "/v1/admin", "/v1/auth", "/v1/catalog", "/v1/mapping", "/v1/catalog-import", "/v1/picker", "/v1/rider",
		"/v1/internal", "/v1/support", "/v1/uploads", "/v1/imports",
		"/v1/mobile/customer", "/v1/mobile/picker", "/v1/mobile/rider",
		"/v1/web/{surface}", "/v1/webhooks/{provider}", "/v1/_meta", "/v1/openapi.json", "/v1/version":
		return true
	default:
		return false
	}
}

func templateAwarePathPrefixMatch(prefix, path string) bool {
	if path == prefix || strings.HasPrefix(path, prefix+"/") {
		return true
	}
	prefixSegments := strings.Split(strings.Trim(prefix, "/"), "/")
	pathSegments := strings.Split(strings.Trim(path, "/"), "/")
	if len(pathSegments) < len(prefixSegments) {
		return false
	}
	for index, segment := range prefixSegments {
		if strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}") {
			if pathSegments[index] == "" || strings.Contains(pathSegments[index], "{") {
				return false
			}
			continue
		}
		if pathSegments[index] != segment {
			return false
		}
	}
	return true
}

func RuntimeRouteRecords(info buildinfo.Info) []RouteRecord {
	return []RouteRecord{
		baseRouteRecord(http.MethodGet, "/health", "getHealth", "public.read", AuthClassNone, "public", false),
		baseRouteRecord(http.MethodGet, "/readiness", "getReadiness", "system.readiness.read", AuthClassInternalNetwork, "internal", true),
		baseRouteRecord(http.MethodGet, "/metrics", "getInternalMetrics", "metrics.read", AuthClassInternalNetwork, "internal", true),
		openAPIRouteRecord(),
		versionRouteRecord(info),
		catalogCategoriesRouteRecord(),
		catalogListingsRouteRecord(),
		catalogListingDetailRouteRecord(),
		customerCartReadRouteRecord(),
		customerCartReplaceRouteRecord(),
		customerFulfilmentWindowsRouteRecord(),
		customerCheckoutPreviewRouteRecord(),
		operatorFulfilmentWindowTemplatesReadRouteRecord(),
		operatorFulfilmentWindowTemplateCreateRouteRecord(),
		customerSelectedAddressReadRouteRecord(),
		customerAddressConfirmRouteRecord(),
		customerLocationAutocompleteRouteRecord(),
		customerLocationPlaceDetailsRouteRecord(),
		customerLocationReverseGeocodeRouteRecord(),
		operatorStoreSettingsReadRouteRecord(),
		operatorStoreSettingsUpdateRouteRecord(),
		operatorServiceabilityPolicyReadRouteRecord(),
		operatorServiceabilityPolicyConfigureRouteRecord(),
		orderAdmissionRouteRecord(),
		orderListRouteRecord("customer"),
		orderListRouteRecord("operator"),
		orderListRouteRecord("picker"),
		orderListRouteRecord("rider"),
		fulfilmentActionRouteRecord("picker"),
		fulfilmentActionRouteRecord("rider"),
		catalogPublishRouteRecord(),
		catalogSnapshotRouteRecord(),
		operatorCatalogListRouteRecord(),
		catalogVisibilityRouteRecord(),
		catalogPrimaryImageRouteRecord(),
		uploadCreateRouteRecord(KindStockSheetRoute),
		uploadCreateRouteRecord(KindFreshProduceSheetRoute),
		uploadCreateRouteRecord(KindProductImageRoute),
		uploadFinalizeRouteRecord(),
		uploadMetadataRouteRecord(),
		uploadCancelRouteRecord(),
		parseRunCreateRouteRecord(),
		parseRunSummaryRouteRecord(),
		parseRunRowsRouteRecord(),
		parseRunSampleRouteRecord(),
		parseRunHandoffRouteRecord(),
		uploadReadinessRouteRecord(KindStockSheetRoute),
		uploadReadinessRouteRecord(KindProductImageRoute),
		uploadVariantOriginRouteRecord(false),
		uploadVariantOriginRouteRecord(true),
		sourceTruthGuardrailCheckRouteRecord(),
		sourceTruthDiagnosticsRouteRecord(),
		commercialConfigurationReadRouteRecord(),
		commercialConfigurationActivationRouteRecord(),
		publishedConfirmationRouteRecord(),
		mappingRouteRecords()[0],
		mappingRouteRecords()[1],
		mappingRouteRecords()[2],
		mappingRouteRecords()[3],
		mappingRouteRecords()[4],
		mappingRouteRecords()[5],
		mappingRouteRecords()[6],
		mappingRouteRecords()[7],
		mappingInternalRouteRecords()[0],
		mappingInternalRouteRecords()[1],
		catalogImportRouteRecords()[0],
		catalogImportRouteRecords()[1],
		catalogImportRouteRecords()[2],
		catalogImportRouteRecords()[3],
		catalogImportRouteRecords()[4],
		catalogImportRouteRecords()[5],
		catalogImportRouteRecords()[6],
		catalogImportRouteRecords()[7],
		catalogImportRouteRecords()[8],
		catalogImportRouteRecords()[9],
		catalogImportRouteRecords()[10],
		metaRouteRecord(http.MethodGet, "/v1/_meta/version-policy", "getVersionPolicy"),
		metaRouteRecord(http.MethodGet, "/v1/_meta/routes", "listAPIRoutes"),
		metaRouteRecord(http.MethodGet, "/v1/_meta/api-namespaces", "listAPINamespaces"),
		metaRouteRecord(http.MethodGet, "/v1/_meta/web-build", "getWebBuild"),
		metaRouteRecord(http.MethodGet, "/v1/_meta/support/blocked-client", "getBlockedClientSupport"),
		authStepUpJWKSRouteRecord(),
		ownerSignupStartRouteRecord(),
		ownerSignupCompleteRouteRecord(),
		ownerStoreShellReadRouteRecord(),
		operatorWorkspaceReadRouteRecord(),
		authOTPSendRouteRecord(),
		authOTPVerifyRouteRecord(),
		authSessionContextRouteRecord(),
		authDeviceBindingEnrollRouteRecord(),
		authStepUpChallengeCreateRouteRecord(),
		authTOTPEnrollmentStartRouteRecord(),
		authTOTPEnrollmentConfirmRouteRecord(),
		authTOTPEvidenceRouteRecord(),
		authStepUpChallengeVerifyRouteRecord(),
		authLogoutRouteRecord(),
		authLogoutAllRouteRecord(),
		authSessionListRouteRecord(),
		authSessionRevokeRouteRecord(),
		authSupportRecoveryRiskUnlockRouteRecord(),
		adminRouteRecord(http.MethodGet, "/v1/admin/api-versioning/namespaces", "listAPIVersioningNamespaces", "api.versioning.read", "", "api_version.registry_viewed"),
		adminRouteRecord(http.MethodPost, "/v1/admin/api-versioning/namespaces", "createAPIVersioningNamespace", "api.versioning.namespace.write", "api.versioning.namespace.write.v1", "api_version.namespace_created"),
		adminRouteRecord(http.MethodGet, "/v1/admin/api-versioning/routes", "listAPIVersioningRoutes", "api.versioning.read", "", "api_version.registry_viewed"),
		adminRouteRecord(http.MethodPost, "/v1/admin/api-versioning/routes", "registerAPIVersioningRoute", "api.versioning.route.write", "api.versioning.route.write.v1", "api_version.route_registered"),
		adminRouteRecord(http.MethodPatch, "/v1/admin/api-versioning/routes/{route_version_id}", "patchAPIVersioningRoute", "api.versioning.route.write", "api.versioning.route.write.v1", "api_version.route_deprecated"),
		adminRouteRecord(http.MethodPost, "/v1/admin/api-versioning/routes/{route_version_id}/emergency-sunset", "emergencySunsetAPIVersioningRoute", "api.versioning.emergency_sunset", "api.versioning.emergency_sunset.v1", "api_version.route_emergency_sunset"),
		adminRouteRecord(http.MethodGet, "/v1/admin/api-versioning/mobile-policies", "listAPIVersioningMobilePolicies", "api.versioning.read", "", "api_version.registry_viewed"),
		adminRouteRecord(http.MethodPost, "/v1/admin/api-versioning/mobile-policies", "createAPIVersioningMobilePolicy", "api.versioning.mobile_policy.write", "api.versioning.mobile_policy.write.v1", "api_version.mobile_policy_created"),
		adminRouteRecord(http.MethodPatch, "/v1/admin/api-versioning/mobile-policies/{policy_id}", "patchAPIVersioningMobilePolicy", "api.versioning.mobile_policy.write", "api.versioning.mobile_policy.write.v1", "api_version.mobile_policy_activated"),
		adminRouteRecord(http.MethodGet, "/v1/admin/api-versioning/compatibility", "getAPIVersioningCompatibility", "api.versioning.read", "", "api_version.registry_viewed"),
		adminRouteRecord(http.MethodPost, "/v1/admin/api-versioning/eas-rollouts/{rollout_id}/decision", "recordAPIVersioningEASRolloutDecision", "api.versioning.eas_rollout.write", "api.versioning.eas_rollout.write.v1", "api_version.eas_rollout_decision"),
	}
}

const (
	KindStockSheetRoute        = "stock_sheet"
	KindFreshProduceSheetRoute = "fresh_produce_sheet"
	KindProductImageRoute      = "product_image"
)

func uploadCreateRouteRecord(kind string) RouteRecord {
	path := "/v1/uploads/stock-sheets"
	operationID := "createStockSheetUpload"
	scope := "upload.create.stock_sheet.v1"
	requestSchema := "CreateStockSheetUploadRequest"
	guard := "uploads.stock_sheet.enabled"
	switch kind {
	case KindFreshProduceSheetRoute:
		path = "/v1/uploads/fresh-produce-sheets"
		operationID = "createFreshProduceSheetUpload"
		scope = "upload.create.fresh_produce_sheet.v1"
		requestSchema = "CreateFreshProduceSheetUploadRequest"
		guard = "uploads.fresh_produce_sheet.enabled"
	case KindProductImageRoute:
		path = "/v1/uploads/product-images"
		operationID = "createProductImageUpload"
		scope = "upload.create.product_image.v1"
		requestSchema = "CreateProductImageUploadRequest"
		guard = "uploads.product_image.enabled"
	}
	record := baseRouteRecord(http.MethodPost, path, operationID, "upload.request", AuthClassBearer, "tenant_member", false)
	record.RequestSchema = requestSchema
	record.ResponseSchema = "CreateUploadEnvelope"
	record.Example = map[string]any{
		"upload_id": "018f0f52-8c17-7a2e-8c2f-67a18d63d001",
	}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = PredicateOperatorTenantMembershipRoute
	record.IdempotencyScope = scope
	record.IdempotencyStrategy = IdempotencyStrategyResourceRefresh
	record.UploadGuard = guard
	record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	record.AuditEvent = "upload.create.accepted"
	record.ErrorCodes = uploadMutationProblemCodes()
	record.GeneratedClientTag = "uploads"
	record.PackageExportName = operationID
	return normalizeRouteRecord(record)
}

const PredicateOperatorTenantMembershipRoute = "operator_tenant_membership"
const PredicateServiceTenantScopeRoute = "service_tenant_scope"

const (
	sampleImportParserParseRunID = "33333333-3333-4333-8333-333333333333"
	sampleImportParserUploadID   = "22222222-2222-4222-8222-222222222222"
)

func parseRunCreateRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/imports/parse-runs", "createImportParseRun", "import.parser.parse.start", AuthClassBearer, "tenant_member", false)
	record.RequestSchema = "CreateImportParseRunRequest"
	record.ResponseSchema = "CreateImportParseRunEnvelope"
	record.Example = map[string]any{
		"parse_run_id":   sampleImportParserParseRunID,
		"upload_id":      sampleImportParserUploadID,
		"state":          "created",
		"source_format":  "csv",
		"import_kind":    "stock_sheet",
		"parser_version": "v2-033.1",
		"version":        1,
	}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = PredicateOperatorTenantMembershipRoute
	record.IdempotencyScope = "import_parser.parse_run.create"
	record.IdempotencyStrategy = IdempotencyStrategyStoredResponse
	record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	record.AuditEvent = "import.parse_run.created"
	record.ErrorCodes = []string{
		"idempotency.key_missing", "idempotency.key_invalid", "idempotency.in_progress", "idempotency.key_reuse",
		"request.invalid_json", "request.body_too_large", "request.validation_failed",
		"auth.capability_denied", "tenant.required", "tenant.context_ambiguous", "object.not_found",
		"rate.limit_exceeded", "audit.write_unavailable",
		"import_parser.upload_not_ready", "import_parser.unsupported_file_type", "import_parser.file_too_large",
		"import_parser.too_many_rows", "import_parser.unsafe_xlsx_features", "import_parser.duplicate_headers",
		"import_parser.no_data_rows", "import_parser.wrong_store_or_outlet", "import_parser.feature_disabled",
		"system.dependency_unready", "system.internal",
	}
	record.GeneratedClientTag = "imports"
	record.PackageExportName = "createImportParseRun"
	return normalizeRouteRecord(record)
}

func parseRunSummaryRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodGet, "/v1/imports/parse-runs/{parse_run_id}", "getImportParseRun", "import.parser.parse.read", AuthClassBearer, "tenant_member", false)
	record.RequestSchema = "GetImportParseRunRequest"
	record.ResponseSchema = "ImportParseRunSummaryEnvelope"
	record.Example = map[string]any{
		"parse_run_id": sampleImportParserParseRunID, "upload_id": sampleImportParserUploadID,
		"upload_sha256":  "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		"parser_version": "v2-033.1", "state": "staged", "source_format": "csv",
		"import_kind":     "stock_sheet",
		"version":         1,
		"row_count_total": 2, "row_count_staged": 2, "row_count_error": 0,
		"created_at": "2026-07-18T00:00:00Z", "updated_at": "2026-07-18T00:00:01Z",
	}
	return parseRunReadRouteRecord(record)
}

func parseRunRowsRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodGet, "/v1/imports/parse-runs/{parse_run_id}/rows", "listImportParseRunRows", "import.parser.parse.read", AuthClassBearer, "tenant_member", false)
	record.RequestSchema = "ListImportParseRunRowsRequest"
	record.ResponseSchema = "ImportParseRunRowsEnvelope"
	record.Example = map[string]any{
		"import_kind": "stock_sheet",
		"rows":        []any{},
		"page": map[string]any{
			"limit": 25, "next_cursor": "", "has_more": false,
			"sort": "source_sheet_name,source_row_number,staged_row_id",
		},
	}
	record = parseRunReadRouteRecord(record)
	record.Pagination = &PaginationMetadata{
		CursorFields: []string{"source_sheet_name", "source_row_number", "staged_row_id"},
		DefaultSort:  "source_sheet_name,source_row_number,staged_row_id", DefaultLimit: 25, MaxLimit: 99,
		AllowedFilters: []string{"include_raw"},
	}
	record.ErrorCodes = append(record.ErrorCodes, "import_parser.feature_disabled")
	return normalizeRouteRecord(record)
}

func parseRunReadRouteRecord(record RouteRecord) RouteRecord {
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = PredicateOperatorTenantMembershipRoute
	record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	record.AuditEvent = "import.parse_run.read"
	record.ErrorCodes = []string{
		"request.validation_failed", "auth.capability_denied", "tenant.required", "tenant.context_ambiguous",
		"object.not_found", "rate.limit_exceeded", "audit.write_unavailable", "system.dependency_unready", "system.internal",
	}
	record.GeneratedClientTag = "imports"
	record.PackageExportName = record.OperationID
	return normalizeRouteRecord(record)
}

func parseRunSampleRouteRecord() RouteRecord {
	record := parseRunDownstreamRouteRecord("/v1/internal/imports/parse-runs/{parse_run_id}/sample", "getImportParseRunSample", "import.parser.mapping.sample.read", "ImportParseRunSampleEnvelope", "import.parse_run.sample.read")
	record.Example = map[string]any{
		"parse_run_id": sampleImportParserParseRunID, "upload_sha256": "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		"parser_version": "v2-033.1", "source_format": "csv", "row_count_staged": 1,
		"import_kind": "stock_sheet",
		"rows":        []any{}, "sample_hash": "sha256:1123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", "input_snapshot_hash": "sha256:2123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
	}
	return normalizeRouteRecord(record)
}

func parseRunHandoffRouteRecord() RouteRecord {
	record := parseRunDownstreamRouteRecord("/v1/internal/imports/parse-runs/{parse_run_id}/handoff", "getImportParseRunHandoff", "import.parser.publish.handoff.read", "ImportParseRunHandoffEnvelope", "import.parse_run.handoff.read")
	record.Example = map[string]any{
		"parse_run_id": sampleImportParserParseRunID, "upload_sha256": "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		"parser_version": "v2-033.1", "source_format": "csv", "row_count_total": 1, "row_count_staged": 1, "row_count_error": 0,
		"import_kind": "stock_sheet",
		"rows":        []any{}, "handoff_hash": "sha256:3123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
	}
	record.ErrorCodes = append(record.ErrorCodes, "import_parser.handoff_integrity_failed")
	return normalizeRouteRecord(record)
}

func parseRunDownstreamRouteRecord(path, operationID, capability, responseSchema, auditEvent string) RouteRecord {
	record := baseRouteRecord(http.MethodGet, path, operationID, capability, AuthClassServiceToken, "internal", true)
	record.RequestSchema = "ImportParseRunDownstreamRequest"
	record.ResponseSchema = responseSchema
	record.AuthAdapter = "ZapnaServiceTokenAdapter"
	record.TenantSource = TenantSourceWorkerSource
	record.ObjectPredicate = PredicateServiceTenantScopeRoute
	record.RateLimitPolicyKey = "catalog.read.default.v1"
	record.AuditEvent = auditEvent
	record.ErrorCodes = []string{
		"api.internal_version_unsupported", "auth.capability_denied", "tenant.required", "tenant.context_ambiguous",
		"object.not_found", "rate.limit_exceeded", "audit.write_unavailable", "system.dependency_unready", "system.internal",
	}
	record.GeneratedClientTag = "internal-imports"
	record.PackageExportName = operationID
	record.Hidden = true
	return record
}

func uploadFinalizeRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/uploads/{upload_id}/finalize", "finalizeUpload", "upload.finalize.request", AuthClassBearer, "tenant_member", false)
	record.RequestSchema = "FinalizeUploadRequest"
	record.ResponseSchema = "UploadMetadataEnvelope"
	record.Example = safeUploadMetadataExample("scan_queued")
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = PredicateOperatorTenantMembershipRoute
	record.IdempotencyScope = "upload.finalize.v1"
	record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	record.AuditEvent = "upload.finalize.requested"
	record.ErrorCodes = uploadMutationProblemCodes()
	record.GeneratedClientTag = "uploads"
	record.PackageExportName = "finalizeUpload"
	return normalizeRouteRecord(record)
}

func uploadMetadataRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodGet, "/v1/uploads/{upload_id}", "getUploadMetadata", "upload.metadata_read", AuthClassBearer, "tenant_or_support", false)
	record.RequestSchema = "GetUploadMetadataRequest"
	record.ResponseSchema = "UploadMetadataEnvelope"
	record.Example = safeUploadMetadataExample("scan_queued")
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceObjectLookup
	record.ObjectPredicate = "tenant_upload_scope_or_exact_support_case"
	record.RateLimitPolicyKey = "catalog.read.default.v1"
	record.AuditEvent = "upload.metadata.read"
	record.ErrorCodes = uploadReadProblemCodes()
	record.GeneratedClientTag = "uploads"
	record.PackageExportName = "getUploadMetadata"
	return normalizeRouteRecord(record)
}

func uploadCancelRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/uploads/{upload_id}/cancel", "cancelUpload", "upload.cancel", AuthClassBearer, "tenant_owner", false)
	record.RequestSchema = "CancelUploadRequest"
	record.ResponseSchema = "UploadMetadataEnvelope"
	record.Example = safeUploadMetadataExample("cancelled")
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "upload_owner_uploader_pending"
	record.IdempotencyScope = "upload.cancel.v1"
	record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	record.AuditEvent = "upload.cancel.accepted"
	record.ErrorCodes = uploadMutationProblemCodes()
	record.GeneratedClientTag = "uploads"
	record.PackageExportName = "cancelUpload"
	return normalizeRouteRecord(record)
}

func uploadReadinessRouteRecord(kind string) RouteRecord {
	path := "/v1/internal/uploads/{upload_id}/ready-for-parse"
	operationID := "getUploadReadyForParse"
	capability := "upload.ready_for_parse.read"
	responseSchema := "StockSheetReadinessEnvelope"
	auditEvent := "upload.ready_for_parse.read"
	if kind == KindProductImageRoute {
		path = "/v1/internal/uploads/{upload_id}/ready-image"
		operationID = "getUploadReadyImage"
		capability = "upload.ready_image.read"
		responseSchema = "ProductImageReadinessEnvelope"
		auditEvent = "upload.ready_image.read"
	}
	record := baseRouteRecord(http.MethodGet, path, operationID, capability, AuthClassServiceToken, "internal", true)
	record.RequestSchema = "UploadReadinessRequest"
	record.ResponseSchema = responseSchema
	record.Example = safeUploadReadinessExample(kind)
	record.AuthAdapter = "ZapnaServiceTokenAdapter"
	record.TenantSource = TenantSourceWorkerSource
	record.ObjectPredicate = PredicateServiceTenantScopeRoute
	record.RateLimitPolicyKey = "catalog.read.default.v1"
	record.AuditEvent = auditEvent
	record.ErrorCodes = append(uploadReadProblemCodes(), "api.internal_version_unsupported", "upload.feature_disabled")
	record.GeneratedClientTag = "internal-uploads"
	record.PackageExportName = operationID
	record.Hidden = true
	return normalizeRouteRecord(record)
}

func uploadVariantOriginRouteRecord(authorizeOnly bool) RouteRecord {
	path := "/v1/internal/uploads/variant-origin/{variant_ref}"
	operationID := "getUploadVariantOrigin"
	responseSchema := "UploadVariantOriginBody"
	if authorizeOnly {
		path = "/v1/internal/uploads/variant-authorize/{variant_ref}"
		operationID = "authorizeUploadVariantOrigin"
		responseSchema = "EmptyResponse"
	}
	record := baseRouteRecord(http.MethodGet, path, operationID, "upload.variant_origin.read", AuthClassServiceToken, "internal", true)
	record.RequestSchema = "UploadVariantOriginRequest"
	record.ResponseSchema = responseSchema
	record.Example = map[string]any{"variant_ref": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"}
	record.AuthAdapter = "ZapnaServiceTokenAdapter"
	record.TenantSource = TenantSourceWorkerSource
	record.ObjectPredicate = PredicateServiceTenantScopeRoute
	record.RateLimitPolicyKey = "upload.variant_origin.image.v1"
	record.AuditEvent = "upload.variant_origin.read"
	record.ErrorCodes = []string{
		"object.not_found", "auth.capability_denied", "api.internal_version_unsupported", "rate.limit_exceeded",
		"audit.write_unavailable", "system.dependency_unready", "system.internal",
	}
	record.GeneratedClientTag = "internal-uploads"
	record.PackageExportName = operationID
	record.Hidden = true
	if authorizeOnly {
		record.LifecycleStatus = "deprecated"
		record.DeprecatedAt = time.Date(2026, time.July, 18, 0, 0, 0, 0, time.UTC)
		record.ReplacementRoute = "/v1/internal/uploads/variant-origin/{variant_ref}"
		record.MigrationDocURL = "docs/plans/V2-029/V2-029-12-authenticated-variant-cache.md"
	}
	return normalizeRouteRecord(record)
}

func safeUploadReadinessExample(kind string) map[string]any {
	base := map[string]any{
		"upload_id": "018f0f52-8c17-7a2e-8c2f-67a18d63d001",
		"tenant_id": "00000000-0000-4000-8000-000000000029",
		"store_id":  "00000000-0000-4000-8000-000000000039",
		"outlet_id": "00000000-0000-4000-8000-000000000049",
		"sha256":    "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		"ready_at":  "2026-07-12T12:00:00Z",
	}
	if kind == KindProductImageRoute {
		base["variants"] = []any{
			map[string]any{"name": "thumbnail", "width_pixels": 160, "height_pixels": 120, "safe_public_ref": "/variants/thumbnail"},
			map[string]any{"name": "listing", "width_pixels": 800, "height_pixels": 600, "safe_public_ref": "/variants/listing"},
			map[string]any{"name": "detail", "width_pixels": 1600, "height_pixels": 1200, "safe_public_ref": "/variants/detail"},
		}
		return base
	}
	base["kind"] = KindStockSheetRoute
	base["detected_content_type"] = "text/csv"
	base["final_size_bytes"] = 128
	base["state"] = "ready"
	return base
}

func uploadMutationProblemCodes() []string {
	return []string{
		"idempotency.key_missing", "idempotency.key_invalid", "idempotency.in_progress", "idempotency.key_reuse",
		"request.validation_failed", "auth.capability_denied", "tenant.required", "tenant.context_ambiguous",
		"rate.limit_exceeded", "audit.write_unavailable", "upload.kind_not_allowed", "upload.content_type_not_allowed",
		"upload.size_limit_exceeded", "upload.checksum_mismatch", "upload.not_finalized", "upload.scan_pending",
		"upload.quarantined", "upload.deleted", "upload.wrong_store_or_outlet", "upload.feature_disabled",
		"system.dependency_unready", "system.internal",
	}
}

func uploadReadProblemCodes() []string {
	return []string{
		"request.validation_failed", "auth.capability_denied", "tenant.required", "tenant.context_ambiguous",
		"object.not_found", "rate.limit_exceeded", "audit.write_unavailable", "upload.not_finalized",
		"upload.scan_pending", "upload.quarantined", "upload.deleted", "upload.wrong_store_or_outlet",
		"system.dependency_unready", "system.internal",
	}
}

func safeUploadMetadataExample(state string) map[string]any {
	return map[string]any{
		"upload_id":             "018f0f52-8c17-7a2e-8c2f-67a18d63d001",
		"kind":                  "stock_sheet",
		"state":                 state,
		"original_filename":     "stock.csv",
		"declared_content_type": "text/csv",
		"detected_content_type": "text/csv",
		"final_size_bytes":      128,
		"sha256":                "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		"scan_state":            "queued",
		"processing_state":      "not_started",
	}
}

func catalogCategoriesRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodGet, "/v1/catalog/categories", "listCatalogCategories", "catalog.read", AuthClassBearer, "customer_or_staff_or_service", false)
	record.RequestSchema = "CatalogCategoryListRequest"
	record.ResponseSchema = "CatalogCategoryListEnvelope"
	record.Example = map[string]any{"categories": []any{map[string]any{"category_id": "11111111-aaaa-4aaa-8aaa-111111111111", "display_name": "Staples", "sort_order": 10}}}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "none"
	record.RateLimitPolicyKey = "catalog.read.default.v1"
	record.AuditEvent = "catalog.categories.read"
	record.CatalogGuard = "catalog.published_reads.enabled"
	record.ErrorCodes = []string{
		"request.validation_failed",
		"auth.capability_denied",
		"tenant.required",
		"tenant.context_ambiguous",
		"rate.limit_exceeded",
		"catalog.feature_disabled",
		"system.dependency_unready",
		"system.internal",
	}
	record.Pagination = &PaginationMetadata{
		CursorFields:   []string{"sort_order", "display_name", "category_id"},
		DefaultSort:    "sort_order ASC, display_name ASC, category_id ASC",
		DefaultLimit:   100,
		MaxLimit:       200,
		AllowedFilters: []string{},
	}
	record.GeneratedClientTag = "catalog"
	record.PackageExportName = "listCatalogCategories"
	return normalizeRouteRecord(record)
}

func catalogListingsRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodGet, "/v1/catalog/listings", "listCatalogListings", "catalog.read", AuthClassBearer, "customer_or_staff_or_service", false)
	record.RequestSchema = "CatalogListingListRequest"
	record.ResponseSchema = "CatalogListingListEnvelope"
	record.Example = map[string]any{"listings": []any{map[string]any{"listing_id": "11111111-bbbb-4bbb-8bbb-111111111111", "selling_price_paise": 9900, "quantity_available": "4.000"}}}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "none"
	record.RateLimitPolicyKey = "catalog.read.default.v1"
	record.AuditEvent = "catalog.listings.read"
	record.CatalogGuard = "catalog.published_reads.enabled"
	record.ErrorCodes = []string{
		"request.validation_failed",
		"auth.capability_denied",
		"tenant.required",
		"tenant.context_ambiguous",
		"rate.limit_exceeded",
		"catalog.feature_disabled",
		"system.dependency_unready",
		"system.internal",
	}
	record.Pagination = &PaginationMetadata{
		CursorFields:   []string{"category_sort_order", "product_display_name", "listing_id"},
		DefaultSort:    "category_sort_order ASC, product_display_name ASC, listing_id ASC",
		DefaultLimit:   25,
		MaxLimit:       100,
		AllowedFilters: []string{"category_id", "search"},
	}
	record.GeneratedClientTag = "catalog"
	record.PackageExportName = "listCatalogListings"
	return normalizeRouteRecord(record)
}

func catalogListingDetailRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodGet, "/v1/catalog/listings/{listing_id}", "getCatalogListing", "catalog.read", AuthClassBearer, "customer_or_staff_or_service", false)
	record.RequestSchema = "CatalogListingDetailRequest"
	record.ResponseSchema = "CatalogListingDetailEnvelope"
	record.Example = map[string]any{"listing_id": "11111111-bbbb-4bbb-8bbb-111111111111", "source_refs": []any{map[string]any{"kind": "listing_import_run", "id": "77777777-7777-4777-8777-777777777777"}}}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "none"
	record.RateLimitPolicyKey = "catalog.read.default.v1"
	record.AuditEvent = "catalog.listing.read"
	record.CatalogGuard = "catalog.published_reads.enabled"
	record.ErrorCodes = []string{
		"request.validation_failed",
		"auth.capability_denied",
		"tenant.required",
		"tenant.context_ambiguous",
		"rate.limit_exceeded",
		"catalog.feature_disabled",
		"catalog.listing_not_found",
		"catalog.listing_not_published",
		"catalog.wrong_store_or_outlet",
		"system.dependency_unready",
		"system.internal",
	}
	record.GeneratedClientTag = "catalog"
	record.PackageExportName = "getCatalogListing"
	return normalizeRouteRecord(record)
}

func orderAdmissionRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/customer/orders", "admitCustomerOrder", "customer.order.admit", AuthClassBearer, "customer", false)
	record.RequestSchema = "CustomerOrderAdmissionRequest"
	record.ResponseSchema = "CustomerOrderAdmissionEnvelope"
	record.Example = map[string]any{
		"order_id":           "44444444-4444-4444-8444-444444444444",
		"order_number":       "ZP-444444444444",
		"status":             "confirmed",
		"subtotal_paise":     15000,
		"delivery_fee_paise": 500,
		"total_paise":        15500,
		"cod_due_paise":      15500,
	}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "none"
	record.IdempotencyScope = "customer.order.admit.v1"
	record.IdempotencyStrategy = IdempotencyStrategyStoredResponse
	record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	record.AuditEvent = "customer.order.admitted"
	record.ErrorCodes = []string{
		"idempotency.key_missing", "idempotency.key_invalid", "idempotency.in_progress", "idempotency.key_reuse",
		"request.invalid_json", "request.body_too_large", "request.validation_failed",
		"auth.capability_denied", "tenant.required", "tenant.context_ambiguous",
		"rate.limit_exceeded", "audit.write_unavailable",
		"order.quote_stale", "order.insufficient_stock", "order.window_unavailable",
		"order.cart_changed", "order.catalog_changed",
		"system.dependency_unready", "system.internal",
	}
	record.GeneratedClientTag = "customer-orders"
	record.PackageExportName = "admitCustomerOrder"
	return normalizeRouteRecord(record)
}

func customerCheckoutPreviewRouteRecord() RouteRecord {
	record := baseRouteRecord(
		http.MethodPost,
		"/v1/customer/checkout/preview",
		"previewCustomerCheckout",
		"customer.checkout.preview",
		AuthClassBearer,
		"customer",
		false,
	)
	record.RequestSchema = "CustomerCheckoutPreviewRequest"
	record.ResponseSchema = "CustomerCheckoutPreviewEnvelope"
	record.Example = map[string]any{
		"quote_id":               "33333333-3333-4333-8333-333333333333",
		"cart_id":                "55555555-5555-4555-8555-555555555555",
		"cart_version":           4,
		"address_id":             "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		"address_version":        3,
		"serviceability_version": 5,
		"window": map[string]any{
			"slot_id":            "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
			"version":            2,
			"local_service_date": "2026-08-14",
			"starts_at":          "2026-08-14T10:00:00+05:30",
			"ends_at":            "2026-08-14T12:00:00+05:30",
			"cutoff_at":          "2026-08-14T09:00:00+05:30",
		},
		"commercial_configuration_version": 6,
		"subtotal_paise":                   15000,
		"delivery_fee_paise":               500,
		"total_paise":                      15500,
		"payment_method":                   "cod",
		"expires_at":                       "2026-08-14T09:10:00Z",
	}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "none"
	record.IdempotencyScope = "customer.checkout.preview.v1"
	record.IdempotencyStrategy = IdempotencyStrategyStoredResponse
	record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	record.AuditEvent = "customer.checkout.previewed"
	record.ErrorCodes = []string{
		"idempotency.key_missing", "idempotency.key_invalid", "idempotency.in_progress", "idempotency.key_reuse",
		"request.invalid_json", "request.body_too_large", "request.validation_failed",
		"auth.capability_denied", "tenant.required", "tenant.context_ambiguous",
		"rate.limit_exceeded", "audit.write_unavailable",
		"cart.version_conflict", "cart.catalog_changed", "cart.stock_changed",
		"order.window_unavailable", "system.dependency_unready", "system.internal",
	}
	record.GeneratedClientTag = "customer-checkout"
	record.PackageExportName = "previewCustomerCheckout"
	return normalizeRouteRecord(record)
}

func orderListRouteRecord(surface string) RouteRecord {
	var path string
	var operationID string
	var capability string
	var actorRole string
	switch surface {
	case "customer":
		path, operationID, capability, actorRole =
			"/v1/customer/orders", "listCustomerOrders", "customer.order.read", "customer"
	case "operator":
		path, operationID, capability, actorRole =
			"/v1/operator/orders", "listOperatorOrders", "operator.order.read", "tenant_member"
	case "picker":
		path, operationID, capability, actorRole =
			"/v1/picker/tasks", "listPickerTasks", "picker.task.read", "tenant_member"
	case "rider":
		path, operationID, capability, actorRole =
			"/v1/rider/delivery-tasks", "listRiderDeliveryTasks", "rider.delivery.read", "tenant_member"
	default:
		panic("unsupported order projection surface")
	}
	record := baseRouteRecord(
		http.MethodGet, path, operationID, capability,
		AuthClassBearer, actorRole, false,
	)
	record.RequestSchema = "OrderListRequest"
	record.ResponseSchema = "OrderListEnvelope"
	record.Example = orderProjectionRouteExample()
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "none"
	record.RateLimitPolicyKey = "catalog.read.default.v1"
	record.AuditEvent = surface + ".orders.read"
	record.ErrorCodes = []string{
		"request.validation_failed", "auth.capability_denied",
		"tenant.required", "tenant.context_ambiguous",
		"rate.limit_exceeded", "system.dependency_unready", "system.internal",
	}
	record.GeneratedClientTag = surface + "-orders"
	record.PackageExportName = operationID
	record.Pagination = &PaginationMetadata{
		CursorFields:   []string{"updated_at", "order_id"},
		DefaultSort:    "updated_at DESC, order_id DESC",
		DefaultLimit:   25,
		MaxLimit:       100,
		AllowedFilters: []string{"status"},
	}
	return normalizeRouteRecord(record)
}

func fulfilmentActionRouteRecord(surface string) RouteRecord {
	var path string
	var operationID string
	var capability string
	switch surface {
	case "picker":
		path, operationID, capability =
			"/v1/picker/orders/{order_id}/actions",
			"applyPickerOrderAction",
			"picker.task.update"
	case "rider":
		path, operationID, capability =
			"/v1/rider/orders/{order_id}/actions",
			"applyRiderOrderAction",
			"rider.delivery.update"
	default:
		panic("unsupported fulfilment action surface")
	}
	record := baseRouteRecord(
		http.MethodPost, path, operationID, capability,
		AuthClassBearer, "tenant_member", false,
	)
	record.RequestSchema = "FulfilmentActionRequest"
	record.ResponseSchema = "FulfilmentActionEnvelope"
	record.Example = orderProjectionRouteExample()
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "none"
	record.IdempotencyScope = "order.fulfilment.action.v1"
	record.IdempotencyStrategy = IdempotencyStrategyStoredResponse
	record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	record.AuditEvent = surface + ".order.action"
	record.ErrorCodes = []string{
		"idempotency.key_missing", "idempotency.key_invalid",
		"idempotency.in_progress", "idempotency.key_reuse",
		"request.invalid_json", "request.body_too_large",
		"request.validation_failed", "auth.capability_denied",
		"tenant.required", "tenant.context_ambiguous",
		"rate.limit_exceeded", "audit.write_unavailable",
		"object.not_found", "order.lifecycle_invalid_transition",
		"order.cod_mismatch", "order.cod_required",
		"system.dependency_unready", "system.internal",
	}
	record.GeneratedClientTag = surface + "-orders"
	record.PackageExportName = operationID
	return normalizeRouteRecord(record)
}

func orderProjectionRouteExample() map[string]any {
	return map[string]any{
		"order_id":          "44444444-4444-4444-8444-444444444444",
		"order_number":      "ZP-444444444444",
		"status":            "picking",
		"payment_method":    "cod",
		"total_paise":       15500,
		"cod_due_paise":     15500,
		"picker_task_id":    "55555555-5555-4555-8555-555555555555",
		"picker_task_state": "claimed",
	}
}

func customerCartReadRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodGet, "/v1/customer/cart", "getCustomerCart", "customer.cart.read", AuthClassBearer, "customer", false)
	record.RequestSchema = "CustomerCartReadRequest"
	record.ResponseSchema = "CustomerCartEnvelope"
	record.Example = customerCartRouteExample()
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "none"
	record.RateLimitPolicyKey = "catalog.read.default.v1"
	record.AuditEvent = "customer.cart.read"
	record.ErrorCodes = []string{
		"request.validation_failed", "auth.capability_denied", "tenant.required", "tenant.context_ambiguous",
		"rate.limit_exceeded", "system.dependency_unready", "system.internal",
	}
	record.GeneratedClientTag = "customer-cart"
	record.PackageExportName = "getCustomerCart"
	return normalizeRouteRecord(record)
}

func customerCartReplaceRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPut, "/v1/customer/cart", "replaceCustomerCart", "customer.cart.replace", AuthClassBearer, "customer", false)
	record.RequestSchema = "CustomerCartReplaceRequest"
	record.ResponseSchema = "CustomerCartEnvelope"
	record.Example = customerCartRouteExample()
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "none"
	record.IdempotencyScope = "customer.cart.replace.v1"
	record.IdempotencyStrategy = IdempotencyStrategyStoredResponse
	record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	record.AuditEvent = "customer.cart.replaced"
	record.ErrorCodes = []string{
		"idempotency.key_missing", "idempotency.key_invalid", "idempotency.in_progress", "idempotency.key_reuse",
		"request.invalid_json", "request.body_too_large", "request.validation_failed",
		"auth.capability_denied", "tenant.required", "tenant.context_ambiguous",
		"rate.limit_exceeded", "audit.write_unavailable",
		"cart.version_conflict", "cart.catalog_changed", "cart.stock_changed",
		"system.dependency_unready", "system.internal",
	}
	record.GeneratedClientTag = "customer-cart"
	record.PackageExportName = "replaceCustomerCart"
	return normalizeRouteRecord(record)
}

func customerCartRouteExample() map[string]any {
	return map[string]any{
		"cart_id":        "55555555-5555-4555-8555-555555555555",
		"version":        2,
		"state":          "active",
		"subtotal_paise": 19800,
		"lines": []any{map[string]any{
			"listing_id": "88888888-8888-4888-8888-888888888888",
			"quantity":   2,
		}},
	}
}

func customerFulfilmentWindowsRouteRecord() RouteRecord {
	record := baseRouteRecord(
		http.MethodGet,
		"/v1/customer/fulfilment-windows",
		"listCustomerFulfilmentWindows",
		"customer.checkout.preview",
		AuthClassBearer,
		"customer",
		false,
	)
	record.RequestSchema = "CustomerFulfilmentWindowsRequest"
	record.ResponseSchema = "CustomerFulfilmentWindowsEnvelope"
	record.Example = map[string]any{
		"address_id":      "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		"address_version": 1,
		"windows": []any{map[string]any{
			"slot_id":            "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
			"version":            1,
			"local_service_date": "2026-08-14",
		}},
	}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "none"
	record.RateLimitPolicyKey = "catalog.read.default.v1"
	record.AuditEvent = "customer.fulfilment_windows.read"
	record.ErrorCodes = []string{
		"request.validation_failed", "auth.capability_denied", "tenant.required", "tenant.context_ambiguous",
		"rate.limit_exceeded", "order.window_unavailable",
		"system.dependency_unready", "system.internal",
	}
	record.GeneratedClientTag = "customer-checkout"
	record.PackageExportName = "listCustomerFulfilmentWindows"
	return normalizeRouteRecord(record)
}

func operatorFulfilmentWindowTemplatesReadRouteRecord() RouteRecord {
	record := baseRouteRecord(
		http.MethodGet,
		"/v1/operator/fulfilment-window-templates",
		"listOperatorFulfilmentWindowTemplates",
		"fulfilment_windows.operator.read",
		AuthClassBearer,
		"operator",
		false,
	)
	record.RequestSchema = "OperatorFulfilmentWindowTemplateListRequest"
	record.ResponseSchema = "OperatorFulfilmentWindowTemplatePage"
	record.Example = map[string]any{"templates": []any{}}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = PredicateOperatorTenantMembershipRoute
	record.RateLimitPolicyKey = "catalog.read.default.v1"
	record.AuditEvent = "operator.fulfilment_window_templates.read"
	record.ErrorCodes = []string{
		"request.validation_failed", "auth.capability_denied", "tenant.required", "tenant.context_ambiguous",
		"rate.limit_exceeded", "system.dependency_unready", "system.internal",
	}
	record.GeneratedClientTag = "operator-fulfilment-windows"
	record.PackageExportName = "listOperatorFulfilmentWindowTemplates"
	return normalizeRouteRecord(record)
}

func operatorFulfilmentWindowTemplateCreateRouteRecord() RouteRecord {
	record := baseRouteRecord(
		http.MethodPost,
		"/v1/operator/fulfilment-window-templates",
		"createOperatorFulfilmentWindowTemplate",
		"fulfilment_windows.owner.configure",
		AuthClassBearer,
		"operator",
		false,
	)
	record.RequestSchema = "OperatorFulfilmentWindowTemplateCreateRequest"
	record.ResponseSchema = "OperatorFulfilmentWindowTemplateEnvelope"
	record.Example = map[string]any{
		"mode":                     "delivery",
		"local_start_minute":       600,
		"capacity":                 10,
		"preparation_lead_minutes": 60,
		"effective_from":           "2026-08-14",
		"state":                    "enabled",
		"expected_version":         0,
	}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = PredicateOperatorTenantMembershipRoute
	record.IdempotencyScope = "operator.fulfilment_window_templates.create"
	record.IdempotencyStrategy = IdempotencyStrategyStoredResponse
	record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	record.AuditEvent = "operator.fulfilment_window_template.created"
	record.ErrorCodes = []string{
		"idempotency.key_missing", "idempotency.key_invalid", "idempotency.in_progress", "idempotency.key_reuse",
		"request.invalid_json", "request.body_too_large", "request.validation_failed",
		"auth.capability_denied", "tenant.required", "tenant.context_ambiguous",
		"rate.limit_exceeded", "audit.write_unavailable",
		"system.dependency_unready", "system.internal",
	}
	record.GeneratedClientTag = "operator-fulfilment-windows"
	record.PackageExportName = "createOperatorFulfilmentWindowTemplate"
	return normalizeRouteRecord(record)
}

func customerSelectedAddressReadRouteRecord() RouteRecord {
	record := baseRouteRecord(
		http.MethodGet,
		"/v1/customer/addresses/selected",
		"readSelectedCustomerAddress",
		"customer.address.write",
		AuthClassBearer,
		"customer",
		false,
	)
	record.ResponseSchema = "CustomerSelectedAddressEnvelope"
	record.Example = map[string]any{
		"address_id":             "20000000-0000-4000-8000-000000000001",
		"address_version":        1,
		"label":                  "Home",
		"city":                   "Kottayam",
		"state":                  "Kerala",
		"postal_code":            "686001",
		"decision_id":            "20000000-0000-4000-8000-000000000002",
		"serviceability_version": 1,
		"store_id":               "20000000-0000-4000-8000-000000000003",
		"outlet_id":              "20000000-0000-4000-8000-000000000004",
		"serviceable":            true,
		"reason":                 "within_radius",
	}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "none"
	record.RateLimitPolicyKey = "catalog.read.default.v1"
	record.AuditEvent = "customer.address.selected.read"
	record.ErrorCodes = []string{
		"auth.capability_denied", "tenant.required", "tenant.context_ambiguous",
		"rate.limit_exceeded", "audit.write_unavailable",
		"system.dependency_unready", "system.internal",
	}
	record.GeneratedClientTag = "customer-addresses"
	record.PackageExportName = "readSelectedCustomerAddress"
	return normalizeRouteRecord(record)
}

func customerAddressConfirmRouteRecord() RouteRecord {
	record := baseRouteRecord(
		http.MethodPost,
		"/v1/customer/addresses/confirm",
		"confirmCustomerAddress",
		"customer.address.write",
		AuthClassBearer,
		"customer",
		false,
	)
	record.RequestSchema = "CustomerAddressConfirmRequest"
	record.ResponseSchema = "CustomerAddressConfirmEnvelope"
	record.Example = map[string]any{
		"address_id":             "20000000-0000-4000-8000-000000000001",
		"address_version":        1,
		"decision_id":            "20000000-0000-4000-8000-000000000002",
		"serviceability_version": 1,
		"store_id":               "20000000-0000-4000-8000-000000000003",
		"outlet_id":              "20000000-0000-4000-8000-000000000004",
		"serviceable":            true,
		"reason":                 "within_radius",
	}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "none"
	record.IdempotencyScope = "customer.address.confirm.v1"
	record.IdempotencyStrategy = IdempotencyStrategyStoredResponse
	record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	record.AuditEvent = "customer.address.confirmed"
	record.ErrorCodes = []string{
		"idempotency.key_missing", "idempotency.key_invalid",
		"idempotency.in_progress", "idempotency.key_reuse",
		"request.invalid_json", "request.body_too_large",
		"request.validation_failed", "auth.capability_denied",
		"tenant.required", "tenant.context_ambiguous",
		"rate.limit_exceeded", "audit.write_unavailable",
		"serviceability.policy_unready",
		"system.dependency_unready", "system.internal",
	}
	record.GeneratedClientTag = "customer-addresses"
	record.PackageExportName = "confirmCustomerAddress"
	return normalizeRouteRecord(record)
}

func customerLocationAutocompleteRouteRecord() RouteRecord {
	record := baseRouteRecord(
		http.MethodPost,
		"/v1/customer/locations/autocomplete",
		"autocompleteCustomerLocation",
		"customer.address.write",
		AuthClassBearer,
		"customer",
		false,
	)
	record.RequestSchema = "CustomerLocationAutocompleteRequest"
	record.ResponseSchema = "CustomerLocationAutocompleteEnvelope"
	record.Example = map[string]any{
		"suggestions": []any{map[string]any{
			"place_id":       "ChIJKanjikuzhyPilot",
			"primary_text":   "Kanjikuzhy",
			"secondary_text": "Kottayam, Kerala, India",
			"full_text":      "Kanjikuzhy, Kottayam, Kerala, India",
		}},
	}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "none"
	record.IdempotencyScope = "customer.location.autocomplete.v1"
	record.IdempotencyStrategy = IdempotencyStrategyResourceRefresh
	record.RateLimitPolicyKey = "catalog.read.default.v1"
	record.AuditEvent = "customer.location.autocomplete.read"
	record.ErrorCodes = customerLocationProviderErrorCodes()
	record.GeneratedClientTag = "customer-locations"
	record.PackageExportName = "autocompleteCustomerLocation"
	return normalizeRouteRecord(record)
}

func customerLocationPlaceDetailsRouteRecord() RouteRecord {
	record := baseRouteRecord(
		http.MethodPost,
		"/v1/customer/locations/place-details",
		"getCustomerLocationPlaceDetails",
		"customer.address.write",
		AuthClassBearer,
		"customer",
		false,
	)
	record.RequestSchema = "CustomerLocationPlaceDetailsRequest"
	record.ResponseSchema = "CustomerLocationResolvedPlaceEnvelope"
	record.Example = customerLocationResolvedPlaceExample()
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "none"
	record.IdempotencyScope = "customer.location.place_details.v1"
	record.IdempotencyStrategy = IdempotencyStrategyResourceRefresh
	record.RateLimitPolicyKey = "catalog.read.default.v1"
	record.AuditEvent = "customer.location.place_details.read"
	record.ErrorCodes = customerLocationProviderErrorCodes()
	record.GeneratedClientTag = "customer-locations"
	record.PackageExportName = "getCustomerLocationPlaceDetails"
	return normalizeRouteRecord(record)
}

func customerLocationReverseGeocodeRouteRecord() RouteRecord {
	record := baseRouteRecord(
		http.MethodPost,
		"/v1/customer/locations/reverse-geocode",
		"reverseGeocodeCustomerLocation",
		"customer.address.write",
		AuthClassBearer,
		"customer",
		false,
	)
	record.RequestSchema = "CustomerLocationReverseGeocodeRequest"
	record.ResponseSchema = "CustomerLocationResolvedPlaceEnvelope"
	record.Example = customerLocationResolvedPlaceExample()
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "none"
	record.IdempotencyScope = "customer.location.reverse_geocode.v1"
	record.IdempotencyStrategy = IdempotencyStrategyResourceRefresh
	record.RateLimitPolicyKey = "catalog.read.default.v1"
	record.AuditEvent = "customer.location.reverse_geocode.read"
	record.ErrorCodes = customerLocationProviderErrorCodes()
	record.GeneratedClientTag = "customer-locations"
	record.PackageExportName = "reverseGeocodeCustomerLocation"
	return normalizeRouteRecord(record)
}

func customerLocationProviderErrorCodes() []string {
	return []string{
		"idempotency.key_missing", "idempotency.key_invalid",
		"request.invalid_json", "request.body_too_large",
		"request.validation_failed", "auth.capability_denied",
		"tenant.required", "tenant.context_ambiguous",
		"rate.limit_exceeded",
		"serviceability.location_provider_unavailable",
		"system.dependency_unready", "system.internal",
	}
}

func customerLocationResolvedPlaceExample() map[string]any {
	return map[string]any{
		"provider_place_id": "ChIJKanjikuzhyPilot",
		"formatted_address": "Kanjikuzhy, Kottayam, Kerala 686004, India",
		"address_line_1":    "Kanjikuzhy",
		"address_line_2":    "",
		"city":              "Kottayam",
		"state":             "Kerala",
		"postal_code":       "686004",
		"latitude_e7":       95916000,
		"longitude_e7":      765222000,
	}
}

func operatorServiceabilityPolicyReadRouteRecord() RouteRecord {
	record := baseRouteRecord(
		http.MethodGet,
		"/v1/operator/serviceability/policy",
		"readOutletServiceability",
		"commercial.configuration.read",
		AuthClassBearer,
		"tenant_member",
		false,
	)
	record.ResponseSchema = "OperatorServiceabilityPolicyEnvelope"
	record.Example = map[string]any{
		"store_id":               "20000000-0000-4000-8000-000000000003",
		"outlet_id":              "20000000-0000-4000-8000-000000000004",
		"version":                1,
		"center_latitude_e7":     95940000,
		"center_longitude_e7":    765238000,
		"delivery_radius_meters": 5000,
	}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = PredicateOperatorTenantMembershipRoute
	record.RateLimitPolicyKey = authRouteMetadata(".identity_adapter_context.session.60s.v1")
	record.AuditEvent = "operator.serviceability.policy.read"
	record.ErrorCodes = []string{
		"auth.identity_session_invalid", "auth.identity_reauthentication_required",
		"auth.identity_adapter_unavailable", "auth.device_binding_failed",
		"auth.capability_denied", "serviceability.policy_unready",
		"rate.limit_exceeded", "audit.write_unavailable",
		"system.dependency_unready", "system.internal",
	}
	record.GeneratedClientTag = "operator-serviceability"
	record.PackageExportName = "readOutletServiceability"
	return normalizeRouteRecord(record)
}

func operatorServiceabilityPolicyConfigureRouteRecord() RouteRecord {
	record := baseRouteRecord(
		http.MethodPut,
		"/v1/operator/serviceability/policy",
		"configureOutletServiceability",
		"operator.owner",
		AuthClassBearer,
		"operator",
		false,
	)
	record.RequestSchema = "OperatorServiceabilityPolicyConfigureRequest"
	record.ResponseSchema = "OperatorServiceabilityPolicyEnvelope"
	record.Example = map[string]any{
		"store_id":               "20000000-0000-4000-8000-000000000003",
		"outlet_id":              "20000000-0000-4000-8000-000000000004",
		"version":                1,
		"center_latitude_e7":     95940000,
		"center_longitude_e7":    765238000,
		"delivery_radius_meters": 5000,
	}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "none"
	record.IdempotencyScope = "operator.serviceability.policy.configure.v1"
	record.IdempotencyStrategy = IdempotencyStrategyStoredResponse
	record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	record.AuditEvent = "operator.serviceability.policy.configured"
	record.ErrorCodes = []string{
		"idempotency.key_missing", "idempotency.key_invalid",
		"idempotency.in_progress", "idempotency.key_reuse",
		"request.invalid_json", "request.body_too_large",
		"request.validation_failed", "auth.capability_denied",
		"tenant.required", "tenant.context_ambiguous",
		"rate.limit_exceeded", "audit.write_unavailable",
		"object.version_conflict", "serviceability.policy_unready",
		"system.dependency_unready", "system.internal",
	}
	record.GeneratedClientTag = "operator-serviceability"
	record.PackageExportName = "configureOutletServiceability"
	return normalizeRouteRecord(record)
}

func operatorStoreSettingsReadRouteRecord() RouteRecord {
	record := baseRouteRecord(
		http.MethodGet,
		"/v1/operator/store-settings",
		"readOperatorStoreSettings",
		"commercial.configuration.read",
		AuthClassBearer,
		"tenant_member",
		false,
	)
	record.ResponseSchema = "OperatorStoreSettingsEnvelope"
	record.Example = phase1StoreSettingsExample()
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = PredicateOperatorTenantMembershipRoute
	record.RateLimitPolicyKey = authRouteMetadata(".identity_adapter_context.session.60s.v1")
	record.AuditEvent = "operator.store_settings.read"
	record.ErrorCodes = []string{
		"auth.identity_session_invalid", "auth.identity_reauthentication_required",
		"auth.identity_adapter_unavailable", "auth.device_binding_failed",
		"auth.capability_denied", "store_settings.scope_unready",
		"rate.limit_exceeded", "audit.write_unavailable",
		"system.dependency_unready", "system.internal",
	}
	record.GeneratedClientTag = "operator-settings"
	record.PackageExportName = "readOperatorStoreSettings"
	return normalizeRouteRecord(record)
}

func operatorStoreSettingsUpdateRouteRecord() RouteRecord {
	record := baseRouteRecord(
		http.MethodPut,
		"/v1/operator/store-settings",
		"updateOperatorStoreSettings",
		"operator.owner",
		AuthClassBearer,
		"tenant_member",
		false,
	)
	record.RequestSchema = "OperatorStoreSettingsUpdateRequest"
	record.ResponseSchema = "OperatorStoreSettingsEnvelope"
	record.Example = phase1StoreSettingsExample()
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = PredicateOperatorTenantMembershipRoute
	record.ExpectedVersionFields = []string{"expected_version"}
	record.IdempotencyScope = "operator.store_settings.update.v1"
	record.IdempotencyStrategy = IdempotencyStrategyStoredResponse
	record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	record.AuditEvent = "operator.store_settings.updated"
	record.ErrorCodes = []string{
		"idempotency.key_missing", "idempotency.key_invalid",
		"idempotency.in_progress", "idempotency.key_reuse",
		"request.invalid_json", "request.body_too_large",
		"request.validation_failed", "auth.capability_denied",
		"tenant.required", "tenant.context_ambiguous",
		"rate.limit_exceeded", "audit.write_unavailable",
		"object.version_conflict", "store_settings.scope_unready",
		"system.dependency_unready", "system.internal",
	}
	record.GeneratedClientTag = "operator-settings"
	record.PackageExportName = "updateOperatorStoreSettings"
	return normalizeRouteRecord(record)
}

func phase1StoreSettingsExample() map[string]any {
	return map[string]any{
		"store_id":           "20000000-0000-4000-8000-000000000003",
		"outlet_id":          "20000000-0000-4000-8000-000000000004",
		"configured":         true,
		"version":            1,
		"legal_name":         "Pilot Supermarket Private Limited",
		"support_phone_e164": "+919876543210",
		"address_line_1":     "12 Market Road",
		"city":               "Kottayam",
		"state":              "Kerala",
		"postal_code":        "686001",
		"time_zone":          "Asia/Kolkata",
		"opens_at_local":     "08:00",
		"closes_at_local":    "22:00",
	}
}

func catalogPublishRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/internal/catalog/publish", "publishCatalog", "catalog.publish.apply", AuthClassServiceToken, "internal", true)
	record.RequestSchema = "CatalogPublishApplyRequest"
	record.ResponseSchema = "CatalogPublishApplyEnvelope"
	record.Example = map[string]any{
		"store_id":               "11111111-1111-4111-8111-111111111111",
		"outlet_id":              "22222222-2222-4222-8222-222222222222",
		"source_import_run_id":   "33333333-3333-4333-8333-333333333333",
		"approved":               true,
		"approved_evidence_ref":  "approval:publish-approval-001",
		"approved_evidence_hash": "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
	}
	record.AuthAdapter = "ZapnaServiceTokenAdapter"
	record.TenantSource = TenantSourceWorkerSource
	record.ObjectPredicate = "none"
	record.IdempotencyScope = "catalog.publish.apply.v1"
	record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	record.AuditEvent = "catalog.publish.accepted"
	record.CatalogGuard = "catalog.publish_apply.enabled"
	record.ErrorCodes = []string{
		"idempotency.key_missing",
		"idempotency.key_invalid",
		"idempotency.in_progress",
		"idempotency.key_reuse",
		"request.invalid_json",
		"request.body_too_large",
		"request.validation_failed",
		"auth.capability_denied",
		"tenant.required",
		"tenant.context_ambiguous",
		"rate.limit_exceeded",
		"audit.write_unavailable",
		"catalog.feature_disabled",
		"catalog.wrong_store_or_outlet",
		"catalog.publish_not_approved",
		"catalog.price_above_mrp",
		"catalog.stock_unavailable",
		"catalog.stock_unknown",
		"catalog.stale_version",
		"system.dependency_unready",
		"system.internal",
	}
	record.GeneratedClientTag = "internal-catalog"
	record.PackageExportName = "publishCatalog"
	record.Hidden = true
	return normalizeRouteRecord(record)
}

func catalogSnapshotRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/internal/catalog/listings/{listing_id}/snapshot", "createCatalogListingSnapshot", "catalog.checkout.snapshot", AuthClassServiceToken, "internal", true)
	record.RequestSchema = "CatalogSnapshotRequest"
	record.ResponseSchema = "CatalogSnapshotEnvelope"
	record.Example = map[string]any{
		"store_id":                 "11111111-1111-4111-8111-111111111111",
		"outlet_id":                "22222222-2222-4222-8222-222222222222",
		"listing_id":               "33333333-3333-4333-8333-333333333333",
		"expected_listing_version": 42,
		"expected_stock_version":   7,
		"requested_quantity":       "1.000",
	}
	record.AuthAdapter = "ZapnaServiceTokenAdapter"
	record.TenantSource = TenantSourceWorkerSource
	record.ObjectPredicate = "none"
	record.IdempotencyScope = "catalog.checkout.snapshot.v1"
	record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	record.AuditEvent = "catalog.checkout.snapshot.created"
	record.CatalogGuard = "catalog.ordering.enabled"
	record.CatalogEmergencyGuard = "catalog.emergency_pause_new_orders"
	record.ErrorCodes = []string{
		"idempotency.key_missing",
		"idempotency.key_invalid",
		"idempotency.in_progress",
		"idempotency.key_reuse",
		"request.invalid_json",
		"request.body_too_large",
		"request.validation_failed",
		"auth.capability_denied",
		"api.internal_version_unsupported",
		"tenant.required",
		"tenant.context_ambiguous",
		"rate.limit_exceeded",
		"audit.write_unavailable",
		"catalog.feature_disabled",
		"catalog.listing_not_found",
		"catalog.listing_not_published",
		"catalog.wrong_store_or_outlet",
		"catalog.price_above_mrp",
		"catalog.stock_unavailable",
		"catalog.stock_unknown",
		"catalog.stale_version",
		"system.dependency_unready",
		"system.internal",
	}
	record.GeneratedClientTag = "internal-catalog"
	record.PackageExportName = "createCatalogListingSnapshot"
	record.Hidden = true
	return normalizeRouteRecord(record)
}

func catalogVisibilityRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/operator/catalog/listings/{listing_id}/visibility", "updateCatalogListingVisibility", "catalog.visibility.write", AuthClassBearer, "operator", false)
	record.RequestSchema = "CatalogVisibilityRequest"
	record.ResponseSchema = "CatalogVisibilityEnvelope"
	record.Example = map[string]any{
		"store_id":                 "11111111-1111-4111-8111-111111111111",
		"outlet_id":                "22222222-2222-4222-8222-222222222222",
		"listing_id":               "33333333-3333-4333-8333-333333333333",
		"action":                   "hide",
		"reason_code":              "inventory_review",
		"expected_listing_version": 42,
	}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "operator_tenant_membership"
	record.Capabilities = []string{"catalog.visibility.hide", "catalog.visibility.unhide", "catalog.visibility.pause"}
	record.IdempotencyScope = "catalog.operator_visibility.v1"
	record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	record.AuditEvent = "catalog.visibility.updated"
	record.CatalogGuard = "catalog.operator_visibility.enabled"
	record.ErrorCodes = []string{
		"idempotency.key_missing",
		"idempotency.key_invalid",
		"idempotency.in_progress",
		"idempotency.key_reuse",
		"request.invalid_json",
		"request.body_too_large",
		"request.validation_failed",
		"auth.capability_denied",
		"tenant.required",
		"tenant.context_ambiguous",
		"rate.limit_exceeded",
		"audit.write_unavailable",
		"catalog.feature_disabled",
		"catalog.listing_not_found",
		"catalog.listing_not_published",
		"catalog.wrong_store_or_outlet",
		"catalog.price_above_mrp",
		"catalog.stale_version",
		"system.dependency_unready",
		"system.internal",
	}
	record.GeneratedClientTag = "operator-catalog"
	record.PackageExportName = "updateCatalogListingVisibility"
	return normalizeRouteRecord(record)
}

func operatorCatalogListRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodGet, "/v1/operator/catalog/listings", "listOperatorCatalogListings", "catalog.import.run.read", AuthClassBearer, "operator", false)
	record.ResponseSchema = "OperatorCatalogEnvelope"
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "operator_tenant_membership"
	record.RateLimitPolicyKey = "admin.read.default.v1"
	record.CatalogGuard = "catalog.operator_visibility.enabled"
	record.ErrorCodes = []string{
		"request.validation_failed",
		"auth.capability_denied",
		"tenant.required",
		"tenant.context_ambiguous",
		"rate.limit_exceeded",
		"catalog.feature_disabled",
		"system.dependency_unready",
		"system.internal",
	}
	record.GeneratedClientTag = "operator-catalog"
	record.PackageExportName = "listOperatorCatalogListings"
	return normalizeRouteRecord(record)
}

func catalogPrimaryImageRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/operator/catalog/listings/{listing_id}/primary-image", "attachCatalogListingPrimaryImage", "catalog.import.apply", AuthClassBearer, "operator", false)
	record.RequestSchema = "CatalogPrimaryImageRequest"
	record.ResponseSchema = "CatalogPrimaryImageEnvelope"
	record.Example = map[string]any{
		"store_id":                 "11111111-1111-4111-8111-111111111111",
		"outlet_id":                "22222222-2222-4222-8222-222222222222",
		"listing_id":               "33333333-3333-4333-8333-333333333333",
		"image_upload_id":          "44444444-4444-4444-8444-444444444444",
		"expected_listing_version": 42,
	}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "operator_tenant_membership"
	record.IdempotencyScope = "catalog.primary_image.attach.v1"
	record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	record.AuditEvent = "catalog.primary_image.attached"
	record.CatalogGuard = "catalog.operator_visibility.enabled"
	record.ErrorCodes = []string{
		"idempotency.key_missing",
		"idempotency.key_invalid",
		"idempotency.in_progress",
		"idempotency.key_reuse",
		"request.invalid_json",
		"request.body_too_large",
		"request.validation_failed",
		"auth.capability_denied",
		"tenant.required",
		"tenant.context_ambiguous",
		"rate.limit_exceeded",
		"audit.write_unavailable",
		"catalog.feature_disabled",
		"catalog.listing_not_found",
		"catalog.listing_not_published",
		"catalog.wrong_store_or_outlet",
		"catalog.stale_version",
		"system.dependency_unready",
		"system.internal",
	}
	record.GeneratedClientTag = "operator-catalog"
	record.PackageExportName = "attachCatalogListingPrimaryImage"
	return normalizeRouteRecord(record)
}

func sourceTruthGuardrailCheckRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/internal/source-truth/guardrails/check", "checkSourceTruthGuardrail", "source_truth.guardrail.check", AuthClassServiceToken, "internal", true)
	record.RequestSchema = "SourceTruthGuardrailCheckRequest"
	record.ResponseSchema = "SourceTruthGuardrailCheckEnvelope"
	record.Example = map[string]any{
		"store_id":        "11111111-1111-4111-8111-111111111111",
		"outlet_id":       "22222222-2222-4222-8222-222222222222",
		"source_spec":     "V2-024",
		"current_state":   "zapna_published_authority",
		"proposed_action": "checkout_authority",
		"safe_ref":        "listing:listing-001",
	}
	record.AuthAdapter = "ZapnaServiceTokenAdapter"
	record.TenantSource = TenantSourceWorkerSource
	record.ObjectPredicate = "none"
	record.IdempotencyScope = "source_truth.guardrail.check.v1"
	record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	record.AuditEvent = "source_truth.guardrail.checked"
	record.ErrorCodes = []string{
		"idempotency.key_missing",
		"idempotency.key_invalid",
		"idempotency.in_progress",
		"idempotency.key_reuse",
		"request.invalid_json",
		"request.validation_failed",
		"auth.capability_denied",
		"tenant.required",
		"tenant.context_ambiguous",
		"rate.limit_exceeded",
		"audit.write_unavailable",
		"system.internal",
	}
	record.GeneratedClientTag = "internal-source-truth"
	record.PackageExportName = "checkSourceTruthGuardrail"
	record.Hidden = true
	return normalizeRouteRecord(record)
}

func sourceTruthDiagnosticsRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodGet, "/v1/support/source-truth/diagnostics/{store_id}/{outlet_id}", "getSourceTruthDiagnostics", "source_truth.diagnostics.read", AuthClassBearer, "support", false)
	record.RequestSchema = "SourceTruthDiagnosticsRequest"
	record.ResponseSchema = "SourceTruthDiagnosticsEnvelope"
	record.Example = map[string]any{
		"store_id":                "11111111-1111-4111-8111-111111111111",
		"outlet_id":               "22222222-2222-4222-8222-222222222222",
		"derived_authority_state": "zapna_published_authority",
		"pause_status":            "inactive",
		"latest_safe_refs":        []any{"listing:listing-001"},
	}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TenantSource = TenantSourcePlatformCase
	record.ObjectPredicate = "support_case_access"
	record.RateLimitPolicyKey = "support.source_truth.diagnostics.read.case.60s.v1"
	record.AuditEvent = "source_truth.diagnostics.read"
	record.ErrorCodes = []string{
		"request.validation_failed",
		"auth.capability_denied",
		"auth.case_required",
		"tenant.required",
		"tenant.context_ambiguous",
		"rate.limit_exceeded",
		"source_truth.diagnostics.disabled",
		"audit.write_unavailable",
		"system.dependency_unready",
		"system.internal",
	}
	record.GeneratedClientTag = "support-source-truth"
	record.PackageExportName = "getSourceTruthDiagnostics"
	return normalizeRouteRecord(record)
}

func authStepUpJWKSRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodGet, "/v1/auth/.well-known/jwks.json", "getAuthStepUpJWKS", "public.read", AuthClassNone, "public", false)
	record.ResponseSchema = "StepUpJWKS"
	record.Example = map[string]any{"keys": []any{}}
	record.RateLimitPolicyKey = "public.meta.read.v1"
	record.AuditEvent = "api.step_up_jwks.read"
	record.ErrorCodes = []string{"rate.limit_exceeded", "auth.step_up_unavailable", "system.internal"}
	record.GeneratedClientTag = "auth"
	record.PackageExportName = "getAuthStepUpJWKS"
	return normalizeRouteRecord(record)
}

func ownerSignupStartRouteRecord() RouteRecord {
	record := baseRouteRecord(
		http.MethodPost,
		"/v1/owner/signup/start",
		"startInitialOwnerSignup",
		"public.owner.signup.start",
		AuthClassNone,
		"public",
		false,
	)
	record.RequestSchema = "InitialOwnerSignupStartRequest"
	record.ResponseSchema = "InitialOwnerSignupStartEnvelope"
	record.Example = map[string]any{
		"signup_attempt_id": "10000000-0000-4000-8000-000000000011",
		"delivery_hint":     "if_allowed",
		"state":             "otp_sent",
	}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.IdempotencyScope = "owner.signup.start.v1"
	record.RateLimitPolicyKey = authRouteMetadata(".otp_send.phone_purpose.10m.v1")
	record.AuditEvent = "owner.signup.otp_requested"
	record.ErrorCodes = []string{
		"idempotency.key_missing",
		"idempotency.key_invalid",
		"idempotency.in_progress",
		"idempotency.key_reuse",
		"onboarding.signup_request_invalid",
		"onboarding.invite_unavailable",
		"onboarding.signup_unavailable",
		"rate.limit_exceeded",
		"auth.rate_limited",
		"auth.provider_unavailable_fail_closed",
		"auth.device_risk_locked",
		"auth.audit_unavailable",
		"system.internal",
	}
	record.GeneratedClientTag = "onboarding"
	record.PackageExportName = "startInitialOwnerSignup"
	record.ForceUpgradeAllowed = true
	record.KillSwitchAllowed = true
	record.MobileImpactRequired = true
	return normalizeRouteRecord(record)
}

func ownerSignupCompleteRouteRecord() RouteRecord {
	record := baseRouteRecord(
		http.MethodPost,
		"/v1/owner/signup/complete",
		"completeInitialOwnerSignup",
		"public.owner.signup.complete",
		AuthClassNone,
		"public",
		false,
	)
	record.RequestSchema = "InitialOwnerSignupCompleteRequest"
	record.ResponseSchema = "InitialOwnerSignupCompleteEnvelope"
	record.Example = map[string]any{
		"owner_actor_id": "10000000-0000-4000-8000-000000000011",
		"tenant_id":      "10000000-0000-4000-8000-000000000012",
		"store_id":       "10000000-0000-4000-8000-000000000013",
		"state":          "bootstrapped",
	}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.IdempotencyScope = "owner.signup.complete.v1"
	record.RateLimitPolicyKey = authRouteMetadata(".proof_verify_handoff.flow_ttl.v1")
	record.AuditEvent = "owner.signup.bootstrapped"
	record.ErrorCodes = []string{
		"idempotency.key_missing",
		"idempotency.key_invalid",
		"idempotency.in_progress",
		"idempotency.key_reuse",
		"onboarding.signup_request_invalid",
		"onboarding.invite_unavailable",
		"onboarding.signup_unavailable",
		"auth.otp_invalid",
		"auth.otp_expired",
		"auth.otp_max_attempts",
		"rate.limit_exceeded",
		"system.internal",
	}
	record.GeneratedClientTag = "onboarding"
	record.PackageExportName = "completeInitialOwnerSignup"
	record.ForceUpgradeAllowed = true
	record.KillSwitchAllowed = true
	record.MobileImpactRequired = true
	return normalizeRouteRecord(record)
}

func ownerStoreShellReadRouteRecord() RouteRecord {
	record := baseRouteRecord(
		http.MethodGet,
		"/v1/owner/store-shell",
		"getInitialOwnerStoreShell",
		"operator.owner",
		AuthClassBearer,
		"tenant_member",
		false,
	)
	record.ResponseSchema = "InitialOwnerStoreShellEnvelope"
	record.Example = map[string]any{
		"owner_actor_id": "10000000-0000-4000-8000-000000000011",
		"tenant_id":      "10000000-0000-4000-8000-000000000012",
		"store_id":       "10000000-0000-4000-8000-000000000013",
		"outlet_id":      "10000000-0000-4000-8000-000000000014",
		"name":           "Pilot supermarket",
		"status":         "setup",
	}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = PredicateOperatorTenantMembershipRoute
	record.RateLimitPolicyKey = authRouteMetadata(".identity_adapter_context.session.60s.v1")
	record.AuditEvent = "owner.store_shell.read"
	record.ErrorCodes = []string{
		"auth.identity_session_invalid",
		"auth.identity_reauthentication_required",
		"auth.identity_adapter_unavailable",
		"auth.device_binding_failed",
		"auth.capability_denied",
		"object.not_found",
		"rate.limit_exceeded",
		"audit.write_unavailable",
		"system.dependency_unready",
		"system.internal",
	}
	record.GeneratedClientTag = "onboarding"
	record.PackageExportName = "getInitialOwnerStoreShell"
	record.ForceUpgradeAllowed = true
	record.KillSwitchAllowed = true
	record.MobileImpactRequired = false
	return normalizeRouteRecord(record)
}

func operatorWorkspaceReadRouteRecord() RouteRecord {
	record := baseRouteRecord(
		http.MethodGet,
		"/v1/operator/workspace",
		"getOperatorWorkspace",
		"commercial.configuration.read",
		AuthClassBearer,
		"tenant_member",
		false,
	)
	record.ResponseSchema = "OperatorWorkspaceEnvelope"
	record.Example = map[string]any{
		"actor_id":  "10000000-0000-4000-8000-000000000011",
		"tenant_id": "10000000-0000-4000-8000-000000000012",
		"store_id":  "10000000-0000-4000-8000-000000000013",
		"outlet_id": "10000000-0000-4000-8000-000000000014",
		"name":      "Pilot supermarket",
		"status":    "setup",
	}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = PredicateOperatorTenantMembershipRoute
	record.RateLimitPolicyKey = authRouteMetadata(".identity_adapter_context.session.60s.v1")
	record.AuditEvent = "operator.workspace.read"
	record.ErrorCodes = []string{
		"auth.identity_session_invalid",
		"auth.identity_reauthentication_required",
		"auth.identity_adapter_unavailable",
		"auth.device_binding_failed",
		"auth.capability_denied",
		"object.not_found",
		"rate.limit_exceeded",
		"audit.write_unavailable",
		"system.dependency_unready",
		"system.internal",
	}
	record.GeneratedClientTag = "operator"
	record.PackageExportName = "getOperatorWorkspace"
	record.ForceUpgradeAllowed = true
	record.KillSwitchAllowed = true
	record.MobileImpactRequired = false
	return normalizeRouteRecord(record)
}

func authOTPSendRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/auth/otp/send", "sendAuthOTP", "public."+authRouteMetadata(".otp.send"), AuthClassNone, "public", false)
	record.RequestSchema = "OTPSendRequest"
	record.ResponseSchema = "AuthOTPSendEnvelope"
	record.Example = map[string]any{"delivery_hint": "if_allowed"}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.IdempotencyScope = authRouteMetadata(".otp.send.v1")
	record.RateLimitPolicyKey = authRouteMetadata(".otp_send.phone_purpose.10m.v1")
	record.AuditEvent = authRouteMetadata(".otp.requested")
	record.ErrorCodes = []string{
		"idempotency.key_missing",
		"idempotency.key_invalid",
		"idempotency.in_progress",
		"idempotency.key_reuse",
		"auth.rate_limited",
		"auth.provider_unavailable_fail_closed",
		"auth.device_risk_locked",
		"auth.invalid_phone_format",
		"auth.unsupported_client_version",
		"auth.audit_unavailable",
	}
	record.GeneratedClientTag = "auth"
	record.PackageExportName = "sendAuthOTP"
	record.ForceUpgradeAllowed = true
	record.KillSwitchAllowed = true
	record.MobileImpactRequired = true
	return normalizeRouteRecord(record)
}

func authOTPVerifyRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/auth/otp/verify", "verifyAuthOTP", "public."+authRouteMetadata(".otp.verify"), AuthClassNone, "public", false)
	record.RequestSchema = "OTPVerifyRequest"
	record.ResponseSchema = "AuthOTPVerifyEnvelope"
	record.Example = map[string]any{"identity_context": map[string]any{"assurance_level": "aal1"}}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.IdempotencyScope = authRouteMetadata(".otp.verify.v1")
	record.IdempotencyStrategy = IdempotencyStrategyResourceRefresh
	record.RateLimitPolicyKey = authRouteMetadata(".proof_verify_handoff.flow_ttl.v1")
	record.AuditEvent = authRouteMetadata(".otp.verified")
	record.ErrorCodes = []string{
		"idempotency.key_missing",
		"idempotency.key_invalid",
		"idempotency.in_progress",
		"idempotency.key_reuse",
		"auth.otp_invalid",
		"auth.otp_expired",
		"auth.otp_max_attempts",
		"auth.otp_risk_denied",
		"auth.device_binding_failed",
		"auth.identity_session_invalid",
		"auth.identity_adapter_unavailable",
		"auth.unsupported_client_version",
		"auth.audit_unavailable",
	}
	record.GeneratedClientTag = "auth"
	record.PackageExportName = "verifyAuthOTP"
	record.ForceUpgradeAllowed = true
	record.KillSwitchAllowed = true
	record.MobileImpactRequired = true
	return normalizeRouteRecord(record)
}

func authSessionContextRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/auth/session/context", "getAuthSessionContext", authRouteMetadata(".session.context"), AuthClassBearer, "customer_or_staff", false)
	record.RequestSchema = "AuthSessionContextRequest"
	record.ResponseSchema = "AuthSessionContextEnvelope"
	record.Example = map[string]any{"actor_type": "customer", "assurance_level": "aal1"}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session"
	record.TenantSource = TenantSourceJWTMembership
	record.IdempotencyScope = authRouteMetadata(".session.context.v1")
	record.RateLimitPolicyKey = authRouteMetadata(".identity_adapter_context.session.60s.v1")
	record.AuditEvent = authRouteMetadata(".identity_adapter.accepted")
	record.ErrorCodes = []string{
		"idempotency.key_missing",
		"idempotency.key_invalid",
		"idempotency.in_progress",
		"idempotency.key_reuse",
		"auth.identity_session_invalid",
		"auth.identity_reauthentication_required",
		"auth.identity_adapter_unavailable",
		"auth.device_binding_failed",
		"auth.audit_unavailable",
	}
	record.GeneratedClientTag = "auth"
	record.PackageExportName = "getAuthSessionContext"
	record.ForceUpgradeAllowed = true
	record.KillSwitchAllowed = true
	record.MobileImpactRequired = true
	return normalizeRouteRecord(record)
}

func authDeviceBindingEnrollRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/auth/session/device-bind", "enrollAuthDeviceBinding", authRouteMetadata(".session.device_binding.enroll"), AuthClassBearer, "customer_or_staff", false)
	record.RequestSchema = "AuthDeviceBindingEnrollmentRequest"
	record.ResponseSchema = "AuthDeviceBindingEnrollmentEnvelope"
	record.Example = map[string]any{
		"device_binding_id": "00000000-0000-4000-8000-000000000002",
		"client_surface":    "customer_app",
	}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session"
	record.TenantSource = TenantSourceNone
	record.ObjectPredicate = "none"
	record.IdempotencyScope = authRouteMetadata(".session.device_binding.enroll.v1")
	record.IdempotencyStrategy = IdempotencyStrategyStoredResponse
	record.RateLimitPolicyKey = authRouteMetadata(".identity_adapter_context.session.60s.v1")
	record.AuditEvent = "auth.device_binding.enrolled"
	record.ErrorCodes = []string{
		"request.invalid_json",
		"request.body_too_large",
		"request.validation_failed",
		"auth.identity_session_invalid",
		"auth.identity_adapter_unavailable",
		"auth.capability_denied",
		"auth.audit_unavailable",
		"rate.limit_exceeded",
		"system.internal",
	}
	record.GeneratedClientTag = "auth"
	record.PackageExportName = "enrollAuthDeviceBinding"
	record.ForceUpgradeAllowed = true
	record.KillSwitchAllowed = true
	record.MobileImpactRequired = true
	return normalizeRouteRecord(record)
}

func authStepUpChallengeCreateRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/auth/step-up/challenges", "createAuthStepUpChallenge", authRouteMetadata(".step_up.challenge.create"), AuthClassBearer, "customer_or_staff", false)
	record.RequestSchema = "AuthStepUpChallengeCreateRequest"
	record.ResponseSchema = "AuthStepUpChallengeCreateEnvelope"
	record.Example = map[string]any{"challenge_id": "00000000-0000-4000-8000-000000000000", "required_proof_methods": []any{"otp"}}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session"
	record.TenantSource = TenantSourceObjectLookup
	record.ObjectPredicate = "step_up_target"
	record.Capabilities = []string{"action_registry_capability"}
	record.IdempotencyScope = authRouteMetadata(".step_up.challenge.create.v1")
	record.RateLimitPolicyKey = authRouteMetadata(".step_up_challenge.actor_action.10m.v1")
	record.AuditEvent = authRouteMetadata(".step_up.challenge_created")
	record.ErrorCodes = []string{
		"idempotency.key_missing",
		"idempotency.key_invalid",
		"idempotency.in_progress",
		"idempotency.key_reuse",
		"request.invalid_json",
		"request.validation_failed",
		"auth.step_up_action_not_registered",
		"auth.step_up_action_disabled",
		"auth.capability_denied",
		"auth.step_up_target_not_owned",
		"auth.step_up_unavailable",
		"auth.step_up_fresh_proof_unavailable",
		"auth.sim_swap_risk",
		"auth.recycled_number_risk",
		"auth.device_risk_locked",
		"auth.provider_unavailable_fail_closed",
		"auth.identity_session_invalid",
		"auth.identity_adapter_unavailable",
		"auth.audit_unavailable",
		"auth.rate_limited",
	}
	record.GeneratedClientTag = "auth"
	record.PackageExportName = "createAuthStepUpChallenge"
	record.ForceUpgradeAllowed = true
	record.KillSwitchAllowed = true
	record.MobileImpactRequired = true
	return normalizeRouteRecord(record)
}

func authTOTPEnrollmentStartRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/auth/step-up/totp/enrollments", "startAuthTOTPEnrollment", "operator.owner", AuthClassBearer, "tenant_member", false)
	record.RequestSchema = "AuthTOTPEnrollmentStartRequest"
	record.ResponseSchema = "AuthTOTPEnrollmentStartEnvelope"
	record.Example = map[string]any{"enrollment_id": "00000000-0000-4000-8000-000000000000", "provisioning_uri": "otpauth://totp/Zapna%20Pilot", "expires_in_seconds": 300}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "none"
	record.IdempotencyScope = authRouteMetadata(".step_up.totp.enrollment.start.v1")
	record.IdempotencyStrategy = IdempotencyStrategyResourceRefresh
	record.RateLimitPolicyKey = authRouteMetadata(".step_up_challenge.actor_action.10m.v1")
	record.AuditEvent = authRouteMetadata(".step_up.totp.enrollment_started")
	record.ErrorCodes = authTOTPErrorCodes()
	record.GeneratedClientTag = "auth"
	record.PackageExportName = "startAuthTOTPEnrollment"
	record.ForceUpgradeAllowed = true
	record.KillSwitchAllowed = true
	record.MobileImpactRequired = false
	return normalizeRouteRecord(record)
}

func authTOTPEnrollmentConfirmRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/auth/step-up/totp/enrollments/{enrollment_id}/confirm", "confirmAuthTOTPEnrollment", "operator.owner", AuthClassBearer, "tenant_member", false)
	record.RequestSchema = "AuthTOTPEnrollmentConfirmRequest"
	record.ResponseSchema = "AuthTOTPEnrollmentConfirmEnvelope"
	record.Example = map[string]any{"state": "enrolled"}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "none"
	record.IdempotencyScope = authRouteMetadata(".step_up.totp.enrollment.confirm.v1")
	record.IdempotencyStrategy = IdempotencyStrategyResourceRefresh
	record.RateLimitPolicyKey = authRouteMetadata(".step_up_proof_verify.challenge_ttl.v1")
	record.AuditEvent = authRouteMetadata(".step_up.totp.enrolled")
	record.ErrorCodes = authTOTPErrorCodes()
	record.GeneratedClientTag = "auth"
	record.PackageExportName = "confirmAuthTOTPEnrollment"
	record.ForceUpgradeAllowed = true
	record.KillSwitchAllowed = true
	record.MobileImpactRequired = false
	return normalizeRouteRecord(record)
}

func authTOTPEvidenceRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/auth/step-up/challenges/{challenge_id}/totp-evidence", "createAuthTOTPEvidence", authRouteMetadata(".step_up.challenge.verify"), AuthClassBearer, "tenant_member", false)
	record.RequestSchema = "AuthTOTPEvidenceRequest"
	record.ResponseSchema = "AuthTOTPEvidenceEnvelope"
	record.Example = map[string]any{"proof_method": "totp", "proof_evidence_ref": "hmac-sha256:opaque"}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session_plus_fresh_totp"
	record.TenantSource = TenantSourceObjectLookup
	record.ObjectPredicate = "step_up_challenge"
	record.Capabilities = []string{"action_registry_capability"}
	record.IdempotencyScope = authRouteMetadata(".step_up.totp.evidence.v1")
	record.IdempotencyStrategy = IdempotencyStrategyResourceRefresh
	record.RateLimitPolicyKey = authRouteMetadata(".step_up_proof_verify.challenge_ttl.v1")
	record.AuditEvent = authRouteMetadata(".step_up.totp.proof_created")
	record.ErrorCodes = authTOTPErrorCodes()
	record.GeneratedClientTag = "auth"
	record.PackageExportName = "createAuthTOTPEvidence"
	record.ForceUpgradeAllowed = true
	record.KillSwitchAllowed = true
	record.MobileImpactRequired = false
	return normalizeRouteRecord(record)
}

func authTOTPErrorCodes() []string {
	return []string{
		"idempotency.key_missing",
		"idempotency.key_invalid",
		"request.invalid_json",
		"request.body_too_large",
		"request.validation_failed",
		"auth.step_up_proof_invalid",
		"auth.step_up_nonce_mismatch",
		"auth.capability_denied",
		"auth.provider_unavailable_fail_closed",
		"auth.identity_session_invalid",
		"auth.identity_adapter_unavailable",
		"auth.audit_unavailable",
		"rate.limit_exceeded",
	}
}

func authStepUpChallengeVerifyRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/auth/step-up/challenges/{challenge_id}/verify", "verifyAuthStepUpChallenge", authRouteMetadata(".step_up.challenge.verify"), AuthClassBearer, "customer_or_staff", false)
	record.RequestSchema = "AuthStepUpChallengeVerifyRequest"
	record.ResponseSchema = "AuthStepUpChallengeVerifyEnvelope"
	record.Example = map[string]any{"action_key": "payment_method_remove", "expires_in_seconds": 180}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session_plus_fresh_step_up_proof"
	record.TenantSource = TenantSourceObjectLookup
	record.ObjectPredicate = "step_up_challenge"
	record.Capabilities = []string{"action_registry_capability"}
	record.IdempotencyScope = authRouteMetadata(".step_up.challenge.verify.v1")
	record.RateLimitPolicyKey = authRouteMetadata(".step_up_proof_verify.challenge_ttl.v1")
	record.AuditEvent = authRouteMetadata(".step_up.proof_verified")
	record.ErrorCodes = []string{
		"idempotency.key_missing",
		"idempotency.key_invalid",
		"idempotency.in_progress",
		"idempotency.key_reuse",
		"request.invalid_json",
		"request.body_too_large",
		"request.validation_failed",
		"auth.step_up_fresh_proof_required",
		"auth.step_up_proof_invalid",
		"auth.step_up_nonce_mismatch",
		"auth.step_up_action_disabled",
		"auth.capability_denied",
		"auth.sim_swap_risk",
		"auth.recycled_number_risk",
		"auth.device_risk_locked",
		"auth.provider_unavailable_fail_closed",
		"auth.identity_session_invalid",
		"auth.identity_adapter_unavailable",
		"auth.audit_unavailable",
	}
	record.GeneratedClientTag = "auth"
	record.PackageExportName = "verifyAuthStepUpChallenge"
	record.ForceUpgradeAllowed = true
	record.KillSwitchAllowed = true
	record.MobileImpactRequired = true
	return normalizeRouteRecord(record)
}

func authLogoutRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/auth/logout", "logoutAuthSession", authRouteMetadata(".session.logout_current"), AuthClassBearer, "customer_or_staff", false)
	record.RequestSchema = "AuthLogoutRequest"
	record.ResponseSchema = "EmptyResponse"
	record.Example = map[string]any{"status": "no_content"}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session"
	record.TenantSource = TenantSourceJWTMembership
	record.IdempotencyScope = authRouteMetadata(".session.logout.v1")
	record.RateLimitPolicyKey = authRouteMetadata(".identity_adapter_context.session.60s.v1")
	record.AuditEvent = authRouteMetadata(".session.logout")
	record.ErrorCodes = []string{
		"idempotency.key_missing",
		"idempotency.key_invalid",
		"idempotency.in_progress",
		"idempotency.key_reuse",
		"auth.audit_unavailable",
		"auth.identity_session_invalid",
		"auth.identity_adapter_unavailable",
	}
	record.GeneratedClientTag = "auth"
	record.PackageExportName = "logoutAuthSession"
	record.ForceUpgradeAllowed = true
	record.KillSwitchAllowed = true
	record.MobileImpactRequired = true
	return normalizeRouteRecord(record)
}

func authLogoutAllRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/auth/logout-all", "logoutAllAuthSessions", authRouteMetadata(".session.logout_all_own"), AuthClassBearer, "customer_or_staff", false)
	record.RequestSchema = "AuthLogoutAllRequest"
	record.ResponseSchema = "AuthLogoutAllEnvelope"
	record.Example = map[string]any{"revoked_session_ids": []any{}}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session_plus_step_up_when_required"
	record.TenantSource = TenantSourceJWTMembership
	record.Capabilities = []string{authRouteMetadata(".session.logout_all_own"), authRouteMetadata(".session.revoke_any")}
	record.StepUpAction = "session_logout_all"
	record.StepUpActions = []string{"session_logout_all", "session_revoke_any"}
	record.IdempotencyScope = authRouteMetadata(".session.logout_all.v1")
	record.RateLimitPolicyKey = authRouteMetadata(".identity_adapter_context.session.60s.v1")
	record.AuditEvent = authRouteMetadata(".session.logout_all")
	record.ErrorCodes = append([]string{
		"idempotency.key_missing",
		"idempotency.key_invalid",
		"idempotency.in_progress",
		"idempotency.key_reuse",
		"auth.capability_denied",
		"auth.case_required",
		"auth.audit_unavailable",
		"auth.identity_session_invalid",
		"auth.identity_adapter_unavailable",
		"auth.provider_unavailable_fail_closed",
	}, protectedSessionStepUpErrorCodes()...)
	record.GeneratedClientTag = "auth"
	record.PackageExportName = "logoutAllAuthSessions"
	record.ForceUpgradeAllowed = true
	record.KillSwitchAllowed = true
	record.MobileImpactRequired = true
	return normalizeRouteRecord(record)
}

func authSessionListRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodGet, "/v1/auth/sessions", "listAuthSessions", authRouteMetadata(".session.context"), AuthClassBearer, "customer_or_staff", false)
	record.RequestSchema = "AuthSessionListRequest"
	record.ResponseSchema = "AuthSessionListEnvelope"
	record.Example = map[string]any{"sessions": []any{}}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session_plus_step_up_for_cross_actor"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "case_actor_target"
	record.Capabilities = []string{authRouteMetadata(".session.context"), authRouteMetadata(".session.read_any")}
	record.StepUpAction = "session_read_any"
	record.StepUpActions = []string{"session_read_any"}
	record.RateLimitPolicyKey = authRouteMetadata(".identity_adapter_context.session.60s.v1")
	record.AuditEvent = authRouteMetadata(".session.read_any")
	record.ErrorCodes = append([]string{
		"auth.capability_denied",
		"auth.case_required",
		"auth.audit_unavailable",
		"auth.identity_session_invalid",
		"auth.identity_adapter_unavailable",
		"auth.provider_unavailable_fail_closed",
	}, protectedSessionStepUpErrorCodes()...)
	record.Pagination = &PaginationMetadata{CursorFields: []string{"last_seen_at", "session_id"}, DefaultSort: "last_seen_at DESC, session_id ASC", DefaultLimit: 25, MaxLimit: 100, AllowedFilters: []string{"target_actor_id", "case_id"}}
	record.GeneratedClientTag = "auth"
	record.PackageExportName = "listAuthSessions"
	record.ForceUpgradeAllowed = true
	record.KillSwitchAllowed = true
	record.MobileImpactRequired = true
	return normalizeRouteRecord(record)
}

func authSessionRevokeRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodDelete, "/v1/auth/sessions/{session_id}", "revokeAuthSession", authRouteMetadata(".session.logout_current"), AuthClassBearer, "customer_or_staff", false)
	record.RequestSchema = "AuthSessionRevokeRequest"
	record.ResponseSchema = "AuthSessionRevokeEnvelope"
	record.Example = map[string]any{"session_id": "zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd", "status": "revoked", "already_revoked": false}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session_plus_step_up_when_required"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "zapna_local_session_or_case_actor_target"
	record.Capabilities = []string{authRouteMetadata(".session.logout_current"), authRouteMetadata(".session.logout_all_own"), authRouteMetadata(".session.revoke_any")}
	record.StepUpAction = "session_revoke_any"
	record.StepUpActions = []string{"session_logout_all", "session_revoke_any"}
	record.IdempotencyScope = authRouteMetadata(".session.revoke.v1")
	record.RateLimitPolicyKey = authRouteMetadata(".identity_adapter_context.session.60s.v1")
	record.AuditEvent = authRouteMetadata(".session.revoked")
	record.ErrorCodes = append([]string{
		"idempotency.key_missing",
		"idempotency.key_invalid",
		"idempotency.in_progress",
		"idempotency.key_reuse",
		"request.validation_failed",
		"auth.capability_denied",
		"auth.case_required",
		"auth.audit_unavailable",
		"auth.identity_session_invalid",
		"auth.identity_adapter_unavailable",
		"auth.provider_unavailable_fail_closed",
	}, protectedSessionStepUpErrorCodes()...)
	record.GeneratedClientTag = "auth"
	record.PackageExportName = "revokeAuthSession"
	record.ForceUpgradeAllowed = true
	record.KillSwitchAllowed = true
	record.MobileImpactRequired = true
	return normalizeRouteRecord(record)
}

func authSupportRecoveryRiskUnlockRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/admin/auth-support-recovery/{case_id}/risk-unlock", "unlockAuthSupportRecoveryRisk", "support.auth_recovery.risk_unlock", AuthClassBearer, "admin", false)
	record.RequestSchema = "AuthSupportRecoveryRiskUnlockRequest"
	record.ResponseSchema = "AuthSupportRecoveryRiskUnlockEnvelope"
	record.Example = map[string]any{"case_id": "00000000-0000-4000-8000-000000000000", "status": "executed", "risk_state_after": "clear"}
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session_plus_fresh_step_up_proof"
	record.TenantSource = TenantSourcePlatformCase
	record.ObjectPredicate = "platform_case"
	record.Capabilities = []string{"support.auth_recovery.risk_unlock"}
	record.StepUpAction = "support_recovery_risk_unlock"
	record.StepUpActions = []string{"support_recovery_risk_unlock"}
	record.IdempotencyScope = "auth.support_recovery.risk_unlock.v1"
	record.RateLimitPolicyKey = authRouteMetadata(".support_recovery_risk_unlock.case.24h.v1")
	record.AuditEvent = "auth.support_recovery.executed"
	record.ErrorCodes = append([]string{
		"idempotency.key_missing",
		"idempotency.key_invalid",
		"idempotency.in_progress",
		"idempotency.key_reuse",
		"request.invalid_json",
		"request.body_too_large",
		"request.validation_failed",
		"auth.capability_denied",
		"auth.case_required",
		"auth.two_person_required",
		"auth.two_person_same_actor_denied",
		"auth.support_recovery_not_approved",
		"auth.rate_limited",
		"auth.audit_unavailable",
		"auth.identity_session_invalid",
		"auth.identity_adapter_unavailable",
		"auth.provider_unavailable_fail_closed",
	}, protectedSessionStepUpErrorCodes()...)
	record.GeneratedClientTag = "auth"
	record.PackageExportName = "unlockAuthSupportRecoveryRisk"
	return normalizeRouteRecord(record)
}

func authRouteMetadata(suffix string) string {
	return "auth" + suffix
}

func protectedSessionStepUpErrorCodes() []string {
	return []string{
		"auth.step_up_required",
		"auth.step_up_action_not_registered",
		"auth.step_up_action_disabled",
		"auth.step_up_target_not_owned",
		"auth.step_up_target_mismatch",
		"auth.step_up_unavailable",
		"auth.step_up_proof_invalid",
		"auth.step_up_nonce_mismatch",
		"auth.step_up_token_consumed",
		"auth.step_up_token_expired",
	}
}

func openAPIRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodGet, "/v1/openapi.json", "getOpenAPI", "api.contract.read", AuthClassInternalNetwork, "internal", true)
	record.ResponseSchema = "OpenAPIDocument"
	record.Example = map[string]any{"openapi": "3.1.0"}
	record.RateLimitPolicyKey = "openapi.contract.read.v1"
	record.AuditEvent = "api.openapi.read"
	record.GeneratedClientTag = "contract"
	return normalizeRouteRecord(record)
}

func versionRouteRecord(info buildinfo.Info) RouteRecord {
	record := baseRouteRecord(http.MethodGet, "/v1/version", "getVersion", "public.read", AuthClassNone, "public", false)
	record.Example = map[string]any{
		"service":        info.Service,
		"version":        info.Version,
		"build_sha":      info.BuildSHA,
		"schema_version": info.SchemaVersion,
		"api_version":    apiversioning.DefaultAPIVersion,
	}
	record.AuditEvent = "api.version.read"
	record.ErrorCodes = []string{"rate.limit_exceeded", "system.internal"}
	record.PackageExportName = "getVersion"
	return normalizeRouteRecord(record)
}

func metaRouteRecord(method, path, operationID string) RouteRecord {
	record := baseRouteRecord(method, path, operationID, "public.read", AuthClassNone, "public", false)
	record.RateLimitPolicyKey = "public.meta.read.v1"
	record.AuditEvent = "api.versioning.read"
	record.GeneratedClientTag = "meta"
	record.PackageExportName = operationID
	record.ForceUpgradeAllowed = apiversioning.IsForceUpgradeAllowedRoute(path)
	record.KillSwitchAllowed = apiversioning.IsKillSwitchAllowedRoute(path)
	record.MobileImpactRequired = true
	return normalizeRouteRecord(record)
}

func adminRouteRecord(method, path, operationID, capability, idempotencyScope, auditEvent string) RouteRecord {
	record := baseRouteRecord(method, path, operationID, capability, AuthClassBearer, "admin", false)
	record.RequestSchema = operationID + "Request"
	record.ResponseSchema = operationID + "Response"
	record.Example = map[string]any{"operation": operationID}
	record.TenantSource = TenantSourceNone
	record.ObjectPredicate = "none"
	record.IdempotencyScope = idempotencyScope
	record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	if method == http.MethodGet {
		record.RateLimitPolicyKey = "admin.read.default.v1"
	}
	if method == http.MethodGet && (strings.HasPrefix(operationID, "list") || operationID == "getAPIVersioningCompatibility") {
		record.Pagination = adminPaginationMetadata(operationID)
	}
	record.AuditEvent = auditEvent
	record.ErrorCodes = []string{
		"auth.capability_denied",
		"auth.step_up_required",
		"api.expected_version_conflict",
		"request.validation_failed",
		"audit.write_unavailable",
		"system.internal",
	}
	record.GeneratedClientTag = "admin-api-versioning"
	record.PackageExportName = operationID
	record.MobileImpactRequired = false
	return normalizeRouteRecord(record)
}

func adminPaginationMetadata(operationID string) *PaginationMetadata {
	switch operationID {
	case "listAPIVersioningNamespaces":
		return &PaginationMetadata{
			CursorFields:   []string{"path_prefix", "namespace_id"},
			DefaultSort:    "path_prefix ASC, namespace_id ASC",
			DefaultLimit:   25,
			MaxLimit:       100,
			AllowedFilters: []string{"surface", "status", "api_major"},
		}
	case "listAPIVersioningRoutes":
		return &PaginationMetadata{
			CursorFields:   []string{"route_pattern", "method", "api_major", "route_version_id"},
			DefaultSort:    "route_pattern ASC, method ASC, api_major ASC, route_version_id ASC",
			DefaultLimit:   25,
			MaxLimit:       100,
			AllowedFilters: []string{"namespace_id", "status", "route", "method", "api_major"},
		}
	case "listAPIVersioningMobilePolicies":
		return &PaginationMetadata{
			CursorFields:   []string{"app", "platform", "environment", "status", "updated_at", "policy_id"},
			DefaultSort:    "app ASC, platform ASC, environment ASC, status ASC, updated_at DESC, policy_id ASC",
			DefaultLimit:   25,
			MaxLimit:       100,
			AllowedFilters: []string{"app", "platform", "environment", "status"},
		}
	case "getAPIVersioningCompatibility":
		return &PaginationMetadata{
			CursorFields:   []string{"source_window_start", "source_window_end", "bucket_start", "app", "platform", "route_pattern", "method", "decision", "cohort_type", "version_bucket", "observation_id"},
			DefaultSort:    "source_window_start ASC, source_window_end ASC, bucket_start ASC, app ASC, platform ASC, route_pattern ASC, method ASC, decision ASC, cohort_type ASC, version_bucket ASC, observation_id ASC",
			DefaultLimit:   25,
			MaxLimit:       100,
			AllowedFilters: []string{"app", "platform", "route", "method", "decision", "window_start", "window_end"},
		}
	default:
		return nil
	}
}

func baseRouteRecord(method, path, operationID, capability, authClass, audience string, internal bool) RouteRecord {
	record := RouteRecord{
		Method:             method,
		Path:               path,
		OperationID:        operationID,
		RequestSchema:      "EmptyRequest",
		ResponseSchema:     "SuccessEnvelope",
		Example:            map[string]any{"status": "ok"},
		AuthAudience:       audience,
		AuthClass:          authClass,
		TenantSource:       TenantSourceNone,
		ObjectPredicate:    "none",
		Capability:         capability,
		RateLimitPolicyKey: "public.read.default.v1",
		AuditEvent:         "api.versioning.read",
		ErrorCodes:         []string{"rate.limit_exceeded", "system.internal"},
		GeneratedClientTag: "system",
		PackageExportName:  operationID,
		SchemaVersion:      "1.0.0",
		LifecycleStatus:    "active",
		Internal:           internal,
	}
	return normalizeRouteRecord(record)
}
