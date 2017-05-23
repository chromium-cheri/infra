// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package analysis

import (
	"testing"

	"encoding/json"
	"github.com/docker/docker/vendor/golang.org/x/net/context"
	"github.com/luci/luci-go/common/api/buildbucket/buildbucket/v1"
	. "github.com/smartystreets/goconvey/convey"
	"infra/appengine/luci-migration/bbutil"
	"infra/appengine/luci-migration/storage"
	"net/http"
	"net/http/httptest"
)

func TestAnalyze(t *testing.T) {
	t.Parallel()

	Convey("Analyze", t, func() {
		c := context.Background()

		// Mock buildbucket server.
		var searchResults map[string][]*buildbucket.ApiBuildMessage
		bbServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			err := json.NewEncoder(w).Encode(&buildbucket.ApiSearchResponseMessage{
				Builds: searchResults[r.FormValue("bucket")],
			})
			testCtx.So(err, ShouldBeNil)
		}))
		defer bbServer.Close()
		bbService, err := buildbucket.New(&http.Client{})
		So(err, ShouldBeNil)
		bbService.BasePath = bbServer.URL

		tryjobs := Tryjobs{
			Buildbucket: bbService,
		}
		analyze := func() *storage.BuilderMigration {
			mig, html, err := tryjobs.Analyze(
				c,
				100,
				BucketBuilder{Bucket: "master.tryserver.chromium.linux", Builder: "linux_chromium_rel_ng"},
				BucketBuilder{Bucket: "luci.chromium.try", Builder: "LUCI linux_chromium_rel_ng"},
			)
			So(err, ShouldBeNil)
			So(err, html, ShouldNotBeEmpty)
			return mig
		}

		Convey("no LUCI builds", func() {
			searchResults["master.tryserver.chromium.linux"] = []*buildbucket.ApiBuildMessage{
				build("set1", bbutil.ResultSuccess),
				build("set2", bbutil.ResultSuccess),
			}
			So(analyze(), ShouldResemble, &storage.BuilderMigration{
				Status: storage.StatusNotEnoughData,
			})
		})

		Convey("not enough build sets", func() {
			searchResults["master.tryserver.chromium.linux"] = []*buildbucket.ApiBuildMessage{
				build("set1", bbutil.ResultFailure),
				build("set2", bbutil.ResultSuccess),
				build("set2", bbutil.ResultSuccess),
			}
			searchResults["luci.chromium.try"] = []*buildbucket.ApiBuildMessage{
				build("set1", bbutil.ResultFailure),
				build("set2", bbutil.ResultSuccess),
				build("set2", bbutil.ResultSuccess),
			}
			tryjobs.MinBuildSets = 100
			So(analyze(), ShouldResemble, &storage.BuilderMigration{
				Status: storage.StatusNotEnoughData,
			})
		})
	})
}

func TestCompareBuildSets(t *testing.T) {
	Convey("compareBuildSets", t, func() {
		Convey("LUCI is incorrect")
		comp := compareBuildSets(
			map[string]*buildSet{
				"set1": {
					success: true,
					builds: []*buildbucket.ApiBuildMessage {
						{
							Tags:   []string{bbutil.FormatTag("buildset", "set1")},
							Status: bbutil.StatusCompleted,
							Result: result,
						}
					},
				},
				"set2": {
					success: true,
				},
			},
			map[string]*buildSet{
				"set1": {
					success: true,
				},
			},
			0,
		)
	})
}

func build(buildset, result string) *buildbucket.ApiBuildMessage {
	return &buildbucket.ApiBuildMessage{
		Tags:   []string{bbutil.FormatTag("buildset", buildset)},
		Status: bbutil.StatusCompleted,
		Result: result,
	}
}

func mkBuildSet(success bool, builds ...*buildbucket.ApiBuildMessage) {
	return &buildSet{success: success, builds: builds}
}