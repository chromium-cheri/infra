// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	bbpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/gae/service/datastore"
	"go.chromium.org/luci/luciexe/build"
)

// prebuiltGo represents a mapping between a Go toolchain version and the prebuilt
// GOROOT for that toolchain in CAS.
type prebuiltGo struct {
	// ID represents the toolchain build target. Specifically, it takes the form: $GOOS-$GOARCH-$commit.
	ID string `gae:"$id"`

	// CASDigest is the digest of the prebuilt toolchain in CAS.
	//
	// Note: this is optimistic and might be stale. CAS may throw away
	// the prebuilt toolchain at any time, but usually keeps it around for
	// at least a couple days.
	CASDigest string

	// Extra and unrecognized fields will be loaded without issues, but not saved.
	_ datastore.PropertyMap `gae:"-,extra"`
}

func (p *prebuiltGo) String() string {
	return fmt.Sprintf("%q -> %q", p.ID, p.CASDigest)
}

func prebuiltGoID(commitHash string) string {
	return fmt.Sprintf("%s-%s-%s", hostGOOS, hostGOARCH, commitHash)
}

func checkForPrebuiltGo(ctx context.Context, commit string) (digest string, err error) {
	step, ctx := build.StartStep(ctx, "check for prebuilt go")
	defer func() {
		// Any failure in this function is an infrastructure failure.
		err = build.AttachStatus(err, bbpb.Status_INFRA_FAILURE, nil)
		step.End(err)
	}()

	tc := &prebuiltGo{
		ID: prebuiltGoID(commit),
	}
	switch err := datastore.Get(ctx, tc); {
	case err == datastore.ErrNoSuchEntity:
		return "", nil
	case err != nil:
		return "", err
	}
	_, err = io.WriteString(step.Log("mapping"), tc.String())
	if err != nil {
		return "", err
	}
	return tc.CASDigest, nil
}

func fetchGoFromCAS(ctx context.Context, spec *buildSpec, digest, dst string) (ok bool, err error) {
	step, ctx := build.StartStep(ctx, "fetch prebuilt go")
	defer func() {
		// Any failure in this function is an infrastructure failure.
		err = build.AttachStatus(err, bbpb.Status_INFRA_FAILURE, nil)
		step.End(err)
	}()
	jsonDump, err := os.CreateTemp("", "golangbuild-cas-json")
	if err != nil {
		return false, err
	}
	defer jsonDump.Close()
	cmd := spec.toolCmd(ctx, "cas", "download", "-cas-instance", "chromium-swarm", "-dir", dst, "-digest", digest, "-dump-json", jsonDump.Name())
	if err := runCommandAsStep(ctx, "cas download", cmd, true); err != nil {
		var dlr casDownloadResult
		if err := json.NewDecoder(jsonDump).Decode(&dlr); err != nil {
			return false, err
		}
		if dlr.Result == "digest_invalid" {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

type casDownloadResult struct {
	Result string `json:"result"`
}

func uploadGoToCAS(ctx context.Context, spec *buildSpec, commit, src string) (err error) {
	step, ctx := build.StartStep(ctx, "upload prebuilt go")
	defer func() {
		// Any failure in this function is an infrastructure failure.
		err = build.AttachStatus(err, bbpb.Status_INFRA_FAILURE, nil)
		step.End(err)
	}()

	path := fmt.Sprintf("%s:%s", filepath.Dir(src), filepath.Base(src))
	digestFile, err := os.CreateTemp("", "golangbuild-cas-digest")
	if err != nil {
		return err
	}
	defer digestFile.Close()
	cmd := spec.toolCmd(ctx, "cas", "archive", "-cas-instance", "chromium-swarm", "-paths", path, "-dump-digest", digestFile.Name())
	if err := runCommandAsStep(ctx, "cas archive", cmd, true); err != nil {
		return err
	}
	output, err := io.ReadAll(digestFile)
	if err != nil {
		return err
	}
	tc := &prebuiltGo{
		ID:        prebuiltGoID(commit),
		CASDigest: strings.TrimSpace(string(output)),
	}
	_, err = io.WriteString(step.Log("mapping"), tc.String())
	if err != nil {
		return err
	}
	return datastore.Put(ctx, tc)
}
