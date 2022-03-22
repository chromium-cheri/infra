// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"go.chromium.org/luci/hardcoded/chromeinfra"
	"go.chromium.org/luci/vpython27/api/vpython"
	"go.chromium.org/luci/vpython27/application"
	"go.chromium.org/luci/vpython27/cipd"
	"go.chromium.org/luci/vpython27/python"
	"go.chromium.org/luci/vpython27/spec"

	"github.com/danjacques/gofslock/fslock"
	"github.com/mitchellh/go-homedir"
	cipdClient "go.chromium.org/luci/cipd/client/cipd"
	cipdPlatform "go.chromium.org/luci/cipd/client/cipd/platform"
	"go.chromium.org/luci/cipd/client/cipd/plugin/host"
	"go.chromium.org/luci/cipd/client/cipd/template"
	"go.chromium.org/luci/cipd/common"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/logging/gologger"
	"go.chromium.org/luci/common/system/environ"
	"go.chromium.org/luci/common/system/filesystem"
)

const (
	// BypassENV is an environment variable that is used to detect if we shouldn't
	// do any vpython stuff at all, but should instead directly invoke the next
	// `python` on PATH.
	BypassENV = "VPYTHON_BYPASS"

	// BypassSentinel must be the BypassENV value (verbatim) in order to trigger
	// vpython bypass.
	BypassSentinel = "manually managed python not supported by chrome operations"
)

// All packages bundled with vpython
const (
	CPythonPackage = "infra/3pp/tools/cpython/${platform}"
	CPythonVersion = "version:2@2.7.18.chromium.42"

	VENVPackage = "infra/3pp/tools/virtualenv"
	VENVVersion = "version:2@16.7.10.chromium.7"
)

var (
	cipdClientOptions = cipdClient.ClientOptions{
		ServiceURL: chromeinfra.CIPDServiceURL,
		UserAgent:  fmt.Sprintf("vpython, %s", cipdClient.UserAgent),
	}

	cipdPackageLoader = cipd.PackageLoader{
		Options: cipdClientOptions,
		Template: func(c context.Context, tags []*vpython.PEP425Tag) (map[string]string, error) {
			py_python := "cp27"
			py_abi := "cp27m"
			if runtime.GOOS == "linux" {
				py_abi += "u"
			}
			platform := cipdPlatform.CurrentPlatform()
			vpython_platform := fmt.Sprintf("%s_%s_%s", platform, py_python, py_abi)

			return map[string]string{
				"py_python":        py_python,
				"py_abi":           py_abi,
				"platform":         platform,
				"vpython_platform": vpython_platform,
			}, nil
		},
	}
)

var defaultConfig = application.Config{
	PackageLoader: &cipdPackageLoader,
	SpecLoader: spec.Loader{
		CommonFilesystemBarriers: []string{
			".gclient",
		},
		CommonSpecNames: []string{
			".vpython",
		},
		PartnerSuffix: ".vpython",
	},
	DefaultSpec: vpython.Spec{
		PythonVersion: "2",
	},
	VENVPackage: vpython.Spec_Package{
		Name:    VENVPackage,
		Version: VENVVersion,
	},
	CPythonInstallFunc: installCPython,
	VENVOmitUseWheel:   true,
	PruneThreshold:     7 * 24 * time.Hour, // One week.
	MaxPrunesPerSweep:  3,
	DefaultVerificationTags: []*vpython.PEP425Tag{
		{Python: "cp27", Abi: "cp27mu", Platform: "linux_x86_64"},
		{Python: "cp27", Abi: "cp27mu", Platform: "linux_arm64"},

		// NOTE: CIPD generalizes "platform" to "armv6l" even on armv7l platforms.
		{Python: "cp27", Abi: "cp27mu", Platform: "linux_armv6l"},
		{Python: "cp27", Abi: "cp27mu", Platform: "linux_armv7l"},

		{Python: "cp27", Abi: "cp27m", Platform: "macosx_10_10_intel"},

		{Python: "cp27", Abi: "cp27m", Platform: "win32"},
		{Python: "cp27", Abi: "cp27m", Platform: "win_amd64"},
	},
}

func installCPython(ctx context.Context, base string) (*python.Interpreter, error) {
	dirName := "cpython_" + strings.TrimLeft(CPythonVersion, "version:")
	pythonRootPath := filepath.Join(base, dirName)
	lockPath := filepath.Join(base, fmt.Sprintf(".%s.lock", dirName))
	completeFlagPath := filepath.Join(base, dirName, "complete.flag")

	opts := cipdClientOptions
	opts.Root = pythonRootPath

	// Lock the cpython package. We won't unlock it during the lifetime of this
	// process in any cases.
	l, err := fslock.LockSharedBlocking(lockPath, func() error {
		time.Sleep(10 * time.Millisecond)
		return nil
	})
	if err != nil {
		return nil, errors.Annotate(err, "failed to lock the cpython package").Err()
	}
	if err := l.PreserveExec(); err != nil {
		return nil, errors.Annotate(err, "failed to perserve the lock of cpython package").Err()
	}

	clt, err := cipdClient.NewClient(opts)
	if err != nil {
		return nil, errors.Annotate(err, "failed to create cipd client").Err()
	}
	defer clt.Close(ctx)

	pkg, err := template.DefaultExpander().Expand(CPythonPackage)
	if err != nil {
		return nil, errors.Annotate(err, "failed to expand cpython package name").Err()
	}

	pin, err := clt.ResolveVersion(ctx, pkg, CPythonVersion)
	if err != nil {
		return nil, errors.Annotate(err, "failed to resolve cpython package").Err()
	}

	actions, err := clt.EnsurePackages(ctx, common.PinSliceBySubdir{"": common.PinSlice{pin}}, &cipdClient.EnsureOptions{})
	if err != nil {
		return nil, errors.Annotate(err, "failed to ensure cpython package").Err()
	}
	if len(actions) > 0 {
		errorCount := 0
		for root, action := range actions {
			errorCount += len(action.Errors)
			for _, err := range action.Errors {
				logging.Errorf(ctx, "CIPD root %q action %q for pin %q encountered error: %s", root, err.Action, err.Pin, err)
			}
		}
		if errorCount > 0 {
			return nil, errors.Reason("CIPD package installation encountered %d error(s)", errorCount).Err()
		}
	}

	// Update the complete flag to prevent being pruned
	if err := filesystem.Touch(completeFlagPath, time.Time{}, 0644); err != nil {
		return nil, errors.Annotate(err, "failed to touch complete flag").Err()
	}

	versionStart := strings.Index(CPythonVersion, "@")
	versionEnd := strings.Index(CPythonVersion, ".chromium")
	version, err := python.ParseVersion(CPythonVersion[versionStart+1 : versionEnd])
	if err != nil {
		return nil, errors.Annotate(err, "failed to parse cpython version").Err()
	}

	pythonExec := filepath.Join(pythonRootPath, "bin", "python")
	return &python.Interpreter{
		Python:  pythonExec,
		Version: version,
		Runtime: vpython.Runtime{
			Path:    pythonExec,
			Hash:    pin.InstanceID,
			Version: CPythonVersion,
			Prefix:  filepath.Join(pythonRootPath, "lib"),
			Arch:    runtime.GOOS,
		},
	}, nil
}

func mainImpl(c context.Context, argv []string, env environ.Env) int {
	// Determine if we're bypassing "vpython".
	if env.GetEmpty(BypassENV) == BypassSentinel {
		if err := application.RunDirect(c, "python2.7", os.Args[1:]); err != nil {
			logging.Errorf(c, "Could not run python directly: %s", err)
			return 1
		}
	}

	// Enable plugins support. Important to call it before LoadFromEnv to make
	// sure plugin related env vars are recognized.
	cipdPackageLoader.Options.PluginHost = &host.Host{PluginsContext: c}

	// Initialize our CIPD package loader from the environment.
	//
	// If we don't have an environment-specific CIPD cache directory, use one
	// relative to the user's home directory.
	if err := cipdPackageLoader.Options.LoadFromEnv(env.GetEmpty); err != nil {
		logging.Errorf(c, "Could not inialize CIPD package loader: %s", err)
		return 1
	}
	if cipdPackageLoader.Options.CacheDir == "" {
		hd, err := homedir.Dir()
		if err == nil {
			cipdPackageLoader.Options.CacheDir = filepath.Join(hd, ".vpython_cipd_cache")
		} else {
			logging.WithError(err).Warningf(c,
				"Failed to resolve user home directory. No CIPD cache will be enabled.")
		}
	}

	return defaultConfig.Main(c, argv, env)
}

func main() {
	c := context.Background()
	c = gologger.StdConfig.Use(logging.SetLevel(c, logging.Warning))
	ret := mainImpl(c, os.Args, environ.System())
	// os.Exit seems not to flush logging targets on Windows. The logger stores
	// the logging target as io.Writer which has no mechanism to flush. Knowing
	// gologger.StdConfig is configured to use os.Stderr, flush it directly.
	// https://crbug.com/1017136.
	os.Stderr.Sync()
	os.Exit(ret)
}
