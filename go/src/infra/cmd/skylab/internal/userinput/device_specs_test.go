// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package userinput

import (
	"infra/libs/skylab/inventory"
	"regexp"
	"strings"
	"testing"

	"github.com/golang/protobuf/proto"
	"github.com/kylelemons/godebug/pretty"
)

func TestGetDeviceSpecs(t *testing.T) {
	s := &Session{
		textEditor: &regexpEditor{
			re:   regexp.MustCompile(`some\-hostname`),
			repl: []byte("this-other-hostname"),
		},
	}
	initial := &inventory.CommonDeviceSpecs{
		Id:       stringPtr("some-id"),
		Hostname: stringPtr("some-hostname"),
	}
	got, err := s.GetDeviceSpecs(initial, "")
	if err != nil {
		t.Errorf("error in GetDeviceSpecs(): %s", err)
	}

	want := &inventory.CommonDeviceSpecs{
		Id:       stringPtr("some-id"),
		Hostname: stringPtr("this-other-hostname"),
	}
	if !proto.Equal(want, got) {
		t.Errorf("incorrect response from GetDeviceSpecs, -want, +got:\n%s", pretty.Compare(want, got))
	}
}

// regexpEditor is a TextEditor that uses Regexp.ReplaceAll to modify incoming
// text.
type regexpEditor struct {
	re   *regexp.Regexp
	repl []byte
}

func (e *regexpEditor) InteractiveInput(initial []byte) ([]byte, error) {
	return e.re.ReplaceAll(initial, e.repl), nil
}

func TestRegexpEditor(t *testing.T) {
	e := regexpEditor{
		re:   regexp.MustCompile(`some\-hostname`),
		repl: []byte("this-other-hostname"),
	}

	r, err := e.InteractiveInput([]byte(`Some multi-line.
text with some-hostname in the middle`))
	if err != nil {
		t.Errorf("error in regexpEditor.InteractiveInput(): %s", err)
	}

	got := string(r)
	want := `Some multi-line.
text with this-other-hostname in the middle`
	if want != got {
		t.Errorf("Incorrect output from regexpEditor.InteractiveInput(), -want, +got:\n%s",
			pretty.Compare(strings.Split(want, "\n"), strings.Split(got, "\n")))
	}
}

func stringPtr(s string) *string {
	return &s
}
