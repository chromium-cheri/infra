// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servo

import (
	"context"
	"fmt"
	"reflect"

	"go.chromium.org/chromiumos/config/go/api/test/xmlrpc"
	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"
)

// Default servod options.
// For now Repair/Deploy/Verify/Audit/Tests are running with recovery mode as processes always verify servod before provide it for usage.
var defaultServodOptions = &tlw.ServodOptions{RecoveryMode: true}

// ServodCallSet calls servod with set method. Set method used to update the values or call functions with arguments.
func ServodCallSet(ctx context.Context, in *execs.RunArgs, command string, value interface{}) (*tlw.CallServodResponse, error) {
	if command == "" {
		return nil, errors.Reason("servod call set: command is empty").Err()
	}
	if value == nil {
		return nil, errors.Reason("servod call set %q: value is empty", command).Err()
	}
	res := in.Access.CallServod(ctx, &tlw.CallServodRequest{
		Resource: in.DUT.Name,
		Method:   tlw.ServodMethodSet,
		Args:     packToXMLRPCValues(command, value),
		Options:  defaultServodOptions,
	})
	log.Debug(ctx, "Servod call set %q: received %s", command, res.Value.String())
	if res.Fault {
		return nil, errors.Reason("servod call set %q: received %s", command, res.Value.GetString_()).Err()
	}
	return res, nil
}

// ServodCallGet calls servod with get method. Get method used to read values.
func ServodCallGet(ctx context.Context, in *execs.RunArgs, command string) (*tlw.CallServodResponse, error) {
	if command == "" {
		return nil, errors.Reason("servod call get: command is empty").Err()
	}
	res := in.Access.CallServod(ctx, &tlw.CallServodRequest{
		Resource: in.DUT.Name,
		Method:   tlw.ServodMethodGet,
		Args:     packToXMLRPCValues(command),
		Options:  defaultServodOptions,
	})
	log.Debug(ctx, "Servod call get %q: received %s", command, res.Value.String())
	if res.Fault {
		return nil, errors.Reason("servod call get %q: received %s", command, res.Value.GetString_()).Err()
	}
	return res, nil
}

// ServodCallHas calls servod with doc method and verify if command is known by servod.
func ServodCallHas(ctx context.Context, in *execs.RunArgs, command string) (*tlw.CallServodResponse, error) {
	if command == "" {
		return nil, errors.Reason("servod call has: command is empty").Err()
	}
	res := in.Access.CallServod(ctx, &tlw.CallServodRequest{
		Resource: in.DUT.Name,
		Method:   tlw.ServodMethodDoc,
		Args:     packToXMLRPCValues(command),
		Options:  defaultServodOptions,
	})
	log.Debug(ctx, "Servod call has %q: received %s", command, res.Value.String())
	if res.Fault {
		return nil, errors.Reason("servod call has %q: received %s", command, res.Value.GetString_()).Err()
	}
	return res, nil
}

// packToXMLRPCValues packs values to XMLRPC structs.
func packToXMLRPCValues(values ...interface{}) []*xmlrpc.Value {
	var r []*xmlrpc.Value
	for _, val := range values {
		if val == nil {
			continue
		}
		switch v := val.(type) {
		case string:
			r = append(r, &xmlrpc.Value{
				ScalarOneof: &xmlrpc.Value_String_{
					String_: v,
				},
			})
		case bool:
			r = append(r, &xmlrpc.Value{
				ScalarOneof: &xmlrpc.Value_Boolean{
					Boolean: v,
				},
			})
		case int:
			r = append(r, &xmlrpc.Value{
				ScalarOneof: &xmlrpc.Value_Int{
					Int: int32(v),
				},
			})
		case float64:
			r = append(r, &xmlrpc.Value{
				ScalarOneof: &xmlrpc.Value_Double{
					Double: v,
				},
			})
		default:
			// TODO(otabek@): Extend for more type if required. For now recovery is not using these types.
			message := fmt.Sprintf("%q is not a supported yet to be pack XMLRPC Value ", reflect.TypeOf(val))
			r = append(r, &xmlrpc.Value{
				ScalarOneof: &xmlrpc.Value_String_{
					String_: message,
				},
			})
		}
	}
	return r
}

const (
	// This token represents the command string that can be present in
	// the extra arguments defined in config.
	commandToken = "command"
)

// servodHas verifies whether servod supports the command mentioned in
// the arguments map.
func servodHas(ctx context.Context, args *execs.RunArgs, argsMap map[string]string) error {
	command, ok := argsMap[commandToken]
	log.Debug(ctx, "Servod Has: %s ok :%t", commandToken, ok)
	if !ok {
		// It is a failure condition if an action invokes this exec,
		// and does not specify the servod command.
		return errors.Reason("servod has: no command is mentioned for this action.").Err()
	}
	if _, err := ServodCallHas(ctx, args, command); err != nil {
		return errors.Annotate(err, "servod has").Err()
	}
	log.Debug(ctx, "Servod Has: Command %s is supported by servod", command)
	return nil
}

// servodGet retrieves from servod the value of servod command
// mentioned in the actonArgs.
func servodGet(ctx context.Context, args *execs.RunArgs, argsMap map[string]string) (*tlw.CallServodResponse, error) {
	command, ok := argsMap[commandToken]
	log.Debug(ctx, "Servod Get: %s ok :%t", commandToken, ok)
	res, err := ServodCallGet(ctx, args, command)
	if err != nil {
		return nil, errors.Annotate(err, "servod get: could not obtain the value of control %s from servod", command).Err()
	}
	return res, nil
}

// servodGetString retrieves from servod the value of servod command
// mentioned in the actonArgs, and returns it as a string.
func servodGetString(ctx context.Context, args *execs.RunArgs, argsMap map[string]string) (string, error) {
	res, err := servodGet(ctx, args, argsMap)
	if err != nil {
		return "", errors.Annotate(err, "servod get string").Err()
	}
	return res.Value.GetString_(), nil
}

// servodGetInt retrieves from servod the value of servod command
// mentioned in the actonArgs, and returns it as a 32-bit integer.
func servodGetInt(ctx context.Context, args *execs.RunArgs, argsMap map[string]string) (int32, error) {
	res, err := servodGet(ctx, args, argsMap)
	if err != nil {
		return 0, errors.Annotate(err, "servod get int").Err()
	}
	return res.Value.GetInt(), nil
}

// servodGetBool retrieves from servod the value of servod command
// mentioned in the actonArgs, and returns it as a boolean.
func servodGetBool(ctx context.Context, args *execs.RunArgs, argsMap map[string]string) (bool, error) {
	res, err := servodGet(ctx, args, argsMap)
	if err != nil {
		return false, errors.Annotate(err, "servod get bool").Err()
	}
	return res.Value.GetBoolean(), nil
}

// servodGetDouble retrieves from servod the value of servod command
// mentioned in the actonArgs, and returns it as a 64-bit floating
// point value.
func servodGetDouble(ctx context.Context, args *execs.RunArgs, argsMap map[string]string) (float64, error) {
	res, err := servodGet(ctx, args, argsMap)
	if err != nil {
		return 0, errors.Annotate(err, "servod get double").Err()
	}
	return res.Value.GetDouble(), nil
}
