package apiversioning

import (
	"net/http"
	"testing"
)

func TestMobileHeadersParseAndSafeLogFields(t *testing.T) {
	header := http.Header{}
	header.Set(MobileAppHeader, "rider")
	header.Set(MobilePlatformHeader, "android")
	header.Set(MobileAppVersionHeader, "2.7.1")
	header.Set(MobileBuildNumberHeader, "207010")
	header.Set(MobileRuntimeVersionHeader, "2.7.0")
	header.Set(MobileUpdateChannelHeader, "production")
	header.Set(MobileAPIClientVersionHeader, "1.14.2")
	header.Set(MobileInstallIDHeader, "inst_01HYZPNATEST00000000000000")

	parsed, present, err := ParseMobileHeaders(header)
	if err != nil {
		t.Fatalf("ParseMobileHeaders returned error: %v", err)
	}
	if !present {
		t.Fatalf("expected mobile headers to be present")
	}
	if parsed.App != MobileAppRider || parsed.Platform != MobilePlatformAndroid || parsed.UpdateChannel != MobileChannelProduction {
		t.Fatalf("parsed headers = %#v", parsed)
	}

	fields := parsed.SafeLogFields()
	if fields["native_version_bucket"] != "2.7.x" {
		t.Fatalf("native version bucket = %q", fields["native_version_bucket"])
	}
	if fields["runtime_version_bucket"] != "2.7.x" || fields["api_client_version_bucket"] != "1.14.x" {
		t.Fatalf("version buckets = %#v", fields)
	}
	if _, ok := fields["install_id"]; ok {
		t.Fatalf("safe log fields must not include install_id: %#v", fields)
	}
}

func TestMobileHeadersRejectMalformedValuesAndRawDeviceIdentifiers(t *testing.T) {
	base := http.Header{}
	base.Set(MobileAppHeader, "customer")
	base.Set(MobilePlatformHeader, "ios")
	base.Set(MobileAppVersionHeader, "1.2.3")
	base.Set(MobileBuildNumberHeader, "10203")
	base.Set(MobileRuntimeVersionHeader, "1.2.0")
	base.Set(MobileUpdateChannelHeader, "production")
	base.Set(MobileAPIClientVersionHeader, "1.0.0")
	base.Set(MobileInstallIDHeader, "inst_01HYZPNATEST00000000000000")

	for _, tc := range []struct {
		name   string
		header string
		value  string
	}{
		{name: "unknown app", header: MobileAppHeader, value: "driver"},
		{name: "unknown platform", header: MobilePlatformHeader, value: "windows"},
		{name: "bad native semver", header: MobileAppVersionHeader, value: "1.2"},
		{name: "unknown channel", header: MobileUpdateChannelHeader, value: "nightly"},
		{name: "bad api client semver", header: MobileAPIClientVersionHeader, value: "v1.0.0"},
		{name: "raw imei", header: MobileInstallIDHeader, value: "imei:490154203237518"},
		{name: "raw idfa", header: MobileInstallIDHeader, value: "idfa:00000000-0000-0000-0000-000000000000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			header := base.Clone()
			header.Set(tc.header, tc.value)
			if _, _, err := ParseMobileHeaders(header); err == nil {
				t.Fatalf("ParseMobileHeaders accepted %s=%q", tc.header, tc.value)
			}
		})
	}
}

func TestMobileHeadersAbsentWhenNoMobileHeaderPresent(t *testing.T) {
	_, present, err := ParseMobileHeaders(http.Header{"Accept": []string{"application/json"}})
	if err != nil {
		t.Fatalf("ParseMobileHeaders returned error for non-mobile request: %v", err)
	}
	if present {
		t.Fatalf("non-mobile request should not be treated as mobile")
	}
}
