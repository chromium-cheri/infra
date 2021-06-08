// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package fakes

import (
	"context"
	"infra/chromium/bootstrapper/recipe"
	"io/ioutil"
	"path/filepath"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/cipd/common"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/structpb"
)

// func shouldBeFileWithContents(actual interface{}, expected ...interface{}) string {

// }

// func ShouldContain(actual interface{}, expected ...interface{}) string {
// 	if fail := need(1, expected); fail != success {
// 		return fail
// 	}

// 	if matchError := oglematchers.Contains(expected[0]).Matches(actual); matchError != nil {
// 		typeName := reflect.TypeOf(actual)

// 		if fmt.Sprintf("%v", matchError) == "which is not a slice or array" {
// 			return fmt.Sprintf(shouldHaveBeenAValidCollection, typeName)
// 		}
// 		return fmt.Sprintf(shouldHaveContained, typeName, expected[0])
// 	}
// 	return success
// }

func TestCipdClient(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	Convey("cipdClient", t, func() {

		Convey("ResolveVersion", func() {

			Convey("returns an instance ID by default", func() {
				client, _ := Factory(nil)(ctx, "fake-root")

				pin, err := client.ResolveVersion(ctx, "fake-package", "fake-version")

				So(err, ShouldBeNil)
				So(pin.PackageName, ShouldEqual, "fake-package")
				So(pin.InstanceID, ShouldNotBeEmpty)
			})

			Convey("fails for a nil package", func() {
				client, _ := Factory(map[string]*Package{
					"fake-package": nil,
				})(ctx, "fake-root")

				pin, err := client.ResolveVersion(ctx, "fake-package", "fake-version")

				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, "unknown package")
				So(pin.PackageName, ShouldBeEmpty)
				So(pin.InstanceID, ShouldBeEmpty)
			})

			Convey("fails for an empty instance ID", func() {
				client, _ := Factory(map[string]*Package{
					"fake-package": {
						Refs: map[string]string{
							"fake-version": "",
						},
					},
				})(ctx, "fake-root")

				pin, err := client.ResolveVersion(ctx, "fake-package", "fake-version")

				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, "unknown version")
				So(pin.PackageName, ShouldBeEmpty)
				So(pin.InstanceID, ShouldBeEmpty)
			})

			Convey("returns pin for provided instance ID", func() {
				client, _ := Factory(map[string]*Package{
					"fake-package": {
						Refs: map[string]string{
							"fake-version": "fake-instance-id",
						},
					},
				})(ctx, "fake-root")

				pin, err := client.ResolveVersion(ctx, "fake-package", "fake-version")

				So(err, ShouldBeNil)
				So(pin.PackageName, ShouldEqual, "fake-package")
				So(pin.InstanceID, ShouldEqual, "fake-instance-id")
			})

		})

		Convey("FetchAndDeployInstance", func() {

			cipdRoot := t.TempDir()

			Convey("produces valid infra/config/recipes.cfg by default", func() {
				client, _ := Factory(nil)(ctx, cipdRoot)

				err := client.FetchAndDeployInstance(ctx, "fake-subdir", common.Pin{PackageName: "fake-package", InstanceID: "fake-instance-id"}, 0)

				So(err, ShouldBeNil)
				recipesCfgPath := filepath.Join(cipdRoot, "fake-subdir", "infra", "config", "recipes.cfg")
				contents, err2 := ioutil.ReadFile(recipesCfgPath)
				So(err2, ShouldBeNil)
				recipesCfg := &structpb.Struct{}
				err3 := protojson.Unmarshal(contents, recipesCfg)
				So(err3, ShouldBeNil)
			})

			Convey("fails for a nil package", func() {
				client, _ := Factory(map[string]*Package{
					"fake-package": nil,
				})(ctx, cipdRoot)

				err := client.FetchAndDeployInstance(ctx, "fake-subdir", common.Pin{PackageName: "fake-package", InstanceID: "fake-instance-id"}, 0)

				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, "unknown package")
			})

			Convey("fails for a nil bundle", func() {
				client, _ := Factory(map[string]*Package{
					"fake-package": {
						Bundles: map[string]*Bundle{
							"fake-instance-id": nil,
						},
					},
				})(ctx, cipdRoot)

				err := client.FetchAndDeployInstance(ctx, "fake-subdir", common.Pin{PackageName: "fake-package", InstanceID: "fake-instance-id"}, 0)

				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, "unknown instance ID")
			})

			Convey("deploys specified files", func() {
				client, _ := Factory(map[string]*Package{
					"fake-package": {
						Bundles: map[string]*Bundle{
							"fake-instance-id": {
								Contents: map[string]string{
									"infra/config/recipes.cfg": "fake-recipes.cfg",
									"recipe/foo.py":            "fake-recipe-foo",
								},
							},
						},
					},
				})(ctx, cipdRoot)

				err := client.FetchAndDeployInstance(ctx, "fake-subdir", common.Pin{PackageName: "fake-package", InstanceID: "fake-instance-id"}, 0)

				So(err, ShouldBeNil)
				contents, err2 := ioutil.ReadFile(filepath.Join(cipdRoot, "fake-subdir", "infra", "config", "recipes.cfg"))
				So(err2, ShouldBeNil)
				So(string(contents), ShouldEqual, "fake-recipes.cfg")
				contents2, err3 := ioutil.ReadFile(filepath.Join(cipdRoot, "fake-subdir", "recipe", "foo.py"))
				So(err3, ShouldBeNil)
				So(string(contents2), ShouldEqual, "fake-recipe-foo")
			})

		})

	})
}

func TestIntegration(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	Convey("recipe using fake CIPD client", t, func() {

		cipdRoot := t.TempDir()

		ctx := recipe.UseCipdClientFactory(ctx, Factory(nil))

		Convey("succeeds when calling SetupRecipe", func() {
			client, err := recipe.NewClient(ctx, cipdRoot)
			if err != nil {
				panic(err)
			}

			recipesPyPath, err := client.SetupRecipe(ctx, "fake-package", "fake-version")

			So(err, ShouldBeNil)
			So(recipesPyPath, ShouldNotBeEmpty)
		})

	})
}
