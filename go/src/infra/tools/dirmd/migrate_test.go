// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dirmd

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	. "go.chromium.org/luci/common/testing/assertions"

	dirmdpb "infra/tools/dirmd/proto"
)

// TODO(crbug.com/1505875) - Remove this once migration is complete.
func TestApplyBuganizerID(t *testing.T) {
	t.Parallel()

	// The code will translate the .textproto mapping into a map with lower-cased
	// keys so that the checks remain case insensitive.
	cM := map[string]int64{
		"test>component": 12345,
	}

	Convey(`Invalid`, t, func() {
		Convey(`Nil`, func() {
			So(applyBuganizerID(nil, cM), ShouldBeFalse)
		})

		Convey(`Buganizer Defined`, func() {
			md := &dirmdpb.Metadata{
				Buganizer: &dirmdpb.Buganizer{
					ComponentId: 123,
				},
			}
			So(applyBuganizerID(md, cM), ShouldBeFalse)
		})

		Convey(`Buganizer Public Defined`, func() {
			md := &dirmdpb.Metadata{
				BuganizerPublic: &dirmdpb.Buganizer{
					ComponentId: 123,
				},
			}
			So(applyBuganizerID(md, cM), ShouldBeFalse)
		})

		Convey(`Monorail Nil`, func() {
			md := &dirmdpb.Metadata{
				TeamEmail: "team@sample.com",
			}
			So(applyBuganizerID(md, cM), ShouldBeFalse)
		})

		Convey(`Monorail Component Nil`, func() {
			md := &dirmdpb.Metadata{
				Monorail: &dirmdpb.Monorail{
					Project: "chromium",
				},
			}
			So(applyBuganizerID(md, cM), ShouldBeFalse)
		})

		Convey(`Missing Component`, func() {
			md := &dirmdpb.Metadata{
				Monorail: &dirmdpb.Monorail{
					Project:   "chromium",
					Component: "Random>Component",
				},
			}
			So(applyBuganizerID(md, cM), ShouldBeFalse)
		})
	})

	Convey(`Valid`, t, func() {
		Convey(`1:1 mapping`, func() {
			md := &dirmdpb.Metadata{
				Monorail: &dirmdpb.Monorail{
					Project:   "chromium",
					Component: "test>component",
				},
			}
			So(applyBuganizerID(md, cM), ShouldBeTrue)

			expected := &dirmdpb.Metadata{
				Monorail: &dirmdpb.Monorail{
					Project:   "chromium",
					Component: "test>component",
				},
				Buganizer: &dirmdpb.Buganizer{
					ComponentId: 12345,
				},
			}
			So(md, ShouldResembleProto, expected)
		})

		Convey(`Case insensitive`, func() {
			md := &dirmdpb.Metadata{
				Monorail: &dirmdpb.Monorail{
					Project:   "chromium",
					Component: "tEsT>CompOnent",
				},
			}
			So(applyBuganizerID(md, cM), ShouldBeTrue)

			expected := &dirmdpb.Metadata{
				Monorail: &dirmdpb.Monorail{
					Project:   "chromium",
					Component: "tEsT>CompOnent",
				},
				Buganizer: &dirmdpb.Buganizer{
					ComponentId: 12345,
				},
			}
			So(md, ShouldResembleProto, expected)
		})
	})
}
