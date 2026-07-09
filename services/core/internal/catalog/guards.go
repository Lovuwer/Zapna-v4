package catalog

type GuardName string
type GuardedAction string

const (
	GuardPublishedReadsEnabled     GuardName = "catalog.published_reads.enabled"
	GuardPublishApplyEnabled       GuardName = "catalog.publish_apply.enabled"
	GuardOrderingEnabled           GuardName = "catalog.ordering.enabled"
	GuardOperatorVisibilityEnabled GuardName = "catalog.operator_visibility.enabled"
	GuardEmergencyPauseNewOrders   GuardName = "catalog.emergency_pause_new_orders"
)

const (
	GuardedActionPublishedRead           GuardedAction = "published_read"
	GuardedActionPublishApply            GuardedAction = "publish_apply"
	GuardedActionCheckoutSnapshot        GuardedAction = "checkout_snapshot"
	GuardedActionOperatorVisibility      GuardedAction = "operator_visibility"
	GuardedActionExistingOrderVisibility GuardedAction = "existing_order_visibility"
)

type CatalogGuardSnapshot struct {
	SnapshotAvailable          bool
	PublishedReadsEnabled      bool
	PublishApplyEnabled        bool
	OrderingEnabled            bool
	OperatorVisibilityEnabled  bool
	EmergencyPauseNewOrders    bool
	SecurityBoundaryInvariant  bool
	CheckoutRevalidationNeeded bool
}

type GuardDecision struct {
	Allowed     bool
	GuardName   GuardName
	ProblemCode ProblemCode
	ReasonCode  string
}

func GuardNames() []GuardName {
	return []GuardName{
		GuardPublishedReadsEnabled,
		GuardPublishApplyEnabled,
		GuardOrderingEnabled,
		GuardOperatorVisibilityEnabled,
		GuardEmergencyPauseNewOrders,
	}
}

func DefaultCatalogGuardSnapshot() CatalogGuardSnapshot {
	return CatalogGuardSnapshot{}
}

func (snapshot CatalogGuardSnapshot) AllRouteGuardsDisabled() bool {
	return !snapshot.PublishedReadsEnabled &&
		!snapshot.PublishApplyEnabled &&
		!snapshot.OrderingEnabled &&
		!snapshot.OperatorVisibilityEnabled &&
		!snapshot.EmergencyPauseNewOrders
}

func EvaluateGuard(action GuardedAction, snapshot CatalogGuardSnapshot) GuardDecision {
	if action == GuardedActionExistingOrderVisibility {
		if !snapshot.SnapshotAvailable {
			return guardBlocked(GuardPublishedReadsEnabled, "guard_snapshot_unavailable")
		}
		if !snapshot.SecurityBoundaryInvariant {
			return guardBlocked(GuardPublishedReadsEnabled, "security_boundary_invariant_failed")
		}
		return GuardDecision{Allowed: true}
	}

	guard, enabled := routeGuard(action, snapshot)
	if !enabled {
		return guardBlocked(guard, "guard_disabled")
	}
	if !snapshot.SnapshotAvailable {
		return guardBlocked(guard, "guard_snapshot_unavailable")
	}
	if !snapshot.SecurityBoundaryInvariant {
		return guardBlocked(guard, "security_boundary_invariant_failed")
	}
	if action == GuardedActionCheckoutSnapshot {
		if !snapshot.CheckoutRevalidationNeeded {
			return guardBlocked(guard, "checkout_revalidation_required")
		}
		if snapshot.EmergencyPauseNewOrders {
			return guardBlocked(GuardEmergencyPauseNewOrders, "emergency_pause_new_orders")
		}
	}
	return GuardDecision{Allowed: true}
}

func routeGuard(action GuardedAction, snapshot CatalogGuardSnapshot) (GuardName, bool) {
	switch action {
	case GuardedActionPublishedRead:
		return GuardPublishedReadsEnabled, snapshot.PublishedReadsEnabled
	case GuardedActionPublishApply:
		return GuardPublishApplyEnabled, snapshot.PublishApplyEnabled
	case GuardedActionCheckoutSnapshot:
		return GuardOrderingEnabled, snapshot.OrderingEnabled
	case GuardedActionOperatorVisibility:
		return GuardOperatorVisibilityEnabled, snapshot.OperatorVisibilityEnabled
	default:
		return GuardName(action), false
	}
}

func guardBlocked(guard GuardName, reason string) GuardDecision {
	return GuardDecision{
		Allowed:     false,
		GuardName:   guard,
		ProblemCode: ProblemFeatureDisabled,
		ReasonCode:  reason,
	}
}
