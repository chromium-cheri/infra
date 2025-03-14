// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package finders contains the implementations of the abstract finder interface.
package finders

import (
	"context"
	"fmt"
	"log"
	"path/filepath"

	"cloud.google.com/go/storage"
	"google.golang.org/protobuf/encoding/protojson"

	"go.chromium.org/chromiumos/config/go/test/api"
	finder "go.chromium.org/chromiumos/test/util/finder"

	"go.chromium.org/infra/cros/cmd/ctpv2-filters/test-finder/common"
)

const abGCSDir = "mobly_priv_artifacts/aosp_out"

var AndroidBuildMoblyFinderType = common.FinderHarness("AndroidBuildMobly")

// AndroidBuildMoblyFinder fetches test metadata for tests originating from AndroidBuild.
type AndroidBuildMoblyFinder struct {
	*common.AbstractFinder
}

func NewAndroidBuildMoblyFinder(ctx context.Context, req *api.InternalTestplan, log *log.Logger) *AndroidBuildMoblyFinder {
	absExec := common.NewAbstractFinder(ctx, req, AndroidBuildMoblyFinderType, log)
	return &AndroidBuildMoblyFinder{AbstractFinder: absExec}
}

func (ex *AndroidBuildMoblyFinder) FindTestsAB() (*api.InternalTestplan, error) {
	ex.Logger.Println("Searching for Android Build Mobly Tests...")
	matchingTests, err := matchTestsforAndroidBuildMobly(context.Background(), ex.Testplan, ex.Logger)
	if err != nil {
		ex.Logger.Println("unable to match test:", err)
	}
	ex.Logger.Printf("found matching tests: %v", matchingTests)

	// Translate the TC metadata schema into CTP testplan schema.
	ctpTestCases := common.TranslateTCMtoCTPTC(matchingTests)
	ex.Testplan.TestCases = append(ex.Testplan.TestCases, ctpTestCases...)
	common.AddFlexibleTFFlag(ex.Testplan)
	return ex.Testplan, nil
}

func matchTestsforAndroidBuildMobly(ctx context.Context, tp *api.InternalTestplan, log *log.Logger) ([]*api.TestCaseMetadata, error) {
	suites, err := common.TestSuiteFromTestplan(tp)
	if err != nil {
		return nil, fmt.Errorf("unable to convert testplan to suite: %w", err)
	}

	dir, err := fetchBuildDirectory(ctx, tp, log, abGCSDir)
	if err != nil {
		return nil, fmt.Errorf("unable to fetch artifact directory: %w", err)
	}

	src, err := GetAndroidBuildSourceData(context.Background(), log, abGCSDir, dir)
	if err != nil {
		return nil, fmt.Errorf("unable to fetch data from GCS: %w", err)
	}

	// Temporarily use to translate .json to TestMetadata proto.
	metadata := []*api.TestCaseMetadata{}
	for _, bytes := range src {
		req := &api.TestCaseMetadataList{}
		if err := protojson.Unmarshal(bytes, req); err != nil {
			// Just log for now.
			log.Printf("Failed to unmarshal data: %s, %v", string(bytes), err)
		}
		metadata = append(metadata, req.Values...)
	}

	log.Printf("Parsed AndroidBuild metadata: %v", metadata)
	return finder.MatchedTestsForSuites(metadata, suites)
}

func fetchBuildDirectory(ctx context.Context, tp *api.InternalTestplan, log *log.Logger, gcsBasePath string) (string, error) {
	// TODO: need a betteu
	buildID := ""
	dir, exists, err := PathOrLatest(ctx, gcsBasePath, buildID)
	if err != nil {
		return "", err
	}

	if !exists {
		log.Printf("Failed to find artifacts for build %q, falling back to %q", buildID, dir)
	}
	return dir, nil
}

func GetAndroidBuildSourceData(ctx context.Context, log *log.Logger, gcsBasePath string, dir string) ([][]byte, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("storage.NewClient: %w", err)
	}
	defer client.Close()

	bucketName, pf, err := common.ExtractBucketAndPrefixFromPath(gcsBasePath)
	if err != nil {
		return nil, err
	}

	fullPath := filepath.Join(pf, dir)
	log.Printf("Fetching artifacts from bucket: %s, path %s", bucketName, fullPath)

	bucket := client.Bucket(bucketName)

	data, err := common.PullAllFilesFromGcsDir(ctx, bucket, fullPath, ".json")
	if err != nil {
		return nil, err
	}
	return data, nil
}

func ObjectExists(ctx context.Context, bucket *storage.BucketHandle, object string) (bool, error) {
	if _, err := bucket.Object(object).Attrs(ctx); err == storage.ErrObjectNotExist {
		return false, nil
	} else if err != nil {
		return false, err
	}
	return true, nil
}

// PathOrLatest returns the directory path if it exists or the latest if none is found.
//
// If object is empty, then "latest" is already returned.
func PathOrLatest(ctx context.Context, gcsBasePath string, object string) (string, bool, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return "", false, fmt.Errorf("storage.NewClient: %w", err)
	}
	defer client.Close()

	bucketName, pf, err := finder.ExtractBucketAndPrefixFromPath(gcsBasePath)
	if err != nil {
		return "", false, err
	}

	bucket := client.Bucket(bucketName)
	if object != "" {
		if exists, err := ObjectExists(ctx, bucket, object); err != nil {
			return "", false, fmt.Errorf("failed to check if object exists: %v", err)
		} else if exists {
			return object, true, nil

		}
	}

	data, err := finder.PullAllFilesFromGcsDir(ctx, bucket, pf, "LATEST")
	if err != nil {
		return "", false, err
	}
	if len(data) != 1 {
		return "", false, fmt.Errorf("failed to get latest AndroidBuild verson, expected to find 1 LATEST file, found %d", len(data))
	}
	return string(data[0]), false, nil
}
