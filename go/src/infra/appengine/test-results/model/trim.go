package model

import (
	"errors"
	"strings"
)

const (
	ResultsSize                    = 500
	ResultsSmallSize               = 100
	RuntimeThresholdNormal float64 = 3
	RuntimeThresholdDebug  float64 = 9
)

func isDebugBuilder(builder string) bool {
	for _, s := range []string{"debug", "dbg"} {
		if strings.Contains(strings.ToLower(builder), s) {
			return true
		}
	}
	return false
}

func (ar *AggregateResult) Trim(size int) error {
	t := RuntimeThresholdNormal
	if isDebugBuilder(ar.Builder) {
		t = RuntimeThresholdDebug
	}

	return ar.Tests.trim(size, t)
}

func (at AggregateTest) trim(size int, threshold float64) error {
	for k, v := range at {
		if leaf, ok := v.(*AggregateTestLeaf); ok {
			leaf.trim(size)
			if leaf.shouldDelete(threshold) {
				delete(at, k)
			}
			continue
		}

		child, ok := v.(AggregateTest)
		if !ok {
			return errors.New("expected AggregateResult")
		}
		if err := child.trim(size, threshold); err != nil {
			return err
		}
		if len(child) == 0 {
			delete(at, k)
		}
	}
	return nil
}

func (leaf *AggregateTestLeaf) trim(size int) {
	n := 0

	for i, r := range leaf.Results {
		leaf.Results[i].Count = min(r.Count, size)
		n += r.Count
		if n >= size {
			leaf.Results = leaf.Results[:i+1]
			break
		}
	}

	n = 0

	for i, r := range leaf.Runtimes {
		leaf.Runtimes[i].Count = min(r.Count, size)
		n += r.Count
		if n >= size {
			leaf.Runtimes = leaf.Runtimes[:i+1]
			break
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (leaf *AggregateTestLeaf) shouldDelete(threshold float64) bool {
	if len(leaf.Expected) == 1 && leaf.Expected[0] != "PASS" {
		return false
	}
	if leaf.Bugs != nil {
		return false
	}

	deletableTypes := map[string]bool{"P": true, "N": true, "Y": true}

	for _, r := range leaf.Results {
		if !deletableTypes[r.Type] {
			return false
		}
	}

	for _, r := range leaf.Runtimes {
		if r.Runtime >= threshold {
			return false
		}
	}

	return true
}
