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
	"strings"
	"time"

	"github.com/google/go-containerregistry/pkg/v1/google"
)

// AppConfig is the image config for a K8s application.
// AppConfig provides a series operation to the reserved tags on level of
// official images. In other words, after initialization, all non-official
// images will be hide from the view of an AppConfig. So moving a tag to one
// version away in the context of AppConfig actually means moving to the next
// official version.
type AppConfig struct {
	// officialTagRegex is a regex to check whether a tag is official or not.
	// '^' and '$' will be added to the regex automatically if the caller
	// doesn't specify it in order to match the official tag more strictly.
	officialTagRegex *regexp.Regexp
	// reservedTags is the list of reserved tags defined to the application.
	// The order of them matters that the tag being followed must be added
	// before all its follower, because we use the same order to check policies.
	// For example, tag 'prod' follows 'canary', so we must add 'canary' first
	// and then 'prod'.
	reservedTags []*ReservedTag
}

// NewAppConfig creates a new AppConfig.
func NewAppConfig(officialTagPattern string, tags ...ReservedTag) *AppConfig {
	if !strings.HasPrefix(officialTagPattern, "^") {
		officialTagPattern = fmt.Sprintf("^%s", officialTagPattern)
	}
	if !strings.HasSuffix(officialTagPattern, "$") {
		officialTagPattern = fmt.Sprintf("%s$", officialTagPattern)
	}
	// Add "latestOfficial" to the reserved tag list as it's a default tag. It
	// also must be the first one since it may be a dependency of other tags.
	// We change the tag type from value to pointer since we may change the tag
	// data.
	pt := make([]*ReservedTag, 0, len(tags)+1)
	for _, t := range append([]ReservedTag{latestOfficial}, tags...) {
		t := t
		pt = append(pt, &t)
	}
	return &AppConfig{
		officialTagRegex: regexp.MustCompile(officialTagPattern),
		reservedTags:     pt,
	}
}

// Apply applies the app config to the image list.
func (a *AppConfig) Apply(img *ImageList) error {
	log.Printf("%q: Applying config", img)

	a.initTagOldDigest(img)
	if err := a.ensureOnOfficial(img); err != nil {
		return fmt.Errorf("apply %q: %s", img, err)
	}
	if err := a.checkAndMoveTags(img); err != nil {
		return fmt.Errorf("apply %q: %s", img, err)
	}
	if err := img.UpdateRemoteTag(a.reservedTags); err != nil {
		return fmt.Errorf("apply %q: %s", img, err)
	}
	return nil

}

// initTagOldDigest initializes the reserved tags with the old digest before we
// make any changes so we can know if it is updated in later.
func (a *AppConfig) initTagOldDigest(img *ImageList) {
	for _, rt := range a.reservedTags {
		rt.OldDigest = img.TagToDigest[rt.Name]
	}
}

// ensureOnOfficial ensures all reserved tags are on an official image.
// If not, the tag will be moved to the oldest younger image.
// If the tag is not on any image yet (e.g. the first time we apply config to an
// image list) or the tag is "latest-official", it will be moved to the latest
// image as the initial position.
func (a *AppConfig) ensureOnOfficial(img *ImageList) error {
	for _, rt := range a.reservedTags {
		tn := rt.Name
		if _, ok := img.Manifest(tn); !ok || rt.IsLatestOfficial() {
			t, err := img.YoungestTag()
			if err != nil {
				return fmt.Errorf("ensure %q on official: %s", rt, err)
			}
			tn = t
		}
		ok, err := img.Traverse(tn, towardsOldest, func(m *google.ManifestInfo) (bool, error) {
			if t, ok := a.findOfficialTag(m); ok {
				if err := img.CommitTagLocally(rt, t); err != nil {
					return false, fmt.Errorf("ensure %q on official: %s", rt, err)
				}
				return true, nil
			}
			return false, nil
		})
		if err != nil {
			return fmt.Errorf("ensure %q on official: %s", rt, err)
		}
		if !ok {
			log.Printf("%q: No more official images available. Will remote %q", img, rt)
			if err := img.CommitTagLocally(rt, ""); err != nil {
				return fmt.Errorf("ensure %q on official: %s", rt, err)
			}
		}
	}
	return nil
}

// findOfficialTag find an official tag of given manifest if it has.
// There's no guarantee which one will be returned when the image has multiple
// tags matche the official tag pattern.
func (a *AppConfig) findOfficialTag(m *google.ManifestInfo) (string, bool) {
	for _, t := range m.Tags {
		if a.officialTagRegex.Match([]byte(t)) {
			return t, true
		}
	}
	return "", false
}

// checkAndMoveTags checks all reserved tags according to the defined polices
// and move/remove them if necessary.
func (a *AppConfig) checkAndMoveTags(img *ImageList) error {
	for _, rt := range a.reservedTags {
		log.Printf("%q: Checking tag %q", img, rt)
		if rt.IsRemoved() {
			log.Printf("%q: Skip %q due to no eligible images", img, rt)
			continue
		}
		if err := rt.applyPolicy(a, img); err != nil {
			return fmt.Errorf("apply policy to %q:%q: %s", rt, img, err)
		}
	}
	return nil
}

// MoveTag moves a tag to 'versionCount' of official images older/younger away
// on the specified direction.
func (a *AppConfig) MoveTag(img *ImageList, t *ReservedTag, versionCount int, d Direction) error {
	ok, err := img.Traverse(t.Name, d, func(m *google.ManifestInfo) (bool, error) {
		lastTag, ok := a.findOfficialTag(m)
		if !ok {
			return false, nil
		}
		versionCount--
		// The first element we traverse is the current image (instead of the
		// one next to it), so when we meet the target image, the 'versionCount'
		// is -1.
		if versionCount < 0 {
			if err := img.CommitTagLocally(t, lastTag); err != nil {
				return false, fmt.Errorf("move tag %q of %q: %s", t, img, err)
			}
			return true, nil
		}
		return false, nil
	})
	if err != nil {
		return fmt.Errorf("move tag %q of %q: %s", t, img, err)
	}
	if !ok {
		if err := img.CommitTagLocally(t, ""); err != nil {
			return fmt.Errorf("move tag %q of %q: %s", t, img, err)
		}
		return nil
	}
	return nil
}

// Distance returns the count of official images from one image specified to the
// other.
func (a *AppConfig) Distance(img *ImageList, tagName1, tagName2 string) (int, Direction, error) {
	younger, err := img.Younger(tagName1, tagName2)
	if err != nil {
		return 0, towardsOldest, fmt.Errorf("distance %q (%s<->%s): %s", img, tagName1, tagName2, err)
	}
	direction := towardsYoungest
	if younger {
		direction = towardsOldest
	}

	distance := 0
	ok, err := img.Traverse(tagName1, direction, func(m *google.ManifestInfo) (bool, error) {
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
		return 0, towardsOldest, fmt.Errorf("distance %q (%s<->%s): %s", img, tagName1, tagName2, err)
	}
	if !ok {
		return 0, towardsOldest, fmt.Errorf("this shouldn't happen")
	}
	return distance, direction, nil
}

// ImageList represents the container images of the application we check.
// It provides conviences to access/operate images by the image tag.
type ImageList struct {
	// TagToDigest is a map from a tag name to the digest of the image tagged.
	TagToDigest map[string]string

	// remote is the remote image repo.
	remote ImageRepo
	// byCreated is a list of 'google.ManifestInfo' ordered by the created time.
	// Note: we cannot use updated time to order because tagging/untagging
	// changes the updated time.
	byCreated []*google.ManifestInfo
	// tagToIndex is a map from a tag to the index of the ManifestInfo in the
	// list of 'byCreated'. It helps us to find the neighbour manifests quickly
	// by tag name.
	tagToIndex map[string]int
}

// NewImageList creates a new ImageList instance from a google.Tags object.
func NewImageList(repo ImageRepo) (*ImageList, error) {
	// google.Tags.Manifests is a map from container image digest to image data.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	t, err := repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("new image collection for %q: %s", repo, err)
	}

	q := make([]*google.ManifestInfo, 0, len(t.Manifests))
	for digest := range t.Manifests {
		m := t.Manifests[digest]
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
	for digest, m := range t.Manifests {
		for _, t := range m.Tags {
			td[t] = digest
		}
	}
	return &ImageList{
		remote:      repo,
		byCreated:   q,
		tagToIndex:  ti,
		TagToDigest: td,
	}, nil
}

// MustNewImageList is the must function of NewImageList.
func MustNewImageList(repo ImageRepo) *ImageList {
	images, err := NewImageList(repo)
	if err != nil {
		log.Fatalf("MustNewImageList(%q): %s", repo, err)
	}
	return images
}

func (i *ImageList) String() string {
	return i.remote.String()
}

// Manifest gets the manifest info of a given tag name.
func (i *ImageList) Manifest(tagName string) (*google.ManifestInfo, bool) {
	idx, ok := i.tagToIndex[tagName]
	if !ok {
		return nil, ok
	}
	return i.byCreated[idx], true
}

// YoungestTag returns a tag of the youngest image.
// It doesn't matter to return which tag when the image has multiple tags since
// any of them can identify the image.
func (i *ImageList) YoungestTag() (string, error) {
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
type Direction int

const (
	towardsYoungest Direction = iota
	towardsOldest
)

// Traverse traverses the image list from the image identified by the 'tag' and
// on the direction specified. The callback function will be called for all the
// images (the starting image included) and it uses the boolean return value to
// indicate whether stop (true) or not (false).
func (i *ImageList) Traverse(tag string, d Direction, f func(*google.ManifestInfo) (bool, error)) (bool, error) {
	m, ok := i.Manifest(tag)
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
func (i *ImageList) Younger(tagName1, tagName2 string) (bool, error) {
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

// CommitTagLocally updates the tag on local.
func (i *ImageList) CommitTagLocally(t *ReservedTag, target string) error {
	t.Target = target
	if t.IsRemoved() {
		if err := i.deleteTag(t.Name); err != nil {
			return fmt.Errorf("commit locally %q: %s", t, err)
		}
		return nil
	}
	if err := i.MoveTag(t.Name, target); err != nil {
		return fmt.Errorf("commit locally %q: %s", t, err)
	}
	log.Printf("%q: Commit locally: %q->%q", i, t, target)
	return nil
}

// UpdateRemoteTag updates the tag on the remote.
func (i *ImageList) UpdateRemoteTag(tags []*ReservedTag) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, t := range tags {
		if !t.IsClean(i) {
			log.Printf("%q: Skip updating %q:%q (no changes)", i, t, t.Target)
			continue
		}
		if t.IsRemoved() {
			if err := i.untagRemote(ctx, t.String()); err != nil {
				return fmt.Errorf("update remote tag %q: %s", t, err)
			}
			log.Printf("%q: remote untagged %q", i, t)
		} else {
			if err := i.tagRemote(ctx, t.String(), t.Target); err != nil {
				return fmt.Errorf("update remote tag %q: %s", t, err)
			}
			log.Printf("%q: Remote tagged %q->%q", i, t, t.Target)
		}
	}
	return nil
}

// MoveTag moves 'tag' to the images identified by 'target'.
// The function is not transaction safe so the caller MUST ensure 'target' is
// existing in the image list.
// It's OK that 'tag' is non-existing. In this case, it's equivalent to add a
// new tag to the 'target'.
func (i *ImageList) MoveTag(tag, target string) error {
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
func (i *ImageList) addTag(tag, target string) error {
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
func (i *ImageList) deleteTag(tag string) error {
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

// tagRemote tags the image on the remote image repo.
func (i *ImageList) tagRemote(ctx context.Context, newTag, existingTag string) error {
	if err := i.remote.Tag(ctx, newTag, existingTag); err != nil {
		return fmt.Errorf("tag %q (%q, %q): %s", i, newTag, existingTag, err)
	}
	return nil
}

// untagRemote untags the image on the remote image repo.
func (i *ImageList) untagRemote(ctx context.Context, tag string) error {
	if err := i.remote.Untag(ctx, tag); err != nil {
		return fmt.Errorf("untag %q (%q): %s", i, tag, err)
	}
	return nil
}
