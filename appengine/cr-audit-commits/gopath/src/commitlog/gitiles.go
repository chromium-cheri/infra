// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package commitlog

import (
	"encoding/json"
	"io/ioutil"
	"net/url"
	"strings"

	"appengine"
	"appengine/urlfetch"
)

// LogResponse represents a single page returned by gitiles.
type LogResponse struct{
	Log []Commit
	Next string
}

// concatPages concatenates two LogResponse structs.
func concatPages(a, b *LogResponse) *LogResponse{
	return &LogResponse{
		Log: append(a.Log, b.Log...),
		Next: b.Next,
	}
}

func reverseCommits(l *LogResponse) {
	for i, j := 0, len(l.Log) - 1; i < j; i, j = i + 1, j - 1 {
		l.Log[i], l.Log[j] = l.Log[j], l.Log[i]
	}
}

// LogFrom takes a repository/branch url along with a commit hash.
//
// It returns a slice of Commit ordered from the oldest to the newest and
// stops at HEAD. (or error)
//
// Internally it navigates through the necessary pages and assembles a single
// result.
func LogFrom(ctx appengine.Context, repo string, first_commit string) (result *LogResponse, err error){
	//repo comes in the form https://host/base/+/branch
	ru, err := url.Parse(repo)
	if err != nil {
		return nil, err
	}
	base_branch := strings.Split(ru.Path, "/+/")
	//request should be https://host/base/+log/<from>..<branch>?format=json
	ru.Path = strings.Join(base_branch, "/+log/" + first_commit + "..")
	ru.RawQuery = "format=json&n=5000"

	client := urlfetch.Client(ctx)
	resp, err := client.Get(ru.String())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	// Remove gerrit's JSON prefix `)]}'\n`.
	body = body[5:]
	result = new(LogResponse)
	err = json.Unmarshal(body, result)
	if err != nil {
		return nil, err
	}
	if result.Next != "" {
		np, err := LogFrom(ctx, repo, result.Next)
		if err != nil {
			return nil, err
		}
		result = concatPages(result, np)
	}
	reverseCommits(result)
	return result, nil
}
