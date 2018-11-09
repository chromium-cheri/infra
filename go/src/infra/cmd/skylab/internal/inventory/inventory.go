// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package inventory implements fetching Skylab inventory information.
package inventory

import (
	"io/ioutil"
	"os"
	"path/filepath"

	"go.chromium.org/luci/common/errors"

	"infra/cmd/skylab/internal/git"
	"infra/libs/skylab/inventory"
)

const inventoryRepoURL = "https://chrome-internal.googlesource.com/chromeos/infra_internal/skylab_inventory"

// Data contains both the lab and infrastructure data.
type Data struct {
	Lab            *inventory.Lab
	Infrastructure *inventory.Infrastructure
}

// Fetch fetches and loads the inventory data.
func Fetch() (Data, error) {
	// Download inventory.
	d, err := ioutil.TempDir("", "skylab-inventory")
	if err != nil {
		return Data{}, errors.Annotate(err, "failed to fetch inventory").Err()
	}
	defer os.RemoveAll(d)
	if err := git.Clone(inventoryRepoURL, d, git.CloneOption{Depth: 1}); err != nil {
		return Data{}, errors.Annotate(err, "failed to fetch inventory").Err()
	}

	// Load inventory data.
	dd := dataDir(d)
	lab, err := inventory.LoadLab(dd)
	if err != nil {
		return Data{}, errors.Annotate(err, "failed to fetch inventory").Err()
	}
	infra, err := inventory.LoadInfrastructure(dd)
	if err != nil {
		return Data{}, errors.Annotate(err, "failed to fetch inventory").Err()
	}
	return Data{
		Lab:            lab,
		Infrastructure: infra,
	}, nil
}

// dataDir returns the path to the data directory given
// the path to the repo working tree root.
func dataDir(d string) string {
	return filepath.Join(d, "data", "skylab")
}
