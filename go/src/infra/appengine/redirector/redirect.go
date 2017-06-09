// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"net/http"
	"regexp"

	"github.com/luci/luci-go/appengine/gaemiddleware"
	"github.com/luci/luci-go/server/router"
)

var (
	issueIDRE     = regexp.MustCompile(`^[0-9]+$`)
	projectNameRE = regexp.MustCompile(`^[a-z0-9][-a-z0-9]*[a-z0-9]$`)
	ownerNameRE   = regexp.MustCompile(`~(.*)`)
)

func init() {
	r := router.New()
	r.NotFound(gaemiddleware.BaseProd(), createRouter())
	gaemiddleware.InstallHandlers(r)

	http.DefaultServeMux.Handle("/", r)
}

func createRouter() router.Handler {
	crbug := router.New()
	crbug.GET("/:first", router.MiddlewareChain{}, onePathPartHandler)
	crbug.GET("/:first/:second", router.MiddlewareChain{}, twoPathPartHandler)
	crbug.GET("/", router.MiddlewareChain{}, func(c *router.Context) {
		http.Redirect(c.Writer, c.Request, "https://bugs.chromium.org/p/chromium/", http.StatusFound)
	})

	newCrbug := router.New()
	newCrbug.GET("/:first", router.MiddlewareChain{}, onePathPartHandler)
	newCrbug.GET("/:first/:second", router.MiddlewareChain{}, twoPathPartHandler)
	newCrbug.NotFound(router.MiddlewareChain{}, func(c *router.Context) {
		http.Redirect(c.Writer, c.Request, "https://chromiumbugs.appspot.com", http.StatusMovedPermanently)
	})

	return MakeHostSwitchHandler(HostSwitch{
		"crbug.com":     crbug,
		"www.crbug.com": crbug,
		"new.crbug.com": newCrbug,
	})
}

func onePathPartHandler(c *router.Context) {
	switch first := c.Params.ByName("first"); first {
	case "new":
		http.Redirect(c.Writer, c.Request, "https://chromiumbugs.appspot.com/", http.StatusFound)

	case "new-detailed":
		http.Redirect(c.Writer, c.Request, "https://bugs.chromium.org/p/chromium/issues/entry", http.StatusFound)

	case "wizard":
		http.Redirect(c.Writer, c.Request, "https://www.google.com/accounts/ServiceLogin"+
			"?service=ah&passive=true&continue=https://appengine.google.com/_ah/conflogin"+
			"%3fcontinue=https://bugs.chromium.org/p/chromium/issues/entryafterlogin&ltmpl=",
			http.StatusFound)

	default:
		if owner := ownerNameRE.FindStringSubmatch(first); owner != nil {
			http.Redirect(c.Writer, c.Request, fmt.Sprintf(
				"https://bugs.chromium.org/p/chromium/issues/list?q=owner:%s", owner[1]),
				http.StatusFound)
		} else if issueIDRE.MatchString(first) {
			http.Redirect(c.Writer, c.Request, fmt.Sprintf(
				"https://bugs.chromium.org/p/chromium/issues/detail?id=%s", first),
				http.StatusFound)

		} else if projectNameRE.MatchString(first) {
			http.Redirect(c.Writer, c.Request, fmt.Sprintf(
				"https://bugs.chromium.org/p/%s", first),
				http.StatusFound)
		} else {
			http.Error(c.Writer, "Not Found", http.StatusNotFound)
		}
	}
}

func twoPathPartHandler(c *router.Context) {
	project := c.Params.ByName("first")
	switch second := c.Params.ByName("second"); {
	case second == "new":
		http.Redirect(c.Writer, c.Request, fmt.Sprintf(
			"https://bugs.chromium.org/p/%s/issues/entry", project),
			http.StatusFound)

	case issueIDRE.MatchString(second):
		http.Redirect(c.Writer, c.Request, fmt.Sprintf(
			"https://bugs.chromium.org/p/%s/issues/detail?id=%s", project, second),
			http.StatusFound)

	default:
		if owner := ownerNameRE.FindStringSubmatch(second); owner != nil {
			http.Redirect(c.Writer, c.Request, fmt.Sprintf(
				"https://bugs.chromium.org/p/%s/issues/list?q=owner:%s", project, owner[1]),
				http.StatusFound)
		} else {
			http.Error(c.Writer, "Not Found", http.StatusNotFound)
		}
	}
}
