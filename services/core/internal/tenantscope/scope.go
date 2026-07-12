// Package tenantscope owns exact tenant/store/outlet scope comparison shared by
// domain policy and authorization. It deliberately has no database or HTTP
// dependencies, so callers cannot substitute client scope for loaded scope.
package tenantscope

import (
	"strings"

	"github.com/google/uuid"
)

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

// CanonicalUUIDs reports whether the complete operational lineage uses the
// canonical UUID identity shape required by PostgreSQL-backed tenant data.
// Callers at configuration boundaries should use this stricter predicate so a
// syntactically complete but unusable scope cannot enter runtime authority.
func (scope Scope) CanonicalUUIDs() bool {
	if !scope.Complete() {
		return false
	}
	for _, value := range []string{scope.TenantID, scope.StoreID, scope.OutletID} {
		parsed, err := uuid.Parse(value)
		if err != nil || parsed == uuid.Nil || parsed.String() != value {
			return false
		}
	}
	return true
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
