// Copyright 2017 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/luci/luci-go/common/errors"
)

type gerritCL struct {
	// patch_gerrit_url == https://host
	host string
	// patch_issue
	issue uint64
	// patch_set
	patchset uint64

	// patch_project
	patchProject string

	// patch_ref
	patchRef string

	// patch_repository_url
	// repository
	repository string

	// blamelist == [blame]
	blame string
}

func (g *gerritCL) getProperties() map[string]interface{} {
	return map[string]interface{}{
		"patch_gerrit_url":     "https://" + g.host,
		"patch_issue":          g.issue,
		"patch_set":            g.patchset,
		"patch_project":        g.patchProject,
		"patch_ref":            g.patchRef,
		"patch_repository_url": g.repository,
		"repository":           g.repository,
		"patch_storage":        "gerrit",
		"blamelist":            []string{g.blame},
	}
}

func (g *gerritCL) loadRemoteData(ctx context.Context, authClient *http.Client) error {
	rsp, err := authClient.Get(fmt.Sprintf("https://%s/changes/%d/detail?o=ALL_REVISIONS&o=DOWNLOAD_COMMANDS", g.host, g.issue))
	if err != nil {
		return err
	}
	defer rsp.Body.Close()

	type gerritHTTPFetchDetail struct {
		URL string `json:"url"`
	}

	type gerritFetchDetail struct {
		HTTP gerritHTTPFetchDetail `json:"http"`
	}

	type gerritRevisionUploader struct {
		Email string `json:"email"`
	}

	type gerritRevisionDetail struct {
		Number   uint                   `json:"_number"`
		Ref      string                 `json:"ref"`
		Fetch    gerritFetchDetail      `json:"fetch"`
		Uploader gerritRevisionUploader `json:"uploader"`
	}

	type gerritDetail struct {
		Project         string                           `json:"project"`
		CurrentRevision string                           `json:"current_revision"`
		Revisions       map[string]*gerritRevisionDetail `json:"revisions"`
	}

	data, err := ioutil.ReadAll(rsp.Body)
	if err != nil {
		return err
	}

	if bytes.HasPrefix(data, []byte(")]}'")) {
		data = data[4:]
	}

	detail := &gerritDetail{}
	if err := json.Unmarshal(data, detail); err != nil {
		return err
	}

	g.patchProject = detail.Project
	for commitID, rd := range detail.Revisions {
		if rd.Number == uint(g.patchset) || (g.patchset == 0 && commitID == detail.CurrentRevision) {
			g.patchset = uint64(rd.Number)
			g.patchRef = rd.Ref
			g.repository = rd.Fetch.HTTP.URL
			g.blame = rd.Uploader.Email
			break
		}
	}

	return nil
}

type rietveldCL struct {
	// rietveld == https://host
	host string

	// issue == str(issue)
	issue uint64

	// patchset == str(patchset)
	patchset uint64

	// patch_project
	project string

	// blamelist == [blame]
	blame string
}

func (r *rietveldCL) getProperties() map[string]interface{} {
	return map[string]interface{}{
		"rietveld":      "https://" + r.host,
		"issue":         strconv.FormatUint(r.issue, 10),
		"patchset":      strconv.FormatUint(r.patchset, 10),
		"project":       r.project,
		"blamelist":     []string{r.blame},
		"patch_storage": "rietveld",
	}
}

func (r *rietveldCL) loadRemoteData(ctx context.Context, authClient *http.Client) error {
	rsp, err := authClient.Get(fmt.Sprintf("https://%s/api/%d", r.host, r.issue))
	if err != nil {
		return err
	}
	defer rsp.Body.Close()

	data, err := ioutil.ReadAll(rsp.Body)
	if err != nil {
		return err
	}

	type rietveldDetail struct {
		OwnerEmail string   `json:"owner_email"`
		Project    string   `json:"project"`
		Patchsets  []uint64 `json:"patchsets"`
	}
	detail := &rietveldDetail{}
	if err := json.Unmarshal(data, detail); err != nil {
		return err
	}
	r.project = detail.Project
	r.blame = detail.OwnerEmail
	if r.patchset == 0 {
		r.patchset = detail.Patchsets[len(detail.Patchsets)-1]
	}

	return nil
}

type cl interface {
	loadRemoteData(ctx context.Context, authClient *http.Client) error
	getProperties() map[string]interface{}
}

func urlTrimSplit(path string) []string {
	return strings.Split(strings.Trim(path, "/"), "/")
}

// toks should be <issue>, <patchset> or <issue>
func parseGerrit(p *url.URL, toks []string) (ret *gerritCL, err error) {
	ret = &gerritCL{host: p.Host}
	switch len(toks) {
	case 2:
		ret.patchset, err = strconv.ParseUint(toks[1], 10, 0)
		fallthrough
	case 1:
		if err == nil {
			ret.issue, err = strconv.ParseUint(toks[0], 10, 0)
		}
	default:
		err = errors.New("unrecognized URL")
	}
	return
}

func parseRietveldURL(p *url.URL) (ret *rietveldCL, err error) {
	ret = &rietveldCL{host: p.Host}
	toks := urlTrimSplit(p.Path)
	if len(toks) < 1 {
		err = errors.New("len(path segments) != 1")
		return
	}

	ret.issue, err = strconv.ParseUint(toks[0], 10, 0)
	if err == nil {
		if strings.HasPrefix(p.Fragment, "ps") {
			_, err = fmt.Sscanf(p.Fragment, "ps%d", &ret.patchset)
		}
	}

	return
}

func parseCrCL(clURL string) (cl, error) {
	p, err := url.Parse(clURL)
	if err != nil {
		err = errors.Annotate(err).Reason("URL_TO_CHANGELIST is invalid").Err()
		return nil, err
	}
	toks := urlTrimSplit(p.Path)
	if toks[0] == "" {
		toks = toks[1:]
	}
	if len(toks) == 0 || toks[0] == "c" {
		if len(toks) == 0 {
			// https://<gerrit_host>/#/c/<issue>
			// https://<gerrit_host>/#/c/<issue>/<patchset>
			toks = urlTrimSplit(p.Fragment)
			if toks[0] != "c" {
				return nil, errors.Annotate(err).Reason("parsing old gerrit URL").Err()
			}
		} else {
			// https://<gerrit_host>/c/<issue>
			// https://<gerrit_host>/c/<issue>/<patchset>
		}
		toks = toks[1:]
		ret, err := parseGerrit(p, toks)
		err = errors.Annotate(err).Reason("bad format for gerrit URL: %(orig)q").D("orig", clURL).Err()
		return ret, err
	}

	// https://<rietveld_host>/<issue>
	// https://<rietveld_host>/<issue>/#ps<patchset>
	ret, err := parseRietveldURL(p)
	err = errors.Annotate(err).Reason("bad format for rietveld URL: %(orig)q").D("orig", clURL).Err()
	return ret, err
}

// ChromiumCL edits the chromium-recipe-specific properties pertaining to
// a "tryjob" CL. These properties include things like "patch_storage", "issue",
// "rietveld", etc.
func (ejd *EditJobDefinition) ChromiumCL(ctx context.Context, authClient *http.Client, patchsetURL string) {
	if patchsetURL == "" {
		return
	}
	ejd.tweakUserland(func(u *Userland) error {
		// parse patchsetURL to see if we understand it
		clImpl, err := parseCrCL(patchsetURL)
		if err != nil {
			return err
		}

		// make some RPCs to the underlying service to extract the rest of the
		// properties.
		if err := clImpl.loadRemoteData(ctx, authClient); err != nil {
			return err
		}

		// wipe out all the old properties
		toDel := []string{
			"blamelist", "issue", "patch_gerrit_url", "patch_issue", "patch_project",
			"patch_project", "patch_ref", "patch_repository_url", "patch_set",
			"patch_storage", "patchset", "repository", "rietveld",
		}
		for _, key := range toDel {
			delete(u.RecipeProperties, key)
		}

		// set the properties.
		for k, v := range clImpl.getProperties() {
			u.RecipeProperties[k] = v
		}

		return nil
	})
}
