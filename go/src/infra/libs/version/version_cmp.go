package version_cmp

import (
	"regexp"
	"strconv"
)

// numberRegex gets all the numbers in a string
var numberRegex = regexp.MustCompile(`[0-9]+`)

// GreaterThan Compare the given two version strings and return true if a > b
// The comparision is done by comparing all the numbers in the string.
func GEQ(a, b string) bool {
	aVersions := numberRegex.FindAllString(a, -1)
	bVersions := numberRegex.FindAllString(b, -1)
	for idx, bVersion := range bVersions {
		if len(aVersions) > idx {
			aNum, _ := strconv.Atoi(aVersions[idx])
			bNum, _ := strconv.Atoi(bVersion)
			if aNum < bNum {
				// b is bigger
				return false
			}
			if aNum > bNum {
				// a is bigger
				return true
			}
		} else {
			// b has an extra version number
			return false
		}
	}
	return true
}
