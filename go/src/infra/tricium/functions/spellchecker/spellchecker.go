// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bufio"
	"flag"
	"fmt"
	"infra/tricium/api/v1"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Paths to the required resources relative to the executable directory.
const (
	pythonPath    = "python/bin/python"
	codespellPath = "pylint/bin/pylint"
)

// The CodeSpell current output format is: {path}:{line}: {misspelling} ==> {fix}
// OR {path}:{line}: {misspelling} ==> {fix1}, {fix2}, ..., {fixN}
// OR {path}:{line}: {misspelling} ==> {fix1}, {fix2}, ..., {fixN}  | {reason}
// TODO(diegomtzg): Should misspellings/fixes be able to contain numbers? Currently not doing so
const msgRegex = `^(.+?):([0-9]+): ([A-z']+)  ==> ([A-z']+)((, [A-z']+)*)(  \| [A-z' ]+)?`

func main() {
	inputDir := flag.String("input", "", "Path to root of Tricium input")
	outputDir := flag.String("output", "", "Path to root of Tricium output")
	flag.Parse()
	if flag.NArg() != 0 {
		log.Fatalf("Unexpected argument")
	}

	// Retrieve the path name for the executable that started the current process.
	ex, err := os.Executable()
	if err != nil {
		panic(err)
	}
	exPath := filepath.Dir(ex)
	log.Printf("Using executable path: %s", exPath)

	// Read Tricium input FILES data.
	input := &tricium.Data_Files{}
	if err := tricium.ReadDataType(*inputDir, input); err != nil {
		log.Fatalf("Failed to read FILES data: %v", err)
	}
	log.Printf("Read FILES data: %#v", input)

	// Filter the files to include only .py files.
	files, err := tricium.FilterFiles(input.Files, "*.py")
	if err != nil {
		log.Fatalf("Failed to filter files: %v", err)
	}

	// Invoke Codespell on the given paths.
	// In the output, we want relative paths from the repository root, which
	// will be the same as relative paths from the input directory root.
	cmdName := filepath.Join(exPath, pythonPath)
	cmdArgs := []string{filepath.Join(exPath, codespellPath), "-q 3"}
	for _, file := range files {
		cmdArgs = append(cmdArgs, filepath.Join(*inputDir, file.Path))
	}
	cmd := exec.Command(cmdName, cmdArgs...)
	log.Printf("Command args: %#v", cmdArgs)

	stdoutReader, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error creating StdoutPipe for Cmd", err)
		os.Exit(1)
	}

	// Creates a scanner from pylint's output to stdout.
	scanner := bufio.NewScanner(stdoutReader)
	output := &tricium.Data_Results{}

	// Prepare to parse the pylint output in a separate goroutine in case it is very large.
	done := make(chan bool)
	go scanCodespellOutput(scanner, output, done)

	// Pylint will start producing output to stdout (and therefore to the scanner).
	err = cmd.Start()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error starting Cmd", err)
		os.Exit(1)
	}

	// Halts until parsing the codespell output is completed.
	<-done
	cmd.Wait()

	// Write Tricium RESULTS data.
	path, err := tricium.WriteDataType(*outputDir, output)
	if err != nil {
		log.Fatalf("Failed to write RESULTS data: %v", err)
	}
	log.Printf("Wrote RESULTS data, path: %q, value: %+v\n", path, output)
}

// scanPylintOutput reads Pylint output line by line and populates results.
//
// It must notify the calling function when it is done by sending true into the done channel.
func scanCodespellOutput(scanner *bufio.Scanner, results *tricium.Data_Results, done chan bool) {
	// Read line by line, adding comments to the output.
	for scanner.Scan() {
		line := scanner.Text()

		comment := parseCodespellLine(line)
		if comment == nil {
			log.Printf("SKIPPING %q", line)
		} else {
			log.Printf("ADDING   %q", line)
			results.Comments = append(results.Comments, comment)
		}
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("Failed to read file: %v", err)
	}

	// Testing is done without a valid channel
	if done != nil {
		done <- true
	}
}

// TODO: Look into loading in the file in order to find the start character in lines.
// TODO: String splitting splits "want to" into want and to, fix..
// Parses one line of Codespell output to produce a comment.
//
// Returns nil if the given line doesn't match the expected pattern.
// See the constant msgRegex defined above for the expected message format.
func parseCodespellLine(line string) *tricium.Data_Comment {
	re := regexp.MustCompile(msgRegex)
	match := re.FindStringSubmatch(line)
	if match == nil {
		return nil
	}
	lineno, err := strconv.Atoi(match[2])
	if err != nil {
		return nil
	}

	replacements := []string{match[4]}
	replacements = append(replacements, strings.Split(match[5], ", ")...)

	var triciumSuggestions []*tricium.Data_Suggestion
	for _, replacement := range replacements {
		if len(replacement) > 0 {
			triciumSuggestions = append(triciumSuggestions, &tricium.Data_Suggestion{
				Description: fmt.Sprintf("Misspelling fix suggestion"),
				Replacements: []*tricium.Data_Replacement{
					{
						Path:        match[1],
						Replacement: replacement,
						StartLine:   int32(lineno),
					},
				},
			})
		}
	}

	return &tricium.Data_Comment{
		Path:        match[1],
		Message:     fmt.Sprintf("Misspelled word: %q", match[3]),
		Category:    "Spellcheck",
		StartLine:   int32(lineno),
		Suggestions: triciumSuggestions,
	}
}
