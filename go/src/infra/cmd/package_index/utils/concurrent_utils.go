package main

import (
	"sync"

	"go.chromium.org/luci/common/data/stringset"
)

type fileHashMap struct {
	sync.Mutex

	// Maps from source file name to the SHA256 hash of its content.
	filehashes map[string]string

	// Maps back from SHA256 hash to source file name.
	// Used to debug cases where duplicate files are added to the zip.
	filenamesByHash map[string]string
}

type concurrentSet struct {
	sync.Mutex
	set stringset.Set
}

// Add attempts to add string s to the set.
// Returns true if added and false if s is already in set.
func (cs *concurrentSet) Add(s string) bool {
	cs.Lock()
	defer cs.Unlock()

	if cs.set.Has(s) {
		return false
	}

	cs.set.Add(s)
	return true
}

// Add stores the filename and hash in the relevant dicts.
// Returns true if the filehash hasn't been seen before, otherwise false.
func (cm *fileHashMap) Add(fname, contentHash string) bool {
	cm.Lock()
	defer cm.Unlock()

	cm.filehashes[fname] = contentHash
	if _, ok := cm.filenamesByHash[contentHash]; ok {
		return false
	}
	cm.filenamesByHash[contentHash] = fname
	return true
}

// Filename returns the filename associated with the contentHash.
// Returns ("", false) if not found.
func (cm *fileHashMap) Filename(contentHash string) (fname string, ok bool) {
	cm.Lock()
	defer cm.Unlock()

	fname, ok = cm.filenamesByHash[contentHash]
	return
}

// Filehash returns the hash associated with the filename.
// Returns ("", false) if not found.
func (cm *fileHashMap) Filehash(fname string) (contentHash string, ok bool) {
	cm.Lock()
	defer cm.Unlock()

	contentHash, ok = cm.filehashes[fname]
	return
}
