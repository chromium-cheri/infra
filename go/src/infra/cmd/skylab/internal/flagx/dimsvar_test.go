package flagx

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

var testDimsInitialMaps = [](func() map[string]string){
	// nil map
	(func() map[string]string { return nil }),
	// empty map
	(func() map[string]string { return map[string]string{} }),
}

func TestDimsVar(t *testing.T) {
	t.Parallel()
	for _, initMap := range testDimsInitialMaps {
		for _, tt := range testDimsVarData {
			tt := tt
			t.Run(fmt.Sprintf("(%s)", tt.in), func(t *testing.T) {
				t.Parallel()
				c := initMap()
				err := Dims(&c).Set(tt.in)
				if err != nil {
					t.Errorf("unexpected error: %s", err)
				}
				diff := cmp.Diff(tt.out, c)
				if diff != "" {
					msg := fmt.Sprintf("unexpected diff (%s)", diff)
					t.Errorf(msg)
				}
			})
		}
	}
}

var testSplitKeyValData = []struct {
	in  string
	key string
	val string
	err string
}{
	{
		"",
		"",
		"",
		`string () does not contain a key and value`,
	},
	{
		"a=",
		"a",
		"",
		"",
	},
	{
		"k=v",
		"k",
		"v",
		"",
	},
}

func TestSplitKeyVal(t *testing.T) {
	t.Parallel()
	for _, tt := range testSplitKeyValData {
		tt := tt
		t.Run(fmt.Sprintf("(%s)", tt.in), func(t *testing.T) {
			t.Parallel()
			expected := []string{tt.key, tt.val, tt.err}
			key, val, e := splitKeyVal(tt.in)
			actual := []string{key, val, errToString(e)}
			diff := cmp.Diff(expected, actual)
			if diff != "" {
				msg := fmt.Sprintf("unexpected diff (%s)", diff)
				t.Errorf(msg)
			}
		})
	}
}

func errToString(e error) string {
	if e == nil {
		return ""
	}
	return e.Error()
}
