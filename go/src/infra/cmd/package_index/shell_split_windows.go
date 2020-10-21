// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build windows

package main

import (
	"runtime"
	"syscall"

	"golang.org/x/sys/windows"
)

// shellSplit splits cmd into a parsed list of args.
// This method should only be run on windows.
func shellSplit(cmd string) ([]string, error) {
	if runtime.GOOS != "windows" {
		panic("should only be run on windows")
	}

	u, err := windows.UTF16PtrFromString(cmd)
	if err != nil {
		return nil, err
	}

	argc := int32(0)
	argv, err := syscall.CommandLineToArgv(u, &argc)
	if err != nil {
		return nil, err
	}

	args := []string{}
	for _, arg := range argv {
		u16 := arg[:]
		args = append(args, windows.UTF16ToString(u16))
	}
	return args, nil
}
