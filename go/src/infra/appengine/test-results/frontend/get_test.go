// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"bytes"
	"infra/appengine/test-results/model"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"golang.org/x/net/context"

	"github.com/luci/gae/impl/memory"
	"github.com/luci/gae/service/datastore"
	"github.com/luci/luci-go/server/router"

	. "github.com/smartystreets/goconvey/convey"
)

func TestWrapCallback(t *testing.T) {
	t.Parallel()

	Convey("wrapCallback", t, func() {
		expected := []byte(`foo({"hello":"world"});`)
		result := wrapCallback(
			bytes.NewReader([]byte(`{"hello":"world"}`)),
			"foo",
		)
		b, err := ioutil.ReadAll(result)
		So(err, ShouldBeNil)
		So(b, ShouldResemble, expected)
	})
}

func TestGetHandler(t *testing.T) {
	t.Parallel()

	Convey("getHandler", t, func() {
		ctx := memory.Use(context.Background())

		dataEntries := []model.DataEntry{
			{Data: []byte("foo"), ID: 1},
			{Data: []byte("bar"), ID: 2},
			{Data: []byte("baz"), ID: 3},
			{Data: []byte("qux"), ID: 4},
		}
		for _, de := range dataEntries {
			So(datastore.Put(ctx, &de), ShouldBeNil)
		}
		dataKeys := make([]*datastore.Key, len(dataEntries))
		for i, de := range dataEntries {
			dataKeys[i] = datastore.KeyForObj(ctx, &de)
		}
		tf := model.TestFile{
			Master:      "tryserver.chromium.mac",
			Builder:     "mac_chromium_rel_ng",
			BuildNumber: 123,
			TestType:    "pixel_test (with patch)",
			ID:          1,
			DataKeys:    dataKeys,
		}
		So(datastore.Put(ctx, &tf), ShouldBeNil)

		withTestingContext := func(c *router.Context, next router.Handler) {
			c.Context = ctx
			datastore.GetTestable(ctx).Consistent(true)
			datastore.GetTestable(ctx).AutoIndex(true)
			datastore.GetTestable(ctx).CatchupIndexes()
			next(c)
		}

		r := router.New()
		r.GET("/testfile", router.NewMiddlewareChain(withTestingContext), getHandler)
		srv := httptest.NewServer(r)
		client := &http.Client{}

		Convey("respondTestFileData", func() {
			resp, err := client.Get(srv.URL + "/testfile?key=" + datastore.KeyForObj(ctx, &tf).Encode())
			So(err, ShouldBeNil)
			defer resp.Body.Close()
			b, err := ioutil.ReadAll(resp.Body)
			So(err, ShouldBeNil)
			So(string(b), ShouldEqual, "foobarbazqux")
		})

		Convey("respondTestFileDefault", func() {
			testURL, err := url.Parse(srv.URL)
			So(err, ShouldBeNil)
			testURL.Path = "/testfile"
			testURL.RawQuery = url.Values{
				"master":      {"trysever.chromium.mac"},
				"builder":     {"mac_chromium_rel_ng"},
				"buildnumber": {"123"},
				"testtype":    {"pixel_test (with patch)"},
			}.Encode()
			resp, err := client.Get(testURL.String())
			So(err, ShouldBeNil)
			defer resp.Body.Close()
			b, err := ioutil.ReadAll(resp.Body)
			So(err, ShouldBeNil)
			So(string(b), ShouldEqual, "foobarbazqux")
		})

		Convey("respondTestFileDefault with full step name", func() {
			testURL, err := url.Parse(srv.URL)
			So(err, ShouldBeNil)
			testURL.Path = "/testfile"
			testURL.RawQuery = url.Values{
				"master":      {"trysever.chromium.mac"},
				"builder":     {"mac_chromium_rel_ng"},
				"buildnumber": {"123"},
				"testtype":    {"pixel_test on Intel GPU on Mac (with patch)"},
			}.Encode()
			resp, err := client.Get(testURL.String())
			So(err, ShouldBeNil)
			defer resp.Body.Close()
			b, err := ioutil.ReadAll(resp.Body)
			So(err, ShouldBeNil)
			So(string(b), ShouldEqual, "foobarbazqux")
		})
	})
}
