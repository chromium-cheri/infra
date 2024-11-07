// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build windows

package build

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"infra/build/siso/o11y/clog"
)

var (
	modKernel32                  = windows.NewLazyDLL("kernel32.dll")
	getProcessInformation = modKernel32.NewProc("GetProcessInformation")
	procCreateToolhelp32Snapshot = modKernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32First           = modKernel32.NewProc("Process32FirstW")
	procProcess32Next            = modKernel32.NewProc("Process32NextW")
)

const maxPath = 260

// https://learn.microsoft.com/en-us/windows/win32/api/tlhelp32/ns-tlhelp32-processentry32w
type processEntry32 struct {
	Size              uint32
	CntUsage          uint32
	ProcessID         uint32
	DefaultHeapID     uintptr
	ModuleID          uint32
	CntThreads        uint32
	ParentProcessID   uint32
	PriorityClassBase int32
	Flags             uint32
	ExeFile           [maxPath]uint16
}

func processList(ctx context.Context) {
	const th32csSnapProcess = 0x00000002
	handle, _, _ := procCreateToolhelp32Snapshot.Call(th32csSnapProcess, 0)
	if handle < 0 {
		clog.Warningf(ctx, "failed to get snapshot: %v", windows.GetLastError())
		return
	}
	defer windows.CloseHandle(windows.Handle(handle))

	var entry processEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	ret, _, _ := procProcess32First.Call(handle, uintptr(unsafe.Pointer(&entry)))
	if ret == 0 {
		clog.Warningf(ctx, "failed to call process first: %v", windows.GetLastError())
		return
	}
	var sb strings.Builder
	for {
		procStat(ctx, entry, &sb)
		ret, _, _ = procProcess32Next.Call(handle, uintptr(unsafe.Pointer(&entry)))
		if ret == 0 {
			break
		}
	}
	clog.Infof(ctx, "process list:\n%s", sb.String())
}

func procStat(ctx context.Context, entry processEntry32, w io.Writer) {
	pid := int(entry.ProcessID)
	if pid == 0 {
		return
	}
	ppid := int(entry.ParentProcessID)
	i := slices.Index(entry.ExeFile[:], 0)
	if i < 0 {
		i = len(entry.ExeFile)
	}
	exe := syscall.UTF16ToString(entry.ExeFile[:i])
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		fmt.Fprintf(w, "%d\t%d\t%s\terr:%v\n", pid, ppid, exe, err)
		return
	}
	defer windows.CloseHandle(handle)
	var creationTime, exitTime, kernelTime, userTime windows.Filetime
	err = windows.GetProcessTimes(handle, &creationTime, &exitTime, &kernelTime, &userTime)
	if err != nil {
		clog.Warningf(ctx, "failed get process time pid=%d: %v", pid, err)
		return
	}
	// https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/ne-processthreadsapi-process_information_class
	const processAppMemoryInfo = 2
	// https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/ns-processthreadsapi-app_memory_information
	type appMemoryInfo struct {
		AvailableCommit        uint64
		PrivateCommitUsage     uint64
		PeakPrivateCommitUsage uint64
		TotalCommitUsage       uint64
	}
	var memInfo appMemoryInfo
	_, _, _ = getProcessInformation.Call(
		uintptr(handle),
		uintptr(processAppMemoryInfo),
		uintptr(unsafe.Pointer(&memInfo)),
		uintptr(unsafe.Sizeof(memInfo)))
	fmt.Fprintf(w, "%d\t%d\t%s\tuser=%s kernel=%s peak=%d total=%d\n", pid, ppid, exe, filetimeToDuration(userTime), filetimeToDuration(kernelTime), memInfo.PeakPrivateCommitUsage, memInfo.TotalCommitUsage)
}

func filetimeToDuration(ft windows.Filetime) time.Duration {
	return time.Duration((int64(ft.HighDateTime)<<32 + int64(ft.LowDateTime)) * 100)
}
