package apiversioning

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	urlpkg "net/url"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
)

type RuntimeRoute struct {
	Method               string
	Path                 string
	NamespacePathPrefix  string
	APIMajor             int
	SchemaVersion        string
	Status               RouteLifecycleStatus
	AuthClass            string
	IdempotencyRequired  bool
	ForceUpgradeAllowed  bool
	KillSwitchAllowed    bool
	MobileImpactRequired bool
	ReplacementRoute     string
	MigrationDocURL      string
	Internal             bool
	Hidden               bool
}

type RuntimeInventoryOptions struct {
	IncludeInternal bool
}

type PublicRoute struct {
	Method               string `json:"method"`
	RoutePattern         string `json:"route_pattern"`
	NamespacePathPrefix  string `json:"namespace_path_prefix"`
	APIMajor             int    `json:"api_major"`
	SchemaVersion        string `json:"schema_version"`
	Status               string `json:"status"`
	AuthClass            string `json:"auth_class"`
	ForceUpgradeAllowed  bool   `json:"force_upgrade_allowed"`
	KillSwitchAllowed    bool   `json:"kill_switch_allowed"`
	MobileImpactRequired bool   `json:"mobile_impact_required"`
	ReplacementRoute     string `json:"replacement_route,omitempty"`
	MigrationDocURL      string `json:"migration_doc_url,omitempty"`
	Internal             bool   `json:"-"`
	Hidden               bool   `json:"-"`
}

type PublicNamespace struct {
	PathPrefix string `json:"path_prefix"`
	APIMajor   int    `json:"api_major"`
	Surface    string `json:"surface"`
	Status     string `json:"status"`
}

type RouteInventory struct {
	Routes     []PublicRoute     `json:"routes"`
	Namespaces []PublicNamespace `json:"namespaces"`
}

func BuildRouteInventory(routes []RuntimeRoute, options RuntimeInventoryOptions) (RouteInventory, error) {
	inventory := RouteInventory{Routes: []PublicRoute{}, Namespaces: []PublicNamespace{}}
	namespaceByPrefix := map[string]PublicNamespace{}
	seenRoutes := map[string]struct{}{}
	for _, route := range routes {
		if err := validateRuntimeRoute(route); err != nil {
			return RouteInventory{}, err
		}
		key := routeVersionKey(route.Method, route.Path, route.APIMajor)
		if _, exists := seenRoutes[key]; exists {
			return RouteInventory{}, fmt.Errorf("duplicate runtime route %s", key)
		}
		seenRoutes[key] = struct{}{}
		if route.Internal && !options.IncludeInternal {
			continue
		}
		if route.Hidden && !options.IncludeInternal {
			continue
		}
		if !isPublicInventoryStatus(route.Status) && !options.IncludeInternal {
			continue
		}
		if isUnversionedExternalException(route.Path) && !options.IncludeInternal {
			continue
		}
		publicRoute := PublicRoute{
			Method:               route.Method,
			RoutePattern:         route.Path,
			NamespacePathPrefix:  route.NamespacePathPrefix,
			APIMajor:             route.APIMajor,
			SchemaVersion:        valueOrDefault(route.SchemaVersion, DefaultSchemaVersion),
			Status:               string(route.Status),
			AuthClass:            publicAuthClass(route.AuthClass),
			ForceUpgradeAllowed:  route.ForceUpgradeAllowed,
			KillSwitchAllowed:    route.KillSwitchAllowed,
			MobileImpactRequired: route.MobileImpactRequired,
			ReplacementRoute:     route.ReplacementRoute,
			MigrationDocURL:      publicMigrationDocURL(route.MigrationDocURL),
			Internal:             route.Internal,
			Hidden:               route.Hidden,
		}
		inventory.Routes = append(inventory.Routes, publicRoute)
		if route.NamespacePathPrefix != "" {
			namespaceByPrefix[route.NamespacePathPrefix] = PublicNamespace{
				PathPrefix: route.NamespacePathPrefix,
				APIMajor:   route.APIMajor,
				Surface:    surfaceForNamespace(route.NamespacePathPrefix),
				Status:     "active",
			}
		}
	}
	for _, namespace := range namespaceByPrefix {
		inventory.Namespaces = append(inventory.Namespaces, namespace)
	}
	sort.Slice(inventory.Routes, func(i, j int) bool {
		if inventory.Routes[i].RoutePattern == inventory.Routes[j].RoutePattern {
			return inventory.Routes[i].Method < inventory.Routes[j].Method
		}
		return inventory.Routes[i].RoutePattern < inventory.Routes[j].RoutePattern
	})
	sort.Slice(inventory.Namespaces, func(i, j int) bool {
		return inventory.Namespaces[i].PathPrefix < inventory.Namespaces[j].PathPrefix
	})
	return inventory, nil
}

func validateRuntimeRoute(route RuntimeRoute) error {
	if route.Method == "" || route.Path == "" {
		return errors.New("runtime route missing method or path")
	}
	if isUnversionedExternalException(route.Path) {
		return nil
	}
	if route.Internal && route.NamespacePathPrefix == "" {
		return nil
	}
	if route.Status == "" {
		return fmt.Errorf("runtime route %s %s missing lifecycle status", route.Method, route.Path)
	}
	if route.NamespacePathPrefix == "" {
		return fmt.Errorf("runtime route %s %s missing namespace path prefix", route.Method, route.Path)
	}
	if !isCanonicalNamespacePrefix(route.NamespacePathPrefix) {
		return fmt.Errorf("runtime route %s %s uses unregistered namespace %q", route.Method, route.Path, route.NamespacePathPrefix)
	}
	if err := validateRouteMajor(route); err != nil {
		return err
	}
	if !templateAwarePrefixMatch(route.NamespacePathPrefix, route.Path) {
		return fmt.Errorf("runtime route %s %s is outside namespace %s", route.Method, route.Path, route.NamespacePathPrefix)
	}
	if route.Status == RouteStatusArchived {
		return fmt.Errorf("archived runtime route must not have a handler: %s %s", route.Method, route.Path)
	}
	return nil
}

func validateRouteMajor(route RuntimeRoute) error {
	routeMajor, err := APIMajorFromPath(route.Path)
	if err != nil {
		return err
	}
	if route.APIMajor != routeMajor {
		return fmt.Errorf("runtime route %s %s API major %d does not match path major %d", route.Method, route.Path, route.APIMajor, routeMajor)
	}
	namespaceMajor, err := APIMajorFromPath(route.NamespacePathPrefix)
	if err != nil {
		return err
	}
	if route.APIMajor != namespaceMajor {
		return fmt.Errorf("runtime route %s %s API major %d does not match namespace major %d", route.Method, route.Path, route.APIMajor, namespaceMajor)
	}
	return nil
}

func isCanonicalNamespacePrefix(prefix string) bool {
	for _, canonical := range CanonicalNamespacePrefixes() {
		if prefix == canonical {
			return true
		}
	}
	return false
}

func templateAwarePrefixMatch(prefix, routePattern string) bool {
	if SegmentBoundaryPrefixMatch(prefix, routePattern) {
		return true
	}
	prefixSegments := strings.Split(strings.Trim(prefix, "/"), "/")
	routeSegments := strings.Split(strings.Trim(routePattern, "/"), "/")
	if len(routeSegments) < len(prefixSegments) {
		return false
	}
	for index, segment := range prefixSegments {
		if strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}") {
			if routeSegments[index] == "" || strings.Contains(routeSegments[index], "{") {
				return false
			}
			continue
		}
		if routeSegments[index] != segment {
			return false
		}
	}
	return true
}

func isPublicInventoryStatus(status RouteLifecycleStatus) bool {
	return status == RouteStatusActive || status == RouteStatusDeprecated
}

func isUnversionedExternalException(path string) bool {
	return path == "/health" || path == "/readiness" || path == "/metrics" || path == "/v1/version"
}

func publicAuthClass(authClass string) string {
	if authClass == "internal_network" || authClass == "service_token" {
		return "internal"
	}
	return authClass
}

func normalizedRegistryAuthClass(authClass string) string {
	switch strings.ToLower(strings.TrimSpace(authClass)) {
	case "", "none", "public":
		return "public"
	case "internal_network", "service_token", "service":
		return "service"
	case "bearer":
		return "bearer"
	case "provider_signature":
		return "provider_signature"
	default:
		return strings.ToLower(strings.TrimSpace(authClass))
	}
}

func publicMigrationDocURL(url string) string {
	raw := strings.TrimSpace(url)
	if strings.Contains(raw, "#") {
		return ""
	}
	parsed, err := urlpkg.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.Port() != "" || parsed.User != nil || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" || parsed.Opaque != "" {
		return ""
	}
	host := strings.ToLower(parsed.Hostname())
	if host == "" || strings.Contains(host, "localhost") || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") {
		return ""
	}
	if ip := net.ParseIP(host); ip != nil && (ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() || ip.IsMulticast()) {
		return ""
	}
	if !safePublicMigrationDocHost(host) {
		return ""
	}
	return parsed.String()
}

// safePublicMigrationDocHost is deliberately a small allowlist. Migration
// links are rendered to clients and must never become an open redirect or a
// private-network URL.
func safePublicMigrationDocHost(host string) bool {
	switch host {
	case "docs.zapna.in", "docs.zapna.test", "docs.zapna.invalid", "support.zapna.in", "status.zapna.in":
		return true
	default:
		return false
	}
}

func surfaceForNamespace(prefix string) string {
	parts := strings.Split(strings.Trim(prefix, "/"), "/")
	if len(parts) < 2 {
		return "system"
	}
	switch parts[1] {
	case "_meta", "openapi.json":
		return "meta"
	case "webhooks":
		return "webhook"
	default:
		return parts[1]
	}
}

type ReconcileOptions struct {
	Environment      string
	OpenAPIRouteKeys []string
}

type RegistryMismatch struct {
	Environment  string `json:"environment"`
	MismatchType string `json:"mismatch_type"`
	Method       string `json:"method,omitempty"`
	RoutePattern string `json:"route_pattern,omitempty"`
}

type ReconcileReport struct {
	Environment string             `json:"environment"`
	WarningMode bool               `json:"warning_mode"`
	FailClosed  bool               `json:"fail_closed"`
	Mismatches  []RegistryMismatch `json:"mismatches"`
}

var registryMismatchTotal atomic.Uint64
var registryMismatchCounters sync.Map

type RegistryMismatchMetric struct {
	Environment  string
	MismatchType string
	Count        uint64
}

func RegistryMismatchTotal() uint64 {
	return registryMismatchTotal.Load()
}

func RegistryMismatchMetrics() []RegistryMismatchMetric {
	metrics := []RegistryMismatchMetric{}
	registryMismatchCounters.Range(func(key, value any) bool {
		parts := strings.SplitN(key.(string), "\x00", 2)
		if len(parts) != 2 {
			return true
		}
		metrics = append(metrics, RegistryMismatchMetric{
			Environment:  parts[0],
			MismatchType: parts[1],
			Count:        value.(*atomic.Uint64).Load(),
		})
		return true
	})
	sort.Slice(metrics, func(i, j int) bool {
		if metrics[i].Environment == metrics[j].Environment {
			return metrics[i].MismatchType < metrics[j].MismatchType
		}
		return metrics[i].Environment < metrics[j].Environment
	})
	return metrics
}

func ReconcileStartupRouteRegistry(ctx context.Context, store *RegistryStore, routes []RuntimeRoute, options ReconcileOptions) (ReconcileReport, error) {
	environment := strings.ToLower(strings.TrimSpace(options.Environment))
	if environment == "" {
		environment = "local"
	}
	report := ReconcileReport{Environment: environment, Mismatches: []RegistryMismatch{}}
	if _, err := BuildRouteInventory(routes, RuntimeInventoryOptions{IncludeInternal: true}); err != nil {
		addRegistryMismatch(&report, RegistryMismatch{Environment: environment, MismatchType: "runtime_inventory_invalid"})
		report.FailClosed = environment != "local"
		return report, err
	}
	reconcileOpenAPIRouteKeys(&report, routes, options.OpenAPIRouteKeys)
	if store == nil {
		addRegistryMismatch(&report, RegistryMismatch{Environment: environment, MismatchType: "registry_db_unavailable"})
		if environment == "local" {
			report.WarningMode = true
			return report, nil
		}
		report.FailClosed = true
		return report, errors.New("route registry database is required outside local environment")
	}

	namespaces, err := store.ListNamespaces(ctx)
	if err != nil {
		addRegistryMismatch(&report, RegistryMismatch{Environment: environment, MismatchType: "namespace_query_failed"})
		report.FailClosed = environment != "local"
		return report, err
	}
	routeVersions, err := store.ListRouteVersions(ctx)
	if err != nil {
		addRegistryMismatch(&report, RegistryMismatch{Environment: environment, MismatchType: "route_version_query_failed"})
		report.FailClosed = environment != "local"
		return report, err
	}
	runtimeRouteKeys := map[string]struct{}{}
	for _, route := range routes {
		key := routeVersionKey(route.Method, route.Path, route.APIMajor)
		if route.Internal || route.Hidden || isUnversionedExternalException(route.Path) {
			if registryRoute, ok := routeVersions[key]; ok {
				runtimeRouteKeys[key] = struct{}{}
				if registryRoute.Status != string(route.Status) || registryRoute.SchemaVersion != route.SchemaVersion || routeVersionContractDrift(route, registryRoute) {
					addRegistryMismatch(&report, RegistryMismatch{Environment: environment, MismatchType: "route_version_drift", Method: route.Method, RoutePattern: route.Path})
				}
			}
			continue
		}
		namespace, ok := namespaces[route.NamespacePathPrefix]
		if !ok || namespace.Status != "active" {
			addRegistryMismatch(&report, RegistryMismatch{Environment: environment, MismatchType: "missing_namespace", Method: route.Method, RoutePattern: route.Path})
			continue
		}
		runtimeRouteKeys[key] = struct{}{}
		registryRoute, ok := routeVersions[key]
		if !ok {
			addRegistryMismatch(&report, RegistryMismatch{Environment: environment, MismatchType: "missing_route_version", Method: route.Method, RoutePattern: route.Path})
			continue
		}
		if registryRoute.Status != string(route.Status) || registryRoute.SchemaVersion != route.SchemaVersion || routeVersionContractDrift(route, registryRoute) {
			addRegistryMismatch(&report, RegistryMismatch{Environment: environment, MismatchType: "route_version_drift", Method: route.Method, RoutePattern: route.Path})
		}
	}
	for key, registryRoute := range routeVersions {
		if registryRoute.Status != string(RouteStatusActive) && registryRoute.Status != string(RouteStatusDeprecated) {
			continue
		}
		if _, ok := runtimeRouteKeys[key]; ok {
			continue
		}
		addRegistryMismatch(&report, RegistryMismatch{Environment: environment, MismatchType: "registry_route_missing_runtime", Method: registryRoute.Method, RoutePattern: registryRoute.RoutePattern})
	}
	if len(report.Mismatches) > 0 && environment != "local" {
		report.FailClosed = true
		return report, errors.New("route registry reconciliation failed")
	}
	if len(report.Mismatches) > 0 {
		report.WarningMode = true
	}
	return report, nil
}

func reconcileOpenAPIRouteKeys(report *ReconcileReport, routes []RuntimeRoute, openAPIRouteKeys []string) {
	if len(openAPIRouteKeys) == 0 {
		return
	}
	runtimeByKey := map[string]RuntimeRoute{}
	openAPIByKey := map[string]struct{}{}
	for _, route := range routes {
		runtimeByKey[openAPIRouteKey(route.Method, route.Path)] = route
	}
	for _, key := range openAPIRouteKeys {
		normalized := normalizeOpenAPIRouteKey(key)
		if normalized == "" {
			continue
		}
		if _, duplicate := openAPIByKey[normalized]; duplicate {
			method, path := splitOpenAPIRouteKey(normalized)
			addRegistryMismatch(report, RegistryMismatch{Environment: report.Environment, MismatchType: "openapi_duplicate_route", Method: method, RoutePattern: path})
			continue
		}
		openAPIByKey[normalized] = struct{}{}
		if _, ok := runtimeByKey[normalized]; !ok {
			method, path := splitOpenAPIRouteKey(normalized)
			addRegistryMismatch(report, RegistryMismatch{Environment: report.Environment, MismatchType: "openapi_route_missing_runtime_record", Method: method, RoutePattern: path})
		}
	}
	for key, route := range runtimeByKey {
		if _, ok := openAPIByKey[key]; !ok {
			addRegistryMismatch(report, RegistryMismatch{Environment: report.Environment, MismatchType: "runtime_route_missing_openapi", Method: route.Method, RoutePattern: route.Path})
		}
	}
}

func addRegistryMismatch(report *ReconcileReport, mismatch RegistryMismatch) {
	if mismatch.Environment == "" {
		mismatch.Environment = report.Environment
	}
	report.Mismatches = append(report.Mismatches, mismatch)
	registryMismatchTotal.Add(1)
	incrementRegistryMismatchMetric(mismatch.Environment, mismatch.MismatchType)
}

func incrementRegistryMismatchMetric(environment, mismatchType string) {
	key := strings.TrimSpace(environment) + "\x00" + strings.TrimSpace(mismatchType)
	counter, _ := registryMismatchCounters.LoadOrStore(key, &atomic.Uint64{})
	counter.(*atomic.Uint64).Add(1)
}

func openAPIRouteKey(method, path string) string {
	return strings.ToUpper(strings.TrimSpace(method)) + " " + strings.TrimSpace(path)
}

func normalizeOpenAPIRouteKey(key string) string {
	method, path, ok := strings.Cut(strings.TrimSpace(key), " ")
	if !ok {
		return strings.TrimSpace(key)
	}
	return openAPIRouteKey(method, path)
}

func splitOpenAPIRouteKey(key string) (string, string) {
	method, path, ok := strings.Cut(key, " ")
	if !ok {
		return "", key
	}
	return method, path
}

type RouteVersionInventoryRow struct {
	// mobile_impact_matrix is intentionally not projected here: the runtime
	// MobileImpactRequired guard is a different contract, and Plan11 owns the
	// later raw mobile-impact/namespace/internal reconciliation expansion.
	RoutePattern        string
	Method              string
	APIMajor            int32
	SchemaVersion       string
	Status              string
	AuthClass           string
	IdempotencyRequired bool
	ForceUpgradeAllowed bool
	KillSwitchAllowed   bool
}

func (store *RegistryStore) ListRouteVersions(ctx context.Context) (map[string]RouteVersionInventoryRow, error) {
	rows, err := store.db.Query(ctx, `
		SELECT route_pattern, method, api_major, schema_version, status,
		       auth_class, idempotency_required, force_upgrade_allowed,
		       kill_switch_allowed
		FROM api_route_version
		WHERE status <> 'archived'
		ORDER BY route_pattern, method, api_major
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	versions := map[string]RouteVersionInventoryRow{}
	for rows.Next() {
		var row RouteVersionInventoryRow
		if err := rows.Scan(
			&row.RoutePattern,
			&row.Method,
			&row.APIMajor,
			&row.SchemaVersion,
			&row.Status,
			&row.AuthClass,
			&row.IdempotencyRequired,
			&row.ForceUpgradeAllowed,
			&row.KillSwitchAllowed,
		); err != nil {
			return nil, err
		}
		key := routeVersionKey(row.Method, row.RoutePattern, int(row.APIMajor))
		if _, exists := versions[key]; exists {
			return nil, fmt.Errorf("duplicate registry route %s", key)
		}
		versions[key] = row
	}
	return versions, rows.Err()
}

func routeVersionContractDrift(route RuntimeRoute, registry RouteVersionInventoryRow) bool {
	return normalizedRegistryAuthClass(route.AuthClass) != normalizedRegistryAuthClass(registry.AuthClass) ||
		route.IdempotencyRequired != registry.IdempotencyRequired ||
		route.ForceUpgradeAllowed != registry.ForceUpgradeAllowed ||
		route.KillSwitchAllowed != registry.KillSwitchAllowed
}

func routeVersionKey(method, routePattern string, apiMajor int) string {
	return strings.ToUpper(method) + " " + routePattern + fmt.Sprintf(" v%d", apiMajor)
}

func MethodRequiresIdempotency(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}
