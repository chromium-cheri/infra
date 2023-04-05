// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package packages

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"infra/libs/cipkg"
	"infra/libs/cipkg/actions"
	"infra/libs/cipkg/builds"
	"infra/libs/cipkg/builtins"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/system/filesystem"
)

var _ builds.PackageManager = &CIPDPackageManager{}

type CIPDPackageManager struct {
	serviceURL string
	logger     logging.Logger

	builds.PackageManager
}

// An overlay storage implementation for cipd package caches. It will check
// the cipd service before build the package locallly.
func NewCIPDPackageManager(ctx context.Context, serviceURL string, pm builds.PackageManager) *CIPDPackageManager {
	return &CIPDPackageManager{
		serviceURL:     serviceURL,
		logger:         logging.Get(ctx),
		PackageManager: pm,
	}
}

func (pm *CIPDPackageManager) Get(id string) builds.Package {
	return &CIPDStoragePackage{
		serviceURL: pm.serviceURL,
		logger:     pm.logger,
		Package:    pm.PackageManager.Get(id),
	}
}

func (pm *CIPDPackageManager) Add(a actions.Action) builds.Package {
	return &CIPDStoragePackage{
		serviceURL: pm.serviceURL,
		logger:     pm.logger,
		Package:    pm.PackageManager.Add(a),
	}
}

type CIPDStoragePackage struct {
	serviceURL string
	logger     logging.Logger

	builds.Package
}

func (p *CIPDStoragePackage) Build(builder func(builds.Package) (actions.Derivation, error)) error {
	return p.Package.Build(func(pkg builds.Package) (actions.Derivation, error) {
		if err := cipdExport(p.serviceURL, pkg); err == nil {
			p.logger.Infof("cipd storage: copied from cached: %s", pkg.Name())
			return actions.Derivation{}, nil
		} else {
			p.logger.Debugf("cipd storage: not cached: %s: %v", pkg.Name(), err)
		}
		return builder(pkg)
	})
}

func cipdExport(serviceURL string, pkg builds.Package) error {
	a, ok := pkg.Action().(*actions.Metadata[cipkg.PackageMetadata])
	if !ok {
		return fmt.Errorf("action doesn't contain PackageMetadata")
	}
	m := a.Data()
	if m.CacheKey == "" {
		return fmt.Errorf("no cache key available")
	}

	key, err := url.Parse(m.CacheKey)
	if err != nil {
		return fmt.Errorf("failed to parse cache key")
	}

	rootDir := pkg.Directory()
	if d := key.Query().Get("subdir"); d != "" {
		rootDir = filepath.Join(rootDir, d)
	}

	tag := pkg.ID()
	if t := key.Query().Get("tag"); t != "" {
		tag = t
	}

	cmd := builtins.CIPDCommand("export", "-service-url", serviceURL, "-root", rootDir, "-ensure-file", "-")
	out := bytes.NewBuffer(nil)
	cmd.Stdin = strings.NewReader(fmt.Sprintf("%s version:%s", key.Path, tag))
	cmd.Stdout = out
	cmd.Stderr = out
	if err := cmd.Run(); err != nil {
		if err := filesystem.RemoveAll(pkg.Directory()); err != nil {
			return fmt.Errorf("failed to clean up export directory: %w", err)
		}
		if err := os.Mkdir(pkg.Directory(), os.ModePerm); err != nil {
			return fmt.Errorf("failed to recreate package directory: %w", err)
		}
		return fmt.Errorf("%w: %s", err, out)
	}

	return nil
}
