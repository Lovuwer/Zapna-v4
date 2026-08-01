package catalogimport

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/zapna/core/internal/catalog"
	"github.com/zapna/core/internal/importparser"
)

const (
	previewHashDomain      = "zapna.catalog-import.preview.v1"
	previewRowDomain       = "zapna.catalog-import.preview-row.v1"
	previewSummaryDomain   = "zapna.catalog-import.preview-summary.v1"
	previewCandidateDomain = "zapna.catalog-import.normalized-candidate.v1"
	approvedRowHashDomain  = "zapna.catalog-import.approved-row.v1"
	approvedRowsHashDomain = "zapna.catalog-import.approved-rows.v1"
	maxV2024StoredPaise    = int64(1<<31 - 1)
)

type IssueCode string

const (
	IssueMissingRequiredField    IssueCode = "catalog_import.missing_required_field"
	IssueDuplicateIdentity       IssueCode = "catalog_import.duplicate_identity"
	IssueMissingPrice            IssueCode = "catalog_import.missing_price"
	IssueMissingStock            IssueCode = "catalog_import.missing_stock"
	IssueSuspiciousUnit          IssueCode = "catalog_import.suspicious_unit"
	IssuePriceAboveMRP           IssueCode = "catalog_import.price_above_mrp"
	IssueUnsafeImage             IssueCode = "catalog_import.unsafe_image"
	IssueInactiveRow             IssueCode = "catalog_import.inactive_row"
	IssueStockObservationFailure IssueCode = "catalog_import.stock_observation_failure"
)

func IssueCodes() []IssueCode {
	return []IssueCode{
		IssueMissingRequiredField,
		IssueDuplicateIdentity,
		IssueMissingPrice,
		IssueMissingStock,
		IssueSuspiciousUnit,
		IssuePriceAboveMRP,
		IssueUnsafeImage,
		IssueInactiveRow,
		IssueStockObservationFailure,
	}
}

func (code IssueCode) Valid() bool {
	switch code {
	case IssueMissingRequiredField,
		IssueDuplicateIdentity,
		IssueMissingPrice,
		IssueMissingStock,
		IssueSuspiciousUnit,
		IssuePriceAboveMRP,
		IssueUnsafeImage,
		IssueInactiveRow,
		IssueStockObservationFailure:
		return true
	default:
		return false
	}
}

type CandidateField string

const (
	CandidateFieldProductName        CandidateField = "product_name"
	CandidateFieldItemCode           CandidateField = "item_code"
	CandidateFieldBarcode            CandidateField = "barcode"
	CandidateFieldBrand              CandidateField = "brand"
	CandidateFieldCategoryHint       CandidateField = "category_hint"
	CandidateFieldTaxHint            CandidateField = "tax_hint"
	CandidateFieldCatalogKind        CandidateField = "catalog_kind"
	CandidateFieldPackSize           CandidateField = "pack_size"
	CandidateFieldUnitOfMeasure      CandidateField = "unit_of_measure"
	CandidateFieldSellingPricePaise  CandidateField = "selling_price_paise"
	CandidateFieldMRPPaise           CandidateField = "mrp_paise"
	CandidateFieldStockQuantity      CandidateField = "stock_quantity"
	CandidateFieldActive             CandidateField = "active"
	CandidateFieldImageUploadID      CandidateField = "image_upload_id"
	CandidateFieldPrimaryImageState  CandidateField = "primary_image_state"
	CandidateFieldImageReadinessHash CandidateField = "image_readiness_hash"
)

func (field CandidateField) Valid() bool {
	switch field {
	case CandidateFieldProductName,
		CandidateFieldItemCode,
		CandidateFieldBarcode,
		CandidateFieldBrand,
		CandidateFieldCategoryHint,
		CandidateFieldTaxHint,
		CandidateFieldCatalogKind,
		CandidateFieldPackSize,
		CandidateFieldUnitOfMeasure,
		CandidateFieldSellingPricePaise,
		CandidateFieldMRPPaise,
		CandidateFieldStockQuantity,
		CandidateFieldActive,
		CandidateFieldImageUploadID,
		CandidateFieldPrimaryImageState,
		CandidateFieldImageReadinessHash:
		return true
	default:
		return false
	}
}

type NormalizedCandidate struct {
	Fields map[CandidateField]string `json:"fields"`
}

type RowCoordinate struct {
	SourceSheetName string `json:"source_sheet_name"`
	SourceRowNumber uint64 `json:"source_row_number"`
	StagedRowID     string `json:"staged_row_id"`
	RowSHA256       string `json:"row_sha256"`
}

type MappingProfileBinding struct {
	ProfileID string `json:"profile_id"`
	Version   uint64 `json:"version"`
}

type StockMutationMode string

const (
	StockMutationModeApply       StockMutationMode = "apply_stock"
	StockMutationModeCatalogOnly StockMutationMode = "catalog_only"
)

func (mode StockMutationMode) Valid() bool {
	return mode == StockMutationModeApply || mode == StockMutationModeCatalogOnly
}

type PreviewRow struct {
	Coordinate RowCoordinate `json:"coordinate"`
	// DecisionID is an internal persistence coordinate. It is intentionally
	// omitted from the JSON preview contract; approval uses it to match each
	// accepted row to exactly one frozen identity binding.
	DecisionID          string                 `json:"-"`
	Candidate           NormalizedCandidate    `json:"candidate"`
	Issues              []IssueCode            `json:"issues"`
	DuplicateCandidates []RowCoordinate        `json:"duplicate_candidates,omitempty"`
	Decision            RowDecision            `json:"decision"`
	DecisionVersion     uint64                 `json:"decision_version"`
	Observation         *ObservationProvenance `json:"observation,omitempty"`
	ApprovedRowHash     string                 `json:"approved_row_hash,omitempty"`
}

type PreviewInput struct {
	TenantID          string                 `json:"tenant_id"`
	StoreID           string                 `json:"store_id"`
	OutletID          string                 `json:"outlet_id"`
	ParseRunID        string                 `json:"parse_run_id"`
	ParseRunVersion   uint64                 `json:"parse_run_version"`
	MappingProfile    *MappingProfileBinding `json:"mapping_profile"`
	StockMutationMode StockMutationMode      `json:"stock_mutation_mode"`
	Rows              []PreviewRow           `json:"rows"`
}

type PreviewSummary struct {
	Accepted            uint64 `json:"accepted"`
	NeedsReview         uint64 `json:"needs_review"`
	Rejected            uint64 `json:"rejected"`
	DuplicateCandidates uint64 `json:"duplicate_candidates"`
	MissingPrice        uint64 `json:"missing_price"`
	MissingStock        uint64 `json:"missing_stock"`
	SuspiciousUnit      uint64 `json:"suspicious_unit"`
	PriceAboveMRP       uint64 `json:"price_above_mrp"`
	UnsafeImage         uint64 `json:"unsafe_image"`
	InactiveRows        uint64 `json:"inactive_rows"`
}

type Preview struct {
	TenantID          string                 `json:"tenant_id"`
	StoreID           string                 `json:"store_id"`
	OutletID          string                 `json:"outlet_id"`
	ParseRunID        string                 `json:"parse_run_id"`
	ParseRunVersion   uint64                 `json:"parse_run_version"`
	MappingProfile    *MappingProfileBinding `json:"mapping_profile"`
	StockMutationMode StockMutationMode      `json:"stock_mutation_mode"`
	Rows              []PreviewRow           `json:"rows"`
	Summary           PreviewSummary         `json:"summary"`
	PreviewHash       string                 `json:"preview_hash"`
	ApprovedRowsHash  string                 `json:"approved_rows_hash"`
}

func BuildPreview(input PreviewInput) (Preview, error) {
	normalized, err := normalizePreviewInput(input)
	if err != nil {
		return Preview{}, err
	}
	summary := summarizePreviewRows(normalized.Rows)
	mappingFields := canonicalMappingFields(normalized.MappingProfile)
	summaryBytes, err := summary.canonicalBytes()
	if err != nil {
		return Preview{}, err
	}

	previewFields := [][]byte{
		[]byte(normalized.TenantID),
		[]byte(normalized.StoreID),
		[]byte(normalized.OutletID),
		[]byte(normalized.ParseRunID),
		uint64Bytes(normalized.ParseRunVersion),
		[]byte(normalized.StockMutationMode),
	}
	previewFields = append(previewFields, mappingFields...)
	previewFields = append(previewFields, uint64Bytes(uint64(len(normalized.Rows))))

	approvedFields := [][]byte{
		[]byte(normalized.TenantID),
		[]byte(normalized.StoreID),
		[]byte(normalized.OutletID),
		[]byte(normalized.ParseRunID),
		uint64Bytes(normalized.ParseRunVersion),
		[]byte(normalized.StockMutationMode),
	}
	approvedFields = append(approvedFields, mappingFields...)
	approvedCountIndex := len(approvedFields)
	approvedFields = append(approvedFields, nil)
	var approvedCount uint64

	for index := range normalized.Rows {
		rowBytes, rowErr := normalized.Rows[index].canonicalBytes()
		if rowErr != nil {
			return Preview{}, rowErr
		}
		previewFields = append(previewFields, rowBytes)
		if normalized.Rows[index].Decision != DecisionAccept &&
			normalized.Rows[index].Decision != DecisionEditAccept {
			continue
		}
		approvedHashFields := [][]byte{
			[]byte(normalized.TenantID),
			[]byte(normalized.StoreID),
			[]byte(normalized.OutletID),
			[]byte(normalized.ParseRunID),
			uint64Bytes(normalized.ParseRunVersion),
			[]byte(normalized.StockMutationMode),
		}
		approvedHashFields = append(approvedHashFields, mappingFields...)
		approvedHashFields = append(approvedHashFields, rowBytes)
		approvedHash, hashErr := domainHash(approvedRowHashDomain, approvedHashFields...)
		if hashErr != nil {
			return Preview{}, hashErr
		}
		normalized.Rows[index].ApprovedRowHash = approvedHash
		approvedFields = append(approvedFields, []byte(approvedHash))
		approvedCount++
	}
	previewFields = append(previewFields, summaryBytes)
	approvedFields[approvedCountIndex] = uint64Bytes(approvedCount)

	previewHash, err := domainHash(previewHashDomain, previewFields...)
	if err != nil {
		return Preview{}, err
	}
	approvedRowsHash, err := domainHash(approvedRowsHashDomain, approvedFields...)
	if err != nil {
		return Preview{}, err
	}
	return Preview{
		TenantID:          normalized.TenantID,
		StoreID:           normalized.StoreID,
		OutletID:          normalized.OutletID,
		ParseRunID:        normalized.ParseRunID,
		ParseRunVersion:   normalized.ParseRunVersion,
		MappingProfile:    cloneMappingProfile(normalized.MappingProfile),
		StockMutationMode: normalized.StockMutationMode,
		Rows:              normalized.Rows,
		Summary:           summary,
		PreviewHash:       previewHash,
		ApprovedRowsHash:  approvedRowsHash,
	}, nil
}

func NormalizeCandidate(candidate NormalizedCandidate) (NormalizedCandidate, error) {
	normalized := NormalizedCandidate{
		Fields: make(map[CandidateField]string, len(candidate.Fields)),
	}
	for field, raw := range candidate.Fields {
		if !field.Valid() {
			return NormalizedCandidate{}, invalidDomainValue("candidate_field", "unknown_field")
		}
		value, present := importparser.NormalizeText(raw)
		if !present {
			continue
		}
		switch field {
		case CandidateFieldSellingPricePaise, CandidateFieldMRPPaise:
			paise, err := catalog.ParsePaise(value)
			if err != nil || int64(paise) > maxV2024StoredPaise {
				return NormalizedCandidate{}, invalidDomainValue(string(field), "invalid_v2_024_paise")
			}
			value = strconv.FormatInt(int64(paise), 10)
		case CandidateFieldStockQuantity:
			quantity, err := importparser.NormalizeQuantity(value)
			if err != nil || quantity == nil {
				return NormalizedCandidate{}, invalidDomainValue(string(field), "invalid_quantity")
			}
			if _, err := catalog.ParseQuantity(*quantity); err != nil ||
				!strings.HasSuffix(*quantity, ".000") {
				return NormalizedCandidate{}, invalidDomainValue(string(field), "whole_pack_quantity_required")
			}
			value = *quantity
		case CandidateFieldCatalogKind:
			if !catalog.CatalogKind(value).Valid() {
				return NormalizedCandidate{}, invalidDomainValue(string(field), "invalid_catalog_kind")
			}
		case CandidateFieldPrimaryImageState:
			if !catalog.PrimaryImageState(value).Valid() {
				return NormalizedCandidate{}, invalidDomainValue(string(field), "invalid_primary_image_state")
			}
		case CandidateFieldActive:
			active, err := strconv.ParseBool(value)
			if err != nil {
				return NormalizedCandidate{}, invalidDomainValue(string(field), "invalid_active_marker")
			}
			value = strconv.FormatBool(active)
		case CandidateFieldImageUploadID:
			normalizedID, err := normalizeUUID(string(field), value)
			if err != nil {
				return NormalizedCandidate{}, err
			}
			value = normalizedID
		case CandidateFieldImageReadinessHash:
			if !validSHA256Digest(value) {
				return NormalizedCandidate{}, invalidDomainValue(string(field), "invalid_sha256")
			}
		}
		normalized.Fields[field] = value
	}
	imageState := normalized.Fields[CandidateFieldPrimaryImageState]
	imageUploadID := normalized.Fields[CandidateFieldImageUploadID]
	imageReadinessHash := normalized.Fields[CandidateFieldImageReadinessHash]
	if imageState == string(catalog.PrimaryImageStateReady) &&
		(imageUploadID == "" || imageReadinessHash == "") {
		return NormalizedCandidate{}, invalidDomainValue("image_readiness", "ready_image_evidence_required")
	}
	if imageReadinessHash != "" && imageState != string(catalog.PrimaryImageStateReady) {
		return NormalizedCandidate{}, invalidDomainValue("image_readiness_hash", "ready_state_required")
	}
	return normalized, nil
}

func normalizePreviewInput(input PreviewInput) (PreviewInput, error) {
	normalized := PreviewInput{
		ParseRunVersion:   input.ParseRunVersion,
		StockMutationMode: input.StockMutationMode,
		Rows:              make([]PreviewRow, 0, len(input.Rows)),
	}
	var err error
	if normalized.TenantID, err = normalizeUUID("tenant_id", input.TenantID); err != nil {
		return PreviewInput{}, err
	}
	if normalized.StoreID, err = normalizeUUID("store_id", input.StoreID); err != nil {
		return PreviewInput{}, err
	}
	if normalized.OutletID, err = normalizeUUID("outlet_id", input.OutletID); err != nil {
		return PreviewInput{}, err
	}
	if normalized.ParseRunID, err = normalizeUUID("parse_run_id", input.ParseRunID); err != nil {
		return PreviewInput{}, err
	}
	if input.ParseRunVersion == 0 {
		return PreviewInput{}, invalidDomainValue("parse_run_version", "zero_version")
	}
	if !input.StockMutationMode.Valid() {
		return PreviewInput{}, invalidDomainValue("stock_mutation_mode", "unknown_mode")
	}
	if len(input.Rows) == 0 {
		return PreviewInput{}, invalidDomainValue("rows", "empty_preview")
	}
	if input.MappingProfile != nil {
		profileID, normalizeErr := normalizeUUID("mapping_profile_id", input.MappingProfile.ProfileID)
		if normalizeErr != nil {
			return PreviewInput{}, normalizeErr
		}
		if input.MappingProfile.Version == 0 {
			return PreviewInput{}, invalidDomainValue("mapping_profile_version", "zero_version")
		}
		normalized.MappingProfile = &MappingProfileBinding{
			ProfileID: profileID,
			Version:   input.MappingProfile.Version,
		}
	}

	stagedIDs := make(map[string]struct{}, len(input.Rows))
	stagedCoordinates := make(map[string]RowCoordinate, len(input.Rows))
	for _, inputRow := range input.Rows {
		row, normalizeErr := normalizePreviewRow(inputRow)
		if normalizeErr != nil {
			return PreviewInput{}, normalizeErr
		}
		if _, exists := stagedIDs[row.Coordinate.StagedRowID]; exists {
			return PreviewInput{}, invalidDomainValue("staged_row_id", "duplicate_staged_row")
		}
		stagedIDs[row.Coordinate.StagedRowID] = struct{}{}
		stagedCoordinates[row.Coordinate.StagedRowID] = row.Coordinate
		stockQuantity := row.Candidate.Fields[CandidateFieldStockQuantity]
		switch normalized.StockMutationMode {
		case StockMutationModeApply:
			if (row.Decision == DecisionAccept || row.Decision == DecisionEditAccept) &&
				(stockQuantity == "" || row.Observation == nil) {
				return PreviewInput{}, invalidDomainValue("source_observation", "approved_stock_requires_provenance")
			}
		case StockMutationModeCatalogOnly:
			if stockQuantity != "" || row.Observation != nil {
				return PreviewInput{}, invalidDomainValue("stock_mutation_mode", "catalog_only_contains_stock")
			}
		}
		normalized.Rows = append(normalized.Rows, row)
	}
	for _, row := range normalized.Rows {
		for _, duplicate := range row.DuplicateCandidates {
			staged, exists := stagedCoordinates[duplicate.StagedRowID]
			if !exists || compareRowCoordinate(staged, duplicate) != 0 ||
				staged.RowSHA256 != duplicate.RowSHA256 {
				return PreviewInput{}, invalidDomainValue("duplicate_candidates", "unknown_staged_coordinate")
			}
		}
	}
	slices.SortFunc(normalized.Rows, func(left, right PreviewRow) int {
		return compareRowCoordinate(left.Coordinate, right.Coordinate)
	})
	return normalized, nil
}

func normalizePreviewRow(input PreviewRow) (PreviewRow, error) {
	coordinate, err := normalizeRowCoordinate(input.Coordinate)
	if err != nil {
		return PreviewRow{}, err
	}
	decisionID := strings.TrimSpace(input.DecisionID)
	if decisionID != "" {
		if decisionID, err = normalizeUUID("decision_id", decisionID); err != nil {
			return PreviewRow{}, err
		}
	}
	candidate, err := NormalizeCandidate(input.Candidate)
	if err != nil {
		return PreviewRow{}, err
	}
	if !input.Decision.Valid() {
		return PreviewRow{}, invalidDomainValue("decision", "unknown_decision")
	}
	if input.DecisionVersion == 0 {
		return PreviewRow{}, invalidDomainValue("decision_version", "zero_version")
	}
	issues := make([]IssueCode, 0, len(input.Issues))
	issueSet := make(map[IssueCode]struct{}, len(input.Issues))
	for _, issue := range input.Issues {
		if !issue.Valid() {
			return PreviewRow{}, invalidDomainValue("issue_code", "unknown_issue")
		}
		if _, exists := issueSet[issue]; exists {
			continue
		}
		issueSet[issue] = struct{}{}
		issues = append(issues, issue)
	}
	slices.Sort(issues)

	duplicates := make([]RowCoordinate, 0, len(input.DuplicateCandidates))
	duplicateSet := make(map[[3]string]RowCoordinate, len(input.DuplicateCandidates))
	for _, duplicate := range input.DuplicateCandidates {
		normalized, normalizeErr := normalizeRowCoordinate(duplicate)
		if normalizeErr != nil {
			return PreviewRow{}, normalizeErr
		}
		key := [3]string{normalized.SourceSheetName, strconv.FormatUint(normalized.SourceRowNumber, 10), normalized.StagedRowID}
		if prior, exists := duplicateSet[key]; exists {
			if prior.RowSHA256 != normalized.RowSHA256 {
				return PreviewRow{}, invalidDomainValue("duplicate_candidates", "conflicting_staged_hash")
			}
			continue
		}
		duplicateSet[key] = normalized
		if compareRowCoordinate(normalized, coordinate) == 0 {
			return PreviewRow{}, invalidDomainValue("duplicate_candidates", "self_reference")
		}
		duplicates = append(duplicates, normalized)
	}
	slices.SortFunc(duplicates, compareRowCoordinate)
	_, duplicateIssue := issueSet[IssueDuplicateIdentity]
	if duplicateIssue != (len(duplicates) > 0) {
		return PreviewRow{}, invalidDomainValue("duplicate_candidates", "issue_coordinate_mismatch")
	}

	var observation *ObservationProvenance
	if input.Observation != nil {
		value := *input.Observation
		if err := value.Validate(); err != nil {
			return PreviewRow{}, invalidDomainValue("source_observation", "invalid_provenance")
		}
		observation = &value
	}
	return PreviewRow{
		Coordinate:          coordinate,
		DecisionID:          decisionID,
		Candidate:           candidate,
		Issues:              issues,
		DuplicateCandidates: duplicates,
		Decision:            input.Decision,
		DecisionVersion:     input.DecisionVersion,
		Observation:         observation,
	}, nil
}

func normalizeRowCoordinate(coordinate RowCoordinate) (RowCoordinate, error) {
	trimmedSourceSheetName := strings.Trim(coordinate.SourceSheetName, " ")
	if utf8.RuneCountInString(trimmedSourceSheetName) < 1 ||
		utf8.RuneCountInString(trimmedSourceSheetName) > 128 {
		return RowCoordinate{}, invalidDomainValue("source_sheet_name", "invalid_v2_033_sheet_name")
	}
	if coordinate.SourceRowNumber == 0 {
		return RowCoordinate{}, invalidDomainValue("source_row_number", "row_must_be_one_based")
	}
	stagedRowID, err := normalizeUUID("staged_row_id", coordinate.StagedRowID)
	if err != nil {
		return RowCoordinate{}, err
	}
	if !validSHA256Digest(coordinate.RowSHA256) {
		return RowCoordinate{}, invalidDomainValue("row_sha256", "invalid_sha256")
	}
	coordinate.StagedRowID = stagedRowID
	return coordinate, nil
}

func summarizePreviewRows(rows []PreviewRow) PreviewSummary {
	var summary PreviewSummary
	for _, row := range rows {
		switch row.Decision {
		case DecisionAccept, DecisionEditAccept:
			summary.Accepted++
		case DecisionHold:
			summary.NeedsReview++
		case DecisionReject:
			summary.Rejected++
		}
		for _, issue := range row.Issues {
			switch issue {
			case IssueDuplicateIdentity:
				summary.DuplicateCandidates++
			case IssueMissingPrice:
				summary.MissingPrice++
			case IssueMissingStock:
				summary.MissingStock++
			case IssueSuspiciousUnit:
				summary.SuspiciousUnit++
			case IssuePriceAboveMRP:
				summary.PriceAboveMRP++
			case IssueUnsafeImage:
				summary.UnsafeImage++
			case IssueInactiveRow:
				summary.InactiveRows++
			}
		}
	}
	return summary
}

func (row PreviewRow) canonicalBytes() ([]byte, error) {
	coordinateBytes, err := row.Coordinate.canonicalBytes()
	if err != nil {
		return nil, err
	}
	candidateBytes, err := row.Candidate.canonicalBytes()
	if err != nil {
		return nil, err
	}
	fields := [][]byte{
		coordinateBytes,
		candidateBytes,
		uint64Bytes(uint64(len(row.Issues))),
	}
	for _, issue := range row.Issues {
		fields = append(fields, []byte(issue))
	}
	fields = append(fields, uint64Bytes(uint64(len(row.DuplicateCandidates))))
	for _, duplicate := range row.DuplicateCandidates {
		duplicateBytes, duplicateErr := duplicate.canonicalBytes()
		if duplicateErr != nil {
			return nil, duplicateErr
		}
		fields = append(fields, duplicateBytes)
	}
	fields = append(fields,
		[]byte(row.Decision),
		uint64Bytes(row.DecisionVersion),
	)
	if row.Observation == nil {
		fields = append(fields, []byte("absent"))
	} else {
		provenanceHash, hashErr := row.Observation.Hash()
		if hashErr != nil {
			return nil, hashErr
		}
		fields = append(fields, []byte("present"), []byte(provenanceHash))
	}
	return canonicalBytes(previewRowDomain, fields...)
}

func (coordinate RowCoordinate) canonicalBytes() ([]byte, error) {
	return canonicalBytes(previewRowDomain+".coordinate",
		[]byte(coordinate.SourceSheetName),
		uint64Bytes(coordinate.SourceRowNumber),
		[]byte(coordinate.StagedRowID),
		[]byte(coordinate.RowSHA256),
	)
}

func (candidate NormalizedCandidate) canonicalBytes() ([]byte, error) {
	keys := make([]CandidateField, 0, len(candidate.Fields))
	for key := range candidate.Fields {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	fields := [][]byte{uint64Bytes(uint64(len(keys)))}
	for _, key := range keys {
		fields = append(fields, []byte(key), []byte(candidate.Fields[key]))
	}
	return canonicalBytes(previewCandidateDomain, fields...)
}

func (summary PreviewSummary) canonicalBytes() ([]byte, error) {
	return canonicalBytes(previewSummaryDomain,
		uint64Bytes(summary.Accepted),
		uint64Bytes(summary.NeedsReview),
		uint64Bytes(summary.Rejected),
		uint64Bytes(summary.DuplicateCandidates),
		uint64Bytes(summary.MissingPrice),
		uint64Bytes(summary.MissingStock),
		uint64Bytes(summary.SuspiciousUnit),
		uint64Bytes(summary.PriceAboveMRP),
		uint64Bytes(summary.UnsafeImage),
		uint64Bytes(summary.InactiveRows),
	)
}

func canonicalMappingFields(binding *MappingProfileBinding) [][]byte {
	if binding == nil {
		return [][]byte{[]byte("absent"), nil, nil}
	}
	return [][]byte{
		[]byte("present"),
		[]byte(binding.ProfileID),
		uint64Bytes(binding.Version),
	}
}

func cloneMappingProfile(binding *MappingProfileBinding) *MappingProfileBinding {
	if binding == nil {
		return nil
	}
	cloned := *binding
	return &cloned
}

func compareRowCoordinate(left, right RowCoordinate) int {
	if compared := strings.Compare(left.SourceSheetName, right.SourceSheetName); compared != 0 {
		return compared
	}
	if left.SourceRowNumber < right.SourceRowNumber {
		return -1
	}
	if left.SourceRowNumber > right.SourceRowNumber {
		return 1
	}
	return strings.Compare(left.StagedRowID, right.StagedRowID)
}

func domainHash(domain string, fields ...[]byte) (string, error) {
	encoded, err := canonicalBytes(domain, fields...)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(encoded)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

func canonicalBytes(domain string, fields ...[]byte) ([]byte, error) {
	var buffer bytes.Buffer
	buffer.WriteString(domain)
	var length [4]byte
	for _, field := range fields {
		if uint64(len(field)) > math.MaxUint32 {
			return nil, invalidDomainValue("canonical_field", "field_too_large")
		}
		binary.BigEndian.PutUint32(length[:], uint32(len(field)))
		buffer.Write(length[:])
		buffer.Write(field)
	}
	return buffer.Bytes(), nil
}

func uint64Bytes(value uint64) []byte {
	return []byte(strconv.FormatUint(value, 10))
}
