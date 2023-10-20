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
	"github.com/stretchr/testify/mock"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"google.golang.org/api/iterator"

	pb "infra/cros/satlab/satlabrpcserver/proto"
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

type fakeObjectIter struct {
	data []string
	i    int
}

func (f *fakeObjectIter) Next() (*storage.ObjectAttrs, error) {
	for {
		if f.i == len(f.data) {
			return nil, iterator.Done
		}
		d := f.data[f.i]
		f.i += 1
		return &storage.ObjectAttrs{Name: d}, nil
	}
}

func createFakeObject() (io.ReadCloser, error) {
	return &fakeData{
		s:        []byte(`{"suite": [{"name": "audio"}], "test": [{"autotest": {"name": "t1", "test_args": "args"}}]}`),
		i:        0,
		prevRune: -1,
	}, nil
}

func Test_ListTestPlans(t *testing.T) {
	ctx := context.Background()

	// Create a Mock `IBucketService`
	var mockBucketService = new(MockBucketServices)
	mockBucketService.
		On("QueryObjects", ctx, mock.Anything).
		Return(&fakeObjectIter{
			data: []string{
				"testplan1.json",
				"testplan2.json",
				"no-testplan",
			},
			i: 0,
		}, nil)

	mockBucketService.On("ReadObject", ctx, "testplan1.json").Return(createFakeObject())
	mockBucketService.On("ReadObject", ctx, "testplan2.json").Return(createFakeObject())

	resp, err := innerListTestplans(ctx, mockBucketService, "", 2, true)

	if err != nil {
		t.Errorf("unexpected error: %v\n", err)
	}

	expected := &pb.ListTestPlansResponse{
		Plans: []*pb.TestPlanData{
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
		NextPageToken: "",
	}

	// ignore generated pb code
	ignorePBFieldOpts := cmpopts.IgnoreUnexported(
		pb.ListTestPlansResponse{},
		pb.TestPlanData{},
		test_platform.Request_TestPlan{},
		test_platform.Request_Suite{},
		test_platform.Request_Test{},
		test_platform.Request_Test_Autotest{},
		test_platform.Request_Enumeration{},
	)

	if diff := cmp.Diff(resp, expected, ignorePBFieldOpts); diff != "" {
		t.Errorf("unexpected diff: %v\n", diff)
	}

}

func Test_ListTestPlansWithSize(t *testing.T) {
	ctx := context.Background()

	// Create a Mock `IBucketService`
	var mockBucketService = new(MockBucketServices)
	mockBucketService.
		On("QueryObjects", ctx, mock.Anything).
		Return(&fakeObjectIter{
			data: []string{
				"testplan1.json",
				"testplan2.json",
				"no-testplan",
			},
			i: 0,
		}, nil)

	mockBucketService.On("ReadObject", ctx, "testplan1.json").Return(createFakeObject())
	mockBucketService.On("ReadObject", ctx, "testplan2.json").Return(createFakeObject())

	resp, err := innerListTestplans(ctx, mockBucketService, "", 1, true)

	if err != nil {
		t.Errorf("unexpected error: %v\n", err)
	}

	expected := &pb.ListTestPlansResponse{
		Plans: []*pb.TestPlanData{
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
		NextPageToken: "testplan2.json",
	}

	// ignore generated pb code
	ignorePBFieldOpts := cmpopts.IgnoreUnexported(
		pb.ListTestPlansResponse{},
		pb.TestPlanData{},
		test_platform.Request_TestPlan{},
		test_platform.Request_Suite{},
		test_platform.Request_Test{},
		test_platform.Request_Test_Autotest{},
		test_platform.Request_Enumeration{},
	)

	if diff := cmp.Diff(resp, expected, ignorePBFieldOpts); diff != "" {
		t.Errorf("unexpected diff: %v\n", diff)
	}
}

func Test_ListTestPlansWithFilenameOnly(t *testing.T) {
	ctx := context.Background()

	// Create a Mock `IBucketService`
	var mockBucketService = new(MockBucketServices)
	mockBucketService.
		On("QueryObjects", ctx, mock.Anything).
		Return(&fakeObjectIter{
			data: []string{
				"testplan1.json",
				"testplan2.json",
				"no-testplan",
			},
			i: 0,
		}, nil)

	mockBucketService.On("ReadObject", ctx, "testplan1.json").Return(createFakeObject())
	mockBucketService.On("ReadObject", ctx, "testplan2.json").Return(createFakeObject())

	resp, err := innerListTestplans(ctx, mockBucketService, "", 1, false)

	if err != nil {
		t.Errorf("unexpected error: %v\n", err)
	}

	expected := &pb.ListTestPlansResponse{
		Plans: []*pb.TestPlanData{
			{
				Name: "testplan1.json",
				Plan: &test_platform.Request_TestPlan{},
			},
		},
		NextPageToken: "testplan2.json",
	}

	// ignore generated pb code
	ignorePBFieldOpts := cmpopts.IgnoreUnexported(
		pb.ListTestPlansResponse{},
		pb.TestPlanData{},
		test_platform.Request_TestPlan{},
		test_platform.Request_Suite{},
		test_platform.Request_Test{},
		test_platform.Request_Test_Autotest{},
		test_platform.Request_Enumeration{},
	)

	if diff := cmp.Diff(resp, expected, ignorePBFieldOpts); diff != "" {
		t.Errorf("unexpected diff: %v\n", diff)
	}
}
