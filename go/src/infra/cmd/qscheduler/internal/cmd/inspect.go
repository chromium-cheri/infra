// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"fmt"
	qscheduler "infra/appengine/qscheduler-swarming/api/qscheduler/v1"
	"infra/cmd/qscheduler/internal/site"
	"infra/qscheduler/qslib/protos"
	"infra/qscheduler/qslib/scheduler"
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

// cell stores the value of table, indexed by the colKey.
type cell map[colKey]string

// insertPrioirty inserts float slice to the cell. By default it uses P0, P1, P2...
// as the colmun key, so the length should be less then NumPriorities.
func (c cell) insertPriority(v []float32) {
	for k := 0; k < scheduler.NumPriorities; k++ {
		key := colKey(fmt.Sprintf("P%d", k))
		if k >= len(v) {
			c[key] = fmt.Sprintf("%.1f", 0.0)
			continue
		}
		c[key] = fmt.Sprintf("%.1f", v[k])
	}
}

// inspectReport contains the tabularized result of pool inspection.
type inspectReport struct {
	desc    string
	keyName string
	row     map[rowKey]cell
	sortRow func([]rowKey) []rowKey
	sortCol func([]colKey) []colKey
}

// getRowkeys returns the sorted rowKeys from the inspectReport.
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
	return ir.sortRow(new)
}

// getColumnKeys returns the sorted colKeys from the inspectReport.
func (ir inspectReport) getColumnKeys() []colKey {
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
	return ir.sortCol(new)
}

// printTable prints out inspecReport into tabWriter.
func (ir inspectReport) printTable(tw *tabwriter.Writer) {
	rowKeys := ir.getRowKeys()
	colKeys := ir.getColumnKeys()
	fmt.Fprintf(tw, "%s\t", ir.keyName)
	for _, colKey := range colKeys {
		fmt.Fprintf(tw, "%s\t", colKey)
	}
	fmt.Fprintln(tw)
	for _, rowKey := range rowKeys {
		fmt.Fprintf(tw, "%s\t", rowKey)
		for _, colKey := range colKeys {
			fmt.Fprintf(tw, "%s\t", ir.row[rowKey][colKey])
		}
		fmt.Fprintln(tw)
	}
}

// newInspectReport creates a new inspectReport. By default rowKeys and
// colKeys are sorted by the alphabetical order.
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

func createAccountBalanceReport(m map[string]*protos.SchedulerState_Balance) *inspectReport {
	accountBalanceReport := newInspectReport("Account Balance(bot seconds)", "Account")
	for account, balance := range m {
		cell := make(cell)
		cell.insertPriority(balance.GetValue())
		accountBalanceReport.row[rowKey(account)] = cell
	}
	return accountBalanceReport
}

func createAccountChargeRateReport(m map[string]*protos.AccountConfig) *inspectReport {
	accountChargeRateReport := newInspectReport("Account Charge Rate(bot seconds per second)", "Account")
	for account, configs := range m {
		cell := make(cell)
		cell.insertPriority(configs.GetChargeRate())
		accountChargeRateReport.row[rowKey(account)] = cell
	}
	return accountChargeRateReport
}

func createAccountPolicyReport(m map[string]*protos.AccountConfig) *inspectReport {
	accountPolicyReport := newInspectReport("Account Policy", "Account")
	for account, configs := range m {
		cell := make(map[colKey]string)
		cell[colKey("MaxChargeSec")] = fmt.Sprintf("%.1f", configs.GetMaxChargeSeconds())
		cell[colKey("MaxFanout")] = fmt.Sprintf("%d", configs.GetMaxFanout())
		cell[colKey("DisableFreeTasks")] = fmt.Sprintf("%t", configs.GetDisableFreeTasks())
		accountPolicyReport.row[rowKey(account)] = cell
	}
	return accountPolicyReport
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
		irs = append(irs, []*inspectReport{
			createAccountBalanceReport(resp.GetAccountBalances()),
			createAccountChargeRateReport(resp.GetAccountConfigs()),
			createAccountPolicyReport(resp.GetAccountConfigs()),
		}...)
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
		ir.printTable(tw)
		fmt.Fprintln(tw)
	}
	tw.Flush()
	return 0
}
