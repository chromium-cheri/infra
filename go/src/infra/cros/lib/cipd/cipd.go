// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cipd

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/hardcoded/chromeinfra"
)

// Info represents cipd related info.
type Info struct {
	Version       string
	IsInitialized bool
	Path          string
	Package       string
}

// Validate validates required cipd info.
func (ci *Info) Validate(ctx context.Context) error {
	if ci.Version == "" {
		logging.Infof(ctx, "cros-tool-runner cipd version is missing")
		return fmt.Errorf("cros-tool-runner cipd version is required!")
	}

	return nil
}

// Initialize initializes Ctr.
func (ci *Info) Initialize(ctx context.Context) error {
	if ci.IsInitialized {
		log.Printf("CIPD: %s:%s already initilized. Skipped ...\n", ci.Package, ci.Version)
		return nil
	}

	// Validation
	if err := ci.Validate(ctx); err != nil {
		return errors.Annotate(err, "Ctr validation error: ").Err()
	}

	// Ensure CTR
	if err := ci.ensure(ctx); err != nil {
		return errors.Annotate(err, "Ctr ensure error: ").Err()
	}

	logging.Infof(ctx, "CIPD initialization succeeded.")
	ci.IsInitialized = true
	return nil
}

// ensure ensures the cipd binary is locally available.
func (ci *Info) ensure(ctx context.Context) error {
	if ci.Package == "" {
		return errors.Reason("Cannot ensure cipd with empty package.").Err()
	}

	path, err := os.Executable()
	if err != nil {
		return errors.Annotate(err, "error getting path for current executable: ").Err()
	}

	cipdRoot := filepath.Dir(path)
	cipdHost := chromeinfra.CIPDServiceURL
	authOpts := chromeinfra.DefaultAuthOptions()
	cipdClient, err := CreateCIPDClient(ctx, authOpts, cipdHost, cipdRoot)
	if err != nil {
		return errors.Annotate(err, "error creating CIPD client: ").Err()
	}

	_, err = EnsureCIPDPackage(
		ctx,
		cipdClient,
		authOpts,
		cipdHost,
		ci.Package,
		ci.Version,
		"")
	if err != nil {
		return errors.Annotate(err, "CIPD ensure package error: ").Err()
	}

	ci.Path = filepath.Join(cipdRoot, "cros-tool-runner")
	return nil
}
