package cache

import (
	"context"
	"time"

	"go.chromium.org/luci/server/caching"
)

// RulesCache is an in-process cache of failure association rules used
// per LUCI project.
type RulesCache struct {
	cache            caching.LRUHandle
	rulesetByProject map[string]*Ruleset
}

// NewRulesCache initialises a new RulesCache.
func NewRulesCache(c caching.LRUHandle) *RulesCache {
	return &RulesCache{
		cache:            c,
		rulesetByProject: make(map[string]*Ruleset),
	}
}

// Ruleset obtains the Ruleset for a particular project from the cache, or if
// it does not exist, retrieves it from Spanner.
func (c *RulesCache) Ruleset(ctx context.Context, project string) (*Ruleset, error) {
	ruleset, err := c.cache.LRU(ctx).GetOrCreate(ctx, project, func() (interface{}, time.Duration, error) {
		ruleset, ok := c.rulesetByProject[project]
		if !ok {
			ruleset = NewRuleset(project)
		}

		ruleset, err := ruleset.refresh(ctx)
		if err != nil {
			return nil, 0, err
		}
		c.rulesetByProject[project] = ruleset
		return ruleset, time.Minute, nil
	})
	if err != nil {
		return nil, err
	}
	return ruleset.(*Ruleset), nil
}
