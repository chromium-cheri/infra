package swarming

import (
	"context"

	swarming_api "go.chromium.org/luci/common/api/swarming/swarming/v1"
)

// Client defines an interface used to interact with a swarming service.
// It is implemented by infra/libs/skylab/swarming.Client
type Client interface {
	CreateTask(context.Context, *swarming_api.SwarmingRpcsNewTaskRequest) (*swarming_api.SwarmingRpcsTaskRequestMetadata, error)
	GetResults(ctx context.Context, IDs []string) ([]*swarming_api.SwarmingRpcsTaskResult, error)
	GetTaskURL(taskID string) string
}
