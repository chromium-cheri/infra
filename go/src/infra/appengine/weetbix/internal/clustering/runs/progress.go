// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package runs

import (
	"context"
	"infra/appengine/weetbix/internal/clustering/algorithms"
	"time"

	"go.chromium.org/luci/server/span"
)

// ProgressComplete is the maximum progress value returned by
// ProgressToRulesVersion and ProgressToLatestAlgorithmsVersion.
const ProgressComplete = 1000

// ReclusteringTarget captures the rules and algorithms a re-clustering run
// is re-clustering to.
type ReclusteringTarget struct {
	// RulesVersion is the rules version the re-clustering run is attempting
	// to acheive.
	RulesVersion time.Time `json:"rulesVersion"`
	// AlgorithmsVersion is the algorithms version the re-clustering run is
	// attempting to acheive.
	AlgorithmsVersion int64 `json:"algorithmsVersion"`
}

// ReclusteringProgress captures the progress re-clustering a
// given LUCI project's test results using specific rules
// versions or algorithms versions.
type ReclusteringProgress struct {
	// ProgressPerMille is the progress of the current re-clustering run,
	// measured in thousandths (per mille).
	ProgressPerMille int `json:"progressPerMille"`
	// LatestAlgorithmsVersion is the latest version of algorithms known to
	// Weetbix.
	LatestAlgorithmsVersion int64 `json:"latestAlgorithmsVersion"`
	// Next is the goal of the current re-clustering run. (For which
	// ProgressPerMille is specified.)
	Next ReclusteringTarget `json:"next"`
	// Last is the goal of the last completed re-clustering run.
	Last ReclusteringTarget `json:"last"`
}

// ReadReclusteringProgress reads the re-clustering progress for
// the given LUCI project.
func ReadReclusteringProgress(ctx context.Context, project string) (*ReclusteringProgress, error) {
	txn, cancel := span.ReadOnlyTransaction(ctx)
	defer cancel()

	lastCompleted, err := ReadLastComplete(txn, project)
	if err != nil {
		return nil, err
	}

	lastWithProgress, err := ReadLastWithProgress(txn, project)
	if err != nil {
		return nil, err
	}

	last, err := ReadLast(txn, project)
	if err != nil {
		return nil, err
	}

	// Scale run progress to being from 0 to 1000.
	runProgress := int(lastWithProgress.Progress / lastWithProgress.ShardCount)

	latestAlgorithmsVersion := int64(algorithms.AlgorithmsVersion)
	if last.AlgorithmsVersion > latestAlgorithmsVersion {
		// This GAE instance is running old code, use the
		// algorithms version on the last re-clustering run instead.
		// Note that the AlgorithmsVersion in each subsequent
		// re-clustering run is guaranteed to be non-decreasing, so
		// the AlgorithmsVersion in the latest run is guaranteed
		// to be the highest of all runs so far.
		latestAlgorithmsVersion = last.AlgorithmsVersion
	}

	return &ReclusteringProgress{
		ProgressPerMille:        runProgress,
		LatestAlgorithmsVersion: latestAlgorithmsVersion,
		Next: ReclusteringTarget{
			RulesVersion:      lastWithProgress.RulesVersion,
			AlgorithmsVersion: lastWithProgress.AlgorithmsVersion,
		},
		Last: ReclusteringTarget{
			RulesVersion:      lastCompleted.RulesVersion,
			AlgorithmsVersion: lastCompleted.AlgorithmsVersion,
		},
	}, nil
}

// ProgressToRulesVersion returns progress towards using only the latest
// algorithms in Weetbix's clustering output. The returned value is
// between 0 (0.0%) and 1000 (100.0%).
func (p *ReclusteringProgress) ProgressToLatestAlgorithmsVersion() int {
	// Keep implementation in-sync with client-side implementation
	// in /frontend/ui/src/element/reclustering_progress_indicator.ts.
	return p.progressTo(func(t ReclusteringTarget) bool {
		return t.AlgorithmsVersion >= p.LatestAlgorithmsVersion
	})
}

// ProgressToRulesVersion returns progress towards using only rules
// of at least the given rules version in Weetbix's clustering output.
// The returned value is between 0 (0.0%) and 1000 (100.0%).
func (p *ReclusteringProgress) ProgressToRulesVersion(rulesVersion time.Time) int {
	// Keep implementation in-sync with client-side implementation
	// in /frontend/ui/src/element/reclustering_progress_indicator.ts.
	return p.progressTo(func(t ReclusteringTarget) bool {
		// target RulesVersion is after, or equal to, rulesVersion.
		return !rulesVersion.After(t.RulesVersion)
	})
}

// progressTo returns progress towards completing a re-clustering run
// satisfying the given predicate.
func (p *ReclusteringProgress) progressTo(predicate func(t ReclusteringTarget) bool) int {
	if predicate(p.Last) {
		// Completed.
		return 1000
	}

	if predicate(p.Next) {
		// Starting a re-clustering run that will complete re-clustering
		// to the satisfaction of the specified predicate is 30% of the
		// work done. Finishing it is the other 70%.
		return 300 + ((p.ProgressPerMille * 7) / 10)
	}

	// Finishing the current re-clustering goal is 30% of the
	// work, as it will enable the next reclustering runs to set
	// a goal that satisfies the specified predicate.
	return ((p.ProgressPerMille * 3) / 10)
}
