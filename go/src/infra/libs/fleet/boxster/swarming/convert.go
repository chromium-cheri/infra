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
)

const (
	nilSelectErr  = "unsupported value type <nil> for select"
	invalidKeyErr = "could not select value, invalid key"
)

// Convert converts DutAttribute labels to Swarming labels in the form of
// `label-attr_name:xxx,yyy`. Each label value is comma-separated.
func Convert(labelName string, fieldPath string, dataSource string, hwidType string, bundle *payload.FlatConfig) (string, error) {
	getPath := constructJsonPath(fieldPath, dataSource, hwidType)
	values, err := getLabelValues(getPath, bundle)
	if err != nil {
		if strings.Contains(err.Error(), nilSelectErr) {
			return "", nil
		}
		return "", err
	}
	if values == "" {
		return "", nil
	}
	return fmt.Sprintf("%s:%s", labelName, values), nil
}

func getLabelValues(getPath string, bundle *payload.FlatConfig) (rsp string, err error) {
	m := jsonpb.Marshaler{
		EnumsAsInts:  false,
		EmitDefaults: true,
		Indent:       "  ",
		OrigName:     true,
	}
	js, err := m.MarshalToString(bundle)
	if err != nil {
		log.Println("Marshal error:", err)
		return "", err
	}
	log.Println("JSON output:", js)

	cb := interface{}(nil)
	err = json.Unmarshal([]byte(js), &cb)
	if err != nil {
		log.Println("Unmarshal error:", err)
		return "", err
	}

	labelVals, err := jsonpath.Get(getPath, cb)
	if err != nil {
		log.Println("Jsonpath error:", err)
		return "", err
	}
	return constructLabelValuesString(labelVals), nil
}

func constructJsonPath(fieldPath string, dataSource string, hwidType string) (rsp string) {
	switch dataSource {
	case "HwidSource":
		rsp = fmt.Sprintf(`$.hw_components[? @.hwid_type=="%s"].%s`, hwidType, fieldPath)
	default:
		rsp = fmt.Sprintf("$.%s", fieldPath)
	}
	return rsp
}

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
