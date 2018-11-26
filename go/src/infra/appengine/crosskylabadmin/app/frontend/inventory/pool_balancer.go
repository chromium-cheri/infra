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

package inventory

import (
	"fmt"
	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/libs/skylab/inventory"
)

type poolBalancer struct {
	Target map[string]fleet.Health
	Spare  map[string]fleet.Health

	targetName string
	spareName  string
}

func newPoolBalancer(duts []*inventory.DeviceUnderTest, target, spare string) (*poolBalancer, error) {
	dp, err := inventoryDutPools(duts)
	if err != nil {
		return nil, err
	}

	pb := &poolBalancer{
		Target: make(map[string]fleet.Health),
		Spare:  make(map[string]fleet.Health),

		targetName: target,
		spareName:  spare,
	}
	for _, d := range dp[target] {
		pb.Target[d] = fleet.Health_HealthInvalid
	}
	for _, d := range dp[spare] {
		pb.Spare[d] = fleet.Health_HealthInvalid
	}
	return pb, nil
}

func (pb *poolBalancer) TargetHealthyCount() int {
	return countHealthy(pb.Target)
}

func (pb *poolBalancer) SpareHealthyCount() int {
	return countHealthy(pb.Spare)
}

func countHealthy(dutHealths map[string]fleet.Health) int {
	count := 0
	for _, h := range dutHealths {
		if h == fleet.Health_Healthy {
			count++
		}
	}
	return count
}

func (pb *poolBalancer) EnsureTargetHealthy() ([]*fleet.PoolChange, []fleet.EnsurePoolHealthyResponse_Failure) {
	need := make([]string, 0, len(pb.Target))
	for d, h := range pb.Target {
		if h != fleet.Health_Healthy {
			need = append(need, d)
		}
	}

	have := make([]string, 0, len(pb.Spare))
	for d, h := range pb.Spare {
		if h == fleet.Health_Healthy {
			have = append(have, d)
		}
	}

	failures := []fleet.EnsurePoolHealthyResponse_Failure{}
	if len(need) > len(have) {
		failures = append(failures, fleet.EnsurePoolHealthyResponse_FAILURE_TOO_MANY_UNHEALTH_DUTS)
	}

	changes := make([]*fleet.PoolChange, 0, 2*minInt(len(need), len(have)))
	ih := 0
	for _, n := range need {
		if ih >= len(have) {
			break
		}

		pb.Spare[n] = pb.Target[n]
		delete(pb.Target, n)
		changes = append(changes, &fleet.PoolChange{
			DutId:   n,
			OldPool: pb.targetName,
			NewPool: pb.spareName,
		})

		h := have[ih]
		ih++
		pb.Target[h] = pb.Spare[h]
		delete(pb.Spare, h)
		changes = append(changes, &fleet.PoolChange{
			DutId:   h,
			OldPool: pb.spareName,
			NewPool: pb.targetName,
		})
	}
	return changes, failures
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func inventoryDutPools(duts []*inventory.DeviceUnderTest) (map[string][]string, error) {
	dp := make(map[string][]string)
	for _, d := range duts {
		for _, ep := range d.GetCommon().GetLabels().GetCriticalPools() {
			p := ep.String()
			id := d.GetCommon().GetId()
			if id == "" {
				return dp, fmt.Errorf("inventory contains DUT without ID (hostname: %s)", d.GetCommon().GetHostname())
			}
			_, ok := dp[p]
			if !ok {
				dp[p] = []string{}
			}
			dp[p] = append(dp[p], id)
		}
	}
	return dp, nil
}
