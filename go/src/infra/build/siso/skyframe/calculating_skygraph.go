// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skyframe

type CalculatingSkyGraph struct {
	graph *SkyGraph
}

func (g *SkyGraph) Calculating() *CalculatingSkyGraph {
	g.modeMutex.Lock()
	return &CalculatingSkyGraph{graph: g}
}

func (g *CalculatingSkyGraph) Unlock() {
	g.graph.modeMutex.Unlock()
}

// This allows you to call execute on both a DepCollector and a CalculatingSkyGraph
type GraphLike interface {
	depCollector() *DepCollector
}

func (g *CalculatingSkyGraph) depCollector() *DepCollector {
	return &DepCollector{graph: g}
}

func (dc *DepCollector) depCollector() *DepCollector {
	return dc
}
