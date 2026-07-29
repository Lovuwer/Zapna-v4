package observability

import (
	"bytes"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestRequestLogFieldsValidateAndScrubUnsafeValues(t *testing.T) {
	fields := CompleteRequestLogFields()
	fields["request_id"] = "11111111-1111-4111-8111-111111111111"
	fields["trace_id"] = "00-11111111111111111111111111111111-1111111111111111-01"
	fields["tenant_id_hash"] = SafeHash("tenant-a")
	fields["actor_id_hash"] = SafeHash("actor-a")
	fields["idempotency_key_hash"] = SafeHash("idem-key")

	if err := ValidateRequestLogFields(fields); err != nil {
		t.Fatalf("valid request log fields returned error: %v", err)
	}

	fields["tenant_id_hash"] = "tenant-a"
	if err := ValidateRequestLogFields(fields); err == nil {
		t.Fatalf("raw tenant hash field must be rejected")
	}

	unsafe := map[string]string{
		"Authorization":   "Bearer sk_live_1234567890abcdef",
		"customer_phone":  "+919876543210",
		"otp_attempt":     "OTP 123456",
		"provider_secret": "razorpay_secret=top-secret",
		"payment_id":      "pay_1234567890abcdef",
	}
	scrubbed := ScrubLogFields(unsafe)
	for key, value := range scrubbed {
		if ContainsUnsafeTelemetryValue(value) {
			t.Fatalf("%s was not scrubbed safely: %q", key, value)
		}
		if strings.Contains(value, "9876543210") || strings.Contains(value, "123456") || strings.Contains(value, "top-secret") {
			t.Fatalf("%s retained sensitive material: %q", key, value)
		}
	}
}

func TestRecordStorefrontLogStoresScrubbedRuntimeFields(t *testing.T) {
	ResetStorefrontRuntimeTelemetryForTest()

	fields := CompleteRequestLogFields()
	fields["request_id"] = "11111111-1111-4111-8111-111111111111"
	fields["trace_id"] = "00-11111111111111111111111111111111-1111111111111111-01"
	fields["tenant_id_hash"] = SafeHash("tenant-a")
	fields["actor_id_hash"] = SafeHash("actor-a")
	fields["idempotency_key_hash"] = SafeHash("idem-key")
	if err := RecordStorefrontLog(fields); err != nil {
		t.Fatalf("RecordStorefrontLog returned error: %v", err)
	}

	logs := RuntimeStorefrontLogFields()
	if len(logs) != 1 {
		t.Fatalf("runtime storefront logs = %#v, want one stored log", logs)
	}
	if logs[0]["request_id"] != fields["request_id"] || logs[0]["route_pattern"] != fields["route_pattern"] {
		t.Fatalf("runtime storefront log lost required fields: %#v", logs[0])
	}
}

func TestMetricDescriptorsUseExactNamesAndLowCardinalityLabels(t *testing.T) {
	if err := ValidateMetricDescriptors(RequiredMetricDescriptors()); err != nil {
		t.Fatalf("required metric descriptors returned error: %v", err)
	}

	descriptors := RequiredMetricDescriptors()
	descriptors[0].Labels = append(descriptors[0].Labels, "tenant_id")
	if err := ValidateMetricDescriptors(descriptors); err == nil {
		t.Fatalf("tenant_id metric label must be rejected")
	}
}

func TestV2029UploadMetricDescriptorsAreCompleteAndBounded(t *testing.T) {
	descriptors := RequiredMetricDescriptors()
	byName := map[string]MetricDescriptor{}
	for _, descriptor := range descriptors {
		byName[descriptor.Name] = descriptor
	}
	required := map[string][]string{
		"upload_requests_total":                {"kind", "result", "problem_code", "env"},
		"upload_finalize_rejections_total":     {"kind", "problem_code", "env"},
		"upload_scan_transitions_total":        {"kind", "state", "result", "env"},
		"upload_processing_failures_total":     {"kind", "state", "problem_code", "env"},
		"upload_ready_checks_total":            {"kind", "result", "problem_code", "env"},
		"upload_emergency_pause_active":        {"env"},
		"upload_storage_operations_total":      {"kind", "result", "problem_code", "env"},
		"upload_scan_queue_oldest_age_seconds": {"kind", "env"},
		"upload_scanner_up":                    {"env"},
		"upload_scanner_signature_age_seconds": {"env"},
		"upload_scanner_signatures_fresh":      {"env"},
		"upload_worker_lease_reclaims_total":   {"kind", "result", "env"},
	}
	for name, labels := range required {
		descriptor, ok := byName[name]
		if !ok {
			t.Fatalf("missing V2-029 upload metric descriptor %s", name)
		}
		if !sameStringSet(descriptor.Labels, labels) {
			t.Fatalf("%s labels = %v, want %v", name, descriptor.Labels, labels)
		}
	}
	for _, descriptor := range descriptors {
		if !strings.HasPrefix(descriptor.Name, "upload_") {
			continue
		}
		for _, label := range descriptor.Labels {
			for _, forbidden := range []string{"upload_id", "store_id", "outlet_id", "actor_id", "filename", "checksum", "variant_ref", "key", "url"} {
				if label == forbidden {
					t.Fatalf("%s uses forbidden upload label %s", descriptor.Name, label)
				}
			}
		}
	}
}

func TestV2029UploadMetricRecorderRejectsUnsafeOrUnboundedLabels(t *testing.T) {
	ResetStorefrontRuntimeTelemetryForTest()
	t.Cleanup(ResetStorefrontRuntimeTelemetryForTest)
	if err := RecordUploadMetric("upload_requests_total", map[string]string{
		"kind": "stock_sheet", "result": "accepted", "problem_code": "none", "env": "test",
	}); err != nil {
		t.Fatalf("RecordUploadMetric valid labels: %v", err)
	}
	if err := RecordUploadMetric("upload_requests_total", map[string]string{
		"kind": "fresh_produce_sheet", "result": "accepted", "problem_code": "none", "env": "test",
	}); err != nil {
		t.Fatalf("RecordUploadMetric fresh produce labels: %v", err)
	}
	if err := RecordUploadMetric("upload_requests_total", map[string]string{
		"kind": "stock_sheet", "result": "accepted", "problem_code": "none", "env": "test",
		"upload_id": "11111111-1111-4111-8111-111111111111",
	}); err == nil {
		t.Fatal("upload_id label accepted")
	}
	if err := RecordUploadMetric("upload_requests_total", map[string]string{
		"kind": "stock_sheet", "result": "accepted", "problem_code": "none", "env": "tenant-11111111-1111-4111-8111-111111111111",
	}); err == nil {
		t.Fatal("unbounded environment accepted")
	}
	if err := RecordUploadMetric("upload_scan_transitions_total", map[string]string{
		"kind": "stock_sheet", "state": "customer-controlled-state", "result": "clean", "env": "test",
	}); err == nil {
		t.Fatal("unbounded state accepted")
	}
	if err := RecordUploadMetric("upload_finalize_rejections_total", map[string]string{
		"kind": "stock_sheet", "problem_code": "upload.customer_supplied_code", "env": "test",
	}); err == nil {
		t.Fatal("unbounded problem code accepted")
	}
	samples := StorefrontMetricSamples()
	if len(samples) != 2 || samples[0].Name != "upload_requests_total" || samples[1].Name != "upload_requests_total" {
		t.Fatalf("upload metric samples = %#v", samples)
	}
}

func TestV2029UploadGaugeRecorderRejectsInvalidValues(t *testing.T) {
	ResetStorefrontRuntimeTelemetryForTest()
	t.Cleanup(ResetStorefrontRuntimeTelemetryForTest)
	if err := RecordUploadGauge("upload_emergency_pause_active", map[string]string{"env": "test"}, 1); err != nil {
		t.Fatalf("RecordUploadGauge valid value: %v", err)
	}
	if err := RecordUploadGauge("upload_emergency_pause_active", map[string]string{"env": "test"}, 2); err == nil {
		t.Fatal("binary upload gauge accepted value above one")
	}
	if err := RecordUploadGauge("upload_scan_queue_oldest_age_seconds", map[string]string{"kind": "stock_sheet", "env": "test"}, -1); err == nil {
		t.Fatal("upload age gauge accepted negative value")
	}
	if err := RecordUploadGauge("upload_requests_total", map[string]string{
		"kind": "stock_sheet", "result": "accepted", "problem_code": "none", "env": "test",
	}, 1); err == nil {
		t.Fatal("counter accepted through upload gauge recorder")
	}
}

func TestV2029UploadTelemetryScrubberRejectsPrivateProviderAndContentData(t *testing.T) {
	valid := map[string]string{
		"event_name": "upload.scan", "kind": "stock_sheet", "state": "scanning",
		"result": "clean", "problem_code": "none", "env": "test",
		"request_id":  "11111111-1111-4111-8111-111111111111",
		"traceparent": "00-11111111111111111111111111111111-1111111111111111-01",
	}
	if err := ValidateUploadTelemetryFields(valid); err != nil {
		t.Fatalf("valid upload telemetry rejected: %v", err)
	}
	for name, fields := range map[string]map[string]string{
		"signed URL":       {"event_name": "upload.scan", "url": "https://bucket.example.test/object?X-Amz-Signature=secret"},
		"AWS credential":   {"event_name": "upload.scan", "provider_output": "AKIA1111111111111111"},
		"content checksum": {"event_name": "upload.scan", "sha256": strings.Repeat("a", 64)},
		"sheet row":        {"event_name": "upload.scan", "sheet_row": "customer@example.com,9999999999,42"},
		"scanner reply":    {"event_name": "upload.scan", "scanner_output": "ClamAV 1.4.3/27650 Eicar-Test-Signature FOUND"},
		"image metadata":   {"event_name": "upload.scan", "exif": "GPSLatitude=19.07"},
		"actor identifier": {"event_name": "upload.scan", "actor_id": "11111111-1111-4111-8111-111111111111"},
	} {
		t.Run(name, func(t *testing.T) {
			if err := ValidateUploadTelemetryFields(fields); err == nil {
				t.Fatalf("unsafe upload telemetry accepted: %#v", fields)
			}
			scrubbed := ScrubUploadLogFields(fields)
			for key, value := range scrubbed {
				if key != "event_name" && value != "[redacted_upload_data]" {
					t.Fatalf("unsafe field was not redacted: %#v", scrubbed)
				}
			}
		})
	}
}

func TestV2033ObservabilityStructuredLogFieldsAreBounded(t *testing.T) {
	valid := map[string]string{
		"event_name":         "import_parser.run",
		"request_id":         "11111111-1111-4111-8111-111111111111",
		"traceparent":        "00-11111111111111111111111111111111-1111111111111111-01",
		"parse_run_ref":      "parse_run:22222222-2222-4222-8222-222222222222",
		"upload_ref":         "upload:33333333-3333-4333-8333-333333333333",
		"parser_version":     "v2-033-parser-v1",
		"import_kind":        "stock_sheet",
		"state":              "staged",
		"code":               "none",
		"result":             "success",
		"row_count_physical": "3",
		"row_count_staged":   "2",
		"row_count_error":    "1",
		"duration_ms":        "250",
		"digest_prefix":      "sha256:abcdef1234567890",
	}
	if err := ValidateImportParserTelemetryFields(valid); err != nil {
		t.Fatalf("valid V2-033 structured log fields returned error: %v", err)
	}

	tests := []struct {
		name  string
		key   string
		value string
	}{
		{name: "tenant ID", key: "tenant_id", value: "44444444-4444-4444-8444-444444444444"},
		{name: "raw value", key: "raw_value", value: "Tea"},
		{name: "object key", key: "object_key", value: "private/stock.csv"},
		{name: "signed URL", key: "signed_url", value: "https://example.invalid/private"},
		{name: "unsafe parse run ref", key: "parse_run_ref", value: "parse_run:customer@example.com"},
		{name: "unknown state", key: "state", value: "tenant-a"},
		{name: "unknown import kind", key: "import_kind", value: "tenant-a"},
		{name: "unknown code", key: "code", value: "customer@example.com"},
		{name: "unknown result", key: "result", value: "upload-123"},
		{name: "negative count", key: "row_count_error", value: "-1"},
		{name: "full digest", key: "digest_prefix", value: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fields := make(map[string]string, len(valid)+1)
			for key, value := range valid {
				fields[key] = value
			}
			fields[test.key] = test.value
			if err := ValidateImportParserTelemetryFields(fields); err == nil {
				t.Fatalf("unsafe field %q was accepted", test.key)
			}
		})
	}

	ResetImportParserRuntimeLogsForTest()
	t.Cleanup(ResetImportParserRuntimeLogsForTest)
	if err := RecordImportParserLogFields(valid); err != nil {
		t.Fatalf("record valid V2-033 structured log: %v", err)
	}
	recorded := RuntimeImportParserLogFields()
	if len(recorded) != 1 || recorded[0]["event_name"] != "import_parser.run" {
		t.Fatalf("recorded V2-033 logs = %#v", recorded)
	}
	recorded[0]["event_name"] = "mutated"
	if RuntimeImportParserLogFields()[0]["event_name"] != "import_parser.run" {
		t.Fatal("runtime V2-033 log reader returned mutable storage")
	}
}

func TestV2033ObservabilityStructuredLogsReachOperationalLogger(t *testing.T) {
	var output bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&output, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	fields := map[string]string{
		"event_name":         "import_parser.run",
		"request_id":         "11111111-1111-4111-8111-111111111111",
		"parse_run_ref":      "parse_run:22222222-2222-4222-8222-222222222222",
		"upload_ref":         "upload:33333333-3333-4333-8333-333333333333",
		"parser_version":     "v2-033-parser-v1",
		"state":              "staged",
		"code":               "none",
		"result":             "success",
		"row_count_physical": "3",
		"row_count_staged":   "2",
		"row_count_error":    "1",
		"duration_ms":        "250",
		"digest_prefix":      "sha256:abcdef1234567890",
	}
	if err := RecordImportParserLogFields(fields); err != nil {
		t.Fatalf("record V2-033 operational log: %v", err)
	}
	logged := output.String()
	for _, required := range []string{
		`"msg":"import_parser_event"`,
		`"event_name":"import_parser.run"`,
		`"parse_run_ref":"parse_run:22222222-2222-4222-8222-222222222222"`,
	} {
		if !strings.Contains(logged, required) {
			t.Fatalf("operational V2-033 log missing %s: %s", required, logged)
		}
	}
}

func TestStorefrontMetricDescriptorsCoverOperationalAlertSupportSignals(t *testing.T) {
	descriptors := RequiredStorefrontMetricDescriptors()
	byName := map[string]MetricDescriptor{}
	for _, descriptor := range descriptors {
		byName[descriptor.Name] = descriptor
	}

	required := map[string][]string{
		"catalog_checkout_snapshot_rejections_total":         {"reason_code"},
		"catalog_import_apply_failures_total":                {"reason_code"},
		"catalog_mrp_violation_total":                        {"reason_code"},
		"catalog_quantity_precision_rejections_total":        {"reason_code"},
		"catalog_rls_denied_total":                           {"reason_code"},
		"catalog_visibility_actions_total":                   {"action", "outcome", "reason_code"},
		"catalog_visibility_audit_failures_total":            {"reason_code"},
		"storefront_api_rls_force_enabled":                   {"table"},
		"storefront_api_catalog_snapshot_total":              {"outcome", "reason_code"},
		"storefront_api_catalog_visibility_total":            {"outcome", "action", "reason_code"},
		"storefront_api_webhook_receipt_age_seconds":         {"provider", "state", "error_code", "resolution_state", "duplicate", "route_class"},
		"storefront_api_idempotency_in_progress_age_seconds": {"scope"},
		"storefront_api_rate_limit_dependency_up":            {"traffic_class"},
		"storefront_api_audit_write_duration_seconds_bucket": {"event_class"},
		"storefront_api_audit_events_total":                  {"event_class", "risk"},
	}
	for name, labels := range required {
		descriptor, ok := byName[name]
		if !ok {
			t.Fatalf("missing Storefront operational metric descriptor %s", name)
		}
		if !sameStringSet(descriptor.Labels, labels) {
			t.Fatalf("%s labels = %#v, want %#v", name, descriptor.Labels, labels)
		}
	}
}

func TestRuntimeStorefrontMetricRecorderCoversDeclaredDescriptorsAndRejectsUndeclared(t *testing.T) {
	ResetStorefrontRuntimeTelemetryForTest()

	descriptors := RequiredStorefrontMetricDescriptors()
	if len(descriptors) == 0 {
		t.Fatalf("RequiredStorefrontMetricDescriptors returned no descriptors")
	}
	for _, descriptor := range descriptors {
		labels := storefrontMetricLabelsForTest(descriptor.Name)
		switch descriptor.Type {
		case "counter":
			if err := RecordStorefrontMetric(descriptor.Name, labels); err != nil {
				t.Fatalf("RecordStorefrontMetric(%s) returned error: %v", descriptor.Name, err)
			}
		case "histogram":
			if err := RecordStorefrontHistogram(descriptor.Name, labels, 0.12); err != nil {
				t.Fatalf("RecordStorefrontHistogram(%s) returned error: %v", descriptor.Name, err)
			}
		case "gauge":
			if err := RecordStorefrontGauge(descriptor.Name, labels, 1); err != nil {
				t.Fatalf("RecordStorefrontGauge(%s) returned error: %v", descriptor.Name, err)
			}
		default:
			t.Fatalf("unexpected Storefront metric type %s for %s", descriptor.Type, descriptor.Name)
		}
	}

	samples := StorefrontMetricSamples()
	if len(samples) != len(descriptors) {
		t.Fatalf("StorefrontMetricSamples len = %d, want %d: %#v", len(samples), len(descriptors), samples)
	}
	sampleNames := map[string]StorefrontMetricSample{}
	for _, sample := range samples {
		if sample.Count == 0 && sample.Type != "gauge" {
			t.Fatalf("sample %s has no concrete count: %#v", sample.Name, sample)
		}
		sampleNames[sample.Name] = sample
	}
	for _, descriptor := range descriptors {
		sample, ok := sampleNames[descriptor.Name]
		if !ok {
			t.Fatalf("missing concrete runtime sample for %s", descriptor.Name)
		}
		if !sameStringSet(sample.LabelNames, descriptor.Labels) {
			t.Fatalf("%s sample labels = %#v, want %#v", descriptor.Name, sample.LabelNames, descriptor.Labels)
		}
	}
	if err := RecordStorefrontMetric("storefront_api_unregistered_total", map[string]string{}); err == nil {
		t.Fatalf("undeclared Storefront metric name must be rejected")
	}
	if err := RecordStorefrontMetric("auth_step_up_denied_total", map[string]string{"action_key": "account_delete", "reason_code": "target_mismatch"}); err == nil {
		t.Fatalf("non-Storefront metric descriptor must be rejected by Storefront recorder")
	}
	if err := RecordStorefrontMetric("catalog_checkout_snapshot_rejections_total", map[string]string{"reason_code": "unbounded_runtime_value"}); err == nil {
		t.Fatalf("catalog metric recorder must reject unbounded reason codes")
	}
	if err := RecordStorefrontMetric("catalog_visibility_actions_total", map[string]string{"action": "unbounded_action", "outcome": "success", "reason_code": "updated"}); err == nil {
		t.Fatalf("catalog metric recorder must reject unbounded actions")
	}
	if err := RecordStorefrontMetric("catalog_visibility_actions_total", map[string]string{"action": "hide", "outcome": "success", "reason_code": "none"}); err != nil {
		t.Fatalf("catalog visibility success metric must accept bounded none reason: %v", err)
	}
}

func TestRuntimeStorefrontMetricRecorderStoresSamplesAndExportsPrometheus(t *testing.T) {
	ResetStorefrontRuntimeTelemetryForTest()

	counterNames := []string{
		"storefront_api_http_requests_total",
		"storefront_api_idempotency_replays_total",
		"storefront_api_idempotency_conflicts_total",
		"storefront_api_catalog_snapshot_total",
		"storefront_api_rls_denials_total",
		"storefront_api_authz_denials_total",
		"storefront_api_rate_limited_total",
		"storefront_api_webhook_receipts_total",
		"storefront_api_audit_write_failures_total",
		"storefront_api_generated_client_contract_drift_total",
		"storefront_api_rate_limit_policy_sync_total",
		"storefront_api_openapi_access_total",
	}
	for _, name := range counterNames {
		if err := RecordStorefrontMetric(name, storefrontMetricLabelsForTest(name)); err != nil {
			t.Fatalf("RecordStorefrontMetric(%s) returned error: %v", name, err)
		}
	}
	histogramNames := []string{
		"storefront_api_http_request_duration_seconds_bucket",
		"storefront_api_webhook_tenant_resolution_seconds_bucket",
	}
	for _, name := range histogramNames {
		if err := RecordStorefrontHistogram(name, storefrontMetricLabelsForTest(name), 0.12); err != nil {
			t.Fatalf("RecordStorefrontHistogram(%s) returned error: %v", name, err)
		}
	}
	if err := RecordStorefrontMetric("storefront_api_http_requests_total", map[string]string{
		"route":        "/v1/_meta/routes",
		"method":       "GET",
		"status_class": "2xx",
		"error_code":   "none",
		"audience":     "public",
		"tenant_id":    "tenant-a",
	}); err == nil {
		t.Fatalf("RecordStorefrontMetric must reject unsafe/high-cardinality labels")
	}

	samples := StorefrontMetricSamples()
	expectedSamples := len(counterNames) + len(histogramNames)
	if len(samples) != expectedSamples {
		t.Fatalf("StorefrontMetricSamples len = %d, want %d: %#v", len(samples), expectedSamples, samples)
	}
	text := StorefrontPrometheusMetricText()
	for _, required := range []string{
		`storefront_api_http_requests_total{route="/v1/_meta/routes",method="GET",status_class="2xx",error_code="none",audience="public"} 1`,
		`storefront_api_http_request_duration_seconds_bucket{route="/v1/_meta/routes",method="GET",audience="public",le="0.25"} 1`,
		`storefront_api_webhook_tenant_resolution_seconds_bucket{provider="razorpay",le="0.25"} 1`,
		`storefront_api_openapi_access_total{environment="ci",listener="internal",outcome="allowed"} 1`,
	} {
		if !strings.Contains(text, required) {
			t.Fatalf("StorefrontPrometheusMetricText missing %s in:\n%s", required, text)
		}
	}
}

func TestRuntimeStorefrontMetricRecorderEmitsOpenTelemetryInstruments(t *testing.T) {
	ResetStorefrontRuntimeTelemetryForTest()
	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	previousProvider := otel.GetMeterProvider()
	otel.SetMeterProvider(provider)
	defer otel.SetMeterProvider(previousProvider)
	defer provider.Shutdown(t.Context())

	if err := RecordStorefrontMetric("storefront_api_http_requests_total", storefrontMetricLabelsForTest("storefront_api_http_requests_total")); err != nil {
		t.Fatalf("RecordStorefrontMetric returned error: %v", err)
	}
	if err := RecordStorefrontHistogram("storefront_api_webhook_tenant_resolution_seconds_bucket", storefrontMetricLabelsForTest("storefront_api_webhook_tenant_resolution_seconds_bucket"), 0.12); err != nil {
		t.Fatalf("RecordStorefrontHistogram returned error: %v", err)
	}

	var metrics metricdata.ResourceMetrics
	if err := reader.Collect(t.Context(), &metrics); err != nil {
		t.Fatalf("Collect returned error: %v", err)
	}
	names := collectedMetricNames(metrics)
	for _, name := range []string{
		"storefront_api_http_requests_total",
		"storefront_api_webhook_tenant_resolution_seconds_bucket",
	} {
		if !slices.Contains(names, name) {
			t.Fatalf("OTel metric %s missing from collected metrics %#v", name, names)
		}
	}
}

func TestMetricsV2033ObservabilityDescriptorsAndBoundedRuntime(t *testing.T) {
	required := map[string]struct {
		typ    string
		labels []string
	}{
		"import_parser_runs_total":                    {typ: "counter", labels: []string{"import_kind", "format", "state", "code", "result"}},
		"import_parser_duration_seconds_bucket":       {typ: "histogram", labels: []string{"import_kind", "format", "result"}},
		"import_parser_rows_total":                    {typ: "counter", labels: []string{"import_kind", "result"}},
		"import_parser_security_events_total":         {typ: "counter", labels: []string{"code", "result"}},
		"import_parser_idempotency_total":             {typ: "counter", labels: []string{"code", "result"}},
		"import_parser_emergency_cancellations_total": {typ: "counter", labels: []string{"code", "result"}},
		"import_parser_sample_scrubs_total":           {typ: "counter", labels: []string{"code", "result"}},
		"import_parser_handoff_denials_total":         {typ: "counter", labels: []string{"code", "result"}},
	}
	byName := map[string]MetricDescriptor{}
	for _, descriptor := range RequiredMetricDescriptors() {
		byName[descriptor.Name] = descriptor
	}
	for name, expected := range required {
		descriptor, ok := byName[name]
		if !ok {
			t.Fatalf("missing V2-033 metric descriptor %s", name)
		}
		if descriptor.Type != expected.typ {
			t.Fatalf("%s type = %q, want %q", name, descriptor.Type, expected.typ)
		}
		if !sameStringSet(descriptor.Labels, expected.labels) {
			t.Fatalf("%s labels = %#v, want %#v", name, descriptor.Labels, expected.labels)
		}
	}

	ResetStorefrontRuntimeTelemetryForTest()
	t.Cleanup(ResetStorefrontRuntimeTelemetryForTest)
	if err := RecordStorefrontMetric("import_parser_runs_total", map[string]string{
		"import_kind": "fresh_produce_sheet",
		"format":      "xlsx",
		"state":       "parsing",
		"code":        "worker_retry",
		"result":      "retry",
	}); err != nil {
		t.Fatalf("bounded V2-033 run signal returned error: %v", err)
	}
	if err := RecordStorefrontHistogram("import_parser_duration_seconds_bucket", map[string]string{
		"import_kind": "fresh_produce_sheet",
		"format":      "xlsx",
		"result":      "success",
	}, 1.25); err != nil {
		t.Fatalf("bounded V2-033 duration signal returned error: %v", err)
	}
	if err := RecordStorefrontMetric("import_parser_rows_total", map[string]string{"import_kind": "fresh_produce_sheet", "result": "accepted"}); err == nil {
		t.Fatalf("V2-033 row metric accepted a non-row result")
	}
	for name, labels := range map[string]map[string]string{
		"missing import kind": {
			"format": "xlsx", "state": "parsing", "code": "worker_retry", "result": "retry",
		},
		"unknown import kind": {
			"import_kind": "tenant-a", "format": "xlsx", "state": "parsing", "code": "worker_retry", "result": "retry",
		},
	} {
		if err := RecordStorefrontMetric("import_parser_runs_total", labels); err == nil {
			t.Fatalf("%s was accepted", name)
		}
	}
	if err := RecordStorefrontMetric("import_parser_security_events_total", map[string]string{
		"code":      "rls_denied",
		"result":    "denied",
		"upload_id": "11111111-1111-4111-8111-111111111111",
	}); err == nil {
		t.Fatalf("V2-033 metric accepted an ID label")
	}
	if err := RecordStorefrontMetric("import_parser_security_events_total", map[string]string{
		"code":   "customer@example.com",
		"result": "blocked",
	}); err == nil {
		t.Fatalf("V2-033 metric accepted an unbounded code")
	}
	if err := RecordStorefrontMetricCount(
		"import_parser_rows_total",
		map[string]string{"import_kind": "stock_sheet", "result": "physical"},
		3,
	); err != nil {
		t.Fatalf("bounded V2-033 row count returned error: %v", err)
	}
	for _, sample := range StorefrontMetricSamples() {
		if sample.Name == "import_parser_rows_total" && sample.Labels["import_kind"] == "stock_sheet" && sample.Labels["result"] == "physical" && sample.Count != 3 {
			t.Fatalf("V2-033 row count = %d, want 3", sample.Count)
		}
	}
	if err := RecordStorefrontMetricCount(
		"import_parser_rows_total",
		map[string]string{"import_kind": "stock_sheet", "result": "physical"},
		0,
	); err == nil {
		t.Fatal("V2-033 row counter accepted zero increment")
	}
}

func TestMetricsV2026DescriptorsCoverAuthStepUpTelemetry(t *testing.T) {
	descriptors := RequiredMetricDescriptors()
	if err := ValidateMetricDescriptors(descriptors); err != nil {
		t.Fatalf("required metric descriptors returned error: %v", err)
	}
	byName := map[string]MetricDescriptor{}
	for _, descriptor := range descriptors {
		byName[descriptor.Name] = descriptor
	}
	required := map[string][]string{
		"auth_proof_send_total":                                 {"purpose", "channel", "outcome", "risk_decision"},
		"auth_proof_handoff_total":                              {"purpose", "outcome", "assurance_level"},
		"auth_proof_provider_latency_seconds":                   {"provider", "operation", "outcome"},
		"auth_number_intelligence_check_total":                  {"provider", "outcome", "risk_state"},
		"auth_rate_limit_denied_total":                          {"bucket", "purpose"},
		"auth_identity_adapter_context_total":                   {"actor_type", "outcome", "reason_code"},
		"auth_identity_adapter_latency_seconds":                 {"outcome"},
		"auth_kratos_session_evidence_total":                    {"outcome", "assurance_level"},
		"auth_step_up_challenge_total":                          {"action_key", "outcome", "proof_policy"},
		"auth_step_up_token_consume_total":                      {"action_key", "outcome"},
		"auth_step_up_denied_total":                             {"action_key", "reason_code"},
		"auth_step_up_unregistered_route_consume_success_total": {"action_key"},
		"auth_device_risk_decision_total":                       {"client_surface", "risk_level", "decision"},
		"auth_audit_write_failure_total":                        {"operation"},
		"auth_two_person_approval_total":                        {"action_key", "outcome", "reason_code"},
		"auth_support_recovery_total":                           {"outcome", "reason_code"},
		"auth_raw_phone_access_total":                           {"purpose", "producer"},
	}
	for name, labels := range required {
		descriptor, ok := byName[name]
		if !ok {
			t.Fatalf("missing V2-026 metric descriptor %s", name)
		}
		if !sameStringSet(descriptor.Labels, labels) {
			t.Fatalf("%s labels = %#v, want %#v", name, descriptor.Labels, labels)
		}
	}
	if err := ValidateAuthMetricLabelValues("auth_step_up_denied_total", map[string]string{"action_key": "account_delete", "reason_code": "target_mismatch"}); err != nil {
		t.Fatalf("valid auth metric labels returned error: %v", err)
	}
	if err := ValidateAuthMetricLabelValues("auth_step_up_token_consume_total", map[string]string{"action_key": "account_delete", "outcome": "bypassed"}); err == nil {
		t.Fatalf("unknown outcome must be rejected")
	}
	if err := ValidateAuthMetricLabelValues("auth_number_intelligence_check_total", map[string]string{"provider": "number_intel", "outcome": "denied", "risk_state": "raw_phone_seen"}); err == nil {
		t.Fatalf("unknown risk_state must be rejected")
	}
	if err := ValidateAuthMetricLabelValues("auth_step_up_denied_total", map[string]string{"action_key": "account_delete", "reason_code": "unknown_reason"}); err == nil {
		t.Fatalf("unknown reason_code must be rejected")
	}
	if err := ValidateAuthMetricLabelValues("auth_step_up_denied_total", map[string]string{"action_key": "attacker_controlled_action", "reason_code": "target_mismatch"}); err == nil {
		t.Fatalf("unknown action_key must be rejected")
	}
	if err := ValidateAuthMetricLabelValues("auth_proof_send_total", map[string]string{"purpose": "attacker@example.com", "channel": "sms", "outcome": "sent", "risk_decision": "clear"}); err == nil {
		t.Fatalf("unknown purpose must be rejected")
	}
}

func TestRuntimeAuthMetricRecorderValidatesLabelsAndStoresSamples(t *testing.T) {
	ResetAuthRuntimeTelemetryForTest()

	if err := RecordAuthMetric("auth_step_up_denied_total", map[string]string{
		"action_key":  "account_delete",
		"reason_code": "target_mismatch",
	}); err != nil {
		t.Fatalf("RecordAuthMetric returned error: %v", err)
	}
	if err := RecordAuthMetric("auth_step_up_denied_total", map[string]string{
		"action_key":  "account_delete",
		"reason_code": "target_mismatch",
	}); err != nil {
		t.Fatalf("RecordAuthMetric second call returned error: %v", err)
	}
	if err := RecordAuthMetric("auth_step_up_denied_total", map[string]string{
		"action_key":  "account_delete",
		"reason_code": "target_mismatch",
		"tenant_id":   "tenant-a",
	}); err == nil {
		t.Fatalf("unsafe/high-cardinality metric label must be rejected")
	}

	samples := AuthMetricSamples()
	if len(samples) != 1 {
		t.Fatalf("AuthMetricSamples len = %d, want 1: %#v", len(samples), samples)
	}
	if samples[0].Name != "auth_step_up_denied_total" || samples[0].Count != 2 {
		t.Fatalf("unexpected auth metric sample: %#v", samples[0])
	}
	if err := RecordAuthMetric("auth_rate_limit_postgres_fallback_active", map[string]string{
		"bucket":  "auth.otp_send.phone_purpose.10m.v1",
		"purpose": "login",
	}); err == nil {
		t.Fatalf("RecordAuthMetric must reject gauge descriptors")
	}
	if err := RecordAuthMetric("auth_proof_provider_latency_seconds", map[string]string{
		"provider":  "kratos",
		"operation": "send",
		"outcome":   "sent",
	}); err == nil {
		t.Fatalf("RecordAuthMetric must reject histogram descriptors")
	}
}

func TestRuntimeAuthGaugeRecorderStoresLatestValue(t *testing.T) {
	ResetAuthRuntimeTelemetryForTest()

	labels := map[string]string{
		"bucket":  "auth.otp_send.phone_purpose.10m.v1",
		"purpose": "login",
	}
	if err := RecordAuthGauge("auth_rate_limit_postgres_fallback_active", labels, 1); err != nil {
		t.Fatalf("RecordAuthGauge returned error: %v", err)
	}
	if err := RecordAuthGauge("auth_rate_limit_postgres_fallback_active", labels, 0); err != nil {
		t.Fatalf("RecordAuthGauge second call returned error: %v", err)
	}

	samples := AuthMetricSamples()
	if len(samples) != 1 {
		t.Fatalf("AuthMetricSamples len = %d, want 1: %#v", len(samples), samples)
	}
	sample := samples[0]
	if sample.Type != "gauge" || sample.Sum != 0 {
		t.Fatalf("unexpected auth gauge sample: %#v", sample)
	}
}

func TestRuntimeAuthHistogramRecorderStoresBucketsAndSum(t *testing.T) {
	ResetAuthRuntimeTelemetryForTest()

	if err := RecordAuthHistogram("auth_proof_provider_latency_seconds", map[string]string{
		"provider":  "kratos",
		"operation": "send",
		"outcome":   "sent",
	}, 0.12); err != nil {
		t.Fatalf("RecordAuthHistogram returned error: %v", err)
	}
	if err := RecordAuthHistogram("auth_proof_provider_latency_seconds", map[string]string{
		"provider":  "kratos",
		"operation": "send",
		"outcome":   "sent",
	}, 0.4); err != nil {
		t.Fatalf("RecordAuthHistogram second call returned error: %v", err)
	}

	samples := AuthMetricSamples()
	if len(samples) != 1 {
		t.Fatalf("AuthMetricSamples len = %d, want 1: %#v", len(samples), samples)
	}
	sample := samples[0]
	if sample.Type != "histogram" || sample.Count != 2 || math.Abs(sample.Sum-0.52) > 0.000001 {
		t.Fatalf("unexpected auth histogram sample: %#v", sample)
	}
	if sample.Buckets["0.25"] != 1 || sample.Buckets["0.5"] != 2 || sample.Buckets["+Inf"] != 2 {
		t.Fatalf("unexpected histogram buckets: %#v", sample.Buckets)
	}
}

func TestRuntimeAuthMetricRecorderEmitsOpenTelemetryInstruments(t *testing.T) {
	ResetAuthRuntimeTelemetryForTest()
	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	previousProvider := otel.GetMeterProvider()
	otel.SetMeterProvider(provider)
	defer otel.SetMeterProvider(previousProvider)
	defer provider.Shutdown(t.Context())

	if err := RecordAuthMetric("auth_step_up_denied_total", map[string]string{
		"action_key":  "account_delete",
		"reason_code": "target_mismatch",
	}); err != nil {
		t.Fatalf("RecordAuthMetric returned error: %v", err)
	}
	if err := RecordAuthGauge("auth_rate_limit_postgres_fallback_active", map[string]string{
		"bucket":  "auth.otp_send.phone_purpose.10m.v1",
		"purpose": "login",
	}, 1); err != nil {
		t.Fatalf("RecordAuthGauge returned error: %v", err)
	}
	if err := RecordAuthHistogram("auth_proof_provider_latency_seconds", map[string]string{
		"provider":  "kratos",
		"operation": "send",
		"outcome":   "sent",
	}, 0.12); err != nil {
		t.Fatalf("RecordAuthHistogram returned error: %v", err)
	}

	var metrics metricdata.ResourceMetrics
	if err := reader.Collect(t.Context(), &metrics); err != nil {
		t.Fatalf("Collect returned error: %v", err)
	}
	names := collectedMetricNames(metrics)
	for _, name := range []string{
		"auth_step_up_denied_total",
		"auth_rate_limit_postgres_fallback_active",
		"auth_proof_provider_latency_seconds",
	} {
		if !slices.Contains(names, name) {
			t.Fatalf("OTel metric %s missing from collected metrics %#v", name, names)
		}
	}
}

func TestAuthOperationalTelemetryExporterReceivesSafeLogsAndSpans(t *testing.T) {
	exporter := &fakeAuthOperationalTelemetryExporter{}
	SetAuthOperationalTelemetryExporter(exporter)
	defer SetAuthOperationalTelemetryExporter(OpenTelemetryAuthOperationalTelemetryExporter{Fallback: SlogAuthOperationalTelemetryExporter{}})

	fields := CompleteAuthStepUpLogFields()
	if err := RecordAuthLogFields(fields); err != nil {
		t.Fatalf("RecordAuthLogFields returned error: %v", err)
	}
	RecordRuntimeTraceSpan("00-11111111111111111111111111111111-1111111111111111-01", "auth.audit.write", map[string]string{
		"request_id":  "11111111-1111-4111-8111-111111111111",
		"operation":   "auth_security_event",
		"outcome":     "failed",
		"reason_code": "audit_write_failed",
	})

	if len(exporter.logs) != 1 || exporter.logs[0]["event_name"] != fields["event_name"] {
		t.Fatalf("exported auth logs = %#v", exporter.logs)
	}
	if len(exporter.spans) != 1 || exporter.spans[0].Name != "auth.audit.write" {
		t.Fatalf("exported auth spans = %#v", exporter.spans)
	}
}

func TestOpenTelemetryAuthOperationalTelemetryExporterEmitsSpans(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	previousProvider := otel.GetTracerProvider()
	otel.SetTracerProvider(provider)
	defer otel.SetTracerProvider(previousProvider)
	defer provider.Shutdown(t.Context())

	exporter := OpenTelemetryAuthOperationalTelemetryExporter{TracerName: "zapna.test.auth"}
	traceparent := "00-11111111111111111111111111111111-1111111111111111-01"
	exporter.ExportAuthLog(map[string]string{
		"event_name":     "auth.step_up.denied",
		"request_id":     "11111111-1111-4111-8111-111111111111",
		"outcome":        "denied",
		"reason_code":    "target_mismatch",
		"traceparent":    traceparent,
		"target_hash":    "target:sha256:dddddddd",
		"schema_version": "auth-step-up-telemetry-v1",
	})
	exporter.ExportAuthSpan(RuntimeTraceSpan{
		Name:        "auth.audit.write",
		Traceparent: traceparent,
		Attributes: map[string]string{
			"request_id":  "11111111-1111-4111-8111-111111111111",
			"operation":   "auth_security_event",
			"outcome":     "failed",
			"reason_code": "audit_write_failed",
		},
	})

	spans := recorder.Ended()
	if len(spans) != 2 {
		t.Fatalf("ended OTel spans = %d, want 2: %#v", len(spans), spans)
	}
	byName := map[string]sdktrace.ReadOnlySpan{}
	for _, span := range spans {
		byName[span.Name()] = span
	}
	if byName["auth.step_up.log"] == nil || byName["auth.audit.write"] == nil {
		t.Fatalf("missing OTel auth spans: %#v", byName)
	}
	if got := byName["auth.step_up.log"].SpanContext().TraceID().String(); got != "11111111111111111111111111111111" {
		t.Fatalf("auth.step_up.log trace id = %q, want traceparent correlation", got)
	}
	if got := spanAttributeValue(byName["auth.audit.write"], "operation"); got != "auth_security_event" {
		t.Fatalf("auth.audit.write operation attribute = %q", got)
	}
}

type fakeAuthOperationalTelemetryExporter struct {
	logs  []map[string]string
	spans []RuntimeTraceSpan
}

func (f *fakeAuthOperationalTelemetryExporter) ExportAuthLog(fields map[string]string) {
	copy := make(map[string]string, len(fields))
	for key, value := range fields {
		copy[key] = value
	}
	f.logs = append(f.logs, copy)
}

func (f *fakeAuthOperationalTelemetryExporter) ExportAuthSpan(span RuntimeTraceSpan) {
	copied := RuntimeTraceSpan{
		Name:        span.Name,
		Traceparent: span.Traceparent,
		Attributes:  map[string]string{},
	}
	for key, value := range span.Attributes {
		copied.Attributes[key] = value
	}
	f.spans = append(f.spans, copied)
}

func spanAttributeValue(span sdktrace.ReadOnlySpan, key string) string {
	for _, attribute := range span.Attributes() {
		if string(attribute.Key) == key {
			return attribute.Value.AsString()
		}
	}
	return ""
}

func collectedMetricNames(metrics metricdata.ResourceMetrics) []string {
	names := []string{}
	for _, scope := range metrics.ScopeMetrics {
		for _, metric := range scope.Metrics {
			names = append(names, metric.Name)
		}
	}
	slices.Sort(names)
	return names
}

func storefrontMetricLabelsForTest(name string) map[string]string {
	switch name {
	case "storefront_api_http_requests_total":
		return map[string]string{"route": "/v1/_meta/routes", "method": "GET", "status_class": "2xx", "error_code": "none", "audience": "public"}
	case "storefront_api_http_request_duration_seconds_bucket":
		return map[string]string{"route": "/v1/_meta/routes", "method": "GET", "audience": "public"}
	case "storefront_api_idempotency_replays_total":
		return map[string]string{"scope": "auth.otp.verify.v1", "outcome": "replayed"}
	case "storefront_api_idempotency_conflicts_total":
		return map[string]string{"scope": "auth.otp.verify.v1", "reason": "key_reuse"}
	case "storefront_api_catalog_snapshot_total":
		return map[string]string{"outcome": "success", "reason_code": "none"}
	case "storefront_api_catalog_visibility_total":
		return map[string]string{"outcome": "success", "action": "hide", "reason_code": "none"}
	case "catalog_checkout_snapshot_rejections_total":
		return map[string]string{"reason_code": "stock_unavailable"}
	case "catalog_import_apply_failures_total":
		return map[string]string{"reason_code": "publish_not_approved"}
	case "catalog_mrp_violation_total":
		return map[string]string{"reason_code": "price_above_mrp"}
	case "catalog_quantity_precision_rejections_total":
		return map[string]string{"reason_code": "fixed_scale_required"}
	case "catalog_rls_denied_total":
		return map[string]string{"reason_code": "tenant_context_denied"}
	case "catalog_visibility_actions_total":
		return map[string]string{"action": "hide", "outcome": "success", "reason_code": "updated"}
	case "catalog_visibility_audit_failures_total":
		return map[string]string{"reason_code": "audit_write_failed"}
	case "storefront_api_rls_denials_total":
		return map[string]string{"table": "api_audit_log", "operation": "select"}
	case "storefront_api_authz_denials_total":
		return map[string]string{"route": "/v1/auth/session/context", "capability": "auth.session.context", "reason": "capability_denied"}
	case "storefront_api_rate_limited_total":
		return map[string]string{"route": "/v1/_meta/routes", "policy": "public.meta.read.v1"}
	case "storefront_api_webhook_receipts_total":
		return map[string]string{"provider": "razorpay", "state": "tenant_resolved"}
	case "storefront_api_webhook_tenant_resolution_seconds_bucket":
		return map[string]string{"provider": "razorpay"}
	case "storefront_api_audit_write_failures_total":
		return map[string]string{"event_class": "api"}
	case "storefront_api_generated_client_contract_drift_total":
		return map[string]string{"client": "api-client-ts"}
	case "storefront_api_rate_limit_policy_sync_total":
		return map[string]string{"policy_version": "1", "outcome": "synced"}
	case "storefront_api_openapi_access_total":
		return map[string]string{"environment": "ci", "listener": "internal", "outcome": "allowed"}
	case "storefront_api_rls_force_enabled":
		return map[string]string{"table": "api_audit_log"}
	case "storefront_api_webhook_receipt_age_seconds":
		return map[string]string{"provider": "razorpay", "state": "tenant_unresolved", "error_code": "webhook.tenant_unresolved", "resolution_state": "unresolved", "duplicate": "false", "route_class": "provider"}
	case "storefront_api_idempotency_in_progress_age_seconds":
		return map[string]string{"scope": "storefront.fixture.v1"}
	case "storefront_api_rate_limit_dependency_up":
		return map[string]string{"traffic_class": "low_risk_read"}
	case "storefront_api_audit_write_duration_seconds_bucket":
		return map[string]string{"event_class": "auth"}
	case "storefront_api_audit_events_total":
		return map[string]string{"event_class": "auth", "risk": "high"}
	default:
		return map[string]string{}
	}
}

func TestMetricsV2050DescriptorsCoverAPIVersioningTelemetry(t *testing.T) {
	descriptors := RequiredMetricDescriptors()
	if err := ValidateMetricDescriptors(descriptors); err != nil {
		t.Fatalf("required metric descriptors returned error: %v", err)
	}
	byName := map[string]MetricDescriptor{}
	for _, descriptor := range descriptors {
		byName[descriptor.Name] = descriptor
	}
	required := map[string][]string{
		"api_version_route_requests_total":                             {"route_pattern", "method", "api_major", "route_status", "client_surface", "outcome"},
		"api_version_deprecation_headers_total":                        {"route_pattern", "method", "api_major"},
		"api_version_sunset_responses_total":                           {"route_pattern", "method", "client_surface"},
		"api_version_unsupported_route_requests_total":                 {"route_pattern", "method", "app", "platform", "native_version_bucket", "api_client_version_bucket"},
		"api_version_sunset_gate_pass":                                 {"route_pattern", "method", "app", "platform", "gate_type"},
		"api_version_sunset_gate_query_window_start_timestamp_seconds": {"route_pattern", "method", "app", "platform", "gate_type"},
		"api_version_sunset_gate_query_window_end_timestamp_seconds":   {"route_pattern", "method", "app", "platform", "gate_type"},
		"api_version_sunset_gate_rounded_active_installs":              {"route_pattern", "method", "app", "platform", "gate_type"},
		"api_version_registry_mismatch_total":                          {"environment", "mismatch_type"},
		"api_contract_breaking_change_detected_total":                  {"change_type"},
		"api_client_compatibility_decisions_total":                     {"app", "platform", "decision", "api_client_major", "native_version_bucket"},
		"mobile_active_installs":                                       {"app", "platform", "native_version_bucket", "runtime_version_bucket", "api_client_version_bucket", "channel"},
		"api_version_active_mobile_telemetry_present":                  {"app", "platform", "environment"},
		"mobile_force_upgrade_responses_total":                         {"app", "platform", "reason_code"},
		"api_version_blocked_client_support_requests_total":            {"app", "platform", "decision", "support_code"},
		"api_version_eas_rollout_decisions_total":                      {"app", "platform", "channel", "runtime_version", "decision", "to_state"},
		"eas_update_rollout_error_rate":                                {"app", "platform", "channel", "runtime_version", "rollout_id"},
		"version_policy_latency_ms":                                    {"decision", "app", "platform"},
		"api_version_route_inventory_latency_ms":                       {"endpoint"},
	}
	for name, labels := range required {
		descriptor, ok := byName[name]
		if !ok {
			t.Fatalf("missing V2-050 metric descriptor %s", name)
		}
		if !sameStringSet(descriptor.Labels, labels) {
			t.Fatalf("%s labels = %#v, want %#v", name, descriptor.Labels, labels)
		}
	}
}

func TestLogsV2026StructuredAuthFieldsValidateEnumsAndScrubPII(t *testing.T) {
	fields := CompleteAuthStepUpLogFields()
	if err := ValidateAuthStepUpLogFields(fields); err != nil {
		t.Fatalf("valid V2-026 auth log fields returned error: %v", err)
	}
	for _, field := range []string{"timestamp", "schema_version", "level", "event_name", "request_id", "outcome", "reason_code", "latency_ms"} {
		copy := CompleteAuthStepUpLogFields()
		delete(copy, field)
		if err := ValidateAuthStepUpLogFields(copy); err == nil {
			t.Fatalf("missing always-required field %s must be rejected", field)
		}
	}
	fields["reason_code"] = "unknown_reason"
	if err := ValidateAuthStepUpLogFields(fields); err == nil {
		t.Fatalf("unknown auth reason_code must be rejected")
	}
	fields = CompleteAuthStepUpLogFields()
	fields["risk_state"] = "raw_phone_seen"
	if err := ValidateAuthStepUpLogFields(fields); err == nil {
		t.Fatalf("unknown auth risk_state must be rejected")
	}
	fields = CompleteAuthStepUpLogFields()
	fields["schema_version"] = "fixture"
	if err := ValidateAuthStepUpLogFields(fields); err == nil {
		t.Fatalf("unknown auth schema_version must be rejected")
	}
	fields = CompleteAuthStepUpLogFields()
	fields["unexpected_context"] = "safe_value"
	if err := ValidateAuthStepUpLogFields(fields); err == nil {
		t.Fatalf("unknown auth log field must be rejected")
	}
	for key, value := range map[string]string{
		"raw_otp":               "123456",
		"raw_token":             "Bearer invalid-fixture-token",
		"raw_phone":             "+919876543210",
		"full_ip":               "192.168.10.25",
		"provider_secret":       "provider_secret=top-secret",
		"private_key":           "-----BEGIN PRIVATE KEY-----",
		"full_address":          "12 Example Street, Bengaluru",
		"full_provider_payload": "response_body={\"token\":\"secret\"}",
	} {
		unsafe := CompleteAuthStepUpLogFields()
		unsafe[key] = value
		if err := ValidateAuthStepUpLogFields(unsafe); err == nil {
			t.Fatalf("unsafe auth log field %s must be rejected", key)
		}
	}
}

func TestLogsV2026StructuredAuthFieldsRejectRawValuesInsideAllowedFields(t *testing.T) {
	for key, value := range map[string]string{
		"phone_hmac_prefix": "+919876543210",
		"ip_hash_prefix":    "192.168.10.25",
		"target_hash":       "11111111-1111-4111-8111-111111111111",
		"session_id":        "ory-session-raw-id",
		"actor_id":          "admin@example.com",
		"provider":          "Bearer unsafe-provider-token",
	} {
		fields := CompleteAuthStepUpLogFields()
		fields[key] = value
		if err := ValidateAuthStepUpLogFields(fields); err == nil {
			t.Fatalf("raw-looking value in allowed auth log field %s must be rejected", key)
		}
	}
}

func TestLogScrubbingAPIVersioningFieldsAllowOnlyScrubbedAdminActorID(t *testing.T) {
	fields := CompleteAPIVersioningLogFields()
	if err := ValidateAPIVersioningLogFields(fields, false); err != nil {
		t.Fatalf("public API versioning log fields returned error: %v", err)
	}

	fields["actor_id"] = "admin-123"
	if err := ValidateAPIVersioningLogFields(fields, false); err == nil {
		t.Fatalf("non-admin API versioning log fields must reject raw actor_id")
	}

	fields["actor_id"] = SafeHash("admin-123")
	if err := ValidateAPIVersioningLogFields(fields, true); err != nil {
		t.Fatalf("admin API versioning log fields with safe actor hash returned error: %v", err)
	}

	fields["route_pattern"] = "/v1/customer/orders/ord_123"
	if err := ValidateAPIVersioningLogFields(fields, true); err == nil {
		t.Fatalf("route_pattern with concrete object segment must be rejected")
	}
	for _, concrete := range []string{
		"/v1/customer/orders/12345",
		"/v1/customer/orders/11111111-1111-4111-8111-111111111111",
	} {
		fields["route_pattern"] = concrete
		if err := ValidateAPIVersioningLogFields(fields, true); err == nil {
			t.Fatalf("route_pattern %q with concrete identifier segment must be rejected", concrete)
		}
	}
}

func TestTraceDescriptorsDeclareRequestIDAndPropagation(t *testing.T) {
	if err := ValidateTraceDescriptors(RequiredTraceDescriptors()); err != nil {
		t.Fatalf("required trace descriptors returned error: %v", err)
	}

	descriptors := RequiredTraceDescriptors()
	descriptors[0].Attributes = []string{"route"}
	if err := ValidateTraceDescriptors(descriptors); err == nil {
		t.Fatalf("trace descriptor without request_id must be rejected")
	}
}

func TestTraceSpansV2026DescriptorsCoverAuthStepUp(t *testing.T) {
	descriptors := RequiredTraceDescriptors()
	if err := ValidateTraceDescriptors(descriptors); err != nil {
		t.Fatalf("required trace descriptors returned error: %v", err)
	}
	byName := map[string]TraceDescriptor{}
	for _, descriptor := range descriptors {
		byName[descriptor.Name] = descriptor
	}
	for _, name := range []string{
		"auth.otp.send",
		"auth.number_intelligence.check",
		"auth.otp.dispatch.enqueue",
		"auth.otp.verify",
		"auth.identity_adapter.validate",
		"auth.identity_adapter.context",
		"auth.step_up.challenge.create",
		"auth.step_up.proof.verify",
		"auth.step_up.token.issue",
		"auth.step_up.token.consume",
		"auth.audit.write",
	} {
		descriptor, ok := byName[name]
		if !ok {
			t.Fatalf("missing V2-026 trace descriptor %s", name)
		}
		if !slices.Contains(descriptor.Attributes, "request_id") {
			t.Fatalf("%s must carry request_id", name)
		}
	}
}

func TestTraceSpansV2026RequireTraceparentAndSafeScopedAttributes(t *testing.T) {
	ResetRuntimeTraceSpansForTest()
	RecordRuntimeTraceSpan("", "auth.step_up.token.consume", map[string]string{
		"request_id":        "11111111-1111-4111-8111-111111111111",
		"action_key":        "account_delete",
		"outcome":           "consumed",
		"reason_code":       "none",
		"tenant_id":         "tenant:sha256:aaaaaaaa",
		"actor_id":          "actor:sha256:bbbbbbbb",
		"session_id":        "session:sha256:cccccccc",
		"device_binding_id": "device:sha256:dddddddd",
		"target_hash":       "target:sha256:eeeeeeee",
	})
	if spans := RuntimeTraceSpans(); len(spans) != 0 {
		t.Fatalf("auth span without traceparent must be rejected: %#v", spans)
	}

	RecordRuntimeTraceSpan("00-11111111111111111111111111111111-1111111111111111-01", "auth.step_up.token.consume", map[string]string{
		"request_id":        "11111111-1111-4111-8111-111111111111",
		"action_key":        "account_delete",
		"outcome":           "consumed",
		"reason_code":       "none",
		"tenant_id":         "tenant:sha256:aaaaaaaa",
		"actor_id":          "admin@example.com",
		"session_id":        "ory-session-raw-id",
		"device_binding_id": "device-binding-raw-id",
		"target_hash":       "11111111-1111-4111-8111-111111111111",
	})
	spans := RuntimeTraceSpans()
	if len(spans) != 1 {
		t.Fatalf("auth span was not recorded: %#v", spans)
	}
	for _, key := range []string{"actor_id", "session_id", "device_binding_id", "target_hash"} {
		if value := spans[0].Attributes[key]; value != "" {
			t.Fatalf("unsafe trace attribute %s was kept as %q", key, value)
		}
	}
}

func TestTraceSpansV2050DescriptorsCoverRouteCompatibilityAndReleaseSpans(t *testing.T) {
	descriptors := RequiredTraceDescriptors()
	if err := ValidateTraceDescriptors(descriptors); err != nil {
		t.Fatalf("required trace descriptors returned error: %v", err)
	}
	byName := map[string]TraceDescriptor{}
	for _, descriptor := range descriptors {
		byName[descriptor.Name] = descriptor
	}
	for _, name := range []string{
		"api.versioning.route.match",
		"api.versioning.compatibility.decision",
		"api.versioning.deprecation.headers",
		"api.versioning.route.sunset",
		"api.versioning.openapi.diff",
		"api.versioning.ts_client.generate",
		"api.versioning.eas.rollout.monitor",
	} {
		descriptor, ok := byName[name]
		if !ok {
			t.Fatalf("missing V2-050 trace descriptor %s", name)
		}
		if !slices.Contains(descriptor.Attributes, "route_pattern") && name != "api.versioning.ts_client.generate" {
			t.Fatalf("%s must carry bounded route_pattern context where route-scoped", name)
		}
	}
}

func TestRuntimeTraceRecorderKeepsBoundedMostRecentSpans(t *testing.T) {
	ResetRuntimeTraceSpansForTest()
	traceparent := "00-11111111111111111111111111111111-1111111111111111-01"
	for i := 0; i < runtimeTraceSpanLimit+25; i++ {
		RecordRuntimeTraceSpan(traceparent, "api.versioning.route.match", map[string]string{
			"request_id":    fmt.Sprintf("00000000-0000-4000-8000-%012d", i),
			"route_pattern": "/v1/_meta/routes",
			"method":        "GET",
			"api_major":     "1",
		})
	}

	spans := RuntimeTraceSpans()
	if len(spans) != runtimeTraceSpanLimit {
		t.Fatalf("runtime trace span count = %d, want bounded %d", len(spans), runtimeTraceSpanLimit)
	}
	if spans[0].Attributes["request_id"] != "00000000-0000-4000-8000-000000000025" {
		t.Fatalf("runtime trace recorder did not evict oldest spans first: first span = %#v", spans[0])
	}
}
