package apiversioning

import (
	"fmt"
	"strings"
	"time"
)

const (
	WebSurfaceCustomerWeb = "customer-web"
	WebSurfaceOperator    = "operator"
	WebSurfaceOwner       = "owner"
	WebSurfaceAdmin       = "admin"
)

type WebBuildPolicy struct {
	Surface        string
	CurrentBuildID string
	DeployedAt     time.Time
	StaleAfter     time.Duration
}

type WebBuildDecision struct {
	Surface               string `json:"surface"`
	CurrentBuildID        string `json:"current_build_id"`
	RequestBuildID        string `json:"request_build_id"`
	StaleAfterSeconds     int64  `json:"stale_after_seconds"`
	Stale                 bool   `json:"stale"`
	RefreshRequired       bool   `json:"refresh_required"`
	ProblemCode           string `json:"problem_code,omitempty"`
	MobileDecisionApplied bool   `json:"mobile_decision_applied"`
}

func EvaluateWebBuild(policy WebBuildPolicy, requestBuildID string, now time.Time) (WebBuildDecision, error) {
	policy.Surface = strings.TrimSpace(policy.Surface)
	if !validWebSurface(policy.Surface) {
		return WebBuildDecision{}, fmt.Errorf("unknown web surface %q", policy.Surface)
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if policy.StaleAfter <= 0 {
		policy.StaleAfter = time.Hour
	}

	result := WebBuildDecision{
		Surface:           policy.Surface,
		CurrentBuildID:    policy.CurrentBuildID,
		RequestBuildID:    strings.TrimSpace(requestBuildID),
		StaleAfterSeconds: int64(policy.StaleAfter / time.Second),
	}
	if result.RequestBuildID == "" || result.RequestBuildID == policy.CurrentBuildID {
		return result, nil
	}
	if !policy.DeployedAt.IsZero() && now.Sub(policy.DeployedAt) > policy.StaleAfter {
		result.Stale = true
		result.RefreshRequired = true
		result.ProblemCode = "web.build_stale"
	}
	return result, nil
}

func DefaultWebBuildPolicy(surface string) WebBuildPolicy {
	return WebBuildPolicy{
		Surface:        surface,
		CurrentBuildID: "unknown",
		DeployedAt:     time.Now().UTC(),
		StaleAfter:     time.Hour,
	}
}

func validWebSurface(surface string) bool {
	switch surface {
	case WebSurfaceCustomerWeb, WebSurfaceOperator, WebSurfaceOwner, WebSurfaceAdmin:
		return true
	default:
		return false
	}
}
