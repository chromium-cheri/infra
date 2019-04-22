// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"bytes"
	"reflect"
	"sort"
	"testing"

	"github.com/kylelemons/godebug/pretty"
)

func TestPrintInspectReports(t *testing.T) {
	var (
		defaultSortRow = func(r []rowKey) []rowKey {
			sort.Slice(r, func(i, j int) bool { return r[i] < r[j] })
			return r
		}
		defaultSortCol = func(c []colKey) []colKey {
			sort.Slice(c, func(i, j int) bool { return c[i] < c[j] })
			return c
		}
		cellCq = map[colKey]string{
			colKey("PRI-1"): "216000.0",
			colKey("PRI-2"): "216000.0",
			colKey("PRI-3"): "216000.0",
			colKey("PRI-4"): "0.0",
			colKey("PRI-5"): "0.0",
		}
		cellPfq = map[colKey]string{
			colKey("PRI-1"): "216000.0",
			colKey("PRI-2"): "216000.0",
			colKey("PRI-3"): "216000.0",
			colKey("PRI-4"): "0.0",
			colKey("PRI-5"): "0.0",
		}
	)

	tests := []struct {
		desc string
		irs  []*inspectReport
		want string
	}{
		{
			desc: "account balance",
			irs: []*inspectReport{
				{
					desc:    "Account Balance",
					keyName: "Account",
					row: map[rowKey]cell{
						rowKey("cq"):  cellCq,
						rowKey("pfq"): cellPfq,
					},
					sortRow: defaultSortRow,
					sortCol: defaultSortCol,
				},
			},
			want: `Account Balance
================================================================
Account  PRI-1     PRI-2     PRI-3     PRI-4  PRI-5  
cq       216000.0  216000.0  216000.0  0.0    0.0    
pfq      216000.0  216000.0  216000.0  0.0    0.0    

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
