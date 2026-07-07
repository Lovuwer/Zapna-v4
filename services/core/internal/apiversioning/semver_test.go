package apiversioning

import "testing"

func TestSemVerParseCompareAndString(t *testing.T) {
	version, err := ParseSemVer("1.20.3")
	if err != nil {
		t.Fatalf("ParseSemVer returned error: %v", err)
	}

	if version.Major != 1 || version.Minor != 20 || version.Patch != 3 {
		t.Fatalf("parsed version = %#v", version)
	}
	if got := version.String(); got != "1.20.3" {
		t.Fatalf("String() = %q", got)
	}

	older := mustParseSemVerForTest(t, "1.19.9")
	equal := mustParseSemVerForTest(t, "1.20.3")
	newer := mustParseSemVerForTest(t, "2.0.0")

	if CompareSemVer(version, older) <= 0 {
		t.Fatalf("expected %s to compare newer than %s", version, older)
	}
	if CompareSemVer(version, equal) != 0 {
		t.Fatalf("expected %s to compare equal to %s", version, equal)
	}
	if CompareSemVer(version, newer) >= 0 {
		t.Fatalf("expected %s to compare older than %s", version, newer)
	}
}

func TestSemVerRejectsMalformedVersions(t *testing.T) {
	for _, input := range []string{
		"",
		"1",
		"1.2",
		"01.2.3",
		"1.02.3",
		"1.2.03",
		"v1.2.3",
		"1.2.3-beta",
		"1.2.3.4",
		"1.2.x",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := ParseSemVer(input); err == nil {
				t.Fatalf("ParseSemVer(%q) succeeded, expected error", input)
			}
		})
	}
}

func mustParseSemVerForTest(t *testing.T, input string) SemVer {
	t.Helper()

	version, err := ParseSemVer(input)
	if err != nil {
		t.Fatalf("ParseSemVer(%q): %v", input, err)
	}
	return version
}
