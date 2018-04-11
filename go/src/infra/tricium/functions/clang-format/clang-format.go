// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bytes"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"os/exec"
	"path/filepath"
	"sync"

	"infra/tricium/api/v1"
)

const (
	category = "ClangFormat"
	// TODO: Where is this actually?
	clangFormatPath = "clang-format"
	// TODO: Make this a configuration param (for setting Chromium vs. Google)
	clangFormatStyle = "Chromium"
)

var (
	fileWhitelist  = []string{".c", ".cc", ".cpp", ".h"}
	cmdFormatStyle = fmt.Sprintf("--style=%s", clangFormatStyle)
)

func main() {
	inputDir := flag.String("input", "", "Path to root of Tricium input")
	outputDir := flag.String("output", "", "Path to root of Tricium output")
	flag.Parse()
	if flag.NArg() != 0 {
		log.Fatalf("Unexpected argument")
	}

	// Read Tricium input FILES data.
	input := &tricium.Data_Files{}
	if err := tricium.ReadDataType(*inputDir, input); err != nil {
		log.Fatalf("Failed to read FILES data: %v", err)
	}
	log.Printf("Read FILES data: %#v", input)

	out := make(chan *tricium.Data_Comment)
	go runClangFormatForPaths(inputDir, input.Paths, out)

	output := &tricium.Data_Results{}
	for c := range out {
		output.Comments = append(output.Comments, c)
	}

	// Write Tricium RESULTS data.
	path, err := tricium.WriteDataType(*outputDir, output)
	if err != nil {
		log.Fatalf("Failed to write RESULTS data: %v", err)
	}
	log.Printf("Wrote RESULTS data, path: %q, value: %v\n", path, output)
}

func runClangFormatForPaths(inputDir *string, paths []string, out chan<- *tricium.Data_Comment) {
	var wg sync.WaitGroup
	for _, p := range paths {
		wg.Add(1)
		go func(path string) {
			defer wg.Done()
			if c := checkFormatting(path); c != nil {
				out <- c
			}
		}(filepath.Join(*inputDir, p))
	}
	wg.Wait()
	close(out)
}

// checkFormatting compares the original file to the formatted version and returns a comment if they diverge.
// NB: This assumes the file can be read into memory in its entirety.
func checkFormatting(path string) *tricium.Data_Comment {
	if !isWhitelisted(path) {
		log.Printf("Not emitting comments for file: %s", path)
		return nil
	}
	// Get unformatted bytes.
	unformattedBytes, fileErr := ioutil.ReadFile(path)
	if fileErr != nil {
		log.Fatalf("Error opening file: %s", fileErr)
	}

	// Run clang-format to get formatted bytes.
	var formatted bytes.Buffer
	cmdArgs := []string{cmdFormatStyle, path}
	cmd := exec.Command(clangFormatPath, cmdArgs...)
	cmd.Stdout = &formatted
	if cmdErr := cmd.Run(); cmdErr != nil {
		log.Fatalf("Error running cmd: %s", cmdErr)
	}

	if !bytes.Equal(unformattedBytes, formatted.Bytes()) {
		return unformattedComment(path)
	}
	return nil
}

func isWhitelisted(path string) bool {
	for _, ext := range fileWhitelist {
		if ext == filepath.Ext(path) || ext == filepath.Base(path) {
			return true
		}
	}
	return false
}

func unformattedComment(path string) *tricium.Data_Comment {
	return &tricium.Data_Comment{
		Category: fmt.Sprintf("%s/%s", category, "Unformatted"),
		Message:  fmt.Sprintf("Unformatted file. Please run:\n\nclang-format -i %s", path),
		Path:     path,
	}
}
