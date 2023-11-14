// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"bytes"
	"encoding/json"
	"log"
	"os"

	// NOTE: These imports are specific to how infra/infra imports packages. If
	// this project moves to a stand alone service these import will need to be
	// updated to reflect ./suite_scheduler/ as the root project directory.
	"infra/cros/cmd/suite_scheduler/common"
	"infra/cros/cmd/suite_scheduler/configparser"
	"infra/cros/cmd/suite_scheduler/ctp_request"

	"google.golang.org/protobuf/encoding/protojson"
)

var (
	flags  = log.Default().Flags() | log.Lshortfile
	stdout = log.New(os.Stdout, "", flags)
	stderr = log.New(os.Stderr, "", flags)
)

// SetUp fetches the .ini files from the SuSch repo.
func SetUp() error {
	err := common.FetchAndWriteFile(common.SuiteSchedulerCfgURL, common.SuSchCfgPath)
	if err != nil {
		return err
	}

	err = common.FetchAndWriteFile(common.SuiteSchedulerIniURL, common.SuSchIniPath)
	if err != nil {
		return err
	}

	err = common.FetchAndWriteFile(common.LabIniURL, common.LabIniPath)
	if err != nil {
		return err
	}

	err = common.FetchAndWriteFile(common.LabCfgURL, common.LabCfgPath)
	if err != nil {
		return err
	}

	err = common.FetchAndWriteFile(common.SuiteSchedulerIniURL, common.SuSchIniPath)
	if err != nil {
		return err
	}

	err = common.FetchAndWriteFile(common.LabIniURL, common.LabIniPath)
	if err != nil {
		return err
	}

	return nil
}

// innerRun wraps the business logic of the application.
func innerRun() int {
	err := SetUp()
	if err != nil {
		stderr.Println(err)
		return 1
	}

	suschCfg, err := common.ReadLocalFile(common.SuSchCfgPath)
	if err != nil {
		stderr.Println(err)
		return 1
	}

	schedulerConfigs, err := configparser.BytesToSchedulerProto(suschCfg)
	if err != nil {
		stderr.Println(err)
		return 1
	}

	stdout.Printf("# of configs: %d\n", len(schedulerConfigs.Configs))

	labCfg, err := common.ReadLocalFile(common.LabCfgPath)
	if err != nil {
		stderr.Println(err)
		return 1
	}

	labConfigs, err := configparser.BytesToLabProto(labCfg)
	if err != nil {
		stderr.Println(err)
		return 1
	}
	stdout.Printf("# of boards: %d\n", len(labConfigs.Boards))
	stdout.Printf("# of Android boards: %d\n", len(labConfigs.AndroidBoards))

	labMap := configparser.IngestLabConfigs(labConfigs)

	suSuchConfigs, err := configparser.IngestSuSchConfigs(schedulerConfigs.Configs, labMap)
	if err != nil {
		stderr.Println(err)
		return 1
	}

	configList, err := suSuchConfigs.FetchNewBuildConfigsByBuildTarget(configparser.BuildTarget("brya-kernelnext"))
	if err != nil {
		stderr.Println(err)
		return 1
	}
	stdout.Printf("# of byra-kernelnext targeting builds: %d\n", len(configList))

	configList = suSuchConfigs.FetchAllNewBuildConfigs()
	stdout.Printf("# of new build configs: %d\n", len(configList))
	configList = suSuchConfigs.FetchAllDailyConfigs()
	stdout.Printf("# of daily configs: %d\n", len(configList))
	configList = suSuchConfigs.FetchAllWeeklyConfigs()
	stdout.Printf("# of Weekly configs: %d\n", len(configList))
	configList = suSuchConfigs.FetchAllFortnightlyConfigs()
	stdout.Printf("# of Fortnightly configs: %d\n", len(configList))

	testConfig, err := suSuchConfigs.FetchConfigByName("CFTNightly")
	if err != nil {
		stderr.Println(err)
		return 1
	}

	boards, err := configparser.GetTargetOptions(testConfig, labMap)
	if err != nil {
		stderr.Println(err)
		return 1
	}

	ctpRequests := ctp_request.BuildAllCTPRequests(testConfig, boards)

	stdout.Printf("# of CTP requests generated for %s: %d", testConfig.Name, len(ctpRequests))

	if len(ctpRequests) >= 1 {
		tempConfig := ctpRequests[0]
		str, err := protojson.Marshal(tempConfig)
		if err != nil {
			stderr.Println(err)
			return 1
		}

		var printBuffer bytes.Buffer
		err = json.Indent(&printBuffer, str, "", "\t")

		stdout.Printf("Sample Request:\n%s", string(printBuffer.Bytes()))

	}
	return 0
}

func main2() {
	os.Exit(innerRun())
}
