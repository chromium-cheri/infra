// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"flag"
	"strconv"

	"infra/cros/cmd/result_flow/internal/message"
	"infra/cros/cmd/result_flow/internal/site"

	"cloud.google.com/go/pubsub"
	"go.chromium.org/luci/common/logging"

	pb "go.chromium.org/luci/buildbucket/proto"
)

const progName = "result_flow"

type envFlags struct {
	dev bool
}

func (f *envFlags) Register(fl *flag.FlagSet) {
	fl.BoolVar(&f.dev, "dev", false, "Run in dev environment")
}

func (f envFlags) Env() site.Environment {
	if f.dev {
		return site.Dev
	}
	return site.Prod
}

func loadMessages(ctx context.Context, msgs []*pubsub.Message) map[int64]*pubsub.Message {
	bmsg := make(map[int64]*pubsub.Message, len(msgs))
	for _, msg := range msgs {
		bID, err := strconv.ParseInt(msg.Attributes[message.BuildIDKeyName], 10, 64)
		if err != nil || bID == 0 {
			logging.Infof(ctx, "Failed to parse build ID from: %s", msg.Attributes[message.BuildIDKeyName])
			msg.Ack()
			continue
		}
		bmsg[bID] = msg
	}
	return bmsg
}

func loadBuilds(ctx context.Context, builds []*pb.Build) map[int64]*pb.Build {
	bbuild := make(map[int64]*pb.Build, len(builds))
	for _, v := range builds {
		bbuild[v.Id] = v
	}
	return bbuild
}

func getBuildIDList(bmsg map[int64]*pubsub.Message) []int64 {
	var res []int64
	for k := range bmsg {
		res = append(res, k)
	}
	return res
}
