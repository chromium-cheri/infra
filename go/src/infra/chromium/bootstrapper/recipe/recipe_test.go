// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package recipe

import (
	"context"
	"errors"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/cipd/common"
)

type fakeCipdClient struct {
	resolveVersion         func(context.Context, string, string) (common.Pin, error)
	fetchAndDeployInstance func(context.Context, string, common.Pin, int) error
}

func (f *fakeCipdClient) ResolveVersion(ctx context.Context, packageName, version string) (common.Pin, error) {
	resolveVersion := f.resolveVersion
	if resolveVersion != nil {
		return resolveVersion(ctx, packageName, version)
	}
	return common.Pin{
		PackageName: packageName,
		InstanceID:  "fake-instance-id",
	}, nil
}

func (f *fakeCipdClient) FetchAndDeployInstance(ctx context.Context, subdir string, pin common.Pin, maxThreads int) error {
	fetchAndDeployInstance := f.fetchAndDeployInstance
	if fetchAndDeployInstance != nil {
		return fetchAndDeployInstance(ctx, subdir, pin, maxThreads)
	}
	return nil
}

func factoryForRecipesCfg(contents string) CipdClientFactory {
	return func(ctx context.Context, cipdRoot string) (CipdClient, error) {
		return &fakeCipdClient{
			fetchAndDeployInstance: func(c context.Context, s string, p common.Pin, i int) error {
				configDirPath := filepath.Join(cipdRoot, "fake-package", "infra", "config")
				if err := os.MkdirAll(configDirPath, os.ModePerm); err != nil {
					panic(err)
				}
				if err := ioutil.WriteFile(filepath.Join(configDirPath, "recipes.cfg"), []byte(contents), os.ModePerm); err != nil {
					panic(err)
				}
				return nil
			},
		}, nil
	}
}

func TestClient(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	Convey("Client", t, func() {

		Convey("NewClient", func() {

			Convey("fails if client factory fails", func() {
				factory := func(ctx context.Context, cipdRoot string) (CipdClient, error) {
					return &fakeCipdClient{}, nil
				}
				ctx := UseCipdClientFactory(ctx, factory)

				client, err := NewClient(ctx, "fake-root")

				So(err, ShouldBeNil)
				So(client, ShouldNotBeNil)
			})

			Convey("succeeds if factory succeeds", func() {
				factory := func(ctx context.Context, cipdRoot string) (CipdClient, error) {
					return nil, errors.New("test factory failure")
				}
				ctx := UseCipdClientFactory(ctx, factory)

				client, err := NewClient(ctx, "fake-root")

				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldEqual, "test factory failure")
				So(client, ShouldBeNil)
			})

		})

		Convey("SetupRecipe", func() {

			cipdRoot := t.TempDir()

			Convey("fails if resolving version fails", func() {
				factory := func(ctx context.Context, cipdRoot string) (CipdClient, error) {
					return &fakeCipdClient{resolveVersion: func(ctx context.Context, packageName, version string) (common.Pin, error) {
						return common.Pin{}, errors.New("test ResolveVersion failure")
					}}, nil
				}
				ctx := UseCipdClientFactory(ctx, factory)
				client, _ := NewClient(ctx, cipdRoot)

				recipesPyPath, err := client.SetupRecipe(ctx, "fake-package", "fake-version")

				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldEqual, "test ResolveVersion failure")
				So(recipesPyPath, ShouldBeEmpty)
			})

			Convey("fails if fetching and deploying instance fails", func() {
				factory := func(ctx context.Context, cipdRoot string) (CipdClient, error) {
					return &fakeCipdClient{fetchAndDeployInstance: func(ctx context.Context, subdir string, pin common.Pin, maxThreads int) error {
						return errors.New("test FetchAndDeployInstance failure")
					}}, nil
				}
				ctx := UseCipdClientFactory(ctx, factory)
				client, _ := NewClient(ctx, cipdRoot)

				recipesPyPath, err := client.SetupRecipe(ctx, "fake-package", "fake-version")

				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldEqual, "test FetchAndDeployInstance failure")
				So(recipesPyPath, ShouldBeEmpty)
			})

			Convey("fails if reading recipes.cfg fails", func() {
				factory := func(ctx context.Context, cipdRoot string) (CipdClient, error) {
					return &fakeCipdClient{}, nil
				}
				ctx := UseCipdClientFactory(ctx, factory)
				client, _ := NewClient(ctx, cipdRoot)

				recipesPyPath, err := client.SetupRecipe(ctx, "fake-package", "fake-version")

				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, "no such file")
				So(recipesPyPath, ShouldBeEmpty)
			})

			Convey("fails if unmarshalling recipes.cfg fails", func() {
				ctx := UseCipdClientFactory(ctx, factoryForRecipesCfg("invalid-recipes.cfg"))
				client, _ := NewClient(ctx, cipdRoot)

				recipesPyPath, err := client.SetupRecipe(ctx, "fake-package", "fake-version")

				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, "invalid value")
				So(recipesPyPath, ShouldBeEmpty)
			})

			Convey("returns path to recipes.py", func() {

				Convey("with default recipe path", func() {
					ctx := UseCipdClientFactory(ctx, factoryForRecipesCfg("{}"))
					client, _ := NewClient(ctx, cipdRoot)

					recipesPyPath, err := client.SetupRecipe(ctx, "fake-package", "fake-version")

					So(err, ShouldBeNil)
					So(recipesPyPath, ShouldEqual, filepath.Join(cipdRoot, "fake-package", "recipes.py"))
				})

				Convey("with explicit recipes path", func() {
					ctx := UseCipdClientFactory(ctx, factoryForRecipesCfg(`{
						"recipes_path": "recipes"
					}`))
					client, _ := NewClient(ctx, cipdRoot)

					recipesPyPath, err := client.SetupRecipe(ctx, "fake-package", "fake-version")

					So(err, ShouldBeNil)
					So(recipesPyPath, ShouldEqual, filepath.Join(cipdRoot, "fake-package", "recipes", "recipes.py"))
				})

			})

		})

	})
}
