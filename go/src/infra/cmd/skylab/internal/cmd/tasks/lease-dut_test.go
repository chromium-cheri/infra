package tasks

import (
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
)

var testDimsVarData = []struct {
	in  string
	out map[string]string
}{
	{
		"a=b",
		map[string]string{
			"a": "b",
		},
	},
	{
		"",
		map[string]string{},
	},
}

func TestDimsVar(t *testing.T) {
	t.Parallel()
	for _, tt := range testDimsVarData {
		tt := tt
		t.Run(fmt.Sprintf("(%s)", tt.in), func(t *testing.T) {
			t.Parallel()
			c := &leaseDutRun{}
			err := dimsVar{data: c}.Set(tt.in)
			if err != nil {
				t.Errorf("unexpected error: %s", err)
			}
			actual := c.dims
			diff := cmp.Diff(tt.out, actual)
			if diff != "" {
				msg := fmt.Sprintf("unexpected diff (%s)", diff)
				t.Errorf(msg)
			}
		})
	}
}

var testStrictlySplitNData = []struct {
	name string
	s    string
	sep  string
	n    int
	out  []string
}{
	{
		"empty with len 1 output",
		"",
		",",
		1,
		[]string{""},
	},
	{
		"empty with len 0 output",
		"",
		",",
		0,
		[]string{},
	},
	{
		"empty with len 2 output",
		"",
		",",
		2,
		[]string{"", ""},
	},
	{
		"singleton with len 2 output",
		"a",
		",",
		2,
		[]string{"a", ""},
	},
}

func TestStrictlySplitN(t *testing.T) {
	t.Parallel()
	for _, tt := range testStrictlySplitNData {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			actual := strictlySplitN(tt.s, tt.sep, tt.n)
			diff := cmp.Diff(tt.out, actual)
			if diff != "" {
				msg := fmt.Sprintf("unexpected diff (%s)", diff)
				t.Errorf(msg)
			}
		})
	}
}
