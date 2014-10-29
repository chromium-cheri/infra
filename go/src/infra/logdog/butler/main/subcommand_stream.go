// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"os"

	"github.com/golang/glog"
	"github.com/maruel/subcommands"
	"infra/logdog/butler"
	"infra/logdog/butler/processor"
	"infra/logdog/butler/stream"
	"infra/logdog/types"
)

type streamCommandRun struct {
	subcommands.CommandRunBase

	Name        string
	Path        string
	ContentType string
	Tee         bool
	Tags        TagVar
}

func NewSubcommandStream(c *BaseConfig) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "stream",
		ShortDesc: "Serves a single input stream.",
		LongDesc:  "Configures and transmits a single stream from the command-line.",
		CommandRun: func() subcommands.CommandRun {
			cmd := new(streamCommandRun)

			c.AddToFlagSet(&cmd.Flags)
			cmd.Flags.StringVar(&cmd.Path, "source", "-",
				"The path of the file to stream. If omitted, STDIN will be used")
			cmd.Flags.StringVar(&cmd.Name, "stream-name", "", "The name of the stream log")
			cmd.Flags.StringVar(&cmd.ContentType, "content-type", string(types.ContentTypeText),
				"The content type of the stream.")
			cmd.Flags.BoolVar(&cmd.Tee, "tee", false, "Tee the consumed output to STDOUT")
			cmd.Flags.Var(&cmd.Tags, "tags", "Add a key=value tag to STDOUT")
			return cmd
		},
	}
}

// subcommands.Run
func (cmd *streamCommandRun) Run(a subcommands.Application, args []string) int {
	app := a.(*ButlerApplication)

	defaultStreamName := cmd.Path
	var streamFile *os.File
	if cmd.Path == "-" {
		streamFile = os.Stdin
		defaultStreamName = "stdin"
	} else {
		file, err := os.Open(cmd.Path)
		if err != nil {
			glog.Fatalf("Failed to open input stream file [%s]: %v", cmd.Path, err)
		}
		streamFile = file
		defer streamFile.Close()
	}

	contentType := types.ContentType(cmd.ContentType)
	if contentType == "" {
		contentType = types.ContentTypeText
		glog.V(1).Infof("No content type specified; defaulting to [%v]", contentType)
	}

	config := stream.Config{
		Params: stream.Params{
			Name:        types.StreamName(cmd.Name),
			ContentType: contentType,
			Tags:        cmd.Tags.Tags,
		},
	}

	if config.Name == "" {
		config.Name = types.StreamName(defaultStreamName)
	}

	if cmd.Tee {
		config.Tee = stream.TeeStdout
		glog.V(1).Infof("Configured to stream/tee to STDOUT")
	}

	err := app.Main(func(b *butler.Butler) error {
		proc, err := processor.GetForMIMEType(config.ContentType)
		if err != nil {
			return err
		}
		b.AddStream(stream.NewStream(streamFile, &config, proc))
		return nil
	})
	if err != nil {
		glog.Errorf("Failed to run 'stream' subcommand: %s", err)
		return 1
	}

	return 0
}
