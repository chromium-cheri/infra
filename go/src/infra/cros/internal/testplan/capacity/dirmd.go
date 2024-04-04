// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
//
// Package capacity provides functions for analyzing test capacity in the lab.
package capacity

import (
	"context"
	"encoding/json"
	"infra/cros/internal/bq"
	dirmdpb "infra/tools/dirmd/proto"

	"cloud.google.com/go/bigquery"
	"google.golang.org/protobuf/encoding/protojson"
)

// DirMetadatasUsingFile queries the chromeos-bot.dir_metadata.latest BigQuery
// table to find all the DirBQRows that reference a given Starlark file.
func DirMetadatasUsingFile(ctx context.Context, client bq.Client, host, project, path string) ([]*dirmdpb.DirBQRow, error) {
	rows, err := client.RunQuery(
		ctx,
		`
		SELECT
			dm.*
		FROM
			chromeos-bot.dir_metadata.latest AS dm
		CROSS JOIN
			UNNEST(dm.team_specific_metadata.chromeos.cq.source_test_plans) stps
			CROSS JOIN UNNEST(stps.test_plan_starlark_files) AS tpsfs
		WHERE
		tpsfs.host = @host
		AND tpsfs.project = @project
		AND tpsfs.path = @path;`,
		[]bigquery.QueryParameter{
			{Name: "host", Value: host},
			{Name: "project", Value: project},
			{Name: "path", Value: path},
		},
	)
	if err != nil {
		return nil, err
	}

	messages := make([]*dirmdpb.DirBQRow, 0, len(rows))
	for _, row := range rows {
		jsonBytes, err := json.Marshal(row)
		if err != nil {
			return nil, err
		}

		m := &dirmdpb.DirBQRow{}
		if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(jsonBytes, m); err != nil {
			return nil, err
		}
		messages = append(messages, m)
	}

	return messages, nil
}
