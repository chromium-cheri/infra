package utils

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	swarming_api "go.chromium.org/luci/common/api/swarming/swarming/v1"
)

var deduplicateDimensionsCases = []struct {
	name string
	in   []*swarming_api.SwarmingRpcsStringPair
	out  []*swarming_api.SwarmingRpcsStringPair
}{
	{
		name: "empty",
		in:   []*swarming_api.SwarmingRpcsStringPair{},
		out:  nil,
	},
	{
		name: "singleton",
		in: []*swarming_api.SwarmingRpcsStringPair{
			{
				Key:   "a",
				Value: "b",
			},
		},
		out: []*swarming_api.SwarmingRpcsStringPair{
			{
				Key:   "a",
				Value: "b",
			},
		},
	},
	{
		name: "duplicate",
		in: []*swarming_api.SwarmingRpcsStringPair{
			{
				Key:   "a",
				Value: "b",
			},
			{
				Key:   "a",
				Value: "b",
			},
		},
		out: []*swarming_api.SwarmingRpcsStringPair{
			{
				Key:   "a",
				Value: "b",
			},
		},
	},
}

func TestDeduplicateDimensions(t *testing.T) {
	t.Parallel()
	for _, tt := range deduplicateDimensionsCases {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			actual := deduplicateDimensions(tt.in)
			diff := cmp.Diff(actual, tt.out)
			if diff != "" {
				t.Errorf("unexpected diff: %s", diff)
			}
		})
	}
}

var deduplicateTagsCases = []struct {
	name string
	in   []string
	out  []string
}{
	{
		name: "empty",
		in:   []string{},
		out:  nil,
	},
	{
		name: "singleton",
		in:   []string{"a:b"},
		out:  []string{"a:b"},
	},
	{
		name: "duplicate",
		in:   []string{"a:b", "a:b"},
		out:  []string{"a:b"},
	},
}

func TestDeduplicateTags(t *testing.T) {
	t.Parallel()
	for _, tt := range deduplicateTagsCases {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			actual := deduplicateTags(tt.in)
			diff := cmp.Diff(actual, tt.out)
			if diff != "" {
				t.Errorf("unexpected diff: %s", diff)
			}
		})
	}
}
