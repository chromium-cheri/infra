// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"context"
	"fmt"
	"os"
	"path"

	testplancli "infra/cros/internal/testplan/cli"

	"cloud.google.com/go/bigquery"
	"github.com/golang/protobuf/proto"
	"github.com/maruel/subcommands"

	"go.chromium.org/chromiumos/config/go/test/plan"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/api/gerrit"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/logging/gologger"
	"go.chromium.org/luci/hardcoded/chromeinfra"
)

var logCfg = gologger.LoggerConfig{
	Out: os.Stderr,
}

// baseTestPlanRun embeds subcommands.CommandRunBase and implements flags shared
// across commands, such as logging and auth flags. It should be embedded in
// another struct that implements Run() for a specific command. baseTestPlanRun
// implements cli.ContextModificator, to set the log level based on flags.
type baseTestPlanRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	logLevel  logging.Level
}

// addSharedFlags adds shared auth and logging flags.
func (r *baseTestPlanRun) addSharedFlags(authOpts auth.Options) {
	r.authFlags = authcli.Flags{}
	r.authFlags.Register(r.GetFlags(), authOpts)

	r.logLevel = logging.Info
	r.Flags.Var(&r.logLevel, "loglevel", text.Doc(`
	Log level, valid options are "debug", "info", "warning", "error". Default is "info".
	`))
}

// ModifyContext returns a new Context with the log level set in the flags.
func (r *baseTestPlanRun) ModifyContext(ctx context.Context) context.Context {
	return logging.SetLevel(ctx, r.logLevel)
}

func app(authOpts auth.Options) *cli.Application {
	return &cli.Application{
		Name:    "test_plan",
		Title:   "A tool to work with SourceTestPlan protos in DIR_METADATA files.",
		Context: logCfg.Use,
		Commands: []*subcommands.Command{
			subcommands.CmdHelp,

			subcommands.Section("Test Planning"),
			testplancli.CmdGenerate,
			testplancli.CmdGetTestable,
			testplancli.CmdRelevantPlans(authOpts),
			testplancli.CmdValidate(authOpts),
			testplancli.CmdMigrationStatus(authOpts),

			subcommands.Section("Authentication"),
			authcli.SubcommandInfo(authOpts, "auth-info", false),
			authcli.SubcommandLogin(authOpts, "auth-login", false),
			authcli.SubcommandLogout(authOpts, "auth-logout", false),

			subcommands.Section("BigQuery Updates (Advanced, Internal use only)"),
			testplancli.CmdChromeosDirmdUpdateRun(authOpts),
			testplancli.CmdChromeosCoverageRulesUpdateRun(authOpts),
		},
	}
}

// writePlans writes each of plans to a textproto file. The first plan is in a
// file named "relevant_plan_1.textpb", the second is in
// "relevant_plan_2.textpb", etc.
//
// TODO(b/182898188): Consider making a message to hold multiple SourceTestPlans
// instead of writing multiple files.
func writePlans(ctx context.Context, plans []*plan.SourceTestPlan, outPath string) error {
	logging.Infof(ctx, "writing output to %s", outPath)

	err := os.MkdirAll(outPath, os.ModePerm)
	if err != nil {
		return err
	}

	for i, plan := range plans {
		outFile, err := os.Create(path.Join(outPath, fmt.Sprintf("relevant_plan_%d.textpb", i)))
		if err != nil {
			return err
		}
		defer outFile.Close()

		err = proto.MarshalText(outFile, plan)
		if err != nil {
			return err
		}
	}

	return nil
}

func main() {
	opts := chromeinfra.DefaultAuthOptions()
	opts.PopulateDefaults()
	opts.Scopes = append(opts.Scopes, gerrit.OAuthScope, bigquery.Scope)
	os.Exit(subcommands.Run(app(opts), nil))
}
