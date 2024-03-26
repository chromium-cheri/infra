// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cogutil

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/proto"

	"infra/build/siso/o11y/clog"
	"infra/build/siso/reapi"
	"infra/build/siso/reapi/merkletree"
	pb "infra/build/siso/toolsupport/cogutil/proto"
)

type Client struct {
	reopt  *reapi.Option
	conn   *grpc.ClientConn
	client pb.CogLocalRpcServiceClient
}

func New(ctx context.Context, dir string, reopt *reapi.Option) (*Client, error) {
	if !strings.HasPrefix(dir, "/google/cog/") {
		return nil, errors.ErrUnsupported
	}

	buf, err := os.ReadFile("/google/cog/status/version")
	if err != nil {
		return nil, err
	}
	clog.Infof(ctx, "cog version:\n%s", string(buf))
	buf, err = os.ReadFile("/google/cog/status/flags")
	if err != nil {
		return nil, err
	}
	if !bytes.Contains(buf, []byte("--cog_experimental=true")) {
		clog.Warningf(ctx, "disabled: --cog_experimental")
	} else {
		clog.Infof(ctx, "enabled: --cog_experimental")
	}
	if !bytes.Contains(buf, []byte("--cog_use_buildfs=true")) {
		clog.Warningf(ctx, "cog: --cog_use_buildfs is not set")
		return &Client{}, nil
	}
	clog.Infof(ctx, "enabled: --cog_use_buildfs")
	if !reopt.IsValid() {
		clog.Warningf(ctx, "cog: reapi is not enabled")
		return &Client{}, nil
	}
	addr := fmt.Sprintf("unix:///google/cog/status/uds/%d", os.Getuid())
	conn, err := grpc.DialContext(ctx, addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		clog.Warningf(ctx, "cog: failed to dial to cog server %s: %v", addr, err)
		return &Client{}, nil
	}
	clog.Infof(ctx, "cog connected to %s", addr)
	return &Client{
		reopt:  reopt,
		conn:   conn,
		client: pb.NewCogLocalRpcServiceClient(conn),
	}, nil

}

func (c *Client) Info() string {
	if c == nil {
		return "cog disabled"
	}
	if c.conn == nil {
		return "cog enabled: buildfs disabled"
	}
	return "cog enabled: buildfs enabled"
}

func (c *Client) Close() error {
	if c == nil || c.conn == nil {
		return nil
	}
	conn := c.conn
	c.conn = nil
	return conn.Close()
}

func (c *Client) BuildfsInsert(ctx context.Context, dir string, entries []merkletree.Entry) error {
	if c == nil || c.conn == nil || c.client == nil {
		return errors.ErrUnsupported
	}
	addr := c.reopt.Address
	if !strings.HasPrefix(addr, "dns://") {
		addr = "dns:///" + addr
	}
	req := &pb.BuildfsInsertRequest{
		ReapiServer:   proto.String(addr),
		ReapiInstance: proto.String(c.reopt.Instance),
	}
	for _, entry := range entries {
		d := entry.Data.Digest()
		ins := &pb.BuildfsInsertion{
			Path:   proto.String(filepath.Join(dir, entry.Name)),
			Digest: proto.String(d.Hash),
			Size:   proto.Int64(d.SizeBytes),
		}
		if entry.IsExecutable {
			ins.Mode = pb.BuildfsInsertion_EXECUTABLE_FILE.Enum()
		}
		req.Insertions = append(req.Insertions, ins)
	}
	_, err := c.client.BuildfsInsert(ctx, req)
	clog.Infof(ctx, "buildfs insert %s: %v", req, err)
	return err
}

func (*Client) LocalRedirectMode(ctx context.Context, execRoot string) string {
	buf, err := os.ReadFile(filepath.Join(execRoot, "../.citc/annotations/cog.local_redirect_mode"))
	if err != nil {
		return "reads"
	}
	return strings.TrimSpace(string(buf))
}

func (*Client) SetLocalRedirectMode(ctx context.Context, execRoot, mode string) error {
	return os.WriteFile(filepath.Join(execRoot, "../.citc/annotations/cog.local_redirect_mode"), []byte(mode), 0644)
}
