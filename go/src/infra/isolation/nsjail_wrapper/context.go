// Copyright 2022 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"go.chromium.org/luci/logdog/client/butlerlib/bootstrap"
	"go.chromium.org/luci/logdog/client/butlerlib/streamclient"
)

type key string

const nsjailLogKey = key("nsjailLog")

// SetupNsjailLog takes in a context interface, bootstraps a logdog
// client and then creates a `ForProcess` stream, which is optimized for
// subprocess I/O. The file descriptor will be passed to `nsjail` as --log_fd
// so that `nsjail` logs will have their own separate logdog stream.
// This stream is installed in the context given.
func SetupNsjailLog(ctx context.Context) (context.Context, error) {
	logdogBootstrap, err := bootstrap.Get()
	nsjailLog, err := logdogBootstrap.Client.NewStream(ctx, "nsjail", streamclient.ForProcess())
	if err != nil {
		return ctx, fmt.Errorf("could not open logstream for nsjail: %s", err.Error())
	}
	return context.WithValue(ctx, nsjailLogKey, nsjailLog), nil
}

// NsjailLogfile retrieves the nsjail log stream *os.File from the context,
// if it exists.
func NsjailLogFile(ctx context.Context) (*os.File, error) {
	if nsjailFile, _ := ctx.Value(nsjailLogKey).(*os.File); nsjailFile != nil {
		return nsjailFile, nil
	}
	return nil, errors.New("no nsjail log file set")

}
