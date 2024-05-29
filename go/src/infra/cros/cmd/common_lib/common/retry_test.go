// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common_test

import (
	"context"
	"fmt"
	"infra/cros/cmd/common_lib/common"
	"testing"
	"time"
)

func TestDoubleUpDelay(t *testing.T) {
	delayer := common.NewDoubleUpDelay(time.Second)
	_, err := common.Retry(context.Background(), "", 4, delayer, func() (any, error) {
		return nil, alwaysError()
	})
	if err == nil {
		t.Fatalf("Expected error, got nil")
	}
	if delayer.(*common.DoubleUpDelay).GetDelay() != time.Second*8 {
		t.Fatalf("Expected delay of 8 seconds, got %s", delayer.(*common.DoubleUpDelay).GetDelay())
	}
}

func TestDoubleUpDelay_NoDelay(t *testing.T) {
	delayer := common.NewDoubleUpDelay(time.Second)
	_, err := common.Retry(context.Background(), "", 4, delayer, func() (any, error) {
		return nil, alwaysPass()
	})

	if err != nil {
		t.Fatalf("Expected nil, got %s", err)
	}
	if delayer.(*common.DoubleUpDelay).GetDelay() != time.Second*1 {
		t.Fatalf("Expected delay of 1 second, got %s", delayer.(*common.DoubleUpDelay).GetDelay())
	}
}

func TestDoubleUpDelay_PassAfterOne(t *testing.T) {
	failedOnce := false
	delayer := common.NewDoubleUpDelay(time.Second)
	_, err := common.Retry(context.Background(), "", 4, delayer, func() (any, error) {
		if failedOnce {
			failedOnce = true
			return nil, alwaysError()
		}
		return nil, alwaysPass()
	})

	if err != nil {
		t.Fatalf("Expected nil, got %s", err)
	}
	if delayer.(*common.DoubleUpDelay).GetDelay() != time.Second*1 {
		t.Fatalf("Expected delay of 1 second, got %s", delayer.(*common.DoubleUpDelay).GetDelay())
	}
}

func alwaysError() error {
	return fmt.Errorf("this is an error")
}

func alwaysPass() error {
	return nil
}
