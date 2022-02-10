// Copyright 2019 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package publicchromiumtests provides functions to store publicchromiumtests info in datastore
package publicchromiumtests

import (
	"context"
	"fmt"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/gae/service/datastore"
)

const (
	publicChromiumTestKind = "publicChromiumTest"
)

type publicChromiumTestEntity struct {
	_kind    string `gae:"$kind,publicChromiumTest"`
	ID       string `gae:"$id"`
	TestName string
}

// GetTestName gets a public chromium test name  from datastore
func GetTestName(ctx context.Context, id string) (string, error) {
	if id == "" {
		return "", fmt.Errorf("GetTestName: id cannot be empty")
	}

	// look up public chromium test by combined id
	entity := &publicChromiumTestEntity{ID: id}

	if err := datastore.Get(ctx, entity); err != nil {
		logging.Infof(ctx, "failed to find public chromium test name by id: %q", err.Error())
		return "", errors.Annotate(err, "GetTestName").Err()
	}

	return entity.TestName, nil
}

// PutPublicChromiumTestName is a convenience wrapper around PutMultiplePublicChromiumTestNames
func PutPublicChromiumTestName(ctx context.Context, testId string, testName string) error {
	return PutMultiplePublicChromiumTestNames(ctx, map[string]string{testId: testName})
}

// PutMultiplePublicChromiumTestNames writes many Public Chromium tests to datastore
func PutMultiplePublicChromiumTestNames(ctx context.Context, testMap map[string]string) error {
	removedTally := 0
	var entities []*publicChromiumTestEntity
	for key, testName := range testMap {
		if key == "" || testName == "" {
			logging.Infof(ctx, "removed non-conforming key-value pair in public chromium tests map(%s) -> (%s)", key, testName)
			removedTally++
			continue
		}
		entities = append(entities, &publicChromiumTestEntity{ID: key, TestName: testName})
	}
	if removedTally > 0 {
		logging.Infof(ctx, "removed (%d) pairs for containing \"\" as key or value in public chromium tests map", removedTally)
	}
	if err := datastore.Put(ctx, entities); err != nil {
		return errors.Annotate(err, "PutMultiplePublicChromiumTestNames").Err()
	}
	return nil
}
