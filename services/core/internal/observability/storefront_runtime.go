package observability

import (
	"context"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type StorefrontMetricSample struct {
	Name       string
	Type       string
	Labels     map[string]string
	LabelNames []string
	Count      uint64
	Sum        float64
	Buckets    map[string]uint64
	BucketLEs  []string
}

type storefrontMetricCounter struct {
	name       string
	typ        string
	labels     map[string]string
	labelNames []string
	mu         sync.Mutex
	count      uint64
	sum        float64
	buckets    map[string]uint64
	bucketLEs  []string
}

type storefrontOTelMetricInstrument struct {
	typ       string
	counter   metric.Int64Counter
	gauge     metric.Float64Gauge
	histogram metric.Float64Histogram
}

const storefrontTelemetryMeterName = "github.com/zapna/core/internal/observability/storefront"

var storefrontMetricCounters sync.Map
var storefrontOTelMetricInstruments sync.Map

var storefrontMetricNames = setOf(
	"storefront_api_http_requests_total",
	"storefront_api_http_request_duration_seconds_bucket",
	"storefront_api_idempotency_replays_total",
	"storefront_api_idempotency_conflicts_total",
	"storefront_api_catalog_snapshot_total",
	"storefront_api_catalog_visibility_total",
	"catalog_checkout_snapshot_rejections_total",
	"catalog_import_apply_failures_total",
	"catalog_mrp_violation_total",
	"catalog_quantity_precision_rejections_total",
	"catalog_rls_denied_total",
	"catalog_visibility_actions_total",
	"catalog_visibility_audit_failures_total",
	"storefront_api_rls_denials_total",
	"storefront_api_authz_denials_total",
	"storefront_api_rate_limited_total",
	"storefront_api_webhook_receipts_total",
	"storefront_api_webhook_tenant_resolution_seconds_bucket",
	"storefront_api_audit_write_failures_total",
	"storefront_api_generated_client_contract_drift_total",
	"storefront_api_rate_limit_policy_sync_total",
	"storefront_api_openapi_access_total",
	"storefront_api_rls_force_enabled",
	"storefront_api_webhook_receipt_age_seconds",
	"storefront_api_idempotency_in_progress_age_seconds",
	"storefront_api_rate_limit_dependency_up",
	"storefront_api_audit_write_duration_seconds_bucket",
	"storefront_api_audit_events_total",
	"source_truth_guardrail_check_total",
	"source_truth_guardrail_block_total",
	"source_truth_import_pause_active",
	"source_truth_diagnostics_read_total",
	"import_parser_runs_total",
	"import_parser_duration_seconds_bucket",
	"import_parser_rows_total",
	"import_parser_security_events_total",
	"import_parser_idempotency_total",
	"import_parser_emergency_cancellations_total",
	"import_parser_sample_scrubs_total",
	"import_parser_handoff_denials_total",
	"mapping_provider_jobs_total",
	"mapping_provider_duration_seconds",
)

var catalogMetricReasonCodes = setOf(
	"none", "other", "audit_write_failed", "feature_disabled", "fixed_scale_required", "invalid_request", "invalid_listing_id", "invalid_reason_code", "expected_listing_version_required", "not_found", "not_published", "price_above_mrp", "publish_not_approved", "request_rejected", "request_scope_mismatch", "rls_denied", "scope_invalid", "stale_version", "stock_unavailable", "stock_unknown", "tenant_context_denied", "updated", "wrong_store_or_outlet", "emergency_pause_new_orders", "guard_disabled", "guard_snapshot_unavailable", "security_boundary_invariant_failed", "checkout_revalidation_required", "ordering_disabled", "snapshot_unavailable", "security_boundary_weakened", "checkout_revalidation_disabled", "invalid_visibility_scope", "path_body_listing_mismatch", "unsupported_action", "idempotency_hash_mismatch", "capability_denied", "datasource_missing", "datasource_error", "unhide_published_dependencies_required",
)

var catalogVisibilityActions = setOf("hide", "unhide", "pause", "unknown")
var catalogVisibilityOutcomes = setOf("attempted", "success", "denied", "error", "audit_failed")
var importParserMetricKinds = setOf("stock_sheet", "fresh_produce_sheet")
var importParserMetricFormats = setOf("csv", "xlsx", "unknown")
var importParserMetricStates = setOf(
	"created", "upload_verified", "parsing", "staged", "failed_upload_not_ready",
	"failed_unsafe_file", "failed_parser_error", "cancelled", "superseded",
)
var importParserMetricCodes = setOf(
	"none", "parser_failure", "unsafe_file", "rls_denied", "checksum_mismatch", "worker_retry",
	"timeout", "resource_limit", "raw_value_invariant", "scrubber_invariant", "idempotency_replay",
	"idempotency_conflict", "emergency_stop", "sample_scrubbed", "handoff_denied",
)
var importParserMetricResults = setOf(
	"accepted", "success", "failure", "blocked", "replay", "conflict", "cancelled",
	"physical", "staged", "error", "scrubbed", "denied", "retry",
)
var importParserRowResults = setOf("physical", "staged", "error")
var mappingMetricProviders = setOf("fake", "gemini")
var mappingMetricOutcomes = setOf("completed", "retry", "cancelled", "rejected")
var mappingMetricRetries = setOf("none", "transient", "permanent", "cancelled")
var mappingMetricSchemas = setOf("v2-035-mapping-output-v1")
var mappingMetricRules = setOf("v2-035-deterministic-v1")
var uploadMetricEnvironments = setOf("test", "local", "ci", "staging", "production", "development")
var uploadMetricKinds = setOf("stock_sheet", "fresh_produce_sheet", "product_image")
var uploadMetricResults = setOf("accepted", "rejected", "success", "failure", "retry", "ready", "not_ready", "clean", "infected", "limit_exceeded", "reclaimed", "blocked")
var uploadMetricStates = setOf(
	"requested", "uploaded", "finalize_pending", "scan_queued", "scanning", "processing",
	"ready", "cancelled", "failed_validation", "failed_processing", "quarantined", "deleted",
	"not_required", "queued", "clean", "infected", "failed", "not_started", "in_progress",
	"blocked_by_policy", "complete", "scan", "sheet_safety", "image_processing", "variant_policy",
)
var uploadMetricProblemCodes = setOf(
	"none", "upload.kind_not_allowed", "upload.content_type_not_allowed", "upload.size_limit_exceeded",
	"upload.checksum_mismatch", "upload.not_finalized", "upload.scan_pending", "upload.quarantined",
	"upload.deleted", "upload.wrong_store_or_outlet", "upload.feature_disabled", "request.validation_failed",
	"state.invalid_transition", "permission.denied", "object.not_found", "idempotency.key_missing",
	"idempotency.key_reuse", "idempotency.in_progress", "audit.write_unavailable", "system.internal",
	"system.dependency_unready",
)
var uploadBinaryGaugeNames = setOf(
	"upload_emergency_pause_active", "upload_scanner_up", "upload_scanner_signatures_fresh",
)

func RecordUploadMetric(name string, labels map[string]string) error {
	descriptor, ok := requiredMetricDescriptor(name)
	if !ok || !strings.HasPrefix(name, "upload_") {
		return fmt.Errorf("unknown V2-029 upload metric %s", name)
	}
	if descriptor.Type != "counter" {
		return fmt.Errorf("upload metric %s is not a counter", name)
	}
	safeLabels, values, err := safeUploadMetricLabels(name, descriptor, labels)
	if err != nil {
		return err
	}
	counter := storefrontMetricCounterFor(name, descriptor.Type, descriptor.Labels, values, nil)
	counter.mu.Lock()
	counter.count++
	counter.mu.Unlock()
	return recordStorefrontOTelCounter(name, descriptor, safeLabels)
}

func RecordUploadGauge(name string, labels map[string]string, value float64) error {
	descriptor, ok := requiredMetricDescriptor(name)
	if !ok || !strings.HasPrefix(name, "upload_") {
		return fmt.Errorf("unknown V2-029 upload metric %s", name)
	}
	if descriptor.Type != "gauge" {
		return fmt.Errorf("upload metric %s is not a gauge", name)
	}
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
		return fmt.Errorf("upload metric %s gauge value is invalid", name)
	}
	if _, binary := uploadBinaryGaugeNames[name]; binary && value != 0 && value != 1 {
		return fmt.Errorf("upload metric %s gauge value must be zero or one", name)
	}
	safeLabels, values, err := safeUploadMetricLabels(name, descriptor, labels)
	if err != nil {
		return err
	}
	counter := storefrontMetricCounterFor(name, descriptor.Type, descriptor.Labels, values, nil)
	counter.mu.Lock()
	counter.sum = value
	counter.mu.Unlock()
	return recordStorefrontOTelGauge(name, descriptor, safeLabels, value)
}

func safeUploadMetricLabels(name string, descriptor MetricDescriptor, labels map[string]string) (map[string]string, []string, error) {
	for key, value := range labels {
		if _, forbidden := forbiddenMetricLabels[key]; forbidden {
			return nil, nil, fmt.Errorf("metric %s uses high-cardinality or unsafe label %s", name, key)
		}
		if !slices.Contains(descriptor.Labels, key) || strings.TrimSpace(value) == "" || ContainsUnsafeTelemetryValue(value) {
			return nil, nil, fmt.Errorf("metric %s label %s is undeclared or unsafe", name, key)
		}
	}
	safe := make(map[string]string, len(descriptor.Labels))
	values := make([]string, 0, len(descriptor.Labels))
	for _, label := range descriptor.Labels {
		value := strings.TrimSpace(labels[label])
		if value == "" || !uploadMetricLabelValueAllowed(label, value) {
			return nil, nil, fmt.Errorf("metric %s label %s is missing or unbounded", name, label)
		}
		safe[label] = value
		values = append(values, value)
	}
	return safe, values, nil
}

func uploadMetricLabelValueAllowed(label string, value string) bool {
	switch label {
	case "env":
		_, ok := uploadMetricEnvironments[value]
		return ok
	case "kind":
		_, ok := uploadMetricKinds[value]
		return ok
	case "result":
		_, ok := uploadMetricResults[value]
		return ok
	case "problem_code":
		_, ok := uploadMetricProblemCodes[value]
		return ok
	case "state":
		_, ok := uploadMetricStates[value]
		return ok
	default:
		return false
	}
}

func RecordStorefrontMetric(name string, labels map[string]string) error {
	return RecordStorefrontMetricCount(name, labels, 1)
}

func RecordStorefrontMetricCount(name string, labels map[string]string, count uint64) error {
	if count == 0 || count > math.MaxInt64 {
		return fmt.Errorf("metric %s counter increment is invalid", name)
	}
	descriptor, ok := requiredMetricDescriptor(name)
	if !ok {
		return fmt.Errorf("unknown metric %s", name)
	}
	if descriptor.Type != "counter" {
		return fmt.Errorf("metric %s is not a counter", name)
	}
	safeLabels, values, err := safeStorefrontMetricLabels(name, descriptor, labels)
	if err != nil {
		return err
	}
	counter := storefrontMetricCounterFor(name, descriptor.Type, descriptor.Labels, values, nil)
	counter.mu.Lock()
	counter.count += count
	counter.mu.Unlock()
	return recordStorefrontOTelCounterCount(name, descriptor, safeLabels, int64(count)) // #nosec G115 -- bounded above by math.MaxInt64
}

func RecordStorefrontGauge(name string, labels map[string]string, value float64) error {
	descriptor, ok := requiredMetricDescriptor(name)
	if !ok {
		return fmt.Errorf("unknown metric %s", name)
	}
	if descriptor.Type != "gauge" {
		return fmt.Errorf("metric %s is not a gauge", name)
	}
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return fmt.Errorf("metric %s gauge value is invalid", name)
	}
	safeLabels, values, err := safeStorefrontMetricLabels(name, descriptor, labels)
	if err != nil {
		return err
	}
	counter := storefrontMetricCounterFor(name, descriptor.Type, descriptor.Labels, values, nil)
	counter.mu.Lock()
	counter.sum = value
	counter.mu.Unlock()
	return recordStorefrontOTelGauge(name, descriptor, safeLabels, value)
}

func RecordStorefrontHistogram(name string, labels map[string]string, value float64) error {
	descriptor, ok := requiredMetricDescriptor(name)
	if !ok {
		return fmt.Errorf("unknown metric %s", name)
	}
	if descriptor.Type != "histogram" {
		return fmt.Errorf("metric %s is not a histogram", name)
	}
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
		return fmt.Errorf("metric %s histogram value is invalid", name)
	}
	safeLabels, values, err := safeStorefrontMetricLabels(name, descriptor, labels)
	if err != nil {
		return err
	}
	bounds := storefrontHistogramBounds(name)
	counter := storefrontMetricCounterFor(name, descriptor.Type, descriptor.Labels, values, bounds)
	counter.mu.Lock()
	if counter.buckets == nil {
		counter.buckets = make(map[string]uint64, len(bounds)+1)
		counter.bucketLEs = append([]string(nil), append(bounds, "+Inf")...)
	}
	counter.count++
	counter.sum += value
	for _, bound := range bounds {
		parsed, parseErr := strconv.ParseFloat(bound, 64)
		if parseErr == nil && value <= parsed {
			counter.buckets[bound]++
		}
	}
	counter.buckets["+Inf"]++
	counter.mu.Unlock()
	return recordStorefrontOTelHistogram(name, descriptor, safeLabels, value)
}

func StorefrontMetricSamples() []StorefrontMetricSample {
	result := []StorefrontMetricSample{}
	storefrontMetricCounters.Range(func(_, value any) bool {
		counter, ok := value.(*storefrontMetricCounter)
		if !ok {
			return true
		}
		labels := make(map[string]string, len(counter.labels))
		for key, value := range counter.labels {
			labels[key] = value
		}
		counter.mu.Lock()
		buckets := make(map[string]uint64, len(counter.buckets))
		for key, value := range counter.buckets {
			buckets[key] = value
		}
		result = append(result, StorefrontMetricSample{
			Name:       counter.name,
			Type:       counter.typ,
			Labels:     labels,
			LabelNames: append([]string(nil), counter.labelNames...),
			Count:      counter.count,
			Sum:        counter.sum,
			Buckets:    buckets,
			BucketLEs:  append([]string(nil), counter.bucketLEs...),
		})
		counter.mu.Unlock()
		return true
	})
	sort.Slice(result, func(i, j int) bool {
		return storefrontMetricSampleKey(result[i]) < storefrontMetricSampleKey(result[j])
	})
	return result
}

func StorefrontPrometheusMetricText() string {
	var builder strings.Builder
	for _, sample := range StorefrontMetricSamples() {
		if sample.Type == "gauge" {
			fmt.Fprintf(&builder, "%s{%s} %s\n",
				sample.Name,
				prometheusStorefrontLabels(sample, nil),
				strconv.FormatFloat(sample.Sum, 'f', -1, 64),
			)
			continue
		}
		if sample.Type == "histogram" {
			for _, le := range sample.BucketLEs {
				fmt.Fprintf(&builder, "%s{%s} %d\n",
					sample.Name,
					prometheusStorefrontLabels(sample, map[string]string{"le": le}),
					sample.Buckets[le],
				)
			}
			fmt.Fprintf(&builder, "%s_sum{%s} %s\n",
				sample.Name,
				prometheusStorefrontLabels(sample, nil),
				strconv.FormatFloat(sample.Sum, 'f', -1, 64),
			)
			fmt.Fprintf(&builder, "%s_count{%s} %d\n",
				sample.Name,
				prometheusStorefrontLabels(sample, nil),
				sample.Count,
			)
			continue
		}
		fmt.Fprintf(&builder, "%s{%s} %d\n",
			sample.Name,
			prometheusStorefrontLabels(sample, nil),
			sample.Count,
		)
	}
	return builder.String()
}

func ResetStorefrontRuntimeTelemetryForTest() {
	storefrontMetricCounters.Range(func(key, _ any) bool {
		storefrontMetricCounters.Delete(key)
		return true
	})
	storefrontOTelMetricInstruments.Range(func(key, _ any) bool {
		storefrontOTelMetricInstruments.Delete(key)
		return true
	})
	ResetStorefrontRuntimeLogsForTest()
	ResetImportParserRuntimeLogsForTest()
}

func safeStorefrontMetricLabels(name string, descriptor MetricDescriptor, labels map[string]string) (map[string]string, []string, error) {
	if _, ok := storefrontMetricNames[name]; !ok {
		return nil, nil, fmt.Errorf("metric %s is not a V2-004 Storefront API metric", name)
	}
	safeLabels := make(map[string]string, len(descriptor.Labels))
	values := make([]string, 0, len(descriptor.Labels))
	for key, value := range labels {
		if _, forbidden := forbiddenMetricLabels[key]; forbidden {
			return nil, nil, fmt.Errorf("metric %s uses high-cardinality or unsafe label %s", name, key)
		}
		if !slices.Contains(descriptor.Labels, key) {
			return nil, nil, fmt.Errorf("metric %s does not declare label %s", name, key)
		}
		if strings.TrimSpace(value) == "" || ContainsUnsafeTelemetryValue(value) {
			return nil, nil, fmt.Errorf("metric %s label %s contains unsafe telemetry", name, key)
		}
		if !storefrontMetricLabelValueAllowed(name, key, strings.TrimSpace(value)) {
			return nil, nil, fmt.Errorf("metric %s label %s is not a bounded value", name, key)
		}
	}
	for _, label := range descriptor.Labels {
		value := strings.TrimSpace(labels[label])
		if value == "" {
			return nil, nil, fmt.Errorf("metric %s missing required label %s", name, label)
		}
		safeLabels[label] = value
		values = append(values, value)
	}
	return safeLabels, values, nil
}

func storefrontMetricLabelValueAllowed(name string, key string, value string) bool {
	switch {
	case strings.HasPrefix(name, "catalog_"):
		switch key {
		case "reason_code":
			_, ok := catalogMetricReasonCodes[value]
			return ok
		case "action":
			_, ok := catalogVisibilityActions[value]
			return ok
		case "outcome":
			_, ok := catalogVisibilityOutcomes[value]
			return ok
		default:
			return false
		}
	case strings.HasPrefix(name, "import_parser_"):
		switch key {
		case "import_kind":
			_, ok := importParserMetricKinds[value]
			return ok
		case "format":
			_, ok := importParserMetricFormats[value]
			return ok
		case "state":
			_, ok := importParserMetricStates[value]
			return ok
		case "code":
			_, ok := importParserMetricCodes[value]
			return ok
		case "result":
			values := importParserMetricResults
			if name == "import_parser_rows_total" {
				values = importParserRowResults
			}
			_, ok := values[value]
			return ok
		default:
			return false
		}
	case strings.HasPrefix(name, "mapping_provider_"):
		switch key {
		case "provider":
			_, ok := mappingMetricProviders[value]
			return ok
		case "model":
			return mappingMetricModelAllowed(value)
		case "schema":
			_, ok := mappingMetricSchemas[value]
			return ok
		case "rules":
			_, ok := mappingMetricRules[value]
			return ok
		case "outcome":
			_, ok := mappingMetricOutcomes[value]
			return ok
		case "retry":
			_, ok := mappingMetricRetries[value]
			return ok
		default:
			return false
		}
	default:
		return true
	}
}

func mappingMetricModelAllowed(value string) bool {
	if len(value) < 1 || len(value) > 128 || value != strings.TrimSpace(value) {
		return false
	}
	for _, character := range []byte(value) {
		if character < 0x21 || character > 0x7e {
			return false
		}
	}
	return true
}

func storefrontMetricCounterFor(name string, typ string, labels []string, values []string, bounds []string) *storefrontMetricCounter {
	key := name + "\x00" + strings.Join(values, "\x00")
	safeLabels := make(map[string]string, len(labels))
	for i, label := range labels {
		safeLabels[label] = values[i]
	}
	var buckets map[string]uint64
	var bucketLEs []string
	if typ == "histogram" {
		buckets = make(map[string]uint64, len(bounds)+1)
		bucketLEs = append([]string(nil), append(bounds, "+Inf")...)
	}
	counter, _ := storefrontMetricCounters.LoadOrStore(key, &storefrontMetricCounter{
		name:       name,
		typ:        typ,
		labels:     safeLabels,
		labelNames: append([]string(nil), labels...),
		buckets:    buckets,
		bucketLEs:  bucketLEs,
	})
	return counter.(*storefrontMetricCounter)
}

func recordStorefrontOTelCounter(name string, descriptor MetricDescriptor, labels map[string]string) error {
	return recordStorefrontOTelCounterCount(name, descriptor, labels, 1)
}

func recordStorefrontOTelCounterCount(name string, descriptor MetricDescriptor, labels map[string]string, count int64) error {
	instrument, err := storefrontOTelInstrument(name, descriptor.Type)
	if err != nil {
		return err
	}
	instrument.counter.Add(context.Background(), count, metric.WithAttributes(storefrontMetricAttributes(descriptor, labels)...))
	return nil
}

func recordStorefrontOTelGauge(name string, descriptor MetricDescriptor, labels map[string]string, value float64) error {
	instrument, err := storefrontOTelInstrument(name, descriptor.Type)
	if err != nil {
		return err
	}
	instrument.gauge.Record(context.Background(), value, metric.WithAttributes(storefrontMetricAttributes(descriptor, labels)...))
	return nil
}

func recordStorefrontOTelHistogram(name string, descriptor MetricDescriptor, labels map[string]string, value float64) error {
	instrument, err := storefrontOTelInstrument(name, descriptor.Type)
	if err != nil {
		return err
	}
	instrument.histogram.Record(context.Background(), value, metric.WithAttributes(storefrontMetricAttributes(descriptor, labels)...))
	return nil
}

func storefrontOTelInstrument(name string, typ string) (*storefrontOTelMetricInstrument, error) {
	if cached, ok := storefrontOTelMetricInstruments.Load(name); ok {
		instrument := cached.(*storefrontOTelMetricInstrument)
		if instrument.typ != typ {
			return nil, fmt.Errorf("metric %s OTel type drifted from %s to %s", name, instrument.typ, typ)
		}
		return instrument, nil
	}
	meter := otel.Meter(storefrontTelemetryMeterName)
	instrument := &storefrontOTelMetricInstrument{typ: typ}
	var err error
	switch typ {
	case "counter":
		instrument.counter, err = meter.Int64Counter(name)
	case "gauge":
		instrument.gauge, err = meter.Float64Gauge(name)
	case "histogram":
		instrument.histogram, err = meter.Float64Histogram(name)
	default:
		return nil, fmt.Errorf("metric %s has unsupported OTel type %s", name, typ)
	}
	if err != nil {
		return nil, err
	}
	cached, loaded := storefrontOTelMetricInstruments.LoadOrStore(name, instrument)
	if loaded {
		existing := cached.(*storefrontOTelMetricInstrument)
		if existing.typ != typ {
			return nil, fmt.Errorf("metric %s OTel type drifted from %s to %s", name, existing.typ, typ)
		}
		return existing, nil
	}
	return instrument, nil
}

func storefrontMetricAttributes(descriptor MetricDescriptor, labels map[string]string) []attribute.KeyValue {
	attributes := make([]attribute.KeyValue, 0, len(descriptor.Labels))
	for _, label := range descriptor.Labels {
		attributes = append(attributes, attribute.String(label, labels[label]))
	}
	return attributes
}

func prometheusStorefrontLabels(sample StorefrontMetricSample, extra map[string]string) string {
	labels := make([]string, 0, len(sample.LabelNames)+len(extra))
	for _, label := range sample.LabelNames {
		labels = append(labels, fmt.Sprintf(`%s="%s"`, label, prometheusSafeLabel(sample.Labels[label])))
	}
	extraNames := make([]string, 0, len(extra))
	for label := range extra {
		extraNames = append(extraNames, label)
	}
	sort.Strings(extraNames)
	for _, label := range extraNames {
		labels = append(labels, fmt.Sprintf(`%s="%s"`, label, prometheusSafeLabel(extra[label])))
	}
	return strings.Join(labels, ",")
}

func prometheusSafeLabel(value string) string {
	return strings.NewReplacer(`\`, `\\`, "\n", `\n`, `"`, `\"`).Replace(value)
}

func storefrontMetricSampleKey(sample StorefrontMetricSample) string {
	parts := []string{sample.Name}
	for _, label := range sample.LabelNames {
		parts = append(parts, label, sample.Labels[label])
	}
	return strings.Join(parts, "\x00")
}

func storefrontHistogramBounds(name string) []string {
	switch name {
	case "storefront_api_http_request_duration_seconds_bucket", "storefront_api_webhook_tenant_resolution_seconds_bucket", "storefront_api_audit_write_duration_seconds_bucket":
		return []string{"0.005", "0.01", "0.025", "0.05", "0.1", "0.25", "0.5", "1", "2.5", "5", "10"}
	default:
		return []string{"0.05", "0.1", "0.25", "0.5", "1", "2.5", "5", "10"}
	}
}
