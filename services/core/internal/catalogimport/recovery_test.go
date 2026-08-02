package catalogimport

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zapna/core/internal/authstepup"
	coredb "github.com/zapna/core/internal/db"
)

func TestCatalogApplyTerminalFactsAbsentRejectsEveryPartialFact(t *testing.T) {
	if !catalogApplyTerminalFactsAbsent(coredb.LockCatalogApplyRecoveryContextRow{}) {
		t.Fatal("empty terminal facts must be eligible for rollback")
	}
	tests := map[string]func(*coredb.LockCatalogApplyRecoveryContextRow){
		"created product count": func(row *coredb.LockCatalogApplyRecoveryContextRow) {
			row.CreatedProductCount = pgtype.Int4{Int32: 1, Valid: true}
		},
		"updated listing count": func(row *coredb.LockCatalogApplyRecoveryContextRow) {
			row.UpdatedListingCount = pgtype.Int4{Int32: 1, Valid: true}
		},
		"updated stock count": func(row *coredb.LockCatalogApplyRecoveryContextRow) {
			row.UpdatedStockCount = pgtype.Int4{Int32: 1, Valid: true}
		},
		"stock exception count": func(row *coredb.LockCatalogApplyRecoveryContextRow) {
			row.StockRebaseExceptionCount = pgtype.Int4{Int32: 1, Valid: true}
		},
		"before hash": func(row *coredb.LockCatalogApplyRecoveryContextRow) {
			row.BeforeHash = pgtype.Text{String: validHash(), Valid: true}
		},
		"after hash": func(row *coredb.LockCatalogApplyRecoveryContextRow) {
			row.AfterHash = pgtype.Text{String: validHash(), Valid: true}
		},
		"applied time": func(row *coredb.LockCatalogApplyRecoveryContextRow) { row.AppliedAt = pgtype.Timestamptz{Valid: true} },
		"publish ledger": func(row *coredb.LockCatalogApplyRecoveryContextRow) {
			row.CatalogPublishLedgerID = pgtype.UUID{Bytes: [16]byte{1}, Valid: true}
		},
		"publish input hash": func(row *coredb.LockCatalogApplyRecoveryContextRow) {
			row.CatalogPublishInputHash = pgtype.Text{String: validHash(), Valid: true}
		},
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			var row coredb.LockCatalogApplyRecoveryContextRow
			mutate(&row)
			if catalogApplyTerminalFactsAbsent(row) {
				t.Fatal("partial terminal facts must fail closed")
			}
		})
	}
}

func TestRepairApplyRejectsMissingProtectedAuthorization(t *testing.T) {
	service := NewService(rejectingWorkflowStore{}, StaticGuards{ApplyEnabled: true}, allowingRouteAuthorizer{})
	_, err := service.RepairApply(context.Background(), validScope(), RepairApplyCommand{
		ImportRunID: "44444444-4444-4444-8444-444444444444", ApplyLedgerID: "55555555-5555-4555-8555-555555555555",
		ExpectedRunVersion: 4, ExpectedApplyVersion: 2, RecoveryEvidenceID: "66666666-6666-4666-8666-666666666666",
		RecoveryFactDigest: validHash(), IdempotencyKey: "repair-1", Authorization: authstepup.ProtectedResourceRouteAuthorization{},
	})
	if !errors.Is(err, ProblemApprovalRequired) {
		t.Fatalf("error = %v, want protected repair denial", err)
	}
}

func TestRepairApplyRequestHashBindsClosedClassificationAndReceiptFacts(t *testing.T) {
	base := RepairApplyCommand{
		ImportRunID: "44444444-4444-4444-8444-444444444444", ApplyLedgerID: "55555555-5555-4555-8555-555555555555",
		ExpectedRunVersion: 4, ExpectedApplyVersion: 2, RecoveryEvidenceID: "66666666-6666-4666-8666-666666666666",
		RecoveryFactDigest: validHash(), Classification: recoveryClassificationCommitted,
		Agreement: ApplyLedgerIdentityAgreement{
			ApplyLedgerID: "55555555-5555-4555-8555-555555555555", IdentityBindingSetHash: validHash(),
			CatalogPublishLedgerID:  "77777777-7777-4777-8777-777777777777",
			CatalogPublishInputHash: validHash(), StoredResponseHash: validHash(),
		},
		CatalogPublishRowsHash: validHash(),
		BeforeHash:             validHash(), AfterHash: validHash(), authorizationHash: validHash(),
	}
	first, err := repairApplyRequestHash(validScope(), base)
	if err != nil {
		t.Fatal(err)
	}
	variants := []func(*RepairApplyCommand){
		func(value *RepairApplyCommand) { value.Classification = recoveryClassificationRollback },
		func(value *RepairApplyCommand) { value.RecoveryFactDigest = "sha256:" + strings.Repeat("b", 64) },
		func(value *RepairApplyCommand) {
			value.Agreement.ApplyLedgerID = "88888888-8888-4888-8888-888888888888"
		},
		func(value *RepairApplyCommand) {
			value.Agreement.IdentityBindingSetHash = "sha256:" + strings.Repeat("b", 64)
		},
		func(value *RepairApplyCommand) {
			value.Agreement.CatalogPublishLedgerID = "88888888-8888-4888-8888-888888888888"
		},
		func(value *RepairApplyCommand) {
			value.Agreement.CatalogPublishInputHash = "sha256:" + strings.Repeat("b", 64)
		},
		func(value *RepairApplyCommand) {
			value.Agreement.StoredResponseHash = "sha256:" + strings.Repeat("b", 64)
		},
		func(value *RepairApplyCommand) {
			value.CatalogPublishRowsHash = "sha256:" + strings.Repeat("b", 64)
		},
		func(value *RepairApplyCommand) { value.BeforeHash = "sha256:" + strings.Repeat("b", 64) },
		func(value *RepairApplyCommand) { value.AfterHash = "sha256:" + strings.Repeat("b", 64) },
	}
	for index, mutate := range variants {
		value := base
		mutate(&value)
		next, err := repairApplyRequestHash(validScope(), value)
		if err != nil {
			t.Fatal(err)
		}
		if next == first {
			t.Fatalf("variant %d did not alter canonical recovery hash", index)
		}
	}
}

func sealRepairFact(t *testing.T, command *RepairApplyCommand) {
	t.Helper()
	digest, err := catalogApplyRecoveryFactDigest(*command)
	if err != nil {
		t.Fatal(err)
	}
	command.RecoveryFactDigest = digest
}

func TestRepairApplyClassificationsAreClosed(t *testing.T) {
	if recoveryClassificationRollback == recoveryClassificationCommitted || recoveryClassificationRollback == recoveryClassificationAmbiguous || recoveryClassificationCommitted == recoveryClassificationAmbiguous {
		t.Fatal("recovery classifications must be distinct")
	}
	for _, value := range []string{recoveryClassificationRollback, recoveryClassificationCommitted, recoveryClassificationAmbiguous} {
		if value == "" {
			t.Fatal("recovery classification must not be empty")
		}
	}
}
