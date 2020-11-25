package main

import (
	"context"

	"google.golang.org/appengine/datastore"
)

// IssuePrivateCacheMap holds private status for given Issue.
type IssuePrivateCacheMap map[int64]struct{}

// NewIssuePrivateCacheMap queries datastore for all private changes and stores
// results in-memory.
func NewIssuePrivateCacheMap(ctx context.Context) IssuePrivateCacheMap {
	m := make(IssuePrivateCacheMap)
	q := datastore.NewQuery("Issue").Filter("private", true)
	doc := &Issue{}
	for t := q.Run(ctx); ; {
		key, err := t.Next(doc)
		if err == datastore.Done {
			break
		}
		m[key.IntID()] = struct{}{}
	}
	return m
}

// IsPrivate returns true if given issue is private.
func (m IssuePrivateCacheMap) IsPrivate(ctx context.Context, key *datastore.Key) bool {
	_, ok := m[key.IntID()]
	return ok
}
