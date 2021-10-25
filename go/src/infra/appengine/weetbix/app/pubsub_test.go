// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"testing"
	"time"

	bbv1 "go.chromium.org/luci/common/api/buildbucket/buildbucket/v1"
	cvv1 "go.chromium.org/luci/cv/api/v1"
	"go.chromium.org/luci/server/tq"
	"google.golang.org/protobuf/encoding/protojson"

	"infra/appengine/weetbix/internal/cv"
	"infra/appengine/weetbix/internal/testutil"

	. "github.com/smartystreets/goconvey/convey"
	. "go.chromium.org/luci/common/testing/assertions"

	// Needed to ensure task class is registered.
	_ "infra/appengine/weetbix/internal/services/resultingester"
)

func makeReq(blob []byte) io.ReadCloser {
	msg := struct {
		Message struct {
			Data []byte
		}
		Attributes map[string]interface{}
	}{struct{ Data []byte }{Data: blob}, nil}
	jmsg, _ := json.Marshal(msg)
	return ioutil.NopCloser(bytes.NewReader(jmsg))
}

func makeBBReq(build bbv1.LegacyApiCommonBuildMessage) io.ReadCloser {
	bmsg := struct {
		Build    bbv1.LegacyApiCommonBuildMessage `json:"build"`
		Hostname string                           `json:"hostname"`
	}{build, "hostname"}
	bm, _ := json.Marshal(bmsg)
	return makeReq(bm)
}

func TestHandleBuild(t *testing.T) {
	t.Parallel()
	ctx := testutil.TestingContext()
	ctx, _ = tq.TestingContext(ctx, nil)

	Convey(`Test BuildbucketPubSubHandler`, t, func() {
		Convey(`non chromium build is ignored`, func() {
			buildExp := bbv1.LegacyApiCommonBuildMessage{
				Project:   "fake",
				Bucket:    "luci.fake.bucket",
				Id:        87654321,
				Status:    bbv1.StatusCompleted,
				CreatedTs: bbv1.FormatTimestamp(time.Now()),
			}
			r := &http.Request{Body: makeBBReq(buildExp)}
			err := bbPubSubHandlerImpl(ctx, r)
			So(err, ShouldBeNil)
		})

		Convey(`chromium build is processed`, func() {
			buildExp := bbv1.LegacyApiCommonBuildMessage{
				Project:   "chromium",
				Bucket:    chromiumCIBucket,
				Id:        87654321,
				Status:    bbv1.StatusCompleted,
				CreatedTs: bbv1.FormatTimestamp(time.Now()),
			}
			r := &http.Request{Body: makeBBReq(buildExp)}
			err := bbPubSubHandlerImpl(ctx, r)
			So(err, ShouldBeNil)
		})
	})
}

func makeCVRunReq(psRun *cvv1.PubSubRun) io.ReadCloser {
	blob, _ := protojson.Marshal(psRun)
	return makeReq(blob)
}

func makeCVChromiumRunReq(runID string) io.ReadCloser {
	return makeCVRunReq(&cvv1.PubSubRun{
		Id:     fmt.Sprintf("projects/%s/runs/%s", chromiumProject, runID),
		Status: cvv1.Run_SUCCEEDED,
	})
}

func TestHandleCVRun(t *testing.T) {
	t.Parallel()
	ctx := testutil.TestingContext()

	Convey(`Test CVRunPubSubHandler`, t, func() {
		Convey(`non chromium cv run is ignored`, func() {
			ctx, skdr := tq.TestingContext(ctx, nil)
			psRun := &cvv1.PubSubRun{
				Id:     "projects/fake/runs/run_id",
				Status: cvv1.Run_SUCCEEDED,
			}
			r := &http.Request{Body: makeCVRunReq(psRun)}
			processed, err := cvPubSubHandlerImpl(ctx, r)
			So(err, ShouldBeNil)
			So(processed, ShouldBeFalse)
			So(len(skdr.Tasks().Payloads()), ShouldEqual, 0)
		})

		Convey(`failed chromium cv run is ignored`, func() {
			ctx, skdr := tq.TestingContext(ctx, nil)
			psRun := &cvv1.PubSubRun{
				Id:     "projects/chromium/runs/run_id",
				Status: cvv1.Run_CANCELLED,
			}
			r := &http.Request{Body: makeCVRunReq(psRun)}
			processed, err := cvPubSubHandlerImpl(ctx, r)
			So(err, ShouldBeNil)
			So(processed, ShouldBeFalse)
			So(len(skdr.Tasks().Payloads()), ShouldEqual, 0)
		})

		Convey(`chromium cv dry_run is ignored`, func() {
			ctx, skdr := tq.TestingContext(ctx, nil)
			ctx = cv.UseFakeClient(ctx)
			r := &http.Request{Body: makeCVChromiumRunReq("id_dry_run")}
			processed, err := cvPubSubHandlerImpl(ctx, r)
			So(err, ShouldBeNil)
			So(processed, ShouldBeFalse)
			So(len(skdr.Tasks().Payloads()), ShouldEqual, 0)
		})

		Convey(`successful chromium cv full_run is processed`, func() {
			ctx, skdr := tq.TestingContext(ctx, nil)
			ctx = cv.UseFakeClient(ctx)
			r := &http.Request{Body: makeCVChromiumRunReq("id_full_run")}
			processed, err := cvPubSubHandlerImpl(ctx, r)
			So(err, ShouldBeNil)
			So(processed, ShouldBeTrue)
			So(len(skdr.Tasks().Payloads()), ShouldEqual, 2)
		})

		Convey(`partial success`, func() {
			ctx, skdr := tq.TestingContext(ctx, nil)
			ctx = cv.UseFakeClient(ctx)
			r := &http.Request{Body: makeCVChromiumRunReq("id_with_invalid_result")}
			processed, err := cvPubSubHandlerImpl(ctx, r)
			So(err, ShouldErrLike, "unrecognized CV run try job result")
			So(processed, ShouldBeTrue)
			So(len(skdr.Tasks().Payloads()), ShouldEqual, 1)
		})
	})
}
