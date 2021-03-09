package pinpoint

import "strings"

const legacyPrefix = "jobs/legacy-"

// LegacyJobName takes an ID (e.g. just a string of hex digits) and turns it
// into a fully-qualified job name compatible with the legacy pinpoint service.
//
// TODO(chowski): reuse this function throughout the codebase instead of
// continuing to hard-code the logic in multiple places.
func LegacyJobName(jobID string) string {
	if strings.HasPrefix(jobID, legacyPrefix) {
		return jobID
	}
	return legacyPrefix + jobID
}
