package importparser

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
)

var parserVersionPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

func NewParserIdentity(version string, dictionaryVersion HeaderDictionaryVersion) (ParserIdentity, error) {
	if !parserVersionPattern.MatchString(version) || dictionaryVersion == "" {
		return ParserIdentity{}, errors.New("import_parser.parser_identity_invalid")
	}
	sum := sha256.Sum256([]byte("v2-033-parser-identity\x00" + version + "\x00" + string(dictionaryVersion)))
	return ParserIdentity{
		Version:     ParserVersion(version),
		Fingerprint: ParserFingerprint("sha256:" + hex.EncodeToString(sum[:])),
	}, nil
}

func NewKindParserIdentity(version string, dictionaryVersion HeaderDictionaryVersion, kind ImportKind) (ParserIdentity, error) {
	requirement, ok := mrpRequirementFor(kind)
	if !parserVersionPattern.MatchString(version) || dictionaryVersion == "" || !ok {
		return ParserIdentity{}, errors.New("import_parser.parser_identity_invalid")
	}
	sum := sha256.Sum256([]byte("v2-033-kind-parser-identity\x00" + version + "\x00" + string(dictionaryVersion) + "\x00" + string(kind) + "\x00" + string(requirement)))
	return ParserIdentity{
		Version:        ParserVersion(version),
		Fingerprint:    ParserFingerprint("sha256:" + hex.EncodeToString(sum[:])),
		ImportKind:     kind,
		MRPRequirement: requirement,
	}, nil
}

func RowHash(evidence RowEvidence) (EvidenceDigest, error) {
	if evidence.SourceSheet == "" {
		return "", NewFieldError(ProblemUnsupportedFileType, "source_sheet", "missing_source_sheet")
	}
	if evidence.SourceRow == 0 {
		return "", NewFieldError(ProblemNoDataRows, "source_row", "row_must_be_one_based")
	}
	if len(evidence.OriginalHeaders) != len(evidence.RawValues) {
		return "", NewFieldError(ProblemDuplicateHeaders, "raw_values", "header_value_alignment")
	}
	payload := struct {
		SourceSheet            string   `json:"source_sheet"`
		SourceRow              uint64   `json:"source_row"`
		OrderedOriginalHeaders []string `json:"ordered_original_headers"`
		AlignedRawValues       []string `json:"aligned_raw_values"`
	}{
		SourceSheet:            evidence.SourceSheet,
		SourceRow:              evidence.SourceRow,
		OrderedOriginalHeaders: slices.Clone(evidence.OriginalHeaders),
		AlignedRawValues:       slices.Clone(evidence.RawValues),
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", errors.New("import_parser.row_evidence_encoding_failed")
	}
	return EvidenceDigest(hashBytes(encoded)), nil
}

func CandidateDigest(identity ParserIdentity, candidates []AdvisoryCandidate) (CandidateEvidenceDigest, error) {
	if identity.Version == "" || identity.Fingerprint == "" {
		return "", errors.New("import_parser.parser_identity_invalid")
	}
	payload := struct {
		ParserVersion     ParserVersion       `json:"parser_version"`
		ParserFingerprint ParserFingerprint   `json:"parser_fingerprint"`
		ImportKind        ImportKind           `json:"import_kind,omitempty"`
		MRPRequirement    MRPRequirement       `json:"mrp_requirement,omitempty"`
		Candidates        []AdvisoryCandidate `json:"candidates"`
	}{
		ParserVersion:     identity.Version,
		ParserFingerprint: identity.Fingerprint,
		ImportKind:        identity.ImportKind,
		MRPRequirement:    identity.MRPRequirement,
		Candidates:        slices.Clone(candidates),
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", errors.New("import_parser.candidate_encoding_failed")
	}
	return CandidateEvidenceDigest(hashBytes(encoded)), nil
}

func hashBytes(value []byte) string {
	sum := sha256.Sum256(value)
	return "sha256:" + hex.EncodeToString(sum[:])
}
