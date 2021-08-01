package satlab

import (
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"strings"
)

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
