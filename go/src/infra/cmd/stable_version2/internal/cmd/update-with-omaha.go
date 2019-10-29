// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"

	"github.com/golang/protobuf/proto"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/gcloud/gs"
	"go.chromium.org/luci/common/logging"

	sv "go.chromium.org/chromiumos/infra/proto/go/lab_platform"
	"infra/cmd/stable_version2/internal/git"
	gslib "infra/cmd/stable_version2/internal/gs"
	"infra/cmd/stable_version2/internal/site"
	svlib "infra/libs/cros/stableversion"
)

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

		return c
	},
}

type updateWithOmahaRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags

	outputPath string
}

// Run implements the subcommands.CommandRun interface.
func (c *updateWithOmahaRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		PrintError(a.GetErr(), err)
		return 1
	}
	return 0
}

const omahaGsPath = "gs://chromeos-build-release-console/omaha_status.json"
const svPath = "lab_platform/stable_version_data/stable_versions.json"

func (c *updateWithOmahaRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	ctx = setupLogging(ctx)
	f := &c.authFlags

	outDir, err := ioutil.TempDir("", programName)
	if err != nil {
		return err
	}
	defer func() {
		os.RemoveAll(outDir)
	}()

	t, err := newAuthenticatedTransport(ctx, f)
	if err != nil {
		return errors.Annotate(err, "create authenticated transport").Err()
	}
	var gsc gslib.Client
	if err := gsc.Init(ctx, t, unmarshaller); err != nil {
		return err
	}

	var gc git.C
	hc, err := newHTTPClient(ctx, f)
	if err != nil {
		return err
	}
	if err := gc.Init(ctx, hc); err != nil {
		return err
	}

	newCrosSV, err := getGSCrosSV(outDir, gsc)
	if err != nil {
		return err
	}
	oldSV, err := getGitSV(ctx, gc)
	if err != nil {
		return err
	}
	updatedCros := compareCrosSV(newCrosSV, oldSV.GetCros())
	updatedFirmwareSV, err := getGSFirmwareSV(ctx, gsc, outDir, updatedCros)
	if err != nil {
		return err
	}

	updated := &sv.StableVersions{
		Cros:     updatedCros,
		Firmware: updatedFirmwareSV,
	}
	if c.outputPath != "" {
		writeOutput(c.outputPath, updated)
	} else {
		logging.Debugf(ctx, "%s", "new cros")
		for _, u := range updatedCros {
			logging.Debugf(ctx, "%v", u)
		}
		logging.Debugf(ctx, "%s", "new firmware")
		for _, u := range updatedFirmwareSV {
			logging.Debugf(ctx, "%v", u)
		}
	}
	return nil
}

func getGSCrosSV(outDir string, gsc gslib.Client) ([]*sv.StableCrosVersion, error) {
	localOSFile := filepath.Join(outDir, "omaha_status.json")
	if err := gsc.Download(omahaGsPath, localOSFile); err != nil {
		return nil, err
	}
	bt, err := ioutil.ReadFile(localOSFile)
	if err != nil {
		return nil, errors.Annotate(err, "load omaha").Err()
	}
	cros, err := gsc.ParseStatus(bt)
	if err != nil {
		return nil, errors.Annotate(err, "parse omaha").Err()
	}
	return cros, nil
}

func getGitSV(ctx context.Context, gc git.C) (*sv.StableVersions, error) {
	res, err := gc.Download(ctx, svPath)
	if err != nil {
		return nil, err
	}
	var allSV sv.StableVersions
	if err := unmarshaller.Unmarshal(strings.NewReader(res), &allSV); err != nil {
		return nil, err
	}
	return &allSV, nil
}

func compareCrosSV(newCrosSV []*sv.StableCrosVersion, oldCrosSV []*sv.StableCrosVersion) []*sv.StableCrosVersion {
	oldMap := make(map[string]string, len(oldCrosSV))
	for _, csv := range oldCrosSV {
		oldMap[csv.GetKey().GetBuildTarget().GetName()] = csv.GetVersion()
	}
	updated := make([]*sv.StableCrosVersion, 0)
	for _, nsv := range newCrosSV {
		k := nsv.GetKey().GetBuildTarget().GetName()
		v, ok := oldMap[k]
		if !ok {
			updated = append(updated, nsv)
		} else {
			nv := nsv.GetVersion()
			cp, err := svlib.CompareCrOSVersions(v, nv)
			if err != nil && cp == -1 {
				updated = append(updated, nsv)
			}
		}
	}
	return updated
}

func getGSFirmwareSV(ctx context.Context, gsc gslib.Client, outDir string, updatedCros []*sv.StableCrosVersion) ([]*sv.StableFirmwareVersion, error) {
	res := make([]*sv.StableFirmwareVersion, 0)
	for _, newCros := range updatedCros {
		lf := filepath.Join(outDir, localMetaFilePath(newCros))
		remotePath := gsMetaFilePath(newCros)
		if err := gsc.Download(remotePath, lf); err != nil {
			logging.Debugf(ctx, "fail to download %s: %s", remotePath, err)
			continue
		}
		bt, err := ioutil.ReadFile(lf)
		if err != nil {
			return nil, errors.Annotate(err, "load omaha").Err()
		}
		logging.Debugf(ctx, "firmwareSV found")
		firmwareSV, err := gsc.ParseMetadata(ctx, bt)
		logging.Debugf(ctx, "%v", firmwareSV)
		if err != nil {
			return nil, err
		}
		for _, fsv := range firmwareSV {
			res = append(res, fsv)
		}
	}
	return res, nil
}

func gsMetaFilePath(crosSV *sv.StableCrosVersion) gs.Path {
	build_target := crosSV.GetKey().GetBuildTarget().GetName()
	p := fmt.Sprintf("gs://chromeos-image-archive/%s-release/%s/metadata.json", build_target, crosSV.GetVersion())
	return gs.Path(p)
}

func localMetaFilePath(crosSV *sv.StableCrosVersion) string {
	return fmt.Sprintf("%s-%s", crosSV.GetKey().GetBuildTarget().GetName(), crosSV.GetVersion())
}

func writeOutput(outFile string, data proto.Message) error {
	w, err := os.Create(outFile)
	if err != nil {
		return errors.Annotate(err, "write output").Err()
	}
	defer w.Close()
	if err := marshaller.Marshal(w, data); err != nil {
		return errors.Annotate(err, "write output").Err()
	}
	return nil
}
