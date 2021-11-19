// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"

	"github.com/PaesslerAG/jsonpath"
	"github.com/golang/protobuf/proto"
	"go.chromium.org/chromiumos/config/go/payload"
	"go.chromium.org/chromiumos/config/go/test/api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"infra/libs/fleet/boxster/swarming"
	ufspb "infra/unifiedfleet/api/v1/models"
	chromeosLab "infra/unifiedfleet/api/v1/models/chromeos/lab"
)

// Convert converts one DutAttribute label to multiple Swarming labels.
//
// For all TleSource labels needed to be converted for UFS, the implementation
// is handled in this file. All other labels uses the Boxster Swarming lib for
// conversion.
func Convert(ctx context.Context, dutAttr *api.DutAttribute, flatConfig *payload.FlatConfig, lse *ufspb.MachineLSE, dutState *chromeosLab.DutState) ([]string, error) {
	if dutAttr.GetTleSource() != nil {
		return convertTleSource(dutAttr, lse, dutState)
	}
	return swarming.ConvertAll(dutAttr, flatConfig)
}

// convertTleSource handles the label conversion of MachineLSE and DutState.
func convertTleSource(dutAttr *api.DutAttribute, lse *ufspb.MachineLSE, dutState *chromeosLab.DutState) ([]string, error) {
	labelNames, err := swarming.GetLabelNames(dutAttr)
	if err != nil {
		return nil, err
	}

	labelMapping, err := getTleLabelMapping(labelNames[0])
	if err != nil {
		return nil, err
	}

	switch labelMapping["source"] {
	case "dut_state":
		return constructTleLabels(labelNames, labelMapping["path"].(string), dutState)
	case "lab_config":
		return constructTleLabels(labelNames, labelMapping["path"].(string), lse)
	default:
		return nil, status.Errorf(codes.Internal, "%s is not a valid label source", labelMapping["source"])
	}
}

// constructTleLabels returns label values of a set of label names.
//
// constructTleLabels retrieves label values from a proto message based on a
// given path. For each given label name, a full label in the form of
// `${name}:val1,val2` is constructed and returned as part of an array.
func constructTleLabels(labelNames []string, path string, pm proto.Message) ([]string, error) {
	values, err := getTleLabelValues(fmt.Sprintf("$.%s", path), pm)
	if err != nil {
		return nil, err
	}

	// Exhausted all possible paths defined in DutAttribute. If values is empty,
	// then no values found.
	if values == "" {
		return nil, status.Errorf(codes.NotFound, "No supported config source found")
	}

	var labels []string
	for _, l := range labelNames {
		labels = append(labels, fmt.Sprintf("%s:%s", l, values))
	}

	return labels, nil
}

// getTleLabelMapping gets the predefined label mapping based on a label name.
func getTleLabelMapping(label string) (map[string]interface{}, error) {
	// TODO (justinsuen): Once fields are finalized, enforce label_mapping.json as
	// a proto instead of a loose json object.
	b, err := ioutil.ReadFile("label_mapping.json")
	if err != nil {
		return nil, err
	}

	var data interface{}
	err = json.Unmarshal(b, &data)
	if err != nil {
		return nil, err
	}

	m, err := jsonpath.Get(fmt.Sprintf(`$["%s"]`, label), data)
	if err != nil {
		return nil, err
	}

	mapping, ok := m.(map[string]interface{})
	if !ok {
		return nil, status.Errorf(codes.Internal, "want type map[string]interface{};  got %T", m)
	}

	return mapping, nil
}

// getTleLabelValues returns the values defined in a proto based on a jsonpath.
func getTleLabelValues(jsonGetPath string, pm proto.Message) (string, error) {
	js, err := swarming.LabelMarshaler.MarshalToString(pm)
	if err != nil {
		return "", err
	}

	pmJson := interface{}(nil)
	err = json.Unmarshal([]byte(js), &pmJson)
	if err != nil {
		return "", err
	}

	labelVals, err := jsonpath.Get(jsonGetPath, pmJson)
	if err != nil {
		return "", err
	}
	return swarming.ConstructLabelValuesString(labelVals), nil
}
