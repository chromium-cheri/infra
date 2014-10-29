// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"syscall"

	"github.com/golang/glog"
	"github.com/maruel/subcommands"
	"infra/logdog/butler"
	"infra/logdog/butler/processor"
	"infra/logdog/butler/stream"
	"infra/logdog/butler/streamserver"
	"infra/logdog/types"
)

var (
	execFailedResultCode = 255
)

// 'run' subcommand instance.
type runCommandRun struct {
	subcommands.CommandRunBase
	conf *BaseConfig

	StreamServerPath string // The path to the stream server, or empty string to refrain from instantiating

	TeeStdout bool // If true, tee the bootstrapped process' STDOUT through the Butler's STDOUT.
	TeeStderr bool // If true, tee the bootstrapped process' STDERR through the Butler's STDERR.

	StdoutName string // The name of the bootstrapped process' STDOUT stream.
	StdoutTags TagVar // Tags for the STDOUT stream.
	StderrName string // The name of the bootstrapped process' STDERR stream.
	StderrTags TagVar // Tags for the STDERR stream.

	commandPath    string                    // The absolute path to the application to run.
	args           []string                  // Runtime arguments (not counting application name).
	streamServer   streamserver.StreamServer // Configured, connected stream server.
	commandResultC chan struct{}             // Channel used to signal that the command has finished executing.
	returnCode     int                       // The return code returned by the bootstrapped application.
}

func NewSubcommandRun(c *BaseConfig) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "run",
		ShortDesc: "Bootstraps an application, passing its output through the Butler.",
		LongDesc:  "Bootstraps an application to stream through the Butler.",
		CommandRun: func() subcommands.CommandRun {
			cmd := new(runCommandRun)
			cmd.conf = c

			c.AddToFlagSet(&cmd.Flags)
			addDefaultStreamServerFlag(&cmd.Flags, &cmd.StreamServerPath, "")
			cmd.Flags.StringVar(&cmd.StdoutName, "stdout-name", "stdout", "Specifies the name of the STDOUT stream")
			cmd.Flags.Var(&cmd.StdoutTags, "tag-stdout", "Add a key=value tag to the STDOUT stream.")
			cmd.Flags.StringVar(&cmd.StderrName, "stderr-name", "stderr", "Specifies the name of the STDERR stream")
			cmd.Flags.Var(&cmd.StderrTags, "tag-stderr", "Add a key=value tag to the STDERR stream.")
			cmd.Flags.BoolVar(&cmd.TeeStdout, "tee-stdout", false, "Tee the STDOUT of the bootstrapped process")
			cmd.Flags.BoolVar(&cmd.TeeStderr, "tee-stderr", false, "Tee the STDERR of the bootstrapped process")
			return cmd
		},
	}
}

// Implements 'subcommand.Run'. This is a thin wrapper around runApplication that handles its more go-friendly
// error return type.
func (cmd *runCommandRun) Run(a subcommands.Application, args []string) int {
	app := a.(*ButlerApplication)
	if err := cmd.runApplication(app, args); err != nil {
		glog.Fatalln("Failed to execute the boostrap application:", err)
	}
	glog.Infoln("Bootstrap application terminated with return code:", cmd.returnCode)
	return cmd.returnCode
}

// Executes the bootstrapped application, connects it to the configured Butler instance, and runs the
// Butler.
func (cmd *runCommandRun) runApplication(app *ButlerApplication, args []string) error {
	if len(args) == 0 {
		return errors.New("A command must be specified.")
	}

	// Get the actual path to the command
	commandPath, err := exec.LookPath(args[0])
	if err != nil {
		return fmt.Errorf("Failed to identify command path for '%s': %v", args[0], err)
	}
	args = args[1:]

	// Update our environment for the child process to inherit
	if err := cmd.updateEnvironment(); err != nil {
		return fmt.Errorf("Failed to update subprocess environment: %v", err)
	}

	// Configure STDOUT stream
	stdoutConfig := &stream.Config{
		Params: stream.Params{
			Name:        types.StreamName(cmd.StdoutName),
			ContentType: types.ContentTypeText,
			Tags:        cmd.StdoutTags.Tags,
		},
	}
	if cmd.TeeStdout {
		stdoutConfig.Tee = stream.TeeStdout
	}

	// Configure STDERR stream
	stderrConfig := &stream.Config{
		Params: stream.Params{
			Name:        types.StreamName(cmd.StderrName),
			ContentType: types.ContentTypeText,
			Tags:        cmd.StderrTags.Tags,
		},
	}
	if cmd.TeeStderr {
		stderrConfig.Tee = stream.TeeStderr
	}

	// Configure stream server
	var streamServer streamserver.StreamServer
	streamServerOwned := true
	if cmd.StreamServerPath != "" {
		glog.Infoln("Creating stream server at:", cmd.StreamServerPath)
		streamServer = createStreamServer(cmd.StreamServerPath)

		if err := streamServer.Listen(); err != nil {
			return fmt.Errorf("Failed to connect to stream server: %v", err)
		}
		defer func() {
			if streamServerOwned {
				streamServer.Close()
			}
		}()
	}

	// Execute our subprocess (and block)
	if glog.V(1) {
		glog.Infoln("Executing bootstrapped process:", commandPath, args)
		for idx, arg := range args {
			glog.Infof("  (%d) [%s]", idx, arg)
		}
	}

	// Dump our environment (TRACE)
	if glog.V(2) {
		glog.Infoln("Using environment:")
		for _, entry := range getSortedEnviron() {
			glog.Infoln("  -", entry.String())
		}
	}

	// Construct and execute the command
	command := exec.Command(commandPath, args...)

	// Get our STDOUT pipe
	stdout, err := command.StdoutPipe()
	if err != nil {
		return errors.New("Failed to get STDOUT pipe")
	}

	// Get our STDERR pipe
	stderr, err := command.StderrPipe()
	if err != nil {
		return errors.New("Failed to get STDERR pipe")
	}

	// We will execute the bootstrapped command, then the Butler. Since we are hooking the Butler
	// up to the command, the Butler's execution will be bounded by the availability of the
	// command's STDOUT/STDERR streams. If both of those close, the command is finished (as far
	// as the Butler is concerned).
	//
	// Ideally, we'd invert this and wait for the process to terminate before closing the Butler;
	// however, one cannot Wait() on a command until finished reading from its pipes, as per
	// the "os.exec.StdoutPipe()" documentation.

	// Execute the command. The bootstrapped application will begin executing in the background.
	if err := command.Start(); err != nil {
		return fmt.Errorf("Failed to 'Start()' process: %v", err)
	}

	// Run the process in a goroutine.
	go func() {

	}()

	// Have the Butler run our process.
	err = app.Main(func(b *butler.Butler) error {
		if err := addPipeStream(stdout, stdoutConfig, b); err != nil {
			return fmt.Errorf("Failed to attach STDOUT pipe stream: %v", err)
		}

		if err := addPipeStream(stderr, stderrConfig, b); err != nil {
			return fmt.Errorf("Failed to attach STDERR pipe stream: %v", err)
		}

		// If we have configured a stream server, add it.
		if streamServer != nil {
			b.AddStreamServer(streamServer)
			streamServerOwned = false
		}

		// Wait for the Butler's streams to finish.
		b.WaitForStreams()

		// Instruct the Butler to stop waiting for new streams after the process has
		// finished. This is necessary else it will block indefinitely happily waiting for
		// new streams.
		b.StopStreamServers()
		return nil
	})

	// Reap the process. It should be finished by now, since the Butler's streams have closed.
	if err := command.Wait(); err != nil {
		switch err.(type) {
		case *exec.ExitError:
			status := err.(*exec.ExitError).Sys().(syscall.WaitStatus)
			glog.Errorln("Command exited with return code:", status.ExitStatus())
			cmd.returnCode = status.ExitStatus()

		default:
			glog.Errorln("Error while running command:", err)
			cmd.returnCode = execFailedResultCode
		}
	}
	glog.V(0).Infoln("Process completed with result code:", cmd.returnCode)

	// Reap our return code and return it.
	return nil
}

// Builds the subprocess environment.
func (cmd *runCommandRun) updateEnvironment() error {
	sid := cmd.conf.GetSessionName()

	// Set session ID
	os.Setenv(EnvSessionName, sid.String())

	// Set stream server path (if applicable)
	if cmd.StreamServerPath != "" {
		value, err := cmd.getStreamServerEnv()
		if err != nil {
			return err
		}

		os.Setenv(EnvStreamServerPath, value)
	}

	return nil
}

// Creates and executes a Butler stream attached to a file descriptor. This method blocks until the stream
// is finished.
func addPipeStream(rc io.ReadCloser, c *stream.Config, b *butler.Butler) error {
	proc, err := processor.GetForMIMEType(c.ContentType)
	if err != nil {
		return err
	}
	stream := stream.NewStream(rc, c, proc)

	// Run the stream
	if err := b.AddStream(stream); err != nil {
		return err
	}
	stream = nil // Don't close it here.
	return nil
}
