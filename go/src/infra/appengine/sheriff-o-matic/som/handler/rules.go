// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/gae/service/datastore"
	"go.chromium.org/luci/server/router"

	"infra/appengine/sheriff-o-matic/som/model"
)

func ListRulesHandler(rctx *router.Context) {
	ctx, w, p := rctx.Request.Context(), rctx.Writer, rctx.Params
	tree := p.ByName("tree")
	rules, err := listRules(ctx, tree)
	if err != nil {
		respondWithError(ctx, w, "Error in listRules for tree %s: %v", tree, err)
		return
	}
	for _, rule := range rules {
		logging.Debugf(ctx, "list rule id %v", []byte(rule.ID))
	}
	respondWithJson(ctx, w, rules)
}

func listRules(ctx context.Context, tree string) ([]model.Rule, error) {
	rules := []model.Rule{}
	query := datastore.NewQuery("AlertJSONNonGrouping").Ancestor(datastore.MakeKey(ctx, "Tree", tree)).Kind("Rule")
	err := datastore.GetAll(ctx, query, &rules)
	return rules, err
}

func CreateRuleHandler(rctx *router.Context) {
	ctx, r, w, p := rctx.Request.Context(), rctx.Request, rctx.Writer, rctx.Params
	tree := p.ByName("tree")
	rule := &model.Rule{}
	err := json.NewDecoder(r.Body).Decode(rule)
	if err != nil {
		respondWithError(ctx, w, "Error while decoding request: %s", err)
		return
	}
	rule.ID = ""
	rule, err = putRule(ctx, tree, rule)
	if err != nil {
		respondWithError(ctx, w, "Error in createRule for tree %s: %v", tree, err)
		return
	}
	respondWithJson(ctx, w, rule)
}

func putRule(ctx context.Context, tree string, rule *model.Rule) (*model.Rule, error) {
	rule.Tree = datastore.MakeKey(ctx, "Tree", tree)
	err := datastore.Put(ctx, rule)
	return rule, err
}

func UpdateRuleHandler(rctx *router.Context) {
	ctx, r, w, p := rctx.Request.Context(), rctx.Request, rctx.Writer, rctx.Params
	tree := p.ByName("tree")
	ruleId := p.ByName("ruleid")
	rule := &model.Rule{}
	err := json.NewDecoder(r.Body).Decode(rule)
	if err != nil {
		respondWithError(ctx, w, "Error while decoding request: %s", err)
		return
	}
	rule.ID = ruleId
	rule, err = putRule(ctx, tree, rule)
	if err != nil {
		respondWithError(ctx, w, "Error in updateRule for tree %s: %v", tree, err)
		return
	}
	respondWithJson(ctx, w, rule)
}

func DeleteRuleHandler(rctx *router.Context) {
	ctx, w, p := rctx.Request.Context(), rctx.Writer, rctx.Params
	tree := p.ByName("tree")
	ruleId, err := url.PathUnescape(p.ByName("ruleid"))
	if err != nil {
		respondWithError(ctx, w, "Error decoding rule id: %v", err)
	}
	logging.Debugf(ctx, "delete rule id %v", []byte(ruleId))
	if err := deleteRule(ctx, tree, ruleId); err != nil {
		respondWithError(ctx, w, "Error in deleteRule for tree %s: %v", tree, err)
		return
	}
	respondWithJson(ctx, w, "ok")
}

func deleteRule(ctx context.Context, tree, ruleId string) error {
	key := datastore.MakeKey(ctx, "Tree", tree, "Rule", ruleId)
	return datastore.Delete(ctx, key)
}

func respondWithError(ctx context.Context, w http.ResponseWriter, fmt string, args ...any) {
	logging.Errorf(ctx, fmt, args...)
	w.WriteHeader(500)
	w.Write([]byte("Internal Server Error"))
}

func respondWithJson(ctx context.Context, w http.ResponseWriter, value any) {
	bytes, err := json.Marshal(value)
	if err != nil {
		respondWithError(ctx, w, "Error in json.Marshal: %v", err)
		return
	}
	w.Write(bytes)
}
