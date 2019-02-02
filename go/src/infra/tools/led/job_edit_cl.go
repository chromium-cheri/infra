// Copyright 2017 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/andygrunwald/go-gerrit"

	"go.chromium.org/luci/common/errors"
)

type gerritCL struct {
	// patch_gerrit_url == https://host
	host string
	// patch_issue
	issue uint64
	// patch_set
	patchset uint64

	// gerrit project
	project string

	// blamelist == [blame]
	blame string
}

func getStrMap(m map[string]interface{}, key ...string) map[string]interface{} {
	for _, k := range key {
		sub, _ := m[k].(map[string]interface{})
		if sub == nil {
			sub = map[string]interface{}{}
			m[k] = sub
		}
		m = sub
	}
	return m
}

func getStrMapInList(m map[string]interface{}, key string, idx int) map[string]interface{} {
	lst, _ := m[key].([]map[string]interface{})
	if lst == nil {
		lst = []map[string]interface{}{}
		m[key] = lst
	}
	for len(lst) <= idx {
		lst = append(lst, map[string]interface{}{})
	}
	m[key] = lst
	return lst[idx]
}

func (g *gerritCL) setProperties(properties map[string]interface{}) {
	properties["repository"] = fmt.Sprintf("https://%s/%s", g.host, g.project)
	properties["blamelist"] = []string{g.blame}

	input := getStrMap(properties, "$recipe_engine/buildbucket", "build", "input")
	gerritChanges := getStrMapInList(input, "gerritChanges", 0)

	gerritChanges["change"] = fmt.Sprintf("%d", g.issue)
	gerritChanges["host"] = g.host
	gerritChanges["patchset"] = fmt.Sprintf("%d", g.patchset)
	gerritChanges["project"] = g.project
}

func (g *gerritCL) loadRemoteData(ctx context.Context, authClient *http.Client) error {
	gc, err := gerrit.NewClient("https://"+g.host, authClient)
	if err != nil {
		return errors.Annotate(err, "creating new gerrit client").Err()
	}

	ci, _, err := gc.Changes.GetChangeDetail(strconv.FormatUint(g.issue, 10), &gerrit.ChangeOptions{
		AdditionalFields: []string{"ALL_REVISIONS", "DOWNLOAD_COMMANDS"}})
	if err != nil {
		return errors.Annotate(err, "GetChangeDetail").Err()
	}

	g.project = ci.Project
	for commitID, rd := range ci.Revisions {
		if rd.Number == int(g.patchset) || (g.patchset == 0 && commitID == ci.CurrentRevision) {
			g.patchset = uint64(rd.Number)
			g.blame = rd.Uploader.Email
			break
		}
	}

	return nil
}

func urlTrimSplit(path string) []string {
	ret := strings.Split(strings.Trim(path, "/"), "/")
	// empty paths can return a single empty token
	if len(ret) == 1 && ret[0] == "" {
		ret = nil
	}
	return ret
}

// parseGerrit is a helper to parse ethier the url.Path or url.Fragment.
//
// toks should be [<issue>, <patchset>] or [<issue>]
func parseGerrit(p *url.URL, toks []string) (ret *gerritCL, err error) {
	ret = &gerritCL{host: p.Host}
	switch len(toks) {
	case 2:
		if ret.patchset, err = strconv.ParseUint(toks[1], 10, 0); err != nil {
			return
		}
		fallthrough
	case 1:
		ret.issue, err = strconv.ParseUint(toks[0], 10, 0)
	default:
		err = errors.New("unrecognized URL")
	}
	return
}

func parseCrChangeListURL(clURL string) (*gerritCL, error) {
	p, err := url.Parse(clURL)
	if err != nil {
		err = errors.Annotate(err, "URL_TO_CHANGELIST is invalid").Err()
		return nil, err
	}
	toks := urlTrimSplit(p.Path)
	if len(toks) == 0 || toks[0] == "c" || strings.Contains(p.Hostname(), "googlesource") {
		if len(toks) == 0 {
			// https://<gerrit_host>/#/c/<issue>
			// https://<gerrit_host>/#/c/<issue>/<patchset>
			toks = urlTrimSplit(p.Fragment)
			if len(toks) < 1 || toks[0] != "c" {
				return nil, errors.Reason("bad format for (old) gerrit URL: %q", clURL).Err()
			}
			toks = toks[1:] // remove "c"
		} else if len(toks) == 1 {
			// https://<gerrit_host>/<issue>
			// toks is already in the correct form
		} else {
			toks = toks[1:] // remove "c"
			// https://<gerrit_host>/c/<issue>
			// https://<gerrit_host>/c/<issue>/<patchset>
			// https://<gerrit_host>/c/<project/path>/+/<issue>
			// https://<gerrit_host>/c/<project/path>/+/<issue>/<patchset>
			for i, tok := range toks {
				if tok == "+" {
					toks = toks[i+1:]
					break
				}
			}
		}
		// toks should be [<issue>] or [<issue>, <patchset>] at this point
		ret, err := parseGerrit(p, toks)
		err = errors.Annotate(err, "bad format for gerrit URL: %q", clURL).Err()
		return ret, err
	}

	return nil, errors.Reason("Unknown changelist URL format: %q", clURL).Err()
}

// ChromiumCL edits the chromium-recipe-specific properties pertaining to
// a "tryjob" CL. These properties include things like "patch_storage", "issue",
// etc.
func (ejd *EditJobDefinition) ChromiumCL(ctx context.Context, authClient *http.Client, patchsetURL string) {
	if patchsetURL == "" {
		return
	}
	ejd.tweakUserland(func(u *Userland) error {
		// parse patchsetURL to see if we understand it
		clImpl, err := parseCrChangeListURL(patchsetURL)
		if err != nil {
			return errors.Annotate(err, "parsing changelist URL").Err()
		}

		// make some RPCs to the underlying service to extract the rest of the
		// properties.
		if err := clImpl.loadRemoteData(ctx, authClient); err != nil {
			return errors.Annotate(err, "loading remote data").Err()
		}

		// wipe out all the old properties
		toDel := []string{
			"blamelist", "issue", "patch_gerrit_url", "patch_issue", "patch_project",
			"patch_ref", "patch_repository_url", "patch_set", "patch_storage",
			"patchset", "repository", "rietveld", "buildbucket",
		}
		for _, key := range toDel {
			delete(u.RecipeProperties, key)
		}

		// set the properties.
		clImpl.setProperties(u.RecipeProperties)

		return nil
	})
}
