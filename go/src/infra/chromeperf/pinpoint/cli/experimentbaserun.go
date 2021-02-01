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

package cli

import (
	"go.chromium.org/luci/common/data/text"
)

type experimentBaseRun struct {
	baseCommandRun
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

func (e *experimentBaseRun) RegisterDefaultFlags(p Param) {
	e.baseCommandRun.RegisterDefaultFlags(p)
	e.Flags.StringVar(&e.monorailProject, "monorail-project", "chromium", text.Doc(`
		Monorail project where the issue is located (optional).
		`))
	e.Flags.Int64Var(&e.monorailIssue, "monorail-issue", 0, text.Doc(`
		Monorail issue ID to associate the job against (0 indicates no issue id).
		`))
	// TODO(crbug.com/1172875): Provide a command to query the list of supported configs.
	e.Flags.StringVar(&e.configuration, "cfg", "", text.Doc(`
		Configuration name supported by Pinpoint (AKA bot).
		`))
	// TODO(crbug.com/1172875): Provide a command to query the list of supported repositories.
	e.Flags.StringVar(&e.repository, "repo", "chromium", text.Doc(`
		Repository to build/run the Pinpoint job against.`))
	e.Flags.StringVar(&e.baseCommit, "base-commit", "HEAD", text.Doc(`
		git commit hash (symbolic like HEAD, short-form, or long-form)
		for the base build.`))
	e.Flags.Int64Var(&e.basePatch, "base-patch", 0, text.Doc(`
		Gerrit change ID (optional).
		This will be applied to the base-commit.`))
	e.Flags.Int64Var(&e.expPatchSet, "base-patch-set", 0, text.Doc(`
		Gerrit patchset number.
		If set to 0, will imply the latest patchset at invocation time.`))
	e.Flags.StringVar(&e.expCommit, "exp-commit", "HEAD", text.Doc(`
		git commit hash (symbolic like HEAD, short-form, or long-form)
		for experiment build. This may be different from -base-commit.
		`))
	e.Flags.Int64Var(&e.expPatch, "exp-patch", 0, text.Doc(`
		Gerrit change ID. This is required.
		`))
	e.Flags.Int64Var(&e.expPatchSet, "exp-patch-set", 0, text.Doc(`
		Gerrit patchset number.
		If set to 0, will imply the latest patchset at invocation time.
		`))
}
