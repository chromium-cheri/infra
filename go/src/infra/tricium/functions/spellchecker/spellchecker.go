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
	codespellPath = "codespell"
)

// The CodeSpell current output format is: {path}:{line}: {misspelling} ==> {fix}
// OR {path}:{line}: {misspelling} ==> {fix1}, {fix2}, ..., {fixN}
// OR {path}:{line}: {misspelling} ==> {fix1}, {fix2}, ..., {fixN}  | {reason}
const msgRegex = `^(.+?):([0-9]+): (.+)  ==> ([^,|]+)((, [^,|]+)*)(\| .+)?`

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

	// Spellchecker only runs on non-binary files
	var files []*tricium.Data_File
	for _, file := range input.Files {
		if !file.IsBinary {
			files = append(files, file)
		}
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

	// Creates a scanner from codespell's output to stdout.
	scanner := bufio.NewScanner(stdoutReader)
	output := &tricium.Data_Results{}

	// Prepare to parse the codespell's output in a separate goroutine in case it is very large.
	done := make(chan bool)
	go scanCodespellOutput(scanner, output, done)

	// Codespell will start producing output to stdout (and therefore to the scanner).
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

// scanCodespellOutput reads Codespell's output line by line and populates results.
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

// TODO(diegomtzg): Look into loading in the file in order to find the start character in lines.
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

	var validReplacements []string
	for _, replacement := range replacements {
		if len(replacement) > 0 {
			// Gets rid of trailing white space if word has only 1 suggestion and a reason
			replacement = strings.TrimSpace(replacement)
			validReplacements = append(validReplacements, replacement)
		}
	}

	return &tricium.Data_Comment{
		Path: match[1],
		Message: fmt.Sprintf("%q is a possible misspelling of: %s", match[3],
			strings.Join(validReplacements, ", ")),
		Category:  "Spellcheck",
		StartLine: int32(lineno),
	}
}
