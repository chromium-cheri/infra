package monorail

import (
	"golang.org/x/net/context"
	"google.golang.org/grpc"
)

// NewTestClient creates as client based on a server implementation.
func NewTestClient(serverImpl MonorailServer) MonorailClient {
	return &testClient{serverImpl}
}

type testClient struct {
	impl MonorailServer
}

func (c *testClient) InsertIssue(ctx context.Context, in *InsertIssueRequest, opts ...grpc.CallOption) (*InsertIssueResponse, error) {
	return c.impl.InsertIssue(ctx, in)
}
func (c *testClient) InsertComment(ctx context.Context, in *InsertCommentRequest, opts ...grpc.CallOption) (*InsertCommentResponse, error) {
	return c.impl.InsertComment(ctx, in)
}
func (c *testClient) IssuesList(ctx context.Context, in *IssuesListRequest, opts ...grpc.CallOption) (*IssuesListResponse, error) {
	return c.impl.IssuesList(ctx, in)
}
