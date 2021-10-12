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

	"github.com/google/go-containerregistry/pkg/v1/google"
)

// images represents the container images of the application we check.
// It provides some convenience to operate by the image tag.
type images struct {
	name       string
	byCreated  []*google.ManifestInfo
	tagToIndex map[string]int
}

// newImages creates a new 'images' instance from a google.Tags object.
func newImages(name string, t *google.Tags) *images {
	// google.Tags.Manifests is a map from container image digest to image data.
	// Here we use a list to sort all images by the created time (not uploaded
	// time since tagging is regarded as uploading). We also use another map to
	// index the images by their tags.
	q := make([]*google.ManifestInfo, 0, len(t.Manifests))
	for k := range t.Manifests {
		v := t.Manifests[k]
		q = append(q, &v)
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
	return &images{
		byCreated:  q,
		tagToIndex: ti,
	}
}

func (i *images) String() string {
	return i.name
}

// Get gets the manifest info of a given tag name.
func (i *images) Get(tagName string) (*google.ManifestInfo, bool) {
	idx, ok := i.tagToIndex[tagName]
	if !ok {
		return nil, ok
	}
	return i.byCreated[idx], true
}

// YoungestTag returns a tag of the youngest image.
// It doesn't matter to return which tag when the image has multiple tags since
// any of them can identify the image.
func (i *images) YoungestTag() (string, error) {
	if len(i.byCreated) == 0 {
		return "", fmt.Errorf("image list of %q is empty", i)
	}
	return i.byCreated[0].Tags[0], nil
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
func (i *images) Traverse(tag string, d Direction, f func(*google.ManifestInfo) (bool, error)) (bool, error) {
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
		if d == towardsOldest {
			if idx == len(i.byCreated)-1 {
				return false, nil // No more older image.
			}
			m = i.byCreated[idx+1]
			continue
		}
		if d == towardsYoungest {
			if idx == 0 {
				return false, nil // No more younger image.
			}
			m = i.byCreated[idx-1]
			continue
		}
	}
}

// Younger indicates whether the image identified by tagName1 is younger than
// the one identified by tagName2.
func (i *images) Younger(tagName1, tagName2 string) (bool, error) {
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
func (i *images) addTag(tag, target string) error {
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
func (i *images) deleteTag(tag string) error {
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
	// Remove the tag from the tag list of the manifest.
	for j, t := range tags {
		if t == tag {
			tags[j] = tags[tagCount-1]
			i.byCreated[idx].Tags = tags[:tagCount-1]
			break
		}
	}
	delete(i.tagToIndex, tag)
	return nil
}

// moveTag moves 'tag' to the images identified by 'target'.
// It's acceptable that 'tag' is non-existing. In this case, it's equivalent to
// add a new tag to the 'target'.
func (i *images) moveTag(tag, target string) error {
	// Moving a tag equivalent to delete tag and then add the tag.
	if err := i.deleteTag(tag); err != nil {
		return fmt.Errorf("move tag: %s", err)
	}
	if err := i.addTag(tag, target); err != nil {
		return fmt.Errorf("move tag: %s", err)
	}
	return nil
}

type orderedTagMap struct {
	m map[*reservedTag]string
	l []*reservedTag
}

func newOrderedTagMap() *orderedTagMap {
	return &orderedTagMap{
		m: map[*reservedTag]string{},
		l: []*reservedTag{},
	}
}

// Add adds a reserved tag object and the string value of the image tag it
// points to.
func (o *orderedTagMap) AddOrUpdate(t *reservedTag, s string) {
	if _, ok := o.m[t]; !ok {
		o.l = append(o.l, t)
	}
	o.m[t] = s
}

// Get gets the string value of the tag of the input reserved tag pointing to.
func (o *orderedTagMap) Get(t *reservedTag) (string, bool) {
	v, ok := o.m[t]
	return v, ok
}

// Iter returns the added reserved tag as a slice with the order they are added.
func (o *orderedTagMap) Iter() []*reservedTag {
	return o.l[:]
}

// AppConfig is the image config for a K8s application.
type AppConfig struct {
	// repository is the container repository hosting the application images.
	repository ImageRepo
	// officialTagRegex is a regex to check whether a tag is official or not. We
	// must specify the necessary '^' and '$' to match the whole tag.
	officialTagRegex *regexp.Regexp
	// reservedTags maintains the mapping from a reserved tag to the official tag
	// it pointing to, e.g. 'prod' -> '20211004T123456'.
	// There's a built-in reserved tag, i.e. 'latest-official', which will be
	// created automatically for all applications. It always points to the
	// youngest official image.
	reservedTags *orderedTagMap
	// images is the underlying images of the application.
	images *images
}

// NewAppConfig creates a new AppConfig.
// The order of reserved tags matters that the tag being depended on must be
// added before all its dependencies, because that's the same order we check
// policies. For example, tag 'prod' depends on 'canary', so must add 'canary'
// first and then 'prod'.
func NewAppConfig(ctx context.Context, repo ImageRepo, officialTagPattern string, reservedTags ...*reservedTag) (*AppConfig, error) {
	tags, err := repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("new AppConfig for %q: %s", repo, err)
	}

	r := newOrderedTagMap()
	// "latest-official" is a built-in and MUST be added first because other
	// tags may depend on it.
	r.AddOrUpdate(latestOfficial, "")
	for _, t := range reservedTags {
		r.AddOrUpdate(t, "")
	}

	regex, err := regexp.Compile(officialTagPattern)
	if err != nil {
		return nil, fmt.Errorf("new AppConfig for %q: %s", repo, err)
	}
	return &AppConfig{
		repository:       repo,
		officialTagRegex: regex,
		reservedTags:     r,
		images:           newImages(repo.String(), tags),
	}, nil
}

// Apply applies the config.
func (a *AppConfig) Apply(ctx context.Context) error {
	log.Printf("%q: Applying config", a)

	// move the reservedTags to official images first
	if err := a.ensureOnOfficial(); err != nil {
		return fmt.Errorf("apply %q: %s", a, err)
	}
	// check the policies
	if err := a.checkAndMove(); err != nil {
		return fmt.Errorf("apply %q: %s", a, err)
	}
	// finally push the tag back
	if err := a.updateRemoteTag(ctx); err != nil {
		return fmt.Errorf("apply %q: %s", a, err)
	}
	return nil
}

func (a *AppConfig) String() string {
	return a.repository.String()
}

// ensureOnOfficial ensures all reserved tags are on an official image.
// If not, the tag will be moved to the oldest younger image.
func (a *AppConfig) ensureOnOfficial() error {
	for _, rt := range a.reservedTags.Iter() {
		tn := rt.name
		if _, ok := a.images.Get(tn); !ok || rt == latestOfficial {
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
func (a *AppConfig) checkAndMove() error {
	for _, rt := range a.reservedTags.Iter() {
		log.Printf("%q: Check and apply policies for of %q", a, rt)
		v, ok := a.reservedTags.Get(rt)
		if !ok {
			log.Printf("%q: data inconsistency: %q has not tag pointing to", a, rt)
		}
		if v == "" {
			log.Printf("%q: Skip %q due to no eligible images", a, rt)
			continue
		}
		for _, p := range rt.policies {
			if err := p(a, rt); err != nil {
				return fmt.Errorf("apply tag policy %q of %q: %s", rt, a, err)
			}
		}
	}
	return nil
}

// MoveTag moves a tag to 'versionCount' of official images older/younger away.
func (a *AppConfig) MoveTag(t *reservedTag, versionCount int, d Direction) error {
	ok, err := a.images.Traverse(t.name, d, func(m *google.ManifestInfo) (bool, error) {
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
	if _, ok := a.reservedTags.Get(t); !ok {
		return fmt.Errorf("non-existing tag %q", t.name)
	}
	a.reservedTags.AddOrUpdate(t, target)
	if target == "" {
		if err := a.images.deleteTag(t.name); err != nil {
			return fmt.Errorf("commit locally %q: %s", t, err)
		}
		return nil
	}
	if err := a.images.moveTag(t.name, target); err != nil {
		return fmt.Errorf("commit locally %q: %s", t, err)
	}
	log.Printf("%q: commit locally: %q->%q", a, t, target)
	return nil
}

func (a *AppConfig) updateRemoteTag(ctx context.Context) error {
	//TODO(guocb) add dirty check before update.
	for _, rt := range a.reservedTags.Iter() {
		target, ok := a.reservedTags.Get(rt)
		if !ok {
			log.Printf("%q: data inconsistency: %q has not tag pointing to", a, rt)
		}
		if target == "" {
			if err := a.repository.UntagRemote(ctx, rt.String()); err != nil {
				return fmt.Errorf("remote remote tag %q: %s", rt, err)
			}
			log.Printf("%q: remote untagged %q", a, rt)
		} else {
			if err := a.repository.TagRemote(ctx, rt.String(), target); err != nil {
				return fmt.Errorf("update remote tag: %s", err)
			}
			log.Printf("%q: remote tagged %q->%q", a, rt, target)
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
