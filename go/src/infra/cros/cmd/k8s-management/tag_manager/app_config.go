// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"sort"
	"time"

	"github.com/google/go-containerregistry/pkg/v1/google"
)

// AppConfig is the image config for a K8s application.
// AppConfig provides a series operation to the reserved tags on level of
// official images. In other words, after initialization, all non-official images
// will be hide from the view of an AppConfig. So moving a tag to one version
// away in the context of AppConfig actually means moving to the next official
// version. (All low level operations are done by the field of 'images'.)
type AppConfig struct {
	// repository is the container repository hosting the application images.
	repository ImageRepo
	// officialTagRegex is a regex to check whether a tag is official or not. We
	// must specify the necessary '^' and '$' to match the whole tag.
	officialTagRegex *regexp.Regexp
	// images provide the low level operations on the images of the application.
	images *imageCollection
}

// NewAppConfig creates a new AppConfig.
func NewAppConfig(repo ImageRepo, officialTagPattern string) (*AppConfig, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tags, err := repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("new AppConfig for %q: %s", repo, err)
	}

	regex, err := regexp.Compile(officialTagPattern)
	if err != nil {
		return nil, fmt.Errorf("new AppConfig for %q: %s", repo, err)
	}
	return &AppConfig{
		repository:       repo,
		officialTagRegex: regex,
		images:           newImageCollection(repo.String(), tags),
	}, nil
}

// MustNewAppConfig is the must function of NewAppConfig.
func MustNewAppConfig(repo ImageRepo, officialTagPattern string) *AppConfig {
	cfg, err := NewAppConfig(repo, officialTagPattern)
	if err != nil {
		log.Fatalf("mustNewAppConfig(%v, %q): %s", repo, officialTagPattern, err)
	}
	return cfg
}

// Apply applies the config.
// If succeeded, Apply returns a list of reserved tags which has the updated
// target tag.
func (a *AppConfig) Apply(tags ...reservedTag) ([]*reservedTag, error) {
	// Convert the data type of input reserved tags slice from a struct to a
	// pointer so that the sub functions can mutate them..
	// Add "latestOfficial" to the list as it's a default tag. It also must be
	// the first one since it may be a dependency of other tags.
	pTags := make([]*reservedTag, 0, len(tags)+1)
	latestOfficial := latestOfficial
	pTags = append(pTags, &latestOfficial)
	for _, t := range tags {
		t := t
		pTags = append(pTags, &t)
	}
	log.Printf("%q: Applying config with tags %v", a, pTags)

	a.setOldDigest(pTags...)
	if err := a.ensureOnOfficial(pTags...); err != nil {
		return nil, fmt.Errorf("apply %q: %s", a, err)
	}
	if err := a.checkAndMove(pTags...); err != nil {
		return nil, fmt.Errorf("apply %q: %s", a, err)
	}
	if err := a.updateRemoteTag(pTags...); err != nil {
		return nil, fmt.Errorf("apply %q: %s", a, err)
	}
	return pTags, nil
}

func (a *AppConfig) String() string {
	return a.repository.String()
}

func (a *AppConfig) setOldDigest(tags ...*reservedTag) {
	for _, rt := range tags {
		rt.OldDigest = a.images.TagToDigest[rt.Name]
	}
}

// ensureOnOfficial ensures all reserved tags are on an official image.
// If not, the tag will be moved to the oldest younger image.
func (a *AppConfig) ensureOnOfficial(tags ...*reservedTag) error {
	for _, rt := range tags {
		tn := rt.Name
		if _, ok := a.images.Get(tn); !ok || rt.Name == latestOfficial.Name {
			t, err := a.images.YoungestTag()
			if err != nil {
				return fmt.Errorf("ensure %q on official: %s", rt, err)
			}
			tn = t
		}
		ok, err := a.images.Traverse(tn, towardsOldest, func(m *google.ManifestInfo) (bool, error) {
			if t, ok := a.findOfficialTag(m); ok {
				if err := a.commitTagLocally(rt, t); err != nil {
					return false, fmt.Errorf("ensure %q on official: %s", rt, err)
				}
				return true, nil
			}
			return false, nil
		})
		if err != nil {
			return fmt.Errorf("ensure %q on an official image: %s", rt, err)
		}
		if !ok {
			log.Printf("%q: No more official images available. Will remote %q", a, rt)
			if err := a.commitTagLocally(rt, ""); err != nil {
				return fmt.Errorf("ensure %q on official: %s", rt, err)
			}
		}
	}
	return nil
}

// findOfficialTag find an official tag of given manifest if it has.
// There's no guarantee which one will be returned when the image has multiple
// tags can be regarded as official.
func (a *AppConfig) findOfficialTag(m *google.ManifestInfo) (string, bool) {
	for _, t := range m.Tags {
		if a.officialTagRegex.Match([]byte(t)) {
			return t, true
		}
	}
	return "", false
}

// checkAndMove fixes all reservedTags according to their predefined policies.
func (a *AppConfig) checkAndMove(tags ...*reservedTag) error {
	for _, rt := range tags {
		log.Printf("%q: Check and apply policies for of %q", a, rt)
		if rt.Target == "" {
			log.Printf("%q: Skip %q due to no eligible images", a, rt)
			continue
		}
		for _, p := range rt.Policies {
			if err := p(a, rt); err != nil {
				return fmt.Errorf("apply tag policy %q of %q: %s", rt, a, err)
			}
		}
	}
	return nil
}

// MoveTag moves a tag to 'versionCount' of official images older/younger away.
func (a *AppConfig) MoveTag(t *reservedTag, versionCount int, d Direction) error {
	ok, err := a.images.Traverse(t.Name, d, func(m *google.ManifestInfo) (bool, error) {
		lastTag, ok := a.findOfficialTag(m)
		if ok {
			versionCount--
		}
		// The first element we traverse is the current image (instead of the
		// one next to it), so when we meet the target image, the 'versionCount'
		// is -1.
		if versionCount < 0 {
			if err := a.commitTagLocally(t, lastTag); err != nil {
				return false, fmt.Errorf("move tag %q of %q: %s", t, a, err)
			}
			return true, nil
		}
		return false, nil
	})
	if err != nil {
		return fmt.Errorf("move tag %q of %q: %s", t, a, err)
	}
	if !ok {
		if err := a.commitTagLocally(t, ""); err != nil {
			return fmt.Errorf("move tag %q of %q: %s", t, a, err)
		}
		return nil
	}
	return nil
}

func (a *AppConfig) commitTagLocally(t *reservedTag, target string) error {
	t.Target = target
	if target == "" {
		if err := a.images.DeleteTag(t.Name); err != nil {
			return fmt.Errorf("commit locally %q: %s", t, err)
		}
		return nil
	}
	if err := a.images.MoveTag(t.Name, target); err != nil {
		return fmt.Errorf("commit locally %q: %s", t, err)
	}
	log.Printf("%q: Commit locally: %q->%q", a, t, target)
	return nil
}

func (a *AppConfig) updateRemoteTag(tags ...*reservedTag) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, rt := range tags {
		if rt.OldDigest == a.images.TagToDigest[rt.Target] {
			log.Printf("%q: Skip updating %q:%q (no changes)", a, rt, rt.Target)
			continue
		}
		if rt.Target == "" {
			if err := a.repository.UntagRemote(ctx, rt.String()); err != nil {
				return fmt.Errorf("remote remote tag %q: %s", rt, err)
			}
			log.Printf("%q: remote untagged %q", a, rt)
		} else {
			if err := a.repository.TagRemote(ctx, rt.String(), rt.Target); err != nil {
				return fmt.Errorf("update remote tag: %s", err)
			}
			log.Printf("%q: Remote tagged %q->%q", a, rt, rt.Target)
		}
	}
	return nil
}

// Distance returns how many official images to cross from one image specified
// to the other.
func (a *AppConfig) Distance(tagName1, tagName2 string) (int, Direction, error) {
	younger, err := a.images.Younger(tagName1, tagName2)
	if err != nil {
		return 0, towardsOldest, fmt.Errorf("distance %q (%s<->%s): %s", a, tagName1, tagName2, err)
	}
	var direction Direction
	if younger {
		direction = towardsOldest
	} else {
		direction = towardsYoungest
	}

	distance := 0
	ok, err := a.images.Traverse(tagName1, direction, func(m *google.ManifestInfo) (bool, error) {
		for _, t := range m.Tags {
			if t == tagName2 {
				return true, nil
			}
		}
		if _, ok := a.findOfficialTag(m); ok {
			distance++
		}
		return false, nil
	})
	if err != nil {
		return 0, towardsOldest, fmt.Errorf("distance %q (%s<->%s): %s", a, tagName1, tagName2, err)
	}
	if !ok {
		return 0, towardsOldest, fmt.Errorf("this shouldn't happen")
	}
	return distance, direction, nil
}

// imageCollection represents the container images of the application we check.
// It provides some convenience to operate by the image tag.
type imageCollection struct {
	// TagToDigest is a map from a tag name to the digest of the image tagged.
	TagToDigest map[string]string

	name string
	// byCreated is a list of 'google.ManifestInfo' ordered by the created time.
	// We cannot use updated time to order because tagging changes the updated
	// time.
	byCreated []*google.ManifestInfo
	// tagToIndex is a map from a tag to the index of the ManifestInfo in the
	// list of 'byCreated'. It helps us to find the neighbour manifests quickly.
	tagToIndex map[string]int
}

// newImageCollection creates a new imageCollection instance from a google.Tags
// object.
func newImageCollection(name string, t *google.Tags) *imageCollection {
	// google.Tags.Manifests is a map from container image digest to image data.
	// Here we use a list to sort all images by the created time (not uploaded
	// time since tagging is regarded as uploading). We also use another map to
	// index the images by their tags.
	q := make([]*google.ManifestInfo, 0, len(t.Manifests))
	for digest := range t.Manifests {
		m := t.Manifests[digest]
		q = append(q, &m)

	}
	td := map[string]string{}
	for digest, m := range t.Manifests {
		for _, t := range m.Tags {
			td[t] = digest
		}
	}
	// Using heap sort may be better since we usually only need to check the top
	// N images. But we don't have too much data (e.g. ~1K images for drone),
	// using basic sort method is easier to understand.
	sort.Slice(q, func(i, j int) bool { return q[i].Created.After(q[j].Created) })

	ti := map[string]int{}
	for i, mi := range q {
		for _, t := range mi.Tags {
			ti[t] = i
		}
	}
	return &imageCollection{
		byCreated:   q,
		tagToIndex:  ti,
		TagToDigest: td,
	}
}

func (i *imageCollection) String() string {
	return i.name
}

// Get gets the manifest info of a given tag name.
func (i *imageCollection) Get(tagName string) (*google.ManifestInfo, bool) {
	idx, ok := i.tagToIndex[tagName]
	if !ok {
		return nil, ok
	}
	return i.byCreated[idx], true
}

// YoungestTag returns a tag of the youngest image.
// It doesn't matter to return which tag when the image has multiple tags since
// any of them can identify the image.
func (i *imageCollection) YoungestTag() (string, error) {
	if len(i.byCreated) == 0 {
		return "", fmt.Errorf("image list of %q is empty", i)
	}
	for _, t := range i.byCreated {
		if len(t.Tags) > 0 {
			return t.Tags[0], nil
		}
	}
	return "", fmt.Errorf("image list of %q has none tags", i)
}

// Direction is the direction we move a tag along the ordered image list.
type Direction int

const (
	towardsYoungest Direction = iota
	towardsOldest
)

// Traverse traverses the images from the image identified by the 'tag' and
// on the direction. The callback function will be called for all the images
// (the starting image included) and it uses the boolean return value to
// indicate whether stop or not.
func (i *imageCollection) Traverse(tag string, d Direction, f func(*google.ManifestInfo) (bool, error)) (bool, error) {
	m, ok := i.Get(tag)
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

// Younger indicates whether the image identified by tagName1 is younger than
// the one identified by tagName2.
func (i *imageCollection) Younger(tagName1, tagName2 string) (bool, error) {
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

// addTag adds a new tag to the image identified by the 'target' tag.
func (i *imageCollection) addTag(tag, target string) error {
	idx, ok := i.tagToIndex[target]
	if !ok {
		return fmt.Errorf("add tag to images %q: cannot find target tag %q", i, target)
	}
	i.byCreated[idx].Tags = append(i.byCreated[idx].Tags, tag)
	i.tagToIndex[tag] = idx
	return nil
}

// DeleteTag deletes a tag from a manifest of the images.
// We cannot delete the only tag of a manifest.
// We don't return errors when try to delete a non-existing tag.
func (i *imageCollection) DeleteTag(tag string) error {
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

// MoveTag moves 'tag' to the images identified by 'target'.
// The function is not transaction safe that the caller must ensure 'target' is
// existing in the image list.
// It's OK that 'tag' is non-existing. In this case, it's equivalent to add a
// new tag to the 'target'.
func (i *imageCollection) MoveTag(tag, target string) error {
	// Moving a tag equivalent to delete tag and then add the tag.
	if err := i.DeleteTag(tag); err != nil {
		return fmt.Errorf("move tag: %s", err)
	}
	if err := i.addTag(tag, target); err != nil {
		return fmt.Errorf("move tag: %s", err)
	}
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
