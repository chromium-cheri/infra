// Copyright 2021 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package buildbucket provides a Buildbucket client with helper methods for
// interacting with builds.
package buildbucket_services

import (
	"context"
	"reflect"
	"testing"

	buildbucketpb "go.chromium.org/luci/buildbucket/proto"
)

func Test_client_getAllBuilds(t *testing.T) {
	type fields struct {
		client    BuildsClient
		builderID *buildbucketpb.BuilderID
	}
	type args struct {
		ctx                 context.Context
		searchBuildsRequest *buildbucketpb.SearchBuildsRequest
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    []*buildbucketpb.Build
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &client{
				client:    tt.fields.client,
				builderID: tt.fields.builderID,
			}
			got, err := c.getAllBuilds(tt.args.ctx, tt.args.searchBuildsRequest)
			if (err != nil) != tt.wantErr {
				t.Errorf("client.getAllBuilds() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("client.getAllBuilds() = %v, want %v", got, tt.want)
			}
		})
	}
}
