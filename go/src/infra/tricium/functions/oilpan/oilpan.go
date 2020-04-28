// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"infra/tricium/api/v1"
)

const (
	category = "Oilpan"
)

func main() {
	inputDir := flag.String("input", "", "Path to root of Tricium input")
	outputDir := flag.String("output", "", "Path to root of Tricium output")
	flag.Parse()
	if flag.NArg() != 0 {
		log.Panicf("Unexpected argument")
	}

	// Read Tricium input FILES data.
	input := &tricium.Data_Files{}
	if err := tricium.ReadDataType(*inputDir, input); err != nil {
		log.Panicf("Failed to read FILES data: %v", err)
	}
	log.Printf("Read and filtered FILES data: %+v", input)
	files, err := tricium.FilterFiles(input.Files, "*.cc", "*.h")
	if err != nil {
		log.Panicf("Failed to filter files: %v", err)
	}
	log.Printf("Read and filtered FILES data: %+v", files)

	// Create RESULTS data.
	output := &tricium.Data_Results{}
	for _, file := range files {
		if file.IsBinary {
			log.Printf("Skipping binary file %q.", file.Path)
			continue
		}
		if file.Status == tricium.Data_DELETED {
			log.Printf("Skipping deleted file %q.", file.Path)
		}
		if c := isAddingUntracedMember(filepath.Join(*inputDir, file.Path)); c != nil {
			log.Printf("%s: %s", file.Path, c.Category)
			output.Comments = append(output.Comments, c)
		}
	}

	// Write Tricium RESULTS data.
	path, err := tricium.WriteDataType(*outputDir, output)
	if err != nil {
		log.Panicf("Failed to write RESULTS data: %v", err)
	}
	log.Printf("Wrote RESULTS data, path: %q, value: %v\n", path, output)
}

func isAddingUntracedMember(path string) *tricium.Data_Comment {
	file, err := os.Open(path)
	if err != nil {
		log.Panicf("Failed to open file: %v, path: %s", err, path)
	}
	defer func() {
		if err := file.Close(); err != nil {
			log.Panicf("Failed to close file: %v, path: %s", err, path)
		}
	}()

	scanner := bufio.NewScanner(file)
	target := "UntracedMember"
	line := 0
	for scanner.Scan() {
		line++
		text := scanner.Text()
		if index := strings.Index(text, target); index != -1 {
			return &tricium.Data_Comment{
				Category:  fmt.Sprintf("%s/%s", category, target),
				Message:   "Please add a reviewer from oilpan team if you are going to add new UntracedMember.\n+oilpan-reviews@chromium.org",
				Path:      path,
				StartLine: int32(line),
				EndLine:   int32(line),
				StartChar: int32(index + 1),
				EndChar:   int32(index + len(target)),
			}
		}
	}

	return nil
}
