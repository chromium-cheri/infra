// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/golang/protobuf/proto"
	"google.golang.org/grpc/metadata"

	"go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/proto/milo"
	"go.chromium.org/luci/logdog/common/types"
	"go.chromium.org/luci/lucictx"

	. "github.com/smartystreets/goconvey/convey"
	. "go.chromium.org/luci/common/testing/assertions"
)

type contextWithOutgoingMetadataMatches metadata.MD

func (m contextWithOutgoingMetadataMatches) Matches(x interface{}) bool {
	ctx, ok := x.(context.Context)
	if !ok {
		return false
	}

	actual, ok := metadata.FromOutgoingContext(ctx)
	return ok && metadataString(metadata.MD(m)) == metadataString(actual)
}

func (m contextWithOutgoingMetadataMatches) String() string {
	return "outgiong context with metadata:\n" + metadataString(metadata.MD(m))
}

func metadataString(md metadata.MD) string {
	var lines []string
	for k, vs := range md {
		for _, v := range vs {
			lines = append(lines, fmt.Sprintf("%s: %s", k, v))
		}
	}
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}

func TestRunBuildUpdater(t *testing.T) {
	t.Parallel()

	Convey(`runBuildUpdater`, t, func(c C) {
		ctx := context.Background()

		run := func(err1, err2 error) error {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			client := buildbucketpb.NewMockBuildsClient(ctrl)

			// req1 and req2 must be deep-different, so that gomock does not confuse
			// them.
			req1 := &buildbucketpb.UpdateBuildRequest{
				Build: &buildbucketpb.Build{
					Output: &buildbucketpb.Build_Output{
						SummaryMarkdown: "from req1",
					},
				},
			}
			req2 := &buildbucketpb.UpdateBuildRequest{
				Build: &buildbucketpb.Build{
					Output: &buildbucketpb.Build_Output{
						SummaryMarkdown: "from req2",
					},
				},
			}
			res := &buildbucketpb.Build{}

			ctxMatcher := contextWithOutgoingMetadataMatches(metadata.Pairs("x-build-token", "build token"))
			// non-last might be not called
			req1Call := client.EXPECT().UpdateBuild(ctxMatcher, req1).MinTimes(0).Return(res, err1)
			// last one must be called exactly once
			req2Call := client.EXPECT().UpdateBuild(ctxMatcher, req2).Times(1).Return(res, err2)
			gomock.InOrder(req1Call, req2Call)

			requests := make(chan *buildbucketpb.UpdateBuildRequest)
			done := make(chan error)
			go func() {
				done <- runBuildUpdater(ctx, client, "build token", requests)
			}()

			requests <- req1
			requests <- req2
			close(requests)
			return <-done
		}

		Convey("two successful requests", func() {
			So(run(nil, nil), ShouldBeNil)
		})

		Convey("first failed, second succeeded", func() {
			So(run(fmt.Errorf("transient"), nil), ShouldBeNil)
		})

		Convey("first succeeded, second failed", func() {
			So(run(nil, fmt.Errorf("fatal")), ShouldErrLike, "fatal")
		})
	})
}

func TestParseUpdateBuildRequest(t *testing.T) {
	t.Parallel()

	Convey(`parseUpdateBuildRequest`, t, func() {
		ctx := context.Background()

		ann := &milo.Step{}
		err := proto.UnmarshalText(`
			substep {
				step {
					name: "s1"
					property {
						name: "p1"
						value: "1"
					}
				}
			}
			substep {
				step {
					name: "s2"
					property {
						name: "p1"
						value: "11"
					}
					property {
						name: "p2"
						value: "2"
					}
				}
			}`, ann)
		expected := &buildbucketpb.UpdateBuildRequest{}
		err = proto.UnmarshalText(`
			build {
				id: 10
				steps {
					name: "s1"
					status: STARTED
				}
				steps {
					name: "s2"
					status: STARTED
				}
				output {
					properties {
						fields {
							key: "p1"
							value { number_value: 11 }
						}
						fields {
							key: "p2"
							value { number_value: 2 }
						}
					}
				}
			}
			update_mask {
				paths: "steps"
				paths: "output.properties"
			}
			fields {}
			`, expected)
		So(err, ShouldBeNil)

		annAddr := &types.StreamAddr{
			Host:    "logdog.example.com",
			Project: "chromium",
			Path:    "prefix/+/annotations",
		}
		actual, err := parseUpdateBuildRequest(ctx, 10, ann, annAddr)
		So(err, ShouldBeNil)

		So(actual, ShouldResembleProto, expected)
	})
}

func TestReadBuildSecrets(t *testing.T) {
	t.Parallel()

	Convey("readBuildSecrets", t, func() {
		ctx := context.Background()
		ctx = lucictx.SetSwarming(ctx, nil)

		Convey("empty", func() {
			secrets, err := readBuildSecrets(ctx)
			So(err, ShouldBeNil)
			So(secrets, ShouldBeNil)
		})

		Convey("build token", func() {
			secretBytes, err := proto.Marshal(&buildbucketpb.BuildSecrets{
				BuildToken: "build token",
			})
			So(err, ShouldBeNil)

			ctx = lucictx.SetSwarming(ctx, &lucictx.Swarming{SecretBytes: secretBytes})

			secrets, err := readBuildSecrets(ctx)
			So(err, ShouldBeNil)
			So(string(secrets.BuildToken), ShouldEqual, "build token")
		})
	})
}
