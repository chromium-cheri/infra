// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"

	tricium "infra/tricium/api/v1"
)

// The pylint output format specification.
// See: https://docs.pylint.org/en/1.6.0/output.html
const msgTemplate = "{path}:{line}:{column} [{category}/{symbol}] {msg}"

// The related regexp for parsing the above output format.
var msgRegex = regexp.MustCompile(`^(.+?):([0-9]+):([0-9]+) \[(.+)/(.+)\] (.+)$`)

// Paths to the required resources relative to the root directory of the CIPD
// package that distributes this Tricium analyzer.
var (
	pythonBinDir      = filepath.Join("python", "bin")
	pylintPath        = filepath.Join("pylint", "bin", "pylint")
	pylintPackagePath = filepath.Join("pylint", "lib", "python2.7", "site-packages")
)

func main() {
	if err := mainImpl(); err != nil {
		log.Printf("ERROR: %s", err)
		os.Exit(1)
	}
}

func mainImpl() error {
	inputDir := flag.String("input", "", "Path to root of Tricium input")
	outputDir := flag.String("output", "", "Path to root of Tricium output")
	disable := flag.String("disable", "", "Comma-separated list of checks "+
		"or categories of checks to disable.")
	enable := flag.String("enable", "", "Comma-separated checks "+
		"or categories of checks to enable. "+
		"The enable list overrides the disable list.")
	flag.Parse()
	if flag.NArg() != 0 {
		return errors.New("unexpected argument")
	}

	// Retrieve the path name for the executable that started the current process.
	ex, err := os.Executable()
	if err != nil {
		return err
	}
	pkgDir := filepath.Dir(ex)
	log.Printf("Using package directory %q.", pkgDir)

	// Read Tricium input FILES data.
	input := &tricium.Data_Files{}
	if err := tricium.ReadDataType(*inputDir, input); err != nil {
		return fmt.Errorf("failed to read FILES data: %w", err)
	}
	log.Printf("Read FILES data.")

	// Filter the files to include only .py files.
	files, err := tricium.FilterFiles(input.Files, "*.py")
	if err != nil {
		return fmt.Errorf("failed to filter files: %w", err)
	}

	cmd := pylintCommand{
		pkgDir:   pkgDir,
		enable:   *enable,
		disable:  *disable,
		inputDir: *inputDir,
		files:    files,
	}.toExecCommand()
	log.Printf("Command: %s", cmd.Args)

	stdoutReader, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("error creating StdoutPipe for cmd: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("error starting cmd: %w", err)
	}
	scanner := bufio.NewScanner(stdoutReader)
	output := &tricium.Data_Results{}
	scanPylintOutput(scanner, output)

	// A non-zero exit status for Pylint doesn't mean that an error occurred,
	// it just means that warnings were found, so we can ignore the error as
	// long as it's an ExitError.
	if err := cmd.Wait(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			log.Printf("pylint produced non-zero exit code %d", exitErr.ExitCode())
		} else {
			return fmt.Errorf("error running pylint: %w", err)
		}
	}

	// Write Tricium RESULTS data.
	path, err := tricium.WriteDataType(*outputDir, output)
	if err != nil {
		return fmt.Errorf("failed to write RESULTS data: %w", err)
	}
	log.Printf("Wrote RESULTS data to path %q.", path)
	return nil
}

type pylintCommand struct {
	// Root directory containing the pylint Tricium function CIPD package.
	pkgDir string
	// Directory to analyze.
	inputDir string
	files    []*tricium.Data_File
	enable   string
	disable  string
}

func (c pylintCommand) toExecCommand() *exec.Cmd {
	cmdArgs := []string{
		"--rcfile", filepath.Join(c.pkgDir, "pylintrc"),
		"--msg-template", msgTemplate,
	}
	// With Pylint, the order of the disable and enable command line flags is
	// important; the later flags override previous flags. But for this
	// executable, the order is unimportant, the "enable" flag is always put
	// after "disable", so it always takes precedence.
	if c.disable != "" {
		cmdArgs = append(cmdArgs, "--disable", c.disable)
	}
	if c.enable != "" {
		cmdArgs = append(cmdArgs, "--enable", c.enable)
	}
	// In the output, we want relative paths from the repository root, which
	// will be the same as relative paths from the input directory root.
	for _, file := range c.files {
		cmdArgs = append(cmdArgs, filepath.Join(c.inputDir, file.Path))
	}
	cmd := exec.Command(filepath.Join(c.pkgDir, pylintPath), cmdArgs...)
	cmd.Env = append(os.Environ(),
		// Prepend the directory containing the python executable to $PATH to
		// ensure pylint uses the bundled version of python.
		fmt.Sprintf(
			"PATH=%s%c%s",
			filepath.Join(c.pkgDir, pythonBinDir),
			os.PathListSeparator,
			os.Getenv("PATH")),
		// Set PYTHONPATH for the command to run so that the bundled version of
		// pylint and its dependencies are used.
		fmt.Sprintf("PYTHONPATH=%s", pylintPackagePath))
	return cmd
}

// scanPylintOutput reads Pylint output line by line and populates results.
func scanPylintOutput(scanner *bufio.Scanner, results *tricium.Data_Results) error {
	// Read line by line, adding comments to the output.
	for scanner.Scan() {
		line := scanner.Text()

		comment := parsePylintLine(line)
		if comment == nil {
			log.Printf("SKIPPING %q", line)
		} else {
			log.Printf("ADDING   %q", line)
			results.Comments = append(results.Comments, comment)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}
	return nil
}

// parsePylintLine parses one line of Pylint output to produce a comment.
//
// Returns nil if the given line doesn't match the expected pattern.
func parsePylintLine(line string) *tricium.Data_Comment {
	match := msgRegex.FindStringSubmatch(line)
	if match == nil {
		return nil
	}
	lineno, err := strconv.Atoi(match[2])
	if err != nil {
		return nil
	}
	column, err := strconv.Atoi(match[3])
	if err != nil {
		return nil
	}
	category, symbol, message := match[4], match[5], match[6]
	if symbol == "undefined-variable" {
		message = (message + ".\n" +
			"This check could give false positives when there are wildcard imports\n" +
			"(from module import *). It is recommended to avoid wildcard imports; see\n" +
			"https://www.python.org/dev/peps/pep-0008/#imports")
	}
	return &tricium.Data_Comment{
		Path:      match[1],
		Message:   fmt.Sprintf("%s.\nTo disable, add: # pylint: disable=%s", message, symbol),
		Category:  fmt.Sprintf("Pylint/%s/%s", category, symbol),
		StartLine: int32(lineno),
		StartChar: int32(column),
	}
}
