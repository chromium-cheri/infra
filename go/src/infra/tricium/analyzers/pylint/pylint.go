// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"os/exec"
	"path/filepath"
	"strings"

	"infra/tricium/api/v1"
)

const (
	category = "PyLint"
)

func main() {
	inputDir := flag.String("input", "", "Path to root of Tricium input")
	outputDir := flag.String("output", "", "Path to root of Tricium output")
	enable := flag.String("enable", "all", "PyLint checks to enable")
	disable := flag.String("disable", "", "PyLint checks to disable")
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
	output := &tricium.Data_Results{}
	for _, p := range input.Paths {
		// Skip non-python files
		if !strings.HasSuffix(p, ".py") {
			continue
		}
		path := filepath.Join(*inputDir, p)
		cmd := exec.Command("pylint", "--enable", *enable, "--disable", *disable, "--msg-template", "{C}:{line:3d},{column:2d}: {msg} ({symbol})", path)
		stderr, err := cmd.StderrPipe()
		if err != nil {
			log.Fatalf("Failed to read stderr: %v", err)
		}
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			log.Fatalf("Failed to read stdout: %v", err)
		}
		log.Printf("Running cmd: %s", cmd.Args)
		if err := cmd.Start(); err != nil {
			log.Fatalf("Failed to invoke command: %v", err)
		}
		slurp, _ := ioutil.ReadAll(stderr)
		result, _ := ioutil.ReadAll(stdout)
		if err := cmd.Wait(); err != nil {
			log.Fatalf("Command failed: %v, stderr: %v", err, slurp)
		}
		fmt.Printf("Command output: %s\n", result)
	}

	// Write Tricium RESULTS data.
	path, err := tricium.WriteDataType(*outputDir, output)
	if err != nil {
		log.Fatalf("Failed to write RESULTS data: %v", err)
	}
	log.Printf("Wrote RESULTS data, path: %q, value: %v\n", path, output)
}
