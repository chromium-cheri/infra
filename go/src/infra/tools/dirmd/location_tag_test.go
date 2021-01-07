// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dirmd

import (
	"testing"

	dirmdpb "infra/tools/dirmd/proto"

	"go.chromium.org/luci/resultdb/pbutil"
	resultpb "go.chromium.org/luci/resultdb/proto/v1"
	sinkpb "go.chromium.org/luci/resultdb/sink/proto/v1"

	. "github.com/smartystreets/goconvey/convey"
	. "go.chromium.org/luci/common/testing/assertions"
)

func TestLocationTag(t *testing.T) {
	t.Parallel()

	Convey(`ToLocationTags`, t, func() {
		mapping := &dirmdpb.Mapping{
			Dirs: map[string]*dirmdpb.Metadata{
				".": {
					TeamEmail: "chromium-review@chromium.org",
					Os:        dirmdpb.OS_LINUX,
				},
				"subdir": {
					TeamEmail: "team-email@chromium.org",
					Monorail: &dirmdpb.Monorail{
						Project:   "chromium",
						Component: "Some>Component",
					},
					Resultdb: &dirmdpb.ResultDB{
						Tags: []string{
							"feature:read-later",
							"feature:another-one",
						},
					},
				},
				"subdir_with_owners": {
					TeamEmail: "team-email@chromium.org",
					Monorail: &dirmdpb.Monorail{
						Project:   "chromium",
						Component: "Some>Component",
					},
				},
			},
		}
		tags, err := ToLocationTags((*Mapping)(mapping))
		for _, dir := range tags.Dirs {
			pbutil.SortStringPairs(dir.Tags)
		}

		expected := &sinkpb.LocationTags_Repo{
			Dirs: map[string]*sinkpb.LocationTags_Dir{
				".": {
					Tags: []*resultpb.StringPair{
						{Key: "os", Value: dirmdpb.OS_LINUX.String()},
						{Key: "team_email", Value: "chromium-review@chromium.org"},
					},
				},
				"subdir": {
					Tags: []*resultpb.StringPair{
						{Key: "feature", Value: "another-one"},
						{Key: "feature", Value: "read-later"},
						{Key: "monorail_component", Value: "Some>Component"},
						{Key: "team_email", Value: "team-email@chromium.org"},
					},
				},
				"subdir_with_owners": {
					Tags: []*resultpb.StringPair{
						{Key: "monorail_component", Value: "Some>Component"},
						{Key: "team_email", Value: "team-email@chromium.org"},
					},
				},
			},
		}

		So(err, ShouldBeNil)
		So(tags, ShouldResembleProto, expected)
	})
}
