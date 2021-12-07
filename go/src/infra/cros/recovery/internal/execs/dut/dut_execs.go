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
	// This token represents the string in config that represents the x
	modelToken = "model"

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

// CompareStrings checks whether or not the passed argument strings
// are equal. The parameter ignoreCase controls whether the case of
// strings can be ignored in this comparison.
func CompareStrings(s1, s2 string, ignoreCase bool) bool {
	s1 = strings.TrimSpace(s1)
	s2 = strings.TrimSpace(s2)
	if ignoreCase {
		return strings.EqualFold(s1, s2)
	}
	return s1 == s2
}

// dutCheckModelExec checks whether the model name for the current DUT
// matches any of the values specified in config. It returns an error
// based on the directive in config to invert the results.
func dutCheckModelExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	argsMap := execs.ParseActionArgs(ctx, actionArgs, execs.DefaultSplitter)
	modelValues, ok := argsMap[stringValuesExtraArgToken]
	log.Debug(ctx, "Dut Check Model Exec: %s ok :%t", modelValues, ok)
	if !ok {
		return errors.Reason("dut check model exec: no models mentioned for this action.").Err()
	} else {
		modelValues = strings.TrimSpace(modelValues)
		if len(modelValues) == 0 {
			return errors.Reason("dut check model exec: malformed (empty) models.").Err()
		}
	}
	invertResultsFlag := false
	if invR, ok := argsMap[invertResultToken]; ok {
		var err error
		if invertResultsFlag, err = strconv.ParseBool(invR); err != nil {
			log.Debug(ctx, "Dut Check Model Exec: malformed value %s for %s", invR, invertResultToken)
			return errors.Annotate(err, "dut check model exec").Err()
		}
	}
	for _, m := range strings.Split(modelValues, execs.MultiValueSplitter) {
		m = strings.TrimSpace(m)
		if CompareStrings(m, args.DUT.Model, ignoreCase) {
			msg := fmt.Sprintf("DUT Model %s found in the list of models in config", args.DUT.Model)
			log.Debug(ctx, "Dut Check Model Exec :%s.", msg)
			return processResultsInversion("", fmt.Sprintf("dut check model exec: %s", msg), invertResultsFlag)
		}
	}
	msg := "No matching model found"
	log.Debug(ctx, "Dut Check Model Exec: %s", msg)
	return processResultsInversion(fmt.Sprintf("dut check model exec: %s", msg), "", invertResultsFlag)
}

func init() {
	execs.Register("has_dut_name", hasDutNameActionExec)
	execs.Register("has_dut_board_name", hasDutBoardActionExec)
	execs.Register("has_dut_model_name", hasDutModelActionExec)
	execs.Register("has_dut_device_sku", hasDutDeviceSkuActionExec)
	execs.Register("dut_check_model", dutCheckModelExec)
}
