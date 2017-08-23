// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package som

import (
	"infra/monitoring/messages"
	"reflect"
	"testing"
	"time"

	"go.chromium.org/luci/server/router"

	"google.golang.org/api/iterator"

	"golang.org/x/net/context"
)

var rowResultsOne = []messages.Results{
	{
		BuildNumber: "1",
		Actual:      "fail",
		Expected:    "pass",
	},
	{
		BuildNumber: "2",
		Actual:      "fail",
		Expected:    "pass",
	},
}

// mockBQClient implements bqClient interface
type mockBQClient struct {
	Results []messages.Results
}

func (client *mockBQClient) Query(queryStr string) bqQuery {

	return &mockBQQuery{Results: client.Results}
}

// mockBQQuery implements bqQuery interface
type mockBQQuery struct {
	Results []messages.Results
}

func (query *mockBQQuery) Read(c context.Context) (bqIterator, error) {

	return &mockBQIterator{
		TotalResults: len(query.Results),
		Results:      query.Results,
	}, nil
}

// mockBQIterator implements bqIterator interface
type mockBQIterator struct {
	CurrentResult int
	TotalResults  int
	Results       []messages.Results
}

func (iter *mockBQIterator) Next(result *messages.Results) error {
	if iter.CurrentResult >= iter.TotalResults {
		return iterator.Done
	}
	current := iter.Results[iter.CurrentResult]
	result.BuildNumber = current.BuildNumber
	result.Actual = current.Actual
	result.Expected = current.Expected
	iter.CurrentResult++
	return nil
}

func TestGetTestResults(t *testing.T) {
	ctx := &router.Context{Context: newTestContext()}

	foundResults, err := getTestResults(ctx, &mockBQClient{rowResultsOne}, time.Now(), "test", "master", "builder", "step")
	if err != nil {
		t.Errorf("expected no error, found: %v", err)
	}
	if !reflect.DeepEqual(foundResults, rowResultsOne) {
		t.Errorf("expected: %v, found: %v", rowResultsOne, foundResults)
	}

	foundResults, err = getTestResults(ctx, &mockBQClient{[]messages.Results{}}, time.Now(), "test", "master", "builder", "step")
	if err != nil {
		t.Errorf("expected no error, found: %v", err)
	}
	if !reflect.DeepEqual(foundResults, []messages.Results{}) {
		t.Errorf("expected: %v, found: %v", []messages.Results{}, foundResults)
	}

}

// TODO(jojwang): TestGetTestResultsQuery
