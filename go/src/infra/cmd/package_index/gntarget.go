// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"encoding/json"
	"errors"
	"io/ioutil"
	"sync"

	kpb "infra/cmd/package_index/kythe/proto"
)

// Error return by a target processor when a given target cannot be processed.
var errNotSupported = errors.New("not supported")

// Used to process GN targets.
type processor func(context.Context, string, string, string, string,
	*FileHashMap, *gnTarget, bool) (*processedTarget, error)

// Maps all GN target names to their respective JSON information.
// Used for parsing a GN targets file.
var gnTargetsMap map[string]gnTargetInfo

// gnTargetInfo stores the JSON information for a given target.
type gnTargetInfo struct {
	Args    []string `json:"args"`
	Sources []string `json:"sources"`
	Script  string   `json:"script"`
}

// gnTarget stores a singular target's name and JSON information parsed from a GN targets file.
type gnTarget struct {
	targetName string
	targetInfo gnTargetInfo
}

// processedTarget contains the target information to be written to the final kzip output.
type processedTarget struct {
	unit  *kpb.CompilationUnit
	files []string
}

// GnTargets contains info for GN target processing.
type GnTargets struct {
	sync.Mutex
	filePath         string
	processors       []processor
	targetFilesChan  chan *gnTarget
	targetUnitsChan  chan *gnTarget
	channelPopulated bool
}

// NewGnTargets returns a GnTargets struct based on JSON file gnTargetsPath.
func NewGnTargets(gnTargetsPath string) *GnTargets {
	gn := &GnTargets{
		filePath:         gnTargetsPath,
		processors:       []processor{protoTargetProcessor, mojomTargetProcessor},
		targetFilesChan:  make(chan *gnTarget, 50000), // TODO replace with chanSize once main.go is checked in.
		targetUnitsChan:  make(chan *gnTarget, 50000),
		channelPopulated: false,
	}
	return gn
}

// populateChannel parses the GN targets JSON file given in the command line arguments and
// sends the formatted data contained in a gnTarget struct to the targets channel in gnTargets.
func (gnTargets *GnTargets) populateChannel(procFiles bool) {
	gnTargets.Lock()
	defer gnTargets.Unlock()
	if gnTargets.channelPopulated {
		return
	}
	gnTargets.channelPopulated = true

	if gnTargetsMap == nil {
		// Unmarshal JSON.
		dat, err := ioutil.ReadFile(gnTargets.filePath)
		if err != nil {
			panic(err)
		}
		json.Unmarshal(dat, &gnTargetsMap)
	}

	var targetChan chan *gnTarget
	if procFiles {
		targetChan = gnTargets.targetFilesChan
	} else {
		targetChan = gnTargets.targetUnitsChan
	}

	for targetName, targetInfo := range gnTargetsMap {
		targetChan <- &gnTarget{targetName, targetInfo}
	}
	close(targetChan)
}

// ProcessGnTargets takes a target from either targetFilesChan or targetUnitsChan
// and runs through several language-specific processors. It sends the results of
// the processors to channels for unit files and data files.
//
// If files is true, then process and send target data files. Otherwise, process
// and send the compilation unit.
func (gnTargets *GnTargets) ProcessGnTargets(ctx context.Context, rootPath, outDir, corpus, buildConfig string,
	hashMaps *FileHashMap, targetUnitOut chan<- *kpb.CompilationUnit, targetDataOut chan<- string, procFiles bool) {
	if !gnTargets.channelPopulated {
		go gnTargets.populateChannel(procFiles)
	}

	var targetChan chan *gnTarget
	if procFiles {
		targetChan = gnTargets.targetFilesChan
	} else {
		targetChan = gnTargets.targetUnitsChan
	}

	for target := range targetChan {
		// Iterate through processors to find appropriate language.
		for _, proc := range gnTargets.processors {
			r, err := proc(ctx, rootPath, outDir, corpus, buildConfig, hashMaps,
				target, procFiles)
			if err != nil {
				continue
			}
			if procFiles && r.files != nil {
				for _, f := range r.files {
					targetDataOut <- f
				}
			} else if !procFiles && r.unit != nil {
				targetUnitOut <- r.unit
			}
			break
		}
	}
}
