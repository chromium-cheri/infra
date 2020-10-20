// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"encoding/json"
	"errors"
	"io/ioutil"

	kpb "infra/cmd/package_index/kythe/proto"
)

// Error return by a target processor when a given target cannot be processed.
var errNotSupported = errors.New("not supported")

// Used to process GN targets.
var processors = []func(*indexPack, *gnTarget, bool) (*processedTarget, error){protoTargetProcessor, mojomTargetProcessor}

// Keeps track of targets that may need to be processed again due to missing files.
var missingTargets = NewConcurrentSet(0)

// Maps all GN target names to their respective JSON information.
// Used for parsing a GN targets file.
var gnTargetsMap map[string]interface{}

// gnTarget stores a target's name and JSON information parsed from a GN targets file.
type gnTarget struct {
	targetName string
	targetInfo map[string]interface{}
}

// processedTarget contains the target information to be written to the final kzip output.
type processedTarget struct {
	unit  *kpb.CompilationUnit
	files []string
}

// parseGnTargets parses the GN targets JSON file given in the command line arguments and
// sends the formatted data contained in a gnTarget struct to gnTargetChannel.
func (ip *indexPack) parseGnTargets() error {
	// Unmarshal JSON.
	dat, err := ioutil.ReadFile(ip.gnTargetsPath)
	if err != nil {
		return err
	}
	json.Unmarshal(dat, &gnTargetsMap)
	return nil
}

// sendGnTargets sends targets in gnTargetsMap out to targetOut.
func (ip *indexPack) sendGnTargets(targetOut chan<- *gnTarget) {
	for targetName, targetInfo := range gnTargetsMap {
		targetOut <- &gnTarget{targetName, targetInfo.(map[string]interface{})}
	}
	close(targetOut)
}

// processGnTarget takes a target from gnTargetChannel and runs through several
// language-specific processors. It sends the results of the processors to
// channels for unit files and data files.
//
// If files is true, then process and send target data files. Otherwise, process
// and send the compilation unit.
func (ip *indexPack) processGnTargets(processors []func(*indexPack, *gnTarget, bool) (*processedTarget, error),
	targetIn <-chan *gnTarget, targetUnitOut chan<- *kpb.CompilationUnit, targetDataOut chan<- string, procFiles bool) {
	for target := range targetIn {
		// Iterate through processors to find appropriate language.
		for _, proc := range processors {
			r, err := proc(ip, target, procFiles)
			if err != nil {
				continue
			} else {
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
}
