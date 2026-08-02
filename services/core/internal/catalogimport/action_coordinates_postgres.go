package catalogimport

import (
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zapna/core/internal/db"
)

func actionCoordinateFactsFromDB(row db.ReadCatalogImportActionCoordinatesRow) actionCoordinateFacts {
	facts := actionCoordinateFacts{
		ImportRunID: postgresUUIDString(row.ImportRunID), ImportRunVersion: uint64(row.ImportRunVersion),
		SelectedEvidenceCount: row.SelectedEvidenceCount, SelectedApplyLedgerCount: row.SelectedApplyLedgerCount, LinkedReceiptCount: row.LinkedReceiptCount,
		ApprovedEvidenceRef: actionText(row.ApprovedEvidenceRef), ApprovalEvidenceHash: actionText(row.ApprovedEvidenceHash), CatalogPublishRowsHash: actionText(row.CatalogPublishRowsHash),
		EvidenceImportRunVersion: actionInt8(row.EvidenceImportRunVersion), EvidencePreviewHash: actionText(row.EvidencePreviewHash), EvidenceDecisionSetHash: actionText(row.EvidenceDecisionSetHash), EvidenceProvenanceHash: actionText(row.EvidenceProvenanceHash), EvidenceIdentityBindingSetHash: actionText(row.EvidenceIdentityBindingSetHash), EvidenceApplyLedgerID: postgresUUIDString(row.EvidenceApplyLedgerID),
		ApplyLedgerID: postgresUUIDString(row.ApplyLedgerID), ApplyImportRunID: postgresUUIDString(row.ApplyImportRunID), ApplyImportRunVersion: actionInt8(row.ApplyImportRunVersion), ApplyState: actionText(row.ApplyState), ApplyLedgerVersion: actionInt8(row.ApplyLedgerVersion), AttemptFenceDigest: actionText(row.AttemptFenceDigest), ApprovedPreviewHash: actionText(row.ApprovedPreviewHash), ApprovedDecisionSetHash: actionText(row.ApprovedDecisionSetHash), ApprovedProvenanceHash: actionText(row.ApprovedProvenanceHash), ApprovedRowCount: actionInt4Ptr(row.ApprovedRowCount), CreatedProductCount: actionInt4Ptr(row.CreatedProductCount), UpdatedListingCount: actionInt4Ptr(row.UpdatedListingCount), UpdatedStockCount: actionInt4Ptr(row.UpdatedStockCount), StockRebaseExceptionCount: actionInt4Ptr(row.StockRebaseExceptionCount), ApprovedIdentityBindingSetHash: actionText(row.ApprovedIdentityBindingSetHash), CatalogPublishInputHash: actionText(row.CatalogPublishInputHash), ApplyBeforeHash: actionText(row.ApplyBeforeHash), ApplyAfterHash: actionText(row.ApplyAfterHash), CatalogPublishLedgerID: postgresUUIDString(row.CatalogPublishLedgerID),
		ReceiptPublishLedgerID: postgresUUIDString(row.ReceiptPublishLedgerID), ReceiptApplyLedgerID: postgresUUIDString(row.ReceiptApplyLedgerID), ReceiptSourceImportRunID: postgresUUIDString(row.ReceiptSourceImportRunID), ReceiptClassification: actionText(row.ReceiptClassification), ReceiptIdentityBindingSetHash: actionText(row.ReceiptIdentityBindingSetHash), ReceiptCatalogPublishInputHash: actionText(row.ReceiptCatalogPublishInputHash), ReceiptBeforeHash: actionText(row.ReceiptBeforeHash), ReceiptAfterHash: actionText(row.ReceiptAfterHash), ReceiptApprovedRowCount: actionInt4Ptr(row.ReceiptApprovedRowCount), ReceiptProductCreatedCount: actionInt4Ptr(row.ReceiptProductCreatedCount), ReceiptListingUpdatedCount: actionInt4Ptr(row.ReceiptListingUpdatedCount), ReceiptListingFanoutUpdatedCount: actionInt4Ptr(row.ReceiptListingFanoutUpdatedCount), ReceiptStockCreatedCount: actionInt4Ptr(row.ReceiptStockCreatedCount), ReceiptStockUpdatedCount: actionInt4Ptr(row.ReceiptStockUpdatedCount), ReceiptListingRowCount: actionInt4Ptr(row.ReceiptListingRowCount), ReceiptStockRowCount: actionInt4Ptr(row.ReceiptStockRowCount), ReceiptAgreementValid: row.ReceiptAgreementValid,
		StoredRecordCount: row.StoredRecordCount, StoredCompletedCount: row.StoredCompletedCount, StoredResponseHash: actionText(row.StoredResponseHash), StoredPayloadValid: row.StoredPayloadValid, AuditCount: row.AuditCount, AuditPayloadValid: row.AuditPayloadValid, ActorAgreementValid: row.ActorAgreementValid,
	}
	return facts
}

func actionText(value pgtype.Text) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func actionInt8(value pgtype.Int8) uint64 {
	if !value.Valid || value.Int64 <= 0 {
		return 0
	}
	return uint64(value.Int64)
}

func actionInt4Ptr(value pgtype.Int4) *int32 {
	if !value.Valid {
		return nil
	}
	result := value.Int32
	return &result
}
