// Package uploads owns the deterministic V2-029 upload-domain rules.
package uploads

// GuardKey is one exact V2-029 upload guard name.
type GuardKey string

const (
	GuardStockSheetEnabled        GuardKey = "uploads.stock_sheet.enabled"
	GuardFreshProduceSheetEnabled GuardKey = "uploads.fresh_produce_sheet.enabled"
	GuardProductImageEnabled      GuardKey = "uploads.product_image.enabled"
	GuardScanEnforce              GuardKey = "uploads.scan.enforce"
	GuardPublicVariantsEnabled    GuardKey = "uploads.product_image.public_variants.enabled"
	GuardEmergencyPause           GuardKey = "uploads.emergency_pause"
)

// GuardPolicyRow is the persistence-independent input consumed by the guard
// resolver. Database adapters should translate their generated row into this
// small domain type rather than making upload policy depend on a DB package.
type GuardPolicyRow struct {
	Key     GuardKey
	Enabled bool
}

// GuardSnapshotStatus is a bounded diagnostic for the source of an effective
// guard snapshot. It contains no dependency error text or request data.
type GuardSnapshotStatus string

const (
	GuardSnapshotHealthy               GuardSnapshotStatus = "healthy"
	GuardSnapshotUnavailable           GuardSnapshotStatus = "unavailable"
	GuardSnapshotDependencyUnavailable GuardSnapshotStatus = "dependency_unavailable"
	GuardSnapshotMalformed             GuardSnapshotStatus = "malformed"
)

type guardIndex uint8

const (
	guardStockSheetEnabled guardIndex = iota
	guardFreshProduceSheetEnabled
	guardProductImageEnabled
	guardScanEnforce
	guardPublicVariantsEnabled
	guardEmergencyPause
	guardCount
)

type guardDefinition struct {
	key            GuardKey
	defaultEnabled bool
}

// guardDefinitions is the single registry of the six V2-029 guard names and
// compiled defaults. Resolution, enumeration, and accessors all index this
// table so a future additive change cannot silently update only one surface.
var guardDefinitions = [guardCount]guardDefinition{
	guardStockSheetEnabled:        {key: GuardStockSheetEnabled, defaultEnabled: false},
	guardFreshProduceSheetEnabled: {key: GuardFreshProduceSheetEnabled, defaultEnabled: false},
	guardProductImageEnabled:      {key: GuardProductImageEnabled, defaultEnabled: false},
	guardScanEnforce:              {key: GuardScanEnforce, defaultEnabled: true},
	guardPublicVariantsEnabled:    {key: GuardPublicVariantsEnabled, defaultEnabled: false},
	guardEmergencyPause:           {key: GuardEmergencyPause, defaultEnabled: false},
}

// GuardSnapshot is an immutable effective view of all V2-029 guards. Its zero
// value is deliberately fail closed. Callers cannot construct a healthy
// snapshot by setting fields directly; use ResolveGuardSnapshot or
// CompiledGuardDefaults.
type GuardSnapshot struct {
	status GuardSnapshotStatus
	values [guardCount]bool
}

// GuardDecision is the single action-level interpretation of a guard snapshot.
// Foundation invariants are evaluated separately by EvaluatePolicy and cannot
// be manufactured by this result.
type GuardDecision struct {
	Allowed    bool
	GuardKey   GuardKey
	ReasonCode string
}

// GuardKeys returns the exact V2-029 guard keys in stable contract order.
// Every call returns a new slice so callers cannot mutate the registry.
func GuardKeys() []GuardKey {
	keys := make([]GuardKey, len(guardDefinitions))
	for i, definition := range guardDefinitions {
		keys[i] = definition.key
	}
	return keys
}

// CompiledGuardDefaults returns the healthy missing-row behavior declared by
// V2-029. Missing rows are not dependency failures.
func CompiledGuardDefaults() GuardSnapshot {
	snapshot := GuardSnapshot{status: GuardSnapshotHealthy}
	for i, definition := range guardDefinitions {
		snapshot.values[i] = definition.defaultEnabled
	}
	return snapshot
}

// ResolveGuardSnapshot applies authoritative policy rows to the compiled
// defaults. Any read failure, duplicate, non-canonical key, or attempt to
// disable mandatory scan enforcement returns an effective fail-closed
// snapshot: creation, finalize, and public variants remain off, scanning is
// enforced, and emergency pause is effective.
func ResolveGuardSnapshot(rows []GuardPolicyRow, readErr error) GuardSnapshot {
	if readErr != nil {
		return GuardSnapshot{status: GuardSnapshotDependencyUnavailable}
	}

	snapshot := CompiledGuardDefaults()
	var seen [guardCount]bool
	for _, row := range rows {
		index, ok := guardIndexForKey(row.Key)
		if !ok || seen[index] {
			return GuardSnapshot{status: GuardSnapshotMalformed}
		}
		if index == guardScanEnforce && !row.Enabled {
			return GuardSnapshot{status: GuardSnapshotMalformed}
		}
		seen[index] = true
		snapshot.values[index] = row.Enabled
	}
	return snapshot
}

// Status reports whether this snapshot came from a healthy read or a bounded
// fail-closed path. The zero value reports unavailable.
func (s GuardSnapshot) Status() GuardSnapshotStatus {
	if s.status == "" {
		return GuardSnapshotUnavailable
	}
	return s.status
}

// Healthy reports whether rows were read and validated successfully. A
// healthy snapshot may contain no persisted rows because missing rows use the
// compiled defaults.
func (s GuardSnapshot) Healthy() bool {
	return s.Status() == GuardSnapshotHealthy
}

// StockSheetCreateEnabled reports the complete stock-sheet create decision.
// Emergency pause blocks new create work even when the kind guard is enabled.
func (s GuardSnapshot) StockSheetCreateEnabled() bool {
	return s.Healthy() && !s.EmergencyPaused() && s.values[guardStockSheetEnabled]
}

func (s GuardSnapshot) FreshProduceSheetCreateEnabled() bool {
	return s.Healthy() && !s.EmergencyPaused() && s.values[guardFreshProduceSheetEnabled]
}

// ProductImageCreateEnabled reports the complete product-image create
// decision. Emergency pause blocks new create work even when the kind guard is
// enabled.
func (s GuardSnapshot) ProductImageCreateEnabled() bool {
	return s.Healthy() && !s.EmergencyPaused() && s.values[guardProductImageEnabled]
}

// FinalizeEnabled reports whether new finalize work may start. Finalize has no
// independent persisted bit; only a healthy snapshot without emergency pause
// permits it.
func (s GuardSnapshot) FinalizeEnabled() bool {
	return s.Healthy() && !s.EmergencyPaused()
}

// ProcessingToReadyEnabled reports whether a claimed sheet worker may commit
// its final ready transition. A disabled or unreadable guard snapshot keeps
// the upload recoverable instead of allowing a fail-open ready result.
func (s GuardSnapshot) ProcessingToReadyEnabled() bool {
	return s.Healthy() && !s.EmergencyPaused()
}

// ScanEnforced returns the effective scanner-enforcement guard. It is always
// true for unavailable or malformed snapshots.
func (s GuardSnapshot) ScanEnforced() bool {
	return !s.Healthy() || s.values[guardScanEnforce]
}

// PublicVariantsEnabled returns the public-image-variant recovery decision.
// Emergency pause intentionally does not mask it: product-image recovery
// remains owned by this guard, while sheet ready transitions use the separate
// processing-to-ready decision.
func (s GuardSnapshot) PublicVariantsEnabled() bool {
	return s.Healthy() && s.values[guardPublicVariantsEnabled]
}

// EmergencyPaused returns the effective mutation pause. It is always true for
// unavailable or malformed snapshots.
func (s GuardSnapshot) EmergencyPaused() bool {
	if !s.Healthy() {
		return true
	}
	return s.values[guardEmergencyPause]
}

// EvaluateGuard centralizes the guard-to-action mapping used by handlers and
// workers. Emergency pause intentionally does not block metadata, recovery, or
// the existing product-image public-variant recovery path.
func EvaluateGuard(action PolicyAction, kind UploadKind, snapshot GuardSnapshot) GuardDecision {
	switch action {
	case PolicyCreate:
		switch kind {
		case KindStockSheet:
			if snapshot.StockSheetCreateEnabled() {
				return GuardDecision{Allowed: true}
			}
			return GuardDecision{GuardKey: GuardStockSheetEnabled, ReasonCode: createGuardReason(snapshot)}
		case KindFreshProduceSheet:
			if snapshot.FreshProduceSheetCreateEnabled() {
				return GuardDecision{Allowed: true}
			}
			return GuardDecision{GuardKey: GuardFreshProduceSheetEnabled, ReasonCode: createGuardReason(snapshot)}
		case KindProductImage:
			if snapshot.ProductImageCreateEnabled() {
				return GuardDecision{Allowed: true}
			}
			return GuardDecision{GuardKey: GuardProductImageEnabled, ReasonCode: createGuardReason(snapshot)}
		default:
			return GuardDecision{ReasonCode: "unsupported_kind"}
		}
	case PolicyFinalize:
		if snapshot.FinalizeEnabled() {
			return GuardDecision{Allowed: true}
		}
		return GuardDecision{GuardKey: GuardEmergencyPause, ReasonCode: createGuardReason(snapshot)}
	case PolicyProcessingToReady:
		if !isSheetKind(kind) {
			return GuardDecision{ReasonCode: "unsupported_kind"}
		}
		if snapshot.ProcessingToReadyEnabled() {
			return GuardDecision{Allowed: true}
		}
		return GuardDecision{GuardKey: GuardEmergencyPause, ReasonCode: createGuardReason(snapshot)}
	case PolicyPublicVariant:
		if snapshot.PublicVariantsEnabled() {
			return GuardDecision{Allowed: true}
		}
		return GuardDecision{GuardKey: GuardPublicVariantsEnabled, ReasonCode: guardSnapshotReason(snapshot, "public_variants_disabled")}
	case PolicyMetadataRead, PolicyRecovery, PolicyCancel:
		return GuardDecision{Allowed: true}
	default:
		return GuardDecision{ReasonCode: "unknown_guard_action"}
	}
}

func createGuardReason(snapshot GuardSnapshot) string {
	if snapshot.EmergencyPaused() {
		return guardSnapshotReason(snapshot, "emergency_pause")
	}
	return guardSnapshotReason(snapshot, "kind_disabled")
}

func guardSnapshotReason(snapshot GuardSnapshot, healthyReason string) string {
	if snapshot.Healthy() {
		return healthyReason
	}
	return "guard_snapshot_" + string(snapshot.Status())
}

func guardIndexForKey(key GuardKey) (guardIndex, bool) {
	for index, definition := range guardDefinitions {
		if definition.key == key {
			return guardIndex(index), true
		}
	}
	return 0, false
}
