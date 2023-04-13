// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package actions

import (
	"infra/libs/cipkg/actions/internal"
	"os/exec"
	"strings"

	"go.chromium.org/luci/common/system/environ"

	"mvdan.cc/sh/v3/shell"
)

// Command is the action of executing an external command.
// If FixedOutput is set, the output is expected to be same if FixedOutput is
// unchanged regardless of the command change.
type Command struct {
	Args       []string
	Env        environ.Env
	ExpandArgs bool

	Platform Platform
	Inputs   []string

	FixedOutput string
}

func (c *Command) GetInputs() []string { return c.Inputs }
func (c *Command) toDerivation() Derivation {
	return newDerivation(&internal.Derivation{
		Action: &internal.Derivation_Command{
			Command: &internal.CommandAction{
				Platform:    c.Platform.String(),
				Args:        c.Args,
				Env:         c.Env.Sorted(),
				ExpandArgs:  c.ExpandArgs,
				FixedOutput: c.FixedOutput,
			},
		},
		Inputs: c.Inputs,
	})
}

func executeCommand(ctx *ExecutionContext, raw *internal.CommandAction) (err error) {
	cmd := exec.CommandContext(ctx, raw.Args[0], raw.Args[1:]...)
	cmd.Path = raw.Args[0]
	cmd.Dir = ctx.WorkingDir
	cmd.Stdin = ctx.Stdin
	cmd.Stdout = ctx.Stdout
	cmd.Stderr = ctx.Stderr
	cmd.Env = append([]string{
		"out=" + ctx.OutputDir,
	}, raw.Env...)

	if raw.ExpandArgs {
		envs := environ.New(cmd.Env)
		for i, a := range cmd.Args {
			if cmd.Args[i], err = shell.Expand(a, envs.Get); err != nil {
				return
			}
		}
	}

	return cmd.Run()
}

// Platform defines the environment outside the build system, which can't be
// identified in the environment variables or commands, but will affect the
// outputs. Platform must includes operationg system and architecture, but
// also support any attributes that may affect the results (e.g. glibcABI).
type Platform struct {
	// (ab)use the Env implementation since it's almost same as the key-value
	// platform attributes.
	attributes environ.Env
}

func NewPlatform() Platform {
	return Platform{attributes: environ.New(nil)}
}

// Get(...) will return the value of the attribute
func (p Platform) Get(key string) string {
	return p.attributes.Get(key)
}

// Set(...) will set the attribute.
func (p Platform) Set(key, val string) {
	if strings.Contains(key, ",") || strings.Contains(val, ",") {
		panic("comma is not allowd in the platform attributes")
	}
	p.attributes.Set(key, val)
}

func (p Platform) OS() string {
	return p.attributes.Get("os")
}

func (p Platform) Arch() string {
	return p.attributes.Get("arch")
}

func (p Platform) String() string {
	attrs := p.attributes.Sorted()
	return strings.Join(attrs, ",")
}
