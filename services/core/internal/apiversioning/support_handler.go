package apiversioning

import (
	"errors"
	"sort"
	"strings"
	"sync"
)

var ErrInvalidBlockedClientSupportRequest = errors.New("invalid blocked-client support request")

var allowedBlockedClientSupportCodes = map[string]CompatibilityDecisionKind{
	"mobile.force_upgrade_required": DecisionForceUpgrade,
	"mobile.runtime_blocked":        DecisionRuntimeBlocked,
	"mobile.unsupported_api_client": DecisionUnsupportedAPIClient,
	"mobile.kill_switch_blocked":    DecisionKillSwitchBlocked,
}

type BlockedClientSupportRequest struct {
	App         string
	Platform    string
	Decision    string
	SupportCode string
	RequestID   string
}

type BlockedClientSupportResponse struct {
	Meta           VersionPolicyMeta `json:"_meta"`
	SupportCode    string            `json:"support_code"`
	Decision       string            `json:"decision"`
	AllowedActions []string          `json:"allowed_actions"`
	SupportURL     string            `json:"support_url"`
	StatusPageURL  string            `json:"status_page_url"`
}

type BlockedClientSupportAuditSummary struct {
	EventName   string
	App         string
	Platform    string
	Decision    string
	SupportCode string
	RequestID   string
}

type BlockedClientSupportReadMetric struct {
	App         string
	Platform    string
	Decision    string
	SupportCode string
	Count       uint64
}

type blockedClientSupportReadKey struct {
	app         string
	platform    string
	decision    string
	supportCode string
}

var blockedClientSupportReadAggregates = struct {
	sync.Mutex
	counts map[blockedClientSupportReadKey]uint64
}{
	counts: map[blockedClientSupportReadKey]uint64{},
}

func BuildBlockedClientSupportResponse(request BlockedClientSupportRequest) (BlockedClientSupportResponse, BlockedClientSupportAuditSummary, error) {
	if !validBlockedClientSupportApp(request.App) || !validBlockedClientSupportPlatform(request.Platform) ||
		!validBlockedClientSupportDecision(request.Decision) || !validBlockedClientSupportCodeForDecision(request.SupportCode, request.Decision) {
		return BlockedClientSupportResponse{}, BlockedClientSupportAuditSummary{}, ErrInvalidBlockedClientSupportRequest
	}
	response := BlockedClientSupportResponse{
		Meta:           VersionPolicyMeta{SchemaVersion: DefaultSchemaVersion, RequestID: request.RequestID},
		SupportCode:    request.SupportCode,
		Decision:       request.Decision,
		AllowedActions: []string{"open_store", "check_again", "logout", "contact_support"},
		SupportURL:     "https://support.zapna.in/mobile-update",
		StatusPageURL:  "https://status.zapna.in",
	}
	audit := BlockedClientSupportAuditSummary{
		EventName:   "api_version.blocked_client_support_read",
		App:         request.App,
		Platform:    request.Platform,
		Decision:    request.Decision,
		SupportCode: request.SupportCode,
		RequestID:   request.RequestID,
	}
	return response, audit, nil
}

func RecordBlockedClientSupportRead(audit BlockedClientSupportAuditSummary) {
	if audit.EventName != "api_version.blocked_client_support_read" ||
		!validBlockedClientSupportApp(audit.App) ||
		!validBlockedClientSupportPlatform(audit.Platform) ||
		!validBlockedClientSupportDecision(audit.Decision) ||
		!validBlockedClientSupportCodeForDecision(audit.SupportCode, audit.Decision) {
		return
	}
	key := blockedClientSupportReadKey{app: audit.App, platform: audit.Platform, decision: audit.Decision, supportCode: audit.SupportCode}
	blockedClientSupportReadAggregates.Lock()
	blockedClientSupportReadAggregates.counts[key]++
	blockedClientSupportReadAggregates.Unlock()
}

func BlockedClientSupportReadAggregateCount(app, platform, decision string) uint64 {
	blockedClientSupportReadAggregates.Lock()
	defer blockedClientSupportReadAggregates.Unlock()
	var total uint64
	for key, count := range blockedClientSupportReadAggregates.counts {
		if key.app == app && key.platform == platform && key.decision == decision {
			total += count
		}
	}
	return total
}

func BlockedClientSupportReadMetrics() []BlockedClientSupportReadMetric {
	blockedClientSupportReadAggregates.Lock()
	defer blockedClientSupportReadAggregates.Unlock()
	metrics := make([]BlockedClientSupportReadMetric, 0, len(blockedClientSupportReadAggregates.counts))
	for key, count := range blockedClientSupportReadAggregates.counts {
		metrics = append(metrics, BlockedClientSupportReadMetric{
			App:         key.app,
			Platform:    key.platform,
			Decision:    key.decision,
			SupportCode: key.supportCode,
			Count:       count,
		})
	}
	sort.Slice(metrics, func(i, j int) bool {
		if metrics[i].App != metrics[j].App {
			return metrics[i].App < metrics[j].App
		}
		if metrics[i].Platform != metrics[j].Platform {
			return metrics[i].Platform < metrics[j].Platform
		}
		if metrics[i].Decision != metrics[j].Decision {
			return metrics[i].Decision < metrics[j].Decision
		}
		return metrics[i].SupportCode < metrics[j].SupportCode
	})
	return metrics
}

func SupportProblemCode(err error) string {
	if errors.Is(err, ErrInvalidBlockedClientSupportRequest) {
		return "api.invalid_blocked_client_support_request"
	}
	return "system.internal"
}

func ValidBlockedClientSupportCode(value string) bool {
	_, ok := allowedBlockedClientSupportCodes[strings.TrimSpace(value)]
	return ok
}

func validBlockedClientSupportCodeForDecision(value string, decision string) bool {
	expected, ok := allowedBlockedClientSupportCodes[strings.TrimSpace(value)]
	return ok && expected == CompatibilityDecisionKind(decision)
}

func validBlockedClientSupportApp(app string) bool {
	return app == MobileAppCustomer || app == MobileAppPicker || app == MobileAppRider
}

func validBlockedClientSupportPlatform(platform string) bool {
	return platform == MobilePlatformAndroid || platform == MobilePlatformIOS
}

func validBlockedClientSupportDecision(decision string) bool {
	switch CompatibilityDecisionKind(decision) {
	case DecisionForceUpgrade, DecisionRuntimeBlocked, DecisionUnsupportedAPIClient, DecisionKillSwitchBlocked:
		return true
	default:
		return false
	}
}
