package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParsePortSingleLine(t *testing.T) {
	want := []string{"42120/tcp -> 0.0.0.0:49157", "42120", "49157"}
	got := parsePortSingleLine("42120/tcp -> 0.0.0.0:49157")
	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("unexpected diff (%s)", diff)
	}
}

func TestParsePortOutput(t *testing.T) {
	output := `8080/tcp -> 0.0.0.0:49159
42120/tcp -> 0.0.0.0:49158
80/tcp -> 0.0.0.0:49160`
	want := make(map[string]string)
	want["8080"] = "49159"
	want["42120"] = "49158"
	want["80"] = "49160"
	got := parsePortOutput(output)
	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("unexpected diff (%s)", diff)
	}
}

func TestParsePortOutput_Empty(t *testing.T) {
	output := ""
	want := make(map[string]string)
	got := parsePortOutput(output)
	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("unexpected diff (%s)", diff)
	}
}

func TestSplitLines(t *testing.T) {
	input := `aa
bb
cc
`
	want := []string{"aa", "bb", "cc"}
	got := splitLines(input)
	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("unexpected diff (%s)", diff)
	}
}

func TestSplitLines_Empty(t *testing.T) {
	input := `
`
	want := []string{}
	got := splitLines(input)
	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("unexpected diff (%s)", diff)
	}
}

func TestParseContainerName(t *testing.T) {
	input := `docker://my-uniq-name`
	want := "my-uniq-name"
	got := parseContainerName(input)
	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("unexpected diff (%s)", diff)
	}
}

func TestGetValuesOfMap(t *testing.T) {
	input := make(map[string]string, 2)
	input["a"] = "aaa"
	input["b"] = "bbb"

	want := []string{"aaa", "bbb"}
	got := getValuesOfMap(input)
	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("unexpected diff (%s)", diff)
	}
}
