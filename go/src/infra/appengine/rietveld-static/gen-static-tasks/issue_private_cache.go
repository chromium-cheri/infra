package main

import (
	"context"
	"sync"

	"google.golang.org/appengine/datastore"
)

// issuePrivateCacheMap holds private status for given Issue.
type issuePrivateCacheMap struct {
	m     map[int64]bool
	mutex sync.Mutex
	s     sync.Once
}

// init initializes map
func (m *issuePrivateCacheMap) init() {
	m.s.Do(func() {
		m.m = make(map[int64]bool)
	})
}

// Store saves status of Issue.
func (m *issuePrivateCacheMap) Store(key *datastore.Key, private bool) {
	m.init()

	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.m[key.IntID()] = private
}

// Get returns issue status. If is not already found in map, it queries
// datastore.
func (m *issuePrivateCacheMap) Get(ctx context.Context, key *datastore.Key) bool {
	m.init()

	m.mutex.Lock()
	defer m.mutex.Unlock()

	if r, ok := m.m[key.IntID()]; ok {
		return r
	}

	issue := &Issue{}
	err := datastore.Get(ctx, key, issue)
	if err != nil {
		panic(err)
	}
	m.m[key.IntID()] = issue.Private
	return issue.Private
}
