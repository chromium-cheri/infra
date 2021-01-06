// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dirmd

import (
	"fmt"
	"sort"
	"testing"

	dirmdpb "infra/tools/dirmd/proto"

	sinkpb "go.chromium.org/luci/resultdb/sink/proto/v1"

	. "github.com/smartystreets/goconvey/convey"
)

func TestLocationTag(t *testing.T) {
	t.Parallel()

	Convey(`ToLocationTags`, t, func() {
		repo := "https://chromium.googlesource.com/chromium/src"
		tags, err := ToLocationTags(repo, "testdata/root")
		for _, dir := range tags.Repos[repo].Dirs {
			sort.Strings(dir.Tags)
		}

		expected := &sinkpb.LocationTags{
			Repos: map[string]*sinkpb.LocationTags_Repo{
				repo: {
					Dirs: map[string]*sinkpb.LocationTags_Dir{
						".": {
							Tags: []string{
								fmt.Sprintf("os:%s", dirmdpb.OS_LINUX.String()),
								"team_email:chromium-review@chromium.org",
							},
						},
						"subdir": {
							Tags: []string{
								"feature:another-one",
								"feature:read-later",
								"monorail_component:Some>Component",
								"team_email:team-email@chromium.org",
							},
						},
						"subdir_with_owners": {
							Tags: []string{
								"monorail_component:Some>Component",
								"team_email:team-email@chromium.org",
							},
						},
					},
				},
			},
		}

		So(err, ShouldBeNil)
		So(tags, ShouldResemble, expected)
	})
}
