// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pbstore

import (
	"reflect"

	"google.golang.org/protobuf/proto"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"
)

func (pb *pbstore[M, ID]) newMsg() M {
	return reflect.New(reflect.TypeFor[M]().Elem()).Interface().(M)
}

func (pb *pbstore[M, ID]) encodeOne(msg M) (datastore.PropertyMap, error) {
	pm := make(datastore.PropertyMap, len(pb.IndexFields)+1)
	for key, fn := range pb.IndexFields {
		pm[key] = fn.propertyData(msg)
	}

	if pb.Validate != nil {
		if err := pb.Validate(msg); err != nil {
			return nil, err
		}
	}

	encoded, err := proto.Marshal(msg)
	if err != nil {
		return nil, err
	}

	pm[pb.PBField] = datastore.MkPropertyNI(encoded)
	pm["$version"] = datastore.MkProperty(pb.indexFieldHash)

	if pb.PermissionAttrs != nil {
		attrs := pb.PermissionAttrs(msg)
		if len(attrs) > 0 {
		}
	}

	return pm, nil
}

func (pb *pbstore[M, ID]) encodeAll(msgs []M, errs *IndexedError) (data []datastore.PropertyMap) {
	data = make([]datastore.PropertyMap, len(msgs))
	for i, msg := range msgs {
		pm, err := pb.encodeOne(msg)
		data[i] = pm
		errs.Set(i, err)
	}
	if *errs != nil {
		data = nil
	}
	return
}

func (pb *pbstore[M, ID]) decodeOne(pm datastore.PropertyMap) (ret M, err error) {
	defer func() { err = errors.Annotate(err, "PBField %q", pb.PBField).Err() }()

	vals := pm.Slice(pb.PBField)
	if nVals := len(vals); nVals != 1 {
		err = errors.Reason("wrong number of values %d (wanted 1)", nVals).Err()
		return
	}
	val, err := vals[0].Project(datastore.PTBytes)
	if err != nil {
		err = errors.Reason("wrong type %s (wanted PTBytes)", vals[0].Type()).Err()
		return
	}
	ret = pb.newMsg()
	err = proto.Unmarshal(val.([]byte), ret)
	return
}
