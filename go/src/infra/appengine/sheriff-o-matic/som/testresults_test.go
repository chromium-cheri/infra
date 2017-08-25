// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package som

import (
	"infra/monitoring/messages"
	"reflect"
	"testing"

	"go.chromium.org/luci/server/router"

	"google.golang.org/api/iterator"
)

var rowResultsOne = []messages.Results{
	{
		BuildNumber: 1,
		Actual:      []int{1}, // [FAIL]
		Expected:    []int{2}, // [PASS]
	},
	{
		BuildNumber: 2,
		Actual:      []int{1},
		Expected:    []int{2},
	},
}

// mockBQIterator implements bqIterator interface
type mockBQIterator struct {
	CurrentResult int
	TotalResults  int
	Results       []messages.Results
}

func (iter *mockBQIterator) Next(result interface{}) error {
	if result, ok := result.(*messages.Results); ok {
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
	return iterator.Done
}

func TestExtractResults(t *testing.T) {
	ctx := &router.Context{Context: newTestContext()}

	foundResults, err := extractResults(ctx.Context, &mockBQIterator{Results: rowResultsOne, TotalResults: 2})
	if err != nil {
		t.Errorf("expected no error, found: %v", err)
	}
	if !reflect.DeepEqual(foundResults, rowResultsOne) {
		t.Errorf("expected: %v, found: %v", rowResultsOne, foundResults)
	}

	foundResults, err = extractResults(ctx.Context, &mockBQIterator{Results: []messages.Results{}})
	if err != nil {
		t.Errorf("expected no error, found: %v", err)
	}
	if !reflect.DeepEqual(foundResults, []messages.Results{}) {
		t.Errorf("expected: %v, found: %v", []messages.Results{}, foundResults)
	}

}

// TODO(jojwang): TestGetTestResultsQuery
