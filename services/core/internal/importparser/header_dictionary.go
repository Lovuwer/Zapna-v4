package importparser

import (
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

type HeaderDictionaryVersion string

const HeaderDictionaryVersionV1 HeaderDictionaryVersion = "v2-033-candidates-v1"

type HeaderCandidate struct {
	SourceHeader      string
	Candidates        []CandidateKey
	DictionaryVersion HeaderDictionaryVersion
}

type HeaderAnalysis struct {
	OriginalHeaders      []string
	Candidates           []HeaderCandidate
	UnknownHeaderIndexes []int
}

type HeaderDictionary struct {
	version HeaderDictionaryVersion
	aliases map[string][]CandidateKey
}

func DefaultHeaderDictionary() HeaderDictionary {
	dictionary := HeaderDictionary{version: HeaderDictionaryVersionV1, aliases: make(map[string][]CandidateKey)}
	dictionary.add(CandidateItemCode, "item code", "itemcode", "stock item", "product code", "item no", "sku", "name")
	dictionary.add(CandidateBarcode, "barcode", "plu", "ean", "gtin", "upc")
	dictionary.add(CandidateDisplayName, "itemdesc", "item desc", "item name", "stock item name", "product name", "description", "name")
	dictionary.add(CandidateBrand, "brand", "manufacturer", "company")
	dictionary.add(CandidateCategory, "category", "group", "item group", "stock group", "department")
	dictionary.add(CandidatePackSize, "pack", "packing", "pack size", "contents")
	dictionary.add(CandidateUnit, "unit", "uom", "base unit", "base units", "packing unit", "stock uom", "stock unit")
	dictionary.add(CandidateMRPPaise, "mrp", "list price", "retail price")
	dictionary.add(CandidateSellingPricePaise, "sale rate", "selling price", "standard selling rate", "rate", "price")
	dictionary.add(CandidateStockQuantity, "opening stock", "closing stock", "stock", "balance qty", "available qty", "bal", "closing balance")
	dictionary.add(CandidateTaxHints, "tax", "tax hints", "hsn", "hsn sac", "commodity code", "gst", "tax rate", "igst", "output gst")
	dictionary.add(CandidateActiveMarker, "active", "inactive", "discontinued", "active marker")
	dictionary.add(CandidateImageReference, "image", "image ref", "image reference", "image url")
	return dictionary
}

func (dictionary *HeaderDictionary) add(candidate CandidateKey, aliases ...string) {
	for _, alias := range aliases {
		identity := NormalizeHeaderIdentity(alias)
		if !slices.Contains(dictionary.aliases[identity], candidate) {
			dictionary.aliases[identity] = append(dictionary.aliases[identity], candidate)
		}
	}
}

func (dictionary HeaderDictionary) Version() HeaderDictionaryVersion { return dictionary.version }

func (dictionary HeaderDictionary) Resolve(sourceHeader string) HeaderCandidate {
	candidates := dictionary.aliases[NormalizeHeaderIdentity(sourceHeader)]
	return HeaderCandidate{
		SourceHeader:      sourceHeader,
		Candidates:        slices.Clone(candidates),
		DictionaryVersion: dictionary.version,
	}
}

func (dictionary HeaderDictionary) Analyze(headers []string) (HeaderAnalysis, error) {
	analysis := HeaderAnalysis{
		OriginalHeaders: slices.Clone(headers),
		Candidates:      make([]HeaderCandidate, 0, len(headers)),
	}
	seen := make(map[string]int, len(headers))
	for index, header := range headers {
		identity := NormalizeHeaderIdentity(header)
		if identity != "" {
			if _, exists := seen[identity]; exists {
				return HeaderAnalysis{}, NewFieldError(ProblemDuplicateHeaders, indexedField("headers", index), "normalized_header_collision")
			}
			seen[identity] = index
		}
		candidate := dictionary.Resolve(header)
		analysis.Candidates = append(analysis.Candidates, candidate)
		if len(candidate.Candidates) == 0 {
			analysis.UnknownHeaderIndexes = append(analysis.UnknownHeaderIndexes, index)
		}
	}
	return analysis, nil
}

func NormalizeHeaderIdentity(header string) string {
	header = strings.ReplaceAll(header, "\ufeff", "")
	header = norm.NFC.String(header)
	header = cases.Fold().String(header)
	header = strings.Map(func(value rune) rune {
		if unicode.IsPunct(value) || unicode.IsSymbol(value) || unicode.IsControl(value) {
			return ' '
		}
		return value
	}, header)
	return norm.NFC.String(strings.Join(strings.Fields(header), " "))
}

func indexedField(field string, index int) string {
	return field + "[" + strconv.Itoa(index) + "]"
}
