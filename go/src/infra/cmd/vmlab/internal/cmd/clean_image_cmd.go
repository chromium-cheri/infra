// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/maruel/subcommands"

	"infra/libs/vmlab"
	"infra/libs/vmlab/api"
)

var CleanImageCmd = &subcommands.Command{
	UsageLine: "clean-image",
	ShortDesc: "clean up VM images in the GCP project",
	CommandRun: func() subcommands.CommandRun {
		c := &cleanImageRun{}
		c.cleanImageFlags.register(&c.Flags)
		return c
	},
}

type cleanImageFlags struct {
	dryRun bool
	wait   bool
	json   bool
}

func (c *cleanImageFlags) register(f *flag.FlagSet) {
	f.BoolVar(&c.dryRun, "dry-run", false, "Test run without really deleting images. Default is false.")
	f.BoolVar(&c.wait, "wait", false, "Wait for image delete operations to complete. Default is not to wait.")
	f.BoolVar(&c.json, "json", false, "Output json result.")
}

type cleanImageRun struct {
	subcommands.CommandRunBase
	cleanImageFlags
}

type cleanImageResult struct {
	Total   int
	Deleted []string
	Failed  []string
	Unknown []string
}

const (
	imageRetentionCQ         = time.Hour * 24 * 7
	imageRetentionPostsubmit = time.Hour * 24 * 14
	imageRetentionRelease    = time.Hour * 24 * 30
)

func (c *cleanImageRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	imageApi, err := vmlab.NewImageApi(api.ProviderId_CLOUDSDK)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Cannot get image api provider: %v\n", err)
	}

	result, err := cleanUpImages(imageApi, c.cleanImageFlags.dryRun, c.cleanImageFlags.wait)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to clean up images: %v\n", err)
		return 1
	}

	if c.cleanImageFlags.json {
		if jsonResult, err := json.Marshal(result); err != nil {
			fmt.Fprintf(os.Stderr, "BUG! Cannot convert output to json: %v\n", err)
		} else {
			fmt.Println(string(jsonResult))
		}
	} else {
		fmt.Printf("Total images: %d\n", result.Total)
		fmt.Println("Deleted images:")
		for _, imageName := range result.Deleted {
			fmt.Println(imageName)
		}
		fmt.Println("Failed to delete images:")
		for _, imageName := range result.Failed {
			fmt.Println(imageName)
		}
		fmt.Println("Unknown images:")
		for _, imageName := range result.Unknown {
			fmt.Println(imageName)
		}
	}

	if len(result.Failed) > 0 || len(result.Unknown) > 0 {
		return 1
	}

	return 0
}

// cleanUpImages cleans up images that exceed retention period. When `dryRun` is
// true it doesn't call image delete API. When `wait` is true it waits for image
// delete operations to complete. Returns deleted, failed to delete, unknown
// images in `cleanImageResult`.
func cleanUpImages(imageApi api.ImageApi, dryRun bool, wait bool) (cleanImageResult, error) {
	result := cleanImageResult{
		Total:   0,
		Deleted: []string{},
		Failed:  []string{},
		Unknown: []string{},
	}

	// Filter images created by vmlab CLI
	gceImages, err := imageApi.ListImages("labels.created-by:vmlab")
	if err != nil {
		return result, fmt.Errorf("Failed to list image: %v", err)
	}
	result.Total = len(gceImages)

	var imagesToDelete []api.GceImage
	for _, gceImage := range gceImages {
		buildType, ok := gceImage.Labels["build-type"]
		if !ok {
			result.Unknown = append(result.Unknown, gceImage.Name)
			continue
		}

		retention, err := getImageRetention(buildType)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to get retention period for %s: %v\n", gceImage.Name, err)
			result.Unknown = append(result.Unknown, gceImage.Name)
			continue
		}

		if time.Now().After(gceImage.TimeCreated.AsTime().Add(retention)) {
			imagesToDelete = append(imagesToDelete, gceImage)
		}
	}

	for _, gceImage := range imagesToDelete {
		if !dryRun {
			if err := imageApi.DeleteImage(gceImage.Name, wait); err != nil {
				result.Failed = append(result.Failed, gceImage.Name)
				continue
			}
		}
		result.Deleted = append(result.Deleted, gceImage.Name)
	}

	return result, nil
}

// getImageRetention returns retention period for a known image build type. For
// unknown build type it returns an error.
func getImageRetention(buildType string) (time.Duration, error) {
	switch buildType {
	case "cq":
		return imageRetentionCQ, nil
	case "postsubmit":
		return imageRetentionPostsubmit, nil
	case "release":
		return imageRetentionRelease, nil
	}
	return imageRetentionRelease, fmt.Errorf("Unknown build type %s", buildType)
}
