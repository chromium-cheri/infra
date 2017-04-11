// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package backend

import (
	"reflect"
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

func TestGetService(t *testing.T) {
	ctx := newTestContext()
	testService := &Service{
		ID:   "testservice",
		Name: "Test Service",
		SLA:  "www.google.com",
	}
	datastore.Put(ctx, testService)

	service, err := GetService(ctx, testService.ID)
	if err != nil {
		t.Errorf("expect no errors. found: %v", err)
	}
	if !reflect.DeepEqual(testService, service) {
		t.Errorf("expected service: %v but found service: %v",
			testService, service)
	}

	service, err = GetService(ctx, "ghost")
	if err != nil {
		t.Errorf("expect no errors but found: %v", err)
	}
	if service != nil {
		t.Errorf("expected nil service found: %v", service)
	}
}

func TestAddIncident(t *testing.T) {
	ctx := newTestContext()
	testService := &Service{
		ID:   "testservice",
		Name: "Test Service",
		SLA:  "www.google.com",
	}
	datastore.Put(ctx, testService)
	testIncident := &ServiceIncident{
		ID:       "cqRedAlert",
		Severity: SeverityRed,
	}
	testServiceKey := datastore.NewKey(ctx, "Service", testService.ID, 0, nil)
	testIncident.ServiceKey = testServiceKey
	datastore.Put(ctx, testIncident)

	// Test Incident was successfully added to datastore.
	newIncID := "cqYellowAlert"
	if err := AddIncident(ctx, newIncID, testService.ID, SeverityRed); err != nil {
		t.Errorf("expected no error. found: %v", err)
	}
	incidentKey := datastore.NewKey(ctx, "ServiceIncident", newIncID, 0, testServiceKey)
	existsResults, err := datastore.Exists(ctx, incidentKey)
	if err != nil {
		t.Errorf("error while checking if Incident was successfully stored: %v", err)
	}
	if !existsResults.Any() {
		t.Errorf("incident was not found to exist in datastore: %v", existsResults)
	}

	// Test that a nonexistent Service throws an error.
	if err = AddIncident(ctx, "monorailRedAlert", "ghostservice", SeverityRed); err == nil {
		t.Error("expected error. found no error")
	}

	// Test that an Incident already in datastore does not get added again.
	if err = AddIncident(ctx, testIncident.ID, testService.ID, SeverityRed); err == nil {
		t.Error("expected error. found no error")
	}
}

func TestCloseIncident(t *testing.T) {
	ctx := newTestContext()
	testService := &Service{
		ID:   "testservice",
		Name: "Test Service",
		SLA:  "www.google.com",
	}
	datastore.Put(ctx, testService)
	testIncident := &ServiceIncident{
		ID:       "cqRedAlert",
		Severity: SeverityRed,
	}
	testServiceKey := datastore.NewKey(ctx, "Service", testService.ID, 0, nil)
	testIncident.ServiceKey = testServiceKey
	datastore.Put(ctx, testIncident)

	// Test an ServiceIncident's EndTime gets correctly filled in.
	if err := CloseIncident(ctx, testIncident.ID, testService.ID); err != nil {
		t.Errorf("expected no error. found: %v", err)
	}
	newIncident := &ServiceIncident{ID: testIncident.ID, ServiceKey: testServiceKey}
	if err := datastore.Get(ctx, newIncident); err != nil {
		t.Errorf("expected no error. found: %v", err)
	}

	// Test that passing a nonexistent ServiceIncident throws an error.
	if err := CloseIncident(ctx, testIncident.ID, "ghostservice"); err == nil {
		t.Errorf("expected error. found nil error.")
	}
}
