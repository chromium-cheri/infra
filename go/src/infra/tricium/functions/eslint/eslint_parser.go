// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"infra/tricium/api/v1"
)

// The related regexp for parsing the above output format.
var msgRegex = regexp.MustCompile(`^(\d+):(\d+)\s+(\w+)\s+(.+?)\s+([\w-]+)$`)

// Paths to the required resources relative to the executable directory.
const (
	nodePath   = "node/bin/node"
	eslintPath = "eslint/bin/eslint.js"
)

// TODO(crbug/873202): This parser is almost identical to the pylint parser,
// some common parts might be extracted.
func main() {
	inputDir := flag.String("input", "", "Path to root of Tricium input")
	outputDir := flag.String("output", "", "Path to root of Tricium output")
	// TODO(qyearsley): Add flags for disabling/enabling warnings; this
	// would enable specifying warnings in project configs.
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

	// Filter the files to include only .js files.
	files, err := tricium.FilterFiles(input.Files, "*.js")
	if err != nil {
		log.Fatalf("Failed to filter files: %v", err)
	}

	cmdName := filepath.Join(exPath, nodePath)
	cmdArgs := []string{
		filepath.Join(exPath, eslintPath),
	}
	for _, file := range files {
		cmdArgs = append(cmdArgs, filepath.Join(*inputDir, file.Path))
	}
	cmd := exec.Command(cmdName, cmdArgs...)
	log.Printf("Command: %#v; args: %#v", cmdName, cmdArgs)

	stdoutReader, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error creating StdoutPipe for Cmd", err)
		os.Exit(1)
	}

	// Creates a scanner from eslint's output to stdout.
	scanner := bufio.NewScanner(stdoutReader)
	output := &tricium.Data_Results{}

	// Prepare to parse the eslint output in a separate goroutine in case it is
	// very large.
	done := make(chan bool)
	go scanEslintOutput(scanner, output, done)

	err = cmd.Start()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error starting Cmd", err)
		os.Exit(1)
	}

	<-done

	cmd.Wait()

	// Write Tricium RESULTS data.
	path, err := tricium.WriteDataType(*outputDir, output)
	if err != nil {
		log.Fatalf("Failed to write RESULTS data: %v", err)
	}
	log.Printf("Wrote RESULTS data, path: %q, value: %+v\n", path, output)
}

// scanEslintOutput reads ESlint output line by line and populates results.
//
// It must notify the calling function when it is done by sending true into the
// done channel.
func scanEslintOutput(scanner *bufio.Scanner, results *tricium.Data_Results, done chan bool) {
	// Read line by line, adding comments to the output.
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		comment := parseEslintLine(line)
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

	// Testing may be done without without a valid channel.
	// TODO(qyearsley): Add valid channel in tests.
	if done != nil {
		done <- true
	}
}

// parseEslintLine parses one line of Eslint output to produce a comment.
//
// Returns nil if the given line doesn't match the expected pattern.
func parseEslintLine(line string) *tricium.Data_Comment {
	match := msgRegex.FindStringSubmatch(line)
	if match == nil {
		return nil
	}
	lineno, err := strconv.Atoi(match[1])
	if err != nil {
		return nil
	}
	column, err := strconv.Atoi(match[2])
	if err != nil {
		return nil
	}
	return &tricium.Data_Comment{
		Message:   fmt.Sprintf("%s.\nTo disable, add: # // eslint-disable-line %s", match[4], match[5]),
		Category:  fmt.Sprintf("Eslint/%s/%s", match[3], match[5]),
		StartLine: int32(lineno),
		StartChar: int32(column),
	}
}
