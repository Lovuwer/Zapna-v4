package apiversioning

import (
	"encoding/json"
	"errors"
	"net/http"
)

const (
	InternalAPIVersionHeader = "X-Internal-API-Version"
	InternalAPIVersion       = "1"
)

var ErrInternalAPIVersionUnsupported = errors.New("internal API version unsupported")

func ValidateInternalAPIVersion(r *http.Request) error {
	if r.Header.Get(InternalAPIVersionHeader) != InternalAPIVersion {
		return ErrInternalAPIVersionUnsupported
	}
	return nil
}

func InternalAPIVersionMiddleware(next http.Handler, requestID func() string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := ValidateInternalAPIVersion(r); err != nil {
			writeVersioningProblem(w, http.StatusUpgradeRequired, "api.internal_version_unsupported", requestID(), map[string]any{
				"required_internal_api_version": InternalAPIVersion,
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeVersioningProblem(w http.ResponseWriter, status int, code string, requestID string, meta map[string]any) {
	if meta == nil {
		meta = map[string]any{}
	}
	ApplyProblemHeaders(w.Header(), requestID)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"type":       "https://api.zapna.invalid/problems/" + code,
		"title":      titleForProblem(code),
		"status":     status,
		"code":       code,
		"detail":     detailForProblem(code),
		"request_id": requestID,
		"retryable":  false,
		"fields":     []any{},
		"meta":       meta,
	})
}

func titleForProblem(code string) string {
	switch code {
	case "api.invalid_version_policy_request":
		return "Invalid version policy request"
	case "api.route_sunset":
		return "Route sunset"
	case "api.internal_version_unsupported":
		return "Internal API version unsupported"
	case "mobile.force_upgrade_required", "mobile.runtime_blocked", "mobile.unsupported_api_client":
		return "Update required"
	case "mobile.kill_switch_blocked":
		return "Service temporarily unavailable"
	case "web.build_stale":
		return "Web build stale"
	default:
		return "API versioning error"
	}
}

func detailForProblem(code string) string {
	switch code {
	case "api.invalid_version_policy_request":
		return "The version policy request is invalid."
	case "api.route_sunset":
		return "The requested API route has been sunset."
	case "api.internal_version_unsupported":
		return "The internal API version is missing or unsupported."
	case "mobile.force_upgrade_required":
		return "This app version is no longer supported."
	case "mobile.runtime_blocked":
		return "This runtime needs a native app build update."
	case "mobile.unsupported_api_client":
		return "This bundled API client version is no longer supported."
	case "mobile.kill_switch_blocked":
		return "This app surface is temporarily unavailable."
	case "web.build_stale":
		return "Refresh the web app before retrying this action."
	default:
		return "The API versioning policy rejected the request."
	}
}
