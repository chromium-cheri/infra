// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package bootstrap

import (
	"context"
	"infra/chromium/bootstrapper/gitiles"
	gf "infra/chromium/bootstrapper/gitiles/fakes"
	"infra/chromium/bootstrapper/recipe"
	rf "infra/chromium/bootstrapper/recipe/fakes"
	"path/filepath"
	"testing"

	structpb "github.com/golang/protobuf/ptypes/struct"
	. "github.com/smartystreets/goconvey/convey"
	buildbucketpb "go.chromium.org/luci/buildbucket/proto"
	. "go.chromium.org/luci/common/testing/assertions"
	"go.chromium.org/luci/luciexe/exe"
	"google.golang.org/protobuf/encoding/protojson"
)

func setBootstrapProperties(build *buildbucketpb.Build, propsJson string) {
	props := &structpb.Struct{}
	if err := protojson.Unmarshal([]byte(propsJson), props); err != nil {
		panic(err)
	}
	if err := exe.WriteProperties(build.Input.Properties, map[string]interface{}{
		"$bootstrap": props,
	}); err != nil {
		panic(err)
	}
}

func getBootstrapper(build *buildbucketpb.Build) *Bootstrapper {
	bootstrapper, err := NewBootstrapper(build)
	if err != nil {
		panic(err)
	}
	return bootstrapper
}

func TestBootstrapper(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	Convey("Bootstrapper", t, func() {
		build := &buildbucketpb.Build{
			Input: &buildbucketpb.Build_Input{
				Properties: &structpb.Struct{},
			},
		}

		Convey("NewBootstrapper", func() {

			Convey("fails for missing $bootstrap", func() {
				bootstrapper, err := NewBootstrapper(build)

				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, "none of the config_project fields in $bootstrap is set")
				So(bootstrapper, ShouldBeNil)
			})

			Convey("fails for incorrectly typed $bootstrap", func() {
				setBootstrapProperties(build, `{"foo": "bar"}`)

				bootstrapper, err := NewBootstrapper(build)

				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, `unknown field "foo"`)
				So(bootstrapper, ShouldBeNil)
			})

			Convey("fails for invalid $bootstrap", func() {
				setBootstrapProperties(build, "{}")

				bootstrapper, err := NewBootstrapper(build)

				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, "none of the config_project fields in $bootstrap is set")
				So(bootstrapper, ShouldBeNil)
			})

			Convey("returns bootstrapper for well-formed $bootstrap", func() {
				setBootstrapProperties(build, `{
					"top_level_project": {
						"repo": {
							"host": "chromium.googlesource.com",
							"project": "top/level"
						},
						"ref": "refs/heads/top-level"
					},
					"properties_file": "infra/config/fake-bucket/fake-builder/properties.textpb",
					"recipe_package": {
						"name": "fake-package",
						"version": "fake-version"
					},
					"recipe": "fake-recipe"
				}`)

				bootstrapper, err := NewBootstrapper(build)

				So(err, ShouldBeNil)
				So(bootstrapper, ShouldNotBeNil)
			})

		})

		Convey("GetBootstrappedProperties", func() {
			topLevelProject := &gf.Project{
				Refs:  map[string]string{},
				Files: map[gf.FileRevId]*string{},
			}

			ctx := gitiles.UseGitilesClientFactory(ctx, gf.Factory(map[string]*gf.Host{
				"chromium.googlesource.com": {
					Projects: map[string]*gf.Project{
						"top/level": topLevelProject,
					},
				},
			}))
			gitilesClient := gitiles.NewClient(ctx)

			Convey("fails", func() {
				setBootstrapProperties(build, `{
					"top_level_project": {
						"repo": {
							"host": "chromium.googlesource.com",
							"project": "top/level"
						},
						"ref": "refs/heads/top-level"
					},
					"properties_file": "infra/config/fake-bucket/fake-builder/properties.textpb",
					"recipe_package": {
						"name": "fake-package",
						"version": "fake-version"
					},
					"recipe": "fake-recipe"
				}`)

				Convey("if unable to get revision", func() {
					bootstrapper := getBootstrapper(build)
					topLevelProject.Refs["refs/heads/top-level"] = ""

					properties, err := bootstrapper.GetBootstrappedProperties(ctx, gitilesClient)

					So(err, ShouldNotBeNil)
					So(properties, ShouldBeNil)
				})

				Convey("if unable to get file", func() {
					bootstrapper := getBootstrapper(build)
					topLevelProject.Refs["refs/heads/top-level"] = "top-level-top-level-head"
					topLevelProject.Files[gf.FileRevId{
						Revision: "top-level-top-level-head",
						Path:     "infra/config/fake-bucket/fake-builder/properties.textpb",
					}] = nil

					properties, err := bootstrapper.GetBootstrappedProperties(ctx, gitilesClient)

					So(err, ShouldNotBeNil)
					So(properties, ShouldBeNil)
				})

				Convey("if the properties file is invalid", func() {
					bootstrapper := getBootstrapper(build)
					topLevelProject.Refs["refs/heads/top-level"] = "top-level-top-level-head"
					topLevelProject.Files[gf.FileRevId{
						Revision: "top-level-top-level-head",
						Path:     "infra/config/fake-bucket/fake-builder/properties.textpb",
					}] = gf.Contents("")

					properties, err := bootstrapper.GetBootstrappedProperties(ctx, gitilesClient)

					So(err, ShouldNotBeNil)
					So(properties, ShouldBeNil)
				})

			})

			Convey("with top_level_project set", func() {
				setBootstrapProperties(build, `{
					"top_level_project": {
						"repo": {
							"host": "chromium.googlesource.com",
							"project": "top/level"
						},
						"ref": "refs/heads/top-level"
					},
					"properties_file": "infra/config/fake-bucket/fake-builder/properties.textpb",
					"recipe_package": {
						"name": "fake-package",
						"version": "fake-version"
					},
					"recipe": "fake-recipe"
				}`)

				Convey("with gitiles commit", func() {

					Convey("for top level project", func() {

						Convey("without id gets properties from commit ref", func() {
							build.Input.GitilesCommit = &buildbucketpb.GitilesCommit{
								Host:    "chromium.googlesource.com",
								Project: "top/level",
								Ref:     "refs/heads/some-branch",
							}
							bootstrapper := getBootstrapper(build)
							topLevelProject.Refs["refs/heads/some-branch"] = "top-level-some-branch-head"
							topLevelProject.Files[gf.FileRevId{
								Revision: "top-level-some-branch-head",
								Path:     "infra/config/fake-bucket/fake-builder/properties.textpb",
							}] = gf.Contents(`{
								"$build/baz": {
									"quux": "quuz"
								},
								"foo": "bar"
							}`)

							properties, err := bootstrapper.GetBootstrappedProperties(ctx, gitilesClient)

							So(err, ShouldBeNil)
							So(properties, ShouldResembleProtoJSON, `{
								"$build/chromium_bootstrap": {
									"commits": [
										{
											"host": "chromium.googlesource.com",
											"project": "top/level",
											"ref": "refs/heads/some-branch",
											"id": "top-level-some-branch-head"
										}
									]
								},
								"$build/baz": {
									"quux": "quuz"
								},
								"foo": "bar",
								"recipe": "fake-recipe"
							}`)
						})

						Convey("with id gets properties from commit revision", func() {
							build.Input.GitilesCommit = &buildbucketpb.GitilesCommit{
								Host:    "chromium.googlesource.com",
								Project: "top/level",
								Ref:     "refs/heads/some-branch",
								Id:      "top-level-revision",
							}
							bootstrapper := getBootstrapper(build)
							topLevelProject.Files[gf.FileRevId{
								Revision: "top-level-revision",
								Path:     "infra/config/fake-bucket/fake-builder/properties.textpb",
							}] = gf.Contents(`{
								"$build/baz": {
									"quux": "quuz"
								},
								"foo": "bar"
							}`)

							properties, err := bootstrapper.GetBootstrappedProperties(ctx, gitilesClient)

							So(err, ShouldBeNil)
							So(properties, ShouldResembleProtoJSON, `{
								"$build/chromium_bootstrap": {
									"commits": [
										{
											"host": "chromium.googlesource.com",
											"project": "top/level",
											"ref": "refs/heads/some-branch",
											"id": "top-level-revision"
										}
									]
								},
								"$build/baz": {
									"quux": "quuz"
								},
								"foo": "bar",
								"recipe": "fake-recipe"
							}`)
						})

					})

					Convey("for another project gets properties from top level ref", func() {
						build.Input.GitilesCommit = &buildbucketpb.GitilesCommit{
							Host:    "chromium.googlesource.com",
							Project: "unrelated",
							Ref:     "refs/heads/irrelevant",
						}
						bootstrapper := getBootstrapper(build)
						topLevelProject.Refs["refs/heads/top-level"] = "top-level-top-level-head"
						topLevelProject.Files[gf.FileRevId{
							Revision: "top-level-top-level-head",
							Path:     "infra/config/fake-bucket/fake-builder/properties.textpb",
						}] = gf.Contents(`{
							"$build/baz": {
								"quux": "quuz"
							},
							"foo": "bar"
						}`)

						properties, err := bootstrapper.GetBootstrappedProperties(ctx, gitilesClient)

						So(err, ShouldBeNil)
						So(properties, ShouldResembleProtoJSON, `{
							"$build/chromium_bootstrap": {
								"commits": [
									{
										"host": "chromium.googlesource.com",
										"project": "top/level",
										"ref": "refs/heads/top-level",
										"id": "top-level-top-level-head"
									}
								]
							},
							"$build/baz": {
								"quux": "quuz"
							},
							"foo": "bar",
							"recipe": "fake-recipe"
						}`)
					})
				})

				Convey("with neither gitiles commit nor gerrit change gets properties from top level ref", func() {
					bootstrapper := getBootstrapper(build)
					topLevelProject.Refs["refs/heads/top-level"] = "top-level-top-level-head"
					topLevelProject.Files[gf.FileRevId{
						Revision: "top-level-top-level-head",
						Path:     "infra/config/fake-bucket/fake-builder/properties.textpb",
					}] = gf.Contents(`{
						"$build/baz": {
							"quux": "quuz"
						},
						"foo": "bar"
					}`)

					properties, err := bootstrapper.GetBootstrappedProperties(ctx, gitilesClient)

					So(err, ShouldBeNil)
					So(properties, ShouldResembleProtoJSON, `{
						"$build/chromium_bootstrap": {
							"commits": [
								{
									"host": "chromium.googlesource.com",
									"project": "top/level",
									"ref": "refs/heads/top-level",
									"id": "top-level-top-level-head"
								}
							]
						},
						"$build/baz": {
							"quux": "quuz"
						},
						"foo": "bar",
						"recipe": "fake-recipe"
					}`)
				})

			})

		})

		Convey("SetupRecipe", func() {

			pkg := &rf.Package{
				Refs:    map[string]string{},
				Bundles: map[string]*rf.Bundle{},
			}

			cipdRoot := t.TempDir()
			ctx := recipe.UseCipdClientFactory(ctx, rf.Factory(map[string]*rf.Package{
				"fake-package": pkg,
			}))
			recipeClient, err := recipe.NewClient(ctx, cipdRoot)
			if err != nil {
				panic(err)
			}

			setBootstrapProperties(build, `{
				"top_level_project": {
					"repo": {
						"host": "fake-host",
						"project": "fake-project"
					},
					"ref": "fake-ref"
				},
				"properties_file": "fake-properties-file",
				"recipe_package": {
					"name": "fake-package",
					"version": "fake-version"
				},
				"recipe": "fake-recipe"
			}`)
			bootstrapper := getBootstrapper(build)

			Convey("returns the command to invoke recipes.py", func() {
				recipesPyPath, err := bootstrapper.SetupRecipe(ctx, recipeClient)

				So(err, ShouldBeNil)
				So(recipesPyPath, ShouldResemble, filepath.Join(cipdRoot, "fake-package", "recipes.py"))
			})

		})

	})
}
