// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package configparser implements logic to handle SuiteScheduler configuration files.
package configparser

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"infra/cros/cmd/suite_scheduler/common"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
)

var (
	stderr = log.New(os.Stderr, "", log.Lshortfile)
	stdout = log.New(os.Stdout, "", log.Lshortfile)
)

type CLIConfigList = map[time.Time]ConfigList

// configParserCommand is the struct which represents the configParser Subcommand.
type configParserCommand struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags

	searchAllConfigs     bool
	commandExecutionTime time.Time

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
	outputPath         string
	configCFGInputPath string
	labCFGInputPath    string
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
		common.DefaultHoursAhead, "Number of hours ahead of the current time"+
			" to fetch configs. Format should be in <number>h, any time "+
			"less than an hour will be truncated. E.g. 3h30m will be "+
			"seen as 3h.")

	// Bottom Level Filters

	// Hardware Specific filters
	c.Flags.StringVar(&c.board, "board", common.DefaultString, "Search for configs which target the provided board only")
	c.Flags.StringVar(&c.model, "model", common.DefaultString, "Search for configs which target the provided model only. Board also required when using this argument.")
	c.Flags.StringVar(&c.variant, "variant", common.DefaultString,
		("Providing this field will return all NEW_BUILD configs which" +
			" target this build image. A build target is in the form of " + "board(-<variant>)."))
	//  Timed Event time range filters
	c.Flags.Int64Var(&c.day, "day", common.DefaultInt64, "Filter out Timed Events results for a the given day. A Timed Event filter must be provided.")
	c.Flags.Int64Var(&c.hour, "hour", common.DefaultInt64, "Filter out Timed Events results for a the given hour. A Timed Event filter and day must be provided.")
	//  Name Specific searching
	c.Flags.StringVar(&c.configName, "config-name", common.DefaultString, "Receive information for the specific given config.")
	c.Flags.StringVar(&c.contains, "contains", common.DefaultString, "Search for configs who's name contains the given text.")

	//  Env flags

	//  I/O flags
	c.Flags.StringVar(&c.outputPath, "output-path", common.DefaultString, "If provided then search JSON results will be written to the given path. if the file does not exist then it will be created.")
	c.Flags.StringVar(&c.configCFGInputPath, "config-input-path", common.DefaultString, "Provide if a local version of the config .cfg is planned on being used. If omitted, the program will fetch the ToT config .cfg from gerrit.")
	c.Flags.StringVar(&c.labCFGInputPath, "lab-input-path", common.DefaultString, "Provide if a local version of the lab .cfg is planned on being used. If omitted, the program will fetch the ToT lab .cfg from gerrit.")
	//  Optional flags
	c.Flags.Int64Var(&c.startTime, "start-time", common.DefaultInt64,
		"[UNIX TIME] If defined, this will set the start time for the -hours-ahead query.")

	// Format flags

	c.Flags.BoolVar(&c.asCtpRequest, "ctp-request", false, "Configs will be returned as the CTP Requests they would generate.")
	c.Flags.BoolVar(&c.nameOnly, "name-only", false, "Only the name of the config will be returned.")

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
			"The flags -output-path, -config-input-path, -lab-input-path, -ctp-request, and -name-only can be used with any command."),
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

	// If the user did not select a top-level filter then we will assume that
	// they are trying to search from the set of all configs.
	c.searchAllConfigs = !(c.newBuild || c.daily || c.weekly || c.fortnightly || (c.nextNHours != common.DefaultHoursAhead))

	// Only one top-level filter flag can be given for any CLI invocation.
	if !isSingularTopLevelFilter([]bool{c.newBuild, c.daily, c.weekly, c.fortnightly, c.nextNHours != common.DefaultHoursAhead}) {
		return fmt.Errorf("only one type of top-level filter can be provided")
	}

	// GENERAL RULES

	if c.day != common.DefaultInt64 && (c.day > 13 || c.day < 0) {
		return fmt.Errorf("-day can only be within [0,6] for weekly and [0,13] for fortnightly")
	}

	if c.hour != common.DefaultInt64 && (c.hour > 23 || c.hour < 0) {
		return fmt.Errorf("-hour can only be within [0,23]")
	}

	// Model must be provided with an accompanying board. There is no strict
	// rule which states that two boards may not share a common model name so
	// this check eliminates and confusion should this lab configuration exist.
	if c.model != common.DefaultString && c.board == common.DefaultString {
		return fmt.Errorf("model cannot be provided without a board value")
	}

	// NOTE: This is a bit of strict search criteria but since many boards share
	// the same variant type (E.g. -kernelnext) I(juahurta) felt that it was
	// more intuitive to require a board. If this is removed then the
	// application will get the feature of being able to search for all configs
	// that use V variant.
	if c.variant != common.DefaultString && c.board == common.DefaultString {
		return fmt.Errorf("variant cannot be provided without an accompanying board")
	}

	if c.startTime != common.DefaultInt64 {
		if c.startTime <= 0 {
			return fmt.Errorf("-start-time cannot be set to, or before, the epoch")
		}

		if c.nextNHours == common.DefaultHoursAhead || c.daily || c.weekly || c.fortnightly || c.searchAllConfigs {
			return fmt.Errorf("-start-time can only be used with -hours-ahead")
		}
	}

	// CTP request changes the format and thus this rule eliminates a large
	// amount of proto transformation that would otherwise be thrown away.
	if c.asCtpRequest && c.nameOnly {
		return fmt.Errorf("-ctp-request and -name-only cannot be provided together")
	}

	if c.nextNHours != common.DefaultHoursAhead {
		if c.nextNHours < 0 {
			return fmt.Errorf("hours ahead cannot be set to a negative value")
		}

		if c.day != common.DefaultInt64 || c.hour != common.DefaultInt64 {
			return fmt.Errorf("-day or -hour cannot be used with -hours-ahead")
		}
	}

	// Rules specific to respective top-level filters.
	if c.newBuild {
		if c.day != common.DefaultInt64 || c.hour != common.DefaultInt64 {
			return fmt.Errorf("-day nor -hour can be provided when searching for NEW_BUILD configs")
		}
	} else if c.daily {
		if c.day != common.DefaultInt64 && c.daily {
			return fmt.Errorf("The day flag cannot be used when searching for daily configs")
		}
	} else if c.searchAllConfigs {
		if c.day != common.DefaultInt64 || c.hour != common.DefaultInt64 {
			return fmt.Errorf("if searching through all configs, day and hour cannot be passed in as daily, weekly, and fortnightly have different time parameters.")
		}
	}

	return nil
}

// fetchLabConfigs fetches and ingests the lab configs. It will
// determine where to read the configs from based on the user provided flags.
func fetchLabConfigs(path string) (*LabConfigs, error) {
	var err error
	labConfigs := &LabConfigs{}
	labBytes := []byte{}

	// If a file path was passed in for the Lab then parse that file. If not
	// then fetch the LabConfig from the ToT .cfg and ingest it in memory.
	if path != common.DefaultString {
		labBytes, err = common.ReadLocalFile(path)
		if err != nil {
			return nil, err
		}
	} else {
		labBytes, err = common.FetchFileFromURL(common.LabCfgURL)
		if err != nil {
			return nil, err
		}
	}

	labProto, err := BytesToLabProto(labBytes)
	if err != nil {
		return nil, err
	}

	labConfigs = IngestLabConfigs(labProto)

	return labConfigs, nil
}

// fetchSchedulerConfigs fetches and ingests the SuiteScheduler configs. It will
// determine where to read the configs from based on the user provided flags.
func fetchSchedulerConfigs(path string, labConfigs *LabConfigs) (*SuiteSchedulerConfigs, error) {
	var err error
	schedulerConfigs := &SuiteSchedulerConfigs{}
	schedulerBytes := []byte{}

	// If a file path was passed in for the ScheduleConfigs then parse that file. If not
	// then fetch the SuiteSchedulerConfigs from the ToT .cfg and ingest it in memory.
	if path != common.DefaultString {
		schedulerBytes, err = common.ReadLocalFile(path)
		if err != nil {
			return nil, err
		}

	} else {
		schedulerBytes, err = common.FetchFileFromURL(common.SuiteSchedulerCfgURL)
		if err != nil {
			return nil, err
		}
	}

	scheduleProto, err := BytesToSchedulerProto(schedulerBytes)
	if err != nil {
		return nil, err
	}

	schedulerConfigs, err = IngestSuSchConfigs(scheduleProto.Configs, labConfigs)
	if err != nil {
		return nil, err
	}

	return schedulerConfigs, nil
}

func fetchConfigs(labPath, scheduleConfigsPath string) (*LabConfigs, *SuiteSchedulerConfigs, error) {
	labConfigs, err := fetchLabConfigs(labPath)
	if err != nil {
		return nil, nil, err
	}

	schedulerConfigs, err := fetchSchedulerConfigs(scheduleConfigsPath, labConfigs)
	if err != nil {
		return nil, nil, err
	}

	return labConfigs, schedulerConfigs, nil
}

func (c *configParserCommand) sieveViaTopLevelFilter(configs *SuiteSchedulerConfigs) (CLIConfigList, error) {
	filteredConfigs := CLIConfigList{}
	if c.newBuild {
		filteredConfigs[c.commandExecutionTime] = configs.FetchAllNewBuildConfigs()
	} else if c.daily {
		filteredConfigs[c.commandExecutionTime] = configs.FetchAllDailyConfigs()
	} else if c.weekly {
		filteredConfigs[c.commandExecutionTime] = configs.FetchAllWeeklyConfigs()
	} else if c.fortnightly {
		filteredConfigs[c.commandExecutionTime] = configs.FetchAllFortnightlyConfigs()
	} else if c.searchAllConfigs {
		filteredConfigs[c.commandExecutionTime] = configs.FetchAllConfigs()
	} else if c.nextNHours != common.DefaultHoursAhead {

		weeklyDay, weeklyHour := TimeToSuSchTime(c.commandExecutionTime, false)
		fnDay, fnHour := TimeToSuSchTime(c.commandExecutionTime, false)
		fmt.Printf("Looking ahead %d hours from a start time of %s. SuSch time: weekly (day:hour) %d:%d Fortnightly (day:hour) %d:%d", int(c.nextNHours.Hours()), c.commandExecutionTime, weeklyDay, weeklyHour, fnDay, fnHour)

		// Daily
		// NOTE: This will include duplicate tasks if the a hours ahead value is
		// greater than 23 hours.
		hoursList, err := configs.FetchNextNHoursDailyConfigs(c.commandExecutionTime, int64(c.nextNHours.Hours()))
		if err != nil {
			return nil, err
		}
		for key, list := range hoursList {
			filteredConfigs[key] = list
		}

		// Weekly
		// NOTE: This will include duplicate tasks if the a hours ahead value is
		// greater than 7 days (168 hours).
		weeklyList, err := configs.FetchNextNHoursWeeklyConfigs(c.commandExecutionTime, int64(c.nextNHours.Hours()))
		if err != nil {
			return nil, err
		}
		for key, list := range weeklyList {
			if _, ok := filteredConfigs[key]; !ok {
				filteredConfigs[key] = ConfigList{}
			}
			filteredConfigs[key] = list
		}

		// Fortnightly
		// NOTE: This will include duplicate tasks if the a hours ahead value is
		// greater than 14 days (336 hours).
		fortnightlyList, err := configs.FetchNextNHoursFortnightlyConfigs(c.commandExecutionTime, int64(c.nextNHours.Hours()))
		if err != nil {
			return nil, err
		}
		for key, list := range fortnightlyList {
			if _, ok := filteredConfigs[key]; !ok {
				filteredConfigs[key] = ConfigList{}
			}
			filteredConfigs[key] = list
		}

	} else {
		// We shouldn't get here because validate() should cover this case but,
		// we'll add it as a safety check.
		return nil, fmt.Errorf("The CLI encountered an unexpected set of instructions")
	}

	return filteredConfigs, nil
}

func (c *configParserCommand) sieveViaBottomLevelFilters(configs CLIConfigList, lab LabConfigs, suiteIndex *SuiteSchedulerConfigs) (CLIConfigList, error) {
	bottomLevelFilteredConfigs := CLIConfigList{}

	// Check if the filter is not default. If it is not then check it's status against
	// the filter. If it fails then remove it. Otherwise add it to a new further-filtered array.
	for datetimeKey, list := range configs {
		tempList := ConfigList{}
		for _, config := range list {
			// This bool will continually be updated throughout the loop to
			// determine if we should add the config to the further-filtered list.
			shouldAddConfig := true

			// If this is being searched, then it supersedes all other filters
			if c.configName != common.DefaultString {
				if c.configName == config.Name {
					bottomLevelFilteredConfigs[datetimeKey] = ConfigList{config}
					return bottomLevelFilteredConfigs, nil
				} else {
					continue
				}
			}

			if c.contains != common.DefaultString {
				shouldAddConfig = shouldAddConfig && strings.Contains(config.Name, c.contains)
			}

			if c.day != common.DefaultInt64 {
				if !common.IsTimedEvent(config) {
					return nil, fmt.Errorf("NEW_BUILD config %s was scanned when only timed event configs were requested\n", config.Name)
				} else {
					shouldAddConfig = shouldAddConfig && (c.day == int64(config.LaunchCriteria.Day))
				}

			}

			if c.hour != common.DefaultInt64 {
				if !common.IsTimedEvent(config) {
					return nil, fmt.Errorf("NEW_BUILD config %s was scanned when only timed event configs were requested\n", config.Name)
				} else {
					shouldAddConfig = shouldAddConfig && (c.hour == int64(config.LaunchCriteria.Hour))
				}
			}

			// Fetch the cached TargetOptions for the current config. If they do not
			// exist, an error has occurred during ingestion and the run should be terminated.
			targetOptions, err := suiteIndex.FetchConfigTargetOptions(config.Name)
			if err != nil {
				return nil, err
			}

			var target *TargetOption
			ok := false

			if c.board != common.DefaultString {
				target, ok = targetOptions[Board(c.board)]
				shouldAddConfig = shouldAddConfig && ok
			}

			if c.model != common.DefaultString && ok {
				shouldAddConfig = shouldAddConfig && common.HasString(c.model, target.Models)
			}

			if c.variant != common.DefaultString && ok {
				shouldAddConfig = shouldAddConfig && common.HasString(c.variant, target.Variants)
			}

			if shouldAddConfig {
				tempList = append(tempList, config)
			}
		}

		if len(tempList) != 0 {
			bottomLevelFilteredConfigs[datetimeKey] = tempList
		}

	}

	return bottomLevelFilteredConfigs, nil
}

func (c *configParserCommand) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	// Validate that flags passed in are according to spec.
	if err := c.validate(); err != nil {
		stderr.Println(err)
		return 1
	}

	if c.startTime != common.DefaultInt64 {
		c.commandExecutionTime = time.Unix(c.startTime, 0)
	} else {
		// NOTE: This assumes that SuSuch is ran in UTC. If this needs to be
		// transferred to PST we will perform that action here. Using UTC
		// everywhere is a much cleaner system overall though.
		c.commandExecutionTime = time.Now().UTC().Truncate(time.Hour)
	}

	// Fetch and ingest the configurations.
	labConfigs, schedulerConfigs, err := fetchConfigs(c.labCFGInputPath, c.configCFGInputPath)
	if err != nil {
		stderr.Println(err)
		return 1
	}

	// Retrieve the list of configs according to the top-level filter.
	filteredConfigs, err := c.sieveViaTopLevelFilter(schedulerConfigs)
	if err != nil {
		stderr.Println(err)
		return 1
	}

	// Filter out configs which don't match the bottom level filters.
	filteredConfigs, err = c.sieveViaBottomLevelFilters(filteredConfigs, *labConfigs, schedulerConfigs)
	if err != nil {
		stderr.Println(err)
		return 1
	}

	// TODO: Clean up
	var output []byte
	if c.nameOnly {
		outputList := map[time.Time][]string{}
		for datetimeKey, configList := range filteredConfigs {
			outputList[datetimeKey] = []string{}
			for _, config := range configList {
				outputList[datetimeKey] = append(outputList[datetimeKey], config.Name)
			}
		}

		output, err = json.MarshalIndent(outputList, "", "    ")
		if err != nil {
			stderr.Println(err)
			return 1
		}
	} else if c.asCtpRequest {
		// TODO
		output = []byte("implement")
	} else {
		output, err = json.MarshalIndent(filteredConfigs, "", "    ")
		if err != nil {
			stderr.Println(err)
			return 1
		}
	}

	// TODO: Clean up
	// return results. If a destination file is given then write the json text
	// to that file. Otherwise print the results to stdout.
	if c.outputPath != common.DefaultString {
		err = common.WriteToFile(c.outputPath, output)
		if err != nil {
			stderr.Println(err)
			return 1
		}
	} else {
		fmt.Println(string(output))
	}

	return 0
}
