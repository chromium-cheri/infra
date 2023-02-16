package main

import (
	// "fmt"
	. "github.com/smartystreets/goconvey/convey"
	"testing"
)

func TestCustomGraph(t *testing.T) {
	t.Parallel()

	Convey("Graph tests", t, func() {
		graphData := &GraphData{make(map[string][]string), make(map[string]float64)}
		g := ConstructGraph(graphData)
		So(g.String(), ShouldEqual, "")
	})
}
