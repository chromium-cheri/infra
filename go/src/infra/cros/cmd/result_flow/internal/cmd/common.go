// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"cloud.google.com/go/pubsub"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/ptypes/timestamp"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/result_flow"
	pb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/proto/google"
)

const progName = "result_flow"

type resultError struct {
	r result_flow.State
	e error
}

// readJSONPb reads a JSON string from inFile and unpacks it as a proto.
// Unexpected fields are ignored.
func readJSONPb(inFile string, payload proto.Message) error {
	r, err := os.Open(inFile)
	if err != nil {
		return errors.Annotate(err, "read JSON pb").Err()
	}
	defer r.Close()

	unmarshaler := jsonpb.Unmarshaler{AllowUnknownFields: true}
	if err := unmarshaler.Unmarshal(r, payload); err != nil {
		return errors.Annotate(err, "read JSON pb").Err()
	}
	return nil
}

// writeJSONPb writes a JSON encoded proto to outFile.
func writeJSONPb(outFile string, payload proto.Message) error {
	dir := filepath.Dir(outFile)
	// Create the directory if it doesn't exist.
	if err := os.MkdirAll(dir, 0777); err != nil {
		return errors.Annotate(err, "write JSON pb").Err()
	}

	w, err := os.Create(outFile)
	if err != nil {
		return errors.Annotate(err, "write JSON pb").Err()
	}
	defer w.Close()

	marshaler := jsonpb.Marshaler{}
	if err := marshaler.Marshal(w, payload); err != nil {
		return errors.Annotate(err, "write JSON pb").Err()
	}
	return nil
}

func setDeadline(rq *timestamp.Timestamp, predef int) time.Time {
	if rq != nil {
		return google.TimeFromProto(rq)
	}
	return time.Now().Add(time.Second * time.Duration(predef))
}

func verifySource(s *result_flow.Source) (*result_flow.Source, error) {
	if s.GetPubsub() == nil {
		return nil, fmt.Errorf("Pubsub config should be set")
	}
	if err := verifySubscription(s.GetPubsub()); err != nil {
		return nil, err
	}
	if s.GetBb() == nil {
		return nil, fmt.Errorf("Buildbucket config should be set")
	}
	if err := verifyBuildbucket(s.GetBb()); err != nil {
		return nil, err
	}
	return s, nil
}

func verifyTarget(t *result_flow.Target) (*result_flow.Target, error) {
	if t.GetBq() == nil {
		return nil, fmt.Errorf("Bigquery config should be set")
	}
	if err := verifyBigquery(t.GetBq()); err != nil {
		return nil, err
	}
	return t, nil
}

func verifySubscription(ps *result_flow.PubSubConfig) error {
	if ps.GetProject() == "" {
		return fmt.Errorf("Pubsub project should be set")
	}
	if ps.GetSubscription() == "" {
		return fmt.Errorf("Pubsub topic should be set")
	}
	return nil
}

func verifyBuildbucket(bc *result_flow.BuildbucketConfig) error {
	if bc.GetHost() == "" {
		return fmt.Errorf("Buildbucket host should be set")
	}
	if bc.GetProject() == "" {
		return fmt.Errorf("Buildbucket project should be set")
	}
	if bc.GetBucket() == "" {
		return fmt.Errorf("Buildbucket bucket should be set")
	}
	if bc.GetBuilder() == "" {
		return fmt.Errorf("Buildbucket builder should be set")
	}
	return nil
}

func verifyBigquery(bc *result_flow.BigqueryConfig) error {
	if bc.GetProject() == "" {
		return fmt.Errorf("Bigquery project should be set")
	}
	if bc.GetDataset() == "" {
		return fmt.Errorf("Bigquery dataset should be set")
	}
	if bc.GetTable() == "" {
		return fmt.Errorf("Bigquery table should be set")
	}
	return nil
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
