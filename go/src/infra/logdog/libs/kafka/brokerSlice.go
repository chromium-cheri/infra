// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package kafka

import (
	"errors"
	"strings"
)

// Appendable type used for the 'broker' argument.
type BrokerSlice []string

// Implements flag.Value
func (s *BrokerSlice) String() string {
	return strings.Join(*s, ",")
}

// Implements flag.Value
func (s *BrokerSlice) Set(value string) error {
	if value == "" {
		return errors.New("Cannot have an empty broker.")
	}

	*s = append(*s, value)
	return nil
}

// Validates that a BrokerSlice is suitable for a Kafka client configuration.
func (s BrokerSlice) Validate() error {
	if len(s) == 0 {
		return errors.New("You must supply at least one Kafka broker address.")
	}
	return nil
}

// Converts a broker slice into a string slice. This is useful for NewClient, which accepts
// a string slice of broker addresses.
func (s BrokerSlice) ToStringSlice() []string {
	result := make([]string, len(s))
	for idx, broker := range s {
		result[idx] = broker
	}
	return result
}
