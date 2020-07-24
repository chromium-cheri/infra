// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// To define a new rule, create a new struct which implements interface
// redirectRule. Then, add it to newRedirectRules.
package main

import (
	"errors"
	"regexp"
)

var errNoMatch = errors.New("no match found")
var numberRedirectRegex = regexp.MustCompile(`^/(\d{1,8})$`)
var fullCommitHashRegex = regexp.MustCompile(`^/([[:xdigit:]]{40})$`)

type redirectRule interface {
	getRegexRule() *regexp.Regexp
	getRedirect(regexpResult []string) (string, error)
}

type numberRedirectRule struct{}

func (r *numberRedirectRule) getRegexRule() *regexp.Regexp {
	return numberRedirectRegex
}

func (r *numberRedirectRule) getRedirect(regexpResult []string) (string,
	error) {
	// TODO(sokcevic): Implement
	return "", errors.New("number redirect not implemented")
}

type fullCommitHashRule struct{}

func (r *fullCommitHashRule) getRegexRule() *regexp.Regexp {
	return fullCommitHashRegex
}

func (r *fullCommitHashRule) getRedirect(regexpResult []string) (string,
	error) {
	// TODO(sokcevic): Implement
	return "", errors.New("full commit hash redirect not implemented")
}

type redirectRules struct {
	rules []redirectRule
}

// TODO(sokcevic): pass redirect
func newRedirectRules() *redirectRules {
	return &redirectRules{
		rules: []redirectRule{
			&numberRedirectRule{},
			&fullCommitHashRule{},
		},
	}
}

func (r *redirectRules) findRedirectURL(url string) (string, error) {
	for _, rule := range r.rules {
		result := rule.getRegexRule().FindStringSubmatch(
			url)
		if len(result) == 0 {
			continue
		}
		url, err := rule.getRedirect(result)
		if err == errNoMatch {
			continue
		}
		return url, err
	}
	return "", errNoMatch
}
