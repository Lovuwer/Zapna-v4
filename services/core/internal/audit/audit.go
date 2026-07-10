package audit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	coredb "github.com/zapna/core/internal/db"
)

var (
	ErrUnsafeAuditValue    = errors.New("audit value contains unsafe data")
	ErrAuditWriteFailed    = errors.New("audit write failed")
	ErrAuditTenantRequired = errors.New("audit tenant context required")
)

const (
	RetentionClassSecurity         = "security"
	RetentionClassOperationalAudit = "operational_audit"
)

var unsafeValuePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bbearer\s+[a-z0-9._~+/=-]+`),
	regexp.MustCompile(`(?i)\bset-cookie\s*:`),
	regexp.MustCompile(`(?i)\bcookie\s*:\s*[^\r\n]*=`),
	regexp.MustCompile(`(?i)\b[a-z0-9_-]+\s*=[^;]+;\s*(path|domain|expires|max-age|secure|httponly|samesite)\b`),
	regexp.MustCompile(`(?i)\botp\b\s*[:=]?\s*\d{4,8}`),
	regexp.MustCompile(`(?i)(?:\+?91[-\s]?)?[6-9]\d{9}\b`),
	regexp.MustCompile(`(?i)\+91[-\s.]*[6-9]\d[-\s.]*\d[-\s.]*\d[-\s.]*\d[-\s.]*\d[-\s.]*\d[-\s.]*\d[-\s.]*\d[-\s.]*\d\b`),
	regexp.MustCompile(`(?i)\b(?:\d{1,3}\.){3}\d{1,3}\b`),
	regexp.MustCompile(`(?i)\b\d{10}\b`),
	regexp.MustCompile(`(?i)\brazerpay_(payment|order|signature|secret|key)_[a-z0-9]+`),
	regexp.MustCompile(`(?i)-----BEGIN [A-Z ]*PRIVATE KEY-----`),
	regexp.MustCompile(`(?i)\b(address|street|pincode|postal_code)\b\s*[:=]`),
	regexp.MustCompile(`(?i)\b(street|road|lane|apartment|flat|house|bengaluru|bangalore|mumbai|delhi|kolkata|chennai|hyderabad|pune)\b.*\b\d{6}\b`),
	regexp.MustCompile(`(?i)\b(mozilla|applewebkit|chrome|safari|firefox|edg|opr|dalvik|okhttp|cfnetwork)/[0-9]`),
}

var unsafeKeyPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(^|_)(token|raw_token|refresh_token|bearer_token|session_token|client_token|session_cookie|set_cookie|cookies?|cookie_header)($|_)`),
	regexp.MustCompile(`(?i)(^|_)(provider_secret|private_key|provider_payload|provider_request|provider_response|webauthn_payload|totp_secret)($|_)`),
	regexp.MustCompile(`(?i)(^|_)(raw_phone|phone|phone_number|ip_address|raw_ip|full_ip_address)($|_)`),
	regexp.MustCompile(`(?i)(^|_)(raw_user_agent|request_user_agent|user_agent|full_user_agent)($|_)`),
	regexp.MustCompile(`(?i)(^|_)(raw_otp|otp|otp_code|totp_code)($|_)`),
	regexp.MustCompile(`(?i)(^|_)(raw_request|raw_response|request_body|response_body)($|_)`),
	regexp.MustCompile(`(?i)(^|_)(address|address_line|full_address|pincode|pin_code|postal_code|postcode)($|_)`),
	regexp.MustCompile(`(?i)(^|_)(api_key|auth_key|authkey|secret|provider_api_key)($|_)`),
}

var unsafeExactKeys = map[string]struct{}{
	"access_token":             {},
	"apikey":                   {},
	"authkey":                  {},
	"attestation_object":       {},
	"attestationobject":        {},
	"bearertoken":              {},
	"clienttoken":              {},
	"client_data_json":         {},
	"clientdatajson":           {},
	"cookieheader":             {},
	"fulladdress":              {},
	"fullipaddress":            {},
	"fulluseragent":            {},
	"full_user_agent":          {},
	"authenticator_data":       {},
	"authenticatordata":        {},
	"id_token":                 {},
	"idempotencyrecordrefhash": {},
	"ipaddress":                {},
	"otpcode":                  {},
	"phonehmac":                {},
	"phonenumber":              {},
	"privatekey":               {},
	"providerapikey":           {},
	"providerpayload":          {},
	"providerrequest":          {},
	"providerresponse":         {},
	"providersecret":           {},
	"rawip":                    {},
	"rawotp":                   {},
	"rawphone":                 {},
	"rawrequest":               {},
	"raw_request_body":         {},
	"rawrequestbody":           {},
	"rawresponse":              {},
	"raw_response_body":        {},
	"rawresponsebody":          {},
	"rawtoken":                 {},
	"rawuseragent":             {},
	"refreshtoken":             {},
	"requestbody":              {},
	"requestuseragent":         {},
	"responsebody":             {},
	"sessioncookie":            {},
	"sessiontoken":             {},
	"set-cookie":               {},
	"setcookie":                {},
	"token":                    {},
	"totp":                     {},
	"totpcode":                 {},
	"totp_uri":                 {},
	"totpuri":                  {},
	"totpsecret":               {},
	"ua":                       {},
	"user-agent":               {},
	"useragent":                {},
	"user_agent":               {},
	"web_authn":                {},
	"webauthn":                 {},
	"webauthnpayload":          {},
	"one_time_password":        {},
	"onetimepassword":          {},
}

var safeDigestExactKeys = map[string]struct{}{
	"idempotency_record_ref_hash": {},
	"ip_hash":                     {},
	"phone_hmac":                  {},
}

var rawCodePattern = regexp.MustCompile(`^\s*\d{4,8}\s*$`)
var codeLikeKeyPattern = regexp.MustCompile(`(?i)(^|_)(code|pin)($|_)`)
var safeOpaqueValuePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`),
	regexp.MustCompile(`^sha256:[0-9a-f]{64}$`),
	regexp.MustCompile(`^hmac-sha256:[0-9a-f]{12}$`),
	regexp.MustCompile(`^hmac-sha256:[0-9a-f]{64}$`),
	regexp.MustCompile(`^zs_[0-9a-f]{8}-[0-9a-f]{8}-[0-9a-f]{8}-[0-9a-f]{8}$`),
}
var auditAcronymBoundaryPattern = regexp.MustCompile(`([A-Z]+)([A-Z][a-z])`)
var auditCamelBoundaryPattern = regexp.MustCompile(`([a-z0-9])([A-Z])`)
var auditNonAlnumPattern = regexp.MustCompile(`[^a-z0-9]+`)

type Entry struct {
	TenantID          string
	RequestID         string
	TraceID           string
	ActorType         string
	ActorID           string
	Capability        string
	Action            string
	TargetType        string
	TargetID          string
	Decision          string
	Reason            string
	IdempotencyScope  string
	IdempotencyKey    string
	SafeOld           map[string]any
	SafeNew           map[string]any
	SafeDiff          map[string]any
	IPHash            string
	UserAgentHash     string
	DeviceHash        string
	RetentionClass    string
	CreatedAt         time.Time
	OperationID       string
	HighRiskAbortable bool
}

type Writer interface {
	WriteAudit(ctx context.Context, entry Entry) error
}

type TxWriter interface {
	WriteAuditTx(ctx context.Context, tx coredb.Tx, entry Entry) error
}

const AuthSecurityEventSchemaVersion = "auth-security-event-v1"

type SecurityEvent struct {
	EventID                  string
	SchemaVersion            string
	EventName                string
	TenantID                 string
	ActorID                  string
	SessionID                string
	DeviceBindingID          string
	PhoneHMAC                []byte
	IPHash                   []byte
	ActionKey                string
	TargetHash               string
	CaseID                   string
	RequestID                string
	IdempotencyRecordRefHash []byte
	Result                   string
	ReasonCode               string
	RiskLevel                string
	Payload                  map[string]any
	CreatedAt                time.Time
}

type SecurityEventWriter interface {
	WriteSecurityEvent(ctx context.Context, event SecurityEvent) error
}

func NewHiddenObjectDenied(requestID string, tenantID string, actorType string, actorID string, capability string, targetType string, targetID string, safeDiff map[string]any) Entry {
	return Entry{
		TenantID:       tenantID,
		RequestID:      requestID,
		ActorType:      actorType,
		ActorID:        actorID,
		Capability:     capability,
		Action:         "authorization.object_hidden.denied",
		TargetType:     targetType,
		TargetID:       targetID,
		Decision:       "deny",
		Reason:         "hidden_cross_tenant",
		SafeDiff:       safeDiff,
		RetentionClass: RetentionClassSecurity,
		CreatedAt:      time.Now().UTC(),
	}
}

func RequiredWrite(ctx context.Context, writer Writer, entry Entry) error {
	if err := ValidateEntry(entry); err != nil {
		return err
	}
	if writer == nil {
		if entry.HighRiskAbortable {
			return fmt.Errorf("%w: %v", ErrAuditWriteFailed, ErrAuditStoreUnavailable)
		}
		return nil
	}
	if err := writer.WriteAudit(ctx, entry); err != nil {
		if entry.HighRiskAbortable {
			return fmt.Errorf("%w: %v", ErrAuditWriteFailed, err)
		}
		return nil
	}
	return nil
}

func RequiredWriteTx(ctx context.Context, writer TxWriter, tx coredb.Tx, entry Entry) error {
	if err := ValidateEntry(entry); err != nil {
		return err
	}
	if writer == nil || tx == nil {
		return fmt.Errorf("%w: %v", ErrAuditWriteFailed, ErrAuditStoreUnavailable)
	}
	if err := writer.WriteAuditTx(ctx, tx, entry); err != nil {
		return fmt.Errorf("%w: %v", ErrAuditWriteFailed, err)
	}
	return nil
}

func RequiredSecurityEventWrite(ctx context.Context, writer SecurityEventWriter, event SecurityEvent) error {
	if err := ValidateSecurityEvent(event); err != nil {
		return err
	}
	if writer == nil {
		return fmt.Errorf("%w: %v", ErrAuditWriteFailed, ErrAuditStoreUnavailable)
	}
	if err := writer.WriteSecurityEvent(ctx, event); err != nil {
		return fmt.Errorf("%w: %v", ErrAuditWriteFailed, err)
	}
	return nil
}

func ValidateEntry(entry Entry) error {
	if entry.Action == "authorization.object_hidden.denied" && strings.TrimSpace(entry.TenantID) == "" {
		return ErrAuditTenantRequired
	}
	for _, value := range []string{entry.ActorID, entry.TargetID, entry.IdempotencyKey} {
		if containsUnsafe(value) {
			return ErrUnsafeAuditValue
		}
	}
	for _, object := range []map[string]any{entry.SafeOld, entry.SafeNew, entry.SafeDiff} {
		if err := validateSafeMap(object); err != nil {
			return err
		}
	}
	return nil
}

func ValidateSecurityEvent(event SecurityEvent) error {
	if event.SchemaVersion != AuthSecurityEventSchemaVersion {
		return fmt.Errorf("auth security event schema_version is invalid")
	}
	if event.EventID == "" || event.EventName == "" || event.RequestID == "" || event.Result == "" || event.ReasonCode == "" || event.RiskLevel == "" {
		return fmt.Errorf("auth security event required fields are missing")
	}
	for _, value := range []string{
		event.ActorID,
		event.SessionID,
		event.DeviceBindingID,
		event.ActionKey,
		event.TargetHash,
		event.CaseID,
		event.RequestID,
		event.Result,
		event.ReasonCode,
		event.RiskLevel,
	} {
		if containsUnsafe(value) {
			return ErrUnsafeAuditValue
		}
	}
	if err := validateOptionalDigest("phone_hmac", event.PhoneHMAC); err != nil {
		return err
	}
	if err := validateOptionalDigest("ip_hash", event.IPHash); err != nil {
		return err
	}
	if err := validateOptionalDigest("idempotency_record_ref_hash", event.IdempotencyRecordRefHash); err != nil {
		return err
	}
	return validateSafeMap(event.Payload)
}

func HashValue(kind string, value string) string {
	if value == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(kind + ":" + value))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func SafeRequestFacts(ip string, userAgent string, device string) (ipHash string, userAgentHash string, deviceHash string) {
	return HashValue("ip", ip), HashValue("user_agent", userAgent), HashValue("device", device)
}

func SafeIdempotencyReference(key string) string {
	return HashValue("idempotency_key", key)
}

type MemoryWriter struct {
	mu      sync.Mutex
	Entries []Entry
	Err     error
}

func (w *MemoryWriter) WriteAudit(_ context.Context, entry Entry) error {
	if w.Err != nil {
		return w.Err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.Entries = append(w.Entries, entry)
	return nil
}

func (w *MemoryWriter) WriteAuditTx(ctx context.Context, _ coredb.Tx, entry Entry) error {
	return w.WriteAudit(ctx, entry)
}

type MemorySecurityEventWriter struct {
	mu     sync.Mutex
	Events []SecurityEvent
	Err    error
}

func (w *MemorySecurityEventWriter) WriteSecurityEvent(_ context.Context, event SecurityEvent) error {
	if w.Err != nil {
		return w.Err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.Events = append(w.Events, cloneSecurityEvent(event))
	return nil
}

func validateSafeMap(values map[string]any) error {
	for key, value := range values {
		if containsUnsafeKey(key) || containsUnsafe(key) {
			return ErrUnsafeAuditValue
		}
		if codeLikeKeyCarriesRawCode(key, value) {
			return ErrUnsafeAuditValue
		}
		if err := validateSafeAny(value); err != nil {
			return err
		}
	}
	return nil
}

func validateSafeValues(values []any) error {
	for _, value := range values {
		if err := validateSafeAny(value); err != nil {
			return err
		}
	}
	return nil
}

func validateSafeAny(value any) error {
	switch typed := value.(type) {
	case nil:
		return nil
	case string:
		if containsUnsafe(typed) {
			return ErrUnsafeAuditValue
		}
		return nil
	case json.Number:
		if containsUnsafe(typed.String()) {
			return ErrUnsafeAuditValue
		}
		return nil
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		if text, ok := rawCodeCandidateText(typed); ok && containsUnsafe(text) {
			return ErrUnsafeAuditValue
		}
		return nil
	case []byte:
		return ErrUnsafeAuditValue
	case map[string]any:
		return validateSafeMap(typed)
	case []any:
		return validateSafeValues(typed)
	}

	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.String:
		if containsUnsafe(reflected.String()) {
			return ErrUnsafeAuditValue
		}
	case reflect.Map:
		for _, key := range reflected.MapKeys() {
			keyText := reflectedKeyText(key)
			if containsUnsafeKey(keyText) || containsUnsafe(keyText) || codeLikeKeyCarriesRawCode(keyText, reflected.MapIndex(key).Interface()) {
				return ErrUnsafeAuditValue
			}
			if err := validateSafeAny(reflected.MapIndex(key).Interface()); err != nil {
				return err
			}
		}
	case reflect.Slice, reflect.Array:
		if reflected.Type().Elem().Kind() == reflect.Uint8 {
			return ErrUnsafeAuditValue
		}
		for i := 0; i < reflected.Len(); i++ {
			if err := validateSafeAny(reflected.Index(i).Interface()); err != nil {
				return err
			}
		}
	case reflect.Pointer, reflect.Interface:
		if reflected.IsNil() {
			return nil
		}
		return validateSafeAny(reflected.Elem().Interface())
	case reflect.Struct:
		if containsByteSequence(reflected, 0) {
			return ErrUnsafeAuditValue
		}
		projected, err := jsonProjectedValue(value)
		if err != nil {
			return err
		}
		return validateSafeAny(projected)
	}
	return nil
}

func codeLikeKeyCarriesRawCode(key string, value any) bool {
	if !codeLikeKey(key) {
		return false
	}
	text, ok := rawCodeCandidateText(value)
	return ok && rawCodePattern.MatchString(text)
}

func codeLikeKey(key string) bool {
	normalized := normalizeAuditKey(key)
	switch normalized {
	case "code", "verification_code", "verificationcode", "sms_code", "smscode", "pass_code", "passcode", "pin":
		return true
	default:
		return codeLikeKeyPattern.MatchString(normalized)
	}
}

func validateOptionalDigest(field string, value []byte) error {
	if len(value) == 0 {
		return nil
	}
	if len(value) != sha256.Size {
		return fmt.Errorf("%s must be a %d-byte digest", field, sha256.Size)
	}
	for _, b := range value {
		if b != 0 {
			return nil
		}
	}
	return fmt.Errorf("%s must be a non-zero digest", field)
}

func cloneSecurityEvent(event SecurityEvent) SecurityEvent {
	event.PhoneHMAC = append([]byte(nil), event.PhoneHMAC...)
	event.IPHash = append([]byte(nil), event.IPHash...)
	event.IdempotencyRecordRefHash = append([]byte(nil), event.IdempotencyRecordRefHash...)
	if event.Payload != nil {
		event.Payload = cloneMap(event.Payload)
	}
	return event
}

func cloneMap(values map[string]any) map[string]any {
	copied := make(map[string]any, len(values))
	for key, value := range values {
		if nested, ok := value.(map[string]any); ok {
			copied[key] = cloneMap(nested)
			continue
		}
		copied[key] = value
	}
	return copied
}

func rawCodeCandidateText(value any) (string, bool) {
	switch typed := value.(type) {
	case string:
		return typed, true
	case json.Number:
		return typed.String(), true
	case int:
		return strconv.FormatInt(int64(typed), 10), true
	case int8:
		return strconv.FormatInt(int64(typed), 10), true
	case int16:
		return strconv.FormatInt(int64(typed), 10), true
	case int32:
		return strconv.FormatInt(int64(typed), 10), true
	case int64:
		return strconv.FormatInt(typed, 10), true
	case uint:
		return strconv.FormatUint(uint64(typed), 10), true
	case uint8:
		return strconv.FormatUint(uint64(typed), 10), true
	case uint16:
		return strconv.FormatUint(uint64(typed), 10), true
	case uint32:
		return strconv.FormatUint(uint64(typed), 10), true
	case uint64:
		return strconv.FormatUint(typed, 10), true
	case float32:
		value := float64(typed)
		if value == math.Trunc(value) {
			return strconv.FormatInt(int64(value), 10), true
		}
	case float64:
		if typed == math.Trunc(typed) {
			return strconv.FormatInt(int64(typed), 10), true
		}
	}
	return "", false
}

func containsUnsafe(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	if isSafeOpaqueAuditValue(value) {
		return false
	}
	for _, pattern := range unsafeValuePatterns {
		if pattern.MatchString(value) {
			return true
		}
	}
	if looksLikeFormattedIndianPhone(value) {
		return true
	}
	if strings.Count(value, ":") >= 2 {
		parsed := net.ParseIP(value)
		if parsed != nil && strings.Contains(value, ":") {
			return true
		}
	}
	return false
}

func isSafeOpaqueAuditValue(value string) bool {
	for _, pattern := range safeOpaqueValuePatterns {
		if pattern.MatchString(value) {
			return true
		}
	}
	return false
}

func looksLikeFormattedIndianPhone(value string) bool {
	candidate := strings.TrimSpace(value)
	if candidate == "" {
		return false
	}
	for _, char := range candidate {
		if !(char == '+' || char == '-' || char == '.' || char == ' ' || char == '(' || char == ')' || char >= '0' && char <= '9') {
			return false
		}
	}
	normalized := strings.NewReplacer(" ", "", "-", "", ".", "", "(", "", ")", "").Replace(candidate)
	normalized = strings.TrimPrefix(normalized, "+")
	if strings.HasPrefix(normalized, "91") && len(normalized) == 12 {
		normalized = strings.TrimPrefix(normalized, "91")
	}
	return len(normalized) == 10 && normalized[0] >= '6' && normalized[0] <= '9'
}

func containsUnsafeKey(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	if _, ok := safeDigestExactKeys[value]; ok {
		return false
	}
	normalized := normalizeAuditKey(value)
	if _, ok := safeDigestExactKeys[normalized]; ok {
		return true
	}
	if _, ok := unsafeExactKeys[normalized]; ok {
		return true
	}
	for _, pattern := range unsafeKeyPatterns {
		if pattern.MatchString(normalized) {
			return true
		}
	}
	return false
}

func normalizeAuditKey(value string) string {
	value = auditAcronymBoundaryPattern.ReplaceAllString(strings.TrimSpace(value), `${1}_${2}`)
	value = auditCamelBoundaryPattern.ReplaceAllString(value, `${1}_${2}`)
	value = strings.ToLower(value)
	value = auditNonAlnumPattern.ReplaceAllString(value, "_")
	return strings.Trim(value, "_")
}

func containsByteSequence(value reflect.Value, depth int) bool {
	if !value.IsValid() || depth > 20 {
		return false
	}
	switch value.Kind() {
	case reflect.Pointer, reflect.Interface:
		if value.IsNil() {
			return false
		}
		return containsByteSequence(value.Elem(), depth+1)
	case reflect.Slice, reflect.Array:
		if value.Type().Elem().Kind() == reflect.Uint8 {
			return true
		}
		for i := 0; i < value.Len(); i++ {
			if containsByteSequence(value.Index(i), depth+1) {
				return true
			}
		}
	case reflect.Map:
		for _, key := range value.MapKeys() {
			if containsByteSequence(key, depth+1) || containsByteSequence(value.MapIndex(key), depth+1) {
				return true
			}
		}
	case reflect.Struct:
		for i := 0; i < value.NumField(); i++ {
			if containsByteSequence(value.Field(i), depth+1) {
				return true
			}
		}
	}
	return false
}

func reflectedKeyText(value reflect.Value) string {
	if value.Kind() == reflect.String {
		return value.String()
	}
	if value.CanInterface() {
		return fmt.Sprint(value.Interface())
	}
	return fmt.Sprint(value)
}

func jsonProjectedValue(value any) (any, error) {
	body, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("%w: unsupported audit value", ErrUnsafeAuditValue)
	}
	decoder := json.NewDecoder(strings.NewReader(string(body)))
	decoder.UseNumber()
	var projected any
	if err := decoder.Decode(&projected); err != nil {
		return nil, fmt.Errorf("%w: unsupported audit value", ErrUnsafeAuditValue)
	}
	return projected, nil
}
