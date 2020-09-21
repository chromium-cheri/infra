package main

import (
	"context"
	"net"

	cloudtasks "cloud.google.com/go/cloudtasks/apiv2"
	"google.golang.org/api/option"
	taskspb "google.golang.org/genproto/googleapis/cloud/tasks/v2"
	"google.golang.org/grpc"
)

type fakeCloudTasksServer struct {
	taskspb.UnimplementedCloudTasksServer
	createTaskResponse *taskspb.Task
	createTaskError    error
}

func (s *fakeCloudTasksServer) CreateTask(context.Context, *taskspb.CreateTaskRequest) (*taskspb.Task, error) {
	return s.createTaskResponse, s.createTaskError
}

func NewFakeServer(ctx context.Context, fakeServer *fakeCloudTasksServer) (string, *grpc.Server, error) {
	l, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		return "", nil, err
	}
	gsrv := grpc.NewServer()
	taskspb.RegisterCloudTasksServer(gsrv, fakeServer)
	fakeServerAddr := l.Addr().String()
	go func() {
		if err := gsrv.Serve(l); err != nil {
			panic(err)
		}
	}()

	return fakeServerAddr, gsrv, nil
}

func NewFakeClient(ctx context.Context, fakeServerAddr string) (*cloudtasks.Client, error) {
	client, err := cloudtasks.NewClient(ctx,
		option.WithEndpoint(fakeServerAddr),
		option.WithoutAuthentication(),
		option.WithGRPCDialOption(grpc.WithInsecure()),
	)

	return client, err
}
