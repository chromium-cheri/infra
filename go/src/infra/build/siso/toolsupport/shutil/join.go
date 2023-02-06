package shutil

import "strings"

// Join joins a command line args to a single string.
func Join(args []string) string {
	// XXX
	return strings.Join(args, " ")
}
