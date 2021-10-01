// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package swarming

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/PaesslerAG/jsonpath"
	"github.com/golang/protobuf/jsonpb"
	"go.chromium.org/chromiumos/config/go/payload"
	"go.chromium.org/chromiumos/config/go/test/api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	nilSelectErr  = "unsupported value type <nil> for select"
	invalidKeyErr = "could not select value, invalid key"
)

// Convert converts DutAttribute labels to Swarming labels in the form of
// `${label_prefix}:xxx,yyy`. Each label value is comma-separated.
func Convert(dutAttr *api.DutAttribute, bundle *payload.FlatConfig) (string, error) {
	var values string
	var err error

	labelPrefix := dutAttr.GetId().GetValue()
	if labelPrefix == "" {
		return "", status.Errorf(codes.Internal, "DutAttribute has no ID")
	}

	// Construct and try each path defined in DutAttribute. Tried in order. First
	// path to return a value will be used.
	jsonPaths, err := ConstructJsonPaths(dutAttr)
	if err != nil {
		return "", err
	}
	for _, p := range jsonPaths {
		values, err = getLabelValues(p, bundle)
		if err != nil {
			if strings.Contains(err.Error(), nilSelectErr) {
				log.Println("JSON path invalid for FlatConfig:", p)
				continue
			}
			log.Println(err)
			continue
		}
		if values == "" {
			log.Println("Did not find label values using JSON path:", p)
			continue
		}
		break
	}

	// Exhausted all possible paths. Check if values still empty.
	if values == "" {
		log.Println("Tried all paths defined in DutAttribute; no values found")
		return "", status.Errorf(codes.NotFound, "No supported config source found")
	}
	return fmt.Sprintf("%s:%s", labelPrefix, values), nil
}

// getLabelValues uses a jsonpath string to try to find corresponding values in
// a FlatConfig. Returns a comma-separated string of the values found.
func getLabelValues(jsonGetPath string, bundle *payload.FlatConfig) (rsp string, err error) {
	m := jsonpb.Marshaler{
		EnumsAsInts:  false,
		EmitDefaults: true,
		Indent:       "  ",
		OrigName:     true,
	}
	js, err := m.MarshalToString(bundle)
	if err != nil {
		return "", err
	}

	fc := interface{}(nil)
	err = json.Unmarshal([]byte(js), &fc)
	if err != nil {
		return "", err
	}

	labelVals, err := jsonpath.Get(jsonGetPath, fc)
	if err != nil {
		return "", err
	}
	return constructLabelValuesString(labelVals), nil
}

// constructLabelValuesString takes an interface of label values parsed from
// a json object and returns a comma-separated string of the values. The
// interfaces supported are primitive types and iterable interfaces.
func constructLabelValuesString(labelVals interface{}) (rsp string) {
	switch x := labelVals.(type) {
	case []interface{}:
		valsArr := []string{}
		for _, i := range x {
			valsArr = append(valsArr, i.(string))
		}
		rsp = strings.Join(valsArr, ",")
	default:
		rsp = labelVals.(string)
	}
	return rsp
}

// ConstructJsonPaths takes a DutAttribute and returns an array of field paths
// defined in jsonpath syntax.
func ConstructJsonPaths(dutAttr *api.DutAttribute) (rsp []string, err error) {
	if dutAttr.GetFlatConfigSource() != nil {
		return generateFlatConfigSourcePaths(dutAttr), nil
	} else if dutAttr.GetHwidSource() != nil {
		return generateHwidSourcePaths(dutAttr), nil
	}
	return rsp, status.Errorf(codes.Internal, "No supported config source found")
}

// generateFlatConfigSourcePaths takes a DutAttribute and returns an array of
// FlatConfigSource field paths defined in jsonpath syntax.
func generateFlatConfigSourcePaths(dutAttr *api.DutAttribute) (rsp []string) {
	for _, f := range dutAttr.GetFlatConfigSource().GetFields() {
		jsonPath := fmt.Sprintf("$.%s", f.GetPath())
		rsp = append(rsp, jsonPath)
	}
	return rsp
}

// generateHwidSourcePaths takes a DutAttribute and returns an array of
// HwidSource field paths defined in jsonpath syntax.
func generateHwidSourcePaths(dutAttr *api.DutAttribute) (rsp []string) {
	componentType := dutAttr.GetHwidSource().GetComponentType()
	for _, f := range dutAttr.GetHwidSource().GetFields() {
		jsonPath := fmt.Sprintf(`$.hw_components[?(@.%s != null)].%s`, componentType, f.GetPath())
		rsp = append(rsp, jsonPath)
	}
	return rsp
}
