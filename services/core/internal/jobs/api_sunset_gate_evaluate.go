package jobs

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/zapna/core/internal/apiversioning"
)

type SunsetGateCandidate struct {
	RouteVersionID    string
	RoutePattern      string
	Method            string
	AffectedSurfaces  []apiversioning.SunsetGateSurface
	ReleaseApproved   bool
	PlatformApproved  bool
	DashboardQueryIDs []string
	SourceEvidenceIDs []string
}

type SunsetGateEvidencePersistence struct {
	RouteVersionID string
	EvidenceID     string
	Evidence       apiversioning.SunsetGateEvidence
	Payload        map[string]any
	Result         apiversioning.SunsetGateResult
}

type SunsetGateEvaluateRunResult struct {
	WindowStart       time.Time
	WindowEnd         time.Time
	IdempotencyKey    string
	EvaluatedRoutes   int
	PersistedEvidence int
	AllPassed         bool
}

type SunsetGateEvaluateStore interface {
	ListSunsetGateCandidates(context.Context) ([]SunsetGateCandidate, error)
	ReadSunsetGateObservationWindows(context.Context, SunsetGateCandidate, time.Time, time.Time) ([]apiversioning.CompatibilityObservationWindow, error)
	PersistSunsetGateEvidence(context.Context, SunsetGateEvidencePersistence) error
	RecordSunsetGateEvaluateAudit(context.Context, string, SunsetGateEvaluateRunResult) error
}

type SunsetGateEvaluateJob struct {
	Store SunsetGateEvaluateStore
	Now   func() time.Time
}

func (j SunsetGateEvaluateJob) Run(ctx context.Context) (SunsetGateEvaluateRunResult, error) {
	if j.Store == nil {
		return SunsetGateEvaluateRunResult{}, errors.New("sunset gate evaluate store is required")
	}
	now := j.now()
	windowEnd := now.Truncate(24 * time.Hour)
	readWindowStart := windowEnd.AddDate(0, 0, -28)
	result := SunsetGateEvaluateRunResult{
		WindowStart:    readWindowStart,
		WindowEnd:      windowEnd,
		IdempotencyKey: fmt.Sprintf("api_sunset_gate_evaluate/%s/deprecated-routes", windowEnd.Format(time.RFC3339)),
		AllPassed:      true,
	}
	candidates, err := j.Store.ListSunsetGateCandidates(ctx)
	if err != nil {
		return SunsetGateEvaluateRunResult{}, err
	}
	for _, candidate := range candidates {
		windows, err := j.Store.ReadSunsetGateObservationWindows(ctx, candidate, readWindowStart, windowEnd)
		if err != nil {
			return SunsetGateEvaluateRunResult{}, err
		}
		observations := apiversioning.BuildSunsetGateObservationsFromCompatibilityWindows(apiversioning.SunsetGateObservationBuildInput{
			Now:              now,
			RoutePattern:     candidate.RoutePattern,
			Method:           candidate.Method,
			AffectedSurfaces: candidate.AffectedSurfaces,
			Windows:          windows,
		})
		evaluation := apiversioning.EvaluateSunsetGate(apiversioning.SunsetGateInput{
			Now:                   now,
			RoutePattern:          candidate.RoutePattern,
			Method:                candidate.Method,
			AffectedSurfaces:      candidate.AffectedSurfaces,
			Observations:          observations,
			ReleaseOwnerApproved:  candidate.ReleaseApproved,
			APIPlatformApproved:   candidate.PlatformApproved,
			MobileImpactMatrixSet: len(candidate.AffectedSurfaces) > 0,
			DashboardQueryIDs:     candidate.dashboardQueryIDs(),
			EvidenceIDs:           candidate.sourceEvidenceIDs(),
		})
		evidenceID := candidate.evidenceID(windowEnd)
		evidence := apiversioning.SunsetGateEvidenceFromResult(evaluation, evidenceID)
		if err := j.Store.PersistSunsetGateEvidence(ctx, SunsetGateEvidencePersistence{
			RouteVersionID: candidate.RouteVersionID,
			EvidenceID:     evidenceID,
			Evidence:       evidence,
			Payload:        apiversioning.SunsetGateEvidencePayload(evidenceID, evaluation),
			Result:         evaluation,
		}); err != nil {
			return SunsetGateEvaluateRunResult{}, err
		}
		result.EvaluatedRoutes++
		result.PersistedEvidence++
		if !evaluation.Pass {
			result.AllPassed = false
		}
	}
	if err := j.Store.RecordSunsetGateEvaluateAudit(ctx, "api.sunset_gate_evaluate", result); err != nil {
		return SunsetGateEvaluateRunResult{}, err
	}
	return result, nil
}

func (j SunsetGateEvaluateJob) now() time.Time {
	if j.Now != nil {
		return j.Now().UTC()
	}
	return time.Now().UTC()
}

func (c SunsetGateCandidate) evidenceID(windowEnd time.Time) string {
	routeID := strings.TrimSpace(c.RouteVersionID)
	if routeID == "" {
		routeID = strings.Trim(strings.ReplaceAll(c.RoutePattern, "/", "-"), "-")
	}
	return fmt.Sprintf("sunset-gate-%s-%s", routeID, windowEnd.Format("20060102"))
}

func (c SunsetGateCandidate) dashboardQueryIDs() []string {
	if len(c.DashboardQueryIDs) > 0 {
		return append([]string(nil), c.DashboardQueryIDs...)
	}
	return []string{
		"dash-compatible-install-share-v2-050",
		"dash-unsupported-client-request-share-v2-050",
	}
}

func (c SunsetGateCandidate) sourceEvidenceIDs() []string {
	if len(c.SourceEvidenceIDs) > 0 {
		return append([]string(nil), c.SourceEvidenceIDs...)
	}
	return []string{"restricted-hll-gate-evaluator-v2-050"}
}
