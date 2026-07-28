package importparser

import (
	"slices"
	"time"
)

type RunState string

type RowState string

type SourceFormat string

type ParserVersion string

type ParserFingerprint string

type ImportKind string

const (
	ImportKindStockSheet        ImportKind = "stock_sheet"
	ImportKindFreshProduceSheet ImportKind = "fresh_produce_sheet"
)

func ImportKinds() []ImportKind {
	return []ImportKind{ImportKindStockSheet, ImportKindFreshProduceSheet}
}

func validImportKind(kind ImportKind) bool {
	return slices.Contains(ImportKinds(), kind)
}

type MRPRequirement string

const (
	MRPRequirementConditional MRPRequirement = "conditional"
	MRPRequirementOptional    MRPRequirement = "optional"
)

func mrpRequirementFor(kind ImportKind) (MRPRequirement, bool) {
	switch kind {
	case ImportKindStockSheet:
		return MRPRequirementConditional, true
	case ImportKindFreshProduceSheet:
		return MRPRequirementOptional, true
	default:
		return "", false
	}
}

type ParserIdentity struct {
	Version        ParserVersion
	Fingerprint    ParserFingerprint
	ImportKind     ImportKind
	MRPRequirement MRPRequirement
}

type ParserLimits struct {
	MaxFileBytes int64
	MaxRows      int
	MaxSheets    int
	MaxCells     int
	Timeout      time.Duration
}

func DefaultParserLimits() ParserLimits {
	return ParserLimits{
		MaxFileBytes: 50 * 1024 * 1024,
		MaxRows:      50_000,
		MaxSheets:    10,
		MaxCells:     1_000_000,
		Timeout:      300 * time.Second,
	}
}

type CandidateKey string

const (
	CandidateItemCode          CandidateKey = "item_code"
	CandidateBarcode           CandidateKey = "barcode"
	CandidateDisplayName       CandidateKey = "display_name"
	CandidateBrand             CandidateKey = "brand"
	CandidateCategory          CandidateKey = "category"
	CandidatePackSize          CandidateKey = "pack_size"
	CandidateUnit              CandidateKey = "unit"
	CandidateMRPPaise          CandidateKey = "mrp_paise"
	CandidateSellingPricePaise CandidateKey = "selling_price_paise"
	CandidateStockQuantity     CandidateKey = "stock_quantity"
	CandidateTaxHints          CandidateKey = "tax_hints"
	CandidateActiveMarker      CandidateKey = "active_marker"
	CandidateImageReference    CandidateKey = "image_reference"
)

func CandidateKeys() []CandidateKey {
	return []CandidateKey{
		CandidateItemCode,
		CandidateBarcode,
		CandidateDisplayName,
		CandidateBrand,
		CandidateCategory,
		CandidatePackSize,
		CandidateUnit,
		CandidateMRPPaise,
		CandidateSellingPricePaise,
		CandidateStockQuantity,
		CandidateTaxHints,
		CandidateActiveMarker,
		CandidateImageReference,
	}
}

func validCandidateKey(candidate CandidateKey) bool {
	return slices.Contains(CandidateKeys(), candidate)
}

type NormalizationReason string

const (
	ReasonAbsentV1             NormalizationReason = "absent_v1"
	ReasonTextV1               NormalizationReason = "text_nfc_v1"
	ReasonMoneyPaiseV1         NormalizationReason = "money_paise_v1"
	ReasonQuantityFixedScaleV1 NormalizationReason = "quantity_fixed_scale_v1"
)

type AdvisoryCandidate struct {
	Candidate       CandidateKey        `json:"candidate"`
	SourceHeader    string              `json:"source_header"`
	NormalizedValue *string             `json:"normalized_value"`
	ReasonCode      NormalizationReason `json:"reason_code"`
}

type RowEvidence struct {
	SourceSheet     string
	SourceRow       uint64
	OriginalHeaders []string
	RawValues       []string
}

type EvidenceDigest string

type CandidateEvidenceDigest string
