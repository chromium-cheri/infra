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
// 	"flag"
// 	"fmt"
// 	"io"
// 	"os"
// 	"os/exec"
// 	"path/filepath"
// 	"runtime/debug"
// 	"time"

// 	"golang.org/x/time/rate"

// 	bbpb "go.chromium.org/luci/buildbucket/proto"
// 	"go.chromium.org/luci/common/data/rand/mathrand"
// 	"go.chromium.org/luci/common/errors"
// 	"go.chromium.org/luci/common/logging"
// 	"go.chromium.org/luci/common/logging/memlogger"
// 	"go.chromium.org/luci/common/system/environ"
// 	"go.chromium.org/luci/logdog/client/butlerlib/streamclient"

// 	"go.chromium.org/luci/logdog/client/butlerlib/bootstrap"
// 	"go.chromium.org/luci/luciexe"
// 	"go.chromium.org/luci/luciexe/build"

// 	"google.golang.org/protobuf/encoding/prototext"
// 	"google.golang.org/protobuf/proto"
// )

// // Version of the main, that's using memlogger to record and print logs
// // Also includes an Opts send that allows us to print build proto
// func main() {
// 	mathrand.SeedRandomly()

// 	ctx := memlogger.Use(context.Background())
// 	scFake := streamclient.NewFake()
// 	defer scFake.Unregister()

// 	env := environ.New(nil)

// 	os.Setenv(bootstrap.EnvStreamServerPath, scFake.StreamServerPath())
// 	//
// 	env.Set(bootstrap.EnvStreamServerPath, scFake.StreamServerPath())
// 	env.Set(bootstrap.EnvNamespace, "u")
// 	ctx = env.SetInCtx(ctx)

// 	tdir := "tmp"

// 	finalBuildPath := filepath.Join(tdir, "finalBuild.json")
// 	args := []string{"myprogram", "--output", finalBuildPath}
// 	stdin := &bytes.Buffer{}

// 	Main(ctx, args, stdin, nil, nil, nil, func(ctx context.Context, args []string, st *build.State) error {
// 		// print(" HELLO")
// 		// st.Modify(func(v *build.View) {
// 		// 	print("summary")
// 		// 	print(v.SummaryMarkdown)
// 		// 	print("critical")
// 		// 	print(v.Critical)
// 		// 	print("gitiles")
// 		// 	print(v.GitilesCommit)
// 		// })
// 		// ensureDirectory(ctx, "fake")

// 		// build.Start(ctx, "", )
// 		testLogStep(ctx)
// 		return nil
// 	})

// 	// Set up state for logsink()
// 	// var initial *bbpb.Build
// 	// initial, moreOpts, err := prepOptsFromLuciexeEnv(ctx, stdin, nil)
// 	// _, _, err = build.Start(ctx, initial, moreOpts...)

// 	// testLogStep(ctx)

// 	// // testfn(ctx, args, state)

// 	// // build.Main(nil, nil, nil, testfn)

// 	// if err != nil {
// 	// 	fmt.Println(err)
// 	// }

// }

// func testfn(ctx context.Context, args []string, st *build.State) error {
// 	testLogStep(ctx)
// 	return nil
// }

// ///////////////////////////////////////////////////////////////////
// ////////////////          Helper Functions         ////////////////
// ///////////////////////////////////////////////////////////////////

// // Wrap step already taken care of by their main
// // This is for testing single step purposes
// func wrapStep(name string, ctx context.Context, args []string, st *build.State, cb func(ctx context.Context, args []string, st *build.State) error) error {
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
// 	docLog := step.Log("docs")
// 	_, err := io.WriteString(docLog, "sanity 2\n\n\n")

// 	// // Methods 2: Log - streamclient.Write
// 	// stdoutWriter := step.Log("stdout", streamclient.Binary())
// 	// _, err = stdoutWriter.Write([]byte("\n\nsanity out\n\n"))

// 	fmt.Println("------- step.Log output to log writer")
// 	mkdirCmd := exec.Command("ls", "/usr/local/bin")
// 	mkdirCmd.Stdout = docLog
// 	mkdirCmd.Stderr = docLog
// 	err = mkdirCmd.Run()

// 	logs := logging.Get(ctx).(*memlogger.MemLogger)
// 	fmt.Println("Logs should have")
// 	logs.Dump(os.Stdout)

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

// func ensureDirectory(ctx context.Context, dirName string) error {

// 	err := os.Mkdir(dirName, os.ModePerm)
// 	return err
// }

// ///////////////////////////////////////////////////////////////////
// ////////////////        Copied Main Function       ////////////////
// ///////////////////////////////////////////////////////////////////

// var errNonSuccess = errors.New("build state != SUCCESS")

// func Main(ctx context.Context, args []string, stdin io.Reader, inputMsg proto.Message, writeFnptr, mergeFnptr interface{}, cb func(context.Context, []string, *build.State) error) error {
// 	args = append([]string(nil), args...)
// 	var userArgs []string
// 	for i, a := range args {
// 		if a == "--" {
// 			userArgs = args[i+1:]
// 			args = args[:i]
// 			break
// 		}
// 	}

// 	opts := []build.StartOption{
// 		build.OptParseProperties(inputMsg),
// 	}
// 	if writeFnptr != nil || mergeFnptr != nil {
// 		opts = append(opts, build.OptOutputProperties(writeFnptr, mergeFnptr))
// 	}

// 	outputFile, strict, help := parseArgs(args)
// 	if strict {
// 		opts = append(opts, build.OptStrictInputProperties())
// 	}

// 	var initial *bbpb.Build
// 	var lastBuild *bbpb.Build

// 	defer func() {
// 		if outputFile != "" && lastBuild != nil {
// 			if err := luciexe.WriteBuildFile(outputFile, lastBuild); err != nil {
// 				logging.Errorf(ctx, "failed to write outputFile: %s", err)
// 			}
// 		}
// 	}()

// 	var err error

// 	if !help {
// 		var moreOpts []build.StartOption
// 		initial, moreOpts, err = prepOptsFromLuciexeEnv(ctx, stdin, &lastBuild)
// 		if err != nil {
// 			return err
// 		}
// 		opts = append(opts, moreOpts...)
// 	}

// 	state, ictx, err := build.Start(ctx, initial, opts...)
// 	if err != nil {
// 		return err
// 	}

// 	if help {
// 		logging.Infof(ctx, "`%s` is a `luciexe` binary. See go.chromium.org/luci/luciexe.", args[0])
// 		logging.Infof(ctx, "======= I/O Proto =======")

// 		buf := &bytes.Buffer{}
// 		state.SynthesizeIOProto(buf)
// 		logging.Infof(ctx, "%s", buf.Bytes())
// 		return nil
// 	}

// 	runUserCb(ictx, userArgs, state, cb)
// 	// Comment out - we cannot access unexported fields in State interface
// 	// if state.buildPb.Status != bbpb.Status_SUCCESS {
// 	// 	return errNonSuccess
// 	// }
// 	return nil
// }

// // overridden in tests
// var mainSendRate = rate.Every(time.Second)

// func prepOptsFromLuciexeEnv(ctx context.Context, stdin io.Reader, lastBuild **bbpb.Build) (initial *bbpb.Build, opts []build.StartOption, err error) {
// 	initial, err = readStdinBuild(stdin)
// 	if err != nil {
// 		return
// 	}

// 	// bs, err := bootstrap.GetFromEnv(environ.FromCtx(ctx))
// 	// if err != nil {
// 	// 	return
// 	// }

// 	// buildStream, err := bs.Client.NewDatagramStream(
// 	// 	ctx, "build.proto",
// 	// 	streamclient.WithContentType(luciexe.BuildProtoZlibContentType))
// 	// if err != nil {
// 	// 	return
// 	// }

// 	// zlibBuf := &bytes.Buffer{}
// 	// zlibWriter := zlib.NewWriter(zlibBuf)

// 	opts = append(opts,
// 		// build.OptLogsink(bs.Client),
// 		build.OptSend(mainSendRate, func(vers int64, build *bbpb.Build) {
// 			// *lastBuild = build
// 			// data, err := proto.Marshal(build)

// 			// TODO: Don't use proto-test in tests as they shift space
// 			print("%v\n", prototext.Format(build))
// 			// if err != nil {
// 			// 	panic(err)
// 			// }

// 			// zlibBuf.Reset()
// 			// zlibWriter.Reset(zlibBuf)

// 			// if _, err := zlibWriter.Write(data); err != nil {
// 			// 	panic(err)
// 			// }
// 			// if err := zlibWriter.Close(); err != nil {
// 			// 	panic(err)
// 			// }
// 			// if err := buildStream.WriteDatagram(zlibBuf.Bytes()); err != nil {
// 			// 	panic(err)
// 			// }
// 		}),
// 	)

// 	return
// }

// func runUserCb(ctx context.Context, userArgs []string, state *build.State, cb func(context.Context, []string, *build.State) error) {
// 	var err error
// 	defer func() {
// 		state.End(err)
// 		if thing := recover(); thing != nil {
// 			logging.Errorf(ctx, "recovered panic: %s", thing)
// 			logging.Errorf(ctx, "traceback:\n%s", debug.Stack())
// 		}
// 	}()
// 	err = cb(ctx, userArgs, state)
// }

// func readStdinBuild(stdin io.Reader) (*bbpb.Build, error) {
// 	data, err := io.ReadAll(stdin)
// 	if err != nil {
// 		return nil, errors.Annotate(err, "reading *Build from stdin").Err()
// 	}

// 	ret := &bbpb.Build{}
// 	err = proto.Unmarshal(data, ret)
// 	return ret, err
// }

// func parseArgs(args []string) (output string, strict bool, help bool) {
// 	fs := flag.FlagSet{}
// 	fs.BoolVar(&strict, "strict-input", false, "Strict input parsing; Input properties supplied which aren't understood by this program will print an error and quit.")
// 	fs.StringVar(&output, "output", "", "Output final Build message to this path. Must end with {.json,.pb,.textpb}")
// 	fs.BoolVar(&help, "help", false, "Print help for this executable")
// 	fs.BoolVar(&help, "h", false, "Print help for this executable")
// 	if err := fs.Parse(args[1:]); err != nil {
// 		panic(err)
// 	}
// 	return
// }
