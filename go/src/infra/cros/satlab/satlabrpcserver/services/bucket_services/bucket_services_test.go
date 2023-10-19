// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package bucket_services

import (
	"context"
	"io"
	"testing"

	"cloud.google.com/go/storage"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
)

type fakeData struct {
	s        []byte
	i        int64
	prevRune int
}

func (f *fakeData) Read(b []byte) (n int, err error) {
	if f.i >= int64(len(f.s)) {
		return 0, io.EOF
	}
	f.prevRune = -1
	n = copy(b, f.s[f.i:])
	f.i += int64(n)
	return
}

func (f *fakeData) Close() error {
	return nil
}

type fakeService struct{}

func (f *fakeService) queryObjects(
	ctx context.Context,
	bucket *storage.BucketHandle,
	q *storage.Query,
	_ getDataFromObject,
) ([]string, error) {

	data := []string{
		"testplan1.json",
		"testplan2.json",
		"no-testplan",
	}

	var res = make([]string, 0, len(data))
	if q.StartOffset != "" {
		flag := false
		for _, r := range data {
			if r == q.StartOffset {
				flag = true
			}
			if flag {
				res = append(res, r)
			}
		}

	} else {
		res = append(res, data...)
	}

	return res, nil
}

func (f *fakeService) readObjectContent(
	ctx context.Context,
	client *storage.Client,
	bucket, name string,
) (io.ReadCloser, error) {
	return &fakeData{
		s:        []byte(`{"suite": [{"name": "audio"}], "test": [{"autotest": {"name": "t1", "test_args": "args"}}]}`),
		i:        0,
		prevRune: -1,
	}, nil
}

func (f *fakeService) getBucket(client *storage.Client, bucket string) *storage.BucketHandle {
	return nil
}

func Test_ListTestPlans(t *testing.T) {
	ctx := context.Background()

	b := BucketConnector{
		bucketName: "bucket name",
		services:   &fakeService{},
	}

	plans, err := b.ListTestplans(ctx, "", 2, false)
	if err != nil {
		t.Errorf("unexpected error: %v\n", err)
	}

	expected := &TestPlanData{
		Plans: []*PlanData{
			{
				Name: "testplan1.json",
				Plan: &test_platform.Request_TestPlan{
					Suite: []*test_platform.Request_Suite{
						{
							Name: "audio",
						},
					},
					Test: []*test_platform.Request_Test{
						{
							Harness: &test_platform.Request_Test_Autotest_{
								Autotest: &test_platform.Request_Test_Autotest{
									Name:     "t1",
									TestArgs: "args",
								},
							},
						},
					},
				},
			},
			{
				Name: "testplan2.json",
				Plan: &test_platform.Request_TestPlan{
					Suite: []*test_platform.Request_Suite{
						{
							Name: "audio",
						},
					},
					Test: []*test_platform.Request_Test{
						{
							Harness: &test_platform.Request_Test_Autotest_{
								Autotest: &test_platform.Request_Test_Autotest{
									Name:     "t1",
									TestArgs: "args",
								},
							},
						},
					},
				},
			},
		},
		Cursor: "",
	}

	// ignore generated pb code
	ignorePBFieldOpts := cmpopts.IgnoreUnexported(
		test_platform.Request_TestPlan{},
		test_platform.Request_Suite{},
		test_platform.Request_Test{},
		test_platform.Request_Test_Autotest{},
		test_platform.Request_Enumeration{},
	)

	if diff := cmp.Diff(plans, expected, ignorePBFieldOpts); diff != "" {
		t.Errorf("unexpected diff: %v\n", diff)
	}
}

func Test_ListTestPlansWithSize(t *testing.T) {
	ctx := context.Background()

	b := BucketConnector{
		bucketName: "bucket name",
		services:   &fakeService{},
	}

	plans, err := b.ListTestplans(ctx, "", 1, false)
	if err != nil {
		t.Errorf("unexpected error: %v\n", err)
	}

	expected := &TestPlanData{
		Plans: []*PlanData{
			{
				Name: "testplan1.json",
				Plan: &test_platform.Request_TestPlan{
					Suite: []*test_platform.Request_Suite{
						{
							Name: "audio",
						},
					},
					Test: []*test_platform.Request_Test{
						{
							Harness: &test_platform.Request_Test_Autotest_{
								Autotest: &test_platform.Request_Test_Autotest{
									Name:     "t1",
									TestArgs: "args",
								},
							},
						},
					},
				},
			},
		},
		Cursor: "testplan2.json",
	}

	// ignore generated pb code
	ignorePBFieldOpts := cmpopts.IgnoreUnexported(
		test_platform.Request_TestPlan{},
		test_platform.Request_Suite{},
		test_platform.Request_Test{},
		test_platform.Request_Test_Autotest{},
		test_platform.Request_Enumeration{},
	)

	if diff := cmp.Diff(plans, expected, ignorePBFieldOpts); diff != "" {
		t.Errorf("unexpected diff: %v\n", diff)
	}
}

func Test_ListTestPlansWithCursor(t *testing.T) {
	ctx := context.Background()

	b := BucketConnector{
		bucketName: "bucket name",
		services:   &fakeService{},
	}

	plans, err := b.ListTestplans(ctx, "testplan2.json", 1, false)
	if err != nil {
		t.Errorf("unexpected error: %v\n", err)
	}

	expected := &TestPlanData{
		Plans: []*PlanData{
			{
				Name: "testplan2.json",
				Plan: &test_platform.Request_TestPlan{
					Suite: []*test_platform.Request_Suite{
						{
							Name: "audio",
						},
					},
					Test: []*test_platform.Request_Test{
						{
							Harness: &test_platform.Request_Test_Autotest_{
								Autotest: &test_platform.Request_Test_Autotest{
									Name:     "t1",
									TestArgs: "args",
								},
							},
						},
					},
				},
			},
		},
		Cursor: "",
	}

	// ignore generated pb code
	ignorePBFieldOpts := cmpopts.IgnoreUnexported(
		test_platform.Request_TestPlan{},
		test_platform.Request_Suite{},
		test_platform.Request_Test{},
		test_platform.Request_Test_Autotest{},
		test_platform.Request_Enumeration{},
	)

	if diff := cmp.Diff(plans, expected, ignorePBFieldOpts); diff != "" {
		t.Errorf("unexpected diff: %v\n", diff)
	}
}

func Test_ListTestPlansWithFilenameOnly(t *testing.T) {
	ctx := context.Background()

	b := BucketConnector{
		bucketName: "bucket name",
		services:   &fakeService{},
	}

	plans, err := b.ListTestplans(ctx, "", 1, true)
	if err != nil {
		t.Errorf("unexpected error: %v\n", err)
	}

	expected := &TestPlanData{
		Plans: []*PlanData{
			{
        Name: "testplan1.json",
				Plan: &test_platform.Request_TestPlan{},
			},
		},
		Cursor: "testplan2.json",
	}

	// ignore generated pb code
	ignorePBFieldOpts := cmpopts.IgnoreUnexported(
		test_platform.Request_TestPlan{},
		test_platform.Request_Suite{},
		test_platform.Request_Test{},
		test_platform.Request_Test_Autotest{},
		test_platform.Request_Enumeration{},
	)

	if diff := cmp.Diff(plans, expected, ignorePBFieldOpts); diff != "" {
		t.Errorf("unexpected diff: %v\n", diff)
	}
}
