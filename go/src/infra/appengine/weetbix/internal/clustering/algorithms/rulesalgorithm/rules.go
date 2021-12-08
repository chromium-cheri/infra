package rulesalgorithm

import (
	"fmt"
	"time"

	"infra/appengine/weetbix/internal/clustering"
	"infra/appengine/weetbix/internal/clustering/rules/cache"
)

type Algorithm struct{}

// AlgorithmVersion is the version of the clustering algorithm. The algorithm
// version should be incremented whenever existing test results may be
// clustered differently (i.e. Cluster(f) returns a different value for some
// f that may have been already ingested).
const AlgorithmVersion = 1

// AlgorithmName is the identifier for the clustering algorithm.
// Weetbix requires all clustering algorithms to have a unique identifier.
// Must match the pattern ^[a-z0-9-.]{1,32}$.
//
// The AlgorithmName must encode the algorithm version, so that each version
// of an algorithm has a different name.
var AlgorithmName = fmt.Sprintf("%sv%v", clustering.RulesAlgorithmPrefix, AlgorithmVersion)

// Cluster incrementally (re-)clusters the given test failure, returning the
// matching cluster IDs. The passed existinRulesVersion and existingIDs
// should be the ruleset.RulesVersion and cluster IDs of the previous call
// to Cluster (if any) from which incremental clustering should occur.
//
// If clustering has not been performed previously, and clustering is to be
// performed from scratch, existingRulesVersion should be rules.StartingEpoch
// and existingIDs should be an empty list.
func (a *Algorithm) Cluster(ruleset *cache.Ruleset, existingRulesVersion time.Time, existingIDs []string, failure *clustering.Failure) []string {
	values := map[string]string{
		"test":   failure.TestID,
		"reason": failure.Reason.GetPrimaryErrorMessage(),
	}

	var newIDs []string
	for _, id := range existingIDs {
		// Keep matches with rules that are still active.
		if ruleset.IsRuleActive(id) {
			newIDs = insert(newIDs, id)
		}
	}

	// For efficiency, only match new/modified rules since the
	// last call to Cluster(...).
	newRules := ruleset.ActiveRulesUpdatedSince(existingRulesVersion)
	for _, r := range newRules {
		if r.Expr.Evaluate(values) {
			newIDs = insert(newIDs, r.RuleID)
		} else {
			// If this is a modified rule (rather than a new rule)
			// it may have matched previously. Delete any existing
			// match.
			newIDs = remove(newIDs, r.RuleID)
		}
	}
	return newIDs
}

// insert appends the given value onto the list of values if it
// does not exist, otherwise it returns the original list of values.
func insert(values []string, value string) []string {
	for _, v := range values {
		if v == value {
			return values
		}
	}
	return append(values, value)
}

// remove removes the given value from the list of values, if it
// exists. It is assumed each value appears in the list at most once.
// The order of elements is not preserved.
func remove(values []string, value string) []string {
	index := -1
	for i, v := range values {
		if v == value {
			index = i
			break
		}
	}
	if index == -1 {
		// Item does not exist.
		return values
	}
	// Overwrite the value with the value at the end of the list.
	values[index] = values[len(values)-1]

	// Clear the value at the end of the list.
	values[len(values)-1] = ""

	// Shorten list by length one.
	return values[:len(values)-1]
}
