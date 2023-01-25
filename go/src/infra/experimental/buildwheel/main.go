// // Copyright 2022 The Chromium Authors. All rights reserved.
// // Use of this source code is governed by a BSD-style license that can be
// // found in the LICENSE file.

// // Binary fakebuild is a luciexe binary that pretends to do some work.
// //
// // To be used for Swarming and Buildbucket load testing.
package main

// import (
// 	"bytes"
// 	"context"
// 	"fmt"
// 	"os"
// 	"os/exec"

// 	"go.chromium.org/luci/common/logging/memlogger"
// 	"go.chromium.org/luci/common/system/environ"
// 	"go.chromium.org/luci/logdog/client/butlerlib/bootstrap"
// 	"go.chromium.org/luci/logdog/client/butlerlib/streamclient"
// 	"go.chromium.org/luci/luciexe/build"
// )

// // Version of the main that's using their build.Main
// func main() {
// 	println("Insantiy?")
// 	ctx := memlogger.Use(context.Background())

// 	// Obtain Fake streamclient
// 	scfake := streamclient.NewFake()
// 	defer scfake.Unregister()
// 	client, _ := streamclient.New(scfake.StreamServerPath(), "whatever")

// 	// Set fake stream client in ctx
// 	env := environ.New(nil)
// 	os.Setenv(bootstrap.EnvStreamServerPath, scfake.StreamServerPath())
// 	os.Setenv(bootstrap.EnvNamespace, "fake")
// 	ctx = env.SetInCtx(ctx)

// 	println("sanittyyy")

// 	build.Main(nil, nil, nil, func(ctx context.Context, args []string, st *build.State) error {

// 		print("hed")

// 		print(client)

// 		print(ctx)
// 		testLogStep(ctx)
// 		print(client)
// 		return nil
// 	})
// 	println("sanit34234tyyy")

// 	// Read output from streamclient
// 	// b := bytes.NewReader(data[from : from+to])
// 	// z, err := zlib.NewReader(b)
// 	// if err != nil {
// 	// 	return nil, err
// 	// }
// 	// defer z.Close()

// 	// Decompress with zlib

// 	// client.Data()

// 	// runSteps()
// }

// func testfn(ctx context.Context, args []string, st *build.State) error {
// 	testLogStep(ctx)
// 	return nil
// }

// ///////////////////////////////////////////////////////////////////
// ////////////////         Recipe Helper Mimics      ////////////////
// ///////////////////////////////////////////////////////////////////

// // TODO: Move helpers into a separate file

// func check(err error) {
// 	if err != nil {
// 		panic(err)
// 	}
// }

// // Ensures that `dest` exists and is a directory.
// // TODO: currently if file CACHE exists and calls EnsureDirectory("CACHE") -> issues
// func EnsureDirectory(dest string) error {
// 	err := os.MkdirAll(dest, os.ModePerm)

// 	// TODO: ? Throw an INFRAFAILURE exception like recipes do with their assert
// 	check(err)
// 	return err
// }

// // Rmtree returns without error if directory does not exist
// func RmTree(path string) error {
// 	// TODO: Check for absolute path
// 	// Ref: https://source.chromium.org/chromium/infra/infra/+/main:recipes-py/recipe_modules/file/api.py;l=592

// 	return os.RemoveAll(path)
// }

// // TODO: check for most optimal way to run locally/on build
// // M1: direct call to `gclient verify`
// // M2: `vpython -u ~/depot_tools/gclient.py verify`
// // ? When in build where is depot_tools located (or how to find env)
// func GclientCall(args ...string) error {
// 	gclientCall := exec.Command("gclient", args...)
// 	// TODO: local and build stdout different
// 	gclientCall.Stdout = os.Stdout
// 	gclientCall.Stderr = os.Stderr
// 	return gclientCall.Run()
// }

// ///////////////////////////////////////////////////////////////////
// ////////////////          Run Steps Proto          ////////////////
// ///////////////////////////////////////////////////////////////////

// // Other things still to solve:
// // Different output in try jobs: https://ci.chromium.org/ui/p/infra/builders/try/infra-try-presubmit/b8795284729717048609/overview
// // See https://logs.chromium.org/logs/infra/buildbucket/cr-buildbucket/8795284729717048609/+/u/gerrit_fetch_current_CL_info/execution_details
// // ? Particularly with above need CACHE path enviroment variable

// // Curiosity not Priority:
// // Is this what other teams reference? https://source.chromium.org/chromium/infra/infra/+/main:recipes/README.recipes.md;l=700

// // TODO: Split up into reproducible steps in separate file
// // TODO: Adding correct step grouping of recipe modules steps
// // TODO: Add logging for each recipe module-like step - may need to pass ctx into helpers
// func runSteps() {
// 	// ? Way to locally run build_wheels.py? Could help clarify unsure parts.

// 	// TODO: Add check for absolute path directories
// 	// TODO: Add path creation depending on environment
// 	// See https://source.chromium.org/search?q=%22build_wheels%22&sq=&ss=chromium
// 	// I.e. solution_path = api.path['cache'].join('builder', 'build_wheels')
// 	// => [CACHE]/builder/build_wheels or \\ for win environments
// 	// TODO: Investigate how `api.path['cache']` directory is provided
// 	// TODO: Remove temporary hardcoded value below
// 	cachePath := "CACHE"
// 	solutionPath := cachePath + "/builder/build_wheels"
// 	EnsureDirectory(solutionPath)

// 	// TODO: convert with context to func that takes in func with defer
// 	err := os.Chdir(solutionPath)
// 	if err == nil {
// 		err = GclientCall("verify")
// 	}

// 	if err != nil {
// 		RmTree(solutionPath)
// 		EnsureDirectory(solutionPath)
// 	}

// 	// TODO: Check how to reverse Chdir of directories (remove hack)
// 	os.Chdir("../../..")

// 	// ref := "origin/main"
// 	// TODO: tryserver find gerrit change ref (use luciexe state gerritchanges)
// 	// https://pkg.go.dev/go.chromium.org/luci/luciexe/build#State.GerritChanges

// 	// Perform gclient setup

// 	// TODO: In progress - figuring out gclient recipe config setups
// 	// REF: https://source.chromium.org/chromium/infra/infra/+/main:recipes/recipes/build_wheels.py;l=72?q=build_wheels.&ss=chromium
// 	// ? dir(api.gclient) shows set_config as an attribute but does not exist on gclient/api.py in depot_tools
// 	//   Could dependency injection be happening here?
// 	err = os.Chdir(solutionPath)

// }

// ///////////////////////////////////////////////////////////////////
// ////////////////          Helper Functions         ////////////////
// ///////////////////////////////////////////////////////////////////

// // Wrap step already taken care of by their main
// // This is for testing single step purposes
// func wrapStep(
// 	name string,
// 	ctx context.Context,
// 	args []string,
// 	st *build.State,
// 	cb func(ctx context.Context, args []string, st *build.State) error,
// ) error {
// 	step, ctx := build.StartStep(ctx, name)
// 	defer func() { step.End(nil) }()

// 	err := cb(ctx, args, st)
// 	if err != nil {
// 		fmt.Printf("Err: %s", err)
// 		return err
// 	}

// 	return nil
// }

// ///////////////////////////////////////////////////////////////////
// ////////////////        Execution Functions        ////////////////
// ///////////////////////////////////////////////////////////////////

// // Test direct step execution

// func testLogStep(ctx context.Context) error {

// 	step, ctx := build.StartStep(ctx, "Test ensure directory")
// 	defer func() { step.End(nil) }()

// 	// Method 1: Log - io.WriteString
// 	// docLog := step.Log("docs")
// 	// _, err := io.WriteString(docLog, "sanity 2\n\n\n")

// 	// // Methods 2: Log - streamclient.Write
// 	// stdoutWriter := step.Log("stdout", streamclient.Binary())
// 	// _, err = stdoutWriter.Write([]byte("\n\nsanity out\n\n"))

// 	fmt.Println("------- step.Log output to log writer")
// 	docLog := step.Log("docs")
// 	mkdirCmd := exec.Command("ls", "/usr/local/bin")
// 	mkdirCmd.Stdout = docLog
// 	mkdirCmd.Stderr = docLog
// 	err := mkdirCmd.Run()

// 	// logs := logging.Get(ctx).(*memlogger.MemLogger)
// 	// logs.Dump(os.Stdout)

// 	return err
// }

// func testEnsureDirectory(ctx context.Context, dirName string) error {
// 	step, ctx := build.StartStep(ctx, "Test ensure directory")
// 	defer func() { step.End(nil) }()

// 	fmt.Println("------- osMkdir output (there is none)")
// 	err := os.Mkdir(dirName, os.ModePerm)

// 	step2, ctx := build.StartStep(ctx, "Test ensure directory2")
// 	defer func() { step2.End(nil) }()

// 	fmt.Println("------- exec Cmd output")
// 	mkdirCmd := exec.Command("mkdir", dirName)
// 	mkdirCmd.Stdout = os.Stdout
// 	mkdirCmd.Stderr = os.Stderr
// 	err = mkdirCmd.Run()

// 	step3, ctx := build.StartStep(ctx, "Test ensure directory3")
// 	defer func() { step3.End(nil) }()

// 	fmt.Println("------- exec Cmd output to buf")

// 	buf := new(bytes.Buffer)
// 	echoCmd := exec.Command("echo", "hiwdhe")
// 	echoCmd.Stdout = buf
// 	err = echoCmd.Run()
// 	// ...potentially process buffer here
// 	fmt.Println(buf)

// 	step4, ctx := build.StartStep(ctx, "Test ensure directory4")
// 	defer func() { step4.End(nil) }()

// 	fmt.Println("------- exec Cmd output to log file")

// 	log, err := os.Create("output.log")

// 	defer log.Close()
// 	cmd := exec.Command("ls", "/usr/local/bin")
// 	cmd.Stdout = log
// 	cmd.Stderr = log
// 	err = cmd.Run()

// 	fmt.Println("------- end of demonstration")
// 	return err

// }
