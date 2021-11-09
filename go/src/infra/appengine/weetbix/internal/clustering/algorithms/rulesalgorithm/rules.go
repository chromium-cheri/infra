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
var AlgorithmName = fmt.Sprintf("rules-v%v", AlgorithmVersion)

// Cluster incrementally (re-)clusters the given test failure, returning the
// matching algorithm-defined cluster IDs. The passed existing rules version
// and existing IDs should be the ruleset.RulesVersion and cluster IDs of the
// last call to Cluster (likely made on a different machine and software
// version).
//
// If clustering has not been performed previously, existingRulesVersion should
// be rules.StartingEpoch and existingIDs the empty set.
func (a *Algorithm) Cluster(ruleset *cache.Ruleset, existingRulesVersion time.Time, existingIDs map[string]struct{}, failure *clustering.Failure) map[string]struct{} {
	values := map[string]string{
		"test":   failure.TestID,
		"reason": failure.Reason.GetPrimaryErrorMessage(),
	}

	newIDs := make(map[string]struct{})
	for id := range existingIDs {
		// Keep matches with rules that are still active.
		if ruleset.IsRuleActive(id) {
			newIDs[id] = struct{}{}
		}
	}

	// For efficiency, only match new rules.
	newRules := ruleset.ActiveRulesUpdatedSince(existingRulesVersion)
	for _, r := range newRules {
		// The rule has been updated. Delete any existing match
		// and re-match.
		delete(newIDs, r.RuleID)

		if r.Expr.Evaluate(values) {
			newIDs[r.RuleID] = struct{}{}
		}
	}
	return newIDs
}
