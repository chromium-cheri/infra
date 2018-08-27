// Copyright 2018 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package logdog implements a convenient interface wrapping the
// LogDog, Butler, and Annotee APIs from LUCI.
package logdog

import (
	"context"
	"io"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/pkg/errors"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/logdog/client/annotee"
	"go.chromium.org/luci/logdog/client/annotee/annotation"
	"go.chromium.org/luci/logdog/client/butler"
	"go.chromium.org/luci/logdog/client/butler/output"
	"go.chromium.org/luci/logdog/client/butler/output/logdog"
	"go.chromium.org/luci/logdog/client/butler/streamserver"
	"go.chromium.org/luci/logdog/client/butler/streamserver/localclient"
	"go.chromium.org/luci/logdog/common/types"
	"go.chromium.org/luci/lucictx"
)

// Options is passed to New to configure client creation.
type Options struct {
	// logdog://HOST/PROJECT/PREFIX/+/annotations
	AnnotationStream *types.StreamAddr
	// SourceInfo identifies the LogDog client (like UserAgent in
	// HTTP).
	SourceInfo []string
}

// Client is the LogDog client interface exported from this package.
// You must call Close to flush and close all of the resources.
type Client struct {
	output    output.Output
	tempDir   string
	butler    *butler.Butler
	processor *annotee.Processor
	readPipe  *io.PipeReader
	writePipe *io.PipeWriter
}

// New initializes a Client according to the Options.
func New(ctx context.Context, o *Options) (c *Client, err error) {
	c = &Client{}
	defer func(c *Client) {
		if err != nil {
			c.Close()
		}
	}(c)

	ctx, err = lucictx.SwitchLocalAccount(ctx, "system")
	if err != nil {
		return nil, errors.Wrap(err, "switch LUCI local account")
	}

	// output
	a := newAuthenticator(ctx)
	c.output, err = newOutput(ctx, o, a)
	if err != nil {
		return nil, errors.Wrap(err, "make logdog output")
	}

	// stream server
	c.tempDir, err = ioutil.TempDir("", "logdog-stream-server")
	if err != nil {
		return nil, errors.Wrap(err, "make streamserver tempdir")
	}
	s, err := streamserver.NewUNIXDomainSocketServer(ctx, filepath.Join(c.tempDir, "ld.sock"))
	if err != nil {
		return nil, errors.Wrap(err, "make logdog stream server")
	}
	// The StreamServer needs to be closed after s.Listen
	// succeeds.  However, AddStreamServer will arrange for the
	// StreamServer to be closed separately.  If the StreamServer
	// is closed a second time, it will panic.
	if err := s.Listen(); err != nil {
		return nil, errors.Wrap(err, "start streamserver listen")
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()

	// butler
	c.butler, err = newButler(ctx, o, c.output)
	if err != nil {
		return nil, errors.Wrap(err, "make butler")
	}
	c.butler.AddStreamServer(s)
	// Clear StreamServer variable so we don't close it.
	s = nil

	// annotee processor
	c.processor = newProcessor(ctx, c.butler, "")

	// streams
	c.readPipe, c.writePipe = io.Pipe()
	streams := []*annotee.Stream{
		{
			Reader:   c.readPipe,
			Name:     annotee.STDOUT,
			Annotate: true,
		},
	}
	// This goroutine terminates when the write pipe is closed.
	go func() {
		if err := c.processor.RunStreams(streams); err != nil {
			log.Printf("Error writing logdog streams: %s", err)
		}
	}()
	return c, nil
}

// Stdout returns a Writer that is directly connected to the root
// LogDog stream.  This stream is parsed for @@@ annotations.
// See the annotee/basic package for more information about
// annotations.
//
// Do not write to this after calling Close on the Client.
func (c *Client) Stdout() io.Writer {
	return c.writePipe
}

// Close flushes and cleans up all currently initialized components of
// the Client, and returns the first error encountered.
func (c *Client) Close() (err error) {
	if c.writePipe != nil {
		if err2 := c.writePipe.Close(); err == nil {
			err = err2
		}
		c.writePipe = nil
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
	if c.tempDir != "" {
		if err2 := os.RemoveAll(c.tempDir); err == nil {
			err = err2
		}
		c.tempDir = ""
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

func newAuthenticator(ctx context.Context) *auth.Authenticator {
	o := auth.Options{
		Method: auth.LUCIContextMethod,
		Scopes: []string{
			auth.OAuthScopeEmail,
			"https://www.googleapis.com/auth/cloud-platform",
		},
	}
	return auth.NewAuthenticator(ctx, auth.SilentLogin, o)
}

func newOutput(ctx context.Context, o *Options, a *auth.Authenticator) (output.Output, error) {
	prefix, _ := o.AnnotationStream.Path.Split()
	c := logdog.Config{
		Auth:       a,
		Host:       o.AnnotationStream.Host,
		Project:    o.AnnotationStream.Project,
		Prefix:     prefix,
		SourceInfo: o.SourceInfo,
		RPCTimeout: 30 * time.Second,
	}
	out, err := c.Register(ctx)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func newButler(ctx context.Context, o *Options, out output.Output) (*butler.Butler, error) {
	prefix, _ := o.AnnotationStream.Path.Split()
	c := butler.Config{
		Output:     out,
		Project:    o.AnnotationStream.Project,
		Prefix:     prefix,
		BufferLogs: true,
	}
	b, err := butler.New(ctx, c)
	if err != nil {
		return nil, err
	}
	return b, nil
}

func newProcessor(ctx context.Context, b *butler.Butler, basePath string) *annotee.Processor {
	o := annotee.Options{
		Base:                   types.StreamName(basePath),
		Client:                 localclient.New(b),
		Execution:              annotation.ProbeExecution(os.Args, nil, ""),
		MetadataUpdateInterval: 30 * time.Second,
		Offline:                false,
		CloseSteps:             true,
	}
	return annotee.New(ctx, o)
}
