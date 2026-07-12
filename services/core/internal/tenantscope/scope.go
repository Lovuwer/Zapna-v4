// Package tenantscope owns exact tenant/store/outlet scope comparison shared by
// domain policy and authorization. It deliberately has no database or HTTP
// dependencies, so callers cannot substitute client scope for loaded scope.
package tenantscope

import "strings"

// Scope is the minimum complete operational lineage for Phase 1 records.
type Scope struct {
	TenantID string
	StoreID  string
	OutletID string
}

// Complete reports whether every operational scope component is present.
func (scope Scope) Complete() bool {
	return componentComplete(scope.TenantID) &&
		componentComplete(scope.StoreID) &&
		componentComplete(scope.OutletID)
}

// Matches requires two complete, byte-for-byte identical scopes. Callers must
// normalize identifiers at their authoritative input boundary; this method
// never trims or otherwise turns ambiguous input into authority.
func (scope Scope) Matches(other Scope) bool {
	return scope.Complete() && other.Complete() &&
		scope.TenantID == other.TenantID &&
		scope.StoreID == other.StoreID &&
		scope.OutletID == other.OutletID
}

func componentComplete(value string) bool {
	trimmed := strings.TrimSpace(value)
	return trimmed != "" && trimmed == value
}
