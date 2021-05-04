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
	"io/ioutil"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/client/downloader"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/isolated"
	"go.chromium.org/luci/common/isolatedclient"
)

type downloadArtifactsRun struct {
	baseCommandRun
	name         string
	filter       string
	artifactsDir string
}

func cmdDownloadArtifacts(p Param) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "download-artifacts <-flag...>",
		ShortDesc: "download artifacts of test results",
		LongDesc: text.Doc(`
		download-artifacts will download all filtered artifacts:

		download-artifacts -name=xxxxx -filter=label:key
		`),
		CommandRun: wrapCommand(p, func() pinpointCommand {
			return &downloadArtifactsRun{}
		}),
	}
}

func (r *downloadArtifactsRun) RegisterFlags(p Param) {
	r.baseCommandRun.RegisterFlags(p)

	r.Flags.StringVar(&r.name, "name", "", text.Doc(`
		Required; the name of the job to get information about.
		Example: "-name=XXXXXXXXXXXXXX"
	`))
	r.Flags.StringVar(&r.filter, "filter", "Test:isolate", text.Doc(`
	  Pinpoint execution filter. Use label:key to filter the artifacts urls.
	`))
	r.Flags.StringVar(&r.artifactsDir, "artifacts-dir", "./artifacts", text.Doc(`
	  The directory to store artifacts in.
	`))
}

func (r *downloadArtifactsRun) Run(ctx context.Context, a subcommands.Application, args []string) error {
	if r.name == "" {
		return errors.Reason("must set -name").Err()
	}
	if _, err := os.Stat(r.artifactsDir); !os.IsNotExist(err) {
		return errors.Reason("-artifacts-dir exists: %s", r.artifactsDir).Err()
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
		return r.downloadExperimentResult(ctx, resp)
	default:
		return errors.Reason("Unsupported Job Kind").Err()
	}
}

func (r *downloadArtifactsRun) downloadExperimentResult(ctx context.Context, job *pinpoint.Job) error {
	aurls, burls, err := filterAbExperimentURLs(job, r.filter)
	if err != nil {
		return errors.Annotate(err, "failed filtering urls").Err()
	}
	httpclient, err := r.httpClient(ctx)
	if err != nil {
		return errors.Annotate(err, "failed getting oauth2 http client").Err()
	}

	tmp, err := ioutil.TempDir(os.TempDir(), "pinpoint-cli-*")
	if err != nil {
		return errors.Annotate(err, "failed creating temporary directory").Err()
	}
	defer os.RemoveAll(tmp)
	isolatedclients := newIsolatedClientsCache(httpclient)
	if err := downloadIsolatedURLs(ctx, isolatedclients, filepath.Join(tmp, "A"), aurls); err != nil {
		return err
	}
	if err := downloadIsolatedURLs(ctx, isolatedclients, filepath.Join(tmp, "B"), burls); err != nil {
		return err
	}
	if err := os.Rename(tmp, r.artifactsDir); err != nil {
		return err
	}
	return nil
}

func downloadIsolatedURLs(ctx context.Context, clients *isolatedClientsCache, path string, urls []string) error {
	for idx, u := range urls {
		obj, err := parseIsolatedURL(u)
		if err != nil {
			return errors.Annotate(err, "failed parsing isolated url: %s", u).Err()
		}
		dst := filepath.Join(path, fmt.Sprintf("%02d", idx))
		if err := os.MkdirAll(dst, 0700); err != nil {
			return errors.Annotate(err, "failed creating directory: %s", dst).Err()
		}
		d := downloader.New(ctx, clients.Get(obj), isolated.HexDigest(obj.Digest), dst, nil)
		d.Start()
		if err := d.Wait(); err != nil {
			return errors.Annotate(err, "failed downloading artifacts from isolated: %s", u).Err()
		}
	}
	return nil
}

type isolatedClientsCache struct {
	httpclient *http.Client
	clients    map[string]*isolatedclient.Client
}

func newIsolatedClientsCache(client *http.Client) *isolatedClientsCache {
	return &isolatedClientsCache{
		httpclient: client,
		clients:    make(map[string]*isolatedclient.Client),
	}
}

func (c *isolatedClientsCache) Get(obj *isolatedObject) *isolatedclient.Client {
	if clt, ok := c.clients[obj.ClientKey()]; ok {
		return clt
	}
	clt := isolatedclient.NewClient(
		obj.Host,
		isolatedclient.WithNamespace(obj.Namespace),
		isolatedclient.WithAuthClient(c.httpclient),
	)
	c.clients[obj.ClientKey()] = clt
	return clt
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

func (o *isolatedObject) ClientKey() string {
	return fmt.Sprintf("%s/%s", o.Host, o.Namespace)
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
