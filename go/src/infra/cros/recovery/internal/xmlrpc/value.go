// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package xmlrpc

import (
	"fmt"
	"log"
	"reflect"

	"go.chromium.org/chromiumos/config/go/api/test/xmlrpc"
	"go.chromium.org/luci/common/errors"
)

// PackToXMLRPCValue packs value to XMLRPC struct.
func PackToXMLRPCValue(val interface{}) *xmlrpc.Value {
	return PackToXMLRPCValues(val)[0]
}

// PackToXMLRPCValues packs values to XMLRPC structs.
func PackToXMLRPCValues(vals ...interface{}) []*xmlrpc.Value {
	var r []*xmlrpc.Value
	for _, val := range vals {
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

// UnpackXMLRPCValues unpacks values from XMLRPC structs.
func UnpackXMLRPCValues(vals ...*xmlrpc.Value) (r []interface{}, err error) {
	for _, val := range vals {
		sv := val.GetScalarOneof()
		if x, ok := sv.(*xmlrpc.Value_Int); ok {
			r = append(r, x.Int)
		} else if x, ok := sv.(*xmlrpc.Value_Boolean); ok {
			r = append(r, x.Boolean)
		} else if x, ok := sv.(*xmlrpc.Value_String_); ok {
			r = append(r, x.String_)
		} else if x, ok := sv.(*xmlrpc.Value_Double); ok {
			r = append(r, x.Double)
		} else {
			return nil, errors.Reason("not implemented unpack for %s", val).Err()
		}
	}
	return
}
