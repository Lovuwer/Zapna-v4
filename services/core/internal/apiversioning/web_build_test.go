package apiversioning

import (
	"testing"
	"time"
)

func TestWebBuildPolicyAllowsKnownSurfacesAndDetectsStaleBuilds(t *testing.T) {
	deployedAt := time.Date(2026, 6, 28, 12, 0, 0, 0, time.UTC)
	policy := WebBuildPolicy{
		Surface:        WebSurfaceOperator,
		CurrentBuildID: "operator-20260628.1",
		DeployedAt:     deployedAt,
		StaleAfter:     60 * time.Minute,
	}

	fresh, err := EvaluateWebBuild(policy, "operator-previous", deployedAt.Add(30*time.Minute))
	if err != nil {
		t.Fatalf("EvaluateWebBuild returned error: %v", err)
	}
	if fresh.Stale {
		t.Fatalf("old build should remain compatible for 60 minutes: %#v", fresh)
	}
	if fresh.RefreshRequired {
		t.Fatalf("refresh should not be required during compatibility window")
	}
	if fresh.StaleAfterSeconds != 3600 {
		t.Fatalf("stale threshold seconds = %d, want 3600", fresh.StaleAfterSeconds)
	}

	stale, err := EvaluateWebBuild(policy, "operator-previous", deployedAt.Add(61*time.Minute))
	if err != nil {
		t.Fatalf("EvaluateWebBuild returned error: %v", err)
	}
	if !stale.Stale || !stale.RefreshRequired {
		t.Fatalf("old build should be stale after threshold: %#v", stale)
	}
	if stale.ProblemCode != "web.build_stale" {
		t.Fatalf("problem code = %q", stale.ProblemCode)
	}
}

func TestWebBuildRejectsUnknownSurfaceAndDoesNotUseMobileDecisions(t *testing.T) {
	_, err := EvaluateWebBuild(WebBuildPolicy{Surface: "driver", CurrentBuildID: "x", DeployedAt: time.Now(), StaleAfter: time.Hour}, "", time.Now())
	if err == nil {
		t.Fatalf("EvaluateWebBuild accepted unknown surface")
	}

	result, err := EvaluateWebBuild(WebBuildPolicy{
		Surface:        WebSurfaceCustomerWeb,
		CurrentBuildID: "customer-web-20260628.1",
		DeployedAt:     time.Date(2026, 6, 28, 12, 0, 0, 0, time.UTC),
		StaleAfter:     time.Hour,
	}, "customer-web-20260628.1", time.Date(2026, 6, 28, 13, 30, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("EvaluateWebBuild returned error: %v", err)
	}
	if result.MobileDecisionApplied {
		t.Fatalf("web build skew must not use mobile force-upgrade decisions")
	}
}
