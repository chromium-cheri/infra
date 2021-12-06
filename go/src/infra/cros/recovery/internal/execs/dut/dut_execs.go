// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dut

import (
	"context"
	"fmt"
	"strconv"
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
	dutAttribToken = "attr"

	// This token represents whether the success-status of an exec
	// should be inverted. For example, using this flag, we can
	// control whether the value of a DUT Model should, or should not
	// be present in the list of strings mentioned in the config.
	invertResultToken = "invert_result"

	// This token represents the string in config extra arguments that
	// conveys the expected string value(s) for a DUT attribute.
	stringValuesExtraArgToken = "string_values"

	// This constant controls whether we permit the lookup of DUT
	// attributes by name to be case sensitive or not.
	ignoreCase = true
)

// createError creates an error object using the passed argument
// string and returns it. If the string is empty, an zero-value for
// error is returned.
func createError(e string) error {
	if strings.TrimSpace(e) == "" {
		return nil
	}
	return errors.Reason(e).Err()
}

// processResultsInversion creates an error object using the passed error
// strings and returns it. Argument flag determines which of the two
// string are used to create the error.
//
// If the selected string is empty, then the zero-value for the error
// is returned.
func processResultsInversion(normalMsg, invertMsg string, flag bool) error {
	if flag {
		return createError(invertMsg)
	}
	return createError(normalMsg)
}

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
	} else {
		dutAttrib = strings.TrimSpace(dutAttrib)
		if len(dutAttrib) == 0 {
			return errors.Reason("dut check attribute exec: malformed (empty) dut attributed.").Err()
		}
	}
	invertResultsFlag := false
	if invR, ok := argsMap[invertResultToken]; ok {
		var err error
		if invertResultsFlag, err = strconv.ParseBool(invR); err != nil {
			log.Debug(ctx, "Dut Check Attribute Exec: malformed value %s for %s", invR, invertResultToken)
			return errors.Annotate(err, "dut check attribute exec").Err()
		}
	}
	actualValue, err := DutAttributeAsString(ctx, args.DUT, dutAttrib, ignoreCase)
	if err != nil {
		// This means that either the data structure for DUT does not
		// contains the attribute dutAttrib, or the value of this
		// attribute is not a string. Normally we should not need to
		// invert this result, but if ever a need for inverting the result
		// of attribute lookup arises, this will handle that.
		msg := fmt.Sprintf("could not lookup attrib %s in the DUT", dutAttrib)
		log.Debug(ctx, "Dut Check Attribute Exec: %s.", msg)
		return processResultsInversion(fmt.Sprintf("dut check attribute exec: %s", msg), "", invertResultsFlag)
	}
	if expectedValues, ok := argsMap[stringValuesExtraArgToken]; ok {
		expectedValue := strings.Split(strings.TrimSpace(expectedValues), execs.MultiValueSplitter)
		for _, v := range expectedValue {
			// Here, when comparing the actual value of the DUT.Model
			// with the valued read from config, we want to be
			// forgiving of letter-case differences. Hence we will do
			// case-insensitive comparison.
			if CompareStrings(v, actualValue, true) {
				return processResultsInversion("", fmt.Sprintf("dut check attribute exec: DUT.%s has prohibited value %s", dutAttrib, v), invertResultsFlag)
			}
		}
		return processResultsInversion(fmt.Sprintf("dut check attribute exec: none of the expected values %s matched the actual value %s for attribute %s.", expectedValues, actualValue, dutAttrib), "", invertResultsFlag)
	}
	// We checked whether the structure for DUT details contains the
	// attribute named by dutAttrib. We did not need to further check
	// whether the value of this attribute matches any of the expected
	// values. Normally we should not need to invert this result, but
	// if ever a need for inverting the result of attribute lookup
	// arises, this will handle that.
	msg := fmt.Sprintf("attrib %s exists in the structure for DUT", dutAttrib)
	log.Debug(ctx, "Dut Check Attribute Exec: %s.", msg)
	return processResultsInversion("", fmt.Sprintf("dut check attribute exec: %s", msg), invertResultsFlag)
}

func init() {
	execs.Register("has_dut_name", hasDutNameActionExec)
	execs.Register("has_dut_board_name", hasDutBoardActionExec)
	execs.Register("has_dut_model_name", hasDutModelActionExec)
	execs.Register("has_dut_device_sku", hasDutDeviceSkuActionExec)
	execs.Register("dut_check_attrib", dutCheckAttributeExec)
}
