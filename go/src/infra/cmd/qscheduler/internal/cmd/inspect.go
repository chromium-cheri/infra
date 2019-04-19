// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"fmt"
	qscheduler "infra/appengine/qscheduler-swarming/api/qscheduler/v1"
	"infra/cmd/qscheduler/internal/site"
	"io"
	"sort"
	"text/tabwriter"

	"github.com/golang/protobuf/proto"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
)

// Inspect subcommand: Inspect a qscheduler pool.
var Inspect = &subcommands.Command{
	UsageLine: "inspect POOL_ID",
	ShortDesc: "Inspect a qscheduler pool",
	LongDesc:  "Inspect a qscheduler pool.",
	CommandRun: func() subcommands.CommandRun {
		c := &inspectRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.BoolVar(&c.accounts, "accounts", false, "Show the account balance and policy configs.")
		return c
	},
}

type inspectRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  envFlags
	accounts  bool
}

type rowKey string
type colKey string
type cell map[colKey]string

type inspectReport struct {
	desc    string
	keyName string
	row     map[rowKey]cell
	sortRow func([]rowKey) []rowKey
	sortCol func([]colKey) []colKey
}

func (ir inspectReport) getRowKeys() []rowKey {
	new := []rowKey{}
	keys := make(map[rowKey]bool)
	for k := range ir.row {
		if keys[k] {
			continue
		}
		keys[k] = true
		new = append(new, k)
	}
	return new
}

func (ir inspectReport) getColmunKeys() []colKey {
	new := []colKey{}
	keys := make(map[colKey]bool)

	for _, cell := range ir.row {
		for k := range cell {
			if keys[k] {
				continue
			}
			keys[k] = true
			new = append(new, k)
		}
	}
	return new
}

func newInspectReport(d, k string) *inspectReport {
	return &inspectReport{
		desc:    d,
		keyName: k,
		row:     make(map[rowKey]cell),
		sortRow: func(r []rowKey) []rowKey {
			sort.Slice(r, func(i, j int) bool { return r[i] < r[j] })
			return r
		},
		sortCol: func(c []colKey) []colKey {
			sort.Slice(c, func(i, j int) bool { return c[i] < c[j] })
			return c
		},
	}

}

func (c *inspectRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)

	if len(args) == 0 {
		fmt.Fprintf(a.GetErr(), "missing POOL_ID\n")
		c.Flags.Usage()
		return 1
	}

	if len(args) > 1 {
		fmt.Fprintf(a.GetErr(), "too many arguments\n")
		c.Flags.Usage()
		return 1
	}

	poolID := args[0]

	viewService, err := newViewClient(ctx, &c.authFlags, &c.envFlags)
	if err != nil {
		fmt.Fprintf(a.GetErr(), "qscheduler: Unable to create qsview client, due to error: %s\n", err.Error())
		return 1
	}

	req := &qscheduler.InspectPoolRequest{
		PoolId: poolID,
	}

	resp, err := viewService.InspectPool(ctx, req)
	if err != nil {
		fmt.Fprintf(a.GetErr(), "qscheduler: Unable to inspect scheduler, due to error: %s\n", err.Error())
		return 1
	}

	irs := []*inspectReport{}
	if c.accounts {
		accountsReport := newInspectReport("Account Balance", "Account")
		for account, balance := range resp.GetAccountBalances() {
			cell := make(map[colKey]string)
			for k, v := range balance.GetValue() {
				key := fmt.Sprintf("PRI-%d", k+1)
				cell[colKey(key)] = fmt.Sprintf("%.1f", v)
			}
			accountsReport.row[rowKey(account)] = cell
		}
		irs = append(irs, accountsReport)
		// fmt.Println(resp.GetAccountBalances())
		// fmt.Println(resp.GetAccountConfigs())
	}

	if len(irs) == 0 {
		fmt.Println(proto.MarshalTextString(resp))
		return 0
	}
	return printInspectReports(a.GetOut(), irs)
}

func printInspectReports(w io.Writer, irs []*inspectReport) int {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, ir := range irs {
		fmt.Fprintln(tw, ir.desc)
		fmt.Fprintln(tw, "================================================================")
		printTable(tw, ir)
		fmt.Fprintln(tw)
	}
	tw.Flush()
	return 0
}

func printTable(tw *tabwriter.Writer, ir *inspectReport) {
	rowKeys := ir.getRowKeys()
	colKeys := ir.getColmunKeys()
	fmt.Fprintf(tw, "%s\t", ir.keyName)
	for _, colKey := range ir.sortCol(colKeys) {
		fmt.Fprintf(tw, "%s\t", colKey)
	}
	fmt.Fprintln(tw)
	for _, rowKey := range ir.sortRow(rowKeys) {
		fmt.Fprintf(tw, "%s\t", rowKey)
		for _, colKey := range colKeys {
			fmt.Fprintf(tw, "%s\t", ir.row[rowKey][colKey])
		}
		fmt.Fprintln(tw)
	}
}
