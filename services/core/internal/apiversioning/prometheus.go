package apiversioning

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/zapna/core/internal/observability"
)

func PrometheusMetricText() string {
	var builder strings.Builder
	for _, metric := range RouteRequestMetrics() {
		fmt.Fprintf(&builder,
			"api_version_route_requests_total{route_pattern=\"%s\",method=\"%s\",api_major=\"%s\",route_status=\"%s\",client_surface=\"%s\",outcome=\"%s\"} %d\n",
			prometheusLabel(metric.RoutePattern),
			prometheusLabel(metric.Method),
			strconv.Itoa(metric.APIMajor),
			prometheusLabel(metric.RouteStatus),
			prometheusLabel(metric.ClientSurface),
			prometheusLabel(metric.Outcome),
			metric.Count,
		)
	}
	for _, metric := range RegistryMismatchMetrics() {
		fmt.Fprintf(&builder,
			"api_version_registry_mismatch_total{environment=\"%s\",mismatch_type=\"%s\"} %d\n",
			prometheusLabel(metric.Environment),
			prometheusLabel(metric.MismatchType),
			metric.Count,
		)
	}
	for _, metric := range DeprecationHeaderMetrics() {
		fmt.Fprintf(&builder,
			"api_version_deprecation_headers_total{route_pattern=\"%s\",method=\"%s\",api_major=\"%s\"} %d\n",
			prometheusLabel(metric.RoutePattern),
			prometheusLabel(metric.Method),
			strconv.Itoa(metric.APIMajor),
			metric.Count,
		)
	}
	for _, metric := range SunsetResponseMetrics() {
		fmt.Fprintf(&builder,
			"api_version_sunset_responses_total{route_pattern=\"%s\",method=\"%s\",client_surface=\"%s\"} %d\n",
			prometheusLabel(metric.RoutePattern),
			prometheusLabel(metric.Method),
			prometheusLabel(metric.ClientSurface),
			metric.Count,
		)
	}
	for _, metric := range UnsupportedRouteRequestMetrics() {
		fmt.Fprintf(&builder,
			"api_version_unsupported_route_requests_total{route_pattern=\"%s\",method=\"%s\",app=\"%s\",platform=\"%s\",native_version_bucket=\"%s\",api_client_version_bucket=\"%s\"} %d\n",
			prometheusLabel(metric.RoutePattern),
			prometheusLabel(metric.Method),
			prometheusLabel(metric.App),
			prometheusLabel(metric.Platform),
			prometheusLabel(metric.NativeVersionBucket),
			prometheusLabel(metric.APIClientVersionBucket),
			metric.Count,
		)
	}
	for _, metric := range SunsetGatePassMetrics() {
		fmt.Fprintf(&builder,
			"api_version_sunset_gate_pass{route_pattern=\"%s\",method=\"%s\",app=\"%s\",platform=\"%s\",gate_type=\"%s\"} %d\n",
			prometheusLabel(metric.RoutePattern),
			prometheusLabel(metric.Method),
			prometheusLabel(metric.App),
			prometheusLabel(metric.Platform),
			prometheusLabel(metric.GateType),
			metric.Value,
		)
	}
	for _, metric := range SunsetGateEvidenceMetrics() {
		fmt.Fprintf(&builder,
			"api_version_sunset_gate_query_window_start_timestamp_seconds{route_pattern=\"%s\",method=\"%s\",app=\"%s\",platform=\"%s\",gate_type=\"%s\"} %d\n",
			prometheusLabel(metric.RoutePattern),
			prometheusLabel(metric.Method),
			prometheusLabel(metric.App),
			prometheusLabel(metric.Platform),
			prometheusLabel(metric.GateType),
			metric.QueryWindowStart.Unix(),
		)
		fmt.Fprintf(&builder,
			"api_version_sunset_gate_query_window_end_timestamp_seconds{route_pattern=\"%s\",method=\"%s\",app=\"%s\",platform=\"%s\",gate_type=\"%s\"} %d\n",
			prometheusLabel(metric.RoutePattern),
			prometheusLabel(metric.Method),
			prometheusLabel(metric.App),
			prometheusLabel(metric.Platform),
			prometheusLabel(metric.GateType),
			metric.QueryWindowEnd.Unix(),
		)
		fmt.Fprintf(&builder,
			"api_version_sunset_gate_rounded_active_installs{route_pattern=\"%s\",method=\"%s\",app=\"%s\",platform=\"%s\",gate_type=\"%s\"} %d\n",
			prometheusLabel(metric.RoutePattern),
			prometheusLabel(metric.Method),
			prometheusLabel(metric.App),
			prometheusLabel(metric.Platform),
			prometheusLabel(metric.GateType),
			metric.RoundedActiveInstalls,
		)
	}
	for _, metric := range APIContractBreakingChangeMetrics() {
		fmt.Fprintf(&builder,
			"api_contract_breaking_change_detected_total{change_type=\"%s\"} %d\n",
			prometheusLabel(metric.Label),
			metric.Count,
		)
	}
	for _, metric := range CompatibilityDecisionMetrics() {
		fmt.Fprintf(&builder,
			"api_client_compatibility_decisions_total{app=\"%s\",platform=\"%s\",decision=\"%s\",api_client_major=\"%s\",native_version_bucket=\"%s\"} %d\n",
			prometheusLabel(metric.App),
			prometheusLabel(metric.Platform),
			prometheusLabel(metric.Decision),
			prometheusLabel(metric.APIClientMajor),
			prometheusLabel(metric.NativeVersionBucket),
			metric.Count,
		)
	}
	for _, metric := range MobileActiveInstallMetrics() {
		fmt.Fprintf(&builder,
			"mobile_active_installs{app=\"%s\",platform=\"%s\",native_version_bucket=\"%s\",runtime_version_bucket=\"%s\",api_client_version_bucket=\"%s\",channel=\"%s\"} %d\n",
			prometheusLabel(metric.App),
			prometheusLabel(metric.Platform),
			prometheusLabel(metric.NativeVersionBucket),
			prometheusLabel(metric.RuntimeVersionBucket),
			prometheusLabel(metric.APIClientVersionBucket),
			prometheusLabel(metric.Channel),
			metric.Value,
		)
	}
	for _, metric := range ActiveMobileTelemetryMetrics() {
		value := 0
		if metric.Present {
			value = 1
		}
		fmt.Fprintf(&builder,
			"api_version_active_mobile_telemetry_present{app=\"%s\",platform=\"%s\",environment=\"%s\"} %d\n",
			prometheusLabel(metric.App),
			prometheusLabel(metric.Platform),
			prometheusLabel(metric.Environment),
			value,
		)
	}
	for _, metric := range ForceUpgradeResponseMetrics() {
		fmt.Fprintf(&builder,
			"mobile_force_upgrade_responses_total{app=\"%s\",platform=\"%s\",reason_code=\"%s\"} %d\n",
			prometheusLabel(metric.App),
			prometheusLabel(metric.Platform),
			prometheusLabel(metric.ReasonCode),
			metric.Count,
		)
	}
	for _, metric := range BlockedClientSupportReadMetrics() {
		fmt.Fprintf(&builder,
			"api_version_blocked_client_support_requests_total{app=\"%s\",platform=\"%s\",decision=\"%s\",support_code=\"%s\"} %d\n",
			prometheusLabel(metric.App),
			prometheusLabel(metric.Platform),
			prometheusLabel(metric.Decision),
			prometheusLabel(metric.SupportCode),
			metric.Count,
		)
	}
	for _, metric := range EASRolloutDecisionMetrics() {
		fmt.Fprintf(&builder,
			"api_version_eas_rollout_decisions_total{app=\"%s\",platform=\"%s\",channel=\"%s\",runtime_version=\"%s\",decision=\"%s\",to_state=\"%s\"} %d\n",
			prometheusLabel(metric.App),
			prometheusLabel(metric.Platform),
			prometheusLabel(metric.Channel),
			prometheusLabel(metric.RuntimeVersion),
			prometheusLabel(metric.Decision),
			prometheusLabel(metric.ToState),
			metric.Count,
		)
	}
	for _, metric := range EASRolloutErrorRateMetrics() {
		fmt.Fprintf(&builder,
			"eas_update_rollout_error_rate{app=\"%s\",platform=\"%s\",channel=\"%s\",runtime_version=\"%s\",rollout_id=\"%s\"} %s\n",
			prometheusLabel(metric.App),
			prometheusLabel(metric.Platform),
			prometheusLabel(metric.Channel),
			prometheusLabel(metric.RuntimeVersion),
			prometheusLabel(metric.RolloutID),
			strconv.FormatFloat(metric.Value, 'f', -1, 64),
		)
	}
	for _, metric := range VersionPolicyLatencyBucketMetrics() {
		fmt.Fprintf(&builder,
			"version_policy_latency_ms_bucket{decision=\"%s\",app=\"%s\",platform=\"%s\",le=\"%s\"} %d\n",
			prometheusLabel(metric.Decision),
			prometheusLabel(metric.App),
			prometheusLabel(metric.Platform),
			prometheusLabel(metric.LE),
			metric.Count,
		)
	}
	for _, metric := range RouteInventoryLatencyBucketMetrics() {
		fmt.Fprintf(&builder,
			"api_version_route_inventory_latency_ms_bucket{endpoint=\"%s\",le=\"%s\"} %d\n",
			prometheusLabel(metric.Endpoint),
			prometheusLabel(metric.LE),
			metric.Count,
		)
	}
	for _, metric := range StepUpChallengeLatencyBucketMetrics() {
		fmt.Fprintf(&builder,
			"auth_step_up_challenge_create_latency_ms_bucket{le=\"%s\"} %d\n",
			prometheusLabel(metric.LE),
			metric.Count,
		)
	}
	for _, metric := range StepUpTokenConsumeLatencyBucketMetrics() {
		fmt.Fprintf(&builder,
			"auth_step_up_token_consume_latency_ms_bucket{le=\"%s\"} %d\n",
			prometheusLabel(metric.LE),
			metric.Count,
		)
	}
	for _, metric := range observability.AuthMetricSamples() {
		if metric.Type == "gauge" {
			fmt.Fprintf(&builder, "%s{%s} %s\n",
				metric.Name,
				prometheusAuthLabels(metric, nil),
				strconv.FormatFloat(metric.Sum, 'f', -1, 64),
			)
			continue
		}
		if metric.Type == "histogram" {
			for _, le := range metric.BucketLEs {
				fmt.Fprintf(&builder, "%s_bucket{%s} %d\n",
					metric.Name,
					prometheusAuthLabels(metric, map[string]string{"le": le}),
					metric.Buckets[le],
				)
			}
			fmt.Fprintf(&builder, "%s_sum{%s} %s\n",
				metric.Name,
				prometheusAuthLabels(metric, nil),
				strconv.FormatFloat(metric.Sum, 'f', -1, 64),
			)
			fmt.Fprintf(&builder, "%s_count{%s} %d\n",
				metric.Name,
				prometheusAuthLabels(metric, nil),
				metric.Count,
			)
			continue
		}
		fmt.Fprintf(&builder, "%s{%s} %d\n",
			metric.Name,
			prometheusAuthLabels(metric, nil),
			metric.Count,
		)
	}
	fmt.Fprintf(&builder, "api_version_deprecation_header_audit_missing_total %d\n", DeprecationHeaderAuditMissingTotal())
	fmt.Fprintf(&builder, "api_version_compatibility_decision_service_up %d\n", CompatibilityDecisionServiceUp())
	return builder.String()
}

func prometheusAuthLabels(metric observability.AuthMetricSample, extra map[string]string) string {
	labels := make([]string, 0, len(metric.LabelNames)+len(extra))
	for _, label := range metric.LabelNames {
		labels = append(labels, fmt.Sprintf(`%s="%s"`, label, prometheusLabel(metric.Labels[label])))
	}
	extraNames := make([]string, 0, len(extra))
	for label := range extra {
		extraNames = append(extraNames, label)
	}
	sort.Strings(extraNames)
	for _, label := range extraNames {
		labels = append(labels, fmt.Sprintf(`%s="%s"`, label, prometheusLabel(extra[label])))
	}
	return strings.Join(labels, ",")
}

func prometheusLabel(value string) string {
	return strings.NewReplacer(`\`, `\\`, "\n", `\n`, `"`, `\"`).Replace(value)
}
