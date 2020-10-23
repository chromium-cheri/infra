package lro

import (
	"github.com/golang/protobuf/ptypes"
	"github.com/golang/protobuf/ptypes/any"
	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/chromiumos/config/go/api/test/tls/dependencies/longrunning"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
)

func ExampleManager_SetResult() {
	lroMgr := New()

	// Create new operation that lroMgr will manage.
	op := lroMgr.NewOperation()

	// Set result for operation.
	a, _ := ptypes.MarshalAny(&tls.ProvisionResponse{})
	opResp := &longrunning.Operation_Response{
		Response: a,
	}
	lroMgr.SetResult(op.Name, opResp)
}

func ExampleManager_SetError() {
	lroMgr := New()

	// Create new operation that lroMgr will manage.
	op := lroMgr.NewOperation()

	// Set error for operation.
	errInfo := &errdetails.ErrorInfo{
		Reason: "error reason",
	}
	a, _ := ptypes.MarshalAny(errInfo)
	opErr := &longrunning.Operation_Error{
		Error: &longrunning.Status{
			Code:    int32(codes.Unknown),
			Message: "this is error message",
			Details: []*any.Any{a},
		},
	}
	lroMgr.SetError(op.Name, opErr)
}
