package lro

import (
	"fmt"

	"github.com/golang/protobuf/ptypes"
	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/chromiumos/config/go/api/test/tls/dependencies/longrunning"
)

type exampleLROServer struct {
	Manager
}

func new() *exampleLROServer {
	return &exampleLROServer{*New()}
}

func (s *exampleLROServer) runTask() string {
	// Create new operation that lroMgr will manage.
	op := s.NewOperation()

	// Set result for operation.
	a, _ := ptypes.MarshalAny(&tls.ProvisionResponse{})
	opResp := &longrunning.Operation_Response{
		Response: a,
	}
	s.SetResult(op.Name, opResp)
	return op.Name
}

func ExampleManager_GetOperation() {
	s := new()
	opName := s.runTask()
	op, err := s.GetOperation(nil, &longrunning.GetOperationRequest{
		Name: opName,
	})
	if err != nil {
		panic(fmt.Sprintf("GetOperation failed, %s", err))
	}
	fmt.Println(op.Done)
	// Output:
	// true
}

func ExampleManager_DeleteOperation() {
	s := new()
	opName := s.runTask()
	_, err := s.DeleteOperation(nil, &longrunning.DeleteOperationRequest{
		Name: opName,
	})
	if err != nil {
		panic(fmt.Sprintf("DeleteOperation failed, %s", err))
	}
}
