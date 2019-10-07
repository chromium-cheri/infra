// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"strings"

	tricium "infra/tricium/api/v1"
)

const (
	configStartPattern     = "\": ["
	experimentStart        = "\"experiments\": ["
	manyExperimentsWarning = "[WARNING]: Only the first experiment of %s will be tested."
)

// Experiment contains all info about experiment to enable
type Experiment struct {
	Name     string   `json:"name"`
	Features []string `json:"enable_features"`
}

// TestConfig contains all info about a field trial testing config
type TestConfig struct {
	Platforms   []string     `json:"platforms"`
	Experiments []Experiment `json:"experiments"`
	ExpLineNum  int
}

// AllConfigs contains all of the field trial testing configs
// Each config name can map to multiple configs
type AllConfigs map[string][]*TestConfig

func analyzeConfigFile(reader io.Reader, path string) []*tricium.Data_Comment {
	var buf bytes.Buffer
	// We need to use a TeeReader here since we will also be scanning the file.
	// A simple reader will consume all of the bytes in the file, leaving nothing to scan.
	tee := io.TeeReader(reader, &buf)
	configsBuf, err := ioutil.ReadAll(tee)
	if err != nil {
		log.Fatalf("Failed to read %s into buffer: %v", path, err)
	}
	var configs AllConfigs
	if err := json.Unmarshal(configsBuf, &configs); err != nil {
		log.Fatalf("Failed to unmarshal config JSON in file %s: %v", path, err)
	}
	getExpLineNums(bufio.NewScanner(&buf), configs)
	return checkExperiments(configs, path)
}

// Get the line numbers for each config name's experiments
func getExpLineNums(scanner *bufio.Scanner, configs AllConfigs) {
	lineNum := 1
	currName := ""
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		firstWord := strings.Trim(line, configStartPattern)
		// If first word in line is a config name
		if _, found := configs[firstWord]; found && strings.Contains(line, configStartPattern) {
			currName = firstWord
		} else if strings.HasPrefix(line, experimentStart) {
			// Set the experiment line number for the next config in array that does not have one
			for _, config := range configs[currName] {
				if config.ExpLineNum == 0 {
					config.ExpLineNum = lineNum
					break
				}
			}
		}
		lineNum++
	}
}

func checkExperiments(configs AllConfigs, path string) []*tricium.Data_Comment {
	var comments []*tricium.Data_Comment
	for name, configArr := range configs {
		for _, config := range configArr {
			if len(config.Experiments) > 1 {
				comment := &tricium.Data_Comment{
					Category:  fmt.Sprintf("%s/%s", category, "Experiments"),
					Message:   fmt.Sprintf(manyExperimentsWarning, name),
					Path:      path,
					StartLine: int32(config.ExpLineNum),
				}
				log.Printf("ADDING Comment for %s at line %d: %s", name, config.ExpLineNum, "[WARNING]: More than 1 Experiment")
				comments = append(comments, comment)
			}
		}
	}
	return comments
}
