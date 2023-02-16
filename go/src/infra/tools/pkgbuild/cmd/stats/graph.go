// Package contain simple custom graph implementation.
// Limited or no error handling on internal use case.
package main

import (
	"fmt"
	"math"
	"strings"
)

type Node struct {
	PkgName      string
	BuildTime    float64
	Dependencies []*Node
}

func (n *Node) stringNode(depth int, sb *strings.Builder) {
	sb.Write([]byte(
		fmt.Sprintf("%v%v (%v)\n",
			strings.Repeat("\t", depth), n.PkgName, n.BuildTime),
	))
	for _, dep := range n.Dependencies {
		dep.stringNode(depth+1, sb)
	}
}

func (n *Node) String() string {
	var sb strings.Builder
	n.stringNode(0, &sb)
	return sb.String()
}

type Graph struct {
	Nodes map[string]*Node
}

func (g *Graph) String() string {
	var sb strings.Builder
	for _, node := range g.Nodes {
		sb.Write([]byte(fmt.Sprintf("%v\n", node.String())))
	}
	return sb.String()
}

func (g *Graph) AddNode(name string, node *Node) {
	g.Nodes[name] = node
}

func (g *Graph) RemoveNode(name string) {
	delete(g.Nodes, name)
}

func (g *Graph) GetNode(name string) *Node {
	return g.Nodes[name]
}

type GraphData struct {
	// Maps package name to a string array of dependency names
	Derivations map[string][]string
	// Maps package name to package's build time (seconds)
	Times map[string]float64
}

func ConstructGraph(gd *GraphData) *Graph {
	nodes := make(map[string]*Node)

	for pkgName, buildTime := range gd.Times {
		nodes[pkgName] = &Node{
			pkgName, buildTime, make([]*Node, 0),
		}
	}

	// Connect all the package dependencies. If a package is in the package
	// times list but not derivations, we add the package and assume a default
	// 1 second build time.
	for pkgName, dependencies := range gd.Derivations {
		_, exist := nodes[pkgName]
		if !exist {
			nodes[pkgName] = &Node{pkgName, 1, make([]*Node, 0)}
		}
		for _, depName := range dependencies {
			nodes[pkgName].Dependencies = append(nodes[pkgName].Dependencies, nodes[depName])
		}
	}

	return &Graph{nodes}
}

// This topological sort is open to a stackoverflow error as it uses a
// recursive DFS to sort. This is okay for the given use case.
func (g *Graph) TopologicalSort() []string {
	topSorted := NewStack()
	visited := make(map[string]bool)
	for k := range g.Nodes {
		visited[k] = false
	}

	for pkg := range g.Nodes {
		if !visited[pkg] {
			g.doTopologicalSort(pkg, topSorted, visited)
		}
	}

	return topSorted.Reversed()
}

func (g *Graph) doTopologicalSort(pkgName string, stack *stack, visited map[string]bool) {
	visited[pkgName] = true
	for _, depPkg := range g.Nodes[pkgName].Dependencies {
		if !visited[depPkg.PkgName] {
			g.doTopologicalSort(depPkg.PkgName, stack, visited)
		}
	}

	stack.Push(pkgName)
}

type Longest struct {
	// Accumulated built time in seconds. Assumed won't break float64 limits.
	Distance float64
	// Previous package in path that depends on the current package and causes
	// it to produce the longest path.
	PrevPkg string
}

// Generate a map detailing the longest path and build time from a `startPkg`
// to all other reachable packages within the graph.
//
// Must be given a package that is dependent on all other packages.
func (g *Graph) GenLongests(startPkg string) map[string]*Longest {
	dist := make(map[string]*Longest)
	for pkgName := range g.Nodes {
		dist[pkgName] = &Longest{math.Inf(-1), "none"}
	}
	dist[startPkg].Distance = g.Nodes[startPkg].BuildTime

	topOrder := g.TopologicalSort()

	for _, pkgName := range topOrder {
		node := g.GetNode(pkgName)
		for _, depNode := range node.Dependencies {
			newDist := dist[pkgName].Distance + depNode.BuildTime
			if dist[depNode.PkgName].Distance < newDist {
				dist[depNode.PkgName].Distance = newDist
				dist[depNode.PkgName].PrevPkg = pkgName
			}
		}
	}

	return dist
}

// Find the route from `startPkg` to `endPkg` given a map of pkg names to the
// previous pkg (pkg after this pkg) that leads to the longest path to `endpkg`.
func FindRoute(startPkg string, endPkg string, paths map[string]*Longest) []string {
	route := []string{endPkg}

	currPkg := endPkg
	for ; paths[currPkg].PrevPkg != startPkg; currPkg = paths[currPkg].PrevPkg {
		route = append(route, paths[currPkg].PrevPkg)
	}
	route = append(route, startPkg)

	return route
}

type LongestPath struct {
	Path      []string
	TotalTime float64
}

// Find the single longest path from a package to
func (g *Graph) LongestPathFor(startPkg string) *LongestPath {
	endPkg := startPkg
	longest := math.Inf(-1)
	longestPaths := g.GenLongests(startPkg)

	for pkg, l := range longestPaths {
		if l.Distance > longest {
			endPkg = pkg
			longest = l.Distance
		}
	}
	return &LongestPath{FindRoute(startPkg, endPkg, longestPaths), longest}
}

func (g *Graph) LongestPathForAll() *LongestPath {
	// Add a virtual node to graph that depends on every single package
	// allowing us to find the longest path between Nodes
	var allNodes []*Node
	for _, node := range g.Nodes {
		allNodes = append(allNodes, node)
	}
	tempNode := &Node{"temp", 0, allNodes}
	g.AddNode("temp", tempNode)

	longestAll := g.LongestPathFor("temp")

	// Remove the virtual node from the longest path
	if longestAll.Path[len(longestAll.Path)-1] == "temp" {
		longestAll.Path = longestAll.Path[:len(longestAll.Path)-2]
	}
	g.RemoveNode("temp")

	return longestAll
}
