// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package backend

import (
	"testing"

	"golang.org/x/net/context"

	"github.com/luci/gae/service/datastore"
	"github.com/luci/luci-go/appengine/gaetesting"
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
	inputID    string
	expService *Service
	expError   error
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
			inputID:    testService.ID,
			expService: testService,
			expError:   nil,
		},
		{
			inputID:    "ghostservice",
			expService: nil,
			expError:   nil,
		},
	}
}

func TestGetService(t *testing.T) {
	ctx := newTestContext()
	getServiceTests := setUpGetService(ctx)

	for _, test := range getServiceTests {
		service, err := GetService(ctx, test.inputID)
		if err != test.expError {
			t.Errorf("Expected error: %v, found error: %v",
				test.expError, err)
		}
		if (service == nil) && (test.expService != nil) {
			t.Errorf("Retrieved service: %q, does not match expected: %q",
				service, test.expService)
		} else {
			if service.Name != test.expService.Name {
				t.Errorf("Retrieved name: %q, does not match expected: %q",
					service.Name, test.expService.Name)
			}
			if service.SLA != test.expService.SLA {
				t.Errorf("Retrieved sla: %q, does not match expected: %q",
					service.SLA, test.expService.SLA)
			}
		}
	}
}
