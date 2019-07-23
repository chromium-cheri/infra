// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package main implements the commitcheck analyzer.
package main

import (
	"bufio"
	"flag"
	"log"
	"regexp"
	"strings"

	"infra/tricium/api/v1"
)

func main() {
	inputDir := flag.String("input", "", "Path to root of Tricium input")
	outputDir := flag.String("output", "", "Path to root of Tricium output")
	flag.Parse()
	if flag.NArg() != 0 {
		log.Fatalf("Unexpected argument")
	}

	// Read Tricium input GIT_FILE_DETAILS data.
	input := &tricium.Data_GitFileDetails{}
	if err := tricium.ReadDataType(*inputDir, input); err != nil {
		log.Fatalf("Failed to read GIT_FILE_DETAILS data: %v", err)
	}

	results := &tricium.Data_Results{}

	// Check for a TEST= entry
	exp := regexp.MustCompile(`\s*TEST=\s*\S+`)
	if !exp.MatchString(input.CommitMessage) {
		var comment = tricium.Data_Comment{
			Message:   "No TEST= detected in commit message.",
			StartLine: 0,
			EndLine:   0,
		}
		results.Comments = append(results.Comments, &comment)
	}

	// Check for a BUG= entry
	exp = regexp.MustCompile(`\s*BUG=(.*)`)

	scanner := bufio.NewScanner(strings.NewReader(input.CommitMessage))
	foundBug := false
	lineNum := 0

	for scanner.Scan() {
		line := scanner.Text()
		lineNum++

		if exp.MatchString(line) {
			// Check that the BUG= entry contains a usable link
			bugLink := exp.FindStringSubmatch(line)[1]
			exp = regexp.MustCompile(`((https?://)?((crosbug.com/p)|(crbug.com)))|((http://)?b)/\d+`)
			exp = regexp.MustCompile(`(b)|(chromium):\d+`)
			if !exp.MatchString(bugLink) {
				var comment = tricium.Data_Comment{
					Message:   "No valid bug found. Use format b:123 or chromium:123.",
					StartLine: int32(lineNum),
					EndLine:   int32(lineNum),
				}
				results.Comments = append(results.Comments, &comment)
			}

			foundBug = true
			break
		}
	}

	if !foundBug {
		var comment = tricium.Data_Comment{
			Message:   "No BUG= detected in commit message.",
			StartLine: 0,
			EndLine:   0,
		}
		results.Comments = append(results.Comments, &comment)
	}

	// Write Tricium RESULTS data.
	_, err := tricium.WriteDataType(*outputDir, results)
	if err != nil {
		log.Fatalf("Failed to write RESULTS data: %v", err)
	}
}
