package execution

import (
	"strings"
)

// Quote returns a quoted string that is safe to use in a shell command line.
func Quote(s string) string {
	// Exit early if there's nothing to do.
	if s == "" {
		return `""`
	}

	// Count the number of unsafeCount characters.
	unsafeCount := 0
	for _, r := range s {
		switch r {
		case '$', '`', '"', '\\':
			unsafeCount++
		}
	}

	// If there are no unsafeCount characters, there's no need to quote.
	if unsafeCount == 0 {
		return s
	}

	// Otherwise, quote the string.
	var b strings.Builder
	b.Grow(len(s) + 2 + unsafeCount)
	b.WriteRune('"')
	for _, r := range s {
		switch r {
		case '$', '`', '"', '\\':
			b.WriteRune('\\')
		}
		b.WriteRune(r)
	}
	b.WriteRune('"')
	return b.String()
}

// QuoteCommand returns a list of quoted strings that are safe to use in a shell
// command line.
func QuoteCommand(args []string) string {
	quoted := make([]string, len(args))
	for i, s := range args {
		quoted[i] = Quote(s)
	}
	return strings.Join(quoted, " ")
}
