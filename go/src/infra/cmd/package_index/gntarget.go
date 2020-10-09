package main

import (
	"encoding/json"
	"io/ioutil"
	"sync"

	kpb "infra/cmd/package_index/kythe/proto"
)

var gnTargetsMap map[string]interface{}

type gnTargetInfo struct {
	targetName string
	target     map[string]interface{}
}

type processedTarget struct {
	// The compilation unit for this target.
	unitProto *kpb.CompilationUnit

	// A list of paths of files needed for compilation for this target.
	paths []string
}

func (ip *indexPack) parseGnTargets(gnTargetChannel chan<- *gnTargetInfo) {
	// Unmarshal JSON.
	dat, err := ioutil.ReadFile(ip.gnTargetsPath)
	if err != nil {
		panic(err)
	}
	json.Unmarshal(dat, &gnTargetsMap)
	for targetName, target := range gnTargetsMap {
		gnTargetChannel <- &gnTargetInfo{targetName, target.(map[string]interface{})}
	}

	// Close gnTargetChannel once done parsing and sending.
	close(gnTargetChannel)
}

// processGnTarget takes a target from gnTargetChannel and runs through several
// language-specific processors. It sends the results of the processors to
// channels for unit files and data files.
func (ip *indexPack) processGnTarget(processors []func(*indexPack, *gnTargetInfo) (*processedTarget, error),
	gnTargetChannel <-chan *gnTargetInfo, targetUnitOut chan<- *kpb.CompilationUnit, targetDataOut chan<- string, unitwg *sync.WaitGroup, datawg *sync.WaitGroup) {
	defer unitwg.Done()
	defer datawg.Done()

	for t := range gnTargetChannel {
		// Iterate through processors to find appropriate language.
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
