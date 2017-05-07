// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"testing"

	"golang.org/x/net/context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"

	"github.com/luci/gae/impl/memory"
	"github.com/luci/gae/service/datastore"
	"github.com/luci/luci-go/common/testing/prpctest"
	"github.com/luci/luci-go/milo/api/proto"

	. "github.com/smartystreets/goconvey/convey"
)

type buildbotMock struct{}

func (*buildbotMock) GetCompressedMasterJSON(context.Context, *milo.MasterRequest) (*milo.CompressedMasterJSON, error) {
	masterJSON := buildbotMasterJSON{
		Builders: map[string]struct{}{
			"Foo": {},
			"Bar": {},
		},
	}
	buf := &bytes.Buffer{}
	gzipped := gzip.NewWriter(buf)
	err := json.NewEncoder(gzipped).Encode(masterJSON)
	if err != nil {
		return nil, err
	}

	if err := gzipped.Flush(); err != nil {
		return nil, err
	}
	return &milo.CompressedMasterJSON{
		Data: buf.Bytes(),
	}, nil
}
func (*buildbotMock) GetBuildbotBuildJSON(context.Context, *milo.BuildbotBuildRequest) (*milo.BuildbotBuildJSON, error) {
	return nil, grpc.Errorf(codes.Unimplemented, "")
}
func (*buildbotMock) GetBuildbotBuildsJSON(context.Context, *milo.BuildbotBuildsRequest) (*milo.BuildbotBuildsJSON, error) {
	return nil, grpc.Errorf(codes.Unimplemented, "")
}

func TestMasters(t *testing.T) {
	t.Parallel()

	Convey("Masters", t, func() {
		c := context.Background()
		c = memory.Use(c)

		foo := &builder{ID: builderID{"chromium.linux", "Foo"}, TBD: "foo"}
		err := datastore.Put(c, foo)
		So(err, ShouldBeNil)

		ts := prpctest.Server{}
		milo.RegisterBuildbotServer(&ts, &buildbotMock{})
		ts.Start(c)
		defer ts.Close()

		prpcClient, err := ts.NewClient()
		So(err, ShouldBeNil)
		discoverNewBuildersOf(c, milo.NewBuildbotPRPCClient(prpcClient), "chromium.linux")

		bar := &builder{ID: builderID{"chromium.linux", "Bar"}}
		foo.TBD = ""
		err = datastore.Get(c, foo, bar)
		So(err, ShouldBeNil)
		So(foo.TBD, ShouldEqual, "foo") // was not overwritten during discovery
	})
}
