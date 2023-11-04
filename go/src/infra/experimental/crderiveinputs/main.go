// Copyright (c) 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"os"

	"google.golang.org/protobuf/encoding/protojson"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/logging/gologger"

	"infra/experimental/crderiveinputs/inputpb"
	"infra/experimental/crderiveinputs/inputs"
)

func MainImpl(ctx context.Context, args *Args) (*inputpb.Manifest, error) {
	ret := &inputpb.Manifest{}

	PIN("using embedded cipd to resolve cipd manifests.")
	PIN("using embedded vpython to resolve vpython specs.")
	PIN("using system vpython3 to execute python scripts.")
	PIN("using system git to resolve git dependencies.")

	PIN("using embedded gclient to resolve DEPS files.")
	embedTools, err := ExtractEmbed(args)

	oracle, err := NewOracle(ctx, args)
	if err != nil {
		return nil, err
	}

	if err := ResolveDepotTools(args, ret, oracle); err != nil {
		return nil, err
	}

	chromium := oracle.GitRepo("https://chromium.googlesource.com/chromium/src")
	if _, err := chromium.Pin(inputs.Sources(ret, "src"), args.CrCommit); err != nil {
		return nil, err
	}

	if err := embedTools.ParseDEPS(ctx, oracle, ret, "src", args.GClientVars); err != nil {
		return nil, err
	}

	return ret, nil
}

func main() {
	ctx := gologger.StdConfig.Use(context.Background())
	Logger = logging.Get(ctx)

	cwd, err := os.Getwd()
	if err != nil {
		logging.Errorf(ctx, "Unable to get current working directory: %s", err)
		os.Exit(1)
	}

	args, err := parseArgs(os.Args[1:], cwd)
	if err != nil {
		errors.Log(ctx, err)
		os.Exit(1)
	}

	manifest, err := MainImpl(ctx, args)
	if err != nil {
		errors.Log(ctx, err)
		os.Exit(1)
	}

	TODO("Make the manifest output encoding stable/deterministic. " +
		"protojson likes to make this nondeterministic.")
	os.Stdout.WriteString(protojson.Format(manifest))

	if args.Strict && todoCount > 0 {
		Logger.Infof("-strict specified, exiting 1")
		os.Exit(1)
	}
}
