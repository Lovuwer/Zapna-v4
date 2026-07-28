package uploadrollback

import (
	"context"
	"regexp"
	"time"
)

const SchemaVersion = "v2-029.rollback-drill.v1"

var stackProofPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

func ValidStackRunProofSHA256(value string) bool {
	return stackProofPattern.MatchString(value)
}

var orderedRuleIDs = [...]string{
	"rollback.create_blocked",
	"rollback.finalize_blocked",
	"rollback.readiness_preserved",
	"rollback.fresh_create_blocked",
	"rollback.fresh_finalize_blocked",
	"rollback.fresh_processing_blocked",
	"rollback.fresh_readiness_preserved",
	"rollback.quarantine_preserved",
	"rollback.audit_idempotency_preserved",
	"rollback.worker_recovery_preserved",
	"rollback.published_catalog_checkout_state_unchanged",
	"rollback.guard_state_restored",
}

type Check struct {
	RuleID string `json:"rule_id"`
	OK     bool   `json:"ok"`
}

type Report struct {
	SchemaVersion       string    `json:"schema_version"`
	OK                  bool      `json:"ok"`
	FailedRuleIDs       []string  `json:"failed_rule_ids"`
	StackRunProofSHA256 string    `json:"stack_run_proof_sha256"`
	StartedAt           time.Time `json:"started_at"`
	FinishedAt          time.Time `json:"finished_at"`
	Checks              []Check   `json:"checks"`
}

type GuardState any
type PreservationState any

// Executor isolates the production database/provider implementation from the
// fail-closed drill orchestration. Implementations must keep GuardState and
// PreservationState opaque: neither is serialized into the evidence report.
type Executor interface {
	SnapshotGuards(context.Context) (GuardState, error)
	PrepareSentinels(context.Context) error
	SnapshotPreservation(context.Context) (PreservationState, error)
	SetRollbackGuards(context.Context) error
	CreateBlocked(context.Context) (bool, error)
	FinalizeBlocked(context.Context) (bool, error)
	ReadinessPreservedAndPublicVariantDenied(context.Context) (bool, error)
	FreshCreateBlocked(context.Context) (bool, error)
	FreshFinalizeBlocked(context.Context) (bool, error)
	FreshReadinessPreserved(context.Context) (bool, error)
	ComparePreservation(context.Context, PreservationState) (PreservationResult, error)
	RestoreGuards(context.Context, GuardState) error
	GuardsRestored(context.Context, GuardState) (bool, error)
	RecoverWorkerAfterGuardRestore(context.Context) (bool, error)
}

type PreservationResult struct {
	QuarantinePreserved             bool
	AuditIdempotencyPreserved       bool
	WorkerBlockedUnderRollback      bool
	FreshWorkerBlockedUnderRollback bool
	PublishedCatalogUnchanged       bool
}

func Run(ctx context.Context, stackRunProofSHA256 string, executor Executor, now func() time.Time) (report Report) {
	return runWithCleanupTimeout(ctx, stackRunProofSHA256, executor, now, 2*time.Minute)
}

func runWithCleanupTimeout(
	ctx context.Context,
	stackRunProofSHA256 string,
	executor Executor,
	now func() time.Time,
	cleanupTimeout time.Duration,
) (report Report) {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	report = newReport(stackRunProofSHA256, evidenceTime(now()))
	if ctx == nil || executor == nil || cleanupTimeout <= 0 || !ValidStackRunProofSHA256(stackRunProofSHA256) {
		report.FinishedAt = evidenceTime(now())
		finishReport(&report)
		return report
	}

	originalGuards, err := executor.SnapshotGuards(ctx)
	if err != nil {
		report.FinishedAt = evidenceTime(now())
		finishReport(&report)
		return report
	}

	workerBlockedUnderRollback := false
	var recoveryGuards GuardState
	recoveryGuardsCaptured := false
	defer func() {
		cleanupParent := context.WithoutCancel(ctx)
		workerRecovered := false
		recoveryGuardsRestored := false
		if recoveryGuardsCaptured && workerBlockedUnderRollback {
			restoreContext, cancelRestore := context.WithTimeout(cleanupParent, cleanupTimeout)
			recoveryGuardsRestored = executor.RestoreGuards(restoreContext, recoveryGuards) == nil
			cancelRestore()
		}
		if recoveryGuardsRestored {
			verifyContext, cancelVerify := context.WithTimeout(cleanupParent, cleanupTimeout)
			recoveryGuardsRestored, err = executor.GuardsRestored(verifyContext, recoveryGuards)
			cancelVerify()
			recoveryGuardsRestored = err == nil && recoveryGuardsRestored
		}
		if recoveryGuardsRestored {
			recoveryContext, cancelRecovery := context.WithTimeout(cleanupParent, cleanupTimeout)
			workerRecovered, err = executor.RecoverWorkerAfterGuardRestore(recoveryContext)
			cancelRecovery()
			workerRecovered = err == nil && workerRecovered
		}

		operatorRestoreContext, cancelOperatorRestore := context.WithTimeout(cleanupParent, cleanupTimeout)
		operatorGuardsRestored := executor.RestoreGuards(operatorRestoreContext, originalGuards) == nil
		cancelOperatorRestore()
		if operatorGuardsRestored {
			operatorVerifyContext, cancelOperatorVerify := context.WithTimeout(cleanupParent, cleanupTimeout)
			operatorGuardsRestored, err = executor.GuardsRestored(operatorVerifyContext, originalGuards)
			cancelOperatorVerify()
			operatorGuardsRestored = err == nil && operatorGuardsRestored
		}
		workerRecovered = recoveryGuardsRestored && workerRecovered && operatorGuardsRestored
		setCheck(&report, "rollback.worker_recovery_preserved", workerRecovered)
		setCheck(&report, "rollback.guard_state_restored", operatorGuardsRestored)
		report.FinishedAt = evidenceTime(now())
		finishReport(&report)
	}()

	if err := executor.PrepareSentinels(ctx); err != nil {
		return report
	}
	recoveryGuards, err = executor.SnapshotGuards(ctx)
	if err != nil {
		return report
	}
	recoveryGuardsCaptured = true
	before, err := executor.SnapshotPreservation(ctx)
	if err != nil {
		return report
	}
	if err := executor.SetRollbackGuards(ctx); err != nil {
		return report
	}

	createBlocked, createErr := executor.CreateBlocked(ctx)
	setCheck(&report, "rollback.create_blocked", createErr == nil && createBlocked)
	finalizeBlocked, finalizeErr := executor.FinalizeBlocked(ctx)
	setCheck(&report, "rollback.finalize_blocked", finalizeErr == nil && finalizeBlocked)
	readinessPreserved, readinessErr := executor.ReadinessPreservedAndPublicVariantDenied(ctx)
	setCheck(&report, "rollback.readiness_preserved", readinessErr == nil && readinessPreserved)
	freshCreateBlocked, freshCreateErr := executor.FreshCreateBlocked(ctx)
	setCheck(&report, "rollback.fresh_create_blocked", freshCreateErr == nil && freshCreateBlocked)
	freshFinalizeBlocked, freshFinalizeErr := executor.FreshFinalizeBlocked(ctx)
	setCheck(&report, "rollback.fresh_finalize_blocked", freshFinalizeErr == nil && freshFinalizeBlocked)
	freshReadinessPreserved, freshReadinessErr := executor.FreshReadinessPreserved(ctx)
	setCheck(&report, "rollback.fresh_readiness_preserved", freshReadinessErr == nil && freshReadinessPreserved)

	preserved, preserveErr := executor.ComparePreservation(ctx, before)
	if preserveErr == nil {
		setCheck(&report, "rollback.quarantine_preserved", preserved.QuarantinePreserved)
		setCheck(&report, "rollback.audit_idempotency_preserved", preserved.AuditIdempotencyPreserved)
		setCheck(&report, "rollback.fresh_processing_blocked", preserved.FreshWorkerBlockedUnderRollback)
		workerBlockedUnderRollback = preserved.WorkerBlockedUnderRollback ||
			preserved.FreshWorkerBlockedUnderRollback
		setCheck(&report, "rollback.published_catalog_checkout_state_unchanged", preserved.PublishedCatalogUnchanged)
	}
	return report
}

func evidenceTime(value time.Time) time.Time {
	return value.UTC().Truncate(time.Millisecond)
}

func newReport(stackRunProofSHA256 string, startedAt time.Time) Report {
	checks := make([]Check, 0, len(orderedRuleIDs))
	for _, ruleID := range orderedRuleIDs {
		checks = append(checks, Check{RuleID: ruleID})
	}
	return Report{
		SchemaVersion:       SchemaVersion,
		FailedRuleIDs:       []string{},
		StackRunProofSHA256: stackRunProofSHA256,
		StartedAt:           startedAt,
		Checks:              checks,
	}
}

func setCheck(report *Report, ruleID string, ok bool) {
	for index := range report.Checks {
		if report.Checks[index].RuleID == ruleID {
			report.Checks[index].OK = ok
			return
		}
	}
}

func finishReport(report *Report) {
	report.OK = true
	report.FailedRuleIDs = report.FailedRuleIDs[:0]
	for _, check := range report.Checks {
		if !check.OK {
			report.OK = false
			report.FailedRuleIDs = append(report.FailedRuleIDs, check.RuleID)
		}
	}
}
