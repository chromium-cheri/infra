// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package flex

import (
  "fmt"
  "testing"

  "github.com/stretchr/testify/assert"
)

const Uri = "http://192.168.231.123:16992/wsman"

func TestGetRequest(t *testing.T) {
  resource := "http://schemas.dmtf.org/wbem/wscim/1/cim-schema/2/" +
              "CIM_AssociatedPowerManagementService"
	
  request := GetRequest(Uri, resource)

  assert.Contains(
    t, request, fmt.Sprintf(`<wsa:To s:mustUnderstand="true">%s</wsa:To>`, Uri))
}
