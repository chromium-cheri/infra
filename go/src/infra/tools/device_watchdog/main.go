// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build android

// Watchdog daemon for android devices. It will attempt to reboot the device
// if its uptime exceeds a specified maximum.
package main

/*
#cgo LDFLAGS: -landroid -llog

#include <android/log.h>
#include <string.h>
*/
import "C"

import (
	"flag"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"github.com/luci/luci-go/common/runtime/paniccatcher"
)

var (
	logHeader = C.CString("CIT_DeviceWatchdog")
)

type logLevel int

const (
	logInfo = iota
	logWarning
	logError
)

func (l logLevel) getLogLevel() C.int {
	switch l {
	case logInfo:
		return C.ANDROID_LOG_INFO
	case logWarning:
		return C.ANDROID_LOG_WARN
	case logError:
		return C.ANDROID_LOG_ERROR
	default:
		panic("Unknown log level.")
	}
}

func logcatLog(level logLevel, format string, args ...interface{}) {
	cmsg := C.CString(fmt.Sprintf(format, args...))
	defer C.free(unsafe.Pointer(cmsg))
	C.__android_log_write(level.getLogLevel(), logHeader, cmsg)
}

// Spawn a child process via exec.
func daemonize(maxUptime int) (int, error) {
	binary, err := os.Readlink("/proc/self/exe")
	if err != nil {
		return 0, err
	}
	cmd := exec.Command(binary, "--max-uptime", strconv.Itoa(maxUptime), "--skip-daemonize")
	err = cmd.Start()
	if err != nil {
		return 0, err
	}
	return cmd.Process.Pid, nil
}

type uptimeResult struct {
	Uptime time.Duration
	Err    error
}

// Read from /proc/uptime. Expected format:
// "uptime_in_seconds cpu_idle_time_in_seconds"
// Return the uptime via a channel for use with timeouts.
func getDeviceUptime(c chan uptimeResult) {
	bytes, err := ioutil.ReadFile("/proc/uptime")
	if err != nil {
		c <- uptimeResult{Uptime: 0, Err: fmt.Errorf("unable to open /proc/uptime: %s", err.Error())}
		return
	}
	// Split on the space to get uptime and drop cpu idle time.
	uptimeFields := strings.Fields(string(bytes))
	if len(uptimeFields) == 0 {
		c <- uptimeResult{Uptime: 0, Err: fmt.Errorf("unable to parse /proc/uptime")}
		return
	}
	uptime, err := strconv.ParseFloat(uptimeFields[0], 64)
	if err != nil {
		c <- uptimeResult{Uptime: 0, Err: fmt.Errorf("unable to parse uptime: %s", err.Error())}
		return
	}
	c <- uptimeResult{Uptime: time.Duration(uptime * float64(time.Second)), Err: nil}
}

// Reboot device by writing to sysrq-trigger. See:
// https://www.kernel.org/doc/Documentation/sysrq.txt
func rebootDevice() error {
	fd, err := os.OpenFile("/proc/sysrq-trigger", os.O_WRONLY, 0)
	if err != nil {
		return fmt.Errorf("Can't open /proc/sysrq-trigger: %s", err.Error())
	}
	defer fd.Close()
	_, err = fd.Write([]byte("b"))
	if err != nil {
		return fmt.Errorf("Can't reboot: %s", err.Error())
	}
	return fmt.Errorf("I just rebooted. How am I still alive?!?\n")
}

func realMain() int {
	maxUptimeFlag := flag.Int("max-uptime", 120, "Maximum uptime in minutes before a reboot is triggered.")
	skipDaemonizeFlag := flag.Bool("skip-daemonize", false, "Skips the daemonize logic. Otherwise it will spawn a copy daemon and exit.")
	flag.Parse()

	if !*skipDaemonizeFlag {
		pid, err := daemonize(*maxUptimeFlag)
		if err != nil {
			logcatLog(logError, "Failed to daemonize: %s", err.Error())
			return 1
		}
		logcatLog(logInfo, "Child spawned with pid %d, exiting parent\n", pid)
		return 0
	}

	var uptimeRes uptimeResult
	maxUptime := time.Duration(*maxUptimeFlag) * time.Minute
	consecutiveTimeouts := 0
	maxTimeouts := 5
	for {
		c := make(chan uptimeResult, 1)
		go getDeviceUptime(c)
		select {
		case uptimeRes = <-c:
			consecutiveTimeouts = 0
		case <-time.After(5 * time.Second):
			consecutiveTimeouts++
		}
		if consecutiveTimeouts == maxTimeouts {
			logcatLog(logError, "%d consective timeouts when fetching uptime. Triggering reboot", maxTimeouts)
			break
		} else if consecutiveTimeouts > 0 {
			logcatLog(logError, "Timeout when fetching uptime. Sleeping for 60s and trying again.")
			time.Sleep(60 * time.Second)
			continue
		}
		if uptimeRes.Err != nil {
			logcatLog(logError, "Failed to get uptime: %s", uptimeRes.Err.Error())
			return 1
		}

		if uptimeRes.Uptime > maxUptime {
			logcatLog(logInfo, "Max uptime exceeded: (%s > %s)\n", uptimeRes.Uptime, maxUptime)
			break
		}
		logcatLog(logInfo, "No need to reboot, uptime < max_uptime: (%s < %s)\n", uptimeRes.Uptime, maxUptime)
		time.Sleep(maxUptime - uptimeRes.Uptime + time.Second)
	}
	if err := rebootDevice(); err != nil {
		logcatLog(logError, "Failed to reboot device: %s", err.Error())
		return 1
	}
	return 0
}

func main() {
	paniccatcher.Do(func() {
		os.Exit(realMain())
	}, func(p *paniccatcher.Panic) {
		logcatLog(logError, "Panic: %s\n%s", p.Reason, p.Stack)
		os.Exit(1)
	})
}
