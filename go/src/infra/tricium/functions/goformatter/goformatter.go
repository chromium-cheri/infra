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
	category = "GoFormat"
)

var (
	// To run the analyzer, go env needs to be set up and so just using this seems
	// to work. Is there a better way to ensure the env is set up?
	goFmtPath = "gofmt"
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
	log.Printf("Read FILES data: %+v", input)

	// Create RESULTS data.
	out := make(chan *tricium.Data_Comment)
	go runGoFmtForPaths(inputDir, input.Paths, out)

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

func runGoFmtForPaths(inputDir *string, paths []string, out chan<- *tricium.Data_Comment) {
	var wg sync.WaitGroup
	for _, p := range paths {
		wg.Add(1)
		go func(path string) {
			defer wg.Done()
			if c := checkFormat(path); c != nil {
				out <- c
			}
		}(filepath.Join(*inputDir, p))
	}
	wg.Wait()
	close(out)
}

func checkFormat(path string) *tricium.Data_Comment {
	if (".go" != filepath.Ext(path) && ".go" != filepath.Base(path)) &&
		(".pb.go" == filepath.Ext(path) || ".pb.go" == filepath.Base(path)) &&
		(".gen.go" == filepath.Ext(path) || ".gen.go" == filepath.Base(path)) {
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
	cmd := exec.Command(goFmtPath, path)
	cmd.Stdout = &formatted
	if cmdErr := cmd.Run(); cmdErr != nil {
		log.Fatalf("Error running cmd: %s", cmdErr)
	}

	if !bytes.Equal(unformattedBytes, formatted.Bytes()) {
		return &tricium.Data_Comment{
			Category: fmt.Sprintf("%s/Unformatted", category),
			Message: ("File not formatted properly.\n" +
				"Run the following to format:\n" +
				fmt.Sprintf("gofmt -w %s", path)),
			Path:      path,
			StartLine: 0,
			EndLine:   0,
			StartChar: 0,
			EndChar:   0,
		}
	}
	return nil
}
