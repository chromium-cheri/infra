// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bufio"
	"io"
	"log"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/net/context"

	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/retry"
	"github.com/luci/luci-go/common/system/environ"
	"github.com/luci/luci-go/common/system/exitcode"
)

// GitCommand describes an exec.Cmd-like interface to a Git command.
type GitCommand struct {
	// Git (required) is the path to the Git binary to run.
	Git string

	// Args is the set of aguments to pass to the Git command.
	Args []string

	// LowSpeedLimit, if >0, sets the low speed limit (in bytes) for the Git
	// process. If Git receives fewer than this many bytes per second, it is
	// considered to be in "low speed".
	//
	// See GIT_HTTP_LOW_SPEED_LIMIT environment variable for more information.
	LowSpeedLimit int

	// LowSpeedTime, if >0, sets the low speed time for the Git process. If Git
	// is in "low speed" for more than this amount of time, it will fail.
	LowSpeedTime time.Duration

	// RetryList is a list of per-line regular expressions to run on Git output.
	// If any of these expressions is encountered, the Git execution will be
	// considered transient, and it will re-execute on non-zero return code.
	RetryList []*regexp.Regexp

	// Env is the base environment to pass to the Git process. If this is empty,
	// environ.System will be used.
	Env environ.Env

	// Stdin will be used as the STDIN pipe for the Git process. If nil, os.Stdin
	// will be used.
	Stdin io.Reader

	// Stdout will receive the Git process' STDOUT. If nil, STDOUT will be
	// directed to os.Stdout.
	Stdout io.Writer

	// Stderr will receive the Git process' STDERR. If nil, STDERR will be
	// directed to os.Stdout.
	Stderr io.Writer

	// Retry is the retry Factory to use for retries. If nil, no retries will be
	// performed.
	Retry retry.Factory

	// transient is an atomically-accessed value that will be zero if no transient
	// strings were encountered and 1 if some were.
	transient int32
}

// Run executes the configured Git command. On success, it will return the
// return code from Git and a nil error. On failure, it will return an error
// describing that failure.
func (gc *GitCommand) Run(c context.Context) (int, error) {
	var rc int
	transientFailures := 0
	err := retry.Retry(c, retry.TransientOnly(gc.Retry), func() (err error) {
		var trigger Trigger
		stdoutPM := gc.makeMonitor(&trigger)
		stderrPM := gc.makeMonitor(&trigger)

		if rc, err = gc.runOnce(c, stdoutPM, stderrPM); err != nil {
			// Hard failure.
			return err
		}

		if rc != 0 {
			// Did we hit a transient error?
			transient := false
			if s := stdoutPM.Found; s != "" {
				log.Printf("WARNING: Transient error string identified in STDOUT: %q", s)
				transient = true
			}
			if s := stderrPM.Found; s != "" {
				log.Printf("WARNING: Transient error string identified in STDERR: %q", s)
				transient = true
			}

			if transient {
				return errors.WrapTransient(errors.New("transient error string encountered"))
			}
		}

		return nil
	}, func(err error, delay time.Duration) {
		log.Printf("WARNING: Retrying after %s (rc=%d): %s", delay, rc, err)
		transientFailures++
	})
	if err != nil && !errors.IsTransient(err) {
		// Hard failure.
		return 0, err
	}

	// Success or transient failure; propagate the last return code.
	if transientFailures > 0 {
		log.Printf("WARNING: Command completed with %d transient failure(s).", transientFailures)
	}
	return rc, nil
}

func (gc *GitCommand) makeMonitor(t *Trigger) *Monitor {
	return &Monitor{
		Expressions: gc.RetryList,
		Trigger:     t,
	}
}

func (gc *GitCommand) runOnce(c context.Context, stdoutPM, stderrPM *Monitor) (int, error) {
	env := gc.Env.Clone()
	if l := gc.LowSpeedLimit; l > 0 {
		env.Set("GIT_HTTP_LOW_SPEED_LIMIT", strconv.Itoa(l))
	}
	if l := gc.LowSpeedTime; l > 0 {
		secs := int(l.Seconds())
		if secs <= 0 {
			// Handle rounding error.
			secs = 1
		}
		env.Set("GIT_HTTP_LOW_SPEED_TIME", strconv.Itoa(secs))
	}

	// Create internal cancellation function in case something goes wrong at
	// runtime.
	c, cancelFunc := context.WithCancel(c)
	defer cancelFunc()

	cmd := exec.CommandContext(c, gc.Git, gc.Args...)
	cmd.Env = env.Sorted()

	cmd.Stdin = gc.Stdin
	if cmd.Stdin == nil {
		cmd.Stdin = os.Stdin
	}

	var wg sync.WaitGroup
	pipeErrs := make(errors.MultiError, 0, 2)
	linkMonitor := func(m *Monitor, fn func() (io.ReadCloser, error), base, def io.Writer) error {

		pipe, err := fn()
		if err != nil {
			return errors.Annotate(err).Reason("failed to create pipe").Err()
		}

		r := io.Reader(pipe)
		if base == nil {
			base = def
		}
		if base != nil {
			r = io.TeeReader(r, base)
		}

		// Augment our "pipeErrs" error slice, and retain our error index.
		errIdx := len(pipeErrs)
		pipeErrs = append(pipeErrs, nil)

		wg.Add(1)
		go func() {
			defer wg.Done()

			if err := m.Consume(r); err != nil {
				pipeErrs[errIdx] = err
				cancelFunc()
			}
		}()

		return nil
	}

	if err := linkMonitor(stdoutPM, cmd.StdoutPipe, gc.Stdout, os.Stdout); err != nil {
		return 0, errors.Annotate(err).Reason("failed to create STDOUT pipe").Err()
	}

	if err := linkMonitor(stderrPM, cmd.StderrPipe, gc.Stderr, os.Stderr); err != nil {
		return 0, errors.Annotate(err).Reason("failed to create STDERR pipe").Err()
	}

	if err := cmd.Start(); err != nil {
		return 0, errors.Annotate(err).Reason("failed to start process").Err()
	}

	// Wait for our I/O to complete. This will terminate when our pipes have
	// closed, so we don't need to close them after this (double-close).
	wg.Wait()

	// Wait for our process to finish.
	if err := cmd.Wait(); err != nil {
		if rc, ok := exitcode.Get(err); ok {
			return rc, nil
		}
		return 0, errors.Annotate(err).Reason("failed to complete process").Err()
	}

	// If our pipes hit any errors, propagate them.
	if err := pipeErrs.First(); err != nil {
		return 0, pipeErrs
	}

	// Success!
	return 0, nil
}

// Monitor continuously monitors a Reader for expression lines. If one is
// encountered, or if an error is encountered, it will mark this state.
type Monitor struct {
	// Expressions is the set of per-line regular expressions to scan for.
	Expressions []*regexp.Regexp

	// Found will non-empty set to the line that matched an expression, if a match
	// is identified.
	Found string

	// Trigger is a shared trigger between Monitors. It allows one Monitor to
	// notify other Monitors that an expression has been found, enabling them to
	// stop wasting time scanning for one.
	//
	// If nil, no state sharing will occur.
	Trigger *Trigger
}

// Consume reads r and processes it line-by-line until it hits io.EOF. If
// expressions are encountered during processing, the first will be recorded
// in the Monitor's Found field.
//
// If io.EOF is encountered, Consume will return with a nil error return code.
// Otherwise, if an error is encountered, Consume will stop reading and return
// that error.
func (m *Monitor) Consume(r io.Reader) error {
	br := bufio.NewReader(r)

	// If we have regular expressions, read line-by-line and run each through the
	// full set of expressions. We will stop if our stream has ended (EOF), if we
	// encounter a regex hit, or if we are notified externally via trigger that
	// a regex hit has been found elsewhere.
	eof := false
	if len(m.Expressions) > 0 {
		for !(eof || m.Found) {
			if m.Trigger.Triggered() {
				// Fall back to fast path for the remainder of this stream.
				break
			}

			line, err := br.ReadString('\n')
			switch err {
			case nil: // Do nothing.
			case io.EOF:
				eof = true
			default:
				return errors.Annotate(err).Reason("failed to process stream").Err()
			}

			// Don't process empty lines. Likewise, if we were triggered during the
			// read, there's no point in running this line through the regex list.
			if line == "" || m.Trigger.Triggered() {
				continue
			}
			for _, re := range m.Expressions {
				if re.MatchString(line) {
					m.Trigger.Trigger()
					m.Found = line
					break
				}
			}
		}
	}

	// If we did not hit EOF, we still need to consume the remainder of the
	// Reader as part of our contract. Read from it in batches and dump it to
	// the void, since we don't actually need to process it.
	if !eof {
		if _, err := io.Copy(devNull{}, r); err != nil {
			return errors.Annotate(err).Reason("failed to consume stream remainder").Err()
		}
	}
	return nil
}

type devNull struct{}

func (dn devNull) Write(b []byte) (int, error) { return len(b), nil }

// Trigger is a shared boolean object.
//
// A nil Trigger is valid, and can never be triggered.
type Trigger struct {
	value int32
}

// Triggered returns true if this Trigger has been triggered.
func (t *Trigger) Triggered() bool {
	if t == nil {
		return false
	}
	return atomic.LoadInt32(&t.value) > 0
}

// Trigger sets the Triggered state to true.
func (t *Trigger) Trigger() {
	if t != nil {
		atomic.AddInt32(&t.value, 1)
	}
}
