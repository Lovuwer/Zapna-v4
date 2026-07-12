package authz

import (
	"reflect"
	"testing"
)

func TestCapabilityImportParserContractExtendsV2026(t *testing.T) {
	want := []string{
		"import.parser.parse.start",
		"import.parser.parse.read",
		"import.parser.parse.retry",
		"import.parser.worker.parse",
		"import.parser.mapping.sample.read",
		"import.parser.publish.handoff.read",
		"import.parser.support.summary.read",
		"import.parser.raw_values.read",
	}
	if got := ImportParserCapabilities(); !reflect.DeepEqual(got, want) {
		t.Fatalf("ImportParserCapabilities() = %#v, want %#v", got, want)
	}
	constants := []string{
		CapabilityImportParserParseStart,
		CapabilityImportParserParseRead,
		CapabilityImportParserParseRetry,
		CapabilityImportParserWorkerParse,
		CapabilityImportParserMappingSampleRead,
		CapabilityImportParserPublishHandoffRead,
		CapabilityImportParserSupportSummaryRead,
		CapabilityImportParserRawValuesRead,
	}
	if !reflect.DeepEqual(constants, want) {
		t.Fatalf("import parser capability constants = %#v, want %#v", constants, want)
	}
}
