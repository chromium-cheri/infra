// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"log"
	"sort"

	"github.com/google/go-containerregistry/pkg/v1/google"
)

// imageList represents the container images of the application we check.
// It provides conviences to access/operate images by the image tag.
type imageList struct {
	// name is the name of the image list.
	name string
	// byCreated is a list of 'google.ManifestInfo' ordered by the created time.
	// Note: we cannot use updated time to order because tagging/untagging
	// changes the updated time.
	byCreated []*google.ManifestInfo
	// tagToIndex is a map from a tag to the index of the ManifestInfo in the
	// list of 'byCreated'. It helps us to find the neighbour manifests quickly
	// by tag name.
	tagToIndex map[string]int
	// tagToDigest is a map from a tag name to the digest of the image tagged.
	tagToDigest map[string]string
}

// newImageList creates a new imageList instance.
func newImageList(name string, manifests map[string]google.ManifestInfo) *imageList {
	q := make([]*google.ManifestInfo, 0, len(manifests))
	for digest := range manifests {
		m := manifests[digest]
		q = append(q, &m)

	}
	// Using heap sort may be better since we usually only need to check the top
	// N images. But because we don't have too much data (e.g. ~1K images for
	// drone), using basic sort method is easier to understand.
	sort.Slice(q, func(i, j int) bool { return q[i].Created.After(q[j].Created) })

	// Construct the tag to index map.
	ti := map[string]int{}
	for i, mi := range q {
		for _, t := range mi.Tags {
			ti[t] = i
		}
	}

	// Construct the tag to digest map.
	td := map[string]string{}
	for digest, m := range manifests {
		for _, t := range m.Tags {
			td[t] = digest
		}
	}
	return &imageList{
		name:        name,
		byCreated:   q,
		tagToIndex:  ti,
		tagToDigest: td,
	}
}

func (i *imageList) String() string {
	return i.name
}

// manifest gets the manifest info of a given tag name.
func (i *imageList) manifest(tagName string) (*google.ManifestInfo, bool) {
	idx, ok := i.tagToIndex[tagName]
	if !ok {
		return nil, ok
	}
	return i.byCreated[idx], true
}

// YoungestTag returns a tag of the youngest image.
// It doesn't matter to return which tag when the image has multiple tags since
// any of them can identify the image.
func (i *imageList) youngestTag() (string, error) {
	if len(i.byCreated) == 0 {
		return "", fmt.Errorf("image list %q is empty", i)
	}
	for _, t := range i.byCreated {
		if len(t.Tags) > 0 {
			return t.Tags[0], nil
		}
	}
	return "", fmt.Errorf("image list %q has none tags", i)
}

// Direction is the direction we move a tag along the ordered image list.
type direction int

const (
	towardsYoungest direction = iota
	towardsOldest
)

// traverse traverses the image list from the image identified by the 'tag' and
// on the direction specified. The callback function will be called for all the
// images (the starting image included) and it uses the boolean return value to
// indicate whether stop (true) or not (false).
func (i *imageList) traverse(tag string, d direction, f func(*google.ManifestInfo) (bool, error)) (bool, error) {
	m, ok := i.manifest(tag)
	if !ok {
		return false, fmt.Errorf("traverse %q: tag %q not found", i, tag)
	}
	for {
		stop, err := f(m)
		if err != nil {
			return false, fmt.Errorf("traverse %q: %s", i, err)
		}
		if stop {
			return true, nil
		}
		if len(m.Tags) == 0 {
			return false, fmt.Errorf("traverse %q: data inconsistency: manifest has no tag", i)
		}

		t := m.Tags[0]
		idx, ok := i.tagToIndex[t]
		if !ok {
			return false, fmt.Errorf("traverse %q: data inconsistency: %q not found", i, t)
		}
		switch d {
		case towardsOldest:
			if idx == len(i.byCreated)-1 {
				return false, nil // No more older image.
			}
			m = i.byCreated[idx+1]
		case towardsYoungest:
			if idx == 0 {
				return false, nil // No more younger image.
			}
			m = i.byCreated[idx-1]
		}
	}
}

// younger indicates whether the image identified by tagName1 is younger than
// the one identified by tagName2.
func (i *imageList) younger(tagName1, tagName2 string) (bool, error) {
	idx1, ok1 := i.tagToIndex[tagName1]
	if !ok1 {
		return false, fmt.Errorf("cannot find tag %q in images of %q", tagName1, i)
	}
	idx2, ok2 := i.tagToIndex[tagName2]
	if !ok2 {
		return false, fmt.Errorf("cannot find tag %q in images of %q", tagName2, i)
	}
	return idx1 < idx2, nil
}

// moveTag moves 'tag' to the images identified by 'target'.
// The function is not transaction safe so the caller MUST ensure 'target' is
// existing in the image list.
// It's OK that 'tag' is non-existing. In this case, it's equivalent to add a
// new tag to the 'target'.
func (i *imageList) moveTag(tag, target string) error {
	// Moving a tag equivalent to delete tag and then add the tag.
	if err := i.deleteTag(tag); err != nil {
		return fmt.Errorf("move tag: %s", err)
	}
	if err := i.addTag(tag, target); err != nil {
		return fmt.Errorf("move tag: %s", err)
	}
	return nil
}

// addTag adds a new tag to the image identified by the 'target' tag.
func (i *imageList) addTag(tag, target string) error {
	idx, ok := i.tagToIndex[target]
	if !ok {
		return fmt.Errorf("add tag to images %q: cannot find target tag %q", i, target)
	}
	i.byCreated[idx].Tags = append(i.byCreated[idx].Tags, tag)
	i.tagToIndex[tag] = idx
	return nil
}

// deleteTag deletes a tag from a manifest of the images.
// We cannot delete the only tag of a manifest.
// We don't return errors when try to delete a non-existing tag.
func (i *imageList) deleteTag(tag string) error {
	idx, ok := i.tagToIndex[tag]
	if !ok {
		log.Printf("skip deleting non-existing tag %q", tag)
		return nil
	}
	tags := i.byCreated[idx].Tags
	tagCount := len(tags)
	if tagCount <= 1 {
		return fmt.Errorf("delete tag of images %q: it is the only tag %q", i, tag)
	}
	i.byCreated[idx].Tags = removeFrom(tag, tags)
	delete(i.tagToIndex, tag)
	return nil
}

// removeFrom removes an string from a string slice.
func removeFrom(s string, slice []string) []string {
	l := len(slice)
	for i, e := range slice {
		if e == s {
			slice[i] = slice[len(slice)-1]
			return slice[:l-1]
		}
	}
	return slice
}
