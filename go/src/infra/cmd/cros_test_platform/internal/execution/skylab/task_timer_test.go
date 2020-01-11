package skylab

import (
	"testing"
	"time"
)

func TestTaskTimer(t *testing.T) {
	var zeroTS time.Time
	epoch := time.Now()

	cases := []struct {
		tag                   string
		constraints           timeConstraints
		now                   time.Time
		wantDeadline          time.Time
		wantSchedulingTimeout time.Duration
		wantExecutionTimeout  time.Duration
	}{
		{
			tag:                   "empty constraints",
			constraints:           timeConstraints{},
			now:                   epoch,
			wantDeadline:          zeroTS,
			wantSchedulingTimeout: 0,
			wantExecutionTimeout:  0,
		},
		{
			tag: "only request timeout set, check immediately",
			constraints: timeConstraints{
				ctpCreated:     epoch,
				requestTimeout: 1 * time.Hour,
			},
			now:                   epoch,
			wantDeadline:          epoch.Add(1*time.Hour - taskCleanupGracePeriod),
			wantSchedulingTimeout: 1 * time.Hour,
			wantExecutionTimeout:  1 * time.Hour,
		},
		{
			tag: "only request timeout set, check within timeout",
			constraints: timeConstraints{
				ctpCreated:     epoch,
				requestTimeout: 1 * time.Hour,
			},
			now:                   epoch.Add(15 * time.Minute),
			wantDeadline:          epoch.Add(1*time.Hour - taskCleanupGracePeriod),
			wantSchedulingTimeout: 45 * time.Minute,
			wantExecutionTimeout:  45 * time.Minute,
		},
		{
			tag: "only request timeout set, check after timeout",
			constraints: timeConstraints{
				ctpCreated:     epoch,
				requestTimeout: 1 * time.Hour,
			},
			now:                   epoch.Add(2 * time.Hour),
			wantDeadline:          epoch.Add(1*time.Hour - taskCleanupGracePeriod),
			wantSchedulingTimeout: minimumTimeout,
			wantExecutionTimeout:  minimumTimeout,
		},
		{
			tag: "only execution timeout set, check immediately",
			constraints: timeConstraints{
				ctpStarted:          epoch,
				ctpExecutionTimeout: 1 * time.Hour,
			},
			now:                   epoch,
			wantDeadline:          epoch.Add(1*time.Hour - taskCleanupGracePeriod),
			wantSchedulingTimeout: 1 * time.Hour,
			wantExecutionTimeout:  1 * time.Hour,
		},
		{
			tag: "only execution timeout set, check within timeout",
			constraints: timeConstraints{
				ctpStarted:          epoch,
				ctpExecutionTimeout: 1 * time.Hour,
			},
			now:                   epoch.Add(15 * time.Minute),
			wantDeadline:          epoch.Add(1*time.Hour - taskCleanupGracePeriod),
			wantSchedulingTimeout: 45 * time.Minute,
			wantExecutionTimeout:  45 * time.Minute,
		},
		{
			tag: "only execution timeout set, check after timeout",
			constraints: timeConstraints{
				ctpStarted:          epoch,
				ctpExecutionTimeout: 1 * time.Hour,
			},
			now:                   epoch.Add(2 * time.Hour),
			wantDeadline:          epoch.Add(1*time.Hour - taskCleanupGracePeriod),
			wantSchedulingTimeout: minimumTimeout,
			wantExecutionTimeout:  minimumTimeout,
		},
		{
			tag: "execution starts immediately with smaller request timeout, check within timeout",
			constraints: timeConstraints{
				ctpCreated:          epoch,
				ctpStarted:          epoch,
				requestTimeout:      1 * time.Hour,
				ctpExecutionTimeout: 2 * time.Hour,
			},
			now:                   epoch.Add(45 * time.Minute),
			wantDeadline:          epoch.Add(1*time.Hour - taskCleanupGracePeriod),
			wantSchedulingTimeout: 15 * time.Minute,
			wantExecutionTimeout:  15 * time.Minute,
		},
	}

	for _, c := range cases {
		t.Run(c.tag, func(t *testing.T) {
			if got := c.constraints.GetDeadline(c.now); c.wantDeadline != got {
				t.Errorf("Incorrect deadline, want %s got %s", c.wantDeadline.String(), got.String())
			}
			if got := c.constraints.GetSchedulingTimeout(c.now); c.wantSchedulingTimeout != got {
				t.Errorf("Incorrect scheduling timeout, want %s got %s", c.wantSchedulingTimeout.String(), got.String())
			}
			if got := c.constraints.GetExecutionTimeout(c.now); c.wantExecutionTimeout != got {
				t.Errorf("Incorrect execution timeout, want %s got %s", c.wantExecutionTimeout.String(), got.String())
			}
		})
	}
}
