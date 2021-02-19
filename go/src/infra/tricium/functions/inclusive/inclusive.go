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
	"regexp"

	tricium "infra/tricium/api/v1"
)

const (
	category    = "InclusiveLanguageCheck"
	commentText = "Nit: Please don't use blacklist, whitelist, master, or slave in your code and make every effort to use other terms. Reach out to community@chromium.org if you have questions."
)

var (
	fileAllowlist   = []string{".md", ".txt"}
	inclusiveRegexp = regexp.MustCompile(`\b((black|white)list|master|slave)\b`)
)

func main() {
	inputDir := flag.String("input", "", "Path to root of Tricium input")
	outputDir := flag.String("output", "", "Path to root of Tricium output")
	flag.Parse()
	if flag.NArg() != 0 {
		log.Panicf("Unexpected argument.")
	}

	// Read Tricium input FILES data.
	input := &tricium.Data_Files{}
	if err := tricium.ReadDataType(*inputDir, input); err != nil {
		log.Panicf("Failed to read FILES data: %v", err)
	}

	// Create RESULTS data.
	results := &tricium.Data_Results{}
	for _, file := range input.Files {
		if file.IsBinary {
			log.Printf("Skipping binary file %q.", file.Path)
			continue
		}
		if !isAllowed(file.Path) {
			log.Printf("Skipping file: %q.", file.Path)
			continue
		}
		checkInclusiveLanguage(filepath.Join(*inputDir, file.Path), results)
	}

	// Write Tricium RESULTS data.
	path, err := tricium.WriteDataType(*outputDir, results)
	if err != nil {
		log.Panicf("Failed to write RESULTS data: %v", err)
	}
	log.Printf("Wrote RESULTS data to %q.", path)
}

func isAllowed(path string) bool {
	for _, ext := range fileAllowlist {
		if ext == filepath.Ext(path) || ext == filepath.Base(path) {
			return true
		}
	}
	return false
}

func checkInclusiveLanguage(path string, results *tricium.Data_Results) {
	inclusiveIdx := inclusiveRegexp.FindAllStringIndex(path, -1)
	if inclusiveIdx != nil {
		for _, idx := range inclusiveIdx {
			startIdx := int32(idx[0])
			endIdx := int32(idx[1])
			results.Comments = append(results.Comments, inclusiveLanguageComment(path, 0, startIdx, endIdx))
		}
	}

	file, err := os.Open(path)
	if err != nil {
		log.Panicf("Failed to open file: %v, path: %s", err, path)
	}
	defer func() {
		if err := file.Close(); err != nil {
			log.Panicf("Failed to close file: %v, path: %s", err, path)
		}
	}()

	lineNum := int32(1)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		// Check for non-inclusive terms.
		inclusiveIdx := inclusiveRegexp.FindAllStringIndex(line, -1)

		if inclusiveIdx != nil {
			for _, idx := range inclusiveIdx {
				startIdx := int32(idx[0])
				endIdx := int32(idx[1])
				results.Comments = append(results.Comments, inclusiveLanguageComment(path, lineNum, startIdx, endIdx))
			}
		}
		lineNum++
	}
}

func inclusiveLanguageComment(path string, lineNum int32, startIdx int32, endIdx int32) *tricium.Data_Comment {
	return &tricium.Data_Comment{
		Category:  fmt.Sprintf("%s/%s", category, "Warning"),
		Message:   commentText,
		Path:      path,
		StartLine: lineNum,
		EndLine:   lineNum,
		StartChar: startIdx,
		EndChar:   endIdx,
	}
}
