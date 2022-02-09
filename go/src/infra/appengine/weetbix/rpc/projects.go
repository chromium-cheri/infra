package rpc

import (
	"context"
	"strings"

	"go.chromium.org/luci/common/errors"

	"infra/appengine/weetbix/internal/config"
	configpb "infra/appengine/weetbix/internal/config/proto"
	pb "infra/appengine/weetbix/proto/v1"
)

type server struct{}

func (*server) List(ctx context.Context, request *pb.ListProjectsRequest) (*pb.ListProjectsResponse, error) {
	projects, err := config.Projects(ctx)

	if err != nil {
		return nil, errors.Annotate(err, "fetching project configs").Err()
	}

	return &pb.ListProjectsResponse{
		Projects: createProjectPb(projects),
	}, nil
}

func createProjectPb(projectConfigs map[string]*configpb.ProjectConfig) []*pb.Project {
	projectsPb := make([]*pb.Project, 0, len(projectConfigs))
	for key, projectConfig := range projectConfigs {
		var usedDisplayName string
		if projectConfig.Project.DisplayName != "" {
			usedDisplayName = projectConfig.Project.DisplayName
		} else {
			usedDisplayName = strings.Title(key)
		}
		projectsPb = append(projectsPb, &pb.Project{
			Key:         key,
			DisplayName: usedDisplayName,
		})
	}
	return projectsPb
}

func NewProjectsServer() *pb.DecoratedProjects {
	return &pb.DecoratedProjects{
		Prelude:  checkAllowedPrelude,
		Service:  &server{},
		Postlude: gRPCifyAndLogPostlude,
	}
}
