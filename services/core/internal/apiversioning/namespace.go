package apiversioning

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	namespacePrefixPattern = regexp.MustCompile(`^/v[1-9][0-9]*/([a-z0-9_-]+|_meta|openapi\.json)(/([a-z0-9_-]+|\{[a-z][a-z0-9_]*\})){0,2}$`)
	routePatternPattern    = regexp.MustCompile(`^/v[1-9][0-9]*/([a-z0-9_.-]+|_meta|openapi\.json|\{[a-z][a-z0-9_]*\})(/([a-z0-9_.-]+|\{[a-z][a-z0-9_]*\}))*$`)
	pathMajorPattern       = regexp.MustCompile(`^/v([1-9][0-9]*)/`)
	templateSegmentPattern = regexp.MustCompile(`\{([a-z][a-z0-9_]*)\}`)
	templateValuePattern   = regexp.MustCompile(`^[a-z0-9_-]+$`)
)

var canonicalNamespacePrefixes = []string{
	"/v1/customer",
	"/v1/operator",
	"/v1/owner",
	"/v1/admin",
	"/v1/auth",
	"/v1/catalog",
	"/v1/mapping",
	"/v1/catalog-import",
	"/v1/picker",
	"/v1/rider",
	"/v1/internal",
	"/v1/support",
	"/v1/uploads",
	"/v1/imports",
	"/v1/mobile/customer",
	"/v1/mobile/picker",
	"/v1/mobile/rider",
	"/v1/web/{surface}",
	"/v1/webhooks/{provider}",
	"/v1/_meta",
	"/v1/openapi.json",
}

var forbiddenNamespaceAliasPrefixes = []string{"/v1/op", "/v1/platform", "/operator"}

var forceUpgradeAllowedRoutes = map[string]struct{}{
	"/v1/auth/logout":                  {},
	"/v1/_meta/version-policy":         {},
	"/v1/_meta/support/blocked-client": {},
}

var killSwitchAllowedRoutes = map[string]struct{}{
	"/v1/_meta/version-policy":         {},
	"/v1/_meta/support/blocked-client": {},
}

func CanonicalNamespacePrefixes() []string {
	return append([]string(nil), canonicalNamespacePrefixes...)
}

func ValidateNamespacePrefix(prefix string, allowedTemplateValues map[string][]string) error {
	if isForbiddenNamespaceAlias(prefix) {
		return fmt.Errorf("forbidden namespace alias %q", prefix)
	}
	if !namespacePrefixPattern.MatchString(prefix) {
		return fmt.Errorf("namespace prefix %q does not match V2-050 path prefix policy", prefix)
	}
	if _, err := APIMajorFromPath(prefix); err != nil {
		return err
	}

	templates := templateSegmentPattern.FindAllStringSubmatch(prefix, -1)
	if len(templates) == 0 {
		return nil
	}
	if len(allowedTemplateValues) == 0 {
		return fmt.Errorf("namespace prefix %q has template segments without approved values", prefix)
	}

	seenTemplates := map[string]struct{}{}
	for _, template := range templates {
		name := template[1]
		seenTemplates[name] = struct{}{}
		values := allowedTemplateValues[name]
		if len(values) == 0 {
			return fmt.Errorf("namespace prefix %q missing approved values for template %q", prefix, name)
		}
		seenValues := map[string]struct{}{}
		for _, value := range values {
			if !templateValuePattern.MatchString(value) {
				return fmt.Errorf("namespace prefix %q has invalid template value %q", prefix, value)
			}
			if _, duplicate := seenValues[value]; duplicate {
				return fmt.Errorf("namespace prefix %q has duplicate template value %q", prefix, value)
			}
			seenValues[value] = struct{}{}
		}
	}

	for name := range allowedTemplateValues {
		if _, ok := seenTemplates[name]; !ok {
			return fmt.Errorf("namespace prefix %q has approved values for unknown template %q", prefix, name)
		}
	}
	return nil
}

func isForbiddenNamespaceAlias(prefix string) bool {
	for _, forbidden := range forbiddenNamespaceAliasPrefixes {
		if prefix == forbidden || strings.HasPrefix(prefix, forbidden+"/") {
			return true
		}
	}
	return false
}

func SegmentBoundaryPrefixMatch(prefix, routePattern string) bool {
	return routePattern == prefix || strings.HasPrefix(routePattern, prefix+"/")
}

func ValidateRouteRegistration(namespacePrefix, routePattern string, apiMajor int) error {
	namespaceMajor, err := APIMajorFromPath(namespacePrefix)
	if err != nil {
		return fmt.Errorf("invalid namespace prefix: %w", err)
	}
	routeMajor, err := APIMajorFromPath(routePattern)
	if err != nil {
		return fmt.Errorf("invalid route pattern: %w", err)
	}
	if !routePatternPattern.MatchString(routePattern) {
		return fmt.Errorf("route pattern %q does not match V2-050 route policy", routePattern)
	}
	if apiMajor != routeMajor {
		return fmt.Errorf("api major %d does not match route pattern major %d", apiMajor, routeMajor)
	}
	if apiMajor != namespaceMajor {
		return fmt.Errorf("api major %d does not match namespace major %d", apiMajor, namespaceMajor)
	}
	if !SegmentBoundaryPrefixMatch(namespacePrefix, routePattern) {
		return fmt.Errorf("route pattern %q is outside namespace prefix %q", routePattern, namespacePrefix)
	}
	return nil
}

func APIMajorFromPath(path string) (int, error) {
	matches := pathMajorPattern.FindStringSubmatch(path)
	if matches == nil {
		return 0, fmt.Errorf("path %q does not start with /v{major}/", path)
	}
	major, err := strconv.Atoi(matches[1])
	if err != nil {
		return 0, fmt.Errorf("path %q has invalid API major: %w", path, err)
	}
	return major, nil
}

func IsForceUpgradeAllowedRoute(routePattern string) bool {
	_, ok := forceUpgradeAllowedRoutes[routePattern]
	return ok
}

func IsKillSwitchAllowedRoute(routePattern string) bool {
	_, ok := killSwitchAllowedRoutes[routePattern]
	return ok
}
