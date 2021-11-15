package lex64

import (
	"encoding/hex"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestToString(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		in   string
		out  string
	}{
		{
			name: "F1F2F3",
			in:   "\xF1\xF2\xF3",
			out:  "wUAn",
		},
		{
			name: "empty string",
			in:   "",
			out:  "",
		},
		{
			name: "single char",
			in:   "\x00",
			out:  "--==",
		},
	}

	for _, tt := range cases {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			in := []byte(tt.in)
			actual, err := ToString(in)
			if err != nil {
				t.Errorf("unexpected error for subtest %q: %s", tt.name, err)
			}
			expected := tt.out

			if diff := cmp.Diff(expected, actual); diff != "" {
				t.Errorf("unexpected diff for subtest %q (-want +got): %s", tt.name, diff)
			}

			roundTrip := FromString(actual)
			if diff := cmp.Diff(
				hex.EncodeToString(in),
				hex.EncodeToString(roundTrip),
			); diff != "" {
				t.Errorf("unexpected diff for subtest %q (-want +got): %s", tt.name, diff)
			}

		})
	}

}
