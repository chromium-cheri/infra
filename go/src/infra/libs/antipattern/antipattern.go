// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package antipattern is a one-stop shop for all bad ideas.
//
// If you want a correct implementation of a bad idea, look no further.
package antipattern

import (
	"sync"
)

var globalsMutex sync.RWMutex
var globals = map[string]any{}

// SetGlobal sets a global variable goroutine-safely.
func SetGlobal(key string, value any) {
	globalsMutex.Lock()
	defer globalsMutex.Unlock()
	globals[key] = value
}

func getGlobal(key string) (any, bool) {
	globalsMutex.RLock()
	defer globalsMutex.RUnlock()
	v, ok := globals[key]
	return v, ok
}

// GetGlobal gets a global variable goroutine-safely.
func GetGlobal(key string) any {
	v, _ := getGlobal(key)
	return v
}

// GetGlobalT gets a global variable goroutine-safely and casts it to the desired type.
func GetGlobalT[T any](key string) (T, bool) {
	var zero T
	v, ok := getGlobal(key)
	if !ok {
		return zero, false
	}
	out, ok := v.(T)
	if !ok {
		return zero, false
	}
	return out, true
}
