package importparser

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

const parseRunSampleMaxRows = 25

var (
	errParseRunScrubInput   = errors.New("parse-run scrub input is invalid")
	scrubEmailPattern       = regexp.MustCompile(`(?i)\b[[:alnum:]._%+-]+@[[:alnum:].-]+\.[[:alpha:]]{2,}\b`)
	scrubPhonePattern       = regexp.MustCompile(`(?:\+?91[[:space:]().-]*)?[6-9](?:[[:space:]().-]*[0-9]){9}`)
	scrubAadhaarPattern     = regexp.MustCompile(`\b[2-9](?:[ -]*[0-9]){11}\b`)
	scrubUPIPattern         = regexp.MustCompile(`(?i)\b[[:alnum:]._-]{2,}@[[:alpha:]][[:alnum:].-]{1,}\b`)
	scrubAddressPattern     = regexp.MustCompile(`(?i)\b(address|road|rd\.?|street|st\.?|lane|ln\.?|nagar|colony|sector|pincode|pin[ -]?code)\b`)
	scrubAddressUnitPattern = regexp.MustCompile(`(?i)\b(flat|house|door|plot|floor|block|building|bldg\.?)\b`)
	scrubPINPattern         = regexp.MustCompile(`\b[1-9][0-9]{5}\b`)
	scrubReferencePattern   = regexp.MustCompile(`(?i)(https?://|s3://|gs://|file://|x-amz-|signature=|signed_url|object[_ -]?key|bucket[_ -]?key)`)
	scrubObjectPattern      = regexp.MustCompile(`(?i)(?:^|[/\\])(?:private|uploads?|objects?|storage|buckets?)(?:[/\\]|$)|\.(?:csv|xlsx|xls|json|parquet)(?:[?#]|$)`)
	scrubSecretPattern      = regexp.MustCompile(`(?i)(password|passwd|api[_ -]?key|access[_ -]?token|refresh[_ -]?token|bearer[ :]|private[_ -]?key|client[_ -]?secret|otp[ :=])`)
	scrubBareSecretPattern  = regexp.MustCompile(`(?i)^(?:(?:akia|asia)[a-z0-9]{16}|aiza[a-z0-9_-]{20,}|(?:sk|pk)_(?:live|test)_[a-z0-9]{8,}|gh[pousr]_[a-z0-9]{8,}|xox[baprs]-[a-z0-9-]{8,})$`)
	scrubJWTPattern         = regexp.MustCompile(`^[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}$`)
	scrubPaymentPattern     = regexp.MustCompile(`(?i)^(?:pay|payment|order|txn|card|upi)_[a-z0-9_-]{6,}$`)
	scrubCardPattern        = regexp.MustCompile(`(?:[0-9][ -]*){13,19}`)
	scrubCodePattern        = regexp.MustCompile(`^[a-z][a-z0-9_.-]{1,127}$`)
	scrubIdentifierPattern  = regexp.MustCompile(`^[[:alnum:]][[:alnum:].:_-]{0,127}$`)
	scrubNumericPattern     = regexp.MustCompile(`^-?[0-9]+(?:\.[0-9]+)?$`)
	scrubPaisePattern       = regexp.MustCompile(`^[0-9]+$`)
	scrubQuantityPattern    = regexp.MustCompile(`^-?(?:0|[1-9][0-9]*)\.[0-9]{3}$`)
)

type ParseRunDownstreamLineage struct {
	ParseRunID     string
	UploadSHA256   string
	ParserVersion  string
	SourceFormat   SourceFormat
	ImportKind     ImportKind
	RowCountTotal  int32
	RowCountStaged int32
	RowCountError  int32
	RowRefCount    int32
}

type ParseRunSampleInput struct {
	StagedRowID      string
	SourceSheetName  string
	SourceRowNumber  int32
	SourceColumns    []string
	NormalizedValues map[string]*string
	ParserErrors     []SafeParserError
	RowHash          string
	RowState         RowState
}

type ParseRunHandoffInput struct {
	StagedRowID      string
	NormalizedValues map[string]*string
	ParserErrors     []SafeParserError
	RowHash          string
	RowState         RowState
}

type SafeDownstreamValue struct {
	Name        string `json:"name"`
	Value       string `json:"value,omitempty"`
	RemovedCode string `json:"removed_code,omitempty"`
	RemovedHash string `json:"removed_hash,omitempty"`
}

type ScrubbedSampleRow struct {
	StagedRowRef     string                `json:"staged_row_ref"`
	Headers          []SafeDownstreamValue `json:"headers"`
	Candidates       []SafeDownstreamValue `json:"candidates"`
	ParserErrorCodes []string              `json:"parser_error_codes"`
	RowHash          string                `json:"row_hash"`
}

type ParseRunSample struct {
	ParseRunID        string              `json:"parse_run_id"`
	UploadSHA256      string              `json:"upload_sha256"`
	ParserVersion     string              `json:"parser_version"`
	SourceFormat      SourceFormat        `json:"source_format"`
	ImportKind        ImportKind          `json:"import_kind"`
	RowCountStaged    int32               `json:"row_count_staged"`
	Rows              []ScrubbedSampleRow `json:"rows"`
	SampleHash        string              `json:"sample_hash"`
	InputSnapshotHash string              `json:"input_snapshot_hash"`
}

type ParseRunHandoffRow struct {
	StagedRowRef     string                `json:"staged_row_ref"`
	RowHash          string                `json:"row_hash"`
	RowState         RowState              `json:"row_state"`
	Candidates       []SafeDownstreamValue `json:"candidates"`
	ParserErrorCodes []string              `json:"parser_error_codes"`
}

type ParseRunHandoff struct {
	ParseRunID     string               `json:"parse_run_id"`
	UploadSHA256   string               `json:"upload_sha256"`
	ParserVersion  string               `json:"parser_version"`
	SourceFormat   SourceFormat         `json:"source_format"`
	ImportKind     ImportKind           `json:"import_kind"`
	RowCountTotal  int32                `json:"row_count_total"`
	RowCountStaged int32                `json:"row_count_staged"`
	RowCountError  int32                `json:"row_count_error"`
	Rows           []ParseRunHandoffRow `json:"rows"`
	HandoffHash    string               `json:"handoff_hash"`
}

func buildScrubbedSample(lineage ParseRunDownstreamLineage, inputs []ParseRunSampleInput) (ParseRunSample, error) {
	if !validDownstreamLineage(lineage) || len(inputs) > parseRunSampleMaxRows {
		return ParseRunSample{}, errParseRunScrubInput
	}
	ordered := append([]ParseRunSampleInput(nil), inputs...)
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].SourceSheetName != ordered[j].SourceSheetName {
			return ordered[i].SourceSheetName < ordered[j].SourceSheetName
		}
		if ordered[i].SourceRowNumber != ordered[j].SourceRowNumber {
			return ordered[i].SourceRowNumber < ordered[j].SourceRowNumber
		}
		return ordered[i].StagedRowID < ordered[j].StagedRowID
	})
	rows := make([]ScrubbedSampleRow, 0, len(ordered))
	for _, input := range ordered {
		if !validDownstreamRow(input.StagedRowID, input.RowHash, input.RowState) || input.SourceSheetName == "" || input.SourceRowNumber < 1 {
			return ParseRunSample{}, errParseRunScrubInput
		}
		headers := make([]SafeDownstreamValue, 0, len(input.SourceColumns))
		for index, header := range input.SourceColumns {
			if value, include := scrubDownstreamValue("source_header", header, input.RowHash, "header:"+strconv.Itoa(index), false); include {
				headers = append(headers, value)
			}
		}
		rows = append(rows, ScrubbedSampleRow{
			StagedRowRef: input.StagedRowID, Headers: headers,
			Candidates:       safeCandidates(input.NormalizedValues, input.RowHash),
			ParserErrorCodes: safeParserErrorCodes(input.ParserErrors), RowHash: input.RowHash,
		})
	}
	sample := ParseRunSample{
		ParseRunID: lineage.ParseRunID, UploadSHA256: lineage.UploadSHA256, ParserVersion: lineage.ParserVersion,
		SourceFormat: lineage.SourceFormat, ImportKind: lineage.ImportKind, RowCountStaged: lineage.RowCountStaged, Rows: rows,
	}
	sample.SampleHash = canonicalDownstreamHash(struct {
		ImportKind ImportKind          `json:"import_kind"`
		Rows       []ScrubbedSampleRow `json:"rows"`
	}{sample.ImportKind, rows})
	sample.InputSnapshotHash = canonicalDownstreamHash(struct {
		ParseRunID     string              `json:"parse_run_id"`
		UploadSHA256   string              `json:"upload_sha256"`
		ParserVersion  string              `json:"parser_version"`
		SourceFormat   SourceFormat        `json:"source_format"`
		ImportKind     ImportKind          `json:"import_kind"`
		RowCountStaged int32               `json:"row_count_staged"`
		Rows           []ScrubbedSampleRow `json:"rows"`
	}{sample.ParseRunID, sample.UploadSHA256, sample.ParserVersion, sample.SourceFormat, sample.ImportKind, sample.RowCountStaged, sample.Rows})
	return sample, nil
}

func buildStagedHandoff(lineage ParseRunDownstreamLineage, inputs []ParseRunHandoffInput) (ParseRunHandoff, error) {
	if !validDownstreamLineage(lineage) || int64(lineage.RowCountStaged) != int64(len(inputs)) || lineage.RowRefCount != lineage.RowCountStaged {
		return ParseRunHandoff{}, ErrParseRunHandoffIntegrity
	}
	ordered := append([]ParseRunHandoffInput(nil), inputs...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].StagedRowID < ordered[j].StagedRowID })
	rows := make([]ParseRunHandoffRow, 0, len(ordered))
	for _, input := range ordered {
		if !validDownstreamRow(input.StagedRowID, input.RowHash, input.RowState) || input.RowState != RowStateStaged {
			return ParseRunHandoff{}, ErrParseRunHandoffIntegrity
		}
		rows = append(rows, ParseRunHandoffRow{
			StagedRowRef: input.StagedRowID, RowHash: input.RowHash, RowState: input.RowState,
			Candidates: safeCandidates(input.NormalizedValues, input.RowHash), ParserErrorCodes: safeParserErrorCodes(input.ParserErrors),
		})
	}
	handoff := ParseRunHandoff{
		ParseRunID: lineage.ParseRunID, UploadSHA256: lineage.UploadSHA256, ParserVersion: lineage.ParserVersion,
		SourceFormat: lineage.SourceFormat, ImportKind: lineage.ImportKind, RowCountTotal: lineage.RowCountTotal, RowCountStaged: lineage.RowCountStaged,
		RowCountError: lineage.RowCountError, Rows: rows,
	}
	handoff.HandoffHash = canonicalDownstreamHash(struct {
		ParseRunID     string               `json:"parse_run_id"`
		UploadSHA256   string               `json:"upload_sha256"`
		ParserVersion  string               `json:"parser_version"`
		SourceFormat   SourceFormat         `json:"source_format"`
		ImportKind     ImportKind           `json:"import_kind"`
		RowCountTotal  int32                `json:"row_count_total"`
		RowCountStaged int32                `json:"row_count_staged"`
		RowCountError  int32                `json:"row_count_error"`
		Rows           []ParseRunHandoffRow `json:"rows"`
	}{handoff.ParseRunID, handoff.UploadSHA256, handoff.ParserVersion, handoff.SourceFormat, handoff.ImportKind, handoff.RowCountTotal, handoff.RowCountStaged, handoff.RowCountError, handoff.Rows})
	return handoff, nil
}

func safeCandidates(values map[string]*string, rowHash string) []SafeDownstreamValue {
	candidates := make([]SafeDownstreamValue, 0, len(values))
	for _, key := range CandidateKeys() {
		value, ok := values[string(key)]
		if !ok || value == nil {
			continue
		}
		if scrubbed, include := scrubDownstreamValue(string(key), *value, rowHash, "candidate:"+string(key), true); include {
			candidates = append(candidates, scrubbed)
		}
	}
	return candidates
}

func scrubDownstreamValue(name, value, rowHash, coordinate string, candidate bool) (SafeDownstreamValue, bool) {
	if name == string(CandidateImageReference) {
		return SafeDownstreamValue{}, false
	}
	value = strings.TrimSpace(value)
	code := scrubRemovalCode(name, value, candidate)
	if code == "" {
		return SafeDownstreamValue{Name: name, Value: value}, true
	}
	return SafeDownstreamValue{Name: name, RemovedCode: code, RemovedHash: removedValueHash(rowHash, coordinate, code)}, true
}

func scrubRemovalCode(name, value string, candidate bool) string {
	if value == "" {
		return "empty_removed"
	}
	if len(value) > 256 {
		return "oversized_removed"
	}
	if formulaLikeDownstreamValue(value) {
		return "formula_removed"
	}
	if scrubReferencePattern.MatchString(value) || scrubObjectPattern.MatchString(value) || referenceLikeDownstreamValue(value) {
		return "reference_removed"
	}
	if scrubSecretPattern.MatchString(value) || scrubBareSecretPattern.MatchString(value) || scrubJWTPattern.MatchString(value) || opaqueTokenLikeDownstreamValue(value) {
		return "credential_removed"
	}
	if scrubPaymentPattern.MatchString(value) {
		return "payment_removed"
	}
	validBarcode := candidate && name == string(CandidateBarcode) && validDownstreamBarcode(value)
	if scrubEmailPattern.MatchString(value) || scrubUPIPattern.MatchString(value) || addressLikeDownstreamValue(value) ||
		(!validBarcode && (scrubPhonePattern.MatchString(value) || scrubAadhaarPattern.MatchString(value) || scrubCardPattern.MatchString(value))) {
		return "pii_removed"
	}
	if !candidate {
		if safeDownstreamText(value) {
			return ""
		}
		return "invalid_text_removed"
	}
	switch CandidateKey(name) {
	case CandidateItemCode:
		if !scrubIdentifierPattern.MatchString(value) {
			return "invalid_identifier_removed"
		}
	case CandidateBarcode:
		if !validBarcode {
			return "invalid_identifier_removed"
		}
	case CandidateMRPPaise, CandidateSellingPricePaise:
		if !scrubPaisePattern.MatchString(value) {
			return "invalid_money_removed"
		}
	case CandidateStockQuantity:
		if !scrubQuantityPattern.MatchString(value) {
			return "invalid_quantity_removed"
		}
	case CandidateDisplayName, CandidateBrand, CandidateCategory, CandidatePackSize, CandidateUnit, CandidateTaxHints, CandidateActiveMarker:
		if !safeDownstreamText(value) {
			return "invalid_text_removed"
		}
	default:
		return "unsupported_candidate_removed"
	}
	return ""
}

func formulaLikeDownstreamValue(value string) bool {
	probe := strings.TrimSpace(strings.TrimPrefix(value, "\ufeff"))
	if strings.HasPrefix(probe, "'") {
		probe = strings.TrimSpace(strings.TrimPrefix(probe, "'"))
	}
	if probe == "" {
		return false
	}
	if strings.ContainsRune("=+@", rune(probe[0])) || (strings.HasPrefix(probe, "-") && !scrubNumericPattern.MatchString(probe)) {
		return true
	}
	lower := strings.ToLower(probe)
	return strings.Contains(lower, "hyperlink(") || strings.Contains(lower, "webservice(") ||
		(strings.Contains(probe, "|") && strings.Contains(probe, "!"))
}

func safeDownstreamText(value string) bool {
	for _, character := range value {
		if unicode.IsLetter(character) || unicode.IsNumber(character) || unicode.IsMark(character) || unicode.IsSpace(character) ||
			strings.ContainsRune(" .,&'()_-/+%:#", character) {
			continue
		}
		return false
	}
	return true
}

func referenceLikeDownstreamValue(value string) bool {
	normalized := strings.ReplaceAll(strings.TrimSpace(value), `\`, "/")
	if separator := strings.Index(normalized, "://"); separator > 0 {
		parsed, err := url.Parse(normalized)
		return err == nil && parsed.Scheme != "" && parsed.Host != ""
	}
	if strings.HasPrefix(normalized, "//") {
		parsed, err := url.Parse(normalized)
		return err == nil && parsed.Host != ""
	}
	if downstreamReferenceHost(normalized) {
		return true
	}
	if strings.IndexByte(normalized, '/') <= 0 {
		return false
	}
	parsed, err := url.Parse("//" + normalized)
	return err == nil && parsed.Path != "" && downstreamReferenceHost(parsed.Hostname())
}

func downstreamReferenceHost(host string) bool {
	if net.ParseIP(host) != nil {
		return true
	}
	labels := strings.Split(host, ".")
	if len(labels) < 2 {
		return false
	}
	for index, label := range labels {
		if label == "" || len(label) > 63 || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return false
		}
		for _, character := range label {
			if (character < 'a' || character > 'z') && (character < 'A' || character > 'Z') &&
				(character < '0' || character > '9') && character != '-' {
				return false
			}
		}
		if index == len(labels)-1 {
			if len(label) < 2 {
				return false
			}
			for _, character := range label {
				if (character < 'a' || character > 'z') && (character < 'A' || character > 'Z') {
					return false
				}
			}
		}
	}
	return true
}

func addressLikeDownstreamValue(value string) bool {
	return scrubAddressPattern.MatchString(value) ||
		(scrubAddressUnitPattern.MatchString(value) && scrubPINPattern.MatchString(value)) ||
		(scrubPINPattern.MatchString(value) && strings.Contains(value, ","))
}

func opaqueTokenLikeDownstreamValue(value string) bool {
	if len(value) < 32 || strings.IndexFunc(value, unicode.IsSpace) >= 0 {
		return false
	}
	classes := 0
	seenLower, seenUpper, seenDigit := false, false, false
	distinct := make(map[rune]struct{}, len(value))
	for _, character := range value {
		switch {
		case character >= 'a' && character <= 'z':
			seenLower = true
		case character >= 'A' && character <= 'Z':
			seenUpper = true
		case character >= '0' && character <= '9':
			seenDigit = true
		case character == '-' || character == '_' || character == '.' || character == ':':
			continue
		default:
			return false
		}
		distinct[character] = struct{}{}
	}
	for _, present := range []bool{seenLower, seenUpper, seenDigit} {
		if present {
			classes++
		}
	}
	return classes == 3 && len(distinct) >= 16
}

func validDownstreamBarcode(value string) bool {
	if len(value) == 4 || len(value) == 5 {
		return digitsOnly(value)
	}
	if len(value) != 8 && len(value) != 12 && len(value) != 13 && len(value) != 14 {
		return false
	}
	if !digitsOnly(value) {
		return false
	}
	sum := 0
	for index, position := len(value)-2, 0; index >= 0; index, position = index-1, position+1 {
		multiplier := 1
		if position%2 == 0 {
			multiplier = 3
		}
		sum += int(value[index]-'0') * multiplier
	}
	return int(value[len(value)-1]-'0') == (10-sum%10)%10
}

func digitsOnly(value string) bool {
	for _, character := range value {
		if character < '0' || character > '9' {
			return false
		}
	}
	return value != ""
}

func safeParserErrorCodes(values []SafeParserError) []string {
	codes := make([]string, 0, len(values))
	for _, value := range values {
		if strings.HasPrefix(value.Code, "import_parser.") && scrubCodePattern.MatchString(value.Code) && !slices.Contains(codes, value.Code) {
			codes = append(codes, value.Code)
		}
	}
	sort.Strings(codes)
	return codes
}

func validDownstreamLineage(lineage ParseRunDownstreamLineage) bool {
	return lineage.ParseRunID != "" && strings.HasPrefix(lineage.UploadSHA256, "sha256:") && len(lineage.UploadSHA256) == 71 &&
		lineage.ParserVersion != "" && slices.Contains(SourceFormats(), lineage.SourceFormat) && validImportKind(lineage.ImportKind) && lineage.RowCountTotal >= 0 &&
		lineage.RowCountStaged >= 0 && lineage.RowCountError >= 0 && lineage.RowRefCount >= 0
}

func validDownstreamRow(id, rowHash string, state RowState) bool {
	return id != "" && strings.HasPrefix(rowHash, "sha256:") && len(rowHash) == 71 && slices.Contains(RowStates(), state)
}

func removedValueHash(rowHash, coordinate, code string) string {
	return sha256String("removed-v1\x00" + rowHash + "\x00" + coordinate + "\x00" + code)
}

func canonicalDownstreamHash(value any) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return sha256String(string(encoded))
}

func sha256String(value string) string {
	sum := sha256.Sum256([]byte(value))
	return "sha256:" + hex.EncodeToString(sum[:])
}
