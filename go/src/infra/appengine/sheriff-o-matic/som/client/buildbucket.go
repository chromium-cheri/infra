package client

import (
	bbpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/logging"
	"golang.org/x/net/context"

	"google.golang.org/genproto/protobuf/field_mask"
)

type buildbucketClient struct {
	BuildBucket bbpb.BuildsClient
}

func (bc *buildbucketClient) Build(ctx context.Context, id int64) (*bbpb.Build, error) {
	logging.Infof(ctx, "getting build from buildbucket")

	req := &bbpb.GetBuildRequest{
		Id: id,
	}
	build, err := bc.BuildBucket.GetBuild(ctx, req)
	if err != nil {
		logging.Errorf(ctx, "error getting build ID %d: %v", id, err)
		return nil, err
	}

	logging.Infof(ctx, "got build: %+v", *build)

	return build, nil
}

func (bc *buildbucketClient) LatestBuilds(ctx context.Context, project, bucket, builder string) ([]*bbpb.Build, error) {
	logging.Infof(ctx, "getting latest builds from buildbucket")

	// Change this to a BatchRequest?

	req := &bbpb.SearchBuildsRequest{
		//Id: id,
		// Predicate, Fields, PageSize etc...
		Predicate: &bbpb.BuildPredicate{
			Builder: &bbpb.BuilderID{
				Project: project,
				Bucket:  bucket,
				Builder: builder,
			},
		},
		Fields: &field_mask.FieldMask{
			// Request build steps be included since they aren't by default.
			Paths: []string{"builds.*.steps"},
		},
	}

	resp, err := bc.BuildBucket.SearchBuilds(ctx, req)
	if err != nil {
		logging.Errorf(ctx, "error getting most recent builds for %q: %v", project, err)
		return nil, err
	}

	logging.Infof(ctx, "got %d builds", len(resp.Builds))

	// TODO: paginate, get all in memory before returning.
	return resp.Builds, nil
}
