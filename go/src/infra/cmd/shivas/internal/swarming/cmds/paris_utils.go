// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"context"
	"fmt"
	"io"

	"github.com/google/uuid"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/errors"

	"infra/cmd/shivas/site"
	"infra/cmd/shivas/utils"
	"infra/libs/skylab/buildbucket"
	"infra/libs/skylab/worker"
	"infra/libs/swarming"
)

// launchSessionParams are the parameters needed to launch a
// task and group it together with a session.
type launchSessionParams struct {
	stdout         io.Writer
	stderr         io.Writer
	taskName       string
	useParis       bool
	onlyVerify     bool
	expirationMins int
	env            site.Environment
	authConf       authcli.Flags
	units          []string
}

// launchSession launches a group of related tasks.
func launchSession(ctx context.Context, p launchSessionParams) error {
	creator, err := swarming.NewTaskCreator(ctx, &p.authConf, p.env.SwarmingService)
	if err != nil {
		return errors.Annotate(err, "launch session: eagerly instantiating swarming client").Err()
	}

	creator.LogdogService = p.env.LogdogService
	successMap := make(map[string]*swarming.TaskInfo)
	errorMap := make(map[string]error)
	var bc buildbucket.Client
	var sessionTag string
	if p.useParis {
		var err error
		fmt.Fprintf(p.stderr, "Using PARIS flow for %q\n", p.taskName)
		bc, err = buildbucket.NewClient(ctx, p.authConf, site.DefaultPRPCOptions, "chromeos", "labpack", "labpack")
		if err != nil {
			return errors.Annotate(err, "launch session").Err()
		}
		sessionTag = fmt.Sprintf("admin-session:%s", uuid.New().String())
	}

	for _, host := range p.units {
		creator.GenerateLogdogTaskCode()

		cmd := &worker.Command{TaskName: p.taskName}
		cmd.LogDogAnnotationURL = creator.LogdogURL()
		var taskInfo *swarming.TaskInfo
		var err error
		if p.useParis {
			fmt.Fprintf(p.stderr, "Using PARIS for %q\n", host)
			taskInfo, err = scheduleRepairBuilder(ctx, bc, p.env, host, !p.onlyVerify, sessionTag)
		} else {
			if p.onlyVerify {
				taskInfo, err = creator.VerifyTask(ctx, p.env.SwarmingServiceAccount, host, p.expirationMins*60, cmd.Args(), cmd.LogDogAnnotationURL)
			} else {
				taskInfo, err = creator.LegacyRepairTask(ctx, p.env.SwarmingServiceAccount, host, p.expirationMins*60, cmd.Args(), cmd.LogDogAnnotationURL)
			}
		}
		if err != nil {
			errorMap[host] = err
		} else {
			successMap[host] = taskInfo
		}
	}

	if p.useParis {
		utils.PrintTasksBatchLink(p.stdout, p.env.SwarmingService, sessionTag)
	} else {
		creator.PrintResults(p.stdout, successMap, errorMap)
	}
	return nil
}
