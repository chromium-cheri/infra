// Copyright 2018 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package inventory implements Skylab inventory stuff.
package inventory

import (
	"bytes"
	fmt "fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/errors"
)

const labFilename = "lab.textpb"

// LoadLab loads lab inventory information from the inventory data directory.
func LoadLab(dataDir string) (*Lab, error) {
	b, err := ioutil.ReadFile(filepath.Join(dataDir, labFilename))
	if err != nil {
		return nil, errors.Annotate(err, "load lab inventory %s", dataDir).Err()
	}
	lab := Lab{}
	if err := proto.UnmarshalText(string(b), &lab); err != nil {
		return nil, errors.Annotate(err, "load lab inventory %s", dataDir).Err()
	}
	return &lab, nil

}

// WriteLab writes lab inventory information to the inventory data directory.
func WriteLab(lab *Lab, dataDir string) error {
	m := proto.TextMarshaler{}
	var b bytes.Buffer
	if err := m.Marshal(&b, lab); err != nil {
		return errors.Annotate(err, "write lab inventory %s", dataDir).Err()
	}

	f, err := ioutil.TempFile(dataDir, labFilename)
	if err != nil {
		return errors.Annotate(err, "write lab inventory %s", dataDir).Err()
	}
	defer func() {
		if f != nil {
			_ = os.Remove(f.Name())
		}
	}()
	defer f.Close()

	if err := ioutil.WriteFile(f.Name(), rewriteMarshaledTextProtoForPython(b.Bytes()), 0600); err != nil {
		return errors.Annotate(err, "write lab inventory %s", dataDir).Err()
	}
	if err := f.Close(); err != nil {
		return errors.Annotate(err, "write lab inventory %s", dataDir).Err()
	}
	if err := os.Rename(f.Name(), filepath.Join(dataDir, labFilename)); err != nil {
		return errors.Annotate(err, "write lab inventory %s", dataDir).Err()
	}
	f = nil
	return nil
}

const infraFilename = "server_db.textpb"

// LoadInfrastructure loads infrastructure information from the inventory data directory.
func LoadInfrastructure(dataDir string) (*Infrastructure, error) {
	b, err := ioutil.ReadFile(filepath.Join(dataDir, infraFilename))
	if err != nil {
		return nil, errors.Annotate(err, "load infrastructure inventory %s", dataDir).Err()
	}
	infrastructure := Infrastructure{}
	if err := proto.UnmarshalText(string(b), &infrastructure); err != nil {
		return nil, errors.Annotate(err, "load infrastructure inventory %s", dataDir).Err()
	}
	return &infrastructure, nil

}

// WriteInfrastructure writes infrastructure information to the inventory data directory.
func WriteInfrastructure(infrastructure *Infrastructure, dataDir string) error {
	m := proto.TextMarshaler{}
	var b bytes.Buffer
	if err := m.Marshal(&b, infrastructure); err != nil {
		return errors.Annotate(err, "write infrastructure inventory %s", dataDir).Err()
	}

	f, err := ioutil.TempFile(dataDir, infraFilename)
	if err != nil {
		return errors.Annotate(err, "write infrastructure inventory %s", dataDir).Err()
	}
	defer func() {
		if f != nil {
			_ = os.Remove(f.Name())
		}
	}()
	defer f.Close()
	if err := ioutil.WriteFile(f.Name(), rewriteMarshaledTextProtoForPython(b.Bytes()), 0600); err != nil {
		return errors.Annotate(err, "write infrastructure inventory %s", dataDir).Err()
	}
	if err := f.Close(); err != nil {
		return errors.Annotate(err, "write infrastructure inventory %s", dataDir).Err()
	}
	if err := os.Rename(f.Name(), filepath.Join(dataDir, infraFilename)); err != nil {
		return errors.Annotate(err, "write infrastructure inventory %s", dataDir).Err()
	}
	f = nil
	return nil
}

var suffixReplacements = map[string]string{
	": <": " {",
	">":   "}",
}

// rewriteMarshaledTextProtoForPython rewrites the serialized prototext similar
// to how python proto library output format.
//
// prototext format is not unique. Go's proto serializer and python's proto
// serializer output slightly different formats. They can each parse the other
// library's output. Since our tools are currently split between python and go,
// the different output formats creates trivial diffs each time a tool from a
// different language is used. This function is a hacky post-processing step to
// make the serialized prototext look similar to what the python library would
// output.
func rewriteMarshaledTextProtoForPython(data []byte) []byte {
	// python proto library does not (de)serialize None.
	// Promote nil value to an empty proto.
	if string(data) == "<nil>" {
		return []byte("")
	}

	ls := strings.Split(string(data), "\n")
	rls := make([]string, 0, len(ls))
	for _, l := range ls {
		for k, v := range suffixReplacements {
			if strings.HasSuffix(l, k) {
				l = strings.TrimSuffix(l, k)
				l = fmt.Sprintf("%s%s", l, v)
			}
		}
		rls = append(rls, l)
	}
	return []byte(strings.Join(rls, "\n"))
}
