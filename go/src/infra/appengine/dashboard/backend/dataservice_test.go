// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package backend

import (
	"context"
	"testing"

	"github.com/luci/gae/service/datastore"
	"github.com/luci/luci-go/appengine/gaetesting"
	"github.com/luci/luci-go/server/router"
)

var (
	serviceIdx = datastore.IndexDefinition{
		Kind:     "Service",
		Ancestor: true,
		SortBy: []datastore.IndexColumn{
			{
				Property:   "Name",
				Descending: true,
			},
		},
	}

	incidentIdx = datastore.IndexDefinition{
		Kind:     "ServiceIncident",
		Ancestor: true,
		SortBy: []datastore.IndexColumn{
			{
				Property:   "ID",
				Descending: true,
			},
		},
	}

	indexes = []*datastore.IndexDefinition{&serviceIdx, &incidentIdx}
)

type getServiceTest struct {
	inputID string
	expErr  error
	expName string
	expSLA  string
}

func newTestContext() context.Context {
	ctx := gaetesting.TestingContext()
	testing := datastore.GetTestable(ctx)
	testing.Consistent(true)
	testing.AddIndexes(indexes...)
	return ctx
}

func setUpGetService(ctx context.Context) []getServiceTest {
	testService := &Service{
		ID:   "testservice",
		Name: "Test Service",
		SLA:  "www.google.com",
	}
	datastore.Put(ctx, testService)
	return []getServiceTest{
		{
			inputID: testService.ID,
			expErr:  nil,
			expName: testService.Name,
			expSLA:  testService.SLA,
		},
		{
			inputID: "ghostservice",
			expErr:  datastore.ErrNoSuchEntity,
		},
	}
}

func TestGetService(t *testing.T) {
	ctx := newTestContext()
	getServiceTests := setUpGetService(ctx)

	for _, test := range getServiceTests {
		service, err := GetService(
			&router.Context{Context: ctx}, test.inputID)
		if err != test.expErr {
			t.Errorf("Expected error: %v, found error: %v",
				test.expErr, err)
		}
		if err != nil {
			break
		}
		if service.Name != test.expName {
			t.Errorf("Retrieved name, %q, does not match expected: %q",
				service.Name, test.expName)
		}
		if service.SLA != test.expSLA {
			t.Errorf("Retrieved sla, %q, does not match expected: %q",
				service.SLA, test.expSLA)
		}
	}
}
