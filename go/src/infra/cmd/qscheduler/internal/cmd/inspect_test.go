// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"bytes"
	qscheduler "infra/appengine/qscheduler-swarming/api/qscheduler/v1"
	"infra/qscheduler/qslib/protos"
	"testing"
	"text/tabwriter"

	"github.com/kylelemons/godebug/pretty"
)

func TestPrintAccountBalancesTable(t *testing.T) {
	var (
		vCq = &protos.SchedulerState_Balance{
			Value: []float32{216000.0, 216000.0, 216000.0},
		}
		vPfq = &protos.SchedulerState_Balance{
			Value: []float32{216000.0, 216000.0, 216000.0, 0.0},
		}
		r = &qscheduler.InspectPoolResponse{
			AccountBalances: map[string]*protos.SchedulerState_Balance{
				"pfq": vPfq,
				"cq":  vCq,
			},
		}
	)
	w := &bytes.Buffer{}
	printAccountBalancesTable(tabwriter.NewWriter(w, 0, 0, 2, ' ', 0), r)
	got := w.String()
	want := `Account Balance(bot seconds)
================================================================
Account  P0        P1        P2        P3   P4   
cq       216000.0  216000.0  216000.0  0.0  0.0  
pfq      216000.0  216000.0  216000.0  0.0  0.0  

`
	if diff := pretty.Compare(got, want); diff != "" {
		t.Errorf(`%s returned diff (-got +want): %s`, "printAccountBalancesTable", diff)
	}
}

func TestCreateAccountChargeRatesReport(t *testing.T) {
	var (
		vCq = &protos.AccountConfig{
			ChargeRate: []float32{30.0, 30.0, 30.0, 0.0},
		}
		vPfq = &protos.AccountConfig{
			ChargeRate: []float32{30.0, 30.0, 30.0},
		}
		r = &qscheduler.InspectPoolResponse{
			AccountConfigs: map[string]*protos.AccountConfig{
				"cq":  vCq,
				"pfq": vPfq,
			},
		}
	)
	w := &bytes.Buffer{}
	printAccountRatesTable(tabwriter.NewWriter(w, 0, 0, 2, ' ', 0), r)
	got := w.String()
	want := `Account Charge Rate(bot seconds per second)
================================================================
Account  P0    P1    P2    P3   P4   
cq       30.0  30.0  30.0  0.0  0.0  
pfq      30.0  30.0  30.0  0.0  0.0  

`

	if diff := pretty.Compare(got, want); diff != "" {
		t.Errorf(`%s returned diff (-got +want): %s`, "printAccountRatesTable", diff)
	}
}

func TestPrintAccountPoliciesTable(t *testing.T) {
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
		r = &qscheduler.InspectPoolResponse{
			AccountConfigs: map[string]*protos.AccountConfig{
				"cq":  vCq,
				"pfq": vPfq,
			},
		}
	)

	w := &bytes.Buffer{}
	printAccountPoliciesTable(tabwriter.NewWriter(w, 0, 0, 2, ' ', 0), r)
	got := w.String()
	want := `Account Policy
================================================================
Account  MaxChargeSec  MaxFanout  DisableFreeTasks  
cq       7200.0        8          true              
pfq      7200.0        8          true              

`
	if diff := pretty.Compare(got, want); diff != "" {
		t.Errorf(`%s returned diff (-got +want): %s`, "printAccountPoliciesTable", diff)
	}
}
