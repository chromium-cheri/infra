// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package bootstrap

import (
	"context"
	"fmt"

	"infra/chromium/bootstrapper/gitiles"
	"infra/chromium/bootstrapper/recipe"

	buildbucketpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/luciexe/exe"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"
)

// Bootstrapper reads the $bootstrap properties and communicates with external
// services to prepare the bootstrapped recipe to run.
type Bootstrapper struct {
	commit     *buildbucketpb.GitilesCommit
	properties *BootstrapProperties
}

// NewBootstrapper creates a new Bootstrapper, returning an error if the
// $bootstrap property on the build is missing or invalid.
func NewBootstrapper(build *buildbucketpb.Build) (*Bootstrapper, error) {
	bootstrapProperties := &BootstrapProperties{}
	properties := build.GetInput().GetProperties()
	if properties == nil {
		properties = &structpb.Struct{}
	}
	if err := exe.ParseProperties(properties, map[string]interface{}{
		"$bootstrap": bootstrapProperties,
	}); err != nil {
		return nil, errors.Annotate(err, "failed to parse $bootstrap property").Err()
	}

	if err := validate(bootstrapProperties, "$bootstrap"); err != nil {
		return nil, errors.Annotate(err, "failed to validate $bootstrap property").Err()
	}

	return &Bootstrapper{proto.Clone(build.Input.GitilesCommit).(*buildbucketpb.GitilesCommit), bootstrapProperties}, nil
}

// GetBootstrappedProperties gets the properties that should be set for the
// bootstrapped recipe.
//
// The properties will be composed of multiple elements:
//   * The properties read from the properties file identified by the
//     config_project and properties_file fields of the build's $bootstrap
//     property.
//   * The recipe property will be set to the value of the recipe field of the
//     build's $bootstrap property.
//   * The $build/chromium_bootstrap property will be set with information about
//     the bootstrapping process that the bootstrapped recipe can use to ensure
//     it operates in a manner that is consistent with the bootstrapping
//     process. See chromium_bootstrap.proto for more information.
func (b *Bootstrapper) GetBootstrappedProperties(ctx context.Context, gitilesClient *gitiles.Client) (*structpb.Struct, error) {
	modProperties := &ChromiumBootstrapModuleProperties{}
	var configCommit *buildbucketpb.GitilesCommit

	switch config := b.properties.ConfigProject.(type) {
	case *BootstrapProperties_TopLevelProject_:
		topLevel := config.TopLevelProject
		configCommit = b.matchGitilesCommit(topLevel.Repo)
		if configCommit == nil {
			configCommit = &buildbucketpb.GitilesCommit{
				Host:    topLevel.Repo.Host,
				Project: topLevel.Repo.Project,
				Ref:     topLevel.Ref,
			}
		}

	default:
		panic(fmt.Sprintf("config_project handling for type %T is not implemented", config))
	}

	if err := b.resolveCommitId(ctx, gitilesClient, configCommit); err != nil {
		return nil, errors.Annotate(err, "failed to resolve ID for config commit: <%s>", configCommit.String()).Err()
	}
	modProperties.Commits = append(modProperties.Commits, configCommit)

	contents, err := gitilesClient.DownloadFile(ctx, configCommit.Host, configCommit.Project, configCommit.Id, b.properties.PropertiesFile)
	if err != nil {
		return nil, errors.Annotate(err, "failed to get %s/%s/+/%s/%s", configCommit.Host, configCommit.Project, configCommit.Id, b.properties.PropertiesFile).Err()
	}

	properties := &structpb.Struct{}
	if err := protojson.Unmarshal([]byte(contents), properties); err != nil {
		return nil, errors.Annotate(err, "failed to unmarshall builder properties file: <%s>", contents).Err()
	}
	if err := exe.WriteProperties(properties, map[string]interface{}{
		"$build/chromium_bootstrap": modProperties,
	}); err != nil {
		return nil, errors.Annotate(err, "failed to write out properties for chromium_bootstrap module: <%s>", modProperties.String()).Err()
	}
	properties.Fields["recipe"] = structpb.NewStringValue(b.properties.Recipe)

	return properties, nil
}

func (b *Bootstrapper) resolveCommitId(ctx context.Context, gitilesClient *gitiles.Client, commit *buildbucketpb.GitilesCommit) error {
	if commit.Id == "" {
		revision, err := gitilesClient.FetchLatestRevision(ctx, commit.Host, commit.Project, commit.Ref)
		if err != nil {
			return err
		}
		commit.Id = revision
	}
	return nil
}

func (b *Bootstrapper) matchGitilesCommit(repo *GitilesRepo) *buildbucketpb.GitilesCommit {
	commit := b.commit
	if commit == nil || commit.Host != repo.Host || commit.Project != repo.Project {
		return nil
	}
	return commit
}

// SetupRecipe fetches the CIPD bundle identified by the recipe_package field of
// the build's $bootstrap property and returns the path to the recipes.py
// script.
func (b *Bootstrapper) SetupRecipe(ctx context.Context, recipeClient *recipe.Client) (string, error) {
	return recipeClient.SetupRecipe(ctx, b.properties.RecipePackage.Name, b.properties.RecipePackage.Version)
}
