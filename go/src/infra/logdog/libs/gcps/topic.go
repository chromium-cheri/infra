// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gcps

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// A topic name.
type Topic string

// Convert a Topic into a string.
func (t Topic) String() string {
	return string(t)
}

// Validates a topic name. Topic naming is described in:
// https://cloud.google.com/pubsub/overview#names
//
// As of 'v1beta2', a topic must:
// - start with a lowercase letter
// - end with a lowercase letter or number
// - contain only lowercase letters, numbers, dashes (-), underscores (_) or periods (.)
// - be between 3 and 255 characters in length
// - cannot begin with the string goog.
//
func (t Topic) Validate() error {
	s := string(t)

	if l := len(s); l < 3 || l > 255 {
		return fmt.Errorf("Length (%d) must be between 3 and 255.", l)
	}

	if strings.HasPrefix(s, "goog") {
		return errors.New("Topic cannot begin with 'goog'.")
	}

	// Validate correctness.
	for i, r := range s {
		if r >= unicode.MaxASCII {
			return fmt.Errorf("Non-ASCII character found at index #%d", i)
		}

		// Is 'r' an ASCII lower-case letter?
		if !(r >= 'a' && r <= 'z') {
			if i == 0 {
				return errors.New("Topic names must begin with a lower-case letter.")
			}

			// Is 'r' an ASCII number?
			if !(r >= '0' && r <= '9') {
				if i == len(s)-1 {
					return errors.New("Topic names must end with a lower-case letter or a number.")
				}

				// Is 'r' a legal mid-topic value?
				if !(r == '-' || r == '_' || r == '.') {
					return fmt.Errorf("Illegal character '%c' found at index #%d", r, i)
				}
			}
		}
	}
	return nil
}
