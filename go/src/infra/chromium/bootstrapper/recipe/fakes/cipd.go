// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package fakes

import (
	"context"
	"fmt"
	"infra/chromium/bootstrapper/recipe"
	"io/ioutil"
	"os"
	"path/filepath"

	"go.chromium.org/luci/cipd/common"
)

// // FileRevId is an identifier for a file at a given git revision.
// type FileRevId struct {
// 	// Revision is the git revision.
// 	Revision string
// 	// Path is the path to the file.
// 	Path string
// }

// // Project is the fake data for a gitiles project.
// type Project struct {
// 	// Refs maps refs to their revision.
// 	//
// 	// Missing keys will have a default revision computed. An empty string value
// 	// indicates that the ref does not exist.
// 	Refs map[string]string

// 	// Files maps file revision IDs to the contents.
// 	//
// 	// Missing keys indicate the file does not exist at the revision.
// 	Files map[FileRevId]*string
// }

// // Contents converts a string to the form required for values of Project.Files.
// func Contents(contents string) *string {
// 	return &contents
// }

// // Host is the fake data for a gitiles host.
// type Host struct {
// 	// Projects maps project names to their details.
// 	//
// 	// Missing keys will have a default fake project. A nil value indicates the
// 	// the project does not exist.
// 	Projects map[string]*Project
// }

// type rpcClient struct {
// 	hostname string
// 	gitiles  *Host
// }

type Bundle struct {
	Contents map[string]string
}

type Package struct {
	Refs    map[string]string
	Bundles map[string]*Bundle
}

type cipdClient struct {
	cipdRoot string
	packages map[string]*Package
}

func Factory(packages map[string]*Package) recipe.CipdClientFactory {
	return func(ctx context.Context, cipdRoot string) (recipe.CipdClient, error) {
		return &cipdClient{cipdRoot: cipdRoot, packages: packages}, nil
	}
}

func (c *cipdClient) getPackage(packageName string) (*Package, error) {
	if pkg, ok := c.packages[packageName]; ok {
		if pkg == nil {
			return nil, fmt.Errorf("unknown package %#v", packageName)
		}
		return pkg, nil
	}
	return &Package{}, nil
}

func (c *cipdClient) ResolveVersion(ctx context.Context, packageName, version string) (common.Pin, error) {
	pkg, err := c.getPackage(packageName)
	if err != nil {
		return common.Pin{}, err
	}
	instanceId, ok := pkg.Refs[version]
	if !ok {
		instanceId = fmt.Sprintf("fake-instance-id|%s|%s", packageName, version)
	} else if instanceId == "" {
		return common.Pin{}, fmt.Errorf("unknown version %#v of package %#v", version, packageName)
	}
	return common.Pin{PackageName: packageName, InstanceID: instanceId}, nil
}

func (c *cipdClient) FetchAndDeployInstance(ctx context.Context, subdir string, pin common.Pin, maxThreads int) error {
	pkg, err := c.getPackage(pin.PackageName)
	if err != nil {
		return err
	}
	bundle, ok := pkg.Bundles[pin.InstanceID]
	if !ok {
		bundle = &Bundle{}
	} else if bundle == nil {
		return fmt.Errorf("unknown instance ID %#v of package %#v", pin.InstanceID, pin.PackageName)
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
