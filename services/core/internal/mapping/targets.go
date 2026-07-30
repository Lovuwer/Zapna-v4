package mapping

import (
	"slices"

	"github.com/zapna/core/internal/importparser"
)

type TargetField string

const (
	TargetItemCode          TargetField = "item_code"
	TargetBarcode           TargetField = "barcode"
	TargetDisplayName       TargetField = "display_name"
	TargetBrand             TargetField = "brand"
	TargetCategory          TargetField = "category"
	TargetPackSize          TargetField = "pack_size"
	TargetUnit              TargetField = "unit"
	TargetMRPPaise          TargetField = "mrp_paise"
	TargetSellingPricePaise TargetField = "selling_price_paise"
	TargetStockQuantity     TargetField = "stock_quantity"
	TargetTaxHints          TargetField = "tax_hints"
	TargetActiveMarker      TargetField = "active_marker"
	TargetImageReference    TargetField = "image_reference"
)

var targetByCandidate = map[importparser.CandidateKey]TargetField{
	importparser.CandidateItemCode:          TargetItemCode,
	importparser.CandidateBarcode:           TargetBarcode,
	importparser.CandidateDisplayName:       TargetDisplayName,
	importparser.CandidateBrand:             TargetBrand,
	importparser.CandidateCategory:          TargetCategory,
	importparser.CandidatePackSize:          TargetPackSize,
	importparser.CandidateUnit:              TargetUnit,
	importparser.CandidateMRPPaise:          TargetMRPPaise,
	importparser.CandidateSellingPricePaise: TargetSellingPricePaise,
	importparser.CandidateStockQuantity:     TargetStockQuantity,
	importparser.CandidateTaxHints:          TargetTaxHints,
	importparser.CandidateActiveMarker:      TargetActiveMarker,
	importparser.CandidateImageReference:    TargetImageReference,
}

func TargetFields() []TargetField {
	fields := make([]TargetField, 0, len(importparser.CandidateKeys()))
	for _, candidate := range importparser.CandidateKeys() {
		fields = append(fields, targetByCandidate[candidate])
	}
	return fields
}

func (field TargetField) Valid() bool { return slices.Contains(TargetFields(), field) }

func targetForCandidate(candidate importparser.CandidateKey) (TargetField, bool) {
	target, ok := targetByCandidate[candidate]
	return target, ok
}
