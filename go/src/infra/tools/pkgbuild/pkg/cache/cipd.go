// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package cache

import (
	"context"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"infra/libs/cipkg_new/base/actions"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/system/filesystem"
)

type CIPDCache struct {
	serviceURL string
}

// CIPDCache provides a prebuild hook for cipkg base builder. It will check
// the cipd service before build the package locallly.
func NewCIPDCache(serviceURL string) *CIPDCache {
	return &CIPDCache{
		serviceURL: serviceURL,
	}
}

func (c *CIPDCache) PreBuild(ctx context.Context, pkg actions.Package) error {
	if err := pkg.Handler.Build(func() error {
		return c.cipdExport(ctx, pkg)
	}); err == nil {
		logging.Infof(ctx, "cipd storage: copied from cached: %s", pkg.PackageID)
	} else {
		logging.Debugf(ctx, "cipd storage: not cached: %s: %v", pkg.PackageID, err)
	}
	return nil
}

func (c *CIPDCache) cipdExport(ctx context.Context, pkg actions.Package) error {
	m := pkg.Action.Metadata
	if m.CacheKey == "" {
		return fmt.Errorf("no cache key available")
	}

	key, err := url.Parse(m.CacheKey)
	if err != nil {
		return fmt.Errorf("failed to parse cache key")
	}

	rootDir := pkg.Handler.OutputDirectory()
	if d := key.Query().Get("subdir"); d != "" {
		rootDir = filepath.Join(rootDir, d)
	}

	tag := pkg.DerivationID
	if t := key.Query().Get("tag"); t != "" {
		tag = t
	}

	cmd := actions.CIPDCommand(ctx, "export", "-service-url", c.serviceURL, "-root", rootDir, "-ensure-file", "-")
	cmd.Stdin = strings.NewReader(fmt.Sprintf("%s version:%s", key.Path, tag))
	if err := cmd.Run(); err != nil {
		if err := filesystem.RemoveAll(pkg.Handler.OutputDirectory()); err != nil {
			return fmt.Errorf("failed to clean up export directory: %w", err)
		}
		return err
	}

	return nil
}
