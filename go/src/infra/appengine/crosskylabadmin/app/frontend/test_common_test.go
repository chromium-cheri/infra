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

package frontend

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	swarming "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/data/strpair"
)

func TestBotContainsDims(t *testing.T) {
	cases := []struct {
		Bot         *swarming.SwarmingRpcsBotInfo
		Dims        strpair.Map
		Contains    bool
		Description string
	}{
		{
			Bot: &swarming.SwarmingRpcsBotInfo{
				Dimensions: []*swarming.SwarmingRpcsStringListPair{
					{Key: "a", Value: []string{"b"}},
				},
			},
			Dims:        strpair.Map{"a": []string{"b"}},
			Contains:    true,
			Description: "single dimension matches",
		},
		{
			Bot: &swarming.SwarmingRpcsBotInfo{
				Dimensions: []*swarming.SwarmingRpcsStringListPair{
					{Key: "a", Value: []string{"b", "c"}},
				},
			},
			Dims:        strpair.Map{"a": []string{"b"}},
			Contains:    true,
			Description: "requested values subset of available values",
		},
		{
			Bot: &swarming.SwarmingRpcsBotInfo{
				Dimensions: []*swarming.SwarmingRpcsStringListPair{
					{Key: "a", Value: []string{"b", "c"}},
				},
			},
			Dims:        strpair.Map{"a": []string{"b", "c"}},
			Contains:    true,
			Description: "all values match",
		},
		{
			Bot: &swarming.SwarmingRpcsBotInfo{
				Dimensions: []*swarming.SwarmingRpcsStringListPair{
					{Key: "a", Value: []string{"b"}},
					{Key: "j", Value: []string{"l"}},
				},
			},
			Dims:        strpair.Map{"a": []string{"b"}},
			Contains:    true,
			Description: "requested key subset of available keys and value matches",
		},
		{
			Bot: &swarming.SwarmingRpcsBotInfo{
				Dimensions: []*swarming.SwarmingRpcsStringListPair{
					{Key: "j", Value: []string{"b"}},
				},
			},
			Dims:        strpair.Map{"a": []string{"b"}},
			Contains:    false,
			Description: "keys do not match",
		},
		{
			Bot: &swarming.SwarmingRpcsBotInfo{
				Dimensions: []*swarming.SwarmingRpcsStringListPair{
					{Key: "a", Value: []string{"b"}},
				},
			},
			Dims:        strpair.Map{"a": []string{"c"}},
			Contains:    false,
			Description: "values do not match",
		},
		{
			Bot: &swarming.SwarmingRpcsBotInfo{
				Dimensions: []*swarming.SwarmingRpcsStringListPair{
					{Key: "a", Value: []string{"b", "d"}},
				},
			},
			Dims:        strpair.Map{"a": []string{"b", "c"}},
			Contains:    false,
			Description: "some values do not match",
		},
	}
	for _, tt := range cases {
		Convey(tt.Description, t, func() {
			So(botContainsDims(tt.Bot, tt.Dims), ShouldEqual, tt.Contains)
		})
	}
}
