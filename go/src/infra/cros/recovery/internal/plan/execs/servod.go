// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execs

import (
	"context"
	"fmt"
	"log"
	"reflect"

	"go.chromium.org/chromiumos/config/go/api/test/xmlrpc"
	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/tlw"
)

var defaultServodOptions = &tlw.ServodOptions{RecoveryMode: true}

func ServodSet(ctx context.Context, in *RunArgs, args ...interface{}) (*tlw.CallServodResponse, error) {
	if len(args) != 2 {
		return nil, errors.Reason("set servod: expect two arguments, received: %d", len(args)).Err()
	}
	res := in.Access.CallServod(ctx, &tlw.CallServodRequest{
		Resource: in.DUT.Name,
		Method:   tlw.ServodMethodSet,
		Args:     packToXMLRPCValues(args...),
		Options:  defaultServodOptions,
	})
	log.Printf("Set servod %q: received %s", args[0], res.Value.String())
	if res.Fault {
		return nil, errors.Reason("set servod %q: %s", args[0], res.Value.GetString_()).Err()
	}
	return res, nil
}

func ServodGet(ctx context.Context, in *RunArgs, args ...interface{}) (*tlw.CallServodResponse, error) {
	if len(args) != 1 {
		return nil, errors.Reason("get servod: expect one argument, received: %d", len(args)).Err()
	}
	res := in.Access.CallServod(ctx, &tlw.CallServodRequest{
		Resource: in.DUT.Name,
		Method:   tlw.ServodMethodGet,
		Args:     packToXMLRPCValues(args...),
		Options:  defaultServodOptions,
	})
	log.Printf("Get servod %q: received %s", args[0], res.Value.String())
	if res.Fault {
		return nil, errors.Reason("get servod %q: %s", args[0], res.Value.GetString_()).Err()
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
			log.Printf(message)
			r = append(r, &xmlrpc.Value{
				ScalarOneof: &xmlrpc.Value_String_{
					String_: message,
				},
			})
		}
	}
	return r
}
