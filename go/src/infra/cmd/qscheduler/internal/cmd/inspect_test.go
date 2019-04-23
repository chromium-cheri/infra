// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"bytes"
	"infra/qscheduler/qslib/protos"
	"reflect"
	"sort"
	"testing"

	"github.com/kylelemons/godebug/pretty"
)

var (
	defaultSortRow = func(r []rowKey) []rowKey {
		sort.Slice(r, func(i, j int) bool { return r[i] < r[j] })
		return r
	}
	defaultSortCol = func(c []colKey) []colKey {
		sort.Slice(c, func(i, j int) bool { return c[i] < c[j] })
		return c
	}
	accountBalanceCq = map[colKey]string{
		colKey("P0"): "216000.0",
		colKey("P1"): "216000.0",
		colKey("P2"): "216000.0",
		colKey("P3"): "0.0",
		colKey("P4"): "0.0",
	}
	AccountBalancePfq = map[colKey]string{
		colKey("P0"): "216000.0",
		colKey("P1"): "216000.0",
		colKey("P2"): "216000.0",
		colKey("P3"): "0.0",
		colKey("P4"): "0.0",
	}
	accountChargeRateCq = map[colKey]string{
		colKey("P0"): "30.0",
		colKey("P1"): "30.0",
		colKey("P2"): "30.0",
		colKey("P3"): "0.0",
		colKey("P4"): "0.0",
	}
	accountChargeRatePfq = map[colKey]string{
		colKey("P0"): "30.0",
		colKey("P1"): "30.0",
		colKey("P2"): "30.0",
		colKey("P3"): "0.0",
		colKey("P4"): "0.0",
	}
	accountConfigCq = map[colKey]string{
		colKey("DisableFreeTasks"): "true",
		colKey("MaxChargeSec"):     "7200.0",
		colKey("MaxFanout"):        "8",
	}
	accountConfigPfq = map[colKey]string{
		colKey("DisableFreeTasks"): "true",
		colKey("MaxChargeSec"):     "7200.0",
		colKey("MaxFanout"):        "8",
	}
)

func TestCreateAccountBalanceReport(t *testing.T) {
	var (
		vCq = &protos.SchedulerState_Balance{
			Value: []float32{216000.0, 216000.0, 216000.0},
		}
		vPfq = &protos.SchedulerState_Balance{
			Value: []float32{216000.0, 216000.0, 216000.0, 0.0},
		}
		m = map[string]*protos.SchedulerState_Balance{
			"cq":  vCq,
			"pfq": vPfq,
		}
	)
	got := createAccountBalanceReport(m)
	want := &inspectReport{
		desc:    "Account Balance(bot seconds)",
		keyName: "Account",
		row: map[rowKey]cell{
			rowKey("cq"):  accountBalanceCq,
			rowKey("pfq"): AccountBalancePfq,
		},
	}
	if diff := pretty.Compare(got, want); diff != "" {
		t.Errorf(`%s returned diff (-got +want): %s`, "createAccountBalanceReport", diff)
	}
}

func TestCreateAccountChargeRateReport(t *testing.T) {
	var (
		vCq = &protos.AccountConfig{
			ChargeRate: []float32{30.0, 30.0, 30.0, 0.0},
		}
		vPfq = &protos.AccountConfig{
			ChargeRate: []float32{30.0, 30.0, 30.0},
		}
		m = map[string]*protos.AccountConfig{
			"cq":  vCq,
			"pfq": vPfq,
		}
	)
	got := createAccountChargeRateReport(m)
	want := &inspectReport{
		desc:    "Account Charge Rate(bot seconds per second)",
		keyName: "Account",
		row: map[rowKey]cell{
			rowKey("cq"):  accountChargeRateCq,
			rowKey("pfq"): accountChargeRatePfq,
		},
	}
	if diff := pretty.Compare(got, want); diff != "" {
		t.Errorf(`%s returned diff (-got +want): %s`, "createAccountChargeRateReport", diff)
	}
}

func TestCreateAccountPolicyReport(t *testing.T) {
	var (
		vCq = &protos.AccountConfig{
			MaxChargeSeconds: 7200.0,
			MaxFanout:        8,
			DisableFreeTasks: true,
		}
		vPfq = &protos.AccountConfig{
			MaxChargeSeconds: 7200.0,
			MaxFanout:        8,
			DisableFreeTasks: true,
		}
		m = map[string]*protos.AccountConfig{
			"cq":  vCq,
			"pfq": vPfq,
		}
	)
	got := createAccountPolicyReport(m)
	want := &inspectReport{
		desc:    "Account Policy",
		keyName: "Account",
		row: map[rowKey]cell{
			rowKey("cq"):  accountConfigCq,
			rowKey("pfq"): accountConfigPfq,
		},
	}
	if diff := pretty.Compare(got, want); diff != "" {
		t.Errorf(`%s returned diff (-got +want): %s`, "createAccountPolicyReport", diff)
	}
}

func TestPrintInspectReports(t *testing.T) {
	tests := []struct {
		desc string
		irs  []*inspectReport
		want string
	}{
		{
			desc: "account balance",
			irs: []*inspectReport{
				{
					desc:    "Account Balance(bot seconds)",
					keyName: "Account",
					row: map[rowKey]cell{
						rowKey("cq"):  accountBalanceCq,
						rowKey("pfq"): AccountBalancePfq,
					},
					sortRow: defaultSortRow,
					sortCol: defaultSortCol,
				},
			},
			want: `Account Balance(bot seconds)
================================================================
Account  P0        P1        P2        P3   P4   
cq       216000.0  216000.0  216000.0  0.0  0.0  
pfq      216000.0  216000.0  216000.0  0.0  0.0  

`,
		},
		{
			desc: "account charge rate",
			irs: []*inspectReport{
				{
					desc:    "Account Charge Rate(bot seconds per second)",
					keyName: "Account",
					row: map[rowKey]cell{
						rowKey("cq"):  accountChargeRateCq,
						rowKey("pfq"): accountChargeRatePfq,
					},
					sortRow: defaultSortRow,
					sortCol: defaultSortCol,
				},
			},
			want: `Account Charge Rate(bot seconds per second)
================================================================
Account  P0    P1    P2    P3   P4   
cq       30.0  30.0  30.0  0.0  0.0  
pfq      30.0  30.0  30.0  0.0  0.0  

`,
		},
		{
			desc: "account config",
			irs: []*inspectReport{
				{
					desc:    "Account Policy",
					keyName: "Account",
					row: map[rowKey]cell{
						rowKey("cq"):  accountConfigCq,
						rowKey("pfq"): accountConfigPfq,
					},
					sortRow: defaultSortRow,
					sortCol: defaultSortCol,
				},
			},
			want: `Account Policy
================================================================
Account  DisableFreeTasks  MaxChargeSec  MaxFanout  
cq       true              7200.0        8          
pfq      true              7200.0        8          

`,
		},
	}
	t.Parallel()
	for _, test := range tests {
		w := &bytes.Buffer{}
		printInspectReports(w, test.irs)
		got := w.String()
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf(`%s returned diff (-got +want): %s`, test.desc, pretty.Compare(got, test.want))
		}
	}

}
