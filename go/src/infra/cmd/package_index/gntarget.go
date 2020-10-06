package main

import (
	"encoding/json"

	"kythe.io/kythe/proto/analysis_go_proto"
)

type compilationUnit = analysis_go_proto.CompilationUnit

type gnTargetInfo struct {
	targetName string
	target     gnTarget
}

type processedTarget struct {
	// The compilation unit for this target.
	unitProto *compilationUnit

	// A list of paths of files needed for compilation for this target.
	paths []string
}

// Structs used to parse GN targets JSON file.
type gnTargets map[string]gnTarget
type gnTarget map[string]interface{}

func (ip *indexPack) parseGnTargets(gnTargetChannel chan<- *gnTargetInfo) {
	// Unmarshal JSON
	var targets gnTargets
	json.Unmarshal(readFile(ip.ctx, ip.compDbPath), &targets)

	// Iterate through targets to find appropriate language
	for targetName, target := range targets {
		gnTargetChannel <- &gnTargetInfo{targetName, target}
	}
}

// processGnTarget takes a target from gnTargetChannel and runs through several
// language-specific processors. It sends the results of the processors to
// channels for unit files and data files.
func (ip *indexPack) processGnTarget(processors []func(*indexPack, *gnTargetInfo) (*processedTarget, error), gnTargetChannel <-chan *gnTargetInfo, targetUnitOut chan<- *compilationUnit, targetDataOut chan<- string) {
	for t := range gnTargetChannel {
		for _, proc := range processors {
			r, err := proc(ip, t)
			if err != nil {
				continue
			} else {
				for _, p := range r.paths {
					targetDataOut <- p
				}
				if r.unitProto != nil {
					targetUnitOut <- r.unitProto
				}
				break
			}
		}
	}
}
