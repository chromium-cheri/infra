// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package run

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"infra/cmd/crosfleet/internal/buildbucket"
	"infra/cmd/crosfleet/internal/common"
	"infra/cmd/crosfleet/internal/site"
	"infra/cmd/crosfleet/internal/ufs"
	"infra/cmdsupport/cmdlib"

	"github.com/maruel/subcommands"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
)

// suiteCmdName is the name of the `crosfleet run suite` command.
const suiteCmdName = "suite"

var suite = &subcommands.Command{
	UsageLine: fmt.Sprintf("%s [FLAGS...] SUITE_NAME", suiteCmdName),
	ShortDesc: "runs a test suite",
	LongDesc: `Launches a suite task with the given suite name.

You must supply -board and -pool.

This command does not wait for the task to start running.

This command's behavior is subject to change without notice.
Do not build automation around this subcommand.`,
	CommandRun: func() subcommands.CommandRun {
		c := &suiteRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.printer.Register(&c.Flags)
		c.Flags.BoolVar(&c.allowDupes, "allow-duplicates", false,
			"If false (default), will not schedule builds for which an equivalent build is already pending/running.")
		c.testCommonFlags.register(&c.Flags, suiteCmdName)
		return c
	},
}

type suiteRun struct {
	subcommands.CommandRunBase
	testCommonFlags
	authFlags  authcli.Flags
	envFlags   common.EnvFlags
	printer    common.CLIPrinter
	allowDupes bool
}

func (c *suiteRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	bbService := c.envFlags.Env().BuildbucketService

	ctpBuilder := c.getCTPBuilder(c.envFlags.Env())
	ctpBBClient, err := buildbucket.NewClient(ctx, ctpBuilder, bbService, c.authFlags)
	if err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}

	ufsClient, err := ufs.NewUFSClient(ctx, c.envFlags.Env().UFSService, &c.authFlags)
	if err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}

	if err := c.innerRun(a, args, ctx, ctpBBClient, ufsClient); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *suiteRun) innerRun(a subcommands.Application, args []string, ctx context.Context, ctpBBClient buildbucket.Client, ufsClient ufs.Client) error {
	bbService := c.envFlags.Env().BuildbucketService
	if err := c.validateAndAutocompleteFlags(ctx, &c.Flags, args, suiteCmdName, bbService, c.authFlags, c.printer); err != nil {
		return err
	}

	fleetValidationResults, err := c.verifyFleetTestsPolicy(ctx, ufsClient, suiteCmdName, args, true)
	if err != nil {
		return err
	}
	if err = checkAndPrintFleetValidationErrors(*fleetValidationResults, c.printer, suiteCmdName); err != nil {
		return err
	}
	if fleetValidationResults.testValidationErrors != nil {
		c.models = fleetValidationResults.validModels
		args = fleetValidationResults.validTests
	}

	if !c.allowDupes {
		hasModels, filteredModels, err := c.dedupeRequests(ctx, ctpBBClient, args, c.models)
		if err != nil {
			return err
		}
		if !hasModels {
			return nil
		}
		c.models = filteredModels
	}

	testLauncher := ctpRunLauncher{
		mainArgsTag: testOrSuiteNamesTag(args),
		printer:     c.printer,
		cmdName:     suiteCmdName,
		bbClient:    ctpBBClient,
		testPlan:    testPlanForSuites(args),
		cliFlags:    &c.testCommonFlags,
	}
	return testLauncher.launchAndOutputTests(ctx)
}

// testPlanForSuites constructs a Test Platform test plan for the given tests.
func testPlanForSuites(suiteNames []string) *test_platform.Request_TestPlan {
	testPlan := test_platform.Request_TestPlan{}
	for _, suiteName := range suiteNames {
		suiteRequest := &test_platform.Request_Suite{Name: suiteName}
		testPlan.Suite = append(testPlan.Suite, suiteRequest)
	}
	return &testPlan
}

// dedupeRequests filters out the models for which an unfinished CTP request already exists,
// returning:
// * the models to schedule for.
// * whether or not there are any runs to schedule.
// * optional error
func (c *suiteRun) dedupeRequests(ctx context.Context, bbClient buildbucket.Client, args []string, models []string) (bool, []string, error) {
	mainArgsTag := testOrSuiteNamesTag(args)
	searchTags := c.testCommonFlags.buildTagsForCTPBuilds(suiteCmdName, mainArgsTag)
	searchTags["label-suite"] = mainArgsTag
	searchTags["label-image"] = c.testCommonFlags.image

	searchModels := models
	if len(searchModels) == 0 {
		searchModels = []string{""}
	}
	filteredModels := []string{}
	for _, model := range searchModels {
		if len(model) != 0 {
			searchTags["label-model"] = model
		}
		incompleteBuilds, err := bbClient.GetIncompleteBuildsWithTags(ctx, searchTags)
		if err != nil {
			return false, nil, err
		}
		if len(incompleteBuilds) != 0 {
			runningBuilds := make([]string, len(incompleteBuilds))
			for i, build := range incompleteBuilds {
				runningBuilds[i] = strconv.FormatInt(build.Id, 10)
			}
			modelText := ""
			if model != "" {
				modelText = fmt.Sprintf(" for model \"%s\"", model)
			}
			fmt.Fprintf(os.Stdout, "Found existing run(s) %s%s, won't run a new one.\n",
				strings.Join(runningBuilds, ","), modelText)
			continue
		}
		filteredModels = append(filteredModels, model)
	}
	if len(models) == 0 {
		return len(filteredModels) != 0, []string{}, nil
	}
	return len(filteredModels) != 0, filteredModels, nil
}
