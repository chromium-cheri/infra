// Copyright 2020 The Chromium Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"github.com/maruel/subcommands"
)

type experimentRun struct {
	subcommands.CommandRunBase
	monorailIssue   int64
	monorailProject string
	configuration   string
	repository      string
	baseCommit      string
	basePatch       int64
	basePatchSet    int64
	expCommit       string
	expPatch        int64
	expPatchSet     int64
}

var experimentCmd = &subcommands.Command{
	UsageLine: "experiment <subcommand>",
	ShortDesc: "starts an a/b experiment between a reference and experimental build",
	LongDesc:  "Starts an A/B experiment between two builds, generating output results.",
	CommandRun: func() subcommands.CommandRun {
		e := &experimentRun{}
		e.Init()
		return e
	},
}

type experimentApp struct {
	pinpointApp
}

func (e experimentApp) GetName() string {
	return e.pinpointApp.GetName() + " experiment"
}

func (e experimentApp) GetCommands() []*subcommands.Command {
	return []*subcommands.Command{
		experimentTelemetryCmd,
		subcommands.CmdHelp,
	}
}

func (e *experimentRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	return subcommands.Run(experimentApp{*a.(*pinpointApp)}, args)
}

func (e *experimentRun) Init() {
	e.Flags.StringVar(&e.monorailProject, "monorail-project", "chromium", "the Monorail project where the issue is located (optional)")
	e.Flags.Int64Var(&e.monorailIssue, "monorail-issue", -1, "the monorail issue ID to associate the job against (-1 indicates no issue id)")
	e.Flags.StringVar(&e.configuration, "configuration", "", "configuration name supported by Pinpoint (AKA bot)")
	e.Flags.StringVar(&e.repository, "repository", "chromium", "the repository to build/run the Pinpoint job against")
	e.Flags.StringVar(&e.baseCommit, "base-commit", "HEAD", "a git commit hash (symbolic like HEAD, short-form, or long-form) for the base build")
	e.Flags.Int64Var(&e.basePatch, "base-patch", -1, "a Gerrit change ID (optional)")
	e.Flags.Int64Var(&e.expPatchSet, "base-patch-set", 0, "a Gerrit patchset number")
	e.Flags.StringVar(&e.expCommit, "exp-commit", "HEAD", "a git commit hash (symbolic like HEAD, short-form, or long-form) for the experiment build")
	e.Flags.Int64Var(&e.expPatch, "exp-patch", -1, "a Gerrit change ID")
	e.Flags.Int64Var(&e.expPatchSet, "exp-patch-set", 0, "a Gerrit patchset number")
}
