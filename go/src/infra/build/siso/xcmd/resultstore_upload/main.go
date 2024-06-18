package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/golang/glog"
	"github.com/google/uuid"
	rspb "google.golang.org/genproto/googleapis/devtools/resultstore/v2"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"infra/build/siso/auth/cred"
)

func main() {
	ctx := context.Background()
	err := run(ctx)
	if err != nil {
		glog.Exit(err)
	}
}

func run(ctx context.Context) error {
	credHelper := cred.DefaultCredentialHelper()
	authOpts := cred.AuthOpts(credHelper)
	credential, err := cred.New(ctx, authOpts)
	if err != nil {
		return fmt.Errorf("cred: %v")
	}
	dopts := credential.GRPCDialOptions()
	conn, err := grpc.Dial("resultstore.googleapis.com:443", dopts...)
	if err != nil {
		return fmt.Errorf("dial: %v")
	}
	defer conn.Close()
	client := rspb.NewResultStoreUploadClient(conn)
	authToken := uuid.New().String()
	fmt.Printf("authToken=%q\n", authToken)
	resumeToken := newResumeToken()
	fmt.Printf("resumeToken=%q\n", resumeToken)

	started := time.Now()

	invocation := &rspb.Invocation{
		StatusAttributes: &rspb.StatusAttributes{
			Status: rspb.Status_BUILDING,
		},
		Timing: &rspb.Timing{
			StartTime: timestamppb.New(started),
		},
		InvocationAttributes: &rspb.InvocationAttributes{
			ProjectId: "goma-ukai",
			Users:     []string{"ukai"},
			Labels:    []string{"siso", "example"},
		},
	}
	invocationID := uuid.New().String()
	fmt.Printf("invocation_id=%q\n", invocationID)
	resp, err := client.CreateInvocation(ctx, &rspb.CreateInvocationRequest{
		Invocation:         invocation,
		AuthorizationToken: authToken,
		InvocationId:       invocationID,
		InitialResumeToken: resumeToken,
	})
	if err != nil {
		return fmt.Errorf("createInvocation: %v", err)
	}
	invocationID = resp.GetId().GetInvocationId()
	fmt.Printf("assigned invocation_id=%q\n", invocationID)
	fmt.Printf("https://btx.cloud.google.com/invocations/%s\n", invocationID)

	resumeToken, err = loop(ctx, client, invocationID, authToken, resumeToken)
	fmt.Printf("finalize invocation...")

	_, ferr := client.UploadBatch(ctx, &rspb.UploadBatchRequest{
		Parent:             fmt.Sprintf("invocations/%s", invocationID),
		AuthorizationToken: authToken,
		ResumeToken:        resumeToken,
		NextResumeToken:    newResumeToken(),
		UploadRequests: []*rspb.UploadRequest{
			{
				UploadOperation: rspb.UploadRequest_UPDATE,
				UpdateMask: &fieldmaskpb.FieldMask{
					Paths: []string{
						"status_attributes",
						"timing.duration",
					},
				},
				Resource: &rspb.UploadRequest_Invocation{
					Invocation: &rspb.Invocation{
						StatusAttributes: &rspb.StatusAttributes{
							Status: rspb.Status_BUILT,
						},
						Timing: &rspb.Timing{
							Duration: durationpb.New(time.Since(started)),
						},
					},
				},
			},
			{
				UploadOperation: rspb.UploadRequest_FINALIZE,
				Resource: &rspb.UploadRequest_Invocation{
					Invocation: &rspb.Invocation{},
				},
			},
		},
	})
	if err != nil {
		fmt.Printf("failed to finalize: %v\n", ferr)
		return err
	}
	if ferr != nil {
		return fmt.Errorf("failed to finalize: %w", ferr)
	}
	fmt.Printf("ok\n")
	return nil
}

func loop(ctx context.Context, client rspb.ResultStoreUploadClient, invocationID, authToken, resumeToken string) (string, error) {
	ents, err := os.ReadDir("data")
	if err != nil {
		return resumeToken, err
	}
	nextResumeToken := newResumeToken()
	for _, ent := range ents {
		if ent.IsDir() {
			continue
		}
		if strings.HasSuffix(ent.Name(), "~") {
			continue
		}
		buf, err := os.ReadFile(filepath.Join("data", ent.Name()))
		if err != nil {
			return resumeToken, err
		}
		req := &rspb.UploadBatchRequest{}
		err = prototext.Unmarshal(buf, req)
		if err != nil {
			return resumeToken, fmt.Errorf("failed to unmarshal %s: %v", ent.Name(), err)
		}
		req.Parent = fmt.Sprintf("invocations/%s", invocationID)
		req.AuthorizationToken = authToken
		req.ResumeToken = resumeToken
		req.NextResumeToken = nextResumeToken

		fmt.Printf("uploadBatch %s (nextResumeToken %q)...", ent.Name(), nextResumeToken)
		_, err = client.UploadBatch(ctx, req)
		if err != nil {
			return nextResumeToken, fmt.Errorf("upload batch for %s %s: %v", ent.Name(), req, err)
		}
		resumeToken = nextResumeToken
		fmt.Printf("ok\n")
	}
	return nextResumeToken, nil
}

func newResumeToken() string {
	v := uuid.New().String()
	return base64.URLEncoding.EncodeToString([]byte(v))
}
