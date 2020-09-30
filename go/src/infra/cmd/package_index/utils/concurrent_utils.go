package main

import (
	"sync"

	"go.chromium.org/luci/common/data/stringset"
)

type concurrentMap struct {
	sync.RWMutex

	// Maps from source file name to the SHA256 hash of its content.
	filehashes map[string]string

	// Maps back from SHA256 hash to source file name.
	// Used to debug cases where duplicate files are added to the zip.
	filenamesByHash map[string]string
}

type concurrentSet struct {
	sync.RWMutex
	set stringset.Set
}

func (cs *concurrentSet) add(s string) bool {
	// Attempts to add string s to the set.
	// Returns true if added and false if s is already in set.
	cs.Lock()
	defer cs.Unlock()

	if cs.set.Has(s) {
		return false
	}

	cs.set.Add(s)
	return true
}

func (ip *indexPack) setFileHashEntry(fname, contentHash string) bool {
	// Stores the filename and hash in the relevant dicts.
	// Returns true if the filehash hasn't been seen before, otherwise false.
	ip.hashMaps.Lock()
	defer ip.hashMaps.Unlock()

	ip.hashMaps.filehashes[fname] = contentHash
	if _, ok := ip.hashMaps.filenamesByHash[contentHash]; !ok {
		return false
	}
	ip.hashMaps.filenamesByHash[contentHash] = fname
	return true
}

func (ip *indexPack) filehashesHas(fname string) bool {
	// Returns true iff fname is in ip.filehashes.
	ip.hashMaps.Lock()
	defer ip.hashMaps.Unlock()

	_, ok := ip.hashMaps.filehashes[fname]
	return ok
}
