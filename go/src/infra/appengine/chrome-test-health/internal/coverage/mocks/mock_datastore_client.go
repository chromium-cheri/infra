// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package mocks

import (
	"bytes"
	"compress/zlib"
	"context"
	"errors"
	"infra/appengine/chrome-test-health/datastorage"
	"infra/appengine/chrome-test-health/internal/coverage/entities"
	"reflect"
	"strings"

	"cloud.google.com/go/datastore"
)

var (
	ErrInsufficientArgs = errors.New("insufficent arguments")
	ErrConnection       = errors.New("connection error")
	ErrInvalidKey       = errors.New("invalid key")
	ErrInvalidType      = errors.New("invalid type")
	ErrEntityNotFound   = errors.New("entity not found")
	ErrInternal         = errors.New("internal error")
)

type MockDataStoreClient struct{}

func getMockFinditConfigRoot() *entities.FinditConfigRoot {
	return &entities.FinditConfigRoot{
		Key:     datastore.IDKey("FinditConfigRoot", 1, nil),
		Current: 218,
	}
}

func getMockFinditConfig() *entities.FinditConfig {
	mockSettingsData := []byte(`
{
	"default_postsubmit_report_config": {
		"chromium": {
			"project": "chromium/src",
			"platform": "linux",
			"host": "chromium.googlesource.com",
			"ref": "refs/heads/main"
		}
	},
	"postsubmit_platform_info_map": {
		"chromium": {
			"linux": {
				"bucket": "ci",
				"builder": "linux-code-coverage",
				"coverage_tool": "clang",
				"ui_name": "Linux (C/C++)"
			},
			"android-java": {
				"bucket": "ci",
				"builder": "android-code-coverage",
				"coverage_tool": "jacoco",
				"ui_name": "Android (Java)"
			}
		}
	}
}`)

	return &entities.FinditConfig{
		CodeCoverageSettings: mockSettingsData,
	}
}

func getMockSummaryData() []*entities.SummaryCoverageData {
	res := []*entities.SummaryCoverageData{}

	mockKey := "chromium.googlesource.com$chromium/src$refs/heads/main" +
		"$03d4e64771cbc97f3ca5e4bbe85490d7cf909a0a$components$C1$ci$linux-code-coverage$0"
	mockSummaryData, _ := compressString(`
{
	"dirs": [],
	"files": [],
	"path": "C1",
	"summaries": []
}`)
	res = append(res, &entities.SummaryCoverageData{
		Key:  datastore.NameKey("SummaryCoverageData", mockKey, nil),
		Data: mockSummaryData,
	})

	mockKey = "chromium.googlesource.com$chromium/src$refs/heads/main" +
		"$03d4e64771cbc97f3ca5e4bbe85490d7cf909a0a$components$C2>C3$ci$linux-code-coverage$0"
	mockSummaryData, _ = compressString(`
{
	"dirs": [],
	"files": [],
	"path": "C2>C3",
	"summaries": []
}`)
	res = append(res, &entities.SummaryCoverageData{
		Key:  datastore.NameKey("SummaryCoverageData", mockKey, nil),
		Data: mockSummaryData,
	})

	mockKey = "chromium.googlesource.com$chromium/src$refs/heads/main" +
		"$03d4e64771cbc97f3ca5e4bbe85490d7cf909a0a$dirs$//$ci$linux-code-coverage$0"
	mockSummaryData, _ = compressString(`
{
	"dirs": [
		{
			"name": "a/",
			"path": "//a/",
			"summaries": [
				{
					"covered": 59,
					"name": "line",
					"total": 200
				}
			]
		}
	],
	"files": [
		{
			"name": "file.cc",
			"path": "//file.cc",
			"summaries": [
				{
					"covered": 64,
					"name": "line",
					"total": 100
				}
			]
		}
	],
	"path": "//",
	"summaries": [
		{
			"covered": 123,
			"name": "line",
			"total": 300
		}
	]
}`)
	res = append(res, &entities.SummaryCoverageData{
		Key:  datastore.NameKey("SummaryCoverageData", mockKey, nil),
		Data: mockSummaryData,
	})
	return res
}

func getMockPostsubmitReport() []*entities.PostsubmitReport {
	return []*entities.PostsubmitReport{
		{
			GitilesCommitProject:    "chromium/src",
			GitilesCommitServerHost: "chromium.googlesource.com",
			Bucket:                  "ci",
			Builder:                 "linux-code-coverage",
			GitilesCommitRevision:   "12345",
		},
		{
			GitilesCommitProject:    "chromium/src",
			GitilesCommitServerHost: "chromium.googlesource.com",
			Bucket:                  "ci",
			Builder:                 "andr-code-coverage",
			GitilesCommitRevision:   "23456",
		},
	}
}

func (c MockDataStoreClient) Get(ctx context.Context, result interface{}, entityName string, key interface{}, options ...interface{}) error {
	switch entityName {
	case "FinditConfig":
		res := reflect.ValueOf(result).Elem()
		res.Set(reflect.ValueOf(getMockFinditConfig()).Elem())
		break
	case "SummaryCoverageData":
		mockSummaryData := getMockSummaryData()
		if strings.Contains(key.(string), "malformed_json") {
			summary := mockSummaryData[2]
			summary.Data, _ = compressString("{")
			res := reflect.ValueOf(result).Elem()
			res.Set(reflect.ValueOf(summary).Elem())
			return nil
		}

		for _, summary := range mockSummaryData {
			if summary.Key.Name == key.(string) {
				res := reflect.ValueOf(result).Elem()
				res.Set(reflect.ValueOf(summary).Elem())
				return nil
			}
		}

		return datastorage.ErrEntityNotFound
	}
	return nil
}

func (c MockDataStoreClient) Query(
	ctx context.Context,
	result interface{},
	entityName string,
	filters []datastorage.QueryFilter,
	order interface{},
	limit interface{},
	options ...interface{}) error {
	switch entityName {
	case "FinditConfigRoot":
		res := reflect.ValueOf(result).Elem()
		res.Set(reflect.Append(res, reflect.ValueOf(getMockFinditConfigRoot()).Elem()))
		break
	case "PostsubmitReport":
		for _, platformConfig := range getMockPostsubmitReport() {
			if platformConfig.GitilesCommitProject == filters[0].Value &&
				platformConfig.GitilesCommitServerHost == filters[1].Value &&
				platformConfig.Bucket == filters[2].Value &&
				platformConfig.Builder == filters[3].Value {
				res := reflect.ValueOf(result).Elem()
				res.Set(reflect.Append(res, reflect.ValueOf(platformConfig).Elem()))
			}
		}
	}
	return nil
}

func compressString(str string) ([]byte, error) {
	var b bytes.Buffer
	w := zlib.NewWriter(&b)
	_, err := w.Write([]byte(str))
	if err != nil {
		return []byte{}, err
	}
	w.Close()

	compressedBytes := b.Bytes()

	return compressedBytes, nil
}
