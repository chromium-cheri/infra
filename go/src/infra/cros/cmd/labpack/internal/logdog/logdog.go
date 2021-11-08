// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package logdog

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/logdog/client/butler"
	"go.chromium.org/luci/logdog/client/butler/output"
	"go.chromium.org/luci/logdog/common/types"
	"go.chromium.org/luci/luciexe/legacy/annotee"

	"infra/cros/cmd/labpack/internal/site"
)

// Options is passed to New to configure client creation.
type options struct {
	// logdog://HOST/PROJECT/PREFIX/+/annotations
	AnnotationStream *types.StreamAddr
	// SourceInfo identifies the LogDog client (like UserAgent in
	// HTTP).
	SourceInfo []string
}

// Client is the LogDog client interface exported from this package.
// You must call Close to flush and close all of the resources.
type client struct {
	output            output.Output
	butler            *butler.Butler
	processor         *annotee.Processor
	processorFinished chan struct{}
	readPipe          *io.PipeReader
	writePipe         *io.PipeWriter
}

// Stdout returns a Writer that is directly connected to the root
// LogDog stream.  This stream is parsed for @@@ annotations.
// See the annotee/basic package for more information about
// annotations.
//
// Do not write to this after calling Close on the Client.
func (c *client) Stdout() io.Writer {
	return c.writePipe
}

// Close flushes and cleans up all currently initialized components of
// the Client, and returns the first error encountered.
func (c *client) Close() (err error) {
	if c.writePipe != nil {
		if err2 := c.writePipe.Close(); err == nil {
			err = err2
		}
		c.writePipe = nil
	}
	if c.processorFinished != nil {
		<-c.processorFinished
		c.processorFinished = nil
	}
	if c.processor != nil {
		c.processor.Finish()
		c.processor = nil
	}
	if c.butler != nil {
		c.butler.Activate()
		if err2 := c.butler.Wait(); err == nil {
			err = err2
		}
		c.butler = nil
	}
	if c.output != nil {
		c.output.Close()
		c.output = nil
	}
	// Close read pipe after flushing all LogDog stuff.
	if c.readPipe != nil {
		if err2 := c.readPipe.Close(); err == nil {
			err = err2
		}
		c.readPipe = nil
	}
	return err
}

type WriteCloser interface {
	Write(p []byte) (int, error)
	Close() error
}

type logDogWriter struct {
	client *client
	writer io.Writer
}

func (w *logDogWriter) Write(p []byte) (int, error) {
	return w.writer.Write(p)
}

func (w *logDogWriter) Close() error {
	return w.client.Close()
}

func OpenLogDogWriter(ctx context.Context, annotationURL string) (WriteCloser, error) {
	if annotationURL == "" {
		log.Printf("Using stdout for LogDog stream")
		return os.Stdout, nil
	}
	log.Printf("Setting up LogDog stream")
	streamAddr, err := types.ParseURL(annotationURL)
	if err != nil {
		return nil, errors.Annotate(err, "open logdog writer: open stream").Err()
	}
	opt := options{
		AnnotationStream: streamAddr,
		SourceInfo:       []string{"labpack", site.VersionNumber},
	}
	logdogClient, err := new(ctx, &opt)
	if err != nil {
		return nil, errors.Annotate(err, "open logdog writer: create client").Err()
	}
	writer := logdogClient.Stdout()
	fmt.Fprintf(writer, `NOTE: This is the root LogDog stream.
This is used primarily for LogDog annotations.
You most likely want to ignore everything in this log,
and check the other logs instead.
`)
	return &logDogWriter{
		client: logdogClient,
		writer: logdogClient.Stdout(),
	}, nil
}
