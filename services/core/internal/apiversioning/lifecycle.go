package apiversioning

import (
	"errors"
	"fmt"
	"time"
)

type RouteLifecycleStatus string

const (
	RouteStatusProposed   RouteLifecycleStatus = "proposed"
	RouteStatusActive     RouteLifecycleStatus = "active"
	RouteStatusDeprecated RouteLifecycleStatus = "deprecated"
	RouteStatusSunset     RouteLifecycleStatus = "sunset"
	RouteStatusArchived   RouteLifecycleStatus = "archived"
)

type RouteTransitionEvidence struct {
	NamespaceRowExists           bool
	OpenAPISchemaExists          bool
	AuthIdempotencyClassified    bool
	ContractTestsPassed          bool
	ReplacementRoute             string
	MigrationDocURL              string
	MobileImpactAnalyzed         bool
	DeprecatedAt                 *time.Time
	RollbackReason               string
	DeprecationHeadersRemoved    bool
	TelemetryGatesPassed         bool
	NoBlockingOldClientCohort    bool
	SunsetGateEvidence           SunsetGateEvidence
	ReleaseOwnerApproved         bool
	APIPlatformOwnerApproved     bool
	ControllerRestoredOrAliased  bool
	SunsetAt                     *time.Time
	NoProductionCallersFor30Days bool
	EmergencyExceptionID         string
	IncidentID                   string
	FallbackPlan                 string
	UserImpactNote               string
	SupportNote                  string
	SecuritySREApproved          bool
	PostIncidentReviewDueAt      *time.Time
}

func ValidateRouteLifecycleTransition(from, to RouteLifecycleStatus, evidence RouteTransitionEvidence, now time.Time) error {
	switch {
	case from == RouteStatusProposed && to == RouteStatusActive:
		return requireAll("proposed to active",
			checkEvidence(evidence.NamespaceRowExists, "namespace row"),
			checkEvidence(evidence.OpenAPISchemaExists, "OpenAPI schema"),
			checkEvidence(evidence.AuthIdempotencyClassified, "auth/idempotency classification"),
			checkEvidence(evidence.ContractTestsPassed, "contract tests"),
		)
	case from == RouteStatusActive && to == RouteStatusDeprecated:
		return requireAll("active to deprecated",
			checkEvidence(evidence.ReplacementRoute != "" || evidence.MigrationDocURL != "", "successor route or migration doc"),
			checkEvidence(evidence.MobileImpactAnalyzed, "mobile impact analysis"),
			checkEvidence(evidence.DeprecatedAt != nil, "deprecation date"),
		)
	case from == RouteStatusDeprecated && to == RouteStatusActive:
		return requireAll("deprecated to active",
			checkEvidence(evidence.RollbackReason != "", "rollback reason"),
			checkEvidence(evidence.DeprecationHeadersRemoved, "deprecation headers removed"),
		)
	case from == RouteStatusDeprecated && to == RouteStatusSunset:
		return validateDeprecatedToSunset(evidence, now)
	case from == RouteStatusSunset && to == RouteStatusDeprecated:
		return requireAll("sunset to deprecated",
			checkEvidence(evidence.RollbackReason != "", "rollback reason"),
			checkEvidence(evidence.ControllerRestoredOrAliased, "restored controller or alias"),
		)
	case from == RouteStatusSunset && to == RouteStatusArchived:
		return requireAll("sunset to archived",
			checkEvidence(evidence.SunsetAt != nil, "sunset date"),
			checkEvidence(evidence.SunsetAt != nil && !now.Before(evidence.SunsetAt.AddDate(0, 0, 30)), "30 days after sunset"),
			checkEvidence(evidence.NoProductionCallersFor30Days, "no production callers for 30 days"),
		)
	case from == RouteStatusActive && to == RouteStatusSunset:
		return validateEmergencySunset(evidence, now)
	default:
		return fmt.Errorf("route lifecycle transition %s -> %s is forbidden", from, to)
	}
}

func validateDeprecatedToSunset(evidence RouteTransitionEvidence, now time.Time) error {
	return requireAll("deprecated to sunset",
		checkEvidence(evidence.DeprecatedAt != nil, "deprecation date"),
		checkEvidence(evidence.DeprecatedAt != nil && !now.Before(evidence.DeprecatedAt.AddDate(0, 0, 180)), "180 day deprecation window"),
		checkEvidence(evidence.SunsetGateEvidence.Valid(), "restricted sunset gate evidence"),
		checkEvidence(evidence.ReleaseOwnerApproved, "release owner approval"),
		checkEvidence(evidence.APIPlatformOwnerApproved, "API platform owner approval"),
	)
}

func validateEmergencySunset(evidence RouteTransitionEvidence, now time.Time) error {
	return requireAll("active emergency sunset",
		checkEvidence(evidence.EmergencyExceptionID != "", "emergency exception row"),
		checkEvidence(evidence.IncidentID != "", "incident ID"),
		checkEvidence(evidence.FallbackPlan != "", "fallback plan"),
		checkEvidence(evidence.UserImpactNote != "", "user impact note"),
		checkEvidence(evidence.SecuritySREApproved, "Security/SRE approval"),
		checkEvidence(evidence.APIPlatformOwnerApproved, "API platform owner approval"),
		checkEvidence(evidence.PostIncidentReviewDueAt != nil, "post-incident review due date"),
		checkEvidence(evidence.PostIncidentReviewDueAt != nil && !evidence.PostIncidentReviewDueAt.After(addBusinessDays(now, 5)), "post-incident review within five business days"),
	)
}

func checkEvidence(condition bool, label string) error {
	if condition {
		return nil
	}
	return errors.New(label)
}

func requireAll(transition string, checks ...error) error {
	missing := []string{}
	for _, err := range checks {
		if err != nil {
			missing = append(missing, err.Error())
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("%s missing required evidence: %s", transition, stringsJoin(missing, ", "))
	}
	return nil
}

func addBusinessDays(start time.Time, days int) time.Time {
	current := start
	remaining := days
	for remaining > 0 {
		current = current.AddDate(0, 0, 1)
		weekday := current.Weekday()
		if weekday != time.Saturday && weekday != time.Sunday {
			remaining--
		}
	}
	return current
}

func stringsJoin(values []string, sep string) string {
	if len(values) == 0 {
		return ""
	}
	result := values[0]
	for _, value := range values[1:] {
		result += sep + value
	}
	return result
}
