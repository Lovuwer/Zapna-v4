package apiversioning

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type VersionPolicyRequest struct {
	App              string
	Platform         string
	NativeVersion    SemVer
	BuildNumber      string
	RuntimeVersion   SemVer
	UpdateChannel    string
	APIClientVersion SemVer
}

type VersionPolicyMeta struct {
	SchemaVersion string `json:"schema_version"`
	RequestID     string `json:"request_id,omitempty"`
}

type VersionPolicyUpdateCheck struct {
	EASUpdateAllowed    bool   `json:"eas_update_allowed"`
	NativeBuildRequired bool   `json:"native_build_required"`
	Channel             string `json:"channel"`
}

type VersionPolicySupport struct {
	SupportRoute string `json:"support_route"`
	SupportCode  string `json:"support_code"`
}

type VersionPolicyResponse struct {
	Meta                         VersionPolicyMeta         `json:"_meta"`
	App                          string                    `json:"app"`
	Platform                     string                    `json:"platform"`
	Decision                     CompatibilityDecisionKind `json:"decision"`
	ReasonCode                   string                    `json:"reason_code"`
	NativeVersion                string                    `json:"native_version"`
	BuildNumber                  string                    `json:"build_number"`
	RuntimeVersion               string                    `json:"runtime_version"`
	UpdateChannel                string                    `json:"update_channel"`
	APIClientVersion             string                    `json:"api_client_version"`
	MinSupportedNativeVersion    string                    `json:"min_supported_native_version"`
	RecommendedNativeVersion     string                    `json:"recommended_native_version"`
	MinSupportedRuntimeVersion   string                    `json:"min_supported_runtime_version"`
	MinSupportedAPIClientVersion string                    `json:"min_supported_api_client_version"`
	GraceDeadlineAt              *string                   `json:"grace_deadline_at"`
	StoreURL                     string                    `json:"store_url"`
	UpdateCheck                  VersionPolicyUpdateCheck  `json:"update_check"`
	ReleaseNotesURL              string                    `json:"release_notes_url"`
	Support                      VersionPolicySupport      `json:"support"`
	FeatureFlags                 map[string]bool           `json:"feature_flags,omitempty"`
}

func ParseVersionPolicyQuery(query url.Values) (VersionPolicyRequest, error) {
	for _, key := range []string{
		"app",
		"platform",
		"native_version",
		"build_number",
		"runtime_version",
		"update_channel",
		"api_client_version",
	} {
		if strings.TrimSpace(query.Get(key)) == "" {
			return VersionPolicyRequest{}, fmt.Errorf("%s is required", key)
		}
	}

	header := http.Header{}
	header.Set(MobileAppHeader, query.Get("app"))
	header.Set(MobilePlatformHeader, query.Get("platform"))
	header.Set(MobileAppVersionHeader, query.Get("native_version"))
	header.Set(MobileBuildNumberHeader, query.Get("build_number"))
	header.Set(MobileRuntimeVersionHeader, query.Get("runtime_version"))
	header.Set(MobileUpdateChannelHeader, query.Get("update_channel"))
	header.Set(MobileAPIClientVersionHeader, query.Get("api_client_version"))

	parsed, _, err := ParseMobileHeaders(header)
	if err != nil {
		return VersionPolicyRequest{}, err
	}
	return VersionPolicyRequest{
		App:              parsed.App,
		Platform:         parsed.Platform,
		NativeVersion:    parsed.NativeVersion,
		BuildNumber:      parsed.BuildNumber,
		RuntimeVersion:   parsed.RuntimeVersion,
		UpdateChannel:    parsed.UpdateChannel,
		APIClientVersion: parsed.APIClientVersion,
	}, nil
}

func VersionPolicyResponseFromDecision(request VersionPolicyRequest, decision CompatibilityDecision) VersionPolicyResponse {
	policy := decision.Policy
	if policy == nil {
		policy = &CompatibilityPolicy{}
	}
	graceDeadline := formatOptionalTime(decision.GraceDeadlineAt)
	return VersionPolicyResponse{
		Meta:                         VersionPolicyMeta{SchemaVersion: DefaultSchemaVersion},
		App:                          request.App,
		Platform:                     request.Platform,
		Decision:                     decision.Decision,
		ReasonCode:                   valueOrDefault(decision.ReasonCode, "compatible"),
		NativeVersion:                request.NativeVersion.String(),
		BuildNumber:                  request.BuildNumber,
		RuntimeVersion:               request.RuntimeVersion.String(),
		UpdateChannel:                request.UpdateChannel,
		APIClientVersion:             request.APIClientVersion.String(),
		MinSupportedNativeVersion:    policy.MinSupportedNativeVersion.String(),
		RecommendedNativeVersion:     policy.RecommendedNativeVersion.String(),
		MinSupportedRuntimeVersion:   policy.MinSupportedRuntimeVersion.String(),
		MinSupportedAPIClientVersion: policy.MinSupportedAPIClientVersion.String(),
		GraceDeadlineAt:              graceDeadline,
		StoreURL:                     policy.StoreURL,
		UpdateCheck: VersionPolicyUpdateCheck{
			EASUpdateAllowed:    decision.Decision != DecisionRuntimeBlocked,
			NativeBuildRequired: decision.Decision == DecisionRuntimeBlocked || policy.NativeBuildRequired,
			Channel:             request.UpdateChannel,
		},
		ReleaseNotesURL: policy.ReleaseNotesURL,
		Support: VersionPolicySupport{
			SupportRoute: BlockedClientSupportRoute,
			SupportCode:  supportCodeForPolicy(decision),
		},
	}
}

func formatOptionalTime(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := value.UTC().Format(time.RFC3339)
	return &formatted
}

func supportCodeForPolicy(decision CompatibilityDecision) string {
	if decision.Decision == "" || decision.Decision == DecisionAllow || decision.Decision == DecisionSoftUpgrade || decision.Decision == DecisionDeadlineUpgrade {
		return "compatible"
	}
	if decision.SupportCode != "" {
		return decision.SupportCode
	}
	return string(decision.Decision)
}

func (request VersionPolicyRequest) MobileHeaders() MobileHeaders {
	return MobileHeaders{
		App:              request.App,
		Platform:         request.Platform,
		NativeVersion:    request.NativeVersion,
		BuildNumber:      request.BuildNumber,
		RuntimeVersion:   request.RuntimeVersion,
		UpdateChannel:    request.UpdateChannel,
		APIClientVersion: request.APIClientVersion,
	}
}

func (request VersionPolicyRequest) ValidateProductionConsistency() error {
	if request.UpdateChannel == MobileChannelProduction && strings.TrimSpace(request.BuildNumber) == "" {
		return fmt.Errorf("production mobile release requires build number")
	}
	return nil
}
