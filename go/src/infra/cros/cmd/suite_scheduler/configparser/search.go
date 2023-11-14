// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package configparser

import (
	"fmt"
	"infra/cros/cmd/suite_scheduler/common"
	"time"

	infrapb "go.chromium.org/chromiumos/infra/proto/go/testplans"
)

// FetchAllConfigs returns all configs.
func (s *SuiteSchedulerConfigs) FetchAllConfigs() ConfigList {
	return s.configList
}

// FetchAllConfigs returns all configs.
func (s *SuiteSchedulerConfigs) FetchConfigTargetOptions(configName string) (TargetOptions, error) {
	targetOptions, ok := s.configTargets[configName]
	if !ok {
		return nil, fmt.Errorf("Target options for config %s not found.", configName)
	}
	return targetOptions, nil
}

// FetchAllBewBuildConfigs returns all NEW_BUILD type configs.
func (s *SuiteSchedulerConfigs) FetchAllNewBuildConfigs() ConfigList {
	return s.newBuildList
}

// FetchNewBuildConfigsByBuildTarget returns all NEW_BUILD configs that are
// to be triggered by a new image of the given build target.
func (s *SuiteSchedulerConfigs) FetchNewBuildConfigsByBuildTarget(target BuildTarget) (ConfigList, error) {
	if obj, ok := s.newBuildMap[target]; ok {
		return obj, nil
	} else {
		return nil, fmt.Errorf("no NEW_BUILD configs found for build target %s", target)
	}
}

// FetchAllDailyConfigs returns all DAILY type configs.
func (s *SuiteSchedulerConfigs) FetchAllDailyConfigs() ConfigList {
	tempList := ConfigList{}

	for _, list := range s.dailyMap {
		tempList = append(tempList, list...)
	}

	return tempList
}

// FetchDailyByHour returns all DAILY configs that are to be scheduled at the
// specified hour.
func (s *SuiteSchedulerConfigs) FetchDailyByHour(hour Hour) (ConfigList, error) {
	err := isHourCompliant(hour)
	if err != nil {
		return nil, err
	}

	if obj, ok := s.dailyMap[hour]; ok {
		return obj, nil
	} else {
		return nil, fmt.Errorf("no DAILY configs found at hour %d", hour)
	}
}

// FetchAllWeeklyConfigs returns all WEEKLY type configs.
func (s *SuiteSchedulerConfigs) FetchAllWeeklyConfigs() ConfigList {
	tempList := ConfigList{}

	for _, mapobj := range s.weeklyMap {
		for _, list := range mapobj {
			tempList = append(tempList, list...)
		}
	}

	return tempList
}

// FetchWeeklyByDay returns all WEEKLY configs that are to be scheduled on the
// specified DAY.
func (s *SuiteSchedulerConfigs) FetchWeeklyByDay(day Day) (ConfigList, error) {
	err := isDayCompliant(day, false)
	if err != nil {
		return nil, err
	}

	if obj, ok := s.weeklyMap[day]; ok {
		tempList := ConfigList{}

		for _, hour := range obj {
			tempList = append(tempList, hour...)
		}

		return tempList, nil
	} else {
		return nil, fmt.Errorf("no WEEKLY configs found at Day %d", day)
	}
}

// FetchWeeklyByDayHour returns all WEEKLY configs that are to be scheduled on the
// specified DAY at the given HOUR.
func (s *SuiteSchedulerConfigs) FetchWeeklyByDayHour(day Day, hour Hour) (ConfigList, error) {
	err := isDayCompliant(day, false)
	if err != nil {
		return nil, err
	}

	if _, ok := s.weeklyMap[day]; !ok {
		return nil, fmt.Errorf("no WEEKLY configs found at Day %d", day)
	}

	if list, ok := s.weeklyMap[day][hour]; ok {
		return list, nil
	} else {
		return nil, fmt.Errorf("no WEEKLY configs found at Day:Hour %d:%d", day, hour)
	}
}

// FetchAllFortnightlyConfigs returns all FORTNIGHTLY type configs.
func (s *SuiteSchedulerConfigs) FetchAllFortnightlyConfigs() ConfigList {
	tempList := ConfigList{}

	for _, mapobj := range s.fortnightlyMap {
		for _, list := range mapobj {
			tempList = append(tempList, list...)
		}
	}

	return tempList
}

// FetchFortnightlyByDay returns all FORTNIGHTLY configs that are to be scheduled on the
// specified DAY.
func (s *SuiteSchedulerConfigs) FetchFortnightlyByDay(day Day) (ConfigList, error) {
	err := isDayCompliant(day, false)
	if err != nil {
		return nil, err
	}

	if obj, ok := s.fortnightlyMap[day]; ok {
		tempList := ConfigList{}

		for _, hour := range obj {
			tempList = append(tempList, hour...)
		}

		return tempList, nil
	} else {
		return nil, fmt.Errorf("no WEEKLY configs found at Day %d", day)
	}
}

// FetchFortnightlyByDayHour returns all FORTNIGHTLY configs that are to be scheduled on the
// specified DAY at the given HOUR.
func (s *SuiteSchedulerConfigs) FetchFortnightlyByDayHour(day Day, hour Hour) (ConfigList, error) {
	err := isDayCompliant(day, false)
	if err != nil {
		return nil, err
	}

	if _, ok := s.fortnightlyMap[day]; !ok {
		return nil, fmt.Errorf("no WEEKLY configs found at Day %d", day)
	}

	if list, ok := s.fortnightlyMap[day][hour]; ok {
		return list, nil
	} else {
		return nil, fmt.Errorf("no WEEKLY configs found at Day:Hour %d:%d", day, hour)
	}
}

// FetchConfigByName returns the config with the name provided. If it does not
// exist then an error is returned.
func (s *SuiteSchedulerConfigs) FetchConfigByName(name string) (*infrapb.SchedulerConfig, error) {
	if val, ok := s.configMap[TestPlanName(name)]; ok {
		return val, nil
	}

	return nil, fmt.Errorf("no config found with name %s", name)
}

// validateHoursAheadArgs will check that all of the arguments are within the
// specified bounds that can be worked with.
func validateHoursAheadArgs(startHour Hour, startDay Day, hoursAhead int64, isFortnightly bool) error {
	// Validate that all input values fit within the expected bounds.
	if hoursAhead < 0 {
		return fmt.Errorf("hours head must be a positive value, %d was given", hoursAhead)
	}

	if err := isHourCompliant(startHour); err != nil {
		return err
	}

	// This check allows the same function to be used by for the daily configs
	// function as long as it sends over the default int64 value stored as a
	// constant.
	if startDay != Day(common.DefaultInt64) {
		if err := isDayCompliant(startDay, isFortnightly); err != nil {
			return err
		}

	}

	return nil
}

// increaseTimeByAnHour increased the given hour by one and handles the day and
// week boundaries. We do not perform Day type validation because the user can
// omit the day return value should it not be needed.
func increaseTimeByAnHour(hour Hour, day Day, isFortnightly bool) (Hour, Day) {
	hour += 1

	// Handle the new day boundary.
	if hour > 23 {
		hour = 0
		day += 1
	}

	// Handle the new week boundary
	if isFortnightly {
		if day > 13 {

			day = 0
		}
	} else if day > 6 {
		day = 0
	}

	return hour, day
}

// FetchNextNHoursDailyConfigs returns all DAILY configs which will be triggered in
// the next N hours after the given start time.
func (s *SuiteSchedulerConfigs) FetchNextNHoursDailyConfigs(startTime time.Time, hoursAhead int64) (CLIConfigList, error) {

	_, startHour := TimeToSuSchTime(startTime, false)

	// Validate that all input values fit within the expected bounds.
	if err := validateHoursAheadArgs(startHour, Day(common.DefaultInt64), hoursAhead, false); err != nil {
		return nil, err
	}

	configs := CLIConfigList{}

	// If hours ahead is zero then send the configs which we be triggered at the
	// startHour.
	if hoursAhead == 0 {
		configs[time.Now()] = s.dailyMap[startHour]
		return configs, nil
	}

	for i := 0; i < int(hoursAhead); i++ {
		configs[startTime] = s.dailyMap[startHour]

		// Push time the time one hour for the next iteration.
		startTime = startTime.Add(time.Hour)
		startHour, _ = increaseTimeByAnHour(startHour, Day(common.DefaultInt64), false)
	}

	return configs, nil
}

// fetchNextNHoursConfigsNotDaily returns all configs which will be triggered in
// the next N hours after the given start time. WEEKLY and FORTNIGHTLY share
// nearly all the same logic so this function is used as a base for both types
// of configs.
func (s *SuiteSchedulerConfigs) fetchNextNHoursConfigsNotDaily(startTime time.Time, hoursAhead int64, isFortnightly bool) (CLIConfigList, error) {
	startDay, startHour := TimeToSuSchTime(startTime, false)
	// Validate that all input values fit within the expected bounds.
	if err := validateHoursAheadArgs(startHour, startDay, hoursAhead, false); err != nil {
		return nil, err
	}

	// Select a map to iterate on based on isFortnightly.
	var searchMap map[Day]HourMap
	if isFortnightly {
		searchMap = s.fortnightlyMap
	} else {
		searchMap = s.weeklyMap
	}

	configs := CLIConfigList{}
	for i := 0; i < int(hoursAhead); i++ {
		configs[startTime] = searchMap[startDay][startHour]

		// Push time the time one hour for the next iteration.
		startHour, startDay = increaseTimeByAnHour(startHour, Day(common.DefaultInt64), isFortnightly)
	}

	return configs, nil
}

// FetchNextNHoursWeeklyConfigs returns all WEEKLY configs which will be triggered in
// the next N hours after the given start time.
func (s *SuiteSchedulerConfigs) FetchNextNHoursWeeklyConfigs(startTime time.Time, hoursAhead int64) (CLIConfigList, error) {
	return s.fetchNextNHoursConfigsNotDaily(startTime, hoursAhead, false)
}

// FetchNextNHoursFortnightlyConfigs returns all FORTNIGHTLY configs which will be triggered in
// the next N hours after the given start time.
func (s *SuiteSchedulerConfigs) FetchNextNHoursFortnightlyConfigs(startTime time.Time, hoursAhead int64) (CLIConfigList, error) {
	return s.fetchNextNHoursConfigsNotDaily(startTime, hoursAhead, true)
}
