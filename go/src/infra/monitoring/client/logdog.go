// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package client

import (
	"net/http"

	"golang.org/x/net/context"

	"go.chromium.org/gae/service/urlfetch"
)

const (
	logsSvcName = "milo.Buildbot"
)

type logdogReader struct {
	*reader
	host string
}

// WithLogdog adds a logdog reader instance to the context.
func WithLogdog(c context.Context, baseURL string) context.Context {
	r, err := newReader(c, &http.Client{Transport: urlfetch.Get(c)})
	if err != nil {
		panic("error registering milo service dependency")
	}
	ldr := &logdogReader{
		host:   baseURL,
		reader: r,
	}
	return context.WithValue(c, logdogKey, ldr)
}

// GetLogdog returns the currently registered Logdog client, or panics.
func GetLogdog(c context.Context) *logdogReader {
	v := c.Value(logdogKey)
	ret, ok := v.(*logdogReader)
	if !ok {
		panic("error reading logdog service dependency")
	}
	return ret
}

// Get logdog project Build properties: "logdog_project"
// Get logdog stream prefix from Build properties: "logdog_prefix"
// Get step name from Build.Step annotation? Links?
func (r *logdogReader) Stdio(project, prefix, stream string) ([]string, error) {
	// Get needs:
	// project: eg "chromium" - probably derived from master, or tree name
	// path: "bb/{master.name}/{builder_name}/{buildnum}/+/recipes/stderr"
	//    though the master name and buidlername are munged and not exactly what
	//		you get from milo build records.

	return nil, nil
}
