// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package omaha

import (
	"context"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"

	"github.com/golang/protobuf/proto"

	"github.com/maruel/subcommands"
	"go.chromium.org/chromiumos/infra/proto/go/chromiumos"
	"go.chromium.org/chromiumos/infra/proto/go/device"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"infra/cmd/stable_version2/internal/cmd"
	gslib "infra/cmd/stable_version2/internal/gs"
	"infra/cmd/stable_version2/internal/site"
	"infra/cmd/stable_version2/internal/utils"
	gitlib "infra/libs/cros/git"
	svlib "infra/libs/cros/stableversion"

	sv "go.chromium.org/chromiumos/infra/proto/go/lab_platform"
)

const badNewVersion = "badNewVersion"
const badOldVersion = "badOldVersion"
const cantCompare = "cantCompare"
const newer = "newer"
const equal = "equal"
const older = "older"

// UpdateWithOmaha subcommand: read stable version in omaha json file in GS.
var UpdateWithOmaha = &subcommands.Command{
	UsageLine: `update-with-omaha [FLAGS...] -output_json /path/to/output.json`,
	ShortDesc: "update stable version with omaha files",
	LongDesc: `update stable vesrion with omaha json file in GS.

This command is for builder to get up-to-date stable version from omaha file in GS,
and commit them to stable version config file.
Do not use this command as part of scripts or pipelines as it's unstable.

Output is JSON encoded protobuf defined at
https://chromium.googlesource.com/chromiumos/infra/proto/+/refs/heads/master/src/lab_platform/stable_version.proto`,
	CommandRun: func() subcommands.CommandRun {
		c := &updateWithOmahaRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.Flags.StringVar(&c.outputPath, "output_json", "", "Path where JSON encoded lab_platform.StableVersions should be written.")
		c.Flags.BoolVar(&c.dryRun, "dryrun", false, "indicate if it's a dryrun for stable version update")

		return c
	},
}

type updateWithOmahaRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags

	outputPath string
	dryRun     bool
}

// Run implements the subcommands.CommandRun interface.
func (c *updateWithOmahaRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmd.PrintError(a.GetErr(), err)
		return 1
	}
	return 0
}

func (c *updateWithOmahaRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	ctx = cmd.SetupLogging(ctx)
	f := &c.authFlags

	outDir, err := ioutil.TempDir("", cmd.ProgramName)
	if err != nil {
		return err
	}
	defer func() {
		if err := os.RemoveAll(outDir); err != nil {
			logging.Errorf(ctx, "fail to remove temp dir: %s", err)
		}
	}()

	t, err := cmd.NewAuthenticatedTransport(ctx, f)
	if err != nil {
		return errors.Annotate(err, "create authenticated transport").Err()
	}
	var gsc gslib.Client
	if err := gsc.Init(ctx, t, utils.Unmarshaller); err != nil {
		return err
	}

	// Fetch up-to-date stable version based on omaha file
	newCrosSV, err := getGSCrosSV(ctx, outDir, gsc)
	if err != nil {
		return err
	}

	// Fetch existing stable version
	hc, err := cmd.NewHTTPClient(ctx, f)
	if err != nil {
		return err
	}
	gc, err := gitlib.NewClient(ctx, hc, cmd.GerritHost, cmd.GitilesHost, cmd.Project, cmd.Branch)
	if err != nil {
		return err
	}

	oldSV, err := getGitSV(ctx, gc)
	logInvalidCrosSV(ctx, oldSV.GetCros())
	if err != nil {
		return err
	}
	updatedCros := compareCrosSV(ctx, newCrosSV, oldSV.GetCros())
	updatedFirmwareSV, err := getGSFirmwareSV(ctx, gsc, outDir, updatedCros)
	if err != nil {
		return err
	}

	logging.Infof(ctx, "cros version to be updated: %#v", updatedCros)
	logging.Infof(ctx, "firmware version to be updated: %#v", updatedFirmwareSV)
	if len(updatedCros) == 0 && len(updatedFirmwareSV) == 0 {
		logging.Infof(ctx, "stable_version: nothing to commit")
		return nil
	}

	if c.dryRun {
		logging.Infof(ctx, "dryrun: skip committing")
		return nil
	}

	changeURL, err := commitNew(ctx, gc, updatedCros, updatedFirmwareSV, oldSV)
	if err != nil {
		return err
	}
	if c.outputPath == "" {
		for _, u := range updatedCros {
			logging.Debugf(ctx, "cros stable version: %v", u)
		}
		for _, u := range updatedFirmwareSV {
			logging.Debugf(ctx, "firmware: %v", u)
		}
		logging.Infof(ctx, "Number of new SV: %d", len(newCrosSV))
		logging.Infof(ctx, "Number of old SV: %d", len(oldSV.GetCros()))
		logging.Infof(ctx, "Number of updated cros SV: %d", len(updatedCros))
		logging.Infof(ctx, "Number of updated firmware SV: %d", len(updatedFirmwareSV))
	}
	logging.Debugf(ctx, "Update stable version CL: %s", changeURL)
	return nil
}

// Get CrOS stable version from omaha status file.
func getGSCrosSV(ctx context.Context, outDir string, gsc gslib.Client) ([]*sv.StableCrosVersion, error) {
	localOSFile := filepath.Join(outDir, cmd.OmahaStatusFile)
	if err := gsc.Download(cmd.OmahaGSPath, localOSFile); err != nil {
		return nil, err
	}
	omahaBytes, err := ioutil.ReadFile(localOSFile)
	if err != nil {
		return nil, errors.Annotate(err, "load omaha").Err()
	}
	cros, err := gslib.ParseOmahaStatus(ctx, omahaBytes)
	if err != nil {
		return nil, errors.Annotate(err, "parse omaha").Err()
	}
	return cros, nil
}

// getGitSV gets stable versions from the git client.
func getGitSV(ctx context.Context, gc *gitlib.Client) (*sv.StableVersions, error) {
	res, err := gc.GetFile(ctx, cmd.StableVersionConfigPath)
	if err != nil {
		return nil, err
	}
	if res == "" {
		logging.Warningf(ctx, "empty stable version config file: %s", cmd.StableVersionConfigPath)
		return nil, err
	}
	var allSV sv.StableVersions
	if err := utils.Unmarshaller.Unmarshal(strings.NewReader(res), &allSV); err != nil {
		return nil, err
	}
	return &allSV, nil
}

func logInvalidCrosSV(ctx context.Context, crosSV []*sv.StableCrosVersion) {
	for _, csv := range crosSV {
		if err := svlib.ValidateCrOSVersion(csv.GetVersion()); err != nil {
			logging.Debugf(ctx, "invalid cros version: %s, %s", csv.GetKey().GetBuildTarget().GetName(), csv.GetVersion())
		}
	}
}

func betterMatch(newV, oldV *sv.StableCrosVersion) string {
	if svlib.ValidateCrOSVersion(newV.GetVersion()) != nil {
		return badNewVersion
	}
	if svlib.ValidateCrOSVersion(oldV.GetVersion()) != nil {
		return badOldVersion
	}
	cmp, err := svlib.CompareCrOSVersions(
		newV.GetVersion(),
		oldV.GetVersion(),
	)
	if err != nil {
		return cantCompare
	}
	if cmp > 0 {
		return newer
	}
	if cmp == 0 {
		return equal
	}
	return older
}

func updateSingleCrosSV(newCrosSV []*sv.StableCrosVersion, oldCrosSV *sv.StableCrosVersion) *sv.StableCrosVersion {
	board := oldCrosSV.GetKey().GetBuildTarget().GetName()
	model := oldCrosSV.GetKey().GetModelId().GetValue()

	key := &sv.StableVersionKey{
		ModelId: &device.ModelId{
			Value: model,
		},
		BuildTarget: &chromiumos.BuildTarget{
			Name: board,
		},
	}

	var bothMatch *sv.StableCrosVersion
	var boardMatch *sv.StableCrosVersion

	for _, nsv := range newCrosSV {
		b := nsv.GetKey().GetBuildTarget().GetName()
		m := nsv.GetKey().GetModelId().GetValue()

		if b == board && m == model && m != "" {
			bothMatch = proto.Clone(nsv).(*sv.StableCrosVersion)
		}

		if b == board && m == "" {
			boardMatch = proto.Clone(nsv).(*sv.StableCrosVersion)
		}
	}

	if bothMatch != nil {
		bothMatch.Key = key
		switch betterMatch(bothMatch, oldCrosSV) {
		case badNewVersion:
			return nil
		case badOldVersion:
			return bothMatch
		case cantCompare:
			return nil
		case newer:
			return bothMatch
		case older:
			return nil
		case equal:
			return nil
		default:
			return nil
		}
	}
	if boardMatch != nil {
		boardMatch.Key = key
		switch betterMatch(boardMatch, oldCrosSV) {
		case badNewVersion:
			return nil
		case badOldVersion:
			return boardMatch
		case cantCompare:
			return nil
		case newer:
			return boardMatch
		case older:
			return nil
		case equal:
			return nil
		default:
			return nil
		}
	}

	return nil
}

func isNewBoard(newCrosSV *sv.StableCrosVersion, oldCrosSV []*sv.StableCrosVersion) bool {
	board := newCrosSV.GetKey().GetBuildTarget().GetName()

	for _, osv := range oldCrosSV {
		b := osv.GetKey().GetBuildTarget().GetName()

		if b == board {
			return false
		}
	}
	return true
}

// compareCrosSV takes the old stable versions and the new stable versions and produces
// a list of updates, the updates are the stable versions that supersede the old ones.
func compareCrosSV(ctx context.Context, newCrosSV []*sv.StableCrosVersion, oldCrosSV []*sv.StableCrosVersion) []*sv.StableCrosVersion {
	var updated []*sv.StableCrosVersion

	for _, oldEntry := range oldCrosSV {
		item := updateSingleCrosSV(newCrosSV, oldEntry)
		if item != nil {
			updated = append(updated, item)
		}
	}

	for _, newEntry := range newCrosSV {
		if isNewBoard(newEntry, oldCrosSV) {
			updated = append(updated, newEntry)
		}
	}

	return updated
}

func getGSFirmwareSV(ctx context.Context, gsc gslib.Client, outDir string, updatedCros []*sv.StableCrosVersion) ([]*sv.StableFirmwareVersion, error) {
	var res []*sv.StableFirmwareVersion
	for _, newCros := range updatedCros {
		lf := filepath.Join(outDir, localMetaFilePath(newCros))
		remotePath := gslib.MetaFilePath(newCros)
		if err := gsc.Download(remotePath, lf); err != nil {
			logging.Debugf(ctx, "fail to download %s: %s", remotePath, err)
			continue
		}
		bt, err := ioutil.ReadFile(lf)
		if err != nil {
			logging.Debugf(ctx, "fail to load meta file: %s", lf)
			continue
		}
		firmwareSVs, err := gslib.ParseMetadata(bt)
		if err != nil {
			logging.Debugf(ctx, "fail to parse meta file: %s", err)
			continue
		}
		for _, fsv := range firmwareSVs {
			if fsv.GetVersion() != "" {
				res = append(res, fsv)
			}
		}
	}
	return res, nil
}

func commitNew(ctx context.Context, gc *gitlib.Client, updatedCros []*sv.StableCrosVersion, updatedFirmwareSV []*sv.StableFirmwareVersion, old *sv.StableVersions) (string, error) {
	newCros := svlib.AddUpdatedCros(old.Cros, updatedCros)
	newFirmware := svlib.AddUpdatedFirmware(old.Firmware, updatedFirmwareSV)
	old.Cros = newCros
	old.Firmware = newFirmware
	newContent, err := svlib.WriteSVToString(old)
	if err != nil {
		return "", errors.Annotate(err, "convert change").Err()
	}

	u := map[string]string{
		cmd.StableVersionConfigPath: newContent,
	}
	changeInfo, err := gc.UpdateFiles(ctx, "Update stable version (automatically)", u)
	if err != nil {
		return "", errors.Annotate(err, "update change").Err()
	}
	gerritURL, err := gc.SubmitChange(ctx, changeInfo)
	if err != nil {
		return "", errors.Annotate(err, "submit change").Err()
	}
	return gerritURL, nil
}

func localMetaFilePath(crosSV *sv.StableCrosVersion) string {
	return fmt.Sprintf("%s-%s", crosSV.GetKey().GetBuildTarget().GetName(), crosSV.GetVersion())
}
