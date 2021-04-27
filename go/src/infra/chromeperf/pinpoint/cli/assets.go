// Copyright 2021 The Chromium Authors.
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

package cli

import (
	"context"
	"fmt"
	"infra/chromeperf/pinpoint"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/isolated"
	"go.chromium.org/luci/common/isolatedclient"
	//"go.chromium.org/luci/client/downloader"
)

type downloadAssetsRun struct {
	baseCommandRun
	name   string
	filter string
}

func cmdDownloadAssets(p Param) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "download-assets <-flag...>",
		ShortDesc: "download assets from isolations",
		LongDesc: text.Doc(`
		download-assets will download all filtered assets from isolate server:
		
		download-assets -name=xxxxx -filter=label:key
		`),
		CommandRun: wrapCommand(p, func() pinpointCommand {
			return &downloadAssetsRun{}
		}),
	}
}

func (r *downloadAssetsRun) RegisterFlags(p Param) {
	r.baseCommandRun.RegisterFlags(p)

	r.Flags.StringVar(&r.name, "name", "", text.Doc(`
		Required; the name of the job to get information about.
		Example: "-name=XXXXXXXXXXXXXX"
	`))
	r.Flags.StringVar(&r.filter, "filter", "Test:isolate", text.Doc(`
	  Pinpoint execution filter. Use label:key to filter the assets urls.
	`))
}

func (r *downloadAssetsRun) Run(ctx context.Context, a subcommands.Application, args []string) error {
	if r.name == "" {
		return errors.Reason("must set -name").Err()
	}

	c, err := r.pinpointClient(ctx)
	if err != nil {
		return err
	}

	req := &pinpoint.GetJobRequest{Name: pinpoint.LegacyJobName(r.name)}
	resp, err := c.GetJob(ctx, req)
	if err != nil {
		return errors.Annotate(err, "failed during GetJob").Err()
	}

	switch resp.GetJobSpec().GetJobKind().(type) {
	case *pinpoint.JobSpec_Bisection:
		panic("not implemented")
	case *pinpoint.JobSpec_Experiment:
		aurls, burls, err := filterAbExperimentURLs(resp, r.filter)
		if err != nil {
			return errors.Annotate(err, "failed filtering urls").Err()
		}
		httpclient, err := r.httpClient(ctx)
		if err != nil {
			return errors.Annotate(err, "failed get oauth2 http client").Err()
		}
		if err := downloadAssetsToDir(ctx, httpclient, ".", aurls[0]); err != nil {
			return errors.Annotate(err, "failed downloading assets from isolated: %s", aurls[0]).Err()
		}
		fmt.Println(aurls, burls)
	}

	return nil
}

func filterAbExperimentURLs(j *pinpoint.Job, filter string) (aurls []string, burls []string, err error) {
	splits := strings.SplitN(filter, ":", 2)
	if len(splits) != 2 {
		return nil, nil, errors.Annotate(err, "failed parsing filter").Err()
	}
	label, key := splits[0], splits[1]

	for _, a := range j.GetAbExperimentResults().GetAChangeResult().GetAttempts() {
		for _, e := range a.GetExecutions() {
			if e.GetLabel() == label {
				for _, d := range e.GetDetails() {
					if d.GetKey() == key {
						aurls = append(aurls, d.GetUrl())
					}
				}
			}
		}
	}
	for _, a := range j.GetAbExperimentResults().GetBChangeResult().GetAttempts() {
		for _, e := range a.GetExecutions() {
			if e.GetLabel() == label {
				for _, d := range e.GetDetails() {
					if d.GetKey() == key {
						burls = append(burls, d.GetUrl())
					}
				}
			}
		}
	}
	return
}

type isolatedObject struct {
	Host      string
	Namespace string
	Digest    string
}

func parseIsolatedURL(u string) (*isolatedObject, error) {
	uu, err := url.Parse(u)
	if err != nil {
		return nil, err
	}
	namespace := uu.Query().Get("namespace")
	if namespace == "" {
		namespace = "default-gzip"
	}
	return &isolatedObject{
		Host:      fmt.Sprintf("%s://%s", uu.Scheme, uu.Host),
		Namespace: namespace,
		Digest:    uu.Query().Get("digest"),
	}, nil
}

// downloadResultsToDir copies the results associated with the provided job to the dstDir.
// The file that is written is returned.
func downloadAssetsToDir(ctx context.Context, httpclient *http.Client, string, u string) error {
	obj, err := parseIsolatedURL(u)
	if err != nil {
		return err
	}
	clt := isolatedclient.NewClient(
		obj.Host,
		isolatedclient.WithNamespace(obj.Namespace),
		isolatedclient.WithAuthClient(httpclient),
		isolatedclient.WithAnonymousClient(httpclient),
	)
	f, err := os.Create("testt")
	if err != nil {
		return err
	}
	defer f.Close()
	if err := clt.Fetch(ctx, isolated.HexDigest(obj.Digest), f); err != nil {
		return err
	}
	return nil
}
