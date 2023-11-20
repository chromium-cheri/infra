// Copyright (c) 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"os"

	"golang.org/x/sync/errgroup"
	"golang.org/x/term"
	"google.golang.org/protobuf/encoding/protojson"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/logging/gologger"
	"go.chromium.org/luci/hardcoded/chromeinfra"

	"infra/experimental/crderiveinputs/inputpb"
)

func MainImpl(ctx context.Context, args *Args, authenticator *auth.Authenticator) (*inputpb.Manifest, error) {
	PIN("using embedded cipd to resolve cipd manifests.")
	PIN("using embedded vpython to resolve vpython specs.")
	PIN("using system vpython3 to execute python scripts.")
	PIN("using system git to resolve git dependencies.")

	embedTools, err := ExtractEmbed(args)

	manifest := &inputpb.Manifest{}
	manifest.GclientInputs = args.GClientVars.ToGclientInputs()

	oracle, err := NewOracle(ctx, manifest, args, authenticator)
	if err != nil {
		return nil, err
	}

	if err := ResolveDepotTools(oracle); err != nil {
		return nil, err
	}

	if err = oracle.PinGit("src", "https://chromium.googlesource.com/chromium/src", args.CrCommit); err != nil {
		return nil, err
	}

	hookImpls := []HookImpl{
		ignoreHookNamed("landmines"),
		ignoreHookNamed("vpython3_common"),
		ignoreHookNamed("remove_stale_pyc_files"),

		// Assuming these are not needed for the build, just for tests.
		ignoreHookNamed("perfetto_testdata"),
		ignoreHookNamed("mediapipe_integration_testdata"),
		ignoreHookNamed("Generate location tags for tests"),

		DownloadFromGCS{},
		DisableDepotToolsSelfupdate{},
		Lastchange{},
		NaclToolchain{},
		ClangUpdate{},
		RustUpdate{},
	}

	if err := embedTools.ParseDEPS(ctx, oracle, "", "src", args.GClientVars, true, hookImpls); err != nil {
		return nil, err
	}

	TODO("Somehow find all scripts using embedded vpython specs?")

	eg, ctx := errgroup.WithContext(ctx)
	for _, source := range oracle.AllGitSources() {
		source := source

		eg.Go(func() error {
			vpythons, err := oracle.WalkDirectory(source.Path, "*.vpython3", "*.vpython")
			if err != nil {
				return err
			}

			for _, vpySpec := range vpythons {
				vpySpec := vpySpec

				eg.Go(func() error {
					return oracle.PinVpythonSpec(vpySpec)
				})
			}
			return nil
		})
	}

	if err := eg.Wait(); err != nil {
		return nil, err
	}

	return manifest, nil
}

func main() {
	logCfg := gologger.LoggerConfig{
		Out:    os.Stderr,
		Format: "[%{level:.1s}%{time:15:04:05.000000Z-07:00} %{shortfile}]",
	}
	if term.IsTerminal(int(os.Stderr.Fd())) {
		logCfg.Format = "%{color}" + logCfg.Format + "%{color:reset}"
	}
	logCfg.Format += " %{message}"

	ctx := logCfg.Use(context.Background())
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

	// TODO(Use real authcli)
	authOpts := chromeinfra.DefaultAuthOptions()
	authOpts.Scopes = append(
		authOpts.Scopes,
		auth.OAuthScopeEmail,
		"https://www.googleapis.com/auth/devstorage.read_only",
	)
	authenticator := auth.NewAuthenticator(ctx, auth.InteractiveLogin, authOpts)

	manifest, err := MainImpl(ctx, args, authenticator)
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
