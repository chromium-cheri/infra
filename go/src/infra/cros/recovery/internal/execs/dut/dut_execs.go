// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dut

import (
	"context"
	"strings"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

// hasDutNameActionExec verifies that DUT provides name.
func hasDutNameActionExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	if args.DUT != nil && args.DUT.Name != "" {
		log.Debug(ctx, "DUT name: %q", args.DUT.Name)
		return nil
	}
	return errors.Reason("dut name is empty").Err()
}

// hasDutBoardActionExec verifies that DUT provides board name.
func hasDutBoardActionExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	if args.DUT != nil && args.DUT.Board != "" {
		log.Debug(ctx, "DUT board name: %q", args.DUT.Board)
		return nil
	}
	return errors.Reason("dut board name is empty").Err()
}

// hasDutModelActionExec verifies that DUT provides model name.
func hasDutModelActionExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	if args.DUT != nil && args.DUT.Model != "" {
		log.Debug(ctx, "DUT model name: %q", args.DUT.Model)
		return nil
	}
	return errors.Reason("dut model name is empty").Err()
}

// hasDutDeviceSkuActionExec verifies that DUT has the device sku label.
func hasDutDeviceSkuActionExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	deviceSkuLabel := args.DUT.DeviceSku
	if deviceSkuLabel == "" {
		return errors.Reason("dut device sku label is empty").Err()
	}
	log.Debug(ctx, "dut device sku label: %s.", deviceSkuLabel)
	return nil
}

const (
	// This token represents the dut-attribute string that can be
	// present in the extra arguments defined in config.
	dutAttribToken = "dut_attribute"

	// This token represents the string in config extra arguments that
	// conveys the expected string value(s) for a DUT attribute.
	stringValuesExtraArgToken = "possible_string_values"
)

// dutCheckAttributeExec checks whether a named attribute can be
// looked-up for a DUT, and whether this value matches one of the
// comma-separated values mentioned in the config.
//
// For example, the attribute "Model" can be looked-up in the
// structure representing the DUT details. Its lookup will return the
// value of field DUT.Model.
//
// This exec is intended to be used for fields of type 'string'
// only. It will return failure for other types.
func dutCheckAttributeExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	argsMap := execs.ParseActionArgs(ctx, actionArgs, execs.DefaultSplitter)
	dutAttrib, ok := argsMap[dutAttribToken]
	log.Debug(ctx, "Dut Check Attributed Exec: %s ok :%t", dutAttribToken, ok)
	if !ok {
		return errors.Reason("dut check attribute exec: no dut attributed is mentioned for this action.").Err()
	} else if len(dutAttrib) == 0 {
		return errors.Reason("dut check attribute exec: malformed (empty) dut attributed.").Err()
	}
	actualValue, err := DutAttributeAsString(ctx, args.DUT, dutAttrib)
	if err != nil {
		// This means that either the data structure for DUT does not
		// contains the attribute dutAttrib, or the value of this
		// attribute is not a string.
		return errors.Annotate(err, "dut check attribute exec").Err()
	}
	if expectedValues, ok := argsMap[stringValuesExtraArgToken]; ok {
		expectedValue := strings.Split(strings.TrimSpace(expectedValues), execs.MultiValueSplitter)
		for _, v := range expectedValue {
			if areEqualStrings(v, actualValue, true) {
				return nil
			}
		}
		return errors.Reason("dut check attribute exec: none of the expected values %s matched the actual value %s for attribute %s.", expectedValues, actualValue, dutAttrib).Err()
	}
	// We confirmed that the structure for DUT details contains an
	// attribute named by dutAttrib. We did not need to check whether
	// the value of this attribute matches any of the expected values.
	return nil
}

func init() {
	execs.Register("has_dut_name", hasDutNameActionExec)
	execs.Register("has_dut_board_name", hasDutBoardActionExec)
	execs.Register("has_dut_model_name", hasDutModelActionExec)
	execs.Register("has_dut_device_sku", hasDutDeviceSkuActionExec)
	execs.Register("dut_check_attrib", dutCheckAttributeExec)
}
