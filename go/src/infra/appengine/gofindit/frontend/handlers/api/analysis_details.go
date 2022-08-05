// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// package api contains the utility functions and APIs required to populate the
// GoFindit frontend
package api

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"infra/appengine/gofindit/compilefailureanalysis/heuristic"
	gfim "infra/appengine/gofindit/model"
	gfipb "infra/appengine/gofindit/proto"

	"go.chromium.org/luci/gae/service/datastore"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"
)

type AssociatedBug struct {
	BugSystem string `json:"bugSystem"`
	Project   string `json:"project"`
	ID        string `json:"id"`
	LinkText  string `json:"linkText"`
	URL       string `json:"url"`
}

type SuspectRange struct {
	LinkText string `json:"linkText"`
	URL      string `json:"url"`
}

type ChangeList struct {
	ID             string `json:"id"`
	Title          string `json:"title"`
	URL            string `json:"url"`
	Status         string `json:"status"`
	SubmitTime     string `json:"submitTime"`
	CommitPosition int    `json:"commitPosition"`
}

type PrimeSuspect struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	URL           string `json:"url"`
	CulpritStatus string `json:"culpritStatus"`
	AccuseSource  string `json:"accuseSource"`
}

type HeuristicSuspectDetails struct {
	CommitID      string   `json:"commitID"`
	ReviewURL     string   `json:"reviewURL"`
	Score         int      `json:"score"`
	Confidence    string   `json:"confidence"`
	Justification []string `json:"justification"`
}

type HeuristicAnalysisDetails struct {
	IsComplete bool                       `json:"isComplete"`
	Suspects   []*HeuristicSuspectDetails `json:"suspects"`
}

type AnalysisDetails struct {
	ID               int64                     `json:"id,string"`
	Status           string                    `json:"status"`
	BuildID          int64                     `json:"buildID,string"`
	FailureType      gfim.BuildFailureType     `json:"failureType"`
	Builder          string                    `json:"builder"`
	SuspectRange     *SuspectRange             `json:"suspectRange"`
	RelatedBugs      []*AssociatedBug          `json:"bugs"`
	RevertChangeList *ChangeList               `json:"revertChangeList"`
	PrimeSuspects    []*PrimeSuspect           `json:"primeSuspects"`
	HeuristicResults *HeuristicAnalysisDetails `json:"heuristicResults"`
	// TODO: add nth section results
	// TODO: add culprit verification results
}

func newSuspectRange(
	repoURL string,
	startRevision string,
	endRevision string) *SuspectRange {
	return &SuspectRange{
		LinkText: fmt.Sprintf("%s ... %s", startRevision, endRevision),
		URL:      fmt.Sprintf("%s/+log/%s..%s", repoURL, startRevision, endRevision),
	}
}

func GetAnalysisDetails(ctx *router.Context) {
	bbid := ctx.Params.ByName("bbid")

	buildID, err := strconv.ParseInt(bbid, 10, 64)
	if err != nil {
		logging.Errorf(ctx.Context, "Failed to convert Buildbucket ID '%s' to integer: %s", bbid, err)
		http.Error(ctx.Writer, "Buildbucket ID could not be converted to a number", http.StatusBadRequest)
		return
	}

	// TODO: remove the hardcoded response cases and eliminate this switch
	var analysisDetails *AnalysisDetails
	switch buildID {
	case 0:
		analysisDetails = getFauxEmptyAnalysisDetails(buildID)
	case 1:
		analysisDetails = getFauxAnalysisDetails(buildID)
	default:
		analysisDetails, err = lookUpAnalysisDetails(ctx, buildID)
		if err != nil {
			http.Error(ctx.Writer, fmt.Sprintf("Encountered error: %s", err), http.StatusInternalServerError)
			return
		} else if analysisDetails == nil {
			http.Error(ctx.Writer, fmt.Sprintf("No analysis found related to build with ID %d", buildID), http.StatusBadRequest)
			return
		}
	}

	respondWithJSON(ctx, &analysisDetails)
}

// Returns a faux failure analysis that doesn't have much data, which is useful
// for checking how the UI handles lack of data
func getFauxEmptyAnalysisDetails(buildID int64) *AnalysisDetails {
	suspectRange := newSuspectRange("https://chromium.googlesource.com/placeholder", "cd52ae", "cd52af")

	return &AnalysisDetails{
		ID:            10000000,
		Status:        gfipb.AnalysisStatus_CREATED.String(),
		BuildID:       buildID,
		FailureType:   gfim.BuildFailureType_Compile,
		Builder:       "builder-type-amd-rhel-cc64",
		SuspectRange:  suspectRange,
		RelatedBugs:   []*AssociatedBug{},
		PrimeSuspects: []*PrimeSuspect{},
		HeuristicResults: &HeuristicAnalysisDetails{
			IsComplete: false,
			Suspects:   []*HeuristicSuspectDetails{},
		},
	}
}

// Returns a faux failure analysis that has most fields, which is useful
// for checking how the UI renders all details
func getFauxAnalysisDetails(buildID int64) *AnalysisDetails {
	suspectRange := newSuspectRange("https://chromium.googlesource.com/placeholder", "cd52ae", "cd52af")

	suspects := []*gfim.Suspect{
		{
			ReviewUrl: "https://chromium-review.googlesource.com/placeholder1",
			Score:     15,
			Justification: `The file "dir/a/b/x.cc" was added and it was in the failure log.
The file "dir/a/b/y.cc" was added and it was in the failure log.
The file "dir/a/b/z.cc" was added and it was in the failure log.`,
		},
		{
			ReviewUrl:     "https://chromium-review.googlesource.com/placeholder2",
			Score:         2,
			Justification: `The file "content/util.c" was modified. It was related to the file obj/content/util.o which was in the failure log.`,
		},
	}

	heuristicSuspects := make([]*HeuristicSuspectDetails, len(suspects))
	for i, suspect := range suspects {
		heuristicSuspects[i] = &HeuristicSuspectDetails{
			CommitID:      "c9e3a" + strconv.Itoa(i),
			ReviewURL:     suspect.ReviewUrl,
			Score:         suspect.Score,
			Confidence:    heuristic.GetConfidenceLevel(suspect.Score).String(),
			Justification: strings.Split(suspect.Justification, "\n"),
		}
	}

	return &AnalysisDetails{
		ID:           10000001,
		Status:       gfipb.AnalysisStatus_CREATED.String(),
		BuildID:      buildID,
		FailureType:  gfim.BuildFailureType_Compile,
		Builder:      "builder-type-amd-rhel-cc64",
		SuspectRange: suspectRange,
		RelatedBugs: []*AssociatedBug{
			{
				BugSystem: "monorail",
				Project:   "chromium",
				ID:        "23527",
				LinkText:  "crbug.com/23527",
				URL:       "https://bugs.chromium.org/placeholder/chromium/issues/detail?id=23527",
			},
			{
				BugSystem: "monorail",
				Project:   "chromium",
				ID:        "23528",
				LinkText:  "crbug.com/23528",
				URL:       "https://bugs.chromium.org/placeholder/chromium/issues/detail?id=23528",
			},
		},
		RevertChangeList: &ChangeList{
			ID:             "f23ade252",
			Title:          "Title of revert CL that was created by GoFindit",
			URL:            "https://not.a.real.link",
			Status:         "MERGED",
			SubmitTime:     "2022-02-02 16:21:13",
			CommitPosition: 77346,
		},
		PrimeSuspects: []*PrimeSuspect{
			{
				ID:            "b2f50452c",
				Title:         "Short title",
				URL:           "https://www.google.com",
				CulpritStatus: "VERIFYING",
				AccuseSource:  "Heuristic",
			},
		},
		HeuristicResults: &HeuristicAnalysisDetails{
			IsComplete: true,
			Suspects:   heuristicSuspects,
		},
	}
}

// Returns the analysis details using the given build ID as the search key
func lookUpAnalysisDetails(ctx *router.Context, buildID int64) (*AnalysisDetails, error) {
	// Get build using the build ID
	build, err := getBuild(ctx.Context, buildID)
	if (err != nil) || (build == nil) {
		return nil, err
	}

	// Get the failure analysis related to the build
	failureAnalysis, err := getAnalysis(ctx.Context, build)
	if (err != nil) || (failureAnalysis == nil) {
		return nil, err
	}

	if failureAnalysis.FirstFailedBuildId != buildID {
		// Get the failure analysis's first failed build
		firstFailedBuild, err := getBuild(ctx.Context, failureAnalysis.FirstFailedBuildId)
		if (err == nil) && (firstFailedBuild != nil) {
			build = firstFailedBuild
		}
	}

	// TODO: replace this suspect range with the actual suspect range
	suspectRange := &SuspectRange{
		LinkText: "",
		URL:      "",
	}

	heuristicDetails := getHeuristicDetails(ctx.Context, failureAnalysis)

	// TODO: get nth section analysis results once it has been implemented

	// TODO: get compile verification results once it has been implemented

	details := &AnalysisDetails{
		ID:           failureAnalysis.Id,
		Status:       failureAnalysis.Status.String(),
		BuildID:      build.BuildId,
		FailureType:  build.FailureType,
		Builder:      build.Builder,
		SuspectRange: suspectRange,
		// TODO: get related bugs
		RelatedBugs: []*AssociatedBug{},
		// TODO: get info for revert CL if one has been created
		RevertChangeList: nil,
		// TODO: get the top suspects from the analysis results
		PrimeSuspects:    []*PrimeSuspect{},
		HeuristicResults: heuristicDetails,
		// TODO: add nth section results
		// TODO: add culprit verification results
	}
	return details, nil
}

func getBuild(c context.Context, buildID int64) (*gfim.LuciFailedBuild, error) {
	build := &gfim.LuciFailedBuild{Id: buildID}
	switch err := datastore.Get(c, build); {
	case err == datastore.ErrNoSuchEntity:
		return nil, nil
	case err != nil:
		return nil, err
	default:
		//continue
	}

	return build, nil
}

func getAnalysis(c context.Context, build *gfim.LuciFailedBuild) (*gfim.CompileFailureAnalysis, error) {
	cfModel := &gfim.CompileFailure{
		Id:    build.Id,
		Build: datastore.KeyForObj(c, build),
	}
	switch err := datastore.Get(c, cfModel); {
	case err == datastore.ErrNoSuchEntity:
		return nil, nil
	case err != nil:
		return nil, err
	default:
		//continue
	}

	// If the compile failure was "merged" into another compile failure,
	// we should used the merged one instead.
	cfKey := datastore.KeyForObj(c, cfModel)
	if cfModel.MergedFailureKey != nil {
		cfKey = cfModel.MergedFailureKey
	}

	// Get the analysis for the compile failure
	q := datastore.NewQuery("CompileFailureAnalysis").Eq("compile_failure", cfKey)
	analyses := []*gfim.CompileFailureAnalysis{}
	err := datastore.GetAll(c, q, &analyses)
	if err != nil {
		return nil, err
	}
	if len(analyses) == 0 {
		return nil, nil
	}
	if len(analyses) > 1 {
		logging.Warningf(c, "Found more than one analysis for build %d", build.Id)
	}
	return analyses[0], nil
}

func getHeuristicDetails(c context.Context, analysis *gfim.CompileFailureAnalysis) *HeuristicAnalysisDetails {
	// Get heuristic analysis results
	q := datastore.NewQuery("CompileHeuristicAnalysis").Ancestor(datastore.KeyForObj(c, analysis))
	heuristicAnalyses := []*gfim.CompileHeuristicAnalysis{}
	err := datastore.GetAll(c, q, &heuristicAnalyses)

	if (err != nil) || (len(heuristicAnalyses) == 0) {
		return &HeuristicAnalysisDetails{
			IsComplete: false,
			Suspects:   []*HeuristicSuspectDetails{},
		}
	}

	if len(heuristicAnalyses) > 1 {
		logging.Warningf(c, "Found multiple heuristic analysis for analysis %d", analysis.Id)
	}
	heuristicAnalysis := heuristicAnalyses[0]

	return &HeuristicAnalysisDetails{
		IsComplete: true,
		Suspects:   getHeuristicSuspects(c, heuristicAnalysis),
	}
}

func getHeuristicSuspects(c context.Context, heuristicAnalysis *gfim.CompileHeuristicAnalysis) []*HeuristicSuspectDetails {
	// Get the suspects from the heuristic analysis
	suspects := []*gfim.Suspect{}
	q := datastore.NewQuery("Suspect").Ancestor(datastore.KeyForObj(c, heuristicAnalysis)).Order("-score")
	err := datastore.GetAll(c, q, &suspects)
	if err != nil {
		return []*HeuristicSuspectDetails{}
	}

	heuristicSuspects := make([]*HeuristicSuspectDetails, len(suspects))
	for i, suspect := range suspects {
		heuristicSuspects[i] = &HeuristicSuspectDetails{
			CommitID:      suspect.GitilesCommit.Id,
			ReviewURL:     suspect.ReviewUrl,
			Score:         suspect.Score,
			Confidence:    heuristic.GetConfidenceLevel(suspect.Score).String(),
			Justification: strings.Split(suspect.Justification, "\n"),
		}
	}

	return heuristicSuspects
}
