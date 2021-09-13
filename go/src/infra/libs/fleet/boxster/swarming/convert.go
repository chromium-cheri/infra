// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package swarming

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"reflect"
	"runtime/debug"
	"strings"

	"github.com/PaesslerAG/jsonpath"
	"go.chromium.org/chromiumos/config/go/payload"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/protobuf/encoding/protojson"
)

// Convert converts DutAttribute labels to Swarming labels in the form of
// `label-attr_name:xxx,yyy`. Each label value is comma-separated.
func Convert(labelName string, fieldPath string, bundle *payload.ConfigBundle) (string, error) {
	values, err := getLabelValues(fieldPath, bundle)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s:%s", labelName, values), nil
}

func getLabelValues(fieldPath string, bundle *payload.ConfigBundle) (rsp string, err error) {
	cb, err := protojson.Marshal(bundle)
	if err != nil {
		log.Println("Marshaling error")
		log.Println(err)
		os.Exit(1)
	}

	m := make(map[string]interface{})
	err = json.Unmarshal(bundle, &m)
	if err != nil {
		log.Println("Unmarshal error")
		log.Println(err)
		os.Exit(1)
	}

	designId, err := jsonpath.Get("$.design_list.id.value", m)
	if err != nil {
		log.Println("Jsonpath error")
		log.Println(err)
		os.Exit(1)
	}

	log.Println(designId)
	return fmt.Sprintf(designId.(string)), err
}

// getLabelValuesBackup takes a field path defined in DutAttribute and searches for
// all corresponding values in a given ConfigBundle. Each label value is
// comma-separated.
func getLabelValuesBackup(fieldPath string, bundle *payload.ConfigBundle) (rsp string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errors.New(fmt.Sprintf("Could not get label values for %s", fieldPath))
			debug.PrintStack()
		}
	}()

	var fpArr []string
	for _, x := range strings.Split(fieldPath, ".") {
		fpArr = append(fpArr, snakeToCamel(x))
	}

	// fpQueue is the queue for all searchable field paths.
	fpQueue := []string{fpArr[0]}

	// protoQueue is the queue for all searchable protos.
	protoQueue := []reflect.Value{reflect.Indirect(reflect.ValueOf(bundle))}

	// Parse through all searchable field paths in protoQueue with BFS.
	for i := 0; i < len(fpArr); i++ {
		// Currently searched "layer" in the field path.
		fieldName := fpArr[i]

		// Iterate through queue until current searched layer is no longer in fpQueue.
		for k := 0; k < len(fpQueue); {
			// Pop items from queue and check.
			curr := protoQueue[0]
			fn := fpQueue[0]
			if fn != fieldName {
				break
			}

			// Complete item pop.
			fpQueue = fpQueue[1:]
			protoQueue = protoQueue[1:]

			// Add next field path component and path value to queue
			switch v := curr.FieldByName(fieldName); v.Kind() {
			case reflect.Array, reflect.Slice:
				for j := 0; j < v.Len(); j++ {
					protoQueue = append(protoQueue, reflect.Indirect(v.Index(j)))
					if i < len(fpArr)-1 {
						fpQueue = append(fpQueue, fpArr[i+1])
					}
				}
			default:
				protoQueue = append(protoQueue, reflect.Indirect(v))
				if i < len(fpArr)-1 {
					fpQueue = append(fpQueue, fpArr[i+1])
				}
			}
		}
	}

	values := make([]string, len(protoQueue))
	for i, r := range protoQueue {
		values[i] = fmt.Sprintf("%v", reflect.ValueOf(r).Interface())
	}

	return strings.Join(values, ","), nil
}

// snakeToCamel takes a snack_case string and converts it into CamelCase.
func snakeToCamel(str string) string {
	strArr := strings.Split(str, "_")
	for i := 0; i < len(strArr); i++ {
		strArr[i] = strings.Title(strArr[i])
	}
	return strings.Join(strArr, "")
}
