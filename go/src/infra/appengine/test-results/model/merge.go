package model

import "errors"

var (
	ErrBuildNumberConflict = errors.New("build number conflict")
	ErrBuilderConflict     = errors.New("builder name conflict")
)

// Merge merges x into ar. After merging, ar's fields may reference the same
// objects referenced by x.
func (ar *AggregateResult) Merge(x *AggregateResult) error {
	if ar == nil {
		return errors.New("nil *AggregateResult")
	}

	if ar.Builder != x.Builder {
		return ErrBuilderConflict
	}

	if ar.BuilderInfo == nil {
		ar.BuilderInfo = &BuilderInfo{}
	}
	return ar.BuilderInfo.Merge(x.BuilderInfo)
}

// Merge merges x into info. After merging, info's fields may reference the same
// objects referenced by x.
func (info *BuilderInfo) Merge(x *BuilderInfo) error {
	if info == nil {
		return errors.New("nil *BuilderInfo")
	}

	if len(info.BuildNumbers) > 0 && len(x.BuildNumbers) > 0 {
		if info.BuildNumbers[0] == x.BuildNumbers[0] {
			return ErrBuildNumberConflict
		}
	}

	info.SecondsEpoch = append(x.SecondsEpoch, info.SecondsEpoch...)
	info.BlinkRevs = append(x.BlinkRevs, info.BlinkRevs...)
	info.BuildNumbers = append(x.BuildNumbers, info.BuildNumbers...)
	info.ChromeRevs = append(x.ChromeRevs, info.ChromeRevs...)

	for k, v := range x.FailuresByType {
		if info.FailuresByType == nil {
			info.FailuresByType = make(map[string][]int)
		}
		info.FailuresByType[k] = append(v, info.FailuresByType[k]...)
	}

	if info.Tests == nil {
		info.Tests = AggregateTest{}
	}

	info.Tests.WalkLeaves(func(_ string, leaf *AggregateTestLeaf) {
		leaf.Expected = nil
		leaf.Bugs = nil
	})

	return info.Tests.Merge(x.Tests)
}

// Merge merges x into at. After merging, at's fields may reference the same
// objects referenced by x.
func (at *AggregateTest) Merge(x AggregateTest) error {
	if at == nil {
		return errors.New("nil *AggregateTest")
	}

	// Shallow copy but OK. We take care to not modify xcopy
	// values; instead always create new objects
	// and assign to xcopy[key].
	xcopy := make(AggregateTest, len(x))
	for k, v := range x {
		xcopy[k] = v
	}

	for k, v := range *at {
		if _, ok := xcopy[k]; !ok {
			switch v.(type) {
			case *AggregateTestLeaf:
				l := &AggregateTestLeaf{}
				l.defaultFields()
				xcopy[k] = l
			case AggregateTest:
				xcopy[k] = AggregateTest{}
			}
		}
	}

	for k, v := range xcopy {
		// Key does not exist: assign entire subtree.
		if _, ok := (*at)[k]; !ok {
			if *at == nil {
				*at = AggregateTest{}
			}
			(*at)[k] = v
			continue
		}

		// Leaf node.
		if len((*at)[k].Children()) == 0 {
			leaf1, ok := (*at)[k].(*AggregateTestLeaf)
			if !ok {
				return errors.New("expected type *AggregateTestLeaf")
			}
			leaf2, ok := v.(*AggregateTestLeaf)
			if !ok {
				return errors.New("expected type *AggregateTestLeaf")
			}
			if err := leaf1.Merge(leaf2); err != nil {
				return err
			}
			continue
		}

		// Not leaf node: merge subtree recursively.
		at1, ok := (*at)[k].(AggregateTest)
		if !ok {
			return errors.New("expected type AggregateTest")
		}
		at2, ok := v.(AggregateTest)
		if !ok {
			return errors.New("expected type AggregateTest")
		}
		if err := at1.Merge(at2); err != nil {
			return err
		}
	}

	return nil
}

// Merge merges x into leaf. After merging, leaf's fields may reference the same
// objects referenced by x.
func (leaf *AggregateTestLeaf) Merge(x *AggregateTestLeaf) error {
	if leaf == nil {
		return errors.New("nil *AggregateTestLeaf")
	}

	// Bugs and Expected should come from from x only.
	leaf.Bugs = x.Bugs
	if len(x.Expected) == 1 && x.Expected[0] != "PASS" {
		leaf.Expected = x.Expected
	}

	for _, r := range x.Results {
		if len(leaf.Results) > 0 && r.Type == leaf.Results[0].Type {
			leaf.Results[0].Count += r.Count
		} else {
			leaf.Results = append([]ResultSummary{r}, leaf.Results...)
		}
	}

	for _, r := range x.Runtimes {
		if len(leaf.Runtimes) > 0 && r.Runtime == leaf.Runtimes[0].Runtime {
			leaf.Runtimes[0].Count += r.Count
		} else {
			leaf.Runtimes = append([]RuntimeSummary{r}, leaf.Runtimes...)
		}
	}

	return nil
}
