package main

import (
	"strings"
	"testing"
	"time"
)

func TestCallNullaryFuncWithTimeout(t *testing.T) {
	// t.Parallel() -- This thing tests goroutine timeouts.
	// Out of an abundance of caution, disable test parallelism.

	// Be careful not to waste resources in the (unlikely?) event of a bug.
	// The callback should NOT be an infinite loop.
	status, err := callNullaryFuncWithTimeout(
		time.Nanosecond,
		func() error {
			time.Sleep(time.Second)
			return nil
		},
	)

	if status != interrupted {
		t.Errorf("bad status: %s", status)
	}
	if err == nil {
		t.Errorf("error is unexpectedly nil")
	}
	if !strings.Contains(err.Error(), "deadline exceeded") {
		t.Errorf("error message looks wrong: %s", err)
	}
}
