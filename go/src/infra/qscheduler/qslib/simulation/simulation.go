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

// Package simulation implements a simulation engine for the quota scheduler,
// which allows one the scheduling algorithm under various workloads and account
// configurations .
package simulation

import (
	"fmt"
	"time"

	"infra/qscheduler/qslib/types"
	"infra/qscheduler/qslib/types/vector"
)

func NewSimulation(c *Config, t0 time.Time) *State {
	s := types.NewState()
	for i := int32(0); i < c.NumWorkers; i++ {
		id := fmt.Sprintf("wk%d", i)
		s.Workers[id] = &types.Worker{Id: id}
	}

	for a := range c.QsConfig.AccountConfigs {
		s.Balances[a] = vector.New()
	}

	gens := make([]*Generator, len(c.Workloads))
	for i, w := range c.Workloads {
		gens[i] = NewGenerator(t0, w)
	}

	return &State{
		Generators: gens,
		QsState:    s,
	}
}
