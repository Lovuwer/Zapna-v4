package apiversioning

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

const (
	MobileAppHeader              = "X-Zapna-App"
	MobilePlatformHeader         = "X-Zapna-Platform"
	MobileAppVersionHeader       = "X-Zapna-App-Version"
	MobileBuildNumberHeader      = "X-Zapna-Build-Number"
	MobileRuntimeVersionHeader   = "X-Zapna-Runtime-Version"
	MobileUpdateChannelHeader    = "X-Zapna-Update-Channel"
	MobileAPIClientVersionHeader = "X-Zapna-Api-Client-Version"
	MobileInstallIDHeader        = "X-Zapna-Install-Id"

	MobileAppCustomer = "customer"
	MobileAppPicker   = "picker"
	MobileAppRider    = "rider"

	MobilePlatformAndroid = "android"
	MobilePlatformIOS     = "ios"

	MobileChannelDevelopment = "development"
	MobileChannelPreview     = "preview"
	MobileChannelStaging     = "staging"
	MobileChannelProduction  = "production"
)

var serverIssuedInstallIDPattern = regexp.MustCompile(`^inst_[A-Za-z0-9_-]{12,128}$`)

type MobileHeaders struct {
	App              string
	Platform         string
	NativeVersion    SemVer
	BuildNumber      string
	RuntimeVersion   SemVer
	UpdateChannel    string
	APIClientVersion SemVer
	InstallID        string
}

func ParseMobileHeaders(header http.Header) (MobileHeaders, bool, error) {
	if !hasAnyMobileHeader(header) {
		return MobileHeaders{}, false, nil
	}

	app, err := parseMobileApp(header.Get(MobileAppHeader))
	if err != nil {
		return MobileHeaders{}, true, err
	}
	platform, err := parseMobilePlatform(header.Get(MobilePlatformHeader))
	if err != nil {
		return MobileHeaders{}, true, err
	}
	nativeVersion, err := parseRequiredSemVerHeader(header, MobileAppVersionHeader)
	if err != nil {
		return MobileHeaders{}, true, err
	}
	runtimeVersion, err := parseRequiredSemVerHeader(header, MobileRuntimeVersionHeader)
	if err != nil {
		return MobileHeaders{}, true, err
	}
	apiClientVersion, err := parseRequiredSemVerHeader(header, MobileAPIClientVersionHeader)
	if err != nil {
		return MobileHeaders{}, true, err
	}
	channel, err := parseUpdateChannel(header.Get(MobileUpdateChannelHeader))
	if err != nil {
		return MobileHeaders{}, true, err
	}
	buildNumber := strings.TrimSpace(header.Get(MobileBuildNumberHeader))
	if buildNumber == "" {
		return MobileHeaders{}, true, fmt.Errorf("%s is required", MobileBuildNumberHeader)
	}
	installID := strings.TrimSpace(header.Get(MobileInstallIDHeader))
	if installID != "" && !validServerIssuedInstallID(installID) {
		return MobileHeaders{}, true, fmt.Errorf("%s must be an opaque server-issued install id", MobileInstallIDHeader)
	}

	return MobileHeaders{
		App:              app,
		Platform:         platform,
		NativeVersion:    nativeVersion,
		BuildNumber:      buildNumber,
		RuntimeVersion:   runtimeVersion,
		UpdateChannel:    channel,
		APIClientVersion: apiClientVersion,
		InstallID:        installID,
	}, true, nil
}

func (headers MobileHeaders) SafeLogFields() map[string]string {
	return map[string]string{
		"app":                       headers.App,
		"platform":                  headers.Platform,
		"native_version_bucket":     BucketSemVer(headers.NativeVersion),
		"runtime_version_bucket":    BucketSemVer(headers.RuntimeVersion),
		"api_client_version_bucket": BucketSemVer(headers.APIClientVersion),
		"update_channel":            headers.UpdateChannel,
	}
}

func BucketSemVer(version SemVer) string {
	return fmt.Sprintf("%d.%d.x", version.Major, version.Minor)
}

func hasAnyMobileHeader(header http.Header) bool {
	for _, key := range []string{
		MobileAppHeader,
		MobilePlatformHeader,
		MobileAppVersionHeader,
		MobileBuildNumberHeader,
		MobileRuntimeVersionHeader,
		MobileUpdateChannelHeader,
		MobileAPIClientVersionHeader,
		MobileInstallIDHeader,
	} {
		if strings.TrimSpace(header.Get(key)) != "" {
			return true
		}
	}
	return false
}

func parseMobileApp(value string) (string, error) {
	switch strings.TrimSpace(value) {
	case MobileAppCustomer, MobileAppPicker, MobileAppRider:
		return strings.TrimSpace(value), nil
	default:
		return "", fmt.Errorf("%s must be customer, picker, or rider", MobileAppHeader)
	}
}

func parseMobilePlatform(value string) (string, error) {
	switch strings.TrimSpace(value) {
	case MobilePlatformAndroid, MobilePlatformIOS:
		return strings.TrimSpace(value), nil
	default:
		return "", fmt.Errorf("%s must be android or ios", MobilePlatformHeader)
	}
}

func parseUpdateChannel(value string) (string, error) {
	switch strings.TrimSpace(value) {
	case MobileChannelDevelopment, MobileChannelPreview, MobileChannelStaging, MobileChannelProduction:
		return strings.TrimSpace(value), nil
	default:
		return "", fmt.Errorf("%s has unknown update channel", MobileUpdateChannelHeader)
	}
}

func parseRequiredSemVerHeader(header http.Header, key string) (SemVer, error) {
	value := strings.TrimSpace(header.Get(key))
	if value == "" {
		return SemVer{}, fmt.Errorf("%s is required", key)
	}
	version, err := ParseSemVer(value)
	if err != nil {
		return SemVer{}, fmt.Errorf("%s: %w", key, err)
	}
	return version, nil
}

func validServerIssuedInstallID(value string) bool {
	lower := strings.ToLower(value)
	for _, forbidden := range []string{"imei:", "idfa:", "android_id:", "android-id:", "device:"} {
		if strings.HasPrefix(lower, forbidden) {
			return false
		}
	}
	return serverIssuedInstallIDPattern.MatchString(value)
}
