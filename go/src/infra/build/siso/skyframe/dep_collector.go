// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skyframe

type DepCollector struct {
	graph *CalculatingSkyGraph
	deps map[*SkyNode]struct{}
}

func (dc *DepCollector) collect() []*SkyNode {
	var deps []*SkyNode
	for dep, _ := range dc.deps {
		deps = append(deps, dep)
	}
	return deps
}
