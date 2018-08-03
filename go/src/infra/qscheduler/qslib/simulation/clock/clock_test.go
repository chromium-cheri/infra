// Things to test:
// 1: timers fire when they are supposed to, after adding time.
// 2: channels close when their timer context closes.

package clock

import (
	"context"
	"testing"
	"time"
)

func TestAddTimeBlocks(t *testing.T) {
	ctx := context.Background()
	clk := NewMockClock(time.Unix(100, 100))

	after := clk.After(ctx, 1*time.Second)

	select {
	case <-after:
		t.Errorf(".After channel readable prior to elapsed interval.")
	default:
	}

	ack := make(chan bool)

	go func() {
		clk.Add(5 * time.Second)
		ack <- true
	}()

	time.Sleep(100 * time.Millisecond)

	select {
	case <-ack:
		t.Errorf(".Add returned before consumers read from timer.")
	default:
	}

	_, ok := <-after
	if !ok {
		t.Errorf(".After channel was unexpectedly closed.")
	}
}
