// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build !windows

package rpc_services

import (
	"context"
	"errors"
	"fmt"
	"path"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	pb "go.chromium.org/chromiumos/infra/proto/go/satlabrpcserver"
	resultdbpb "go.chromium.org/luci/resultdb/proto/v1"

	"go.chromium.org/infra/cros/satlab/common/services"
	"go.chromium.org/infra/cros/satlab/common/utils/executor"
	"go.chromium.org/infra/cros/satlab/satlabrpcserver/utils/task"
)

type rdbInterface interface {
	QueryTestVariants(ctx context.Context, in *resultdbpb.QueryTestVariantsRequest, opts ...grpc.CallOption) (*resultdbpb.QueryTestVariantsResponse, error)
}

func createDownloadTask(ctx context.Context, c rdbInterface, id string, executor executor.IExecCommander) (task.Task, error) {
	resp, err := c.QueryTestVariants(ctx, &resultdbpb.QueryTestVariantsRequest{
		Invocations: []string{
			fmt.Sprintf("invocations/build-%s", id),
		},
		PageSize:  1000,
		PageToken: "",
		ReadMask: &fieldmaskpb.FieldMask{
			Paths: []string{"results"},
		},
	})
	if err != nil {
		return nil, err
	}

	var logs []task.DownloadJobUrl
	for _, val := range resp.GetTestVariants() {
		for _, r := range val.Results {

			fields := r.Result.Properties.GetFields()
			name := fields["testCaseInfo"].GetStructValue().GetFields()["testCaseResult"].GetStructValue().GetFields()["testCaseId"].GetStructValue().GetFields()["value"].GetStringValue()

			url := ""
			for _, t := range r.Result.Tags {
				if t.Key == "logs_url" {
					url = t.Value
					break
				}
			}
			logs = append(logs, task.DownloadJobUrl{Name: name, Url: url})

		}
	}

	if len(logs) == 0 {
		return nil, errors.New("no logs found")
	}

	t := task.DownloadJobLogsTask{
		Id: id,
		Payload: task.Payload{
			Path: path.Join(task.Output, fmt.Sprintf("%s%s", task.FilePrefix, id)),
			Urls: logs,
		},
		Executor: executor,
	}

	t.SetPriority(2)
	t.SetTimeout(time.Hour)

	return &t, nil

}

func (s *SatlabRpcServiceServer) DownloadJobLog(ctx context.Context, req *pb.DownloadJobLogRequest) (*pb.DownloadJobLogResponse, error) {
	rdbClient, err := services.NewResultDBClient(ctx)
	if err != nil {
		return nil, err
	}

	if _, ok := s.backgroundTasks.Status(req.Id); ok {
		// The task has been triggered, we just need to return the task ID
		return &pb.DownloadJobLogResponse{TaskId: req.Id}, nil
	}

	t, err := createDownloadTask(ctx, rdbClient, req.Id, s.commandExecutor)
	if err != nil {
		return nil, err
	}

	s.backgroundTasks.Add(t)

	return &pb.DownloadJobLogResponse{TaskId: t.ID()}, nil
}

func (s *SatlabRpcServiceServer) CheckDownloadJobLogStatus(_ context.Context, req *pb.CheckDownloadJobLogStatusRequest) (*pb.CheckDownloadJobLogStatusResponse, error) {
	status, ok := s.backgroundTasks.Status(req.TaskId)
	if !ok {
		return nil, errors.New("task not found")
	}

	errMsg := ""
	if status.Status == task.Failed {
		errMsg = status.Error.Error()
	}

	r := toDownloadJobStatus(status.Status)

	return &pb.CheckDownloadJobLogStatusResponse{
		Status:       r,
		ErrorMessage: errMsg,
	}, nil
}

func toDownloadJobStatus(status task.TaskStatus) pb.DownloadJobLogStatus {
	r := pb.DownloadJobLogStatus_PENDING
	switch status {
	case task.Downloading:
		r = pb.DownloadJobLogStatus_DOWNLOADING
	case task.Zipping:
		r = pb.DownloadJobLogStatus_ZIPPING
	case task.Uploading:
		r = pb.DownloadJobLogStatus_UPLOADING
	case task.Completed:
		r = pb.DownloadJobLogStatus_COMPLETED
	case task.Failed:
		r = pb.DownloadJobLogStatus_FAILED
	}

	return r
}

func (s *SatlabRpcServiceServer) JobLogLink(_ context.Context, req *pb.JobLogLinkRequest) (*pb.JobLogLinkResponse, error) {
	status, ok := s.backgroundTasks.Status(req.TaskId)
	if !ok {
		return nil, errors.New("task not found")
	}
	if status.Status != task.Completed {
		return nil, errors.New("task not completed")
	}
	if status.Error != nil {
		return nil, status.Error
	}

	return &pb.JobLogLinkResponse{Link: status.Url}, nil
}

func (s *SatlabRpcServiceServer) ListJobLogTasks(context.Context, *pb.ListJobLogTasksRequest) (*pb.ListJobLogTasksResponse, error) {
	statusList := s.backgroundTasks.StatusList()
	var tasks []*pb.ListJobLogTasksResponse_Task
	for _, t := range statusList {
		ds := toDownloadJobStatus(t.Status)
		tasks = append(tasks, &pb.ListJobLogTasksResponse_Task{
			Id:     t.ID,
			Status: ds,
		})
	}

	return &pb.ListJobLogTasksResponse{
		Tasks: tasks,
	}, nil
}
