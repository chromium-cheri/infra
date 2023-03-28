// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"infra/libs/vmlab/api"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type mockImageApi struct {
	getImageFunc    func(buildPath string, wait bool) (*api.GceImage, error)
	listImagesFunc  func(filter string) ([]api.GceImage, error)
	deleteImageFunc func(imageName string, wait bool) error
}

func (m *mockImageApi) GetImage(buildPath string, wait bool) (*api.GceImage, error) {
	return m.getImageFunc(buildPath, wait)
}

func (m *mockImageApi) ListImages(filter string) ([]api.GceImage, error) {
	return m.listImagesFunc(filter)
}

func (m *mockImageApi) DeleteImage(imageName string, wait bool) error {
	return m.deleteImageFunc(imageName, wait)
}

func TestNoDeleteNoExpired(t *testing.T) {
	gceImages := []api.GceImage{
		api.GceImage{
			Name: "cq-noexpire",
			Labels: map[string]string{
				"build-type": "cq",
			},
			TimeCreated: timestamppb.New(time.Now().Add(-imageRetentionCQ + time.Hour)),
		},
		api.GceImage{
			Name: "postsubmit-noexpire",
			Labels: map[string]string{
				"build-type": "postsubmit",
			},
			TimeCreated: timestamppb.New(time.Now().Add(-imageRetentionPostsubmit + time.Hour)),
		},
		api.GceImage{
			Name: "release-noexpire",
			Labels: map[string]string{
				"build-type": "release",
			},
			TimeCreated: timestamppb.New(time.Now().Add(-imageRetentionRelease + time.Hour)),
		},
	}

	imageApi := &mockImageApi{
		listImagesFunc: func(filter string) ([]api.GceImage, error) {
			return gceImages, nil
		},
		deleteImageFunc: func(imageName string, wait bool) error {
			return nil
		},
	}

	result, err := cleanUpImages(imageApi, false, true)

	if err != nil {
		t.Fatalf("cleanUpImages() returned error: %v", err)
	}

	expectedResult := cleanImagesResult{
		Total:   len(gceImages),
		Deleted: []string{},
		Failed:  []string{},
		Unknown: []string{},
	}

	if !reflect.DeepEqual(expectedResult, result) {
		t.Errorf("Expected result to be %v, but is %v", expectedResult, result)
	}
}

func TestDeleteExpired(t *testing.T) {
	gceImages := []api.GceImage{
		api.GceImage{
			Name: "cq-noexpire",
			Labels: map[string]string{
				"build-type": "cq",
			},
			TimeCreated: timestamppb.New(time.Now().Add(-imageRetentionCQ + time.Hour)),
		},
		api.GceImage{
			Name: "cq-expire",
			Labels: map[string]string{
				"build-type": "cq",
			},
			TimeCreated: timestamppb.New(time.Now().Add(-imageRetentionCQ - time.Hour)),
		},
		api.GceImage{
			Name: "postsubmit-expire",
			Labels: map[string]string{
				"build-type": "postsubmit",
			},
			TimeCreated: timestamppb.New(time.Now().Add(-imageRetentionPostsubmit - time.Hour)),
		},
		api.GceImage{
			Name: "release-expire",
			Labels: map[string]string{
				"build-type": "release",
			},
			TimeCreated: timestamppb.New(time.Now().Add(-imageRetentionRelease - time.Hour)),
		},
	}

	imageApi := &mockImageApi{
		listImagesFunc: func(filter string) ([]api.GceImage, error) {
			return gceImages, nil
		},
		deleteImageFunc: func(imageName string, wait bool) error {
			return nil
		},
	}

	result, err := cleanUpImages(imageApi, false, true)

	if err != nil {
		t.Fatalf("cleanUpImages() returned error: %v", err)
	}

	expectedResult := cleanImagesResult{
		Total: len(gceImages),
		Deleted: []string{
			"cq-expire", "postsubmit-expire", "release-expire",
		},
		Failed:  []string{},
		Unknown: []string{},
	}

	if !reflect.DeepEqual(expectedResult, result) {
		t.Errorf("Expected result to be %v, but is %v", expectedResult, result)
	}
}

func TestNoDeleteUnknown(t *testing.T) {
	gceImages := []api.GceImage{
		api.GceImage{
			Name: "unknown-expire",
			Labels: map[string]string{
				"build-type": "unknown",
			},
			TimeCreated: timestamppb.New(time.Now().Add(-imageRetentionCQ - time.Hour)),
		},
	}

	imageApi := &mockImageApi{
		listImagesFunc: func(filter string) ([]api.GceImage, error) {
			return gceImages, nil
		},
		deleteImageFunc: func(imageName string, wait bool) error {
			return nil
		},
	}

	result, err := cleanUpImages(imageApi, false, true)

	if err != nil {
		t.Fatalf("cleanUpImages() returned error: %v", err)
	}

	expectedResult := cleanImagesResult{
		Total:   len(gceImages),
		Deleted: []string{},
		Failed:  []string{},
		Unknown: []string{
			"unknown-expire",
		},
	}

	if !reflect.DeepEqual(expectedResult, result) {
		t.Errorf("Expected result to be %v, but is %v", expectedResult, result)
	}
}

func TestNoDeleteNoBuildType(t *testing.T) {
	gceImages := []api.GceImage{
		api.GceImage{
			Name:        "no-build-type-expire",
			Labels:      map[string]string{},
			TimeCreated: timestamppb.New(time.Now().Add(-imageRetentionCQ - time.Hour)),
		},
	}

	imageApi := &mockImageApi{
		listImagesFunc: func(filter string) ([]api.GceImage, error) {
			return gceImages, nil
		},
		deleteImageFunc: func(imageName string, wait bool) error {
			return nil
		},
	}

	result, err := cleanUpImages(imageApi, false, true)

	if err != nil {
		t.Fatalf("cleanUpImages() returned error: %v", err)
	}

	expectedResult := cleanImagesResult{
		Total:   len(gceImages),
		Deleted: []string{},
		Failed:  []string{},
		Unknown: []string{
			"no-build-type-expire",
		},
	}

	if !reflect.DeepEqual(expectedResult, result) {
		t.Errorf("Expected result to be %v, but is %v", expectedResult, result)
	}
}

func TestDeleteExpiredError(t *testing.T) {
	gceImages := []api.GceImage{
		api.GceImage{
			Name: "cq-noexpire",
			Labels: map[string]string{
				"build-type": "cq",
			},
			TimeCreated: timestamppb.New(time.Now().Add(-imageRetentionCQ + time.Hour)),
		},
		api.GceImage{
			Name: "cq-expire",
			Labels: map[string]string{
				"build-type": "cq",
			},
			TimeCreated: timestamppb.New(time.Now().Add(-imageRetentionCQ - time.Hour)),
		},
		api.GceImage{
			Name: "cq-expire-fail",
			Labels: map[string]string{
				"build-type": "cq",
			},
			TimeCreated: timestamppb.New(time.Now().Add(-imageRetentionCQ - time.Hour)),
		},
	}

	imageApi := &mockImageApi{
		listImagesFunc: func(filter string) ([]api.GceImage, error) {
			return gceImages, nil
		},
		deleteImageFunc: func(imageName string, wait bool) error {
			if imageName == "cq-expire-fail" {
				return fmt.Errorf("Error deleting")
			}
			return nil
		},
	}

	result, err := cleanUpImages(imageApi, false, true)

	if err != nil {
		t.Fatalf("cleanUpImages() returned error: %v", err)
	}

	expectedResult := cleanImagesResult{
		Total: len(gceImages),
		Deleted: []string{
			"cq-expire",
		},
		Failed: []string{
			"cq-expire-fail",
		},
		Unknown: []string{},
	}

	if !reflect.DeepEqual(expectedResult, result) {
		t.Errorf("Expected result to be %v, but is %v", expectedResult, result)
	}
}

func TestDeleteExpiredDryRun(t *testing.T) {
	gceImages := []api.GceImage{
		api.GceImage{
			Name: "cq-noexpire",
			Labels: map[string]string{
				"build-type": "cq",
			},
			TimeCreated: timestamppb.New(time.Now().Add(-imageRetentionCQ + time.Hour)),
		},
		api.GceImage{
			Name: "cq-expire",
			Labels: map[string]string{
				"build-type": "cq",
			},
			TimeCreated: timestamppb.New(time.Now().Add(-imageRetentionCQ - time.Hour)),
		},
		api.GceImage{
			Name: "cq-expire-fail",
			Labels: map[string]string{
				"build-type": "cq",
			},
			TimeCreated: timestamppb.New(time.Now().Add(-imageRetentionCQ - time.Hour)),
		},
	}

	imageApi := &mockImageApi{
		listImagesFunc: func(filter string) ([]api.GceImage, error) {
			return gceImages, nil
		},
		deleteImageFunc: func(imageName string, wait bool) error {
			t.Fatalf("Should not reach here")
			return fmt.Errorf("Should not reach here")
		},
	}

	result, err := cleanUpImages(imageApi, true, true)

	if err != nil {
		t.Fatalf("cleanUpImages() returned error: %v", err)
	}

	expectedResult := cleanImagesResult{
		Total: len(gceImages),
		Deleted: []string{
			"cq-expire",
			"cq-expire-fail",
		},
		Failed:  []string{},
		Unknown: []string{},
	}

	if !reflect.DeepEqual(expectedResult, result) {
		t.Errorf("Expected result to be %v, but is %v", expectedResult, result)
	}
}
