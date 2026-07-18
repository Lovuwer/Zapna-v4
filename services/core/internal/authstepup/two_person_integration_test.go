package authstepup

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
)

func TestTwoPersonIntegrationRequestApproveAndConsumeLifecycle(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	now := time.Now().UTC().Truncate(time.Microsecond)
	requesterID := integrationUUID(runID, 1701)
	approverID := integrationUUID(runID, 1702)
	otherApproverID := integrationUUID(runID, 1717)
	requesterDeviceID := integrationUUID(runID, 1703)
	approverDeviceID := integrationUUID(runID, 1704)
	otherApproverDeviceID := integrationUUID(runID, 1718)
	approvalID := integrationUUID(runID, 1705)
	eventID := integrationUUID(runID, 1706)
	approveEventID := integrationUUID(runID, 1707)
	action := twoPersonTenantAction()

	insertAuthActorIdentity(t, ctx, pool, requesterID, testDigest(fmt.Sprintf("two-person-requester-%d", runID)), ActorTypeTenantMember, ActorStatusActive)
	insertAuthActorIdentity(t, ctx, pool, approverID, testDigest(fmt.Sprintf("two-person-approver-%d", runID)), ActorTypeTenantMember, ActorStatusActive)
	insertAuthActorIdentity(t, ctx, pool, otherApproverID, testDigest(fmt.Sprintf("two-person-other-approver-%d", runID)), ActorTypeTenantMember, ActorStatusActive)
	insertTenantCapability(t, ctx, pool, storeTestTenantA, requesterID, action.Capability)
	insertTenantCapability(t, ctx, pool, storeTestTenantA, approverID, CapabilityGovernanceApprovalApprove)
	insertTenantCapability(t, ctx, pool, storeTestTenantA, otherApproverID, CapabilityGovernanceApprovalApprove)
	insertDeviceBinding(t, ctx, pool, requesterID, requesterDeviceID, DeviceStatusActive, "verified")
	insertDeviceBinding(t, ctx, pool, approverID, approverDeviceID, DeviceStatusActive, "verified")
	insertDeviceBinding(t, ctx, pool, otherApproverID, otherApproverDeviceID, DeviceStatusActive, "verified")

	requester := twoPersonTenantAuthContext(now, requesterID, storeTestTenantA, "zs_11111111-22222222-33333333-44444444", requesterDeviceID, action.Capability)
	approver := twoPersonTenantAuthContext(now, approverID, storeTestTenantA, "zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd", approverDeviceID, CapabilityGovernanceApprovalApprove)
	otherApprover := twoPersonTenantAuthContext(now, otherApproverID, storeTestTenantA, "zs_eeeeeeee-ffffffff-11111111-22222222", otherApproverDeviceID, CapabilityGovernanceApprovalApprove)
	targetHash := twoPersonTenantTargetHash(t, ctx, action.ActionKey, requesterID, storeTestTenantA)
	sameActorProofTargetHash := twoPersonApprovalTargetHash(t, ctx, sameActorForProof(requester).ActorID, approvalID, storeTestTenantA)
	approverProofTargetHash := twoPersonApprovalTargetHash(t, ctx, approver.ActorID, approvalID, storeTestTenantA)
	otherApproverProofTargetHash := twoPersonApprovalTargetHash(t, ctx, otherApprover.ActorID, approvalID, storeTestTenantA)
	requesterProofHash := testDigest("two-person-requester-jti")
	sameActorProofHash := testDigest("two-person-same-actor-jti")
	sameSessionProofHash := testDigest("two-person-same-session-jti")
	sameDeviceProofHash := testDigest("two-person-same-device-jti")
	approverProofHash := testDigest("two-person-approver-jti")
	wrongApprovalTargetProofHash := testDigest("two-person-wrong-approval-target-jti")
	requesterRetryProofHash := testDigest("two-person-requester-retry-jti")
	otherApproverProofHash := testDigest("two-person-other-approver-retry-jti")

	enableTwoPersonStepUpAction(t, ctx, pool, action.ActionKey, action.RegistryVersion)
	enableTwoPersonStepUpAction(t, ctx, pool, StepUpActionTwoPersonApprove, action.RegistryVersion)
	insertConsumedTwoPersonStepUpProofForRequest(t, ctx, pool, runID, 1720, requesterProofHash, requester, action.ActionKey, action.Capability, targetHash, "", action.RegistryVersion, now, approvalID, "tenant", storeTestTenantA)
	insertConsumedTwoPersonStepUpProofForRequest(t, ctx, pool, runID, 1721, sameActorProofHash, sameActorForProof(requester), StepUpActionTwoPersonApprove, CapabilityGovernanceApprovalApprove, sameActorProofTargetHash, "", action.RegistryVersion, now, approvalID, "two_person_approval", approvalID)
	insertConsumedTwoPersonStepUpProofForRequest(t, ctx, pool, runID, 1722, sameSessionProofHash, approverWithSession(approver, requester.SessionID), StepUpActionTwoPersonApprove, CapabilityGovernanceApprovalApprove, approverProofTargetHash, "", action.RegistryVersion, now, approvalID, "two_person_approval", approvalID)
	insertConsumedTwoPersonStepUpProofForRequest(t, ctx, pool, runID, 1723, sameDeviceProofHash, approverWithDevice(approver, requester.DeviceBindingID), StepUpActionTwoPersonApprove, CapabilityGovernanceApprovalApprove, approverProofTargetHash, "", action.RegistryVersion, now, approvalID, "two_person_approval", approvalID)
	insertConsumedTwoPersonStepUpProofForRequest(t, ctx, pool, runID, 1724, approverProofHash, approver, StepUpActionTwoPersonApprove, CapabilityGovernanceApprovalApprove, approverProofTargetHash, "", action.RegistryVersion, now, approvalID, "two_person_approval", approvalID)
	wrongApprovalID := integrationUUID(runID, 1727)
	wrongApprovalTargetHash := twoPersonApprovalTargetHash(t, ctx, approver.ActorID, wrongApprovalID, storeTestTenantA)
	insertConsumedTwoPersonStepUpProofForRequest(t, ctx, pool, runID, 1727, wrongApprovalTargetProofHash, approver, StepUpActionTwoPersonApprove, CapabilityGovernanceApprovalApprove, wrongApprovalTargetHash, "", action.RegistryVersion, now, approvalID, "two_person_approval", wrongApprovalID)
	insertConsumedTwoPersonStepUpProofForRequest(t, ctx, pool, runID, 1725, requesterRetryProofHash, sameActorForProof(requester), StepUpActionTwoPersonApprove, CapabilityGovernanceApprovalApprove, sameActorProofTargetHash, "", action.RegistryVersion, now, approvalID, "two_person_approval", approvalID)
	insertConsumedTwoPersonStepUpProofForRequest(t, ctx, pool, runID, 1726, otherApproverProofHash, otherApprover, StepUpActionTwoPersonApprove, CapabilityGovernanceApprovalApprove, otherApproverProofTargetHash, "", action.RegistryVersion, now, approvalID, "two_person_approval", approvalID)

	store := NewPostgresTwoPersonApprovalStore(pool, audit.NewPostgresWriter(pool))
	store.Now = func() time.Time { return now }
	eventIDs := []string{
		eventID,
		integrationUUID(runID, 1708),
		integrationUUID(runID, 1709),
		integrationUUID(runID, 1715),
		approveEventID,
		integrationUUID(runID, 1714),
	}
	store.NewEventID = func() string {
		if len(eventIDs) == 0 {
			return integrationUUID(runID, 1799)
		}
		next := eventIDs[0]
		eventIDs = eventIDs[1:]
		return next
	}
	approval, decision, err := store.RequestTwoPersonApproval(ctx, TwoPersonApprovalCreateRequest{
		RequestID:                   approvalID,
		Action:                      action,
		TenantID:                    storeTestTenantA,
		TargetHash:                  targetHash,
		Requester:                   requester,
		RequesterStepUpTokenJTIHash: requesterProofHash,
		RequesterStepUpProof:        twoPersonProofBinding(requesterProofHash, action.ActionKey, action.Capability, targetHash, requester),
		CreatedAt:                   now,
		ExpiresAt:                   now.Add(15 * time.Minute),
	})
	if err != nil || !decision.Allowed {
		t.Fatalf("RequestTwoPersonApproval decision=%#v err=%v", decision, err)
	}
	if approval.RequestID != approvalID || approval.Status != TwoPersonApprovalStatusPendingApproval {
		t.Fatalf("approval = %#v, want pending approval %s", approval, approvalID)
	}
	assertTwoPersonApprovalVisibleOnlyInTenant(t, ctx, pool, approvalID, storeTestTenantA, storeTestTenantB)
	assertTwoPersonSecurityEventCount(t, ctx, pool, eventID, storeTestTenantA, 1)
	assertTwoPersonSecurityEventPayloadExcludesProofEvidence(t, ctx, pool, eventID, storeTestTenantA)

	duplicateApprovalID := integrationUUID(runID, 1716)
	duplicate, duplicateDecision, err := store.RequestTwoPersonApproval(ctx, TwoPersonApprovalCreateRequest{
		RequestID:                   duplicateApprovalID,
		Action:                      action,
		TenantID:                    storeTestTenantA,
		TargetHash:                  targetHash,
		Requester:                   requester,
		RequesterStepUpTokenJTIHash: requesterProofHash,
		RequesterStepUpProof:        twoPersonProofBinding(requesterProofHash, action.ActionKey, action.Capability, targetHash, requester),
		CreatedAt:                   now.Add(10 * time.Second),
		ExpiresAt:                   now.Add(15 * time.Minute),
	})
	if err != nil || !duplicateDecision.Allowed {
		t.Fatalf("duplicate RequestTwoPersonApproval decision=%#v err=%v", duplicateDecision, err)
	}
	if duplicate.RequestID != approvalID {
		t.Fatalf("duplicate active approval returned %s, want existing %s", duplicate.RequestID, approvalID)
	}
	assertTwoPersonActiveApprovalCount(t, ctx, pool, action.ActionKey, targetHash, requesterID, storeTestTenantA, 1)

	sameActor := requester
	sameActor.Capabilities.Capabilities = []string{CapabilityGovernanceApprovalApprove}
	_, sameDecision, err := store.ApproveTwoPersonApproval(ctx, TwoPersonApprovalApproveRequest{
		RequestID:                  approvalID,
		TargetHash:                 targetHash,
		Approver:                   sameActor,
		ApproverStepUpTokenJTIHash: sameActorProofHash,
		ApproverStepUpProof:        twoPersonProofBinding(sameActorProofHash, StepUpActionTwoPersonApprove, CapabilityGovernanceApprovalApprove, sameActorProofTargetHash, sameActor),
		ApprovedAt:                 now.Add(time.Minute),
	})
	if err != nil {
		t.Fatalf("same actor approval returned error: %v", err)
	}
	if sameDecision.Allowed || sameDecision.Code != CodeTwoPersonSameActorDenied {
		t.Fatalf("same actor decision = %#v, want %s", sameDecision, CodeTwoPersonSameActorDenied)
	}

	sameSession := approver
	sameSession.SessionID = requester.SessionID
	_, sameSessionDecision, err := store.ApproveTwoPersonApproval(ctx, TwoPersonApprovalApproveRequest{
		RequestID:                  approvalID,
		TargetHash:                 targetHash,
		Approver:                   sameSession,
		ApproverStepUpTokenJTIHash: sameSessionProofHash,
		ApproverStepUpProof:        twoPersonProofBinding(sameSessionProofHash, StepUpActionTwoPersonApprove, CapabilityGovernanceApprovalApprove, approverProofTargetHash, sameSession),
		ApprovedAt:                 now.Add(time.Minute),
	})
	if err != nil {
		t.Fatalf("same session approval returned error: %v", err)
	}
	if sameSessionDecision.Allowed || sameSessionDecision.Code != CodeTwoPersonSameActorDenied {
		t.Fatalf("same session decision = %#v, want %s", sameSessionDecision, CodeTwoPersonSameActorDenied)
	}

	sameDevice := approver
	sameDevice.DeviceBindingID = requester.DeviceBindingID
	_, sameDeviceDecision, err := store.ApproveTwoPersonApproval(ctx, TwoPersonApprovalApproveRequest{
		RequestID:                  approvalID,
		TargetHash:                 targetHash,
		Approver:                   sameDevice,
		ApproverStepUpTokenJTIHash: sameDeviceProofHash,
		ApproverStepUpProof:        twoPersonProofBinding(sameDeviceProofHash, StepUpActionTwoPersonApprove, CapabilityGovernanceApprovalApprove, approverProofTargetHash, sameDevice),
		ApprovedAt:                 now.Add(time.Minute),
	})
	if err != nil {
		t.Fatalf("same device approval returned error: %v", err)
	}
	if sameDeviceDecision.Allowed || sameDeviceDecision.Code != CodeTwoPersonSameActorDenied {
		t.Fatalf("same device decision = %#v, want %s", sameDeviceDecision, CodeTwoPersonSameActorDenied)
	}

	_, missingProofDecision, err := store.ApproveTwoPersonApproval(ctx, TwoPersonApprovalApproveRequest{
		RequestID:  approvalID,
		TargetHash: targetHash,
		Approver:   approver,
		ApprovedAt: now.Add(time.Minute),
	})
	if err != nil {
		t.Fatalf("missing proof approval returned error: %v", err)
	}
	if missingProofDecision.Allowed || missingProofDecision.Code != CodeStepUpRequired {
		t.Fatalf("missing proof decision = %#v, want %s", missingProofDecision, CodeStepUpRequired)
	}

	_, wrongApprovalTargetDecision, err := store.ApproveTwoPersonApproval(ctx, TwoPersonApprovalApproveRequest{
		RequestID:                  approvalID,
		TargetHash:                 targetHash,
		Approver:                   approver,
		ApproverStepUpTokenJTIHash: wrongApprovalTargetProofHash,
		ApproverStepUpProof:        twoPersonProofBinding(wrongApprovalTargetProofHash, StepUpActionTwoPersonApprove, CapabilityGovernanceApprovalApprove, wrongApprovalTargetHash, approver),
		ApprovedAt:                 now.Add(time.Minute),
	})
	if err != nil {
		t.Fatalf("wrong approval target returned error: %v", err)
	}
	if wrongApprovalTargetDecision.Allowed || wrongApprovalTargetDecision.Code != CodeStepUpProofInvalid {
		t.Fatalf("wrong approval target decision = %#v, want %s", wrongApprovalTargetDecision, CodeStepUpProofInvalid)
	}

	approved, approvedDecision, err := store.ApproveTwoPersonApproval(ctx, TwoPersonApprovalApproveRequest{
		RequestID:                  approvalID,
		TargetHash:                 targetHash,
		Approver:                   approver,
		ApproverStepUpTokenJTIHash: approverProofHash,
		ApproverStepUpProof:        twoPersonProofBinding(approverProofHash, StepUpActionTwoPersonApprove, CapabilityGovernanceApprovalApprove, approverProofTargetHash, approver),
		ApprovedAt:                 now.Add(time.Minute),
	})
	if err != nil || !approvedDecision.Allowed {
		t.Fatalf("ApproveTwoPersonApproval decision=%#v err=%v", approvedDecision, err)
	}
	if approved.Status != TwoPersonApprovalStatusApproved || approved.ApproverActorID != approverID {
		t.Fatalf("approved row = %#v, want approved by approver", approved)
	}
	assertTwoPersonSecurityEventCount(t, ctx, pool, approveEventID, storeTestTenantA, 1)
	assertTwoPersonSecurityEventPayloadExcludesProofEvidence(t, ctx, pool, approveEventID, storeTestTenantA)

	replayedApproval, replayedApprovalDecision, err := store.ApproveTwoPersonApproval(ctx, TwoPersonApprovalApproveRequest{
		RequestID:                  approvalID,
		TargetHash:                 targetHash,
		Approver:                   approver,
		ApproverStepUpTokenJTIHash: approverProofHash,
		ApproverStepUpProof:        twoPersonProofBinding(approverProofHash, StepUpActionTwoPersonApprove, CapabilityGovernanceApprovalApprove, approverProofTargetHash, approver),
		ApprovedAt:                 now.Add(3 * time.Minute),
	})
	if err != nil || !replayedApprovalDecision.Allowed {
		t.Fatalf("approved retry after proof expiry decision=%#v err=%v", replayedApprovalDecision, err)
	}
	if replayedApproval.RequestID != approvalID || replayedApproval.Status != TwoPersonApprovalStatusApproved {
		t.Fatalf("approved retry row = %#v, want existing approved row", replayedApproval)
	}

	_, requesterRetryDecision, err := store.ApproveTwoPersonApproval(ctx, TwoPersonApprovalApproveRequest{
		RequestID:                  approvalID,
		TargetHash:                 targetHash,
		Approver:                   sameActor,
		ApproverStepUpTokenJTIHash: requesterRetryProofHash,
		ApproverStepUpProof:        twoPersonProofBinding(requesterRetryProofHash, StepUpActionTwoPersonApprove, CapabilityGovernanceApprovalApprove, sameActorProofTargetHash, sameActor),
		ApprovedAt:                 now.Add(90 * time.Second),
	})
	if err != nil {
		t.Fatalf("same actor retry after approval returned error: %v", err)
	}
	if requesterRetryDecision.Allowed || requesterRetryDecision.Code != CodeTwoPersonSameActorDenied {
		t.Fatalf("same actor retry decision = %#v, want %s", requesterRetryDecision, CodeTwoPersonSameActorDenied)
	}

	_, otherRetryDecision, err := store.ApproveTwoPersonApproval(ctx, TwoPersonApprovalApproveRequest{
		RequestID:                  approvalID,
		TargetHash:                 targetHash,
		Approver:                   otherApprover,
		ApproverStepUpTokenJTIHash: otherApproverProofHash,
		ApproverStepUpProof:        twoPersonProofBinding(otherApproverProofHash, StepUpActionTwoPersonApprove, CapabilityGovernanceApprovalApprove, otherApproverProofTargetHash, otherApprover),
		ApprovedAt:                 now.Add(95 * time.Second),
	})
	if err != nil {
		t.Fatalf("different approver retry after approval returned error: %v", err)
	}
	if otherRetryDecision.Allowed || otherRetryDecision.Code != CodeStepUpProofInvalid {
		t.Fatalf("different approver retry decision = %#v, want %s", otherRetryDecision, CodeStepUpProofInvalid)
	}

	available, availableDecision, err := store.RequireApprovedTwoPersonApproval(ctx, TwoPersonApprovalLookupRequest{
		RequestID:             approvalID,
		ActionKey:             action.ActionKey,
		TargetHash:            targetHash,
		RequesterActorID:      requesterID,
		TenantID:              storeTestTenantA,
		RequestContextID:      integrationUUID(runID, 1710),
		RequestContextActorID: requesterID,
		Now:                   now.Add(2 * time.Minute),
	})
	if err != nil || !availableDecision.Allowed || available.RequestID != approvalID {
		t.Fatalf("RequireApprovedTwoPersonApproval row=%#v decision=%#v err=%v", available, availableDecision, err)
	}

	mutationCalls := 0
	shadowTwoPersonStepUpAction(t, ctx, pool, action.ActionKey)
	shadowDecision, err := store.ConsumeApprovedTwoPersonApproval(ctx, TwoPersonApprovalConsumeRequest{
		RequestID:             approvalID,
		ActionKey:             action.ActionKey,
		TargetHash:            targetHash,
		RequesterActorID:      requesterID,
		TenantID:              storeTestTenantA,
		RequestContextID:      integrationUUID(runID, 1728),
		RequestContextActorID: requesterID,
		ExecutedAt:            now.Add(150 * time.Second),
	}, func(context.Context, db.Tx) error {
		mutationCalls++
		return nil
	})
	if err != nil {
		t.Fatalf("shadow registry consume returned error: %v", err)
	}
	if shadowDecision.Allowed || shadowDecision.Code != CodeStepUpActionDisabled {
		t.Fatalf("shadow registry decision = %#v, want %s", shadowDecision, CodeStepUpActionDisabled)
	}
	if mutationCalls != 0 {
		t.Fatalf("shadow registry consume mutation calls = %d, want 0", mutationCalls)
	}
	assertTwoPersonApprovalStatus(t, ctx, pool, approvalID, storeTestTenantA, TwoPersonApprovalStatusApproved)
	enableTwoPersonStepUpAction(t, ctx, pool, action.ActionKey, action.RegistryVersion)

	failingDecision, err := store.ConsumeApprovedTwoPersonApproval(ctx, TwoPersonApprovalConsumeRequest{
		RequestID:             approvalID,
		ActionKey:             action.ActionKey,
		TargetHash:            targetHash,
		RequesterActorID:      requesterID,
		TenantID:              storeTestTenantA,
		RequestContextID:      integrationUUID(runID, 1711),
		RequestContextActorID: requesterID,
		ExecutedAt:            now.Add(3 * time.Minute),
	}, func(context.Context, db.Tx) error {
		mutationCalls++
		return errors.New("downstream mutation failed")
	})
	if err == nil || !failingDecision.Allowed {
		t.Fatalf("failing consume decision=%#v err=%v, want allowed approval surfaced with mutation error", failingDecision, err)
	}
	if mutationCalls != 1 {
		t.Fatalf("mutation calls after failing consume = %d, want 1", mutationCalls)
	}
	assertTwoPersonApprovalStatus(t, ctx, pool, approvalID, storeTestTenantA, TwoPersonApprovalStatusApproved)

	var successDecision AuthorizationDecision
	err = db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: integrationUUID(runID, 1712),
		ActorID:   requesterID,
	}, func(ctx context.Context, tx db.Tx) error {
		var consumeErr error
		successDecision, consumeErr = store.ConsumeApprovedTwoPersonApprovalTx(ctx, tx, TwoPersonApprovalConsumeRequest{
			RequestID:             approvalID,
			ActionKey:             action.ActionKey,
			TargetHash:            targetHash,
			RequesterActorID:      requesterID,
			TenantID:              storeTestTenantA,
			RequestContextID:      integrationUUID(runID, 1712),
			RequestContextActorID: requesterID,
			ExecutedAt:            now.Add(4 * time.Minute),
		}, func(context.Context, db.Tx) error {
			mutationCalls++
			return nil
		})
		return consumeErr
	})
	if err != nil || !successDecision.Allowed {
		t.Fatalf("successful consume decision=%#v err=%v", successDecision, err)
	}
	if mutationCalls != 2 {
		t.Fatalf("mutation calls after successful consume = %d, want 2", mutationCalls)
	}
	assertTwoPersonApprovalStatus(t, ctx, pool, approvalID, storeTestTenantA, TwoPersonApprovalStatusExecuted)

	replayDecision, err := store.ConsumeApprovedTwoPersonApproval(ctx, TwoPersonApprovalConsumeRequest{
		RequestID:             approvalID,
		ActionKey:             action.ActionKey,
		TargetHash:            targetHash,
		RequesterActorID:      requesterID,
		TenantID:              storeTestTenantA,
		RequestContextID:      integrationUUID(runID, 1713),
		RequestContextActorID: requesterID,
		ExecutedAt:            now.Add(5 * time.Minute),
	}, func(context.Context, db.Tx) error {
		mutationCalls++
		return nil
	})
	if err != nil {
		t.Fatalf("replay consume returned error: %v", err)
	}
	if replayDecision.Allowed || replayDecision.Code != CodeTwoPersonRequired {
		t.Fatalf("replay decision = %#v, want %s", replayDecision, CodeTwoPersonRequired)
	}
	if mutationCalls != 2 {
		t.Fatalf("mutation calls after replay = %d, want no downstream mutation", mutationCalls)
	}
}

func TestTwoPersonIntegrationRejectsTerminalAndExpiredApprovals(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	now := time.Now().UTC().Truncate(time.Microsecond)
	requesterID := integrationUUID(runID, 1721)
	requesterDeviceID := integrationUUID(runID, 1722)
	action := twoPersonTenantAction()

	insertAuthActorIdentity(t, ctx, pool, requesterID, testDigest(fmt.Sprintf("two-person-terminal-%d", runID)), ActorTypeTenantMember, ActorStatusActive)
	insertTenantCapability(t, ctx, pool, storeTestTenantA, requesterID, action.Capability)
	insertDeviceBinding(t, ctx, pool, requesterID, requesterDeviceID, DeviceStatusActive, "verified")
	enableTwoPersonStepUpAction(t, ctx, pool, action.ActionKey, action.RegistryVersion)

	store := NewPostgresTwoPersonApprovalStore(pool, audit.NewPostgresWriter(pool))
	requester := twoPersonTenantAuthContext(now, requesterID, storeTestTenantA, "zs_99999999-22222222-33333333-44444444", requesterDeviceID, action.Capability)

	for index, status := range []string{
		TwoPersonApprovalStatusRejected,
		TwoPersonApprovalStatusCancelled,
		TwoPersonApprovalStatusExpired,
	} {
		t.Run(status, func(t *testing.T) {
			approvalID := integrationUUID(runID, int64(1730+index))
			targetHash := twoPersonTenantTargetHash(t, ctx, action.ActionKey, requesterID, integrationUUID(runID, int64(1740+index)))
			requesterProofHash := testDigest(fmt.Sprintf("two-person-terminal-jti-%d", index))
			insertConsumedTwoPersonStepUpProofForRequest(t, ctx, pool, runID, int64(1780+index), requesterProofHash, requester, action.ActionKey, action.Capability, targetHash, "", action.RegistryVersion, now, approvalID, "tenant", storeTestTenantA)
			store.NewEventID = func() string { return integrationUUID(runID, int64(1750+index)) }
			_, decision, err := store.RequestTwoPersonApproval(ctx, TwoPersonApprovalCreateRequest{
				RequestID:                   approvalID,
				Action:                      action,
				TenantID:                    storeTestTenantA,
				TargetHash:                  targetHash,
				Requester:                   requester,
				RequesterStepUpTokenJTIHash: requesterProofHash,
				RequesterStepUpProof:        twoPersonProofBinding(requesterProofHash, action.ActionKey, action.Capability, targetHash, requester),
				CreatedAt:                   now,
				ExpiresAt:                   now.Add(15 * time.Minute),
			})
			if err != nil || !decision.Allowed {
				t.Fatalf("request terminal approval decision=%#v err=%v", decision, err)
			}
			setTwoPersonApprovalStatus(t, ctx, pool, approvalID, storeTestTenantA, status)
			_, requireDecision, err := store.RequireApprovedTwoPersonApproval(ctx, TwoPersonApprovalLookupRequest{
				RequestID:             approvalID,
				ActionKey:             action.ActionKey,
				TargetHash:            targetHash,
				RequesterActorID:      requesterID,
				TenantID:              storeTestTenantA,
				RequestContextID:      integrationUUID(runID, int64(1760+index)),
				RequestContextActorID: requesterID,
				Now:                   now.Add(time.Minute),
			})
			if err != nil {
				t.Fatalf("RequireApprovedTwoPersonApproval terminal status returned error: %v", err)
			}
			if requireDecision.Allowed || requireDecision.Code != CodeTwoPersonRequired {
				t.Fatalf("terminal status decision = %#v, want %s", requireDecision, CodeTwoPersonRequired)
			}
		})
	}
}

func TestTwoPersonIntegrationRollsBackWhenRequestAuditFails(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	now := time.Now().UTC().Truncate(time.Microsecond)
	requesterID := integrationUUID(runID, 1771)
	requesterDeviceID := integrationUUID(runID, 1772)
	approvalID := integrationUUID(runID, 1773)
	action := twoPersonTenantAction()

	insertAuthActorIdentity(t, ctx, pool, requesterID, testDigest(fmt.Sprintf("two-person-audit-fail-%d", runID)), ActorTypeTenantMember, ActorStatusActive)
	insertTenantCapability(t, ctx, pool, storeTestTenantA, requesterID, action.Capability)
	insertDeviceBinding(t, ctx, pool, requesterID, requesterDeviceID, DeviceStatusActive, "verified")
	enableTwoPersonStepUpAction(t, ctx, pool, action.ActionKey, action.RegistryVersion)

	store := NewPostgresTwoPersonApprovalStore(pool, failingAfterSecurityEventWriter{})
	store.NewEventID = func() string { return integrationUUID(runID, 1774) }
	targetHash := twoPersonTenantTargetHash(t, ctx, action.ActionKey, requesterID, storeTestTenantA)
	requester := twoPersonTenantAuthContext(now, requesterID, storeTestTenantA, "zs_10101010-20202020-30303030-40404040", requesterDeviceID, action.Capability)
	requesterProofHash := testDigest("two-person-audit-fail-jti")
	insertConsumedTwoPersonStepUpProofForRequest(t, ctx, pool, runID, 1775, requesterProofHash, requester, action.ActionKey, action.Capability, targetHash, "", action.RegistryVersion, now, approvalID, "tenant", storeTestTenantA)
	_, decision, err := store.RequestTwoPersonApproval(ctx, TwoPersonApprovalCreateRequest{
		RequestID:                   approvalID,
		Action:                      action,
		TenantID:                    storeTestTenantA,
		TargetHash:                  targetHash,
		Requester:                   requester,
		RequesterStepUpTokenJTIHash: requesterProofHash,
		RequesterStepUpProof:        twoPersonProofBinding(requesterProofHash, action.ActionKey, action.Capability, targetHash, requester),
		CreatedAt:                   now,
		ExpiresAt:                   now.Add(15 * time.Minute),
	})
	if err == nil || decision.Allowed {
		t.Fatalf("audit-failing request decision=%#v err=%v, want rollback error", decision, err)
	}
	assertTwoPersonApprovalAbsent(t, ctx, pool, approvalID, storeTestTenantA)
}

func TestTwoPersonIntegrationRejectsMissingDurableRequesterProof(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	now := time.Now().UTC().Truncate(time.Microsecond)
	requesterID := integrationUUID(runID, 1791)
	requesterDeviceID := integrationUUID(runID, 1792)
	approvalID := integrationUUID(runID, 1793)
	action := twoPersonTenantAction()

	insertAuthActorIdentity(t, ctx, pool, requesterID, testDigest(fmt.Sprintf("two-person-missing-proof-%d", runID)), ActorTypeTenantMember, ActorStatusActive)
	insertTenantCapability(t, ctx, pool, storeTestTenantA, requesterID, action.Capability)
	insertDeviceBinding(t, ctx, pool, requesterID, requesterDeviceID, DeviceStatusActive, "verified")
	enableTwoPersonStepUpAction(t, ctx, pool, action.ActionKey, action.RegistryVersion)

	targetHash := twoPersonTenantTargetHash(t, ctx, action.ActionKey, requesterID, storeTestTenantA)
	requester := twoPersonTenantAuthContext(now, requesterID, storeTestTenantA, "zs_12121212-34343434-56565656-78787878", requesterDeviceID, action.Capability)
	requesterProofHash := testDigest("two-person-missing-durable-jti")
	store := NewPostgresTwoPersonApprovalStore(pool, audit.NewPostgresWriter(pool))
	store.NewEventID = func() string { return integrationUUID(runID, 1794) }

	_, decision, err := store.RequestTwoPersonApproval(ctx, TwoPersonApprovalCreateRequest{
		RequestID:                   approvalID,
		Action:                      action,
		TenantID:                    storeTestTenantA,
		TargetHash:                  targetHash,
		Requester:                   requester,
		RequesterStepUpTokenJTIHash: requesterProofHash,
		RequesterStepUpProof:        twoPersonProofBinding(requesterProofHash, action.ActionKey, action.Capability, targetHash, requester),
		CreatedAt:                   now,
		ExpiresAt:                   now.Add(15 * time.Minute),
	})
	if err != nil {
		t.Fatalf("missing durable requester proof returned error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpProofInvalid {
		t.Fatalf("missing durable requester proof decision = %#v, want %s", decision, CodeStepUpProofInvalid)
	}
	assertTwoPersonApprovalAbsent(t, ctx, pool, approvalID, storeTestTenantA)
}

func TestTwoPersonIntegrationRejectsRequesterProofConsumedForDifferentRequest(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	now := time.Now().UTC().Truncate(time.Microsecond)
	requesterID := integrationUUID(runID, 1811)
	requesterDeviceID := integrationUUID(runID, 1812)
	approvalID := integrationUUID(runID, 1813)
	action := twoPersonTenantAction()

	insertAuthActorIdentity(t, ctx, pool, requesterID, testDigest(fmt.Sprintf("two-person-wrong-request-%d", runID)), ActorTypeTenantMember, ActorStatusActive)
	insertTenantCapability(t, ctx, pool, storeTestTenantA, requesterID, action.Capability)
	insertDeviceBinding(t, ctx, pool, requesterID, requesterDeviceID, DeviceStatusActive, "verified")
	enableTwoPersonStepUpAction(t, ctx, pool, action.ActionKey, action.RegistryVersion)

	targetHash := twoPersonTenantTargetHash(t, ctx, action.ActionKey, requesterID, storeTestTenantA)
	requester := twoPersonTenantAuthContext(now, requesterID, storeTestTenantA, "zs_13131313-24242424-35353535-46464646", requesterDeviceID, action.Capability)
	requesterProofHash := testDigest("two-person-wrong-request-jti")
	insertConsumedTwoPersonStepUpProofForRequest(t, ctx, pool, runID, 1815, requesterProofHash, requester, action.ActionKey, action.Capability, targetHash, "", action.RegistryVersion, now, integrationUUID(runID, 1819), "tenant", storeTestTenantA)
	store := NewPostgresTwoPersonApprovalStore(pool, audit.NewPostgresWriter(pool))
	store.NewEventID = func() string { return integrationUUID(runID, 1814) }

	_, decision, err := store.RequestTwoPersonApproval(ctx, TwoPersonApprovalCreateRequest{
		RequestID:                   approvalID,
		Action:                      action,
		TenantID:                    storeTestTenantA,
		TargetHash:                  targetHash,
		Requester:                   requester,
		RequesterStepUpTokenJTIHash: requesterProofHash,
		RequesterStepUpProof:        twoPersonProofBinding(requesterProofHash, action.ActionKey, action.Capability, targetHash, requester),
		CreatedAt:                   now,
		ExpiresAt:                   now.Add(15 * time.Minute),
	})
	if err != nil {
		t.Fatalf("wrong consumed request returned error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpProofInvalid {
		t.Fatalf("wrong consumed request decision = %#v, want %s", decision, CodeStepUpProofInvalid)
	}
	assertTwoPersonApprovalAbsent(t, ctx, pool, approvalID, storeTestTenantA)
}

func TestTwoPersonIntegrationRejectsRequesterProofNonceMismatch(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	now := time.Now().UTC().Truncate(time.Microsecond)
	requesterID := integrationUUID(runID, 1821)
	requesterDeviceID := integrationUUID(runID, 1822)
	approvalID := integrationUUID(runID, 1823)
	action := twoPersonTenantAction()

	insertAuthActorIdentity(t, ctx, pool, requesterID, testDigest(fmt.Sprintf("two-person-nonce-mismatch-%d", runID)), ActorTypeTenantMember, ActorStatusActive)
	insertTenantCapability(t, ctx, pool, storeTestTenantA, requesterID, action.Capability)
	insertDeviceBinding(t, ctx, pool, requesterID, requesterDeviceID, DeviceStatusActive, "verified")
	enableTwoPersonStepUpAction(t, ctx, pool, action.ActionKey, action.RegistryVersion)

	targetHash := twoPersonTenantTargetHash(t, ctx, action.ActionKey, requesterID, storeTestTenantA)
	requester := twoPersonTenantAuthContext(now, requesterID, storeTestTenantA, "zs_14141414-25252525-36363636-47474747", requesterDeviceID, action.Capability)
	requesterProofHash := testDigest("two-person-nonce-mismatch-jti")
	challengeID := insertConsumedTwoPersonStepUpProofForRequest(t, ctx, pool, runID, 1825, requesterProofHash, requester, action.ActionKey, action.Capability, targetHash, "", action.RegistryVersion, now, approvalID, "tenant", storeTestTenantA)
	setTwoPersonChallengeNonceHash(t, ctx, pool, challengeID, storeTestTenantA, targetHash+"-tampered")
	store := NewPostgresTwoPersonApprovalStore(pool, audit.NewPostgresWriter(pool))
	store.NewEventID = func() string { return integrationUUID(runID, 1824) }

	_, decision, err := store.RequestTwoPersonApproval(ctx, TwoPersonApprovalCreateRequest{
		RequestID:                   approvalID,
		Action:                      action,
		TenantID:                    storeTestTenantA,
		TargetHash:                  targetHash,
		Requester:                   requester,
		RequesterStepUpTokenJTIHash: requesterProofHash,
		RequesterStepUpProof:        twoPersonProofBinding(requesterProofHash, action.ActionKey, action.Capability, targetHash, requester),
		CreatedAt:                   now,
		ExpiresAt:                   now.Add(15 * time.Minute),
	})
	if err != nil {
		t.Fatalf("nonce mismatch request returned error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpProofInvalid {
		t.Fatalf("nonce mismatch decision = %#v, want %s", decision, CodeStepUpProofInvalid)
	}
	assertTwoPersonApprovalAbsent(t, ctx, pool, approvalID, storeTestTenantA)
}

func TestTwoPersonIntegrationCaseApprovalRLSRequiresSupportCaseCapability(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	now := time.Now().UTC().Truncate(time.Microsecond)
	requesterID := integrationUUID(runID, 1831)
	requesterDeviceID := integrationUUID(runID, 1832)
	unauthorizedActorID := integrationUUID(runID, 1833)
	approvalID := integrationUUID(runID, 1834)
	caseID := integrationUUID(runID, 1835)
	action := twoPersonCaseAction()

	insertAuthActorIdentity(t, ctx, pool, requesterID, testDigest(fmt.Sprintf("two-person-case-requester-%d", runID)), ActorTypePlatformMember, ActorStatusActive)
	insertAuthActorIdentity(t, ctx, pool, unauthorizedActorID, testDigest(fmt.Sprintf("two-person-case-unauthorized-%d", runID)), ActorTypePlatformMember, ActorStatusActive)
	insertPlatformCaseCapability(t, ctx, pool, requesterID, caseID, action.Capability)
	insertDeviceBinding(t, ctx, pool, requesterID, requesterDeviceID, DeviceStatusActive, "verified")
	enableTwoPersonStepUpAction(t, ctx, pool, action.ActionKey, action.RegistryVersion)

	targetHash := twoPersonCaseTargetHash(t, ctx, action.ActionKey, requesterID, caseID)
	requester := twoPersonPlatformCaseAuthContext(now, requesterID, caseID, "zs_15151515-26262626-37373737-48484848", requesterDeviceID, action.Capability)
	requesterProofHash := testDigest("two-person-case-requester-jti")
	insertConsumedTwoPersonStepUpProofForRequest(t, ctx, pool, runID, 1836, requesterProofHash, requester, action.ActionKey, action.Capability, targetHash, caseID, action.RegistryVersion, now, approvalID, "platform_case", caseID)
	store := NewPostgresTwoPersonApprovalStore(pool, audit.NewPostgresWriter(pool))
	store.NewEventID = func() string { return integrationUUID(runID, 1837) }

	approval, decision, err := store.RequestTwoPersonApproval(ctx, TwoPersonApprovalCreateRequest{
		RequestID:                   approvalID,
		Action:                      action,
		CaseID:                      caseID,
		TargetHash:                  targetHash,
		Requester:                   requester,
		RequesterStepUpTokenJTIHash: requesterProofHash,
		RequesterStepUpProof:        twoPersonProofBinding(requesterProofHash, action.ActionKey, action.Capability, targetHash, requester),
		CreatedAt:                   now,
		ExpiresAt:                   now.Add(15 * time.Minute),
	})
	if err != nil || !decision.Allowed {
		t.Fatalf("case RequestTwoPersonApproval decision=%#v err=%v", decision, err)
	}
	if approval.RequestID != approvalID || approval.CaseID != caseID {
		t.Fatalf("case approval = %#v, want request %s case %s", approval, approvalID, caseID)
	}
	assertTwoPersonCaseApprovalCountForActor(t, ctx, pool, approvalID, requesterID, 1)
	assertTwoPersonCaseApprovalCountForActor(t, ctx, pool, approvalID, unauthorizedActorID, 0)
	assertTwoPersonCaseProofUseCountForActor(t, ctx, pool, approvalID, requesterID, 1)
	assertTwoPersonCaseProofUseCountForActor(t, ctx, pool, approvalID, unauthorizedActorID, 0)
}

func twoPersonTenantAction() StepUpAction {
	metadata := GeneratedStepUpActions[StepUpActionPayoutConfigChange]
	return StepUpAction{
		ActionKey:         metadata.ActionKey,
		OwnerSpecID:       metadata.OwnerSpecID,
		Capability:        metadata.Capability,
		AllowedActorTypes: append([]ActorType(nil), metadata.AllowedActorTypes...),
		ProofPolicy:       metadata.ProofPolicy,
		TTLSeconds:        metadata.TTLSeconds,
		TargetBinding:     metadata.TargetBinding,
		TwoPersonPolicy:   metadata.TwoPersonPolicy,
		RoutePatterns:     append([]string(nil), metadata.RoutePatterns...),
		AuditEvent:        metadata.AuditEvent,
		Enabled:           true,
		EnforcementMode:   EnforcementModeEnforce,
		RegistryVersion:   metadata.RegistryVersion,
	}
}

func twoPersonCaseAction() StepUpAction {
	metadata := GeneratedStepUpActions[StepUpActionSupportRecoveryRiskUnlock]
	return StepUpAction{
		ActionKey:         metadata.ActionKey,
		OwnerSpecID:       metadata.OwnerSpecID,
		Capability:        metadata.Capability,
		AllowedActorTypes: append([]ActorType(nil), metadata.AllowedActorTypes...),
		ProofPolicy:       metadata.ProofPolicy,
		TTLSeconds:        metadata.TTLSeconds,
		TargetBinding:     metadata.TargetBinding,
		TwoPersonPolicy:   metadata.TwoPersonPolicy,
		RoutePatterns:     append([]string(nil), metadata.RoutePatterns...),
		AuditEvent:        metadata.AuditEvent,
		Enabled:           true,
		EnforcementMode:   EnforcementModeEnforce,
		RegistryVersion:   metadata.RegistryVersion,
	}
}

func twoPersonTenantAuthContext(now time.Time, actorID string, tenantID string, sessionID string, deviceBindingID string, capabilities ...string) AuthContext {
	return AuthContext{
		ActorID:         actorID,
		ActorType:       ActorTypeTenantMember,
		TenantID:        tenantID,
		SessionID:       sessionID,
		DeviceBindingID: deviceBindingID,
		AssuranceLevel:  AssuranceLevel2,
		ProofMethods:    []ProofMethod{ProofMethodTOTP},
		Capabilities: CapabilitySnapshot{
			ActorID:      actorID,
			ActorType:    ActorTypeTenantMember,
			TenantID:     tenantID,
			Capabilities: append([]string(nil), capabilities...),
			Version:      "test",
			LoadedAt:     now.Add(-time.Minute),
			ExpiresAt:    now.Add(10 * time.Minute),
		},
	}
}

func twoPersonPlatformCaseAuthContext(now time.Time, actorID string, caseID string, sessionID string, deviceBindingID string, capabilities ...string) AuthContext {
	return AuthContext{
		ActorID:         actorID,
		ActorType:       ActorTypePlatformMember,
		SessionID:       sessionID,
		DeviceBindingID: deviceBindingID,
		AssuranceLevel:  AssuranceLevel2,
		ProofMethods:    []ProofMethod{ProofMethodTOTP},
		Capabilities: CapabilitySnapshot{
			ActorID:      actorID,
			ActorType:    ActorTypePlatformMember,
			CaseID:       caseID,
			Capabilities: append([]string(nil), capabilities...),
			Version:      "test",
			LoadedAt:     now.Add(-time.Minute),
			ExpiresAt:    now.Add(10 * time.Minute),
		},
	}
}

func twoPersonProofBinding(hash []byte, actionKey string, capability string, targetHash string, actor AuthContext) TwoPersonStepUpProofBinding {
	return TwoPersonStepUpProofBinding{
		JTIHash:         hash,
		ActionKey:       actionKey,
		Capability:      capability,
		TargetHash:      targetHash,
		TenantID:        actor.TenantID,
		CaseID:          actor.Capabilities.CaseID,
		ActorID:         actor.ActorID,
		SessionID:       actor.SessionID,
		DeviceBindingID: actor.DeviceBindingID,
	}
}

func sameActorForProof(actor AuthContext) AuthContext {
	actor.Capabilities.Capabilities = []string{CapabilityGovernanceApprovalApprove}
	return actor
}

func approverWithSession(actor AuthContext, sessionID string) AuthContext {
	actor.SessionID = sessionID
	return actor
}

func approverWithDevice(actor AuthContext, deviceID string) AuthContext {
	actor.DeviceBindingID = deviceID
	return actor
}

func enableTwoPersonStepUpAction(t *testing.T, ctx context.Context, pool db.Beginner, actionKey string, registryVersion int) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.two_person.registry_fixture",
		RequestID: storeTestRequest,
		ActorID:   "service:two-person-test",
	}, func(ctx context.Context, tx db.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE auth_step_up_action
			SET enabled = true,
			    enforcement_mode = 'enforce',
			    registry_version = $2,
			    disabled_at = NULL,
			    disabled_reason = NULL,
			    disabled_by_actor_id = NULL
			WHERE action_key = $1
		`, actionKey, registryVersion)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("step-up action %s not found", actionKey)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("enable two-person step-up action %s: %v", actionKey, err)
	}
}

func shadowTwoPersonStepUpAction(t *testing.T, ctx context.Context, pool db.Beginner, actionKey string) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.two_person.registry_fixture",
		RequestID: storeTestRequest,
		ActorID:   "service:two-person-test",
	}, func(ctx context.Context, tx db.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE auth_step_up_action
			SET enabled = false,
			    enforcement_mode = 'shadow',
			    disabled_at = NULL,
			    disabled_reason = NULL,
			    disabled_by_actor_id = NULL
			WHERE action_key = $1
		`, actionKey)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("step-up action %s not found", actionKey)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("shadow two-person step-up action %s: %v", actionKey, err)
	}
}

func insertConsumedTwoPersonStepUpProofForRequest(t *testing.T, ctx context.Context, pool db.Beginner, runID int64, suffix int64, hash []byte, actor AuthContext, actionKey string, capability string, targetHash string, caseID string, registryVersion int, now time.Time, consumingRequestID string, targetType string, targetID string) string {
	t.Helper()
	challengeID := integrationUUID(runID, suffix)
	riskDecisionID := integrationUUID(runID, suffix+100)
	tenantID := actor.TenantID
	nonceHash := tokenTestNonceHash
	insert := func(ctx context.Context, tx db.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO auth_step_up_challenge (
			  id,
			  action_key,
			  capability,
			  registry_version,
			  tenant_id,
			  actor_id,
			  session_id,
			  device_binding_id,
			  target_type,
			  target_id,
			  target_hash,
			  case_id,
			  risk_decision_id,
			  challenge_nonce_hash,
			  nonce_version,
			  proof_method,
			  status,
			  created_at,
			  expires_at,
			  proof_verified_at,
			  proof_attempt_count
			)
			VALUES (
			  $1::uuid,
			  $2,
			  $3,
			  $4,
			  $5::uuid,
			  $6::uuid,
			  $7,
			  $8::uuid,
			  $9,
			  $10,
			  $11,
			  $12::uuid,
			  $13::uuid,
			  $14,
			  'step-up-nonce-v1',
			  'totp',
			  'consumed',
			  $15,
			  $16,
			  $17,
			  1
			)
		`, challengeID, actionKey, capability, registryVersion, nullableUUIDAny(tenantID), actor.ActorID, actor.SessionID, actor.DeviceBindingID,
			targetType, targetID, targetHash, nullableUUIDAny(caseID), riskDecisionID, nonceHash,
			now.Add(-2*time.Minute), now.Add(2*time.Minute), now.Add(-time.Minute)); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO auth_step_up_token (
			  jti_hash,
			  challenge_id,
			  action_key,
			  capability,
			  registry_version,
			  session_id,
			  device_binding_id,
			  tenant_id,
			  target_hash,
			  challenge_nonce_hash,
			  status,
			  issued_at,
			  expires_at,
			  consumed_at,
			  consuming_request_id
			)
			VALUES (
			  $1,
			  $2::uuid,
			  $3,
			  $4,
			  $5,
			  $6,
			  $7::uuid,
			  $8::uuid,
			  $9,
			  $10,
			  'consumed',
			  $11,
			  $12,
			  $13,
			  $14::uuid
			)
		`, hash, challengeID, actionKey, capability, registryVersion, actor.SessionID, actor.DeviceBindingID, nullableUUIDAny(tenantID), targetHash,
			nonceHash, now.Add(-90*time.Second), now.Add(2*time.Minute), now.Add(-30*time.Second), consumingRequestID)
		return err
	}
	var err error
	if tenantID != "" {
		err = db.WithTenant(ctx, pool, db.TenantContext{
			TenantID:  tenantID,
			RequestID: storeTestRequest,
			ActorID:   "tenant-member:" + actor.ActorID,
		}, insert)
	} else {
		err = db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
			TenantID:  db.PlatformTenantID,
			Action:    "auth.two_person.proof_fixture",
			RequestID: storeTestRequest,
			ActorID:   "platform-member:" + actor.ActorID,
		}, insert)
	}
	if err != nil {
		t.Fatalf("insert consumed two-person step-up proof for %s: %v", actionKey, err)
	}
	return challengeID
}

func twoPersonTenantTargetHash(t *testing.T, ctx context.Context, actionKey string, actorID string, tenantID string) string {
	t.Helper()
	hash, err := ComputeTargetHash(ctx, targetHashTestPepperProvider(), Target{
		ActionKey:  actionKey,
		ActorID:    actorID,
		Binding:    TargetBindingTenant,
		TargetType: "tenant",
		TargetID:   tenantID,
		TenantID:   tenantID,
	})
	if err != nil {
		t.Fatalf("ComputeTargetHash: %v", err)
	}
	return hash.Value
}

func twoPersonCaseTargetHash(t *testing.T, ctx context.Context, actionKey string, actorID string, caseID string) string {
	t.Helper()
	hash, err := ComputeTargetHash(ctx, targetHashTestPepperProvider(), Target{
		ActionKey:  actionKey,
		ActorID:    actorID,
		Binding:    TargetBindingCase,
		TargetType: "platform_case",
		TargetID:   caseID,
		CaseID:     caseID,
	})
	if err != nil {
		t.Fatalf("ComputeTargetHash case target: %v", err)
	}
	return hash.Value
}

func twoPersonApprovalTargetHash(t *testing.T, ctx context.Context, actorID string, approvalID string, tenantID string) string {
	t.Helper()
	hash, err := ComputeTargetHash(ctx, targetHashTestPepperProvider(), Target{
		ActionKey:  StepUpActionTwoPersonApprove,
		ActorID:    actorID,
		Binding:    TargetBindingResource,
		TargetType: "two_person_approval",
		TargetID:   approvalID,
		TenantID:   tenantID,
	})
	if err != nil {
		t.Fatalf("ComputeTargetHash approval target: %v", err)
	}
	return hash.Value
}

func assertTwoPersonActiveApprovalCount(t *testing.T, ctx context.Context, pool db.Beginner, actionKey string, targetHash string, requesterID string, tenantID string, want int) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  tenantID,
		RequestID: storeTestRequest,
		ActorID:   "service:two-person-test",
	}, func(ctx context.Context, tx db.Tx) error {
		var count int
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM auth_two_person_approval
			WHERE action_key = $1
			  AND target_hash = $2
			  AND requester_actor_id = $3::uuid
			  AND status IN ('requested', 'pending_approval', 'approved')
		`, actionKey, targetHash, requesterID).Scan(&count); err != nil {
			return err
		}
		if count != want {
			t.Fatalf("active approval rows = %d, want %d", count, want)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("count active two-person approvals: %v", err)
	}
}

func assertTwoPersonApprovalVisibleOnlyInTenant(t *testing.T, ctx context.Context, pool db.Beginner, approvalID string, allowedTenant string, deniedTenant string) {
	t.Helper()
	assertTwoPersonApprovalCountInTenant(t, ctx, pool, approvalID, allowedTenant, 1)
	assertTwoPersonApprovalCountInTenant(t, ctx, pool, approvalID, deniedTenant, 0)
}

func assertTwoPersonApprovalCountInTenant(t *testing.T, ctx context.Context, pool db.Beginner, approvalID string, tenantID string, want int) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  tenantID,
		RequestID: storeTestRequest,
		ActorID:   "service:two-person-test",
	}, func(ctx context.Context, tx db.Tx) error {
		var count int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM auth_two_person_approval WHERE request_id = $1::uuid", approvalID).Scan(&count); err != nil {
			return err
		}
		if count != want {
			t.Fatalf("tenant %s approval rows = %d, want %d", tenantID, count, want)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("count two-person approval in tenant %s: %v", tenantID, err)
	}
}

func assertTwoPersonSecurityEventCount(t *testing.T, ctx context.Context, pool db.Beginner, eventID string, tenantID string, want int) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  tenantID,
		RequestID: storeTestRequest,
		ActorID:   "service:two-person-test",
	}, func(ctx context.Context, tx db.Tx) error {
		var count int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM auth_security_event WHERE event_id = $1::uuid", eventID).Scan(&count); err != nil {
			return err
		}
		if count != want {
			t.Fatalf("security event rows = %d, want %d", count, want)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("count two-person security event: %v", err)
	}
}

func assertTwoPersonSecurityEventPayloadExcludesProofEvidence(t *testing.T, ctx context.Context, pool db.Beginner, eventID string, tenantID string) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  tenantID,
		RequestID: storeTestRequest,
		ActorID:   "service:two-person-test",
	}, func(ctx context.Context, tx db.Tx) error {
		var payload string
		if err := tx.QueryRow(ctx, "SELECT safe_payload::text FROM auth_security_event WHERE event_id = $1::uuid", eventID).Scan(&payload); err != nil {
			return err
		}
		for _, forbidden := range []string{
			"approver_step_up",
			"requester_step_up",
			"jti_hash",
			"proof_token",
			"token_jti",
		} {
			if strings.Contains(payload, forbidden) {
				t.Fatalf("security event payload for %s contains forbidden proof evidence marker %q: %s", eventID, forbidden, payload)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("read two-person security event payload: %v", err)
	}
}

func assertTwoPersonApprovalStatus(t *testing.T, ctx context.Context, pool db.Beginner, approvalID string, tenantID string, want string) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  tenantID,
		RequestID: storeTestRequest,
		ActorID:   "service:two-person-test",
	}, func(ctx context.Context, tx db.Tx) error {
		var status string
		if err := tx.QueryRow(ctx, "SELECT status FROM auth_two_person_approval WHERE request_id = $1::uuid", approvalID).Scan(&status); err != nil {
			return err
		}
		if status != want {
			t.Fatalf("approval status = %s, want %s", status, want)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("read two-person approval status: %v", err)
	}
}

func assertTwoPersonCaseApprovalCountForActor(t *testing.T, ctx context.Context, pool db.Beginner, approvalID string, actorID string, want int) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.two_person.case_rls_test",
		RequestID: storeTestRequest,
		ActorID:   actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var count int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM auth_two_person_approval WHERE request_id = $1::uuid", approvalID).Scan(&count); err != nil {
			return err
		}
		if count != want {
			t.Fatalf("platform actor %s approval rows = %d, want %d", actorID, count, want)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("count case approval for actor %s: %v", actorID, err)
	}
}

func assertTwoPersonCaseProofUseCountForActor(t *testing.T, ctx context.Context, pool db.Beginner, approvalID string, actorID string, want int) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.two_person.case_proof_use_rls_test",
		RequestID: storeTestRequest,
		ActorID:   actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var count int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM auth_two_person_approval_proof_use WHERE request_id = $1::uuid", approvalID).Scan(&count); err != nil {
			return err
		}
		if count != want {
			t.Fatalf("platform actor %s proof-use rows = %d, want %d", actorID, count, want)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("count case proof-use rows for actor %s: %v", actorID, err)
	}
}

func assertTwoPersonApprovalAbsent(t *testing.T, ctx context.Context, pool db.Beginner, approvalID string, tenantID string) {
	t.Helper()
	assertTwoPersonApprovalCountInTenant(t, ctx, pool, approvalID, tenantID, 0)
}

func setTwoPersonApprovalStatus(t *testing.T, ctx context.Context, pool db.Beginner, approvalID string, tenantID string, status string) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  tenantID,
		RequestID: storeTestRequest,
		ActorID:   "service:two-person-test",
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, "UPDATE auth_two_person_approval SET status = $2 WHERE request_id = $1::uuid", approvalID, status)
		return err
	})
	if err != nil {
		t.Fatalf("set two-person approval status: %v", err)
	}
}

func setTwoPersonChallengeNonceHash(t *testing.T, ctx context.Context, pool db.Beginner, challengeID string, tenantID string, nonceHash string) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  tenantID,
		RequestID: storeTestRequest,
		ActorID:   "service:two-person-test",
	}, func(ctx context.Context, tx db.Tx) error {
		tag, err := tx.Exec(ctx, "UPDATE auth_step_up_challenge SET challenge_nonce_hash = $2 WHERE id = $1::uuid", challengeID, nonceHash)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("challenge %s not found", challengeID)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("set two-person challenge nonce hash: %v", err)
	}
}
