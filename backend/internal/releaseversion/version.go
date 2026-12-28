// Package releaseversion compares numeric releases including Recurdream revisions.
package releaseversion

import (
	"regexp"
	"strconv"
	"strings"
)

var valid = regexp.MustCompile(`^(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})(-rd\.([1-9][0-9]{0,8}))?$`)

func Valid(s string) bool { return valid.MatchString(s) }

// Compare an upstream release by its base version. A custom revision can
// advance a plain base, but the plain release never replaces its customization.
func Compare(current, latest string) int {
	currentParts := parseVersion(current)
	latestParts := parseVersion(latest)

	for i := 0; i < 3; i++ {
		if currentParts[i] < latestParts[i] {
			return -1
		}
		if currentParts[i] > latestParts[i] {
			return 1
		}
	}
	currentSuffix := parseCustomVersionSuffix(current)
	latestSuffix := parseCustomVersionSuffix(latest)
	if currentSuffix == latestSuffix {
		return 0
	}
	if currentSuffix < latestSuffix {
		return -1
	}
	return 1
}

func parseVersion(v string) [3]int {
	v = strings.TrimPrefix(v, "v")
	if idx := strings.IndexByte(v, '-'); idx != -1 {
		v = v[:idx]
	}
	parts := strings.Split(v, ".")
	result := [3]int{0, 0, 0}
	for i := 0; i < len(parts) && i < 3; i++ {
		if parsed, err := strconv.Atoi(parts[i]); err == nil {
			result[i] = parsed
		}
	}
	return result
}

func parseCustomVersionSuffix(v string) int {
	parts := strings.SplitN(strings.TrimPrefix(strings.TrimSpace(v), "v"), "-rd.", 2)
	if len(parts) != 2 {
		return 0
	}
	suffix, err := strconv.Atoi(parts[1])
	if err != nil || suffix < 0 {
		return 0
	}
	return suffix
}
