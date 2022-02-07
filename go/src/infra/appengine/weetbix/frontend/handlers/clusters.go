// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package handlers

import (
	"context"
	"fmt"
	"net/http"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"
	"go.chromium.org/luci/server/span"

	"infra/appengine/weetbix/frontend/handlers/filter"
	"infra/appengine/weetbix/internal/analysis"
	"infra/appengine/weetbix/internal/clustering"
	"infra/appengine/weetbix/internal/clustering/algorithms"
	"infra/appengine/weetbix/internal/clustering/rules"
	"infra/appengine/weetbix/internal/config/compiledcfg"
	weetbixpb "infra/appengine/weetbix/proto/v1"
)

// ClusterCommon captures common cluster fields used in ClusterSummary
// and Cluster.
type ClusterCommon struct {
	ClusterID               clustering.ClusterID `json:"clusterId"`
	PresubmitRejects        int64                `json:"presubmitRejects"`
	IngestedInvocationFails int64                `json:"ingestedInvocationFailures"`
	TestRunFails            int64                `json:"testRunFailures"`
	Failures                int64                `json:"failures"`
}

// ClusterSummary provides a summary of a Weetbix cluster.
// It is used in the ListClusters response.
type ClusterSummary struct {
	ClusterCommon
	// Title is a one-line description of the cluster.
	Title string `json:"title"`
	// BugLink is the link to the bug associated with the cluster.
	// Set only for rule-based clusters.
	BugLink *BugLink `json:"bugLink"`
}

// ListClusters serves a GET request for /api/projects/:project/clusters.
func (h *Handlers) ListClusters(ctx *router.Context) {
	projectID, projectCfg, ok := obtainProjectConfigOrError(ctx)
	if !ok {
		return
	}
	opts := analysis.DefaultClusterQueryOptions()
	// TODO(mwarton): better filter parsing
	var err error
	opts.Filter, err = filter.Parse(ctx.Request.URL.Query().Get("filter"))
	if err != nil {
		http.Error(ctx.Writer, fmt.Sprintf("400: error parsing filter string: %s", err), http.StatusBadRequest)
		return
	}
	opts.SortBy = ctx.Request.URL.Query().Get("sortBy")
	opts.SortAscending = ctx.Request.URL.Query().Get("sortAscending") != ""
	cs, err := h.listClustersInternal(ctx.Context, projectID, projectCfg, opts)
	if err != nil {
		logging.Errorf(ctx.Context, "Listing Clusters: %s", err)
		http.Error(ctx.Writer, "Internal server error.", http.StatusInternalServerError)
		return
	}
	respondWithJSON(ctx, cs)
}

func (h *Handlers) listClustersInternal(ctx context.Context, projectID string, projectCfg *compiledcfg.ProjectConfig, opts *analysis.ClusterQueryOptions) ([]*ClusterSummary, error) {
	ac, err := analysis.NewClient(ctx, h.cloudProject)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := ac.Close(); err != nil {
			logging.Warningf(ctx, "Closing analysis client: %v", err)
		}
	}()
	clusters, err := ac.QueryClusters(ctx, projectID, opts)
	if err != nil {
		return nil, errors.Annotate(err, "read impactful clusters").Err()
	}
	var ids []string
	for _, c := range clusters {
		if c.ClusterID.IsBugCluster() {
			ids = append(ids, c.ClusterID.ID)
		}
	}
	rules, err := rules.ReadMany(span.Single(ctx), projectID, ids)
	if err != nil {
		return nil, errors.Annotate(err, "read rules").Err()
	}
	var ruleIndex int

	result := []*ClusterSummary{}
	for _, c := range clusters {
		cs := &ClusterSummary{}
		cs.ClusterCommon = newClusterCommon(c)
		if c.ClusterID.IsBugCluster() {
			rule := rules[ruleIndex]
			cs.Title = rule.RuleDefinition
			cs.BugLink = createBugLink(rule.BugID, projectCfg.Config)
			ruleIndex++
		} else {
			// Suggested cluster.
			cs.Title = suggestedClusterTitle(c, projectCfg)
		}

		result = append(result, cs)
	}
	return result, nil
}

func newClusterCommon(cs *analysis.ClusterMetrics) ClusterCommon {
	return ClusterCommon{
		ClusterID:               cs.ClusterID,
		PresubmitRejects:        cs.PresubmitRejects,
		IngestedInvocationFails: cs.IngestedInvocationFails,
		TestRunFails:            cs.TestRunFails,
		Failures:                cs.Failures,
	}
}

func suggestedClusterTitle(cs *analysis.ClusterMetrics, cfg *compiledcfg.ProjectConfig) string {
	var title string

	// Ignore error, it is only returned if algorithm cannot be found.
	alg, _ := algorithms.SuggestingAlgorithm(cs.ClusterID.Algorithm)
	switch {
	case alg != nil:
		example := &clustering.Failure{
			TestID: cs.ExampleTestID,
			Reason: &weetbixpb.FailureReason{
				PrimaryErrorMessage: cs.ExampleFailureReason.StringVal,
			},
		}
		title = alg.ClusterTitle(cfg, example)
	case cs.ClusterID.IsTestNameCluster():
		// Fallback for old test name clusters.
		title = cs.ExampleTestID
	case cs.ClusterID.IsFailureReasonCluster():
		// Fallback for old reason-based clusters.
		title = cs.ExampleFailureReason.StringVal
	default:
		// Fallback for all other cases.
		title = fmt.Sprintf("%s/%s", cs.ClusterID.Algorithm, cs.ClusterID.ID)
	}
	return title
}

// Cluster is the type provided by the GetCluster response.
type Cluster struct {
	ClusterCommon
	// Title is a one-line description of the cluster.
	// Populated only for suggested clusters.
	Title string `json:"title"`
	// The equivalent failure association rule to use if filing a new bug.
	// Populated only for suggested clusters, where the algorithm is still
	// known by Weetbix and there are recent examples.
	FailureAssociationRule string `json:"failureAssociationRule"`
}

func newCluster(cm *analysis.ClusterMetrics, cfg *compiledcfg.ProjectConfig) *Cluster {
	result := &Cluster{}
	result.ClusterCommon = newClusterCommon(cm)
	if !cm.ClusterID.IsBugCluster() {
		result.Title = suggestedClusterTitle(cm, cfg)

		// Ignore error, it is only returned if algorithm cannot be found.
		alg, _ := algorithms.SuggestingAlgorithm(cm.ClusterID.Algorithm)
		if alg != nil {
			example := &clustering.Failure{
				TestID: cm.ExampleTestID,
				Reason: &weetbixpb.FailureReason{
					PrimaryErrorMessage: cm.ExampleFailureReason.StringVal,
				},
			}
			result.FailureAssociationRule = alg.FailureAssociationRule(cfg, example)
		}
	}
	return result
}

func newEmptyCluster(clusterID clustering.ClusterID) *Cluster {
	result := &Cluster{}
	result.ClusterID = clusterID
	if !clusterID.IsBugCluster() {
		result.Title = "(cluster no longer exists)"
	}
	return result
}

// GetCluster serves a GET request for
// api/projects/:project/clusters/:algorithm/:id.
func (h *Handlers) GetCluster(ctx *router.Context) {
	projectID, projectCfg, ok := obtainProjectConfigOrError(ctx)
	if !ok {
		return
	}
	clusterID := clustering.ClusterID{
		Algorithm: ctx.Params.ByName("algorithm"),
		ID:        ctx.Params.ByName("id"),
	}
	if err := clusterID.Validate(); err != nil {
		http.Error(ctx.Writer, "Please supply a valid cluster ID.", http.StatusBadRequest)
		return
	}
	ac, err := analysis.NewClient(ctx.Context, h.cloudProject)
	if err != nil {
		logging.Errorf(ctx.Context, "Creating new analysis client: %v", err)
		http.Error(ctx.Writer, "Internal server error.", http.StatusInternalServerError)
		return
	}
	defer func() {
		if err := ac.Close(); err != nil {
			logging.Warningf(ctx.Context, "Closing analysis client: %v", err)
		}
	}()

	cm, err := ac.ReadCluster(ctx.Context, projectID, clusterID)
	if err != nil && err != analysis.NotExistsErr {
		logging.Errorf(ctx.Context, "Reading Cluster from BigQuery: %s", err)
		http.Error(ctx.Writer, "Internal server error.", http.StatusInternalServerError)
		return
	}
	var response *Cluster
	if err != analysis.NotExistsErr {
		response = newCluster(cm, projectCfg)
	} else {
		// Return a placeholder cluster with zero impact.
		response = newEmptyCluster(clusterID)
	}

	respondWithJSON(ctx, response)
}

// GetClusterFailures handles a GET request for
// /api/projects/:project/clusters/:algorithm/:id/failures.
func (h *Handlers) GetClusterFailures(ctx *router.Context) {
	projectID, ok := obtainProjectOrError(ctx)
	if !ok {
		return
	}
	clusterID := clustering.ClusterID{
		Algorithm: ctx.Params.ByName("algorithm"),
		ID:        ctx.Params.ByName("id"),
	}
	if err := clusterID.Validate(); err != nil {
		http.Error(ctx.Writer, "Please supply a valid cluster ID.", http.StatusBadRequest)
		return
	}
	ac, err := analysis.NewClient(ctx.Context, h.cloudProject)
	if err != nil {
		logging.Errorf(ctx.Context, "Creating new analysis client: %v", err)
		http.Error(ctx.Writer, "Internal server error.", http.StatusInternalServerError)
		return
	}
	defer func() {
		if err := ac.Close(); err != nil {
			logging.Warningf(ctx.Context, "Closing analysis client: %v", err)
		}
	}()

	failures, err := ac.ReadClusterFailures(ctx.Context, projectID, clusterID)
	if err != nil {
		logging.Errorf(ctx.Context, "Reading Cluster from BigQuery: %s", err)
		http.Error(ctx.Writer, "Internal server error.", http.StatusInternalServerError)
		return
	}

	respondWithJSON(ctx, failures)
}
