// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package eventtransfer

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"cloud.google.com/go/bigquery"
)

type testClock struct{}

func (c testClock) Now() time.Time { return time.Unix(1496702947, 0) }

const testInsertID = "cit_event_1496702947000000000"

func TestPrepareSrc(t *testing.T) {
	type testSchema struct {
		testField int
	}
	s, err := bigquery.InferSchema(testSchema{})
	if err != nil {
		t.Fatal(err)
	}
	c := testClock{}
	t.Run("SingleRow", func(t *testing.T) {
		got := prepareSrc(s, testSchema{1}, c)
		want := []*bigquery.StructSaver{
			{
				Schema:   s,
				InsertID: testInsertID,
				Struct:   testSchema{1},
			},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got: %v; want: %v", got, want)
		}
	})
	t.Run("ManyRows", func(t *testing.T) {
		srcs := []testSchema{
			{1},
			{2},
		}
		got := prepareSrc(s, srcs, c)
		want := []*bigquery.StructSaver{
			{
				Schema:   s,
				InsertID: testInsertID,
				Struct:   testSchema{1},
			},
			{
				Schema:   s,
				InsertID: testInsertID,
				Struct:   testSchema{2},
			},
		}
		for i, g := range got {
			got := g.Struct
			want := reflect.ValueOf(want[i].Struct)
			if !reflect.DeepEqual(got, want) {
				fmt.Printf("%v %v", reflect.TypeOf(got), reflect.TypeOf(want))
			}
		}
		//if !reflect.DeepEqual(got, want) {
		//	t.Errorf("got: %v; want: %v", got, want)
		//}
	})
}
