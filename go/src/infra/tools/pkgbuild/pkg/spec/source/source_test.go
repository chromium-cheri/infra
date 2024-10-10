// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package source

import (
	"context"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"go.chromium.org/luci/common/testing/assertions"

	"infra/tools/pkgbuild/pkg/spec"
)

func TestSource(t *testing.T) {
	Convey("source", t, func() {
		ctx := context.Background()

		dir := t.TempDir() // Empty dir
		creates := []*spec.Spec_Create{{
			PlatformRe: "^somewhere$",
			Source: &spec.Spec_Create_Source{
				Method: &spec.Spec_Create_Source_Url{
					Url: &spec.UrlSource{
						DownloadUrl: "https://zlib.net/fossils/zlib-1.2.12.tar.gz",
						Version:     "1.2.12",
					},
				},
			},
		}}
		expected := &SourceInfo{
			Version: "1.2.12",
			Source: &SourceInfo_Http{
				Http: &SourceInfo_HTTP{
					Url: []string{"https://zlib.net/fossils/zlib-1.2.12.tar.gz"},
					Ext: ".tar.gz",
				},
			},
		}

		s := LoadSource(dir, creates)
		So(s.GetInfo("somewhere"), ShouldBeNil) // not locked && not updated

		err := s.UpdateInfo(ctx, []string{"somewhere", "elsewhere"}, NewResolver())
		So(err, ShouldBeNil)
		So(s.GetInfo("somewhere"), assertions.ShouldResembleProto, expected) // updated
		So(s.GetInfo("elsewhere"), ShouldBeNil)

		So(LoadSource(dir, creates).GetInfo("somewhere"), ShouldBeNil) // load again without persisted

		err = s.PersistInfo()
		So(err, ShouldBeNil)
		So(LoadSource(dir, creates).GetInfo("somewhere"), assertions.ShouldResembleProto, expected) // locked
	})
}
