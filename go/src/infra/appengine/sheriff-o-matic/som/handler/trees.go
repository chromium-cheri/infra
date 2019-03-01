// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package handler

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/context"

	"infra/appengine/sheriff-o-matic/som/model"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/gae/service/info"
	"go.chromium.org/luci/appengine/gaeauth/server/gaesigner"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"
)

// GetTrees retrieves all trees from the DataStore.
func GetTrees(c context.Context) ([]byte, error) {
	q := datastore.NewQuery("Tree")
	trees := []*model.Tree{}
	err := datastore.GetAll(c, q, &trees)
	if err != nil {
		return nil, err
	}
	bytes, err := json.Marshal(trees)
	if err != nil {
		return nil, err
	}
	return bytes, nil
}

// GetTreeLogoHandler returns a signed URL to an image asset hosted on GCS.
func GetTreeLogoHandler(ctx *router.Context) {
	c, w := ctx.Context, ctx.Writer

	sa, err := info.ServiceAccount(c)
	if err != nil {
		logging.Errorf(c, "failed to get service account: %v", err)
		errStatus(c, w, http.StatusInternalServerError, err.Error())
		return
	}

	getTreeLogo(ctx, sa, gaesigner.Signer{})
}

type signer interface {
	SignBytes(c context.Context, b []byte) (string, []byte, error)
}

func getTreeLogo(ctx *router.Context, sa string, sign signer) {
	c, w, r, p := ctx.Context, ctx.Writer, ctx.Request, ctx.Params
	tree := p.ByName("tree")
	resource := fmt.Sprintf("/%s.appspot.com/logos/%s.png", info.AppID(c), tree)
	expStr := fmt.Sprintf("%d", time.Now().Add(10*time.Minute).Unix())
	sl := []string{
		"GET",
		"", // Optional MD5, which we don't have.
		"", // Content type, ommitted because it breaks the signature.
		expStr,
		resource,
	}
	unsigned := strings.Join(sl, "\n")
	_, b, err := sign.SignBytes(c, []byte(unsigned))
	if err != nil {
		logging.Errorf(c, "failed to sign bytes: %v", err)
		errStatus(c, w, http.StatusInternalServerError, err.Error())
		return
	}
	sig := base64.StdEncoding.EncodeToString(b)
	params := url.Values{
		"GoogleAccessId": {sa},
		"Expires":        {expStr},
		"Signature":      {sig},
	}

	signedURL := fmt.Sprintf("https://storage.googleapis.com%s?%s", resource, params.Encode())
	http.Redirect(w, r, signedURL, http.StatusFound)
}

// TODO: Replace this hard-coded list with a config file of some sort.
func getTrees() map[string]*model.BuildBucketTree {
	/*
	   	Current chromium gatekeeper_trees.json entry:
	   	"chromium": {
	           "build-db": "waterfall_build_db.json",
	           "masters": {
	               "https://build.chromium.org/p/chromium": ["*"],
	               "https://build.chromium.org/p/chromium.chromiumos": ["*"],
	               "https://build.chromium.org/p/chromium.gpu": ["*"],
	               "https://build.chromium.org/p/chromium.linux": ["*"],
	               "https://build.chromium.org/p/chromium.mac": ["*"],
	               "https://build.chromium.org/p/chromium.memory": ["*"],
	               "https://build.chromium.org/p/chromium.webkit": ["*"],
	               "https://build.chromium.org/p/chromium.win": ["*"]
	           },
	           "open-tree": true,
	           "password-file": "/creds/gatekeeper/chromium_status_password",
	           "revision-properties": "got_revision_cp",
	           "set-status": true,
	           "status-url": "https://chromium-status.appspot.com",
	           "track-revisions": true
	   		},

	   		and this json blob should cover builders from all of those masters.
	*/
	const treeJSON = `
{
  "trees": [
    {
      "tree_name": "chromium",
      "builders": [
        {
          "project": "chromium",
          "bucket": "ci",
          "builder": "android-dbg"
        },
        {
          "project": "chromium",
          "bucket": "ci",
          "builder": "android-rel"
        },
        {
          "project": "chromium",
          "bucket": "ci",
          "builder": "linux-dbg"
        },
        {
          "project": "chromium",
          "bucket": "ci",
          "builder": "linux-rel"
        },
        {
          "project": "chromium",
          "bucket": "ci",
          "builder": "mac-dbg"
        },
        {
          "project": "chromium",
          "bucket": "ci",
          "builder": "mac-rel"
        },
        {
          "project": "chromium",
          "bucket": "ci",
          "builder": "win-dbg"
        },
        {
          "project": "chromium",
          "bucket": "ci",
          "builder": "win-rel"
        },
        {
          "project": "chromium",
          "bucket": "ci",
          "builder": "win32-rel"
				},
	

        {
          "project": "chromium",
          "bucket": "ci",
          "builder": "WebKit Win10"
        },
        {
          "project": "chromium",
          "bucket": "ci",
          "builder": "Win 7 Tests x64 (1)"
        },
        {
          "project": "chromium",
          "bucket": "ci",
          "builder": "Win Builder"
        },
        {
          "project": "chromium",
          "bucket": "ci",
          "builder": "Win Builder (dbg)"
        },
        {
          "project": "chromium",
          "bucket": "ci",
          "builder": "Win x64 Builder"
        },
        {
          "project": "chromium",
          "bucket": "ci",
          "builder": "Win x64 Builder (dbg)"
        },
        {
          "project": "chromium",
          "bucket": "ci",
          "builder": "Win10 Tests x64"
        },
        {
          "project": "chromium",
          "bucket": "ci",
          "builder": "Win10 Tests x64 (dbg)"
        },
        {
          "project": "chromium",
          "bucket": "ci",
          "builder": "Win7 (32) Tests"
        },
        {
          "project": "chromium",
          "bucket": "ci",
          "builder": "Win7 Tests (1)"
        },
        {
          "project": "chromium",
          "bucket": "ci",
          "builder": "Win7 Tests (dbg)(1)"
        },
        {
          "project": "chromium",
          "bucket": "ci",
          "builder": "Windows deterministic"
				},
				

				{
					"project": "chromium",
					"bucket": "ci",
					"builder": "Mac Builder"
				},
				{
					"project": "chromium",
					"bucket": "ci",
					"builder": "Mac10.10 Tests"
				},
					{
					"project": "chromium",
					"bucket": "ci",
					"builder": "Mac10.11 Tests"
				},
					{
					"project": "chromium",
					"bucket": "ci",
					"builder": "Mac10.12 Tests"
				},
					{
					"project": "chromium",
					"bucket": "ci",
					"builder": "Mac10.13 Tests"
				},
					{
					"project": "chromium",
					"bucket": "ci",
					"builder": "Mac Builder (dbg)"
				},
 					{
					"project": "chromium",
					"bucket": "ci",
					"builder": "Mac10.13 Tests (dbg)"
				},
 					{
					"project": "chromium",
					"bucket": "ci",
					"builder": "ios-device"
				}, 					{
					"project": "chromium",
					"bucket": "ci",
					"builder": "ios-simulator"
				}, 					{
					"project": "chromium",
					"bucket": "ci",
					"builder": "ios-simulator-full-configs"
				}, 					{
					"project": "chromium",
					"bucket": "ci",
					"builder": "ios-device-xcode-clang"
				}, 					{
					"project": "chromium",
					"bucket": "ci",
					"builder": "ios-simulator-xcode-clang"
				}, 					{
					"project": "chromium",
					"bucket": "ci",
					"builder": "ios-uirefresh-simulator"
				}, 					{
					"project": "chromium",
					"bucket": "ci",
					"builder": "ios-webview"
				}, 					{
					"project": "chromium",
					"bucket": "ci",
					"builder": "ios-slimnav"
				},
 					{
					"project": "chromium",
					"bucket": "ci",
					"builder": "WebKit Mac10.13 (retina)"
				},




         {
          "project": "chromium",
          "bucket": "ci",
          "builder": "linux-xenial-rel"
        }
      ]
    }
  ]
}
`
	cfg := &struct {
		Trees []*model.BuildBucketTree `json:"trees"`
	}{}
	err := json.Unmarshal([]byte(treeJSON), cfg)
	if err != nil {
		panic(err.Error())
	}
	fmt.Printf("cfg: %+v\n\n\n", cfg)
	ret := map[string]*model.BuildBucketTree{}
	for _, tcfg := range cfg.Trees {
		ret[tcfg.TreeName] = tcfg
	}
	return ret
}
