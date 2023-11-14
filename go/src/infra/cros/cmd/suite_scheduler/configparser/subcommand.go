// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package configparser implements logic to handle SuiteScheduler configuration files.
package configparser

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
)

const (
	defaultHoursAhead = -1 * time.Hour
	defaultInt64      = -1
	defaultString     = ""
)

var (
	stderr = log.New(os.Stderr, "", log.Lshortfile)
	stdout = log.New(os.Stdout, "", log.Lshortfile)
)

// configParserCommand is the struct which represents the configParser Subcommand.
type configParserCommand struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags

	searchAllConfigs bool

	/* Top Level Filters */

	newBuild    bool
	daily       bool
	weekly      bool
	fortnightly bool
	nextNHours  time.Duration

	/* Bottom Level Filters */

	/* Hardware Specific filters */
	board   string
	model   string
	variant string
	/* Timed Event time range filters */
	day  int64
	hour int64
	/* Name Specific searching */
	configName string
	contains   string

	/* Env flags */
	/* I/O flags */
	outputPath   string
	cfgInputPath string
	/* Optional flags */
	startTime int64

	/* Format Flags */
	asCtpRequest bool
	nameOnly     bool
}

// setFlags adds also CLI flags to the subcommand.
func (c *configParserCommand) setFlags() {
	//  Top Level Filters

	c.Flags.BoolVar(&c.newBuild, "new-build", false, "Fetch from NEW_BUILD triggered configs")
	c.Flags.BoolVar(&c.daily, "daily", false, "Fetch from { DAILY | NIGHTLY } triggered configs")
	c.Flags.BoolVar(&c.weekly, "weekly", false, "Fetch from WEEKLY triggered configs")
	c.Flags.BoolVar(&c.fortnightly, "fortnightly", false, "Fetch from FORTNIGHTLY triggered configs")
	c.Flags.DurationVar(&c.nextNHours, "hours-ahead",
		defaultHoursAhead, "Number of hours ahead of the current time"+
			" to fetch configs. Format should be in <number>h, any time "+
			"less than an hour will be truncated. E.g. 3h30m will be "+
			"seen as 3h.")

	// Bottom Level Filters

	// Hardware Specific filters
	c.Flags.StringVar(&c.board, "board", defaultString, "Search for configs which target the provided board only")
	c.Flags.StringVar(&c.model, "model", defaultString, "Search for configs which target the provided model only. Board also required when using this argument.")
	c.Flags.StringVar(&c.variant, "variant", defaultString,
		("Providing this field will return all NEW_BUILD configs which" +
			" target this build image. A build target is in the form of " + "board(-<variant>)."))
	//  Timed Event time range filters
	c.Flags.Int64Var(&c.day, "day", defaultInt64, "Filter out Timed Events results for a the given day. A Timed Event filter must be provided.")
	c.Flags.Int64Var(&c.hour, "hour", defaultInt64, "Filter out Timed Events results for a the given hour. A Timed Event filter and day must be provided.")
	//  Name Specific searching
	c.Flags.StringVar(&c.configName, "config-name", defaultString, "Receive information for the specific given config.")
	c.Flags.StringVar(&c.contains, "contains", defaultString, "Search for configs who's name contains the given text.")

	//  Env flags

	//  I/O flags
	c.Flags.StringVar(&c.outputPath, "output-path", defaultString, "If provided then search JSON results will be written to the given path. if the file does not exist then it will be created.")
	c.Flags.StringVar(&c.cfgInputPath, "cfg-input-path", defaultString, "Provide if a local version of the .cfg is planned on being used. If omitted, the program will fetch the ToT .cfg from gerrit.")
	//  Optional flags
	c.Flags.Int64Var(&c.startTime, "start-time", defaultInt64,
		"[UNIX TIME] If defined, this will set the start time for the -hours-ahead query.")

	// Format flags

	c.Flags.BoolVar(&c.asCtpRequest, "ctp-request", false, "Configs will be returned as the CTP Requests they would generate.")
	c.Flags.BoolVar(&c.asCtpRequest, "name-only", false, "Only the name of the config will be returned.")

}

func GetConfigParserCommand(authOpts auth.Options) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "configs <options>",
		LongDesc: ("The configs command is used to access the config parsing and searching logic available to SuiteScheduler." +
			" The accepted usages are:" +
			"\n\t- suite-scheduler configs -new-build [ -board | -model | -variant | -configName | -contains ]" +
			"\n\t- suite-scheduler configs { -daily | -weekly | -fortnightly } [ -day | -hour | -configName | -contains | -board | -model | -variant ]" +
			"\n\t- suite-scheduler configs -hours-ahead [ -start-time | -board | -model | -variant | -configName | -contains ]" +
			"\n\t- suite-scheduler configs [ -configName | -contains | -board | -model | -variant ]\n" +
			"The flags -output-path, -cfg-input-path, -ctp-request, and -name-only can be used with any command."),
		CommandRun: func() subcommands.CommandRun {
			cmd := &configParserCommand{}
			cmd.authFlags = authcli.Flags{}
			cmd.authFlags.Register(cmd.GetFlags(), authOpts)
			cmd.setFlags()
			return cmd
		},
	}
}

// isSingularTopLevelFilter takes an array of bools and ensures that only one
// is set as true.
func isSingularTopLevelFilter(bools []bool) bool {
	count := 0

	for _, b := range bools {
		if count > 1 {
			return false
		}

		if b {
			count++
		}
	}

	return true
}

// validate reads the user given flags and ensures that no improper combinations
// were given.
func (c *configParserCommand) validate() error {

	c.searchAllConfigs = !(c.newBuild || c.daily || c.weekly || c.fortnightly || (c.nextNHours != defaultHoursAhead))

	// Only one filter flag can be given for any CLI invocation.
	if !isSingularTopLevelFilter([]bool{c.newBuild, c.daily, c.weekly, c.fortnightly, c.nextNHours != defaultHoursAhead}) {
		return fmt.Errorf("only one type of top level filter can be provided")
	}

	// GENERAL RULES

	// Model must be provided with an accompanying board. There is no strict
	// rule which states that two boards may not share a common model name so
	// this check eliminates and confusion should this lab configuration exist.
	if c.model != defaultString && c.board == defaultString {
		return fmt.Errorf("model cannot be provided without a board value")
	}

	if c.variant != defaultString && c.board == defaultString {
		return fmt.Errorf("variant cannot be provided without an accompanying board")
	}

	if c.startTime != defaultInt64 {
		if c.startTime <= 0 {
			return fmt.Errorf("-start-time cannot be set to, or before, the epoch")
		}

		if c.nextNHours == defaultHoursAhead || c.daily || c.weekly || c.fortnightly || c.searchAllConfigs {
			return fmt.Errorf("-start-time can only be used with -hours-ahead")
		}
	}

	if c.asCtpRequest && c.nameOnly {
		return fmt.Errorf("-ctp-request and -name-only cannot be provided together")
	}

	if c.nextNHours != defaultHoursAhead && c.nextNHours <= 0 {
		return fmt.Errorf("hours ahead cannot be set to a negative value")
	}

	// Rules specific to respective top level filters.
	if c.newBuild {
		if c.day != defaultInt64 || c.hour != defaultInt64 {
			return fmt.Errorf("-day nor -hour can be provided when searching for NEW_BUILD configs")
		}
	} else if c.daily {
		if c.day != defaultInt64 && c.daily {
			return fmt.Errorf("The day flag cannot be used when searching for daily configs")
		}
	} else if c.searchAllConfigs {
		if c.day != defaultInt64 || c.hour != defaultInt64 {
			return fmt.Errorf("if searching through all configs, day and hour cannot be passed in as daily, weekly, and fortnightly have different time parameters.")
		}
	}

	return nil
}

func (c *configParserCommand) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	// Validate that flags passed in are according to spec.
	if err := c.validate(); err != nil {
		stderr.Println(err)
		return 1
	}

	// Ingest the `.cfg`
	// If the input path was provided use that. If not then fetch the ToT .cfg

	// Retrieve the list of configs according to the top level filter.
	configs := ConfigList{}
	if c.newBuild {
	} else if c.daily {
	} else if c.weekly {
	} else if c.fortnightly {
	} else if c.searchAllConfigs {
	} else if c.nextNHours != defaultHoursAhead {
	} else {
		// We shouldn't get here because validate should cover this case but,
		// we'll add it as a safety check.
		stdout.Println("The CLI encountered an unexpected set of instructions")
		return 1
	}

	stdout.Println(len(configs))

	// Filter out configs which don't match the bottom level filters.

	// If -name-only is provide return a list of names.
	// If -ctp-request is provided then fetch the requests for each config.

	// return results. If a destination file is given then write the json text
	// to that file. Otherwise print the results to stdout.

	return 0
}
