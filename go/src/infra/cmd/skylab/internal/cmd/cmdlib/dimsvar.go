// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmdlib

import (
	"fmt"
	"strings"
)

// DimsVar is a handle to leaseDutRun that implements the Value interface
// and allows the dims map to be modified.
type DimsVar struct {
	Handle *map[string]string
}

// String returns the default value for dimensions represented as a string.
// The default value is an empty map, which stringifies to an empty string.
func (d DimsVar) String() string {
	return ""
}

// Set populates the dims map with comma-delimited key-value pairs.
// Setting the dims map always succeeds, regardless of what string is given.
func (d DimsVar) Set(newval string) error {
	if d.Handle == nil {
		panic("DimsVar handle must be pointing at a map[string]string!")
	}
	if len(*d.Handle) == 0 {
		*d.Handle = make(map[string]string)
	}
	// strings.Split, if given an empty string, will produce a
	// slice containing a single string.
	if len(newval) > 0 {
		for _, entry := range strings.Split(newval, ",") {
			key, val, err := splitKeyVal(entry)
			if err != nil {
				return err
			}
			(*d.Handle)[key] = val
		}
	}
	return nil
}

// splitKeyVal splits a string with "=" into two key-value pairs,
// and returns an error if this is impossible.
// Strings with multiple "=" values are considered malformed.
func splitKeyVal(s string) (string, string, error) {
	res := strings.Split(s, "=")
	switch len(res) {
	case 0, 1:
		return "", "", fmt.Errorf(`string (%s) does not contain a key and value`, s)
	case 2:
		return res[0], res[1], nil
	}
	return "", "", fmt.Errorf(`string (%s) contains more than too many %d "=" chars`, s, len(res))
}
