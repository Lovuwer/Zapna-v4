package observability

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type AuthMetricSample struct {
	Name       string
	Type       string
	Labels     map[string]string
	LabelNames []string
	Count      uint64
	Sum        float64
	Buckets    map[string]uint64
	BucketLEs  []string
}

const runtimeAuthLogLimit = 256
const authTelemetryMeterName = "github.com/zapna/core/internal/observability/authstepup"

type authMetricCounter struct {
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

type authOTelMetricInstrument struct {
	typ       string
	counter   metric.Int64Counter
	gauge     metric.Float64Gauge
	histogram metric.Float64Histogram
}

var authMetricCounters sync.Map
var authOTelMetricInstruments sync.Map

var runtimeAuthLogs struct {
	mu   sync.Mutex
	logs []map[string]string
}

func RecordAuthMetric(name string, labels map[string]string) error {
	descriptor, ok := requiredMetricDescriptor(name)
	if !ok {
		return fmt.Errorf("unknown metric %s", name)
	}
	if descriptor.Type != "counter" {
		return fmt.Errorf("metric %s is not a counter", name)
	}
	if err := ValidateAuthMetricLabelValues(name, labels); err != nil {
		return err
	}
	values := make([]string, 0, len(descriptor.Labels))
	safeLabels := make(map[string]string, len(descriptor.Labels))
	for _, label := range descriptor.Labels {
		value := strings.TrimSpace(labels[label])
		values = append(values, value)
		safeLabels[label] = value
	}
	key := name + "\x00" + strings.Join(values, "\x00")
	counter, _ := authMetricCounters.LoadOrStore(key, &authMetricCounter{
		name:       name,
		typ:        descriptor.Type,
		labels:     safeLabels,
		labelNames: append([]string(nil), descriptor.Labels...),
	})
	typed := counter.(*authMetricCounter)
	typed.mu.Lock()
	defer typed.mu.Unlock()
	typed.count++
	if err := recordAuthOTelCounter(name, descriptor, safeLabels); err != nil {
		return err
	}
	return nil
}

func RecordAuthGauge(name string, labels map[string]string, value float64) error {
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
	if err := ValidateAuthMetricLabelValues(name, labels); err != nil {
		return err
	}
	values := make([]string, 0, len(descriptor.Labels))
	safeLabels := make(map[string]string, len(descriptor.Labels))
	for _, label := range descriptor.Labels {
		value := strings.TrimSpace(labels[label])
		values = append(values, value)
		safeLabels[label] = value
	}
	key := name + "\x00" + strings.Join(values, "\x00")
	counter, _ := authMetricCounters.LoadOrStore(key, &authMetricCounter{
		name:       name,
		typ:        descriptor.Type,
		labels:     safeLabels,
		labelNames: append([]string(nil), descriptor.Labels...),
	})
	typed := counter.(*authMetricCounter)
	typed.mu.Lock()
	defer typed.mu.Unlock()
	typed.sum = value
	if err := recordAuthOTelGauge(name, descriptor, safeLabels, value); err != nil {
		return err
	}
	return nil
}

func RecordAuthHistogram(name string, labels map[string]string, value float64) error {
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
	if err := ValidateAuthMetricLabelValues(name, labels); err != nil {
		return err
	}
	values := make([]string, 0, len(descriptor.Labels))
	safeLabels := make(map[string]string, len(descriptor.Labels))
	for _, label := range descriptor.Labels {
		value := strings.TrimSpace(labels[label])
		values = append(values, value)
		safeLabels[label] = value
	}
	key := name + "\x00" + strings.Join(values, "\x00")
	bounds := authHistogramBounds(name)
	counter, _ := authMetricCounters.LoadOrStore(key, &authMetricCounter{
		name:       name,
		typ:        descriptor.Type,
		labels:     safeLabels,
		labelNames: append([]string(nil), descriptor.Labels...),
		buckets:    make(map[string]uint64, len(bounds)+1),
		bucketLEs:  append([]string(nil), append(bounds, "+Inf")...),
	})
	typed := counter.(*authMetricCounter)
	typed.mu.Lock()
	defer typed.mu.Unlock()
	if typed.buckets == nil {
		typed.buckets = make(map[string]uint64, len(bounds)+1)
		typed.bucketLEs = append([]string(nil), append(bounds, "+Inf")...)
	}
	typed.count++
	typed.sum += value
	for _, bound := range bounds {
		parsed, parseErr := strconv.ParseFloat(bound, 64)
		if parseErr == nil && value <= parsed {
			typed.buckets[bound]++
		}
	}
	typed.buckets["+Inf"]++
	if err := recordAuthOTelHistogram(name, descriptor, safeLabels, value); err != nil {
		return err
	}
	return nil
}

func AuthMetricSamples() []AuthMetricSample {
	result := []AuthMetricSample{}
	authMetricCounters.Range(func(_, value any) bool {
		counter, ok := value.(*authMetricCounter)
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
		result = append(result, AuthMetricSample{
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
		return authMetricSampleKey(result[i]) < authMetricSampleKey(result[j])
	})
	return result
}

func RecordAuthLogFields(fields map[string]string) error {
	if err := ValidateAuthStepUpLogFields(fields); err != nil {
		return err
	}
	copy := make(map[string]string, len(fields))
	for key, value := range fields {
		copy[key] = value
	}
	runtimeAuthLogs.mu.Lock()
	runtimeAuthLogs.logs = append(runtimeAuthLogs.logs, copy)
	if len(runtimeAuthLogs.logs) > runtimeAuthLogLimit {
		runtimeAuthLogs.logs = append([]map[string]string(nil), runtimeAuthLogs.logs[len(runtimeAuthLogs.logs)-runtimeAuthLogLimit:]...)
	}
	runtimeAuthLogs.mu.Unlock()
	exportAuthLog(copy)
	return nil
}

func RuntimeAuthLogFields() []map[string]string {
	runtimeAuthLogs.mu.Lock()
	defer runtimeAuthLogs.mu.Unlock()
	result := make([]map[string]string, len(runtimeAuthLogs.logs))
	for i, fields := range runtimeAuthLogs.logs {
		copy := make(map[string]string, len(fields))
		for key, value := range fields {
			copy[key] = value
		}
		result[i] = copy
	}
	return result
}

func ResetAuthRuntimeTelemetryForTest() {
	authMetricCounters.Range(func(key, _ any) bool {
		authMetricCounters.Delete(key)
		return true
	})
	authOTelMetricInstruments.Range(func(key, _ any) bool {
		authOTelMetricInstruments.Delete(key)
		return true
	})
	runtimeAuthLogs.mu.Lock()
	defer runtimeAuthLogs.mu.Unlock()
	runtimeAuthLogs.logs = nil
}

func recordAuthOTelCounter(name string, descriptor MetricDescriptor, labels map[string]string) error {
	instrument, err := authOTelInstrument(name, descriptor.Type)
	if err != nil {
		return err
	}
	instrument.counter.Add(context.Background(), 1, metric.WithAttributes(authMetricAttributes(descriptor, labels)...))
	return nil
}

func recordAuthOTelGauge(name string, descriptor MetricDescriptor, labels map[string]string, value float64) error {
	instrument, err := authOTelInstrument(name, descriptor.Type)
	if err != nil {
		return err
	}
	instrument.gauge.Record(context.Background(), value, metric.WithAttributes(authMetricAttributes(descriptor, labels)...))
	return nil
}

func recordAuthOTelHistogram(name string, descriptor MetricDescriptor, labels map[string]string, value float64) error {
	instrument, err := authOTelInstrument(name, descriptor.Type)
	if err != nil {
		return err
	}
	instrument.histogram.Record(context.Background(), value, metric.WithAttributes(authMetricAttributes(descriptor, labels)...))
	return nil
}

func authOTelInstrument(name string, typ string) (*authOTelMetricInstrument, error) {
	if cached, ok := authOTelMetricInstruments.Load(name); ok {
		instrument := cached.(*authOTelMetricInstrument)
		if instrument.typ != typ {
			return nil, fmt.Errorf("metric %s OTel type drifted from %s to %s", name, instrument.typ, typ)
		}
		return instrument, nil
	}
	meter := otel.Meter(authTelemetryMeterName)
	instrument := &authOTelMetricInstrument{typ: typ}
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
	cached, loaded := authOTelMetricInstruments.LoadOrStore(name, instrument)
	if loaded {
		existing := cached.(*authOTelMetricInstrument)
		if existing.typ != typ {
			return nil, fmt.Errorf("metric %s OTel type drifted from %s to %s", name, existing.typ, typ)
		}
		return existing, nil
	}
	return instrument, nil
}

func authMetricAttributes(descriptor MetricDescriptor, labels map[string]string) []attribute.KeyValue {
	attributes := make([]attribute.KeyValue, 0, len(descriptor.Labels))
	for _, label := range descriptor.Labels {
		attributes = append(attributes, attribute.String(label, labels[label]))
	}
	return attributes
}

func authMetricSampleKey(sample AuthMetricSample) string {
	parts := []string{sample.Name}
	for _, label := range sample.LabelNames {
		parts = append(parts, label, sample.Labels[label])
	}
	return strings.Join(parts, "\x00")
}

func authHistogramBounds(name string) []string {
	switch name {
	case "auth_identity_adapter_latency_seconds", "auth_proof_provider_latency_seconds":
		return []string{"0.05", "0.1", "0.25", "0.5", "1", "2.5", "5", "10"}
	default:
		return []string{"0.05", "0.1", "0.25", "0.5", "1", "2.5", "5", "10"}
	}
}
