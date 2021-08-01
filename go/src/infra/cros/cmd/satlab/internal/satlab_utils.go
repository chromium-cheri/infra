package satlab

import (
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"strings"
)

// A classifier takes a line and determines whether to keep, remove, or modify it.
type classifier func(string) int

// A replacer takes a line that is selected to be modified and modifies it.
type replacer func(string) string

// ReplaceLineContents walks a sequence of lines and keeps, modifies, or removes each line
// according to the classifier and replacer.
func replaceLineContents(lines []string, classifier classifier, replacer replacer) ([]string, error) {
	var out []string
	for _, line := range lines {
		decision := classifier(line)
		switch decision {
		case unknown:
			return nil, errors.New("unexpected decision")
		case keep:
			out = append(out, line)
		case modify:
			out = append(out, replacer(line))
		case reject:
			continue
		default:
			return nil, errors.New("unrecongized decision")
		}
	}
	return out, nil
}

// CommandPreservingFDs creates a new exec.Cmd object preserving the the Input, Output, or Error descriptors in the
// parent process.
//
// Example: commandPreservingFDs("ie", "ls") preserves stdin and stderr from the parent process, but redirects
// stdout to /dev/null OR allows it to be captures via .Output.
//
func commandPreservingFDs(fds string, args []string) *exec.Cmd {
	cmd := exec.Command(args[0], args[1:]...)
	if strings.Contains(fds, "i") {
		cmd.Stdin = os.Stdin
	}
	if strings.Contains(fds, "o") {
		cmd.Stdout = os.Stdout
	}
	if strings.Contains(fds, "e") {
		cmd.Stderr = os.Stderr
	}
	return cmd
}

// MakeTempFile makes a temporary file.
func makeTempFile(content string) (string, error) {
	f, err := ioutil.TempFile("", "")
	if err != nil {
		return "", fmt.Errorf("makeTempFile: %s", err)
	}
	name := f.Name()
	if err := f.Close(); err != nil {
		return "", fmt.Errorf("makeTempFile: %s", err)
	}
	if err := ioutil.WriteFile(name, []byte(content), 0o077); err != nil {
		return "", fmt.Errorf("makeTempFile: %s", err)
	}
	return name, nil
}
