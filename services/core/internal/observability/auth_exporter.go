package observability

import (
	"context"
	"log/slog"
	"sort"
	"strings"
	"sync/atomic"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
)

type AuthOperationalTelemetryExporter interface {
	ExportAuthLog(fields map[string]string)
	ExportAuthSpan(span RuntimeTraceSpan)
}

type SlogAuthOperationalTelemetryExporter struct{}

type OpenTelemetryAuthOperationalTelemetryExporter struct {
	TracerName string
	Fallback   AuthOperationalTelemetryExporter
}

type noopAuthOperationalTelemetryExporter struct{}

type authOperationalTelemetryExporterHolder struct {
	exporter AuthOperationalTelemetryExporter
}

var authOperationalTelemetryExporter atomic.Value

func init() {
	SetAuthOperationalTelemetryExporter(OpenTelemetryAuthOperationalTelemetryExporter{
		TracerName: "github.com/zapna/core/internal/observability/authstepup",
		Fallback:   SlogAuthOperationalTelemetryExporter{},
	})
}

func SetAuthOperationalTelemetryExporter(exporter AuthOperationalTelemetryExporter) {
	if exporter == nil {
		exporter = noopAuthOperationalTelemetryExporter{}
	}
	authOperationalTelemetryExporter.Store(authOperationalTelemetryExporterHolder{exporter: exporter})
}

func exportAuthLog(fields map[string]string) {
	holder, _ := authOperationalTelemetryExporter.Load().(authOperationalTelemetryExporterHolder)
	if holder.exporter == nil {
		return
	}
	holder.exporter.ExportAuthLog(fields)
}

func exportAuthSpan(span RuntimeTraceSpan) {
	holder, _ := authOperationalTelemetryExporter.Load().(authOperationalTelemetryExporterHolder)
	if holder.exporter == nil {
		return
	}
	holder.exporter.ExportAuthSpan(span)
}

func (SlogAuthOperationalTelemetryExporter) ExportAuthLog(fields map[string]string) {
	slog.Info("auth_step_up_event", sortedSlogArgs(fields)...)
}

func (SlogAuthOperationalTelemetryExporter) ExportAuthSpan(span RuntimeTraceSpan) {
	args := []any{"span_name", span.Name}
	if span.Traceparent != "" {
		args = append(args, "traceparent", span.Traceparent)
	}
	args = append(args, sortedSlogArgs(span.Attributes)...)
	slog.Info("auth_step_up_span", args...)
}

func (e OpenTelemetryAuthOperationalTelemetryExporter) ExportAuthLog(fields map[string]string) {
	ctx := context.Background()
	if traceparent := strings.TrimSpace(fields["traceparent"]); traceparent != "" {
		ctx = propagation.TraceContext{}.Extract(ctx, propagation.MapCarrier{"traceparent": traceparent})
	}
	_, span := otel.Tracer(e.tracerName()).Start(ctx, "auth.step_up.log")
	span.SetAttributes(authTelemetryAttributes(fields)...)
	span.End()
	if e.Fallback != nil {
		e.Fallback.ExportAuthLog(fields)
	}
}

func (e OpenTelemetryAuthOperationalTelemetryExporter) ExportAuthSpan(runtimeSpan RuntimeTraceSpan) {
	ctx := context.Background()
	if runtimeSpan.Traceparent != "" {
		ctx = propagation.TraceContext{}.Extract(ctx, propagation.MapCarrier{"traceparent": runtimeSpan.Traceparent})
	}
	_, span := otel.Tracer(e.tracerName()).Start(ctx, runtimeSpan.Name)
	span.SetAttributes(authTelemetryAttributes(runtimeSpan.Attributes)...)
	span.End()
	if e.Fallback != nil {
		e.Fallback.ExportAuthSpan(runtimeSpan)
	}
}

func (e OpenTelemetryAuthOperationalTelemetryExporter) tracerName() string {
	if e.TracerName != "" {
		return e.TracerName
	}
	return "github.com/zapna/core/internal/observability/authstepup"
}

func (noopAuthOperationalTelemetryExporter) ExportAuthLog(map[string]string) {}

func (noopAuthOperationalTelemetryExporter) ExportAuthSpan(RuntimeTraceSpan) {}

func authTelemetryAttributes(fields map[string]string) []attribute.KeyValue {
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	sort.Strings(names)
	attributes := make([]attribute.KeyValue, 0, len(names))
	for _, name := range names {
		attributes = append(attributes, attribute.String(name, fields[name]))
	}
	return attributes
}

func sortedSlogArgs(fields map[string]string) []any {
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	sort.Strings(names)
	args := make([]any, 0, len(names)*2)
	for _, name := range names {
		args = append(args, name, fields[name])
	}
	return args
}
