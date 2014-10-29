// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gcps

type Partitioner interface {
	GetTopic() Topic
}

// Partitioner implementation that directly returns a partition name.
type NamedPartitioner string

// Implements Partitioner.
func (np NamedPartitioner) GetTopic() Topic {
	return Topic(np)
}
