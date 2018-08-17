// Copyright 2018 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package main is the entry point to a quotascheduler simulation tool.
package main

import (
	"fmt"
	"time"
//	"sort"

	"github.com/buger/goterm"

	"infra/qscheduler/qslib/simulation"
)

func DisplayState(state *simulation.State){
	goterm.Clear()
	workerTable := goterm.NewTable(5, 5, 2, ' ', 0)
	fmt.Fprintf(workerTable, "Worker\tTask\n")

	for id, w := range state.QsState.Workers {
		fmt.Fprintf(workerTable, "%s\t%s\n", id, w.IsIdle())
	}
	goterm.Print(workerTable.String())
	goterm.Flush()

}

func main() {
	c := simulation.DefaultConfig()
	s := simulation.NewSimulation(c, time.Now())

	DisplayState(s)


	//simulation.RunSimulation(s, c, 1*time.Second, 1)
}
