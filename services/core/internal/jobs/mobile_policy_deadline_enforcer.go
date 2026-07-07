package jobs

import (
	"context"
	"errors"
	"time"
)

type MobilePolicyDeadline struct {
	PolicyID        string
	App             string
	Platform        string
	GraceDeadlineAt time.Time
}

type MobilePolicyDeadlineSignal struct {
	PolicyID string
	App      string
	Platform string
	Signal   string
}

type MobilePolicyDeadlineEnforcerJob struct {
	Store MobilePolicyDeadlineStore
	Now   func() time.Time
}

type MobilePolicyDeadlineStore interface {
	ListMobilePolicyDeadlines(context.Context) ([]MobilePolicyDeadline, error)
	EmitMobilePolicyDeadlineSignal(context.Context, MobilePolicyDeadlineSignal) error
	RecordMobilePolicyDeadlineAudit(context.Context, string, MobilePolicyDeadlineRunResult) error
}

type MobilePolicyDeadlineRunResult struct {
	WindowStart    time.Time
	IdempotencyKey string
	EmittedSignals int
	Signals        []MobilePolicyDeadlineSignal
}

func (j MobilePolicyDeadlineEnforcerJob) Signals(deadlines []MobilePolicyDeadline) []MobilePolicyDeadlineSignal {
	now := time.Now().UTC()
	if j.Now != nil {
		now = j.Now().UTC()
	}
	signals := []MobilePolicyDeadlineSignal{}
	for _, deadline := range deadlines {
		signal := ""
		switch {
		case !deadline.GraceDeadlineAt.After(now):
			signal = "force_upgrade_ready"
		case deadline.GraceDeadlineAt.Sub(now) <= 72*time.Hour:
			signal = "due_soon"
		default:
			continue
		}
		signals = append(signals, MobilePolicyDeadlineSignal{
			PolicyID: deadline.PolicyID,
			App:      deadline.App,
			Platform: deadline.Platform,
			Signal:   signal,
		})
	}
	return signals
}

func (j MobilePolicyDeadlineEnforcerJob) Run(ctx context.Context) (MobilePolicyDeadlineRunResult, error) {
	if j.Store == nil {
		return MobilePolicyDeadlineRunResult{}, errors.New("mobile policy deadline store is required")
	}
	deadlines, err := j.Store.ListMobilePolicyDeadlines(ctx)
	if err != nil {
		return MobilePolicyDeadlineRunResult{}, err
	}
	signals := j.Signals(deadlines)
	for _, signal := range signals {
		if err := j.Store.EmitMobilePolicyDeadlineSignal(ctx, signal); err != nil {
			return MobilePolicyDeadlineRunResult{}, err
		}
	}
	windowStart := scheduledJobWindowStart(j.now())
	result := MobilePolicyDeadlineRunResult{
		WindowStart:    windowStart,
		IdempotencyKey: scheduledJobIdempotencyKey("mobile_policy_deadline_enforcer", windowStart, "mobile-policies"),
		EmittedSignals: len(signals),
		Signals:        signals,
	}
	if err := j.Store.RecordMobilePolicyDeadlineAudit(ctx, "api.mobile_policy_deadline_enforcer", result); err != nil {
		return MobilePolicyDeadlineRunResult{}, err
	}
	return result, nil
}

func (j MobilePolicyDeadlineEnforcerJob) now() time.Time {
	if j.Now != nil {
		return j.Now().UTC()
	}
	return time.Now().UTC()
}
