package skylab

import (
	"testing"
	"time"
)

func TestTaskTimer(t *testing.T) {
	now := time.Now()

	cases := []struct {
		tag                   string
		taskTimer             taskTimer
		now                   time.Time
		wantDeadline          time.Time
		wantSchedulingTimeout time.Duration
		wantExecutionTimeout  time.Duration
	}{
		{
			tag: "dummy",
			taskTimer: taskTimer{
				ctpCreated:          now,
				ctpStarted:          now,
				ctpExecutionTimeout: time.Duration(0),
				requestTimeout:      time.Duration(0),
			},
			now:                   now,
			wantDeadline:          now,
			wantSchedulingTimeout: time.Duration(0),
			wantExecutionTimeout:  time.Duration(0),
		},
	}

	for _, c := range cases {
		t.Run(c.tag, func(t *testing.T) {
			if got := c.taskTimer.GetDeadline(now); c.wantDeadline != got {
				t.Errorf("Incorrect deadline, want %s got %s", c.wantDeadline.String(), got.String())
			}
			if got := c.taskTimer.GetSchedulingTimeout(now); c.wantSchedulingTimeout != got {
				t.Errorf("Incorrect scheduling timeout, want %s got %s", c.wantSchedulingTimeout.String(), got.String())
			}
			if got := c.taskTimer.GetExecutionTimeout(now); c.wantExecutionTimeout != got {
				t.Errorf("Incorrect execution timeout, want %s got %s", c.wantExecutionTimeout.String(), got.String())
			}
		})
	}
}
