package authstepup

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
)

func TestSupportRecoveryIntegrationRiskUnlockAndRollback(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	now := time.Now().UTC().Truncate(time.Microsecond)
	caseID := integrationUUID(runID, 1901)
	requesterID := integrationUUID(runID, 1902)
	approverID := integrationUUID(runID, 1903)
	targetActorID := integrationUUID(runID, 1904)
	requesterDeviceID := integrationUUID(runID, 1905)
	approverDeviceID := integrationUUID(runID, 1906)
	targetDeviceID := integrationUUID(runID, 1907)
	postExecutionDeviceID := integrationUUID(runID, 1908)
	approvalID := integrationUUID(runID, 1909)
	executedEventID := integrationUUID(runID, 1910)
	rolledBackEventID := integrationUUID(runID, 1911)
	phoneHMAC := testDigest(fmt.Sprintf("support-recovery-phone-%d", runID))
	action := twoPersonCaseAction()
	targetHash := twoPersonCaseTargetHash(t, ctx, action.ActionKey, requesterID, caseID)
	approvalSeed := supportRecoveryApprovalSeed{
		ApprovalID:        approvalID,
		CaseID:            caseID,
		TargetHash:        targetHash,
		RequesterID:       requesterID,
		RequesterSession:  supportRecoveryRequesterSessionID,
		RequesterDeviceID: requesterDeviceID,
		ApproverID:        approverID,
		ApproverSession:   supportRecoveryApproverSessionID,
		ApproverDeviceID:  approverDeviceID,
		CreatedAt:         now.Add(-10 * time.Minute),
		ApprovedAt:        now.Add(-5 * time.Minute),
		ExpiresAt:         now.Add(4 * time.Minute),
	}

	insertSupportRecoveryActorsAndCaseAccess(t, ctx, pool, runID, requesterID, approverID, targetActorID, caseID)
	insertDeviceBinding(t, ctx, pool, requesterID, requesterDeviceID, DeviceStatusActive, "verified")
	insertDeviceBinding(t, ctx, pool, approverID, approverDeviceID, DeviceStatusActive, "verified")
	insertDeviceBinding(t, ctx, pool, targetActorID, targetDeviceID, DeviceStatusActive, "verified")
	enableTwoPersonStepUpAction(t, ctx, pool, action.ActionKey, action.RegistryVersion)
	insertSupportRecoveryApprovalProofs(t, ctx, pool, runID, 1930, action, approvalSeed, now)
	insertSupportRecoveryPhoneRisk(t, ctx, pool, phoneHMAC, PhoneRiskStateSupportReview, "support_recovery_not_approved", now.Add(-time.Hour))
	insertSupportRecoveryCase(t, ctx, pool, supportRecoveryCaseSeed{
		CaseID:           caseID,
		PhoneHMAC:        phoneHMAC,
		TargetActorID:    targetActorID,
		RequesterActorID: requesterID,
		ApproverActorID:  approverID,
		RiskStateBefore:  PhoneRiskStateSupportReview,
		RiskStateAfter:   PhoneRiskStateClear,
		Status:           SupportRecoveryStatusApproved,
		EvidenceRefs:     []string{"case-evidence:review-001"},
		CreatedAt:        now.Add(-2 * time.Hour),
		ExpiresAt:        now.Add(22 * time.Hour),
		ApprovedAt:       now.Add(-30 * time.Minute),
	}, requesterID)
	insertApprovedSupportRecoveryTwoPersonApproval(t, ctx, pool, approvalSeed, requesterID)
	setDeviceLastSeen(t, ctx, pool, targetDeviceID, now.Add(-15*time.Minute), requesterID)

	store := NewPostgresSupportRecoveryStore(pool, audit.NewPostgresWriter(pool), NewPostgresTwoPersonApprovalStore(pool, audit.NewPostgresWriter(pool)))
	store.Now = func() time.Time { return now }
	eventIDs := []string{executedEventID, rolledBackEventID}
	store.NewEventID = func() string {
		next := eventIDs[0]
		eventIDs = eventIDs[1:]
		return next
	}
	response, err := store.RiskUnlock(ctx, SupportRecoveryRiskUnlockMutation{
		AuthContext:        supportRecoveryPlatformAuthContext(now, requesterID, requesterDeviceID, caseID),
		CaseID:             caseID,
		RiskStateAfter:     PhoneRiskStateClear,
		ReasonCode:         "none",
		EvidenceRefs:       []string{"case-evidence:review-001"},
		RequestID:          integrationUUID(runID, 1912),
		ExpectedTargetHash: targetHash,
	})
	if err != nil {
		t.Fatalf("RiskUnlock returned error: %v", err)
	}
	if response.Status != SupportRecoveryStatusExecuted || response.RiskStateBefore != PhoneRiskStateSupportReview || response.RiskStateAfter != PhoneRiskStateClear {
		t.Fatalf("RiskUnlock response = %#v", response)
	}
	assertSupportRecoveryCaseStatus(t, ctx, pool, caseID, requesterID, SupportRecoveryStatusExecuted)
	assertSupportRecoveryPhoneRisk(t, ctx, pool, phoneHMAC, PhoneRiskStateClear)
	assertSupportRecoveryDeviceStatus(t, ctx, pool, targetDeviceID, requesterID, DeviceStatusRevoked)
	assertSupportRecoverySecurityEvent(t, ctx, pool, executedEventID, requesterID, "auth.support_recovery.executed")
	assertSupportRecoveryTwoPersonApprovalStatus(t, ctx, pool, approvalID, requesterID, TwoPersonApprovalStatusExecuted)

	insertDeviceBinding(t, ctx, pool, targetActorID, postExecutionDeviceID, DeviceStatusActive, "verified")
	setDeviceLastSeen(t, ctx, pool, postExecutionDeviceID, now.Add(5*time.Minute), requesterID)
	rollback, err := store.Rollback(ctx, SupportRecoveryRollbackMutation{
		AuthContext:    supportRecoveryPlatformAuthContext(now, requesterID, requesterDeviceID, caseID),
		CaseID:         caseID,
		ReasonCode:     "support_recovery_not_approved",
		RollbackReason: "support_recovery_not_approved",
		RequestID:      integrationUUID(runID, 1913),
	})
	if err != nil {
		t.Fatalf("Rollback returned error: %v", err)
	}
	if !rollback.RiskRestored || rollback.Status != SupportRecoveryStatusRolledBack || rollback.RevokedSessions != 1 {
		t.Fatalf("rollback response = %#v", rollback)
	}
	assertSupportRecoveryCaseStatus(t, ctx, pool, caseID, requesterID, SupportRecoveryStatusRolledBack)
	assertSupportRecoveryPhoneRisk(t, ctx, pool, phoneHMAC, PhoneRiskStateSupportReview)
	assertSupportRecoveryDeviceStatus(t, ctx, pool, postExecutionDeviceID, requesterID, DeviceStatusRevoked)
	assertSupportRecoverySecurityEvent(t, ctx, pool, rolledBackEventID, requesterID, "auth.support_recovery.rolled_back")
}

func TestSupportRecoveryIntegrationRejectsExecutionEvidenceDrift(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	now := time.Now().UTC().Truncate(time.Microsecond)
	caseID := integrationUUID(runID, 1914)
	requesterID := integrationUUID(runID, 1915)
	approverID := integrationUUID(runID, 1916)
	targetActorID := integrationUUID(runID, 1917)
	requesterDeviceID := integrationUUID(runID, 1918)
	approverDeviceID := integrationUUID(runID, 1919)
	approvalID := integrationUUID(runID, 1920)
	phoneHMAC := testDigest(fmt.Sprintf("support-recovery-evidence-drift-phone-%d", runID))
	action := twoPersonCaseAction()
	targetHash := twoPersonCaseTargetHash(t, ctx, action.ActionKey, requesterID, caseID)
	approvalSeed := supportRecoveryApprovalSeed{
		ApprovalID:        approvalID,
		CaseID:            caseID,
		TargetHash:        targetHash,
		RequesterID:       requesterID,
		RequesterSession:  supportRecoveryRequesterSessionID,
		RequesterDeviceID: requesterDeviceID,
		ApproverID:        approverID,
		ApproverSession:   supportRecoveryApproverSessionID,
		ApproverDeviceID:  approverDeviceID,
		CreatedAt:         now.Add(-10 * time.Minute),
		ApprovedAt:        now.Add(-5 * time.Minute),
		ExpiresAt:         now.Add(4 * time.Minute),
	}

	insertSupportRecoveryActorsAndCaseAccess(t, ctx, pool, runID, requesterID, approverID, targetActorID, caseID)
	insertDeviceBinding(t, ctx, pool, requesterID, requesterDeviceID, DeviceStatusActive, "verified")
	insertDeviceBinding(t, ctx, pool, approverID, approverDeviceID, DeviceStatusActive, "verified")
	enableTwoPersonStepUpAction(t, ctx, pool, action.ActionKey, action.RegistryVersion)
	insertSupportRecoveryApprovalProofs(t, ctx, pool, runID, 1942, action, approvalSeed, now)
	insertSupportRecoveryPhoneRisk(t, ctx, pool, phoneHMAC, PhoneRiskStateSupportReview, "support_recovery_not_approved", now.Add(-time.Hour))
	insertSupportRecoveryCase(t, ctx, pool, supportRecoveryCaseSeed{
		CaseID:           caseID,
		PhoneHMAC:        phoneHMAC,
		TargetActorID:    targetActorID,
		RequesterActorID: requesterID,
		ApproverActorID:  approverID,
		RiskStateBefore:  PhoneRiskStateSupportReview,
		RiskStateAfter:   PhoneRiskStateClear,
		Status:           SupportRecoveryStatusApproved,
		EvidenceRefs:     []string{"case-evidence:approved-ref"},
		CreatedAt:        now.Add(-2 * time.Hour),
		ExpiresAt:        now.Add(22 * time.Hour),
		ApprovedAt:       now.Add(-30 * time.Minute),
	}, requesterID)
	insertApprovedSupportRecoveryTwoPersonApproval(t, ctx, pool, approvalSeed, requesterID)

	store := NewPostgresSupportRecoveryStore(pool, audit.NewPostgresWriter(pool), NewPostgresTwoPersonApprovalStore(pool, audit.NewPostgresWriter(pool)))
	store.Now = func() time.Time { return now }
	_, err := store.RiskUnlock(ctx, SupportRecoveryRiskUnlockMutation{
		AuthContext:        supportRecoveryPlatformAuthContext(now, requesterID, requesterDeviceID, caseID),
		CaseID:             caseID,
		RiskStateAfter:     PhoneRiskStateClear,
		ReasonCode:         "none",
		EvidenceRefs:       []string{"case-evidence:unreviewed-ref"},
		RequestID:          integrationUUID(runID, 1921),
		ExpectedTargetHash: targetHash,
	})
	if problem := SessionProblemFromError(err); problem.Code != CodeSupportRecoveryNotApproved {
		t.Fatalf("problem = %#v, err=%v, want support recovery denial", problem, err)
	}
	assertSupportRecoveryCaseStatus(t, ctx, pool, caseID, requesterID, SupportRecoveryStatusApproved)
	assertSupportRecoveryPhoneRisk(t, ctx, pool, phoneHMAC, PhoneRiskStateSupportReview)
	assertSupportRecoveryTwoPersonApprovalStatus(t, ctx, pool, approvalID, requesterID, TwoPersonApprovalStatusApproved)
	assertSupportRecoveryCaseEvidence(t, ctx, pool, caseID, requesterID, []string{"case-evidence:approved-ref"})
}

func TestSupportRecoveryIntegrationRejectsApprovalTargetHashMismatch(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	now := time.Now().UTC().Truncate(time.Microsecond)
	caseID := integrationUUID(runID, 1922)
	wrongCaseID := integrationUUID(runID, 1923)
	requesterID := integrationUUID(runID, 1924)
	approverID := integrationUUID(runID, 1925)
	targetActorID := integrationUUID(runID, 1926)
	requesterDeviceID := integrationUUID(runID, 1927)
	approverDeviceID := integrationUUID(runID, 1928)
	approvalID := integrationUUID(runID, 1929)
	phoneHMAC := testDigest(fmt.Sprintf("support-recovery-target-drift-phone-%d", runID))
	action := twoPersonCaseAction()
	expectedTargetHash := twoPersonCaseTargetHash(t, ctx, action.ActionKey, requesterID, caseID)
	wrongTargetHash := twoPersonCaseTargetHash(t, ctx, action.ActionKey, requesterID, wrongCaseID)
	approvalSeed := supportRecoveryApprovalSeed{
		ApprovalID:        approvalID,
		CaseID:            caseID,
		TargetHash:        wrongTargetHash,
		RequesterID:       requesterID,
		RequesterSession:  supportRecoveryRequesterSessionID,
		RequesterDeviceID: requesterDeviceID,
		ApproverID:        approverID,
		ApproverSession:   supportRecoveryApproverSessionID,
		ApproverDeviceID:  approverDeviceID,
		CreatedAt:         now.Add(-10 * time.Minute),
		ApprovedAt:        now.Add(-5 * time.Minute),
		ExpiresAt:         now.Add(4 * time.Minute),
	}

	insertSupportRecoveryActorsAndCaseAccess(t, ctx, pool, runID, requesterID, approverID, targetActorID, caseID)
	insertDeviceBinding(t, ctx, pool, requesterID, requesterDeviceID, DeviceStatusActive, "verified")
	insertDeviceBinding(t, ctx, pool, approverID, approverDeviceID, DeviceStatusActive, "verified")
	enableTwoPersonStepUpAction(t, ctx, pool, action.ActionKey, action.RegistryVersion)
	insertSupportRecoveryApprovalProofs(t, ctx, pool, runID, 1944, action, approvalSeed, now)
	insertSupportRecoveryPhoneRisk(t, ctx, pool, phoneHMAC, PhoneRiskStateSupportReview, "support_recovery_not_approved", now.Add(-time.Hour))
	insertSupportRecoveryCase(t, ctx, pool, supportRecoveryCaseSeed{
		CaseID:           caseID,
		PhoneHMAC:        phoneHMAC,
		TargetActorID:    targetActorID,
		RequesterActorID: requesterID,
		ApproverActorID:  approverID,
		RiskStateBefore:  PhoneRiskStateSupportReview,
		RiskStateAfter:   PhoneRiskStateClear,
		Status:           SupportRecoveryStatusApproved,
		EvidenceRefs:     []string{"case-evidence:review-001"},
		CreatedAt:        now.Add(-2 * time.Hour),
		ExpiresAt:        now.Add(22 * time.Hour),
		ApprovedAt:       now.Add(-30 * time.Minute),
	}, requesterID)
	insertApprovedSupportRecoveryTwoPersonApproval(t, ctx, pool, approvalSeed, requesterID)

	store := NewPostgresSupportRecoveryStore(pool, audit.NewPostgresWriter(pool), NewPostgresTwoPersonApprovalStore(pool, audit.NewPostgresWriter(pool)))
	store.Now = func() time.Time { return now }
	_, err := store.RiskUnlock(ctx, SupportRecoveryRiskUnlockMutation{
		AuthContext:        supportRecoveryPlatformAuthContext(now, requesterID, requesterDeviceID, caseID),
		CaseID:             caseID,
		RiskStateAfter:     PhoneRiskStateClear,
		ReasonCode:         "none",
		EvidenceRefs:       []string{"case-evidence:review-001"},
		RequestID:          integrationUUID(runID, 1930),
		ExpectedTargetHash: expectedTargetHash,
	})
	if problem := SessionProblemFromError(err); problem.Code != CodeStepUpTargetMismatch {
		t.Fatalf("problem = %#v, err=%v, want target mismatch", problem, err)
	}
	assertSupportRecoveryCaseStatus(t, ctx, pool, caseID, requesterID, SupportRecoveryStatusApproved)
	assertSupportRecoveryPhoneRisk(t, ctx, pool, phoneHMAC, PhoneRiskStateSupportReview)
	assertSupportRecoveryTwoPersonApprovalStatus(t, ctx, pool, approvalID, requesterID, TwoPersonApprovalStatusApproved)
}

func TestSupportRecoveryIntegrationDoesNotRevokePreExistingActiveSessions(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	now := time.Now().UTC().Truncate(time.Microsecond)
	caseID := integrationUUID(runID, 1931)
	requesterID := integrationUUID(runID, 1932)
	approverID := integrationUUID(runID, 1933)
	targetActorID := integrationUUID(runID, 1934)
	requesterDeviceID := integrationUUID(runID, 1935)
	approverDeviceID := integrationUUID(runID, 1936)
	preExistingDeviceID := integrationUUID(runID, 1937)
	recoveryDeviceID := integrationUUID(runID, 1938)
	approvalID := integrationUUID(runID, 1939)
	phoneHMAC := testDigest(fmt.Sprintf("support-recovery-session-created-phone-%d", runID))
	action := twoPersonCaseAction()
	targetHash := twoPersonCaseTargetHash(t, ctx, action.ActionKey, requesterID, caseID)
	approvalSeed := supportRecoveryApprovalSeed{
		ApprovalID:        approvalID,
		CaseID:            caseID,
		TargetHash:        targetHash,
		RequesterID:       requesterID,
		RequesterSession:  supportRecoveryRequesterSessionID,
		RequesterDeviceID: requesterDeviceID,
		ApproverID:        approverID,
		ApproverSession:   supportRecoveryApproverSessionID,
		ApproverDeviceID:  approverDeviceID,
		CreatedAt:         now.Add(-10 * time.Minute),
		ApprovedAt:        now.Add(-5 * time.Minute),
		ExpiresAt:         now.Add(4 * time.Minute),
	}

	insertSupportRecoveryActorsAndCaseAccess(t, ctx, pool, runID, requesterID, approverID, targetActorID, caseID)
	insertDeviceBinding(t, ctx, pool, requesterID, requesterDeviceID, DeviceStatusActive, "verified")
	insertDeviceBinding(t, ctx, pool, approverID, approverDeviceID, DeviceStatusActive, "verified")
	insertDeviceBinding(t, ctx, pool, targetActorID, preExistingDeviceID, DeviceStatusActive, "verified")
	insertDeviceBinding(t, ctx, pool, targetActorID, recoveryDeviceID, DeviceStatusActive, "verified")
	setDeviceTimestamps(t, ctx, pool, preExistingDeviceID, now.Add(-2*time.Hour), now.Add(time.Minute), requesterID)
	setDeviceTimestamps(t, ctx, pool, recoveryDeviceID, now.Add(-time.Minute), now.Add(-time.Minute), requesterID)
	enableTwoPersonStepUpAction(t, ctx, pool, action.ActionKey, action.RegistryVersion)
	insertSupportRecoveryApprovalProofs(t, ctx, pool, runID, 1946, action, approvalSeed, now)
	insertSupportRecoveryPhoneRisk(t, ctx, pool, phoneHMAC, PhoneRiskStateSupportReview, "support_recovery_not_approved", now.Add(-time.Hour))
	insertSupportRecoveryCase(t, ctx, pool, supportRecoveryCaseSeed{
		CaseID:           caseID,
		PhoneHMAC:        phoneHMAC,
		TargetActorID:    targetActorID,
		RequesterActorID: requesterID,
		ApproverActorID:  approverID,
		RiskStateBefore:  PhoneRiskStateSupportReview,
		RiskStateAfter:   PhoneRiskStateClear,
		Status:           SupportRecoveryStatusApproved,
		EvidenceRefs:     []string{"case-evidence:review-001"},
		CreatedAt:        now.Add(-2 * time.Hour),
		ExpiresAt:        now.Add(22 * time.Hour),
		ApprovedAt:       now.Add(-30 * time.Minute),
	}, requesterID)
	insertApprovedSupportRecoveryTwoPersonApproval(t, ctx, pool, approvalSeed, requesterID)

	store := NewPostgresSupportRecoveryStore(pool, audit.NewPostgresWriter(pool), NewPostgresTwoPersonApprovalStore(pool, audit.NewPostgresWriter(pool)))
	store.Now = func() time.Time { return now }
	_, err := store.RiskUnlock(ctx, SupportRecoveryRiskUnlockMutation{
		AuthContext:        supportRecoveryPlatformAuthContext(now, requesterID, requesterDeviceID, caseID),
		CaseID:             caseID,
		RiskStateAfter:     PhoneRiskStateClear,
		ReasonCode:         "none",
		EvidenceRefs:       []string{"case-evidence:review-001"},
		RequestID:          integrationUUID(runID, 1940),
		ExpectedTargetHash: targetHash,
	})
	if err != nil {
		t.Fatalf("RiskUnlock returned error: %v", err)
	}
	assertSupportRecoveryDeviceStatus(t, ctx, pool, preExistingDeviceID, requesterID, DeviceStatusActive)
	assertSupportRecoveryDeviceStatus(t, ctx, pool, recoveryDeviceID, requesterID, DeviceStatusRevoked)
}

func TestSupportRecoveryIntegrationAuditFailureRollsBackRiskUnlock(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	now := time.Now().UTC().Truncate(time.Microsecond)
	caseID := integrationUUID(runID, 1921)
	requesterID := integrationUUID(runID, 1922)
	approverID := integrationUUID(runID, 1923)
	targetActorID := integrationUUID(runID, 1924)
	requesterDeviceID := integrationUUID(runID, 1925)
	approverDeviceID := integrationUUID(runID, 1926)
	approvalID := integrationUUID(runID, 1927)
	eventID := integrationUUID(runID, 1928)
	phoneHMAC := testDigest(fmt.Sprintf("support-recovery-audit-fail-phone-%d", runID))
	action := twoPersonCaseAction()

	insertSupportRecoveryActorsAndCaseAccess(t, ctx, pool, runID, requesterID, approverID, targetActorID, caseID)
	insertDeviceBinding(t, ctx, pool, requesterID, requesterDeviceID, DeviceStatusActive, "verified")
	insertDeviceBinding(t, ctx, pool, approverID, approverDeviceID, DeviceStatusActive, "verified")
	enableTwoPersonStepUpAction(t, ctx, pool, action.ActionKey, action.RegistryVersion)
	targetHash := twoPersonCaseTargetHash(t, ctx, action.ActionKey, requesterID, caseID)
	approvalSeed := supportRecoveryApprovalSeed{
		ApprovalID:        approvalID,
		CaseID:            caseID,
		TargetHash:        targetHash,
		RequesterID:       requesterID,
		RequesterSession:  supportRecoveryRequesterSessionID,
		RequesterDeviceID: requesterDeviceID,
		ApproverID:        approverID,
		ApproverSession:   supportRecoveryApproverSessionID,
		ApproverDeviceID:  approverDeviceID,
		CreatedAt:         now.Add(-10 * time.Minute),
		ApprovedAt:        now.Add(-5 * time.Minute),
		ExpiresAt:         now.Add(4 * time.Minute),
	}
	insertSupportRecoveryApprovalProofs(t, ctx, pool, runID, 1940, action, approvalSeed, now)
	insertSupportRecoveryPhoneRisk(t, ctx, pool, phoneHMAC, PhoneRiskStateRecentPort, "sim_swap_risk", now.Add(-time.Hour))
	insertSupportRecoveryCase(t, ctx, pool, supportRecoveryCaseSeed{
		CaseID:           caseID,
		PhoneHMAC:        phoneHMAC,
		TargetActorID:    targetActorID,
		RequesterActorID: requesterID,
		ApproverActorID:  approverID,
		RiskStateBefore:  PhoneRiskStateRecentPort,
		RiskStateAfter:   PhoneRiskStateClear,
		Status:           SupportRecoveryStatusApproved,
		EvidenceRefs:     []string{"case-evidence:audit-rollback"},
		CreatedAt:        now.Add(-time.Hour),
		ExpiresAt:        now.Add(23 * time.Hour),
		ApprovedAt:       now.Add(-20 * time.Minute),
	}, requesterID)
	insertApprovedSupportRecoveryTwoPersonApproval(t, ctx, pool, approvalSeed, requesterID)

	store := NewPostgresSupportRecoveryStore(pool, failingAfterSecurityEventWriter{}, NewPostgresTwoPersonApprovalStore(pool, audit.NewPostgresWriter(pool)))
	store.Now = func() time.Time { return now }
	store.NewEventID = func() string { return eventID }

	_, err := store.RiskUnlock(ctx, SupportRecoveryRiskUnlockMutation{
		AuthContext:        supportRecoveryPlatformAuthContext(now, requesterID, requesterDeviceID, caseID),
		CaseID:             caseID,
		RiskStateAfter:     PhoneRiskStateClear,
		ReasonCode:         "none",
		EvidenceRefs:       []string{"case-evidence:audit-rollback"},
		RequestID:          integrationUUID(runID, 1929),
		ExpectedTargetHash: targetHash,
	})
	if problem := SessionProblemFromError(err); problem.Code != CodeAuditUnavailable {
		t.Fatalf("problem = %#v, err=%v, want audit unavailable", problem, err)
	}
	assertSupportRecoveryCaseStatus(t, ctx, pool, caseID, requesterID, SupportRecoveryStatusApproved)
	assertSupportRecoveryPhoneRisk(t, ctx, pool, phoneHMAC, PhoneRiskStateRecentPort)
}

func TestSupportRecoveryIntegrationMissingCaseFailsClosed(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	now := time.Now().UTC().Truncate(time.Microsecond)
	caseID := integrationUUID(runID, 1951)
	requesterID := integrationUUID(runID, 1952)
	approverID := integrationUUID(runID, 1953)
	targetActorID := integrationUUID(runID, 1954)
	requesterDeviceID := integrationUUID(runID, 1955)
	approverDeviceID := integrationUUID(runID, 1956)
	approvalID := integrationUUID(runID, 1957)
	phoneHMAC := testDigest(fmt.Sprintf("support-recovery-missing-case-phone-%d", runID))
	action := twoPersonCaseAction()
	targetHash := twoPersonCaseTargetHash(t, ctx, action.ActionKey, requesterID, caseID)
	approvalSeed := supportRecoveryApprovalSeed{
		ApprovalID:        approvalID,
		CaseID:            caseID,
		TargetHash:        targetHash,
		RequesterID:       requesterID,
		RequesterSession:  supportRecoveryRequesterSessionID,
		RequesterDeviceID: requesterDeviceID,
		ApproverID:        approverID,
		ApproverSession:   supportRecoveryApproverSessionID,
		ApproverDeviceID:  approverDeviceID,
		CreatedAt:         now.Add(-10 * time.Minute),
		ApprovedAt:        now.Add(-5 * time.Minute),
		ExpiresAt:         now.Add(4 * time.Minute),
	}

	insertSupportRecoveryActorsAndCaseAccess(t, ctx, pool, runID, requesterID, approverID, targetActorID, caseID)
	insertDeviceBinding(t, ctx, pool, requesterID, requesterDeviceID, DeviceStatusActive, "verified")
	insertDeviceBinding(t, ctx, pool, approverID, approverDeviceID, DeviceStatusActive, "verified")
	enableTwoPersonStepUpAction(t, ctx, pool, action.ActionKey, action.RegistryVersion)
	insertSupportRecoveryApprovalProofs(t, ctx, pool, runID, 1960, action, approvalSeed, now)
	insertSupportRecoveryPhoneRisk(t, ctx, pool, phoneHMAC, PhoneRiskStateSupportReview, "support_recovery_not_approved", now.Add(-time.Hour))
	insertApprovedSupportRecoveryTwoPersonApproval(t, ctx, pool, approvalSeed, requesterID)

	store := NewPostgresSupportRecoveryStore(pool, audit.NewPostgresWriter(pool), NewPostgresTwoPersonApprovalStore(pool, audit.NewPostgresWriter(pool)))
	store.Now = func() time.Time { return now }
	_, err := store.RiskUnlock(ctx, SupportRecoveryRiskUnlockMutation{
		AuthContext:        supportRecoveryPlatformAuthContext(now, requesterID, requesterDeviceID, caseID),
		CaseID:             caseID,
		RiskStateAfter:     PhoneRiskStateClear,
		ReasonCode:         "none",
		EvidenceRefs:       []string{"case-evidence:missing-case"},
		RequestID:          integrationUUID(runID, 1958),
		ExpectedTargetHash: targetHash,
	})

	if problem := SessionProblemFromError(err); problem.Code != CodeSupportRecoveryNotApproved {
		t.Fatalf("problem = %#v, err=%v, want support recovery denial", problem, err)
	}
	assertSupportRecoveryPhoneRisk(t, ctx, pool, phoneHMAC, PhoneRiskStateSupportReview)
	assertSupportRecoveryTwoPersonApprovalStatus(t, ctx, pool, approvalID, requesterID, TwoPersonApprovalStatusApproved)
}

type supportRecoveryCaseSeed struct {
	CaseID           string
	PhoneHMAC        []byte
	TargetActorID    string
	RequesterActorID string
	ApproverActorID  string
	RiskStateBefore  PhoneRiskState
	RiskStateAfter   PhoneRiskState
	Status           string
	EvidenceRefs     []string
	CreatedAt        time.Time
	ExpiresAt        time.Time
	ApprovedAt       time.Time
}

type supportRecoveryApprovalSeed struct {
	ApprovalID        string
	CaseID            string
	TargetHash        string
	RequesterID       string
	RequesterSession  string
	RequesterDeviceID string
	ApproverID        string
	ApproverSession   string
	ApproverDeviceID  string
	CreatedAt         time.Time
	ApprovedAt        time.Time
	ExpiresAt         time.Time
}

const (
	supportRecoveryRequesterSessionID = "zs_11111111-22222222-33333333-44444444"
	supportRecoveryApproverSessionID  = "zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd"
)

func insertSupportRecoveryActorsAndCaseAccess(t *testing.T, ctx context.Context, pool *pgxpool.Pool, runID int64, requesterID string, approverID string, targetActorID string, caseID string) {
	t.Helper()
	insertAuthActorIdentity(t, ctx, pool, requesterID, testDigest(fmt.Sprintf("support-recovery-requester-%d", runID)), ActorTypePlatformMember, ActorStatusActive)
	insertAuthActorIdentity(t, ctx, pool, approverID, testDigest(fmt.Sprintf("support-recovery-approver-%d", runID)), ActorTypePlatformMember, ActorStatusActive)
	insertAuthActorIdentity(t, ctx, pool, targetActorID, testDigest(fmt.Sprintf("support-recovery-target-%d", runID)), ActorTypeCustomer, ActorStatusActive)
	insertPlatformCaseCapability(t, ctx, pool, requesterID, caseID, CapabilitySupportAuthRecoveryRiskUnlock)
}

func insertSupportRecoveryPhoneRisk(t *testing.T, ctx context.Context, pool *pgxpool.Pool, phoneHMAC []byte, state PhoneRiskState, reason string, checkedAt time.Time) {
	t.Helper()
	var effectiveUntil any
	if transientPhoneRiskState(state) {
		effectiveUntil = checkedAt.Add(24 * time.Hour)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO auth_phone_risk (
		  phone_hmac,
		  risk_state,
		  risk_reasons,
		  source,
		  effective_until,
		  last_checked_at
		)
		VALUES ($1, $2, $3::text[], 'manual', $4::timestamptz, $5)
	`, phoneHMAC, string(state), []string{reason}, effectiveUntil, checkedAt); err != nil {
		t.Fatalf("insert auth_phone_risk: %v", err)
	}
}

func insertSupportRecoveryApprovalProofs(t *testing.T, ctx context.Context, pool db.Beginner, runID int64, suffix int64, action StepUpAction, seed supportRecoveryApprovalSeed, now time.Time) {
	t.Helper()
	requester := supportRecoveryPlatformAuthContext(now, seed.RequesterID, seed.RequesterDeviceID, seed.CaseID)
	requester.SessionID = seed.RequesterSession
	approver := AuthContext{
		ActorID:         seed.ApproverID,
		ActorType:       ActorTypePlatformMember,
		SessionID:       seed.ApproverSession,
		DeviceBindingID: seed.ApproverDeviceID,
		AssuranceLevel:  AssuranceLevel2,
		ProofMethods:    []ProofMethod{ProofMethodTOTP},
		Capabilities: CapabilitySnapshot{
			ActorID:      seed.ApproverID,
			ActorType:    ActorTypePlatformMember,
			Capabilities: []string{CapabilityGovernanceApprovalApprove},
			Version:      "test",
			LoadedAt:     now.Add(-time.Minute),
			ExpiresAt:    now.Add(10 * time.Minute),
		},
	}
	requesterProofHash := testDigest("support-recovery-requester-proof:" + seed.ApprovalID)
	approverProofHash := testDigest("support-recovery-approver-proof:" + seed.ApprovalID)
	approverTargetHash := supportRecoveryApprovalTargetHash(t, ctx, seed.ApproverID, seed.ApprovalID)
	insertConsumedTwoPersonStepUpProofForRequest(t, ctx, pool, runID, suffix, requesterProofHash, requester, action.ActionKey, action.Capability, seed.TargetHash, seed.CaseID, action.RegistryVersion, now, seed.ApprovalID, "platform_case", seed.CaseID)
	insertConsumedTwoPersonStepUpProofForRequest(t, ctx, pool, runID, suffix+1, approverProofHash, approver, StepUpActionTwoPersonApprove, CapabilityGovernanceApprovalApprove, approverTargetHash, "", action.RegistryVersion, now, seed.ApprovalID, "two_person_approval", seed.ApprovalID)
}

func supportRecoveryApprovalTargetHash(t *testing.T, ctx context.Context, actorID string, approvalID string) string {
	t.Helper()
	hash, err := ComputeTargetHash(ctx, targetHashTestPepperProvider(), Target{
		ActionKey:    StepUpActionTwoPersonApprove,
		ActorID:      actorID,
		Binding:      TargetBindingResource,
		TargetType:   "two_person_approval",
		TargetID:     approvalID,
		OwnerActorID: actorID,
	})
	if err != nil {
		t.Fatalf("ComputeTargetHash support recovery approval target: %v", err)
	}
	return hash.Value
}

func insertSupportRecoveryCase(t *testing.T, ctx context.Context, pool db.Beginner, seed supportRecoveryCaseSeed, actorID string) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.support_recovery.case_fixture",
		RequestID: storeTestRequest,
		ActorID:   actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO auth_support_recovery_case (
			  case_id,
			  phone_hmac,
			  target_actor_id,
			  risk_state_before,
			  risk_state_after,
			  requester_actor_id,
			  approver_actor_id,
			  status,
			  evidence_refs,
			  created_at,
			  expires_at,
			  approved_at
			)
			VALUES (
			  $1::uuid,
			  $2,
			  $3::uuid,
			  $4,
			  $5,
			  $6::uuid,
			  $7::uuid,
			  $8,
			  $9::text[],
			  $10,
			  $11,
			  $12
			)
		`, seed.CaseID, seed.PhoneHMAC, seed.TargetActorID, string(seed.RiskStateBefore), string(seed.RiskStateAfter),
			seed.RequesterActorID, seed.ApproverActorID, seed.Status, seed.EvidenceRefs, seed.CreatedAt, seed.ExpiresAt, seed.ApprovedAt)
		return err
	})
	if err != nil {
		t.Fatalf("insert auth_support_recovery_case: %v", err)
	}
}

func insertApprovedSupportRecoveryTwoPersonApproval(t *testing.T, ctx context.Context, pool db.Beginner, seed supportRecoveryApprovalSeed, actorID string) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.support_recovery.two_person_fixture",
		RequestID: storeTestRequest,
		ActorID:   actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO auth_two_person_approval (
			  request_id,
			  action_key,
			  target_hash,
			  tenant_id,
			  case_id,
			  requester_actor_id,
			  requester_session_id,
			  requester_device_binding_id,
			  requester_step_up_token_jti_hash,
			  approver_actor_id,
			  approver_session_id,
			  approver_device_binding_id,
			  approver_step_up_token_jti_hash,
			  status,
			  created_at,
			  expires_at,
			  approved_at,
			  reason_code
			)
			VALUES (
			  $1::uuid,
			  $2,
			  $3,
			  NULL,
			  $4::uuid,
			  $5::uuid,
			  $6,
			  $7::uuid,
			  $8,
			  $9::uuid,
			  $10,
			  $11::uuid,
			  $12,
			  'approved',
			  $13,
			  $14,
			  $15,
			  'none'
			)
		`, seed.ApprovalID, StepUpActionSupportRecoveryRiskUnlock, seed.TargetHash, seed.CaseID, seed.RequesterID,
			seed.RequesterSession, seed.RequesterDeviceID, testDigest("support-recovery-requester-proof:"+seed.ApprovalID),
			seed.ApproverID, seed.ApproverSession, seed.ApproverDeviceID, testDigest("support-recovery-approver-proof:"+seed.ApprovalID),
			seed.CreatedAt, seed.ExpiresAt, seed.ApprovedAt)
		return err
	})
	if err != nil {
		t.Fatalf("insert auth_two_person_approval: %v", err)
	}
}

func supportRecoveryPlatformAuthContext(now time.Time, actorID string, deviceID string, caseID string) AuthContext {
	return AuthContext{
		ActorID:         actorID,
		ActorType:       ActorTypePlatformMember,
		SessionID:       supportRecoveryRequesterSessionID,
		DeviceBindingID: deviceID,
		AssuranceLevel:  AssuranceLevel2,
		ProofMethods:    []ProofMethod{ProofMethodTOTP},
		Capabilities: CapabilitySnapshot{
			ActorID:      actorID,
			ActorType:    ActorTypePlatformMember,
			CaseID:       caseID,
			Capabilities: []string{CapabilitySupportAuthRecoveryRiskUnlock},
			Version:      "test",
			LoadedAt:     now.Add(-time.Minute),
			ExpiresAt:    now.Add(10 * time.Minute),
		},
	}
}

func setDeviceLastSeen(t *testing.T, ctx context.Context, pool db.Beginner, deviceID string, lastSeenAt time.Time, actorID string) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.support_recovery.device_fixture",
		RequestID: storeTestRequest,
		ActorID:   actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, "UPDATE auth_device_binding SET last_seen_at = $2 WHERE id = $1::uuid", deviceID, lastSeenAt)
		return err
	})
	if err != nil {
		t.Fatalf("set device last_seen_at: %v", err)
	}
}

func setDeviceTimestamps(t *testing.T, ctx context.Context, pool db.Beginner, deviceID string, createdAt time.Time, lastSeenAt time.Time, actorID string) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.support_recovery.device_fixture",
		RequestID: storeTestRequest,
		ActorID:   actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE auth_device_binding
			SET created_at = $2,
			    last_seen_at = $3
			WHERE id = $1::uuid
		`, deviceID, createdAt, lastSeenAt)
		return err
	})
	if err != nil {
		t.Fatalf("set device timestamps: %v", err)
	}
}

func assertSupportRecoveryCaseStatus(t *testing.T, ctx context.Context, pool db.Beginner, caseID string, actorID string, want string) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.support_recovery.assert_case",
		RequestID: storeTestRequest,
		ActorID:   actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var status string
		if err := tx.QueryRow(ctx, "SELECT status FROM auth_support_recovery_case WHERE case_id = $1::uuid", caseID).Scan(&status); err != nil {
			return err
		}
		if status != want {
			t.Fatalf("support recovery case status = %s, want %s", status, want)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("assert support recovery case status: %v", err)
	}
}

func assertSupportRecoveryCaseEvidence(t *testing.T, ctx context.Context, pool db.Beginner, caseID string, actorID string, want []string) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "test.support_recovery.assert_case_evidence",
		RequestID: storeTestRequest,
		ActorID:   actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var got []string
		if err := tx.QueryRow(ctx, "SELECT evidence_refs FROM auth_support_recovery_case WHERE case_id = $1::uuid", caseID).Scan(&got); err != nil {
			return err
		}
		if len(got) != len(want) {
			t.Fatalf("support recovery evidence refs = %#v, want %#v", got, want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("support recovery evidence refs = %#v, want %#v", got, want)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("assert support recovery case evidence: %v", err)
	}
}

func assertSupportRecoveryPhoneRisk(t *testing.T, ctx context.Context, pool *pgxpool.Pool, phoneHMAC []byte, want PhoneRiskState) {
	t.Helper()
	var state string
	if err := pool.QueryRow(ctx, "SELECT risk_state FROM auth_phone_risk WHERE phone_hmac = $1", phoneHMAC).Scan(&state); err != nil {
		t.Fatalf("read support recovery phone risk: %v", err)
	}
	if PhoneRiskState(state) != want {
		t.Fatalf("phone risk state = %s, want %s", state, want)
	}
}

func assertSupportRecoveryDeviceStatus(t *testing.T, ctx context.Context, pool db.Beginner, deviceID string, actorID string, want string) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.support_recovery.assert_device",
		RequestID: storeTestRequest,
		ActorID:   actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var status string
		if err := tx.QueryRow(ctx, "SELECT status FROM auth_device_binding WHERE id = $1::uuid", deviceID).Scan(&status); err != nil {
			return err
		}
		if status != want {
			t.Fatalf("device %s status = %s, want %s", deviceID, status, want)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("assert device status: %v", err)
	}
}

func assertSupportRecoverySecurityEvent(t *testing.T, ctx context.Context, pool db.Beginner, eventID string, actorID string, wantEventName string) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.support_recovery.assert_event",
		RequestID: storeTestRequest,
		ActorID:   actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var eventName string
		var payload string
		if err := tx.QueryRow(ctx, "SELECT event_name, safe_payload::text FROM auth_security_event WHERE event_id = $1::uuid", eventID).Scan(&eventName, &payload); err != nil {
			return err
		}
		if eventName != wantEventName {
			t.Fatalf("event_name = %s, want %s", eventName, wantEventName)
		}
		for _, forbidden := range []string{"+91", "otp", "bearer", "token", "password"} {
			if strings.Contains(strings.ToLower(payload), forbidden) {
				t.Fatalf("support recovery event leaked forbidden marker %q: %s", forbidden, payload)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("assert support recovery security event: %v", err)
	}
}

func assertSupportRecoveryTwoPersonApprovalStatus(t *testing.T, ctx context.Context, pool db.Beginner, approvalID string, actorID string, want string) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.support_recovery.assert_two_person",
		RequestID: storeTestRequest,
		ActorID:   actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var status string
		if err := tx.QueryRow(ctx, "SELECT status FROM auth_two_person_approval WHERE request_id = $1::uuid", approvalID).Scan(&status); err != nil {
			return err
		}
		if status != want {
			t.Fatalf("two-person approval status = %s, want %s", status, want)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("assert support recovery two-person approval status: %v", err)
	}
}

var _ audit.SecurityEventTxWriter = failingAfterSecurityEventWriter{}
