package apiversioning

import (
	"fmt"
	"regexp"
	"strconv"
)

var semVerPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

type SemVer struct {
	Major int
	Minor int
	Patch int
}

func ParseSemVer(input string) (SemVer, error) {
	matches := semVerPattern.FindStringSubmatch(input)
	if matches == nil {
		return SemVer{}, fmt.Errorf("invalid semver %q", input)
	}

	major, err := strconv.Atoi(matches[1])
	if err != nil {
		return SemVer{}, fmt.Errorf("invalid semver major %q: %w", input, err)
	}
	minor, err := strconv.Atoi(matches[2])
	if err != nil {
		return SemVer{}, fmt.Errorf("invalid semver minor %q: %w", input, err)
	}
	patch, err := strconv.Atoi(matches[3])
	if err != nil {
		return SemVer{}, fmt.Errorf("invalid semver patch %q: %w", input, err)
	}

	return SemVer{Major: major, Minor: minor, Patch: patch}, nil
}

func CompareSemVer(left, right SemVer) int {
	switch {
	case left.Major != right.Major:
		return compareInt(left.Major, right.Major)
	case left.Minor != right.Minor:
		return compareInt(left.Minor, right.Minor)
	default:
		return compareInt(left.Patch, right.Patch)
	}
}

func (version SemVer) String() string {
	return fmt.Sprintf("%d.%d.%d", version.Major, version.Minor, version.Patch)
}

func compareInt(left, right int) int {
	switch {
	case left < right:
		return -1
	case left > right:
		return 1
	default:
		return 0
	}
}
