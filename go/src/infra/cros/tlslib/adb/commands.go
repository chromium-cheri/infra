// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package adb

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/crypto/ssh"
)

// ShellCommand returns a command in Android shell via adb.
func (d *Device) ShellCommand(ctx context.Context, name string, args ...string) Cmd {
	// adb shell executes the command via /bin/sh, so here it is necessary
	// to escape.
	cmd := "exec " + EscapeSlice(append([]string{name}, args...))
	return d.Command(ctx, "shell", cmd)
}

// SurfaceFlingerLatencyCommand returns a command specifically for calling the
// SurfaceFlinger command for latency, via adb.
// TODO(b/232537114): Remove after logic behind "d.ShellCommand" is made more robust.
func (d *Device) SurfaceFlingerLatencyCommand(ctx context.Context, surfaceViewName string) Cmd {
	return d.Command(ctx, "shell", "exec", "dumpsys", "SurfaceFlinger", "--latency", "\""+surfaceViewName+"\"")
}

// SendIntentCommand returns a Cmd to send an intent with "am start" command.
func (d *Device) SendIntentCommand(ctx context.Context, action, data string) Cmd {
	args := []string{"start", "-a", action}
	if len(data) > 0 {
		args = append(args, "-d", data)
	}
	return d.ShellCommand(ctx, "am", args...)
}

// GetProp returns the Android system property indicated by the specified key.
func (d *Device) GetProp(ctx context.Context, key string) (string, error) {
	o, err := d.ShellCommand(ctx, "getprop", key).Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(o)), nil
}

// BroadcastResult is the parsed result of an Android Activity Manager broadcast.
type BroadcastResult struct {
	// The result value of the broadcast.
	Result int
	// Optional: Additional data to be passed with the result.
	Data *string
	// Optional: A bundle of extra data passed with the result.
	// TODO(springerm): extras is a key-value map and should be parsed.
	Extras *string
}

const (
	// Activity.RESULT_OK
	intentResultActivityResultOk = -1
)

// BroadcastIntent broadcasts an intent with "am broadcast" and returns the result.
func (d *Device) BroadcastIntent(ctx context.Context, action string, params ...string) (*BroadcastResult, error) {
	args := []string{"broadcast", "-a", action}
	args = append(args, params...)

	output, err := d.ShellCommand(ctx, "am", args...).Output()
	if err != nil {
		return nil, err
	}

	// TODO(springerm): Find a way to report metrics from Android apps, so we can avoid this parsing hackery.
	// broadcastResultRegexp matches the result from an Android Activity Manager broadcast.
	broadcastResultRegexp := regexp.MustCompile(`Broadcast completed: result=(-?[0-9]+)(, data="((\\.|[^\\"])*)")?(, extras: Bundle\[(.*)\])?`)
	m := broadcastResultRegexp.FindSubmatch(output)

	if m == nil {
		return nil, fmt.Errorf("unable to parse broadcast result for %s: %q: %v", action, output, err)
	}

	resultValue, err := strconv.Atoi(string(m[1]))
	if err != nil {
		return nil, fmt.Errorf("unable to parse broadcast result value for %s: %q", action, string(m[1]))
	}

	broadcastResult := BroadcastResult{}
	broadcastResult.Result = resultValue

	// `m[3]` matches the data value. `m[2]` matches the entire "data=\"...\"" part.
	// We have to check `m[2]` because the data could be an empty string, which is different from "no data", in which case we return nil.
	data := string(m[3])
	if string(m[2]) != "" {
		broadcastResult.Data = &data
	}

	extras := string(m[6])
	if string(m[5]) != "" {
		broadcastResult.Extras = &extras
	}

	return &broadcastResult, nil
}

// BroadcastIntentGetData broadcasts an intent with "am broadcast" and returns the result data.
func (d *Device) BroadcastIntentGetData(ctx context.Context, action string, params ...string) (string, error) {
	result, err := d.BroadcastIntent(ctx, action, params...)
	if err != nil {
		return "", err
	}

	if result.Result != intentResultActivityResultOk {
		if result.Data == nil {
			return "", fmt.Errorf("broadcast of %q failed, status = %d", action, result.Result)
		}

		return "", fmt.Errorf("broadcast of %q failed, status = %d, data = %q", action, result.Result, *result.Data)
	}

	if result.Data == nil {
		return "", fmt.Errorf("broadcast of %q has no result data", action)
	}

	return *result.Data, nil
}

// BugReport returns bugreport of the device.
func (d *Device) BugReport(ctx context.Context, path string) error {
	return d.Command(ctx, "bugreport", path).Run()
}

// TODO: (jonfan) move to a separate file
type Cmd interface {
	Run() error
	Output() ([]byte, error)
	CombinedOutput() ([]byte, error)
	// Start() error
}

type SSHCmd struct {
	client  *ssh.Client
	Args    []string
	session *ssh.Session
	cmd     string
	envs    map[string]string
}

func (c *SSHCmd) SetEnv(name string, value string) error {
	if c.envs == nil {
		c.envs = make(map[string]string)
	}
	c.envs[name] = value
	return nil
}

func (c *SSHCmd) Run() error {
	s, err := c.client.NewSession()
	if err != nil {
		return fmt.Errorf("runCmd: failed to create session, %v", err)
	}
	defer s.Close()

	cmd := c.getCmd()

	for key, element := range c.envs {
		s.Setenv(key, element)
	}

	s.Stdin = strings.NewReader(cmd)
	s.Stdout = os.Stdout
	s.Stderr = os.Stderr

	log.Printf("Running command: %s", cmd)
	// Always run commands under /bin/bash.
	err = s.Run("/bin/bash -")

	if err != nil {
		return fmt.Errorf("runCmd: failed to run command, %v", err)
	}

	return nil
}

func (c *SSHCmd) getCmd() string {
	return fmt.Sprintf("%s %s", c.cmd, strings.Join(c.Args, " "))
}

func (c *SSHCmd) Output() ([]byte, error) {
	s, err := c.client.NewSession()
	stdoutBuf := new(bytes.Buffer)
	if err != nil {
		return stdoutBuf.Bytes(), err
	}
	defer s.Close()

	// stdoutBuf := new(strings.Builder)

	cmd := c.getCmd()

	s.Stdin = strings.NewReader(cmd)
	// s.Stdout = io.MultiWriter(os.Stdout, stdoutBuf)
	s.Stdout = stdoutBuf
	// s.Stderr = os.Stderr

	log.Printf("Running command with output: %s", cmd)
	err = s.Run("/bin/bash -")

	// stdoutStr := stdoutBuf.String()
	if err != nil {
		return stdoutBuf.Bytes(), fmt.Errorf("runCmdOutput: failed to run command, %v", err)
	}

	return stdoutBuf.Bytes(), err
}

func (c *SSHCmd) CombinedOutput() ([]byte, error) {
	s, err := c.client.NewSession()
	stdoutBuf := new(bytes.Buffer)
	if err != nil {
		return stdoutBuf.Bytes(), err
	}
	defer s.Close()

	cmd := c.getCmd()

	s.Stdin = strings.NewReader(cmd)
	s.Stdout = io.MultiWriter(os.Stdout, stdoutBuf)
	s.Stderr = io.MultiWriter(os.Stderr, stdoutBuf)

	log.Printf("Running command with output: %s", cmd)
	err = s.Run("/bin/bash -")

	// stdoutStr := stdoutBuf.String()
	if err != nil {
		return stdoutBuf.Bytes(), fmt.Errorf("runCmdOutput: failed to run command, %v", err)
	}

	return stdoutBuf.Bytes(), err
}

// func (c *SSHCmd) Start() error {
// 	var err error
// 	c.session, err = c.client.NewSession()

// 	if err != nil {
// 		return err
// 	}
// 	defer c.session.Close()

// 	cmd := c.getCmd()
// 	c.session.Stdin = strings.NewReader(cmd)

// 	c.session.Stdout = os.Stdout
// 	c.session.Stderr = os.Stderr

// 	log.Printf("Running command with output: %s", cmd)
// 	err = c.session.Start("/bin/bash -")

// 	return err
// }
