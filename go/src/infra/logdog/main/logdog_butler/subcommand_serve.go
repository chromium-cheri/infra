// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"github.com/golang/glog"
	"github.com/maruel/subcommands"
	"infra/logdog/core/butler"
)

type serveCommandRun struct {
	subcommands.CommandRunBase
	c *BaseConfig

	Path string
}

func NewSubcommandServe(c *BaseConfig) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "serve",
		ShortDesc: "Instantiates a stream server.",
		LongDesc:  "Instantiates a stream server, accepting connections and forwarding them to output.",
		CommandRun: func() subcommands.CommandRun {
			cmd := new(serveCommandRun)

			c.AddToFlagSet(&cmd.Flags)
			addDefaultStreamServerFlag(&cmd.Flags, &cmd.Path, "")
			return cmd
		},
	}
}

func (cmd *serveCommandRun) Run(a subcommands.Application, args []string) int {
	app := a.(*ButlerApplication)

	if cmd.Path == "" {
		glog.Fatalln("Missing required named pipe path flag (-npipe-path)")
	}
	streamServer := createStreamServer(cmd.Path)

	if err := streamServer.Connect(); err != nil {
		glog.Fatalln("Failed to connect to stream server:", err)
	}

	app.Main(func(b *butler.Butler) error {
		b.AddStreamServer(streamServer)
		return nil
	})

	return 0
}
