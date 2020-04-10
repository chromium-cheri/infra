// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"time"

	bqlib "infra/libs/cros/lab_inventory/bq"

	"github.com/golang/protobuf/proto"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	swarming_api "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	skycmdlib "infra/cmd/skylab/internal/cmd/cmdlib"
	"infra/cmd/skylab/internal/site"
	"infra/cmdsupport/cmdlib"
	"infra/libs/skylab/swarming"
)

// GetLeaseRequest subcommand: ...
var GetLeaseRequest = &subcommands.Command{
	UsageLine: "get-lease-requests",
	ShortDesc: "",
	LongDesc:  "",
	CommandRun: func() subcommands.CommandRun {
		c := &getLeaseRequestRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		return c
	},
}

type getLeaseRequestRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  skycmdlib.EnvFlags
}

func (c *getLeaseRequestRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *getLeaseRequestRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	h, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return errors.Annotate(err, "failed to create http client").Err()
	}
	e := c.envFlags.Env()
	client, err := swarming.New(ctx, h, e.SwarmingService)
	if err != nil {
		return errors.Annotate(err, "failed to create Swarming client").Err()
	}

	f, err := os.Create("ldap.txt")
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)

	var call *swarming_api.TasksRequestsCall
	var info []*swarming_api.SwarmingRpcsTaskRequest
	call = client.SwarmingService.Tasks.Requests().Tags("skylab-tool:lease")
	for {
		ic, _ := context.WithTimeout(ctx, 60*time.Second)
		response, err := call.Context(ic).Do()
		if err != nil {
			return err
		}
		info = append(info, response.Items...)
		if response.Cursor == "" {
			break
		}
		call = call.Cursor(response.Cursor)
	}

	for _, i := range info {
		s := fmt.Sprintf("%s,%s\n", i.TaskId, i.Authenticated)
		fmt.Printf(s)
		_, err := w.WriteString(s)
		if err != nil {
			continue
		}
	}
	w.Flush()
	uploader, err := bqlib.InitBQUploader(ctx, "chromeos-swarming", "analytics", "LeaseResult")
	if err != nil {
		return err
	}
	msgs := make([]proto.Message, len(info))
	for i, a := range info {
		msgs[i] = &leaseInfo{
			TaskID: a.TaskId,
			Ldap:   a.Authenticated,
		}
	}
	if err := uploader.Put(ctx, msgs...); err != nil {
		return err
	}
	return nil
}

type leaseInfo struct {
	TaskID string `protobuf:"bytes,1,opt,name=task_id,proto3" json:"task_id,omitempty"`
	Ldap   string `protobuf:"bytes,2,opt,name=ldap,proto3" json:"ldap,omitempty"`
}

func (m *leaseInfo) Reset()         { *m = leaseInfo{} }
func (m *leaseInfo) String() string { return proto.CompactTextString(m) }
func (*leaseInfo) ProtoMessage()    {}
