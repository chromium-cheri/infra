// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package configparser implements logic to handle SuiteScheduler configuration files.
package configparser

import (
	"fmt"

	"go.chromium.org/chromiumos/infra/proto/go/testplans"
	infrapb "go.chromium.org/chromiumos/infra/proto/go/testplans"
)

type TargetOption struct {
	Board    string
	Models   []string
	Variants []string
}

func getBoardsList(targets TargetOptions, labBoards map[Board]*BoardEntry, boardsList, excludeBoardsList []string) (TargetOptions, error) {
	// If boards provided, add to list
	if len(boardsList) != 0 {
		for _, board := range boardsList {
			// If the board is in the lab config add it to the list.
			if _, ok := labBoards[Board(board)]; !ok {
				return nil, fmt.Errorf("Board %s not in the lab config", board)
			}
			targets[Board(board)] = &TargetOption{Board: board}
		}
	} else if len(excludeBoardsList) != 0 {
		// Build the map we'll use to capture explicit excludes.
		excludeBoards := map[Board]bool{}
		for _, board := range excludeBoardsList {
			excludeBoards[Board(board)] = true
		}

		for _, board := range labBoards {
			// The board is excluded, do not add to target list.
			if _, ok := excludeBoards[Board(board.GetName())]; ok {
				continue
			}
			targets[Board(board.GetName())] = &TargetOption{Board: board.GetName()}
		}
	}

	return targets, nil
}

func getModelsList(targets TargetOptions, labModels map[Model]*BoardEntry, labBoards map[Board]*BoardEntry, modelsList, excludeModelsList []string) (TargetOptions, error) {
	// If models provided, add to list.
	// NOTE: the `any_model` flag does not affect us adding in the models list
	// to the target options. I think this is a mistake but this is how
	// SuiteScheduler V1 handles it. This may be unraveled later.
	if len(modelsList) != 0 {
		for _, model := range modelsList {
			// If the board is in the lab config add it to the list.
			entry, ok := labModels[Model(model)]
			if !ok {
				return nil, fmt.Errorf("model %s not in the lab config", model)
			}
			if _, ok := targets[Board(entry.board.Name)]; !ok {
				targets[Board(entry.GetName())] = &TargetOption{Board: entry.GetName()}
			}
			targets[Board(entry.board.Name)].Models = append(targets[Board(entry.board.Name)].Models, model)
		}
	} else if len(excludeModelsList) != 0 {
		// If no explicit models were provided then add all models which are not
		// explicitly excluded.

		// Build the map we'll use to capture explicit excludes.
		excludeModels := map[Model]bool{}
		for _, model := range excludeModelsList {
			excludeModels[Model(model)] = true
		}

		// Iterate through board targets and add models which aren't excluded.
		for boardName, target := range targets {
			// Ensure the board exists in the lab configuration.
			if _, ok := labBoards[boardName]; !ok {
				return nil, fmt.Errorf("Target list is tracking a board not seen in the lab configurations")
			}

			// Iterate though the models of the current board and check for any
			// explicit exclude rules.
			for _, model := range labBoards[boardName].board.Models {
				if _, ok := excludeModels[Model(model)]; ok {
					continue
				}
				target.Models = append(target.Models, model)
			}
		}
	}

	return targets, nil
}

func getVariantsList(targets TargetOptions, labBoards map[Board]*BoardEntry, variantsList, excludeVariantsList []*testplans.BoardVariant) (TargetOptions, error) {

	// NOTE: If not variants are targeted or excluded
	if len(variantsList) != 0 {
		for _, variant := range variantsList {
			if _, ok := targets[Board(variant.Board)]; !ok {
				targets[Board(variant.Board)] = &TargetOption{
					Board: variant.Board,
				}
			}

			targets[Board(variant.Board)].Variants = append(targets[Board(variant.Board)].Variants, variant.Variant)
		}
	} else {
		// Build Map
		excludeVariantsMap := map[Board]map[Variant]bool{}
		for _, variant := range excludeVariantsList {
			subMap, ok := excludeVariantsMap[Board(variant.Board)]
			if !ok {
				excludeVariantsMap[Board(variant.Board)] = map[Variant]bool{}
				subMap = excludeVariantsMap[Board(variant.Board)]
			}

			subMap[Variant(variant.Variant)] = true
		}

		if len(targets) == 0 {
			for boardName, subMap := range excludeVariantsMap {
				targets[boardName] = &TargetOption{
					Board:    string(boardName),
					Models:   []string{},
					Variants: []string{},
				}

				for variant := range subMap {
					targets[boardName].Variants = append(targets[boardName].Variants, string(variant))
				}
			}
		}
		for boardName, target := range targets {

			// Ensure the board exists in the lab configuration.
			if _, ok := labBoards[boardName]; !ok {
				return nil, fmt.Errorf("Target list is tracking a board not seen in the lab configurations")
			}

			excludedVariants, notExcluded := excludeVariantsMap[boardName]

			// Board is not outright excluded, add all variants.
			if !notExcluded {
				target.Variants = append(target.Variants, labBoards[boardName].board.Variants...)
				continue
			}

			// Add all variants which aren't excluded
			for _, variant := range labBoards[boardName].board.Variants {
				// If variant isn't excluded add to the target options.
				if _, ok := excludedVariants[Variant(variant)]; !ok {
					targets[boardName].Variants = append(targets[boardName].Variants, variant)
				}
			}
		}
	}

	return targets, nil
}

func GetTargetOptions(config *infrapb.SchedulerConfig, lab *LabConfigs) (TargetOptions, error) {
	targets := TargetOptions{}

	// Add boards to targets list
	targets, err := getBoardsList(targets, lab.Boards, config.TargetOptions.BoardsList, config.TargetOptions.ExcludeBoards)
	if err != nil {
		return nil, err
	}

	// If any model is given then do not add models to the target options list.
	if !config.TargetOptions.AnyModel {
		targets, err = getModelsList(targets, lab.Models, lab.Boards, config.TargetOptions.ModelsList, config.TargetOptions.ExcludeModels)
		if err != nil {
			return nil, err
		}
	}

	// If we aren't skipping variants then begin adding the variants to the
	// list.
	if !config.TargetOptions.SkipVariants {
		targets, err = getVariantsList(targets, lab.Boards, config.TargetOptions.VariantsList, config.TargetOptions.ExcludeVariants)
		if err != nil {
			return nil, err
		}
	}

	return targets, nil
}

func GetBuildTargets(targetsOptions TargetOptions) []BuildTarget {
	buildTargets := []BuildTarget{}
	for board, target := range targetsOptions {
		if len(target.Variants) > 0 {
			for _, variant := range target.Variants {
				buildTargets = append(buildTargets, BuildTarget(fmt.Sprintf("%s%s", board, variant)))
			}
		} else {
			buildTargets = append(buildTargets, BuildTarget(board))
		}
	}

	return buildTargets
}

// IngestSuSchConfigs takes in all of the raw Suite Scheduler and Lab configs and ingests
// them into a more usage structure.
func IngestSuSchConfigs(configs ConfigList, lab *LabConfigs) (*SuiteSchedulerConfigs, error) {
	configDS := &SuiteSchedulerConfigs{
		configStore:    ConfigList{},
		newBuildMap:    make(map[BuildTarget]ConfigList),
		configMap:      make(map[TestPlanName]*infrapb.SchedulerConfig),
		dailyMap:       make(map[Hour]ConfigList),
		weeklyMap:      make(map[Day]HourMap),
		fortnightlyMap: make(map[Day]HourMap),
	}

	for _, config := range configs {
		// Add the configuration to the map which holds stores information on
		// its LaunchProfile type
		switch config.LaunchCriteria.LaunchProfile {
		case infrapb.SchedulerConfig_LaunchCriteria_NEW_BUILD:
			err := configDS.addConfigToNewBuildMap(config, lab)
			if err != nil {
				return nil, err
			}
		case infrapb.SchedulerConfig_LaunchCriteria_DAILY:
			err := configDS.addConfigToDailyMap(config)
			if err != nil {
				return nil, err
			}
		case infrapb.SchedulerConfig_LaunchCriteria_WEEKLY:
			err := configDS.addConfigToWeeklyMap(config)
			if err != nil {
				return nil, err
			}
		case infrapb.SchedulerConfig_LaunchCriteria_FORTNIGHTLY:
			err := configDS.addConfigToFortnightlyMap(config)
			if err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("unsupported or unknown launch profile encountered in config %s", config.Name)
		}
	}

	return configDS, nil
}

// IngestLabConfigs takes in all of the raw Lab configs and ingests
// them into a more usage structure.
func IngestLabConfigs(labConfig *infrapb.LabConfig) *LabConfigs {
	tempConfig := &LabConfigs{
		Models: map[Model]*BoardEntry{},
		Boards: map[Board]*BoardEntry{},
	}

	for _, board := range labConfig.Boards {
		entry := &BoardEntry{
			isAndroid: false,
			board:     board,
		}
		tempConfig.Boards[Board(board.Name)] = entry

		for _, model := range board.Models {
			tempConfig.Models[Model(model)] = entry
		}
	}

	for _, board := range labConfig.AndroidBoards {
		entry := &BoardEntry{
			isAndroid: true,
			board:     board,
		}
		tempConfig.Boards[Board(board.Name)] = entry

		for _, model := range board.Models {
			tempConfig.Models[Model(model)] = entry
		}
	}

	return tempConfig
}
