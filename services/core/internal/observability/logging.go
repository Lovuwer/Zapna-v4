package observability

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"sort"
	"strings"
	"sync"
)

var requiredRequestLogFields = []string{
	"timestamp",
	"level",
	"service",
	"environment",
	"request_id",
	"trace_id",
	"method",
	"route_pattern",
	"api_major",
	"schema_version",
	"route_status",
	"client_surface",
	"app",
	"platform",
	"native_version_bucket",
	"runtime_version_bucket",
	"api_client_version_bucket",
	"compatibility_decision",
	"policy_id",
	"operation_id",
	"tenant_id_hash",
	"actor_type",
	"actor_id_hash",
	"status",
	"error_code",
	"latency_ms",
	"idempotency_scope",
	"idempotency_key_hash",
	"rate_limit_policy",
	"audit_event",
}

const runtimeStorefrontLogLimit = 256

type runtimeLogBuffer struct {
	mu   sync.Mutex
	logs []map[string]string
}

var runtimeStorefrontLogs runtimeLogBuffer
var runtimeImportParserLogs runtimeLogBuffer

var requiredAuthStepUpLogFields = []string{
	"timestamp",
	"schema_version",
	"level",
	"event_name",
	"request_id",
	"outcome",
	"reason_code",
	"latency_ms",
}

var allowedAuthStepUpLogFields = map[string]struct{}{
	"timestamp":         {},
	"schema_version":    {},
	"level":             {},
	"event_name":        {},
	"request_id":        {},
	"outcome":           {},
	"reason_code":       {},
	"latency_ms":        {},
	"tenant_id":         {},
	"actor_id":          {},
	"session_id":        {},
	"device_binding_id": {},
	"phone_hmac_prefix": {},
	"ip_hash_prefix":    {},
	"action_key":        {},
	"target_hash":       {},
	"risk_state":        {},
	"provider":          {},
	"traceparent":       {},
}

var hashFields = map[string]struct{}{
	"tenant_id_hash":            {},
	"actor_id_hash":             {},
	"idempotency_key_hash":      {},
	"target_tenant_id_hash":     {},
	"ip_hash":                   {},
	"user_agent_hash":           {},
	"device_hash":               {},
	"provider_account_ref_hash": {},
}

var forbiddenAuthStepUpLogKeys = map[string]struct{}{
	"raw_otp":               {},
	"otp":                   {},
	"raw_token":             {},
	"token":                 {},
	"raw_phone":             {},
	"phone":                 {},
	"phone_number":          {},
	"full_ip":               {},
	"ip_address":            {},
	"provider_secret":       {},
	"private_key":           {},
	"full_address":          {},
	"address":               {},
	"full_provider_payload": {},
	"provider_payload":      {},
	"raw_provider_payload":  {},
	"request_body":          {},
	"response_body":         {},
	"raw_body":              {},
}

var (
	phonePattern                = regexp.MustCompile(`(?i)(?:\+?91[- ]?)?[6-9][0-9]{9}\b`)
	bearerPattern               = regexp.MustCompile(`(?i)\bbearer\s+[a-z0-9._~+/=-]{8,}`)
	otpPattern                  = regexp.MustCompile(`(?i)\botp(?:\s|=|:|-)*[0-9]{4,8}\b`)
	emailPattern                = regexp.MustCompile(`(?i)\b[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}\b`)
	rawIPPattern                = regexp.MustCompile(`\b(?:[0-9]{1,3}\.){3}[0-9]{1,3}\b`)
	secretPattern               = regexp.MustCompile(`(?i)\b(?:secret|token|api[_-]?key|password)\s*[=:]\s*[^,\s]+`)
	paymentIDPattern            = regexp.MustCompile(`(?i)\b(?:pay|payment|order|card|vpa|upi)_[a-z0-9]{8,}\b`)
	rawProviderPattern          = regexp.MustCompile(`(?i)\b(?:raw_body|request_body|response_body|provider_secret|webhook_secret|install_id|device_id|account_id|tenant_name|order_id|raw_ip|ip_address|address)\b`)
	unsafeValuePattern          = regexp.MustCompile(`(?i)\b(?:raw_body|request_body|response_body|provider_secret|webhook_secret)\b`)
	privateKeyPattern           = regexp.MustCompile(`(?i)-----BEGIN [A-Z ]*PRIVATE KEY-----`)
	fullAddressPattern          = regexp.MustCompile(`(?i)\b[0-9]{1,6}\s+[a-z0-9 .'-]+(?:street|st\.|road|rd\.|avenue|ave\.|layout|nagar|bengaluru|bangalore|mumbai|delhi|pune|chennai|hyderabad)\b`)
	concreteRoutePattern        = regexp.MustCompile(`(?i)/(?:[a-z]+_[a-z0-9]{3,}|[0-9]{4,}|[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})(?:/|$)`)
	safeHashValuePattern        = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	safeScopedRefPattern        = regexp.MustCompile(`^(?:tenant|actor|session|device):sha256:[0-9a-f]{8,64}$`)
	safePrefixPattern           = regexp.MustCompile(`^(?:sha256|hmac-sha256):[0-9a-f]{8,64}$`)
	safeTargetPattern           = regexp.MustCompile(`^(?:target:sha256:[0-9a-f]{8,64}|v[0-9]+:[a-z0-9_-]+:[a-z0-9_-]+|sha256:[0-9a-f]{64}|hmac-sha256:[0-9a-f]{8,64}|unavailable)$`)
	safeSymbolPattern           = regexp.MustCompile(`^[a-z][a-z0-9_.-]{0,96}$`)
	safeTraceparentPattern      = regexp.MustCompile(`^00-[0-9a-f]{32}-[0-9a-f]{16}-[0-9a-f]{2}$`)
	safeRequestIDPattern        = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	safeParserDigestPrefix      = regexp.MustCompile(`^sha256:[0-9a-f]{8,16}$`)
	uploadSensitiveKeyPattern   = regexp.MustCompile(`(?i)(?:storage|object|bucket|key|url|policy|form|aws|credential|signature|token|filename|checksum|sha(?:256)?|row|cell|scanner|provider|threat|exif|xmp|iptc|actor|session|tenant|store|outlet|upload_id)`)
	uploadSensitiveValuePattern = regexp.MustCompile(`(?i)(?:https?://|x-amz-|\bAKIA[0-9A-Z]{16}\b|\b[0-9a-f]{64}\b|\bClamAV\s|\bFOUND\b|Eicar|GPSLatitude|<\?xml|PK\x03\x04)`)
)

var uploadTelemetryFields = setOf("event_name", "kind", "state", "result", "problem_code", "env", "request_id", "traceparent", "alert")
var uploadTelemetryEvents = setOf("upload.create", "upload.finalize", "upload.readiness", "upload.cancel", "upload.scan", "upload.process", "upload.quarantine")
var importParserTelemetryFields = setOf(
	"event_name", "request_id", "traceparent", "parse_run_ref", "upload_ref", "parser_version",
	"import_kind", "state", "code", "result", "row_count_physical", "row_count_staged", "row_count_error",
	"duration_ms", "digest_prefix",
)
var importParserTelemetryEvents = setOf(
	"import_parser.run", "import_parser.worker", "import_parser.security", "import_parser.idempotency",
	"import_parser.emergency_cancel", "import_parser.sample_scrub", "import_parser.handoff",
)

func ValidateUploadTelemetryFields(fields map[string]string) error {
	if len(fields) == 0 {
		return errors.New("upload telemetry fields are required")
	}
	for key, value := range fields {
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if _, allowed := uploadTelemetryFields[key]; !allowed || uploadSensitiveKeyPattern.MatchString(key) {
			return fmt.Errorf("upload telemetry field %q is forbidden", key)
		}
		if value == "" || ContainsUnsafeTelemetryValue(value) || uploadSensitiveValuePattern.MatchString(value) {
			return fmt.Errorf("upload telemetry field %q contains private or unbounded data", key)
		}
		if !uploadTelemetryFieldValueAllowed(key, value) {
			return fmt.Errorf("upload telemetry field %q is unbounded", key)
		}
	}
	if _, ok := fields["event_name"]; !ok {
		return errors.New("upload telemetry event_name is required")
	}
	return nil
}

func ScrubUploadLogFields(fields map[string]string) map[string]string {
	scrubbed := make(map[string]string, len(fields))
	for key, value := range fields {
		if _, allowed := uploadTelemetryFields[key]; !allowed || uploadSensitiveKeyPattern.MatchString(key) ||
			ContainsUnsafeTelemetryValue(value) || uploadSensitiveValuePattern.MatchString(value) ||
			!uploadTelemetryFieldValueAllowed(key, strings.TrimSpace(value)) {
			scrubbed[key] = "[redacted_upload_data]"
			continue
		}
		scrubbed[key] = strings.TrimSpace(value)
	}
	return scrubbed
}

func uploadTelemetryFieldValueAllowed(key string, value string) bool {
	switch key {
	case "event_name":
		_, ok := uploadTelemetryEvents[value]
		return ok
	case "kind":
		_, ok := uploadMetricKinds[value]
		return ok
	case "state":
		_, ok := uploadMetricStates[value]
		return ok
	case "result":
		_, ok := uploadMetricResults[value]
		return ok
	case "problem_code":
		_, ok := uploadMetricProblemCodes[value]
		return ok
	case "env":
		_, ok := uploadMetricEnvironments[value]
		return ok
	case "request_id":
		return safeRequestIDPattern.MatchString(value) || value == "unavailable"
	case "traceparent":
		return safeTraceparentPattern.MatchString(value)
	case "alert":
		return value == "true" || value == "false"
	default:
		return false
	}
}

func ValidateImportParserTelemetryFields(fields map[string]string) error {
	if len(fields) == 0 {
		return errors.New("import parser telemetry fields are required")
	}
	for key, value := range fields {
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if _, allowed := importParserTelemetryFields[key]; !allowed {
			return fmt.Errorf("import parser telemetry field %q is forbidden", key)
		}
		if value == "" || ContainsUnsafeTelemetryValue(value) || !importParserTelemetryFieldValueAllowed(key, value) {
			return fmt.Errorf("import parser telemetry field %q contains private or unbounded data", key)
		}
	}
	for _, required := range []string{"event_name", "request_id"} {
		if strings.TrimSpace(fields[required]) == "" {
			return fmt.Errorf("import parser telemetry field %q is required", required)
		}
	}
	return nil
}

func importParserTelemetryFieldValueAllowed(key, value string) bool {
	switch key {
	case "event_name":
		_, ok := importParserTelemetryEvents[value]
		return ok
	case "request_id":
		return safeRequestIDPattern.MatchString(value) || value == "unavailable"
	case "traceparent":
		return safeTraceparentPattern.MatchString(value)
	case "parse_run_ref":
		return safeImportParserScopedRef("parse_run", value)
	case "upload_ref":
		return safeImportParserScopedRef("upload", value)
	case "parser_version":
		return safeSymbolPattern.MatchString(value)
	case "import_kind":
		_, ok := importParserMetricKinds[value]
		return ok
	case "state":
		_, ok := importParserMetricStates[value]
		return ok
	case "code":
		_, ok := importParserMetricCodes[value]
		return ok
	case "result":
		_, ok := importParserMetricResults[value]
		return ok
	case "row_count_physical", "row_count_staged", "row_count_error", "duration_ms":
		return isNonNegativeInteger(value)
	case "digest_prefix":
		return safeParserDigestPrefix.MatchString(value)
	default:
		return false
	}
}

func safeImportParserScopedRef(kind, value string) bool {
	id, ok := strings.CutPrefix(value, kind+":")
	return ok && safeRequestIDPattern.MatchString(id)
}

func CompleteRequestLogFields() map[string]string {
	return map[string]string{
		"timestamp":                 "2026-06-28T00:00:00Z",
		"level":                     "info",
		"service":                   "core",
		"environment":               "staging",
		"request_id":                "11111111-1111-4111-8111-111111111111",
		"trace_id":                  "00-11111111111111111111111111111111-1111111111111111-01",
		"method":                    "GET",
		"route_pattern":             "/v1/_meta/routes",
		"api_major":                 "1",
		"schema_version":            "1.0.0",
		"route_status":              "active",
		"client_surface":            "system",
		"app":                       "none",
		"platform":                  "none",
		"native_version_bucket":     "none",
		"runtime_version_bucket":    "none",
		"api_client_version_bucket": "none",
		"compatibility_decision":    "allow",
		"policy_id":                 "none",
		"operation_id":              "listAPIRoutes",
		"tenant_id_hash":            SafeHash("tenant-a"),
		"actor_type":                "system",
		"actor_id_hash":             SafeHash("actor-a"),
		"status":                    "200",
		"error_code":                "none",
		"latency_ms":                "12",
		"idempotency_scope":         "none",
		"idempotency_key_hash":      SafeHash("none"),
		"rate_limit_policy":         "system.read.default.v1",
		"audit_event":               "api.versioning.route_inventory.read",
	}
}

func RequiredRequestLogFields() []string {
	fields := append([]string(nil), requiredRequestLogFields...)
	sort.Strings(fields)
	return fields
}

func ValidateRequestLogFields(fields map[string]string) error {
	if fields == nil {
		return errors.New("request log fields are required")
	}
	for _, field := range requiredRequestLogFields {
		if strings.TrimSpace(fields[field]) == "" {
			return fmt.Errorf("request log field %q is required", field)
		}
	}
	for key, value := range fields {
		if _, ok := hashFields[key]; ok && value != "none" && !safeHashValuePattern.MatchString(value) {
			return fmt.Errorf("request log field %q must contain a safe hash", key)
		}
		if rawProviderPattern.MatchString(key) || ContainsUnsafeTelemetryValue(value) {
			return fmt.Errorf("request log field %q contains unsafe telemetry", key)
		}
	}
	return nil
}

func RecordStorefrontLog(fields map[string]string) error {
	scrubbed := ScrubLogFields(fields)
	if err := ValidateRequestLogFields(scrubbed); err != nil {
		return err
	}
	appendRuntimeLog(&runtimeStorefrontLogs, scrubbed)
	return nil
}

func RuntimeStorefrontLogFields() []map[string]string {
	return runtimeLogFields(&runtimeStorefrontLogs)
}

func ResetStorefrontRuntimeLogsForTest() {
	resetRuntimeLogs(&runtimeStorefrontLogs)
}

func RecordImportParserLogFields(fields map[string]string) error {
	if err := ValidateImportParserTelemetryFields(fields); err != nil {
		return err
	}
	appendRuntimeLog(&runtimeImportParserLogs, fields)
	slog.Info("import_parser_event", sortedSlogArgs(fields)...)
	return nil
}

func RuntimeImportParserLogFields() []map[string]string {
	return runtimeLogFields(&runtimeImportParserLogs)
}

func ResetImportParserRuntimeLogsForTest() {
	resetRuntimeLogs(&runtimeImportParserLogs)
}

func appendRuntimeLog(buffer *runtimeLogBuffer, fields map[string]string) {
	copied := cloneRuntimeLogFields(fields)
	buffer.mu.Lock()
	buffer.logs = append(buffer.logs, copied)
	if len(buffer.logs) > runtimeStorefrontLogLimit {
		buffer.logs = append([]map[string]string(nil), buffer.logs[len(buffer.logs)-runtimeStorefrontLogLimit:]...)
	}
	buffer.mu.Unlock()
}

func runtimeLogFields(buffer *runtimeLogBuffer) []map[string]string {
	buffer.mu.Lock()
	defer buffer.mu.Unlock()
	result := make([]map[string]string, len(buffer.logs))
	for i, fields := range buffer.logs {
		result[i] = cloneRuntimeLogFields(fields)
	}
	return result
}

func resetRuntimeLogs(buffer *runtimeLogBuffer) {
	buffer.mu.Lock()
	defer buffer.mu.Unlock()
	buffer.logs = nil
}

func cloneRuntimeLogFields(fields map[string]string) map[string]string {
	copied := make(map[string]string, len(fields))
	for key, value := range fields {
		copied[key] = value
	}
	return copied
}

func CompleteAPIVersioningLogFields() map[string]string {
	fields := CompleteRequestLogFields()
	fields["route_pattern"] = "/v1/customer/{order_id}"
	fields["operation_id"] = "getCustomerOrder"
	fields["client_surface"] = "mobile"
	fields["app"] = "customer"
	fields["platform"] = "android"
	fields["compatibility_decision"] = "allow"
	fields["policy_id"] = "policy-fixture"
	fields["actor_id"] = "none"
	return fields
}

func ValidateAPIVersioningLogFields(fields map[string]string, adminWrite bool) error {
	if err := ValidateRequestLogFields(fields); err != nil {
		return err
	}
	routePattern := strings.TrimSpace(fields["route_pattern"])
	if routePattern == "" || concreteRoutePattern.MatchString(routePattern) {
		return fmt.Errorf("route_pattern must be a registered route pattern, not a concrete URL")
	}
	actorID := strings.TrimSpace(fields["actor_id"])
	if actorID != "" && actorID != "none" {
		if !adminWrite {
			return fmt.Errorf("actor_id is allowed only for authenticated admin writes")
		}
		if !safeHashValuePattern.MatchString(actorID) {
			return fmt.Errorf("actor_id must contain a safe hash")
		}
	}
	return nil
}

func CompleteAuthStepUpLogFields() map[string]string {
	return map[string]string{
		"timestamp":      "2026-07-01T00:00:00Z",
		"schema_version": "auth-step-up-telemetry-v1",
		"level":          "info",
		"event_name":     "auth.step_up.challenge_created",
		"request_id":     "11111111-1111-4111-8111-111111111111",
		"outcome":        "issued",
		"reason_code":    "none",
		"latency_ms":     "42",
		"tenant_id":      "tenant:sha256:aaaaaaaa",
		"actor_id":       "actor:sha256:bbbbbbbb",
		"session_id":     "session:sha256:cccccccc",
		"action_key":     "account_delete",
		"target_hash":    "target:sha256:dddddddd",
		"risk_state":     "clear",
		"provider":       "kratos",
	}
}

func ValidateAuthStepUpLogFields(fields map[string]string) error {
	if fields == nil {
		return errors.New("auth step-up log fields are required")
	}
	for _, field := range requiredAuthStepUpLogFields {
		if strings.TrimSpace(fields[field]) == "" {
			return fmt.Errorf("auth step-up log field %q is required", field)
		}
	}
	if !IsAllowedAuthOutcome(fields["outcome"]) {
		return fmt.Errorf("auth step-up log outcome %q is not allowed", fields["outcome"])
	}
	if !IsAllowedAuthReasonCode(fields["reason_code"]) {
		return fmt.Errorf("auth step-up log reason_code %q is not allowed", fields["reason_code"])
	}
	if fields["schema_version"] != "auth-step-up-telemetry-v1" {
		return fmt.Errorf("auth step-up log schema_version %q is not allowed", fields["schema_version"])
	}
	if riskState := strings.TrimSpace(fields["risk_state"]); riskState != "" && !IsAllowedAuthRiskState(riskState) {
		return fmt.Errorf("auth step-up log risk_state %q is not allowed", riskState)
	}
	if !isNonNegativeInteger(fields["latency_ms"]) {
		return fmt.Errorf("auth step-up log latency_ms must be a non-negative integer")
	}
	for key, value := range fields {
		normalizedKey := strings.ToLower(strings.TrimSpace(key))
		if _, allowed := allowedAuthStepUpLogFields[normalizedKey]; !allowed {
			return fmt.Errorf("auth step-up log field %q is not allowed", key)
		}
		if _, forbidden := forbiddenAuthStepUpLogKeys[normalizedKey]; forbidden {
			return fmt.Errorf("auth step-up log field %q is forbidden", key)
		}
		if strings.Contains(normalizedKey, "payload") || strings.Contains(normalizedKey, "secret") || strings.Contains(normalizedKey, "private_key") {
			return fmt.Errorf("auth step-up log field %q is forbidden", key)
		}
		if ContainsUnsafeTelemetryValue(value) {
			return fmt.Errorf("auth step-up log field %q contains unsafe telemetry", key)
		}
		if !authStepUpAllowedFieldValueSafe(normalizedKey, value) {
			return fmt.Errorf("auth step-up log field %q must contain a safe bounded value", key)
		}
	}
	return nil
}

func authStepUpAllowedFieldValueSafe(key string, value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return true
	}
	switch key {
	case "tenant_id", "actor_id", "session_id", "device_binding_id":
		return safeScopedRefPattern.MatchString(value) || value == "unavailable"
	case "phone_hmac_prefix", "ip_hash_prefix":
		return safePrefixPattern.MatchString(value) || value == "unavailable"
	case "target_hash":
		return safeTargetPattern.MatchString(value)
	case "action_key":
		return IsAllowedAuthActionKey(value)
	case "provider":
		return safeSymbolPattern.MatchString(value)
	case "traceparent":
		return safeTraceparentPattern.MatchString(value)
	default:
		return true
	}
}

func ScrubLogFields(fields map[string]string) map[string]string {
	scrubbed := make(map[string]string, len(fields))
	for key, value := range fields {
		lowerKey := strings.ToLower(key)
		if strings.Contains(lowerKey, "authorization") ||
			strings.Contains(lowerKey, "token") ||
			strings.Contains(lowerKey, "secret") ||
			strings.Contains(lowerKey, "raw_body") ||
			strings.Contains(lowerKey, "provider_secret") {
			scrubbed[key] = "[redacted]"
			continue
		}
		value = bearerPattern.ReplaceAllString(value, "Bearer [redacted_token]")
		value = phonePattern.ReplaceAllString(value, "[redacted_phone]")
		value = otpPattern.ReplaceAllString(value, "otp [redacted_otp]")
		value = emailPattern.ReplaceAllString(value, "[redacted_email]")
		value = rawIPPattern.ReplaceAllString(value, "[redacted_ip]")
		value = secretPattern.ReplaceAllString(value, "[redacted_secret]")
		value = paymentIDPattern.ReplaceAllString(value, "[redacted_payment_ref]")
		value = privateKeyPattern.ReplaceAllString(value, "[redacted_private_key]")
		value = fullAddressPattern.ReplaceAllString(value, "[redacted_address]")
		scrubbed[key] = value
	}
	return scrubbed
}

func ContainsUnsafeTelemetryValue(value string) bool {
	return phonePattern.MatchString(value) ||
		bearerPattern.MatchString(value) ||
		otpPattern.MatchString(value) ||
		emailPattern.MatchString(value) ||
		rawIPPattern.MatchString(value) ||
		secretPattern.MatchString(value) ||
		paymentIDPattern.MatchString(value) ||
		privateKeyPattern.MatchString(value) ||
		fullAddressPattern.MatchString(value) ||
		unsafeValuePattern.MatchString(value)
}

func SafeHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func isNonNegativeInteger(value string) bool {
	if strings.TrimSpace(value) == "" {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
