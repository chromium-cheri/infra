package dut

import (
	"context"
	"infra/cmd/cf/internal/api"
	"infra/libs/skylab/common/heuristics"
)

func getDutInfo(ctx context.Context, hostname string) (*api.DUTInfo, error) {
	info := &api.DUTInfo{
		Hostname: heuristics.NormalizeBotNameToDeviceName(hostname),
	}
	return info, nil
}
