package api_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/buildinfo"
	"github.com/zapna/core/internal/importparser"
)

func TestOpenAPIV2033EnumsMatchImportParserRuntime(t *testing.T) {
	doc, err := api.BuildOpenAPIDocument(buildinfo.Info{
		Service: "core", Version: "v1", Owner: "Backend/SRE",
		BuildSHA: "abc1234", SchemaVersion: "core.v1",
	})
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}

	for _, test := range []struct {
		schema string
		field  string
		want   []string
	}{
		{schema: "ImportParseRunSummary", field: "state", want: stringify(importparser.RunStates())},
		{schema: "ImportParseRunSummary", field: "source_format", want: stringify(importparser.SourceFormats())},
		{schema: "ImportParseRunRow", field: "row_state", want: stringify(importparser.RowStates())},
	} {
		t.Run(test.schema+"."+test.field, func(t *testing.T) {
			got := openAPIEnum(t, doc, test.schema, test.field)
			if !slices.Equal(got, test.want) {
				t.Fatalf("%s.%s enum = %v, runtime = %v", test.schema, test.field, got, test.want)
			}
		})
	}
}

func stringify[T ~string](values []T) []string {
	result := make([]string, len(values))
	for index, value := range values {
		result[index] = string(value)
	}
	return result
}

func openAPIEnum(t *testing.T, doc map[string]any, schemaName, field string) []string {
	t.Helper()
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	schema := schemas[schemaName].(map[string]any)
	property := schema["properties"].(map[string]any)[field].(map[string]any)
	if ref, ok := property["$ref"].(string); ok {
		property = schemas[strings.TrimPrefix(ref, "#/components/schemas/")].(map[string]any)
	}
	values := property["enum"].([]any)
	result := make([]string, len(values))
	for index, value := range values {
		result[index] = value.(string)
	}
	return result
}
