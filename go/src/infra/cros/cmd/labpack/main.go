// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

/*
The labpack program allows to run repair tasks for ChromeOS devices in the lab.
For more information please read go/AdminRepair.
Managed by Chrome Fleet Software (go/chrome-fleet-software).
*/
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"

	"github.com/golang/protobuf/jsonpb"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/luciexe/build"

	steps "infra/cros/cmd/labpack/steps"
	"infra/cros/cmd/labpack/tlw"
	"infra/cros/recovery"
)

func main() {
	log.SetPrefix(fmt.Sprintf("%s: ", filepath.Base(os.Args[0])))
	log.Printf("Starting with args: %s", os.Args)

	input := &steps.LabpackInput{}
	if isLocalRun() {
		log.Printf("Running in local mode")
		ctx := context.Background()
		if err := readInputFile(ctx, input); err != nil {
			log.Printf("Failed to read input data file. Error: %s", err)
			os.Exit(1)
		}
		state, ctx, err := build.Start(ctx, nil)
		defer func() { state.End(err) }()
		if err := internalRun(ctx, input, state); err != nil {
			log.Printf("Failed to run. Error: %s", err)
			os.Exit(1)
		}
	} else {
		log.Printf("Running in build-bucket mode")
		var writeOutputProps func(*steps.LabpackResponse)
		var mergeOutputProps func(*steps.LabpackResponse)
		build.Main(input, &writeOutputProps, &mergeOutputProps,
			func(ctx context.Context, args []string, state *build.State) error {
				log.Printf("Input args: %v", input)
				err := internalRun(ctx, input, state)
				writeOutputProps(&steps.LabpackResponse{
					Success: err == nil,
				})
				return err // if err is nil then will mark the Build as SUCCESS
			},
		)
	}
	log.Printf("Exited successfully")
}

// internalRun main entry point to execution received request.
func internalRun(ctx context.Context, in *steps.LabpackInput, state *build.State) (err error) {
	if err := logInputs(ctx, in); err != nil {
		log.Printf("Internal run: failed to marshal proto. Error: %s", err)
	}
	access, err := tlw.NewAccess(ctx, in)
	if err != nil {
		return errors.Annotate(err, "internal run").Err()
	}
	defer access.Close()

	task := recovery.TaskNameRecovery
	if t, ok := supportedTasks[in.TaskName]; ok {
		task = t
	}
	runArgs := &recovery.RunArgs{
		UnitName:              in.UnitName,
		TaskName:              task,
		Access:                access,
		EnableRecovery:        in.EnableRecovery,
		EnableUpdateInventory: in.UpdateInventory,
	}
	if err := recovery.Run(ctx, runArgs); err != nil {
		return errors.Annotate(err, "internal run").Err()
	}
	return nil
}

// Mapping of all suppported tasks.
var supportedTasks = map[string]recovery.TaskName{
	string(recovery.TaskNameDeploy):   recovery.TaskNameDeploy,
	string(recovery.TaskNameRecovery): recovery.TaskNameRecovery,
}

func logInputs(ctx context.Context, input *steps.LabpackInput) (err error) {
	step, ctx := build.StartStep(ctx, "Input params")
	defer func() { step.End(err) }()
	req := step.Log("input proto")
	marsh := jsonpb.Marshaler{Indent: "  "}
	if err = marsh.Marshal(req, input); err != nil {
		return errors.Annotate(err, "failed to marshal proto").Err()
	}
	return nil
}

// isLocalRun checks if started in local env.
func isLocalRun() bool {
	return indexOfArgs("-local") >= 0
}

// readInputFile read and parse input data for local testing.
func readInputFile(ctx context.Context, in *steps.LabpackInput) error {
	var inputFileName string
	if i := indexOfArgs("-f"); i > 0 {
		if len(os.Args) > i+1 {
			inputFileName = os.Args[i+1]
		}
	}
	log.Printf("InputFile: %s", inputFileName)
	if inputFileName == "" {
		return errors.Reason("read input data file: is not provided").Err()
	}
	data, err := ioutil.ReadFile(inputFileName)
	if err != nil {
		return errors.Annotate(err, "read input data file").Err()
	}
	if err := json.Unmarshal(data, in); err != nil {
		return errors.Annotate(err, "parse input data file").Err()
	}
	return nil
}

func indexOfArgs(v string) int {
	for i, arg := range os.Args {
		if arg == v {
			return i
		}
	}
	return -1
}
