// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
  "compress/zlib"
  "context"
  "flag"
  "fmt"
  "os"
  "strconv"
  "time"

  buildbucket_pb "go.chromium.org/luci/buildbucket/proto"
  "go.chromium.org/luci/common/errors"
  "go.chromium.org/luci/common/logging"
  "go.chromium.org/luci/luciexe/exe"
  "infra/chromium/compilator_watcher/internal/bb"
)

func main() {
  exe.Run(luciEXEMain, exe.WithZlibCompression(zlib.BestCompression))
}

// The exe.MainFn entry point for this luciexe binary.
//
func luciEXEMain(ctx context.Context, input *buildbucket_pb.Build, userArgs []string, send exe.BuildSender) (merr error) {
  input.Status = buildbucket_pb.Status_STARTED
  send()
  CompilatorID, err := parseArgs(userArgs)
  if err != nil {
    fmt.Println(userArgs)
    fmt.Fprintln(os.Stderr, err.Error())
    flag.PrintDefaults()
    return err
  }

  ctx = setupLogging(ctx)
  foundSwarmingProps, err := waitForSwarmingPropOrEnd(ctx, input, CompilatorID, send)
  if err != nil {
    fmt.Println(foundSwarmingProps)
    fmt.Fprintln(os.Stderr, err.Error())
    flag.PrintDefaults()
    return err
  }
  return
}

func setupLogging(ctx context.Context) context.Context {
  return logging.SetLevel(ctx, logging.Info)
}

// logApplicationError logs the error returned to the entry function of an
// application.
func logApplicationError(ctx context.Context, err error) {
  errors.Log(ctx, err)
  // Also log to error stream, since logs are directed at the main output
  // stream.
  fmt.Fprintf(os.Stderr, "%s\n", err)
}

func parseArgs(args []string) (int64, error) {
  return strconv.ParseInt(args[0], 10, 64)
}

func isFinal(status buildbucket_pb.Status) bool {
  return (status & buildbucket_pb.Status_ENDED_MASK) == buildbucket_pb.Status_ENDED_MASK
}

var hideCompSteps = map[string]bool{
  "setup_build":                  true,
  "report builders":              true,
  "use rts: False":               true,
  "use rts: True":                true,
  "gclient config":               true,
  "gerrit fetch current CL info": true,
  "bot_update":                   true,
  "set_output_gitiles_commit":    true,
}

func getLatestBuildStepName(build *buildbucket_pb.Build) string {
  buildSteps := build.GetSteps()
  buildStepsLen := len(buildSteps)
  if buildStepsLen > 0 {
    return buildSteps[buildStepsLen-1].GetName()
  } else {
    return ""
  }
}

func updateFilteredSteps(luciBuild *buildbucket_pb.Build, compBuild *buildbucket_pb.Build) {
  var filteredSteps []*buildbucket_pb.Step
  compBuildSteps := compBuild.GetSteps()
  for i := 0; i < len(compBuildSteps); i++ {
    name := compBuildSteps[i].GetName()
    if _, ok := hideCompSteps[name]; !ok {
      //compBuildSteps[i].Logs = nil
      filteredSteps = append(filteredSteps, compBuildSteps[i])
    }
  }
  luciBuild.Steps = filteredSteps
}

func waitForSwarmingPropOrEnd(ctx context.Context, luciBuild *buildbucket_pb.Build, CompilatorID int64, send exe.BuildSender) (bool, error) {
  fmt.Println("waitForSwarmingPropOrEnd")
  fmt.Println(CompilatorID)
  maxWaitSec := 60 * 60 * 2
  waitIntervalSec := 10

  bClient, err := bb.NewClient(ctx)
  if err != nil {
    return false, err
  }

  for i := 0; i < maxWaitSec; i += waitIntervalSec {
    var latestCompBuildStepName = ""
    compBuild, err := bClient.GetBuild(ctx, CompilatorID)

    if err != nil {
      return false, err
    }

    maybeLatestCompStepName := getLatestBuildStepName(compBuild)
    if maybeLatestCompStepName != latestCompBuildStepName {
      fmt.Println(maybeLatestCompStepName)
      fmt.Println("updating")
      latestCompBuildStepName = maybeLatestCompStepName
      updateFilteredSteps(luciBuild, compBuild)
    }
    fmt.Println(compBuild.GetSteps())
    luciBuild.Status = compBuild.GetStatus()
    send()
    // if lookForSwarmingProp or comp_build is complete return
    if lookForSwarmingProp(compBuild) {
      return true, nil
    }
    if isFinal(compBuild.Status) {
      return false, nil
    }
    fmt.Println("Sleeping")
    time.Sleep(20 * time.Second)
  }
  return false, nil
}

const swarmingOutputPropKey = "swarming_trigger_properties"

func lookForSwarmingProp(build *buildbucket_pb.Build) bool {
  // look for swarming hashes in build output properties
  fmt.Println(build.GetOutput().GetProperties())
  if op := build.GetOutput().GetProperties().GetFields(); op != nil {
    for k := range op {
      fmt.Printf("key[%s]\n", k)
    }
    _, ok := op[swarmingOutputPropKey]
    return ok
  }
  return false
}
