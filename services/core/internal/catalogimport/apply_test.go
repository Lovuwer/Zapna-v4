package catalogimport

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/db"
)

type recordingApplyTransaction struct {
	calls  []string
	replay bool
	failAt string
}

func (steps *recordingApplyTransaction) record(name string) error {
	steps.calls = append(steps.calls, name)
	if steps.failAt == name {
		return errors.New("injected apply failure")
	}
	return nil
}

func (steps *recordingApplyTransaction) Begin(context.Context) (SealedApplyResult, bool, error) {
	err := steps.record("idempotency_begin")
	result, resultErr := NewSealedApplyResult(200, []byte(`{"replay":true}`))
	if err == nil {
		err = resultErr
	}
	return result, steps.replay, err
}
func (steps *recordingApplyTransaction) LockApprovedInput(context.Context) error {
	if err := steps.record("lock_run_approval_ledger"); err != nil {
		return err
	}
	return steps.record("lock_approved_rows")
}
func (steps *recordingApplyTransaction) PrepareCatalog(context.Context) error {
	return steps.record("catalog_prepare")
}
func (steps *recordingApplyTransaction) RecheckCatalogIdentities(context.Context) error {
	return steps.record("catalog_recheck_identities")
}
func (steps *recordingApplyTransaction) ApplyCatalog(context.Context) error {
	return steps.record("catalog_apply")
}
func (steps *recordingApplyTransaction) LockStock(context.Context) error {
	return steps.record("stock_lock_snapshot_account")
}
func (steps *recordingApplyTransaction) RebaseStock(context.Context) error {
	return steps.record("stock_rebase")
}
func (steps *recordingApplyTransaction) FinalizeCatalog(context.Context) error {
	return steps.record("catalog_finalize")
}
func (steps *recordingApplyTransaction) LinkApplyOutcome(context.Context) error {
	return steps.record("link_apply_ledger")
}
func (steps *recordingApplyTransaction) SealResponse(context.Context) (SealedApplyResult, error) {
	if err := steps.record("seal_response"); err != nil {
		return SealedApplyResult{}, err
	}
	return NewSealedApplyResult(200, []byte(`{"applied":true}`))
}

func TestApplyTransactionPlanUsesOneOrderedOwner(t *testing.T) {
	want := []string{
		"idempotency_begin",
		"lock_run_approval_ledger",
		"lock_approved_rows",
		"catalog_prepare",
		"catalog_recheck_identities",
		"catalog_apply",
		"stock_lock_snapshot_account",
		"stock_rebase",
		"catalog_finalize",
		"link_apply_ledger",
		"seal_response",
	}
	if got := applyTransactionStageOrder(); !slices.Equal(got, want) {
		t.Fatalf("apply stage order = %v, want %v", got, want)
	}
}

func TestApplyTransactionReplayBypassesEveryWrite(t *testing.T) {
	steps := &recordingApplyTransaction{replay: true}
	result, err := runApplyTransaction(context.Background(), steps)
	if err != nil {
		t.Fatal(err)
	}
	if string(result.BodyBytes()) != `{"replay":true}` {
		t.Fatalf("body = %s", result.BodyBytes())
	}
	if !slices.Equal(steps.calls, []string{"idempotency_begin"}) {
		t.Fatalf("calls = %v, want replay-only begin", steps.calls)
	}
}

func TestApplyTransactionFailureNeverLinksOrSeals(t *testing.T) {
	steps := &recordingApplyTransaction{failAt: "stock_rebase"}
	if _, err := runApplyTransaction(context.Background(), steps); err == nil {
		t.Fatal("expected injected apply failure")
	}
	if slices.Contains(steps.calls, "catalog_finalize") ||
		slices.Contains(steps.calls, "link_apply_ledger") ||
		slices.Contains(steps.calls, "seal_response") {
		t.Fatalf("post-failure calls = %v", steps.calls)
	}
}

func TestApplyRejectsMissingProtectedAuthorizationBeforeGuardOrStore(t *testing.T) {
	store := &recordingWorkflowStore{}
	service := NewService(store, &recordingGuards{snapshot: GuardSnapshot{ApplyEnabled: true}}, allowingRouteAuthorizer{})
	_, err := service.ApplyApprovedImport(context.Background(), validScope(), ApprovedImportCommand{
		ImportRunID: "44444444-4444-4444-8444-444444444444", ApplyLedgerID: "55555555-5555-4555-8555-555555555555",
		ExpectedRunVersion: 3, ExpectedApplyVersion: 1, PreviewHash: validHash(), ApprovedRowsHash: validHash(),
		ApprovalEvidenceHash: validHash(), ProvenanceHash: validHash(), IdentityBindingSetHash: validHash(),
		IdempotencyKey: "apply-1", Authorization: authstepup.ProtectedResourceRouteAuthorization{},
	})
	if !errors.Is(err, ProblemApprovalRequired) {
		t.Fatalf("error = %v, want protected approval denial", err)
	}
	if store.approval.ImportRunID != "" {
		t.Fatal("apply reached unrelated approval recording")
	}
}

func TestApprovedImportRequestHashBindsApplyLedgerAndIdentitySet(t *testing.T) {
	base := ApprovedImportCommand{
		ImportRunID: "44444444-4444-4444-8444-444444444444", ApplyLedgerID: "55555555-5555-4555-8555-555555555555",
		ExpectedRunVersion: 3, ExpectedApplyVersion: 1, PreviewHash: validHash(), ApprovedRowsHash: validHash(),
		ApprovalEvidenceHash: validHash(), ProvenanceHash: validHash(), IdentityBindingSetHash: validHash(),
		IdempotencyKey: "apply-1", authorizationHash: validHash(),
	}
	first, err := approvedImportRequestHash(validScope(), base)
	if err != nil {
		t.Fatal(err)
	}
	variants := []func(*ApprovedImportCommand){
		func(value *ApprovedImportCommand) { value.ApplyLedgerID = "66666666-6666-4666-8666-666666666666" },
		func(value *ApprovedImportCommand) {
			value.IdentityBindingSetHash = "sha256:" + "b" + "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
		},
		func(value *ApprovedImportCommand) { value.ExpectedApplyVersion++ },
	}
	for index, mutate := range variants {
		value := base
		mutate(&value)
		next, hashErr := approvedImportRequestHash(validScope(), value)
		if hashErr != nil {
			t.Fatal(hashErr)
		}
		if next == first {
			t.Fatalf("variant %d did not alter canonical hash", index)
		}
	}
}

func TestValidApplyLockAllowsOnlyExactRecoveryFenceResume(t *testing.T) {
	applyLedgerID, _ := postgresUUID("55555555-5555-4555-8555-555555555555")
	command := ApprovedImportCommand{
		ImportRunID: "44444444-4444-4444-8444-444444444444", ApplyLedgerID: applyLedgerID.String(),
		ExpectedRunVersion: 5, ExpectedApplyVersion: 2, PreviewHash: validHash(),
		ApprovedRowsHash: validHash(), ApprovedDecisionSetHash: validHash(), CatalogPublishRowsHash: validHash(),
		ApprovalEvidenceHash: validHash(), ProvenanceHash: validHash(), IdentityBindingSetHash: validHash(),
	}
	approvedAt := pgtype.Timestamptz{Time: time.Unix(100, 0).UTC(), Valid: true}
	locked := db.LockCatalogImportApprovalAndPendingApplyRow{
		ImportRunID: commandImportUUID(t), ImportRunVersion: 5, State: string(ImportRunApproved),
		PreviewHash: pgtype.Text{String: validHash(), Valid: true}, ApprovedDecisionSetHash: pgtype.Text{String: validHash(), Valid: true},
		ProvenanceHash: pgtype.Text{String: validHash(), Valid: true}, IdentityBindingSetHash: pgtype.Text{String: validHash(), Valid: true},
		ApprovedByActorID: pgtype.Text{String: "approver", Valid: true}, ApprovedAt: approvedAt,
		ApprovedEvidenceHash: validHash(), ApprovedRowsHash: validHash(), EvidenceApprovedByActorID: "approver", EvidenceApprovedAt: approvedAt,
		EvidenceApprovedRowCount: 1, EvidenceImportRunVersion: 5, EvidencePreviewHash: validHash(), EvidenceDecisionSetHash: validHash(), EvidenceProvenanceHash: validHash(),
		EvidenceIdentityContractVersion: pgtype.Int2{Int16: 1, Valid: true}, EvidenceIdentityBindingSetHash: pgtype.Text{String: validHash(), Valid: true},
		EvidenceApplyLedgerID: applyLedgerID, ApplyLedgerID: applyLedgerID, ApplyImportRunVersion: 5, ApplyState: "pending", ApplyVersion: 2,
		AttemptFenceDigest: validHash(), ApplyIdentityContractVersion: pgtype.Int2{Int16: 1, Valid: true}, ApplyIdentityBindingSetHash: pgtype.Text{String: validHash(), Valid: true},
		ApplyAppliedByActorID: catalogApplyServiceActorID,
	}
	if !validApplyLock(command, locked, "applier", ApprovalPolicy{}) {
		t.Fatal("approved apply lock unexpectedly rejected")
	}
	if validApplyLock(command, locked, "approver", ApprovalPolicy{}) {
		t.Fatal("strict approval policy accepted the approving actor as the apply requester")
	}
	if !validApplyLock(command, locked, "approver", ApprovalPolicy{AllowCreatorApproval: true}) {
		t.Fatal("owner approval policy rejected the approving owner as the apply requester")
	}
	locked.State = string(ImportRunApplying)
	locked.ImportRunVersion = 6
	locked.ApplyImportRunVersion = 5
	command.ExpectedRunVersion = 6
	for _, test := range []struct {
		name, fence string
		want        bool
	}{
		{name: "exact", fence: validHash(), want: true},
		{name: "missing", fence: "", want: false},
		{name: "wrong", fence: "sha256:" + strings.Repeat("b", 64), want: false},
	} {
		command.ExpectedAttemptFenceDigest = test.fence
		got := validApplyLock(command, locked, "applier", ApprovalPolicy{})
		if got != test.want {
			t.Fatalf("%s fence accepted=%t want=%t", test.name, got, test.want)
		}
	}
	locked.State = string(ImportRunApproved)
	locked.ImportRunVersion = 5
	locked.ApplyImportRunVersion = 5
	command.ExpectedRunVersion = 5
	command.ExpectedAttemptFenceDigest = ""
	if !validApplyLock(command, locked, "applier", ApprovalPolicy{}) {
		t.Fatal("normal approved apply should not require recovery fence")
	}
	driftedApprovedRows := command
	driftedApprovedRows.ApprovedRowsHash = "sha256:" + strings.Repeat("c", 64)
	if validApplyLock(driftedApprovedRows, locked, "applier", ApprovalPolicy{}) {
		t.Fatal("apply lock accepted approved decision-set drift")
	}
	for _, test := range []struct {
		name   string
		mutate func(*db.LockCatalogImportApprovalAndPendingApplyRow)
	}{
		{name: "missing service actor", mutate: func(value *db.LockCatalogImportApprovalAndPendingApplyRow) { value.ApplyAppliedByActorID = "" }},
		{name: "forged service actor", mutate: func(value *db.LockCatalogImportApprovalAndPendingApplyRow) { value.ApplyAppliedByActorID = "attacker" }},
		{name: "approver service actor", mutate: func(value *db.LockCatalogImportApprovalAndPendingApplyRow) {
			value.ApprovedByActorID = pgtype.Text{String: catalogApplyServiceActorID, Valid: true}
			value.EvidenceApprovedByActorID = catalogApplyServiceActorID
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			candidate := locked
			test.mutate(&candidate)
			if validApplyLock(command, candidate, "applier", ApprovalPolicy{}) {
				t.Fatalf("%s accepted", test.name)
			}
		})
	}
}

func commandImportUUID(t *testing.T) pgtype.UUID {
	t.Helper()
	value, err := postgresUUID("44444444-4444-4444-8444-444444444444")
	if err != nil {
		t.Fatal(err)
	}
	return value
}
