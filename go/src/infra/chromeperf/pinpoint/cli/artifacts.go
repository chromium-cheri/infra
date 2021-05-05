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
	selectors    string
	artifactsDir string
}

func cmdDownloadArtifacts(p Param) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "download-artifacts <-flag...>",
		ShortDesc: "download artifacts of results",
		LongDesc: text.Doc(`
		download-artifacts will download all selected artifacts:

		download-artifacts -name=xxxxx -selector=test,build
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
	r.Flags.StringVar(&r.selectors, "selectors", "test", text.Doc(`
		Use selectors to filter the artifacts urls.
	`))
	r.Flags.StringVar(&r.artifactsDir, "artifacts-dir", "", text.Doc(`
		The directory to store artifacts in.
		Use job name if dir not specified.
	`))
}

func (r *downloadArtifactsRun) Run(ctx context.Context, a subcommands.Application, args []string) error {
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

	if r.artifactsDir == "" {
		r.artifactsDir, err = pinpoint.LegacyJobID(resp.GetName())
		if err != nil {
			return errors.Annotate(err, "failed parse job name: %s", resp.GetName()).Err()
		}
	}
	if _, err := os.Stat(r.artifactsDir); !os.IsNotExist(err) {
		return errors.Reason("-artifacts-dir exists: %s", r.artifactsDir).Err()
	}

	switch resp.GetJobSpec().GetJobKind().(type) {
	case *pinpoint.JobSpec_Bisection:
		return errors.Reason("Not implemented").Err()
	case *pinpoint.JobSpec_Experiment:
		return r.downloadExperimentArtifacts(ctx, resp)
	default:
		return errors.Reason("Unsupported Job Kind").Err()
	}
}

func (r *downloadArtifactsRun) downloadExperimentArtifacts(ctx context.Context, job *pinpoint.Job) error {
	urls, err := selectAbExperimentURLs(job, r.selectors)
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
	if err := downloadIsolatedURLs(ctx, isolatedclients, tmp, urls); err != nil {
		return err
	}
	if err := os.Rename(tmp, r.artifactsDir); err != nil {
		return errors.Annotate(err, "failed move file from %s to %s", tmp, r.artifactsDir).Err()
	}
	return nil
}

func downloadIsolatedURLs(ctx context.Context, clients *isolatedClientsCache, base string, urls map[string]string) error {
	for path, u := range urls {
		obj, err := parseIsolatedURL(u)
		if err != nil {
			return errors.Annotate(err, "failed parsing isolated url: %s", u).Err()
		}
		dst := filepath.Join(base, path)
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

func selectAbExperimentURLs(j *pinpoint.Job, selector string) (map[string]string, error) {
	urls := make(map[string]string)
	for _, selector := range strings.Split(selector, ",") {
		if err := selectAbExperimentURLsFromResult(
			selector,
			j.GetJobSpec().GetExperiment().GetBaseCommit(),
			j.GetJobSpec().GetExperiment().GetBasePatch(),
			j.GetAbExperimentResults().GetAChangeResult(),
			urls,
		); err != nil {
			return nil, err
		}
		if err := selectAbExperimentURLsFromResult(
			selector,
			j.GetJobSpec().GetExperiment().GetExperimentCommit(),
			j.GetJobSpec().GetExperiment().GetExperimentPatch(),
			j.GetAbExperimentResults().GetBChangeResult(),
			urls,
		); err != nil {
			return nil, err
		}
	}
	return urls, nil
}

func selectAbExperimentURLsFromResult(selector string, c *pinpoint.GitilesCommit, p *pinpoint.GerritChange, r *pinpoint.ChangeResult, outURLs map[string]string) error {
	selectors := map[string]struct {
		label string
		key   string
	}{
		"test":  {"Test", "isolate"},
		"build": {"Build", "isolate"},
	}
	s, ok := selectors[selector]
	if !ok {
		return errors.Reason("Unsupported selector: %s", selector).Err()
	}

	base := c.GetGitHash()
	if p != nil {
		base += fmt.Sprintf("+%d", p.GetChange())
	}

	for idx, a := range r.GetAttempts() {
		for _, e := range a.GetExecutions() {
			if e.GetLabel() == s.label {
				for _, d := range e.GetDetails() {
					if d.GetKey() == s.key {
						path := filepath.Join(base, selector, fmt.Sprintf("%02d", idx))
						if u, ok := outURLs[path]; ok {
							return errors.Reason("URL %s and %s have conflicted key: %s", u, d.GetUrl(), path).Err()
						}
						outURLs[path] = d.GetUrl()
					}
				}
			}
		}
	}
	return nil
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
