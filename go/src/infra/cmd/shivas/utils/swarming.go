package utils

import (
	"fmt"
	"strings"

	swarming "go.chromium.org/luci/common/api/swarming/swarming/v1"

	"infra/cmd/shivas/site"
)

const (
	// SSWPath is the default path for skylab_swarming_worker
	SSWPath = "/opt/infra-tools/skylab_swarming_worker"

	// LuciProject is used to tag the chromeos tasks.
	LuciProject = "chromeos"
	// DeployTaskExecutionTimeout is the default timeout for deploy tasks.
	DeployTaskExecutionTimeout = 18000
	// DeployTaskExpiryTimeout is the default timeout for task expiry.
	DeployTaskExpiryTimeout = 7200
	// DeployTaskPriority is the default priority for the task.
	DeployTaskPriority = 29
	// DUTIDDimensionKey is the dimension key for dut ID.
	DUTIDDimensionKey = "dut_id"
	// PoolDimensionKey is the dimension key for pool.
	PoolDimensionKey = "pool"
)

func newLogLocation(env site.Environment, attemptID string) string {
	return fmt.Sprintf("logdog://%s/%s/%s/+/annotations", env.LogdogService, LuciProject, attemptID)
}

func deployTaskCommand(logLocation string, actions []string) []string {
	cmd := []string{SSWPath}
	if actions != nil {
		cmd = append(cmd, "-actions", strings.Join(actions, ","))
	}
	if logLocation != "" {
		cmd = append(cmd, "-logdog-annotation-url", logLocation)
	}
	cmd = append(cmd, "-task-name", "deploy")
	return cmd
}

func deployTaskTags(attemptID, dutID, logLocation string, newTags []string) []string {
	tags := []string{}
	tags = append(tags, newTags...)
	tags = append(tags, "skylab:fleet_admin")
	tags = append(tags, "task:Deploy")
	tags = append(tags, fmt.Sprintf("luci_project:%s", LuciProject))
	tags = append(tags, fmt.Sprintf("deployAttemptID:%s", attemptID))
	tags = append(tags, fmt.Sprintf("deploy_task:%s", dutID))
	tags = append(tags, fmt.Sprintf("log_location:%s", logLocation))
	return tags
}

// DeployDutTask creates a task request for deploy task based on the input
func DeployDutTask(env site.Environment, timeout int64, user, attemptID, dutID, pool string, actions, dimensions []string) *swarming.SwarmingRpcsNewTaskRequest {
	logLocation := newLogLocation(env, attemptID)
	dims := []*swarming.SwarmingRpcsStringPair{
		{
			Key:   DUTIDDimensionKey,
			Value: dutID,
		},
		{
			Key:   PoolDimensionKey,
			Value: pool,
		},
	}
	for _, dim := range dimensions {
		d := strings.Split(dim, ":")
		if len(d) == 2 {
			dims = append(dims, &swarming.SwarmingRpcsStringPair{
				Key:   d[0],
				Value: d[1],
			})
		}
	}

	if timeout == 0 {
		timeout = DeployTaskExecutionTimeout
	}

	req := &swarming.SwarmingRpcsNewTaskRequest{
		EvaluateOnly: false,
		Name:         "Deploy",
		Priority:     DeployTaskPriority,
		Tags:         deployTaskTags(attemptID, dutID, logLocation, []string{}),
		TaskSlices: []*swarming.SwarmingRpcsTaskSlice{
			{
				ExpirationSecs: DeployTaskExpiryTimeout,
				Properties: &swarming.SwarmingRpcsTaskProperties{
					Command:              deployTaskCommand(logLocation, actions),
					Dimensions:           dims,
					ExecutionTimeoutSecs: timeout,
					Idempotent:           false,
				},
				WaitForCapacity: true,
			},
		},
		User:           user,
		ServiceAccount: env.SwarmingServiceAccount,
	}
	return req
}
