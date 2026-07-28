package uploadrollback

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestRunUsesExactReportSchemaAndRestoresBothGuardBaselines(t *testing.T) {
	executor := newFakeExecutor()
	now := func() time.Time { return time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC) }
	report := Run(context.Background(), strings.Repeat("a", 64), executor, now)

	wantRules := orderedRuleIDs[:]
	gotRules := make([]string, 0, len(report.Checks))
	for _, check := range report.Checks {
		gotRules = append(gotRules, check.RuleID)
	}
	if !reflect.DeepEqual(gotRules, wantRules) {
		t.Fatalf("checks = %v, want %v", gotRules, wantRules)
	}
	if report.SchemaVersion != SchemaVersion || !report.OK || len(report.FailedRuleIDs) != 0 {
		t.Fatalf("unexpected report: %#v", report)
	}
	if !reflect.DeepEqual(executor.restoreOrder, []string{"recovery", "operator"}) {
		t.Fatalf("restore order = %v, want recovery then operator", executor.restoreOrder)
	}
	if executor.activeGuard != "operator" {
		t.Fatalf("final guard = %q, want exact operator snapshot", executor.activeGuard)
	}
}

func TestRunRestoresOperatorGuardsAfterActionFailure(t *testing.T) {
	executor := newFakeExecutor()
	executor.createErr = errors.New("provider unavailable")
	report := Run(context.Background(), strings.Repeat("a", 64), executor, time.Now)

	if !reflect.DeepEqual(executor.restoreOrder, []string{"recovery", "operator"}) {
		t.Fatalf("restore order = %v", executor.restoreOrder)
	}
	if executor.activeGuard != "operator" {
		t.Fatalf("final guard = %q", executor.activeGuard)
	}
	if report.OK || report.Checks[0].OK || !report.Checks[len(report.Checks)-1].OK {
		t.Fatalf("unexpected report: %#v", report)
	}
}

func TestRunFailsClosedWhenOperatorGuardRestoreFails(t *testing.T) {
	executor := newFakeExecutor()
	executor.restoreErrs["operator"] = errors.New("operator restore failed")
	report := Run(context.Background(), strings.Repeat("a", 64), executor, time.Now)

	if report.OK || report.Checks[len(report.Checks)-1].OK || checkOK(report, "rollback.worker_recovery_preserved") {
		t.Fatalf("operator cleanup failure was not retained: %#v", report)
	}
	if !executor.recoverCalled {
		t.Fatal("worker recovery was not attempted under the verified recovery baseline")
	}
}

func TestRunSkipsRecoveryWhenRecoveryGuardRestoreFailsButStillRestoresOperator(t *testing.T) {
	executor := newFakeExecutor()
	executor.restoreErrs["recovery"] = errors.New("recovery restore failed")
	report := Run(context.Background(), strings.Repeat("a", 64), executor, time.Now)

	if executor.recoverCalled || checkOK(report, "rollback.worker_recovery_preserved") {
		t.Fatalf("worker recovery ran without the recovery guard baseline: %#v", report)
	}
	if !reflect.DeepEqual(executor.restoreOrder, []string{"recovery", "operator"}) {
		t.Fatalf("restore order = %v", executor.restoreOrder)
	}
	if executor.activeGuard != "operator" || !report.Checks[len(report.Checks)-1].OK {
		t.Fatalf("operator guard snapshot was not independently restored: %#v", report)
	}
}

func TestRunRequiresRealPostRestoreWorkerRecoveryEvidence(t *testing.T) {
	executor := newFakeExecutor()
	executor.recoverErr = errors.New("worker recovery failed")
	report := Run(context.Background(), strings.Repeat("a", 64), executor, time.Now)

	if !executor.recoverCalled {
		t.Fatal("worker recovery was not attempted after recovery guard verification")
	}
	if checkOK(report, "rollback.worker_recovery_preserved") {
		t.Fatalf("pre-restore worker evidence incorrectly passed recovery: %#v", report)
	}
	if !report.Checks[len(report.Checks)-1].OK {
		t.Fatalf("independent operator guard restoration was not retained: %#v", report)
	}
}

func TestRunCleanupRestoresExactOperatorSnapshotAfterCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	executor := newFakeExecutor()
	executor.cancel = cancel

	report := Run(ctx, strings.Repeat("a", 64), executor, time.Now)

	if !executor.cleanupContextsLive {
		t.Fatal("cleanup reused the canceled action context")
	}
	if executor.activeGuard != "operator" || !report.Checks[len(report.Checks)-1].OK {
		t.Fatalf("operator guard snapshot was not restored after cancellation: %#v", report)
	}
}

func TestRunReservesFreshOperatorRestoreBudgetAfterRecoveryDeadline(t *testing.T) {
	executor := newFakeExecutor()
	executor.expireRecoveryContext = true

	report := runWithCleanupTimeout(
		context.Background(),
		strings.Repeat("a", 64),
		executor,
		time.Now,
		5*time.Millisecond,
	)

	if !executor.operatorRestoreContextDistinct || !executor.operatorVerifyContextDistinct {
		t.Fatal("operator restoration reused the expired recovery context")
	}
	if !executor.cleanupContextsLive {
		t.Fatal("operator restoration did not receive fresh live contexts")
	}
	if executor.activeGuard != "operator" {
		t.Fatalf("final guard = %q, want exact operator snapshot", executor.activeGuard)
	}
	if checkOK(report, "rollback.worker_recovery_preserved") || !report.Checks[len(report.Checks)-1].OK {
		t.Fatalf("expired recovery budget affected the wrong rules: %#v", report)
	}
}

func TestRunFailsClosedWhenAnyFreshRollbackCheckFails(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*fakeExecutor)
		ruleID string
	}{
		{"create", func(executor *fakeExecutor) { executor.freshCreateBlocked = false }, "rollback.fresh_create_blocked"},
		{"finalize", func(executor *fakeExecutor) { executor.freshFinalizeBlocked = false }, "rollback.fresh_finalize_blocked"},
		{"processing", func(executor *fakeExecutor) { executor.freshWorkerBlocked = false }, "rollback.fresh_processing_blocked"},
		{"readiness", func(executor *fakeExecutor) { executor.freshReadinessPreserved = false }, "rollback.fresh_readiness_preserved"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			executor := newFakeExecutor()
			test.mutate(executor)
			report := Run(context.Background(), strings.Repeat("a", 64), executor, time.Now)
			if report.OK || checkOK(report, test.ruleID) {
				t.Fatalf("%s unexpectedly passed: %#v", test.ruleID, report)
			}
		})
	}
}

type fakeExecutor struct {
	createErr                      error
	recoverErr                     error
	restoreErrs                    map[string]error
	verifyErrs                     map[string]error
	restoreOrder                   []string
	activeGuard                    string
	snapshotCalls                  int
	recoverCalled                  bool
	cleanupContextsLive            bool
	expireRecoveryContext          bool
	recoveryContext                context.Context
	operatorRestoreContextDistinct bool
	operatorVerifyContextDistinct  bool
	cancel                         context.CancelFunc
	freshCreateBlocked             bool
	freshFinalizeBlocked           bool
	freshWorkerBlocked             bool
	freshReadinessPreserved        bool
}

func newFakeExecutor() *fakeExecutor {
	return &fakeExecutor{
		restoreErrs:             map[string]error{},
		verifyErrs:              map[string]error{},
		activeGuard:             "operator",
		cleanupContextsLive:     true,
		freshCreateBlocked:      true,
		freshFinalizeBlocked:    true,
		freshWorkerBlocked:      true,
		freshReadinessPreserved: true,
	}
}

func (executor *fakeExecutor) SnapshotGuards(context.Context) (GuardState, error) {
	executor.snapshotCalls++
	if executor.snapshotCalls == 1 {
		return "operator", nil
	}
	return "recovery", nil
}

func (executor *fakeExecutor) PrepareSentinels(context.Context) error {
	executor.activeGuard = "recovery"
	return nil
}

func (*fakeExecutor) SnapshotPreservation(context.Context) (PreservationState, error) {
	return "before", nil
}

func (executor *fakeExecutor) SetRollbackGuards(context.Context) error {
	executor.activeGuard = "rollback"
	return nil
}

func (executor *fakeExecutor) CreateBlocked(context.Context) (bool, error) {
	if executor.cancel != nil {
		executor.cancel()
	}
	return executor.createErr == nil, executor.createErr
}

func (*fakeExecutor) FinalizeBlocked(context.Context) (bool, error) { return true, nil }

func (*fakeExecutor) ReadinessPreservedAndPublicVariantDenied(context.Context) (bool, error) {
	return true, nil
}

func (executor *fakeExecutor) FreshCreateBlocked(context.Context) (bool, error) {
	return executor.freshCreateBlocked, nil
}

func (executor *fakeExecutor) FreshFinalizeBlocked(context.Context) (bool, error) {
	return executor.freshFinalizeBlocked, nil
}

func (executor *fakeExecutor) FreshReadinessPreserved(context.Context) (bool, error) {
	return executor.freshReadinessPreserved, nil
}

func (executor *fakeExecutor) ComparePreservation(context.Context, PreservationState) (PreservationResult, error) {
	return PreservationResult{
		QuarantinePreserved:             true,
		AuditIdempotencyPreserved:       true,
		WorkerBlockedUnderRollback:      true,
		FreshWorkerBlockedUnderRollback: executor.freshWorkerBlocked,
		PublishedCatalogUnchanged:       true,
	}, nil
}

func (executor *fakeExecutor) RestoreGuards(ctx context.Context, state GuardState) error {
	executor.cleanupContextsLive = executor.cleanupContextsLive && ctx.Err() == nil
	name, _ := state.(string)
	if name == "operator" {
		executor.operatorRestoreContextDistinct = ctx != executor.recoveryContext
	}
	executor.restoreOrder = append(executor.restoreOrder, name)
	if err := executor.restoreErrs[name]; err != nil {
		return err
	}
	executor.activeGuard = name
	return nil
}

func (executor *fakeExecutor) GuardsRestored(ctx context.Context, state GuardState) (bool, error) {
	executor.cleanupContextsLive = executor.cleanupContextsLive && ctx.Err() == nil
	name, _ := state.(string)
	if name == "operator" {
		executor.operatorVerifyContextDistinct = ctx != executor.recoveryContext
	}
	if err := executor.verifyErrs[name]; err != nil {
		return false, err
	}
	return executor.activeGuard == name, nil
}

func (executor *fakeExecutor) RecoverWorkerAfterGuardRestore(ctx context.Context) (bool, error) {
	executor.cleanupContextsLive = executor.cleanupContextsLive && ctx.Err() == nil
	executor.recoverCalled = true
	executor.recoveryContext = ctx
	if executor.activeGuard != "recovery" {
		return false, errors.New("worker recovery ran outside the recovery guard baseline")
	}
	if executor.expireRecoveryContext {
		<-ctx.Done()
		return false, ctx.Err()
	}
	return executor.recoverErr == nil, executor.recoverErr
}

func checkOK(report Report, ruleID string) bool {
	for _, check := range report.Checks {
		if check.RuleID == ruleID {
			return check.OK
		}
	}
	return false
}
