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

func TestOpenAPIV2033ImportKindIsRequiredClosedRuntimeLineageOnly(t *testing.T) {
	doc, err := api.BuildOpenAPIDocument(buildinfo.Info{
		Service: "core", Version: "v1", Owner: "Backend/SRE",
		BuildSHA: "abc1234", SchemaVersion: "core.v1",
	})
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	want := stringify(importparser.ImportKinds())
	for _, schemaName := range []string{
		"ImportParseRunCreated",
		"ImportParseRunSummary",
		"ImportParseRunRowsData",
		"ImportParseRunSample",
		"ImportParseRunHandoff",
	} {
		schema := schemas[schemaName].(map[string]any)
		property, ok := schema["properties"].(map[string]any)["import_kind"].(map[string]any)
		if !ok {
			t.Errorf("%s.import_kind is missing", schemaName)
			continue
		}
		requiredValues, ok := schema["required"].([]any)
		if !ok {
			t.Errorf("%s.required is missing or malformed", schemaName)
			continue
		}
		required := stringifyAny(requiredValues)
		if !slices.Contains(required, "import_kind") {
			t.Errorf("%s.import_kind is not required: %v", schemaName, required)
		}
		resolved := property
		if ref, ok := property["$ref"].(string); ok {
			resolved = schemas[strings.TrimPrefix(ref, "#/components/schemas/")].(map[string]any)
		}
		enumValues, ok := resolved["enum"].([]any)
		if !ok {
			t.Errorf("%s.import_kind enum is missing or malformed", schemaName)
			continue
		}
		if !slices.Equal(stringifyAny(enumValues), want) ||
			property["x-zapna-enum-mode"] != "closed" {
			t.Errorf("%s.import_kind = %#v, want required exact closed runtime kinds %v", schemaName, property, want)
		}
	}
	for _, schemaName := range []string{
		"CreateImportParseRunRequest",
		"ListImportParseRunRowsRequest",
		"ImportParseRunRow",
		"ImportParseRunSampleRow",
		"ImportParseRunHandoffRow",
	} {
		candidate, exists := schemas[schemaName]
		if !exists {
			continue
		}
		schema, ok := candidate.(map[string]any)
		if !ok {
			t.Errorf("%s schema is malformed", schemaName)
			continue
		}
		properties, ok := schema["properties"].(map[string]any)
		if !ok {
			t.Errorf("%s properties are missing or malformed", schemaName)
			continue
		}
		if _, ok := properties["import_kind"]; ok {
			t.Errorf("%s must not accept or publish import_kind", schemaName)
		}
	}
}

func TestOpenAPIV2033PublishesDurableParseRunVersionOnCreateAndSummary(t *testing.T) {
	doc, err := api.BuildOpenAPIDocument(buildinfo.Info{
		Service: "core", Version: "v1", Owner: "Backend/SRE",
		BuildSHA: "abc1234", SchemaVersion: "core.v1",
	})
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	for _, schemaName := range []string{"ImportParseRunCreated", "ImportParseRunSummary"} {
		t.Run(schemaName, func(t *testing.T) {
			schema := schemas[schemaName].(map[string]any)
			properties := schema["properties"].(map[string]any)
			version, ok := properties["version"].(map[string]any)
			if !ok {
				t.Fatalf("%s.version is missing", schemaName)
			}
			if version["type"] != "integer" || version["minimum"] != float64(1) {
				t.Fatalf("%s.version = %#v, want integer minimum 1", schemaName, version)
			}
			if required, ok := schema["required"].([]any); !ok || slices.Contains(stringifyAny(required), "version") {
				t.Fatalf("%s.version must remain optional for additive compatibility: %#v", schemaName, schema["required"])
			}
		})
	}

	request := schemas["CreateImportParseRunRequest"].(map[string]any)
	if _, ok := request["properties"].(map[string]any)["version"]; ok {
		t.Fatal("CreateImportParseRunRequest must not accept a parse-run version")
	}
}

func stringify[T ~string](values []T) []string {
	result := make([]string, len(values))
	for index, value := range values {
		result[index] = string(value)
	}
	return result
}

func stringifyAny(values []any) []string {
	result := make([]string, len(values))
	for index, value := range values {
		result[index] = value.(string)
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
