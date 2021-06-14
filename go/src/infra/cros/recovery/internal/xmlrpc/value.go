// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package xmlrpc

import (
	"reflect"

	"go.chromium.org/chromiumos/config/go/api/test/xmlrpc"
	"go.chromium.org/luci/common/errors"
)

// PackToXMLRPCValues packs values to XMLRPC structs.
func PackToXMLRPCValues(vals ...interface{}) ([]*xmlrpc.Value, error) {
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
			return nil, errors.Reason("%q is not a supported type for pack to XMLRPC Value ", reflect.TypeOf(val)).Err()
		}
	}
	return r, nil
}

// PackToXMLRPCValues unpacks values from XMLRPC structs.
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
