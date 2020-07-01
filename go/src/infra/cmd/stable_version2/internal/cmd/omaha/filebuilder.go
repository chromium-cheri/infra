// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package omaha

import (
	"context"
	"fmt"

	"github.com/golang/protobuf/proto"

	"infra/cmd/stable_version2/internal/utils"

	sv "go.chromium.org/chromiumos/infra/proto/go/lab_platform"
	"go.chromium.org/luci/common/logging"
)

// 1. Determine the map from board+model to CrOS version
//    If a board is present with no model in the old file,
//    then it is a legacy entry and will be replaced with
//    a board+model stable version entries for all the relevant
//    models.
// 2. Determine all the models and all the versions that each board
//    supports.
// 3. Determine the map from the CrOS version to the firmware version
//    for every model.
// 4. Pick the best CrOS version for each model.
// 5. Look up the corresponding firmware version for each model,version pair

// FileBuilder takes the old file, the new CrOS entries from Omaha, a Google Storage client,
// and an output directory and returns the new stable version file.
func FileBuilder(
	ctx context.Context,
	oldSV *sv.StableVersions,
	newSV []*sv.StableCrosVersion,
	gsc gslibClient,
	outDir string,
) (*sv.StableVersions, error) {
	boardVersionMaps := getBoardVersionMaps(ctx, oldSV, newSV)
	firmwareVersions, err := getFirmwareVersions(ctx, oldSV, boardVersionMaps, gsc, outDir)
	if err != nil {
		return nil, err
	}
	stableVersions, err := updateStableVersions(ctx, oldSV, boardVersionMaps, firmwareVersions)
	if err != nil {
		return nil, err
	}
	return stableVersions, nil
}

// getBoardVersionMaps returns a map from the board names to
// a version description.
func getBoardVersionMaps(
	ctx context.Context,
	oldSV *sv.StableVersions,
	newSV []*sv.StableCrosVersion,
) map[string]*boardVersionMap {
	out := make(map[string]*boardVersionMap)
	for _, old := range oldSV.Cros {
		bt := old.GetKey().GetBuildTarget().GetName()
		model := old.GetKey().GetModelId().GetValue()
		if _, ok := out[bt]; !ok {
			out[bt] = newBoardVersionMap()
		}

		if model == "" {
			out[bt].oldBoardVersion = old.GetVersion()
		} else {
			out[bt].oldModelMap[model] = old.GetVersion()
		}
	}
	for _, newItem := range newSV {
		bt := newItem.GetKey().GetBuildTarget().GetName()
		if bt == "" {
			logging.Debugf(ctx, "skipping new item %#v", newItem)
			continue
		}
		version := newItem.GetVersion()
		if version == "" {
			logging.Debugf(ctx, "buildTarget has blank version", version)
			continue
		}
		out[bt].omahaVersion = version
	}
	return out
}

// getFirmwareVersions takes a map from board names to relevant version info
// and determines what the corresponding firmware versions should be
func getFirmwareVersions(
	ctx context.Context,
	oldSV *sv.StableVersions,
	boardVersionMaps map[string]*boardVersionMap,
	gsc gslibClient,
	outDir string,
) ([]*sv.StableFirmwareVersion, error) {
	var out []*sv.StableFirmwareVersion
	for board, versionMap := range boardVersionMaps {
		allFirmwareVersions := make(map[string][]*sv.StableFirmwareVersion)
		allModels := make(map[string]bool)
		for version := range versionMap.allCrosVersions() {
			f := makeFirmwareVersionFunc(gsc, outDir)
			res, err := f(
				ctx,
				board,
				version,
			)
			if err != nil {
				return nil, err
			}
			allFirmwareVersions[version] = res

			for _, fw := range res {
				model := fw.GetKey().GetModelId().GetValue()
				allModels[model] = true
			}
		}

		for model := range allModels {
			crosv, err := versionMap.bestVersion(model)
			var firmware *sv.StableFirmwareVersion
			if err != nil {
				return nil, err
			}
			candidates := allFirmwareVersions[crosv]
			for _, item := range candidates {
				if item.GetKey().GetModelId().GetValue() == model {
					firmware = item
					break
				}
			}

			// explicitly fall back to the old firmware version.
			if firmware == nil {
				for _, fw := range oldSV.Firmware {
					b := fw.GetKey().GetBuildTarget().GetName()
					m := fw.GetKey().GetModelId().GetValue()
					if b == board && m == model {
						firmware = fw
						break
					}
				}
			}
			if firmware == nil {
				logging.Infof(ctx, "novel model %q in board %q", board, model)
			} else {
				out = append(out, firmware)
			}
		}
	}
	return out, nil
}

// preconditions: the list of firmwareVersions is complete.
func updateStableVersions(
	ctx context.Context,
	oldSV *sv.StableVersions,
	boardVersionMaps map[string]*boardVersionMap,
	firmwareVersions []*sv.StableFirmwareVersion,
) (*sv.StableVersions, error) {
	var cros []*sv.StableCrosVersion
	var firmware []*sv.StableFirmwareVersion
	for _, fw := range firmwareVersions {
		board := fw.GetKey().GetBuildTarget().GetName()
		model := fw.GetKey().GetModelId().GetValue()

		if board == "" {
			continue
		}

		if model == "" {
			logging.Debugf(ctx, "skipping blank model for board %q", board)
		}

		fwVersion := fw.GetVersion()

		if fwVersion == "" {
			logging.Debugf(ctx, "skipping blank firmware version for model %q", model)
			continue
		}

		bv, ok := boardVersionMaps[board]
		if !ok {
			logging.Debugf(ctx, "unrecognized board %q", board)
		}

		crosVersion, err := bv.bestVersion(model)
		if err != nil {
			logging.Debugf(ctx, "failed to compare %q", err.Error())
			continue
		}
		if crosVersion == "" {
			logging.Debugf(ctx, "skipping model: %q", model)
			continue
		}

		cros = append(cros, utils.MakeSpecificCrOSSV(board, model, crosVersion))
		firmware = append(firmware, utils.MakeSpecificFirmwareVersion(board, model, fwVersion))
	}
	newSV := proto.Clone(oldSV).(*sv.StableVersions)
	newSV.Cros = cros
	newSV.Firmware = firmware
	// newSV.Faft remains unchanged
	return newSV, nil
}

type boardVersionMap struct {
	// The version from Omaha is always tied to the board,
	// it will never be specific to a model.
	omahaVersion string
	// A local board version will be present in a "legacy"
	// stable version entry. New CrOS entries will be tied
	// to the model
	oldBoardVersion string

	oldModelMap map[string]string
}

// newBoardVersionMap returns an empty boardVersionMap
func newBoardVersionMap() *boardVersionMap {
	return &boardVersionMap{
		omahaVersion:    "",
		oldBoardVersion: "",
		oldModelMap:     make(map[string]string),
	}
}

// bestVersion determines the best available version for a given model
// between the config file and Omaha.
func (m *boardVersionMap) bestVersion(model string) (string, error) {
	newVersion := m.omahaVersion
	oldVersion := ""
	if v, ok := m.oldModelMap[model]; ok {
		oldVersion = v
	} else {
		oldVersion = m.oldBoardVersion
	}

	newVersionValid := versionOk(newVersion)
	oldVersionValid := versionOk(oldVersion)

	if !oldVersionValid && !newVersionValid {
		return "", fmt.Errorf("both versions are invalid new: %q and old: %q", newVersion, oldVersion)
	}

	if !oldVersionValid && newVersionValid {
		return newVersion, nil
	}

	if !newVersionValid && oldVersionValid {
		return oldVersion, nil
	}

	if versionCmp(newVersion, oldVersion) > 0 {
		return newVersion, nil
	}
	return oldVersion, nil
}

// allCrosVersions gets all the CrOS versions associated with a given board.
// We may need to look up more than one version per board.
func (m *boardVersionMap) allCrosVersions() map[string]bool {
	out := make(map[string]bool)
	if m.omahaVersion != "" {
		out[m.omahaVersion] = true
	}
	if m.oldBoardVersion != "" {
		out[m.oldBoardVersion] = true
	}
	for _, v := range m.oldModelMap {
		out[v] = true
	}
	return out
}

// firmwareVersionFunc is a type that takes a board and version
// and returns a firmware version
type firmwareVersionFunc func(
	ctx context.Context,
	board string,
	version string,
) ([]*sv.StableFirmwareVersion, error)

// makeFirmwareVersionFunc takes a gslibClient and a temporary directory
// and returns a function that can convert a board and version into
// stable firmware versions.
func makeFirmwareVersionFunc(gsc gslibClient, outDir string) firmwareVersionFunc {
	return func(
		ctx context.Context,
		board string,
		version string,
	) ([]*sv.StableFirmwareVersion, error) {
		var cros []*sv.StableCrosVersion
		cros = append(cros, utils.MakeCrOSSV(board, version))
		out, err := getGSFirmwareSV(ctx, gsc, outDir, cros)
		return out, err
	}
}
