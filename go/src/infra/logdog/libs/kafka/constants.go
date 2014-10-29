// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package kafka

import (
	"fmt"
)

// A Kafka topic.
type Topic string

const (
	// The default Logdog topic.
	DefaultTopic Topic = "chrome-infra.logdog.logs"
)

// Only alphanumeric characters, hyphen, and underscore are allowed as Kafka topic names. See:
// https://issues.apache.org/jira/browse/KAFKA-495?focusedCommentId=13463390#comment-13463390
func (t Topic) Validate() error {
	for _, r := range t {
		switch {
		case (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') ||
			r == '.' || r == '_' || r == '-':
			// This is a valid topic character.

		default:
			return fmt.Errorf("Topic [%s] contains an invalid character (%c).", t, r)
		}
	}
	return nil
}
