package pinpoint

import "strings"

// LegacyJobName takes an ID (e.g. just a string of hex digits) and turns it
// into a fully-qualified job name compatible with the legacy pinpoint service.
//
// TODO(chowski): reuse this function throughout the codebase instead of
// continuing to hard-code the logic in multiple places.
func LegacyJobName(jobID string) string {
	if strings.HasPrefix(jobID, "jobs/legacy-") {
		return jobID
	}
	return "jobs/legacy-" + jobID
}
