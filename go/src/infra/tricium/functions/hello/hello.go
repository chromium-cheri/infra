// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package main implements the Hello analyzer.
package main

import (
	"flag"
	"log"

	"infra/tricium/api/v1"
	"infra/tricium/functions"
)

const (
	category = "Hello"
	message  = "Hello"
)

func main() {
	inputDir := flag.String("input", "", "Path to root of Tricium input")
	outputDir := flag.String("output", "", "Path to root of Tricium output")
	flag.Parse()
	if flag.NArg() != 0 {
		log.Fatalf("Unexpected argument")
	}

	input := &tricium.Data_Files{}
	if err := tricium.ReadDataType(*inputDir, input); err != nil {
		log.Fatalf("Failed to read files: %v", err)
	}

	results := &tricium.Data_Results{}
	for _, file := range functions.ExcludeBinary(input.Files) {
		results.Comments = append(results.Comments, &tricium.Data_Comment{
			Category: category,
			Message:  message,
			Path:     file.Path,
		})
	}

	if err := tricium.WriteDataType(*outputDir, results); err != nil {
		log.Fatalf("Failed to write results: %v", err)
	}
}
