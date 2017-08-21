// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package som

import (
	"infra/monitoring/messages"
	"reflect"
	"testing"

	bigquery "google.golang.org/api/bigquery/v2"
)

var alertedBuilders = []messages.AlertedBuilder{
	{Name: "builderOne", Master: "masterOne"},
	{Name: "builderTwo", Master: "masterOne"},
	{Name: "builderThree", Master: "masterTwo"},
}

func TestGetBuildersByMaster(t *testing.T) {
	expectedMap := map[string][]string{
		"masterOne": {"builderOne", "builderTwo"},
		"masterTwo": {"builderThree"},
	}
	buildersMap := getBuildersByMaster(alertedBuilders)
	if !reflect.DeepEqual(expectedMap, buildersMap) {
		t.Errorf("expected map: %v. Found map: %v", expectedMap, buildersMap)
	}
}

var rows = []*bigquery.TableRow{
	{
		F: []*bigquery.TableCell{
			{V: "1"},
			{V: "fail"},
			{V: "pass"},
		},
	},
	{
		F: []*bigquery.TableCell{
			{V: "2"},
			{V: "fail"},
			{V: "pass"},
		},
	},
}

var want = []messages.Results{
	{
		BuildNumber:  "1",
		TestActual:   "fail",
		TestExpected: "pass",
	},
	{
		BuildNumber:  "2",
		TestActual:   "fail",
		TestExpected: "pass",
	},
}

var errorRows = []*bigquery.TableRow{
	{
		F: []*bigquery.TableCell{
			{V: "2"},
			{V: "fail"},
			{},
		},
	},
}

func TestGetResultsFromBQRows(t *testing.T) {
	testCases := []struct {
		rows    []*bigquery.TableRow
		want    []messages.Results
		wantErr bool
	}{
		{
			rows:    rows,
			want:    want,
			wantErr: false,
		},
		{
			rows:    errorRows,
			want:    nil,
			wantErr: true,
		},
	}

	for i, tc := range testCases {
		results, gotErr := getResultsFromBQRows(tc.rows)
		if !reflect.DeepEqual(tc.want, results) {
			t.Errorf("%d, expected %+v, found %+v", i, tc.want, results)
		}
		if gotErr != nil && !tc.wantErr {
			t.Errorf("getResultsFromBQRows(%+v): want nil error, got error %s", tc.rows, gotErr.Error())
		} else if gotErr == nil && tc.wantErr {
			t.Errorf("getResultsFromBQRows(%+v): want error, got nil error", tc.rows)
		}
	}
}
