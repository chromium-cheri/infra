package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tricium "infra/tricium/api/v1"
	"infra/tricium/functions"
	"infra/tricium/functions/shellcheck/runner"
)

const (
	analyzerName   = "ShellCheck"
	bundledBinPath = "bin/shellcheck/shellcheck"
)

var (
	shellCheckPath := flag.String("shellcheck_path", "", "Path to shellcheck binary")
	exclude := flag.String("exclude", "", "Exclude warnings (see shellcheck")
	shell := flag.String("shell", "", "Specify dialect (see shellcheck")

	runnerLogger = log.New(os.Stderr, "shellcheck", log.LstdFlags)
)

func main() {
	functions.Main(functions.FileAnalyzerFunc(analyze))
}

func analyze(inputDir string, paths []string) ([]*tricium.Data_Comment, error) {
	r := &runner.Runner{
		Path:    *shellCheckPath,
		Dir:     inputDir,
		Exclude: *exclude,
		Shell:   *shell,
		Logger:  runnerLogger,
	}

	if r.Path == "" {
		// No explicit shellcheck_bin; try to find one.
		r.Path = findShellCheckBin()
		if r.Path == "" {
			log.Fatal("Couldn't find shellcheck bin!")
		}
		// Validate that the found binary is a supported version of shellcheck.
		version, err := r.Version()
		if err != nil {
			log.Fatalf("Error checking shellcheck version: %v", err)
		}
		if !strings.HasPrefix(version, "0.") || version < "0.4" {
			log.Fatalf("Found shellcheck with unsupported version %q", version)
		}
	}

	return run(r *runner.Runner, paths []string)
}

func run(r *runner.Runner, paths []string) ([]*tricium.Data_Comment, error) {
	warns, err := r.Warnings(paths...)
	if err != nil {
		return nil, fmt.Errorf("Warnings failed: %v", err)
	}

	// Convert shellcheck warnings into Tricium results.
	var comments []*tricium.Data_Comment
	for _, warn := range warns {
		comments = append(comments, &tricium.Data_Comment{
			// e.g. "ShellCheck/SC1234"
			Category: fmt.Sprintf("%s/SC%d", analyzerName, warn.Code),
			Message:  fmt.Sprintf("%s: %s", warn.Level, warn.Message),
			Url:      warn.WikiURL(),
			Path:     warn.File,
			// shellcheck uses 1-based columns and inclusive end positions;
			// Tricium needs 0-based columns and exclusive end positions.
			StartLine: warn.Line,
			EndLine:   warn.EndLine + 1,
			StartChar: warn.Column - 1,
			EndChar:   warn.EndColumn,
		})
	}
	return comments, nil
}

func findShellCheckBin() string {
	// Look for bundled shellcheck next to this executable.
	ex, err := os.Executable()
	if err == nil {
		bundledPath := filepath.Join(filepath.Dir(ex), bundledBinPath)
		if path, err := exec.LookPath(bundledPath); err == nil {
			return path
		}
	}
	// Look in PATH.
	if path, err := exec.LookPath("shellcheck"); err == nil {
		return path
	}
	return ""
}
