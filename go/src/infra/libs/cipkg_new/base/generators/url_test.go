// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package generators

import (
	"context"
	"crypto"
	"strings"
	"testing"

	"infra/libs/cipkg_new/core"
	"infra/libs/cipkg_new/testutils"

	. "github.com/smartystreets/goconvey/convey"
)

func TestFetchURLs(t *testing.T) {
	Convey("Test fetch urls", t, func() {
		ctx := &Context{
			Context: context.Background(),
		}

		g := &FetchURLs{
			URLs: map[string]FetchURL{
				"something1": {
					URL:  "https://host/path1",
					Mode: 0o777,
				},
				"dir1/something2": {
					URL:           "https://host/path2",
					HashAlgorithm: crypto.MD5,
					HashValue:     "abcdef",
				},
			},
		}
		a, err := g.Generate(ctx)
		So(err, ShouldBeNil)

		url := testutils.Assert[*core.Action_Copy](t, a.Spec)

		{
			f := url.Copy.Files["something1"]
			ref := testutils.Assert[*core.Action_FilesCopy_File_Ref](t, f.Content)
			So(ref.Ref, ShouldStartWith, "file://something1_")
			So(ref.Ref, ShouldEndWith, "/file")
			So(f.Mode, ShouldEqual, uint32(0o777))

			f = url.Copy.Files["dir1/something2"]
			ref = testutils.Assert[*core.Action_FilesCopy_File_Ref](t, f.Content)
			So(ref.Ref, ShouldStartWith, "file://something2_")
			So(ref.Ref, ShouldEndWith, "/file")
			So(f.Mode, ShouldEqual, uint32(0o666))
		}

		{
			So(a.Deps, ShouldHaveLength, 3)
			deps := make(map[string]*core.Action_Url)
			for _, d := range a.Deps[1:] {
				name := strings.SplitN(d.Action.Metadata.Name, "_", 2)[0]
				deps[name] = testutils.Assert[*core.Action_Url](t, d.Action.Spec)
			}
			So(deps, ShouldResemble, map[string]*core.Action_Url{
				"something1": {
					Url: &core.Action_URLFetch{
						Url: "https://host/path1",
					},
				},
				"something2": {
					Url: &core.Action_URLFetch{
						Url:           "https://host/path2",
						HashAlgorithm: "MD5",
						HashValue:     "abcdef",
					},
				},
			})
		}
	})
}
