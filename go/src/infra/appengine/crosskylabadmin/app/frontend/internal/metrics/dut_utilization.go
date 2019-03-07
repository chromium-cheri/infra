// Copyright 2019 The LUCI Authors.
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

package metrics

import (
	"context"

	"go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/tsmon/field"
	"go.chromium.org/luci/common/tsmon/metric"
)

var dutUtilizationMetric = metric.NewInt(
	"chromeos/skylab/dut_mon/dut_count",
	"The number of DUTs in a given state and bucket",
	nil,
	field.String("board"),
	field.String("model"),
	field.String("pool"),
	field.String("status"),
	field.Bool("is_locked"),
)

type dutUtilizationBucket struct {
	board    string
	model    string
	pool     string
	status   string
	isLocked bool
}

// ReportDUTUtilizationMetrics reports DUT utilization metrics akin to dutmon in Autotest
//
// The reported fields closely match those reported by dutmon, but the metrics path is different.
func ReportDUTUtilizationMetrics(ctx context.Context, bis []*swarming.SwarmingRpcsBotInfo) {
	counts := make(map[dutUtilizationBucket]int)
	for _, bi := range bis {
		b := getBucketForBotInfo(bi)
		counts[b]++
	}

	for bucket, count := range counts {
		dutUtilizationMetric.Set(ctx, int64(count), bucket.board, bucket.model, bucket.pool, bucket.status, bucket.isLocked)
	}
}

func getBucketForBotInfo(bi *swarming.SwarmingRpcsBotInfo) dutUtilizationBucket {
	bucket := dutUtilizationBucket{
		board:    "[None]",
		model:    "[None]",
		pool:     "[None]",
		status:   "[None]",
		isLocked: false,
	}
	dutState := ""
	for _, d := range bi.Dimensions {
		switch d.Key {
		case "dut_state":
			dutState = summarizeValues(d.Value)
		case "label-board":
			bucket.board = summarizeValues(d.Value)
		case "label-model":
			bucket.model = summarizeValues(d.Value)
		case "label-pool":
			bucket.pool = summarizeValues(d.Value)
		default:
			// Ignore other dimensions.
		}
	}
	bucket.status = inferDUTStatus(bi.State, dutState)
	return bucket
}

// inferDUTStatus determines the DUT status similar to the concept in Autotest.
//
// The returned values correspond to the Status definition at
// https://chromium.googlesource.com/chromiumos/third_party/autotest/+/e75ac7a5609a1e7463fd7dba9b1890bb0fc94944/client/common_lib/host_states.py#13
func inferDUTStatus(botState, dutState string) string {
	// botState values are defined at
	// https://chromium.googlesource.com/infra/luci/luci-py/+/fcbc3c95fb00f8f16c002041c95a86b7f7274fcd/appengine/swarming/proto/api/swarming.proto#172
	// dutState values are defined at
	// https://chromium.googlesource.com/infra/infra/+/e70c5ed1f9dddec833fad7e87567c0ded19fd565/go/src/infra/cmd/skylab_swarming_worker/internal/botinfo/botinfo.go#32
	switch dutState {
	case "ready":
		switch botState {
		case "IDLE":
			return "Ready"
		case "BUSY":
			return "Running"
		default:
			return "[None]"
		}

	case "running":
		return "Running"

	case "needs_cleanup":
		if botIsHealthy(botState) {
			// We count time spent waiting for a cleanupp task to be assigned as time
			// spent Cleaning.
			return "Cleaning"
		}
		return "[None]"

	case "needs_reset":
		if botIsHealthy(botState) {
			// We count time spent waiting for a reset task to be assigned as time
			// spent Resetting.
			return "Resetting"
		}
		return "[None]"

	case "needs_repair":
		if botIsHealthy(botState) {
			// We count time spent waiting for a repair task to be assigned as time
			// spent Repairing.
			return "Repairing"
		}
		return "[None]"

	case "needs_verify":
		if botIsHealthy(botState) {
			// We count time spent waiting for a verify task to be assigned as time
			// spent Verifying.
			return "Verifying"
		}
		return "[None]"

	case "repair_failed":
		switch botState {
		case "IDLE":
			return "RepairFailed"
		case "BUSY":
			// TODO(pprabhu) Repeated attempts to repair a RepairFailed DUT are
			// better counted towards RepairFailed.
			return "Repairing"
		default:
			return "[None]"
		}

	default:
		return "[None]"
	}
}

func botIsHealthy(botState string) bool {
	return botState == "IDLE" || botState == "BUSY"
}

func summarizeValues(vs []string) string {
	switch len(vs) {
	case 0:
		return "[None]"
	case 1:
		return vs[0]
	default:
		return "[Multiple]"
	}
}
