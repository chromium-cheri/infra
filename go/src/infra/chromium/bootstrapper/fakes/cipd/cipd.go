// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cipd

import (
	"context"
	"fmt"
	"infra/chromium/bootstrapper/recipe"
	"io/ioutil"
	"os"
	"path/filepath"

	"go.chromium.org/luci/cipd/common"
	"go.chromium.org/luci/common/errors"
)

// PackageInstance is the fake data for an instance of a package.
type PackageInstance struct {
	Contents map[string]string
}

// Package is the fake data for a package including its refs and all its
// instances.
type Package struct {
	Refs      map[string]string
	Instances map[string]*PackageInstance
}

type Client struct {
	cipdRoot string
	packages map[string]*Package
}

func Factory(packages map[string]*Package) recipe.CipdClientFactory {
	return func(ctx context.Context, cipdRoot string) (recipe.CipdClient, error) {
		return &Client{cipdRoot: cipdRoot, packages: packages}, nil
	}
}

func (c *Client) getPackage(packageName string) (*Package, error) {
	if pkg, ok := c.packages[packageName]; ok {
		if pkg == nil {
			return nil, errors.Reason("unknown package %#v", packageName).Err()
		}
		return pkg, nil
	}
	return &Package{}, nil
}

func (c *Client) ResolveVersion(ctx context.Context, packageName, version string) (common.Pin, error) {
	pkg, err := c.getPackage(packageName)
	if err != nil {
		return common.Pin{}, err
	}
	instanceId, ok := pkg.Refs[version]
	if !ok {
		instanceId = fmt.Sprintf("fake-instance-id|%s|%s", packageName, version)
	} else if instanceId == "" {
		return common.Pin{}, errors.Reason("unknown version %#v of package %#v", version, packageName).Err()
	}
	return common.Pin{PackageName: packageName, InstanceID: instanceId}, nil
}

func (c *Client) FetchAndDeployInstance(ctx context.Context, subdir string, pin common.Pin, maxThreads int) error {
	pkg, err := c.getPackage(pin.PackageName)
	if err != nil {
		return err
	}
	bundle, ok := pkg.Instances[pin.InstanceID]
	if !ok {
		bundle = &PackageInstance{}
	} else if bundle == nil {
		return errors.Reason("unknown instance ID %#v of package %#v", pin.InstanceID, pin.PackageName).Err()
	}
	recipeRoot := filepath.Join(c.cipdRoot, filepath.FromSlash(subdir))
	writeFile := func(path, contents string) {
		path = filepath.Join(recipeRoot, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(path), os.ModePerm); err != nil {
			panic(err)
		}
		if err := ioutil.WriteFile(path, []byte(contents), os.ModePerm); err != nil {
			panic(err)
		}
	}
	for path, contents := range bundle.Contents {
		writeFile(path, contents)
	}
	if _, ok := bundle.Contents["infra/config/recipes.cfg"]; !ok {
		writeFile("infra/config/recipes.cfg", "{}")
	}
	return nil
}
