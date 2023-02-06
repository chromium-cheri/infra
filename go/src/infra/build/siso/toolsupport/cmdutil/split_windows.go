// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build windows
// +build windows

package cmdutil

import (
	"reflect"
	"runtime"
	"syscall"
	"unsafe"
)

// Split splits cmd.exe's cmdline.
func Split(cmdline string) ([]string, error) {
	var argc int32
	argsPtr, err := syscall.UTF16PtrFromString(cmdline)
	if err != nil {
		return nil, err
	}
	sysArgv, err := syscall.CommandLineToArgv(argsPtr, &argc)
	if err != nil {
		return nil, err
	}
	defer syscall.LocalFree(syscall.Handle(uintptr(unsafe.Pointer(sysArgv))))
	args := make([]string, argc)
	for i, v := range (*sysArgv)[:argc] {
		// (*v) is [8192]uint16, but may be longer?
		var h reflect.SliceHeader
		h.Data = uintptr(unsafe.Pointer(v))
		h.Len = len(cmdline)
		h.Cap = len(cmdline)
		s := *(*[]uint16)(unsafe.Pointer(&h))
		args[i] = string(syscall.UTF16ToString(s))
	}
	runtime.KeepAlive(argsPtr)
	return args, nil
}
